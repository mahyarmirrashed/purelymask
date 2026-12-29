package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/urfave/cli/v3"
	"golang.org/x/oauth2"
)

const (
	callbackPath    = "/callback"
	requestTimeout  = 30 * time.Second
	shutdownTimeout = 5 * time.Second
)

type oidcSettings struct {
	Issuer   string `json:"issuer"`
	ClientID string `json:"clientId"`
	Audience string `json:"audience"`
}

type callbackResult struct {
	code string
	err  error
}

func browserToken(
	ctx context.Context,
	cmd *cli.Command,
	options Options,
	oauthConfig oauth2.Config,
	audience oauth2.AuthCodeOption,
) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen for the redirect: %w", err)
	}

	oauthConfig.RedirectURL = "http://" + listener.Addr().String() + callbackPath

	verifier := oauth2.GenerateVerifier()
	state := oauth2.GenerateVerifier()
	authorizeURL := oauthConfig.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), audience)

	code, err := receiveCode(ctx, listener, state, func() error {
		_, _ = fmt.Fprintf(cmd.Root().ErrWriter, "open this url to log in:\n%s\n", authorizeURL)

		if options.OpenBrowser == nil {
			return nil
		}

		err := options.OpenBrowser(authorizeURL)
		if err != nil {
			return fmt.Errorf("open browser: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	token, err := oauthConfig.Exchange(ctx, code, oauth2.VerifierOption(verifier), audience)
	if err != nil {
		return nil, fmt.Errorf("exchange code for token: %w", err)
	}

	return token, nil
}

func fetchOIDCSettings(ctx context.Context, server string) (oidcSettings, error) {
	settingsURL, err := url.JoinPath(server, "v1", "oidc")
	if err != nil {
		return oidcSettings{}, fmt.Errorf("build settings url: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, settingsURL, nil)
	if err != nil {
		return oidcSettings{}, fmt.Errorf("build settings request: %w", err)
	}

	client := &http.Client{Timeout: requestTimeout}

	response, err := client.Do(request)
	if err != nil {
		return oidcSettings{}, fmt.Errorf("get oidc settings: %w", err)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return oidcSettings{}, fmt.Errorf("get oidc settings: status %d", response.StatusCode)
	}

	var settings oidcSettings

	err = json.NewDecoder(response.Body).Decode(&settings)
	if err != nil {
		return oidcSettings{}, fmt.Errorf("parse oidc settings: %w", err)
	}

	return settings, nil
}

func login(ctx context.Context, cmd *cli.Command, options Options) error {
	server := cmd.String("server")

	settings, err := fetchOIDCSettings(ctx, server)
	if err != nil {
		return err
	}

	provider, err := oidc.NewProvider(ctx, settings.Issuer)
	if err != nil {
		return fmt.Errorf("discover identity provider: %w", err)
	}

	// A public client has no secret, so send the client id in the request body
	endpoint := provider.Endpoint()
	endpoint.AuthStyle = oauth2.AuthStyleInParams

	oauthConfig := oauth2.Config{
		ClientID: settings.ClientID,
		Endpoint: endpoint,
		Scopes:   []string{oidc.ScopeOpenID, "profile"},
	}

	audience := oauth2.SetAuthURLParam("resource", settings.Audience)

	var token *oauth2.Token

	if cmd.Bool("device") {
		token, err = deviceToken(ctx, cmd, oauthConfig, audience)
	} else {
		token, err = browserToken(ctx, cmd, options, oauthConfig, audience)
	}

	if err != nil {
		return err
	}

	return SaveConfig(options.ConfigPath, Config{
		Server:   server,
		Issuer:   settings.Issuer,
		ClientID: settings.ClientID,
		Audience: settings.Audience,
		TokenURL: endpoint.TokenURL,
		Token:    token,
	})
}

func receiveCode(ctx context.Context, listener net.Listener, state string, ready func() error) (string, error) {
	results := make(chan callbackResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

		if query.Get("state") != state {
			http.Error(w, "unexpected state", http.StatusBadRequest)
			return
		}

		var result callbackResult

		switch {
		case query.Get("error") != "":
			result.err = fmt.Errorf("identity provider refused the login: %s", query.Get("error"))
		case query.Get("code") == "":
			http.Error(w, "missing code", http.StatusBadRequest)
			return
		default:
			result.code = query.Get("code")
		}

		_, _ = fmt.Fprintln(w, "you can close this tab")

		select {
		case results <- result:
		default:
		}
	})

	server := &http.Server{Handler: mux}

	go func() { _ = server.Serve(listener) }()

	defer func() {
		shutdownContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()

		_ = server.Shutdown(shutdownContext)
	}()

	err := ready()
	if err != nil {
		return "", err
	}

	select {
	case result := <-results:
		return result.code, result.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
