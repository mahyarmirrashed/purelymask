package cli_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestLoginWithDeviceStoresTheSettingsAndTheToken(t *testing.T) {
	t.Parallel()

	identityProvider := newFakeIdentityProvider(t, "")
	server := newFakeLoginServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	mustRunCommand(t, cli.Options{ConfigPath: path}, "login", "--device", "--server", server.URL)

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

func TestLoginWithDevicePrintsTheVerificationURLAndCodeInsteadOfOpeningABrowser(t *testing.T) {
	t.Parallel()

	identityProvider := newFakeIdentityProvider(t, "")
	server := newFakeLoginServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	openBrowser := func(string) error {
		t.Error("opened a browser, want none")

		return nil
	}

	output := mustRunCommand(t, cli.Options{ConfigPath: path, OpenBrowser: openBrowser},
		"login", "--device", "--server", server.URL)

	if !strings.Contains(output.stderr, identityProvider.URL+"/activate") {
		t.Errorf("stderr = %q, want it to hold the verification url", output.stderr)
	}

	if !strings.Contains(output.stderr, exampleUserCode) {
		t.Errorf("stderr = %q, want it to hold the user code", output.stderr)
	}
}

func TestLoginWithDeviceStoresNothingWhenTheProviderRefusesTheLogin(t *testing.T) {
	t.Parallel()

	identityProvider := newFakeIdentityProvider(t, "access_denied")
	server := newFakeLoginServer(t, identityProvider.URL)
	path := filepath.Join(t.TempDir(), "config.json")

	_, err := runCommand(cli.Options{ConfigPath: path}, "login", "--device", "--server", server.URL)
	if err == nil {
		t.Error("want an error, got nil")
	}

	_, err = os.Stat(path)
	if !os.IsNotExist(err) {
		t.Errorf("stat error = %v, want a missing file", err)
	}
}
