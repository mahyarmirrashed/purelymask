package config_test

import (
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/config"
)

const (
	listenAddressKey   = "PURELYMASK_LISTEN_ADDRESS"
	databasePathKey    = "PURELYMASK_DATABASE_PATH"
	purelymailTokenKey = "PURELYMASK_PURELYMAIL_TOKEN"
	oidcIssuerKey      = "PURELYMASK_OIDC_ISSUER"
	oidcAudienceKey    = "PURELYMASK_OIDC_AUDIENCE"
	oidcClientIDKey    = "PURELYMASK_OIDC_CLIENT_ID"

	exampleToken = "secret-token-value"
)

func TestLoad(t *testing.T) {
	setRequiredVariables(t)
	t.Setenv(listenAddressKey, "127.0.0.1:9000")

	got, err := config.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	want := config.Config{
		ListenAddress:   "127.0.0.1:9000",
		DatabasePath:    "purelymask.db",
		PurelymailToken: exampleToken,
		OIDCIssuer:      "https://id.example.com",
		OIDCAudience:    "https://purelymask.example.com",
		OIDCClientID:    "example-client-id",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadListensOnPort8080WhenNoAddressIsSet(t *testing.T) {
	setRequiredVariables(t)
	t.Setenv(listenAddressKey, "")

	got, err := config.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got.ListenAddress != ":8080" {
		t.Errorf("listen address = %q, want %q", got.ListenAddress, ":8080")
	}
}

func TestLoadRejectsAMissingRequiredVariable(t *testing.T) {
	for _, key := range []string{databasePathKey, purelymailTokenKey, oidcIssuerKey, oidcAudienceKey, oidcClientIDKey} {
		t.Run(key, func(t *testing.T) {
			setRequiredVariables(t)
			t.Setenv(key, "")

			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("error = %v, want one that names %s", err, key)
			}
		})
	}
}

func TestLoadNamesEveryMissingVariable(t *testing.T) {
	setRequiredVariables(t)
	t.Setenv(databasePathKey, "")
	t.Setenv(oidcIssuerKey, "")

	_, err := config.Load()
	if err == nil {
		t.Fatal("want an error, got nil")
	}

	for _, key := range []string{databasePathKey, oidcIssuerKey} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error = %q, want it to name %s", err, key)
		}
	}
}

func TestLoadErrorDoesNotContainTheToken(t *testing.T) {
	setRequiredVariables(t)
	t.Setenv(oidcIssuerKey, "")

	_, err := config.Load()
	if err == nil {
		t.Fatal("want an error, got nil")
	}

	if strings.Contains(err.Error(), exampleToken) {
		t.Errorf("error = %q, want it without the token", err)
	}
}

func setRequiredVariables(t *testing.T) {
	t.Helper()

	t.Setenv(databasePathKey, "purelymask.db")
	t.Setenv(purelymailTokenKey, exampleToken)
	t.Setenv(oidcIssuerKey, "https://id.example.com")
	t.Setenv(oidcAudienceKey, "https://purelymask.example.com")
	t.Setenv(oidcClientIDKey, "example-client-id")
}
