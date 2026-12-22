package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"golang.org/x/oauth2"
)

var ErrLoginRequired = errors.New("login required: run purelymask login")

type client struct {
	server      string
	accessToken string
	httpClient  *http.Client
}

func newClient(ctx context.Context, configPath string) (*client, error) {
	config, err := LoadConfig(configPath)
	if err != nil {
		return nil, err
	}

	if config.Token == nil {
		return nil, ErrLoginRequired
	}

	httpClient := &http.Client{Timeout: requestTimeout}
	tokenContext := context.WithValue(ctx, oauth2.HTTPClient, httpClient)

	oauthConfig := oauth2.Config{
		ClientID: config.ClientID,
		Endpoint: oauth2.Endpoint{TokenURL: config.TokenURL, AuthStyle: oauth2.AuthStyleInParams},
	}

	// Returns the stored token, or a refreshed one when it has expired
	token, err := oauthConfig.TokenSource(tokenContext, config.Token).Token()

	var retrieveError *oauth2.RetrieveError
	if errors.As(err, &retrieveError) {
		return nil, ErrLoginRequired
	}

	if err != nil {
		return nil, fmt.Errorf("refresh token: %w", err)
	}

	// The provider rotates refresh tokens, so a refreshed token must be saved at once
	if token.AccessToken != config.Token.AccessToken {
		config.Token = token

		err = SaveConfig(configPath, config)
		if err != nil {
			return nil, fmt.Errorf("save refreshed token: %w", err)
		}
	}

	return &client{server: config.Server, accessToken: token.AccessToken, httpClient: httpClient}, nil
}

func (c *client) get(ctx context.Context, path string, result any) error {
	requestURL, err := url.JoinPath(c.server, path)
	if err != nil {
		return fmt.Errorf("build url: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.accessToken)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("get %s: %w", path, err)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		var body struct {
			Error string `json:"error"`
		}

		_ = json.NewDecoder(response.Body).Decode(&body)

		message := body.Error
		if message == "" {
			message = http.StatusText(response.StatusCode)
		}

		return fmt.Errorf("%s (status %d)", message, response.StatusCode)
	}

	err = json.NewDecoder(response.Body).Decode(result)
	if err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	return nil
}
