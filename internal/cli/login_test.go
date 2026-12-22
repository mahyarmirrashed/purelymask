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
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

const (
	exampleClientID     = "example-client-id"
	exampleAudience     = "https://purelymask.example.com"
	exampleCode         = "example-code"
	exampleAccessToken  = "example-access-token"
	exampleRefreshToken = "example-refresh-token"
)

func TestLoginStoresTheSettingsAndTheToken(t *testing.T) {
	identityProvider := newFakeIdentityProvider(t, "")
	server := newFakeServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	err := runLogin(path, followLink, io.Discard, "login", "--server", server.URL)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	got, err := cli.LoadConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	token := got.Token
	if token == nil {
		t.Fatal("token = nil, want one")
	}

	if token.AccessToken != exampleAccessToken || token.RefreshToken != exampleRefreshToken {
		t.Errorf("token = %+v, want the access and refresh tokens the provider issued", token)
	}

	if !token.Expiry.After(time.Now()) {
		t.Errorf("expiry = %v, want a time in the future", token.Expiry)
	}

	got.Token = nil
	want := cli.Config{
		Server:   server.URL,
		Issuer:   identityProvider.URL,
		ClientID: exampleClientID,
		Audience: exampleAudience,
		TokenURL: identityProvider.URL + "/token",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("config = %+v, want %+v", got, want)
	}
}

func TestLoginPrintsTheAuthorizeURLToStandardError(t *testing.T) {
	identityProvider := newFakeIdentityProvider(t, "")
	server := newFakeServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	var openedURL string

	var printed bytes.Buffer

	openBrowser := func(authorizeURL string) error {
		openedURL = authorizeURL

		return followLink(authorizeURL)
	}

	err := runLogin(path, openBrowser, &printed, "login", "--server", server.URL)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	if !strings.Contains(printed.String(), openedURL) {
		t.Errorf("printed %q, want it to hold %q", printed.String(), openedURL)
	}
}

func TestLoginRejectsAServerThatAnswersWithAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "broken", http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	path := filepath.Join(t.TempDir(), "config.json")

	err := runLogin(path, followLink, io.Discard, "login", "--server", server.URL)
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestLoginStoresNothingWhenTheProviderRefusesTheLogin(t *testing.T) {
	identityProvider := newFakeIdentityProvider(t, "access_denied")
	server := newFakeServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	err := runLogin(path, followLink, io.Discard, "login", "--server", server.URL)
	if err == nil {
		t.Error("want an error, got nil")
	}

	_, err = os.Stat(path)
	if !os.IsNotExist(err) {
		t.Errorf("stat error = %v, want a missing file", err)
	}
}

func TestLoginIgnoresACallbackWithTheWrongState(t *testing.T) {
	identityProvider := newFakeIdentityProvider(t, "")
	server := newFakeServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	openBrowser := func(authorizeURL string) error {
		parsed, err := url.Parse(authorizeURL)
		if err != nil {
			return err
		}

		forged := parsed.Query().Get("redirect_uri") + "?state=wrong&code=forged"

		response, err := http.Get(forged)
		if err != nil {
			return err
		}

		_ = response.Body.Close()

		if response.StatusCode != http.StatusBadRequest {
			return fmt.Errorf("forged callback got status %d, want %d", response.StatusCode, http.StatusBadRequest)
		}

		return followLink(authorizeURL)
	}

	err := runLogin(path, openBrowser, io.Discard, "login", "--server", server.URL)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	got, err := cli.LoadConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got.Token == nil || got.Token.AccessToken != exampleAccessToken {
		t.Errorf("token = %+v, want the one the provider issued", got.Token)
	}
}

func followLink(authorizeURL string) error {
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

func newFakeIdentityProvider(t *testing.T, refusal string) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		baseURL := "http://" + r.Host

		writeTestJSON(w, map[string]string{
			"issuer":                 baseURL,
			"authorization_endpoint": baseURL + "/authorize",
			"token_endpoint":         baseURL + "/token",
			"jwks_uri":               baseURL + "/jwks",
		})
	})

	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		challenge := query.Get("code_challenge")

		isValid := query.Get("response_type") == "code" &&
			query.Get("client_id") == exampleClientID &&
			query.Get("scope") == "openid" &&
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

	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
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

		writeTestJSON(w, map[string]any{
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

func newFakeServer(t *testing.T, issuer string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/oidc" {
			http.NotFound(w, r)
			return
		}

		writeTestJSON(w, map[string]string{
			"issuer":   issuer,
			"clientId": exampleClientID,
			"audience": exampleAudience,
		})
	}))
	t.Cleanup(server.Close)

	return server
}

func runLogin(configPath string, openBrowser func(string) error, errorWriter io.Writer, arguments ...string) error {
	app := cli.New(cli.Options{ConfigPath: configPath, OpenBrowser: openBrowser})
	app.ErrWriter = errorWriter

	return app.Run(context.Background(), append([]string{"purelymask"}, arguments...))
}

func writeTestJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(body)
}
