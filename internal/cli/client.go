package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/oauth2"
)

var ErrLoginRequired = errors.New("login required: run purelymask login")

type aliasResponse struct {
	ID      int64  `json:"id"`
	Address string `json:"address"`
	Site    string `json:"site"`
	Note    string `json:"note"`
	State   string `json:"state"`
}

type aliasWithOwnerResponse struct {
	aliasResponse

	OwnerID       int64  `json:"ownerId"`
	OwnerUsername string `json:"ownerUsername"`
}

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

func (c *client) do(ctx context.Context, method, path string, requestBody, result any) error {
	path, query, _ := strings.Cut(path, "?")

	requestURL, err := url.JoinPath(c.server, path)
	if err != nil {
		return fmt.Errorf("build url: %w", err)
	}

	var body io.Reader

	if requestBody != nil {
		data, err := json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}

		body = bytes.NewReader(data)
	}

	request, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	request.URL.RawQuery = query
	request.Header.Set("Authorization", "Bearer "+c.accessToken)

	if requestBody != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("request %s: %w", path, err)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		var errorBody struct {
			Error string `json:"error"`
		}

		_ = json.NewDecoder(response.Body).Decode(&errorBody)

		message := errorBody.Error
		if message == "" {
			message = http.StatusText(response.StatusCode)
		}

		return errors.New(message)
	}

	if result == nil {
		return nil
	}

	err = json.NewDecoder(response.Body).Decode(result)
	if err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	return nil
}
