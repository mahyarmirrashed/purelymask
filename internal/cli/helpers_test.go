package cli_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

const (
	exampleClientID     = "example-client-id"
	exampleAudience     = "https://purelymask.example.com"
	exampleCode         = "example-code"
	exampleDeviceCode   = "example-device-code"
	exampleUserCode     = "ABCD-1234"
	exampleAccessToken  = "example-access-token"
	exampleRefreshToken = "example-refresh-token"
	exampleScope        = "openid profile"

	refreshedAccessToken  = "refreshed-access-token"
	refreshedRefreshToken = "refreshed-refresh-token"
)

type commandOutput struct {
	stdout string
	stderr string
}

type fakeAPIServer struct {
	*httptest.Server

	mux *http.ServeMux

	mutex        sync.Mutex
	requestBody  []byte
	requestTotal int
}

func newFakeAPIServer(t *testing.T, wantAccessToken string) *fakeAPIServer {
	t.Helper()

	apiServer := &fakeAPIServer{mux: http.NewServeMux()}

	apiServer.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiServer.mutex.Lock()
		apiServer.requestTotal++
		apiServer.mutex.Unlock()

		isPublic := r.URL.Path == "/v1/oidc"
		if !isPublic && r.Header.Get("Authorization") != "Bearer "+wantAccessToken {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]string{"error": "unauthorized"})

			return
		}

		apiServer.mux.ServeHTTP(w, r)
	}))
	t.Cleanup(apiServer.Close)

	return apiServer
}

func (f *fakeAPIServer) lastRequestJSON(t *testing.T) map[string]any {
	t.Helper()

	f.mutex.Lock()
	defer f.mutex.Unlock()

	var body map[string]any

	err := json.Unmarshal(f.requestBody, &body)
	if err != nil {
		t.Fatalf("decode request body %q: %v", f.requestBody, err)
	}

	return body
}

func (f *fakeAPIServer) requestCount() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	return f.requestTotal
}

func (f *fakeAPIServer) respond(pattern string, status int, body any) {
	f.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		requestBody, _ := io.ReadAll(r.Body)

		f.mutex.Lock()
		f.requestBody = requestBody
		f.mutex.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)

		_ = json.NewEncoder(w).Encode(body)
	})
}

func createConfigFile(t *testing.T, server, tokenURL string, token *oauth2.Token) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.json")
	config := cli.Config{
		Server:   server,
		Issuer:   "https://id.example.com",
		ClientID: exampleClientID,
		Audience: exampleAudience,
		TokenURL: tokenURL,
		Token:    token,
	}

	err := cli.SaveConfig(path, config)
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	return path
}

func exampleConfig() cli.Config {
	return cli.Config{
		Server:   "https://purelymask.example.com",
		Issuer:   "https://id.example.com",
		ClientID: exampleClientID,
		Audience: exampleAudience,
		Token:    exampleExpiredToken(),
	}
}

func exampleExpiredToken() *oauth2.Token {
	token := exampleToken()
	token.Expiry = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

	return token
}

func exampleToken() *oauth2.Token {
	return &oauth2.Token{
		AccessToken:  exampleAccessToken,
		TokenType:    "Bearer",
		RefreshToken: exampleRefreshToken,
		Expiry:       time.Now().Add(time.Hour),
	}
}

func fakeBrowser(authorizeURL string) error {
	response, err := http.Get(authorizeURL)
	if err != nil {
		return err
	}

	_ = response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("browser got status %d", response.StatusCode)
	}

	return nil
}

func mustRunCommand(t *testing.T, options cli.Options, arguments ...string) commandOutput {
	t.Helper()

	output, err := runCommand(options, arguments...)
	if err != nil {
		t.Fatalf("run %v: %v", arguments, err)
	}

	return output
}

func newFakeIdentityProvider(t *testing.T, refusal string) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		baseURL := "http://" + r.Host

		writeJSON(w, map[string]string{
			"issuer":                        baseURL,
			"authorization_endpoint":        baseURL + "/authorize",
			"token_endpoint":                baseURL + "/token",
			"device_authorization_endpoint": baseURL + "/device",
			"jwks_uri":                      baseURL + "/jwks",
		})
	})

	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		challenge := query.Get("code_challenge")

		isValid := query.Get("response_type") == "code" &&
			query.Get("client_id") == exampleClientID &&
			query.Get("scope") == exampleScope &&
			query.Get("code_challenge_method") == "S256" &&
			challenge != "" &&
			query.Get("resource") == exampleAudience &&
			query.Get("state") != ""

		redirect, err := url.Parse(query.Get("redirect_uri"))
		if !isValid || err != nil {
			http.Error(w, "invalid authorize request", http.StatusBadRequest)
			return
		}

		values := redirect.Query()
		values.Set("state", query.Get("state"))

		if refusal != "" {
			values.Set("error", refusal)
		} else {
			values.Set("code", exampleCode+"."+challenge)
		}

		redirect.RawQuery = values.Encode()

		http.Redirect(w, r, redirect.String(), http.StatusFound)
	})

	mux.HandleFunc("/device", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()

		isValid := err == nil &&
			r.Method == http.MethodPost &&
			r.PostForm.Get("client_id") == exampleClientID &&
			r.PostForm.Get("scope") == exampleScope &&
			r.PostForm.Get("resource") == exampleAudience

		if !isValid {
			http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
			return
		}

		baseURL := "http://" + r.Host

		writeJSON(w, map[string]any{
			"device_code":               exampleDeviceCode,
			"user_code":                 exampleUserCode,
			"verification_uri":          baseURL + "/activate",
			"verification_uri_complete": baseURL + "/activate?code=" + exampleUserCode,
			"expires_in":                600,
			"interval":                  1,
		})
	})

	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()

		if err == nil && r.PostForm.Get("grant_type") == "urn:ietf:params:oauth:grant-type:device_code" {
			isValid := r.PostForm.Get("client_id") == exampleClientID &&
				r.PostForm.Get("device_code") == exampleDeviceCode &&
				refusal == ""

			if !isValid {
				http.Error(w, `{"error":"access_denied"}`, http.StatusBadRequest)
				return
			}

			writeJSON(w, map[string]any{
				"access_token":  exampleAccessToken,
				"token_type":    "Bearer",
				"refresh_token": exampleRefreshToken,
				"expires_in":    3600,
			})

			return
		}

		if err == nil && r.PostForm.Get("grant_type") == "refresh_token" {
			isValid := r.PostForm.Get("client_id") == exampleClientID &&
				r.PostForm.Get("refresh_token") == exampleRefreshToken

			if !isValid {
				http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
				return
			}

			writeJSON(w, map[string]any{
				"access_token":  refreshedAccessToken,
				"token_type":    "Bearer",
				"refresh_token": refreshedRefreshToken,
				"expires_in":    3600,
			})

			return
		}

		code := r.PostForm.Get("code")
		_, challenge, _ := strings.Cut(code, ".")
		verifierHash := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))

		isValid := err == nil &&
			r.Method == http.MethodPost &&
			r.PostForm.Get("grant_type") == "authorization_code" &&
			r.PostForm.Get("client_id") == exampleClientID &&
			r.PostForm.Get("resource") == exampleAudience &&
			strings.HasPrefix(code, exampleCode+".") &&
			challenge == base64.RawURLEncoding.EncodeToString(verifierHash[:])

		if !isValid {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}

		writeJSON(w, map[string]any{
			"access_token":  exampleAccessToken,
			"token_type":    "Bearer",
			"refresh_token": exampleRefreshToken,
			"expires_in":    3600,
		})
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server
}

func newFakeLoginServer(t *testing.T, issuer string) *fakeAPIServer {
	t.Helper()

	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("GET /v1/oidc", http.StatusOK, map[string]string{
		"issuer":   issuer,
		"clientId": exampleClientID,
		"audience": exampleAudience,
	})

	return apiServer
}

func runCommand(options cli.Options, arguments ...string) (commandOutput, error) {
	return runCommandWithInput(options, "", arguments...)
}

func runCommandWithInput(options cli.Options, input string, arguments ...string) (commandOutput, error) {
	app := cli.New(options)

	var stdout, stderr bytes.Buffer

	app.Reader = strings.NewReader(input)
	app.Writer = &stdout
	app.ErrWriter = &stderr

	err := app.Run(context.Background(), append([]string{"purelymask"}, arguments...))

	return commandOutput{stdout: stdout.String(), stderr: stderr.String()}, err
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(body)
}
