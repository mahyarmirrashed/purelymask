package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	defaultListenAddress = ":8080"
	listenAddressKey     = "PURELYMASK_LISTEN_ADDRESS"
	databasePathKey      = "PURELYMASK_DATABASE_PATH"
	purelymailTokenKey   = "PURELYMASK_PURELYMAIL_TOKEN"
	oidcIssuerKey        = "PURELYMASK_OIDC_ISSUER"
	oidcAudienceKey      = "PURELYMASK_OIDC_AUDIENCE"
	oidcClientIDKey      = "PURELYMASK_OIDC_CLIENT_ID"
)

type Config struct {
	ListenAddress   string
	DatabasePath    string
	PurelymailToken string
	OIDCIssuer      string
	OIDCAudience    string
	OIDCClientID    string
}

func Load() (Config, error) {
	settings := Config{
		ListenAddress:   os.Getenv(listenAddressKey),
		DatabasePath:    os.Getenv(databasePathKey),
		PurelymailToken: os.Getenv(purelymailTokenKey),
		OIDCIssuer:      os.Getenv(oidcIssuerKey),
		OIDCAudience:    os.Getenv(oidcAudienceKey),
		OIDCClientID:    os.Getenv(oidcClientIDKey),
	}

	if settings.ListenAddress == "" {
		settings.ListenAddress = defaultListenAddress
	}

	required := []struct{ key, value string }{
		{databasePathKey, settings.DatabasePath},
		{purelymailTokenKey, settings.PurelymailToken},
		{oidcIssuerKey, settings.OIDCIssuer},
		{oidcAudienceKey, settings.OIDCAudience},
		{oidcClientIDKey, settings.OIDCClientID},
	}

	var missing []string

	for _, variable := range required {
		if variable.value == "" {
			missing = append(missing, variable.key)
		}
	}

	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing environment variables: %s", strings.Join(missing, ", "))
	}

	return settings, nil
}
