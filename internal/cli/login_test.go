package cli_test

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestLoginStoresTheSettingsAndTheToken(t *testing.T) {
	identityProvider := newFakeIdentityProvider(t, "")
	server := newFakeLoginServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	mustRunCommand(t, cli.Options{ConfigPath: path, OpenBrowser: fakeBrowser}, "login", "--server", server.URL)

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
	server := newFakeLoginServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	var openedURL string

	openBrowser := func(authorizeURL string) error {
		openedURL = authorizeURL

		return fakeBrowser(authorizeURL)
	}

	output := mustRunCommand(t, cli.Options{ConfigPath: path, OpenBrowser: openBrowser}, "login", "--server", server.URL)

	if !strings.Contains(output.stderr, openedURL) {
		t.Errorf("printed %q, want it to hold %q", output.stderr, openedURL)
	}
}

func TestLoginRejectsAServerThatAnswersWithAnError(t *testing.T) {
	server := newFakeAPIServer(t, exampleAccessToken)
	server.respond("GET /v1/oidc", http.StatusInternalServerError, map[string]string{"error": "broken"})

	path := filepath.Join(t.TempDir(), "config.json")

	_, err := runCommand(cli.Options{ConfigPath: path, OpenBrowser: fakeBrowser}, "login", "--server", server.URL)
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestLoginStoresNothingWhenTheProviderRefusesTheLogin(t *testing.T) {
	identityProvider := newFakeIdentityProvider(t, "access_denied")
	server := newFakeLoginServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	_, err := runCommand(cli.Options{ConfigPath: path, OpenBrowser: fakeBrowser}, "login", "--server", server.URL)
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
	server := newFakeLoginServer(t, identityProvider.URL)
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

		return fakeBrowser(authorizeURL)
	}

	mustRunCommand(t, cli.Options{ConfigPath: path, OpenBrowser: openBrowser}, "login", "--server", server.URL)

	got, err := cli.LoadConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got.Token == nil || got.Token.AccessToken != exampleAccessToken {
		t.Errorf("token = %+v, want the one the provider issued", got.Token)
	}
}
