package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
	"golang.org/x/oauth2"
)

func deviceToken(
	ctx context.Context,
	cmd *cli.Command,
	oauthConfig oauth2.Config,
	audience oauth2.AuthCodeOption,
) (*oauth2.Token, error) {
	deviceAuth, err := oauthConfig.DeviceAuth(ctx, audience)
	if err != nil {
		return nil, fmt.Errorf("start device login: %w", err)
	}

	verificationURL := deviceAuth.VerificationURIComplete
	if verificationURL == "" {
		verificationURL = deviceAuth.VerificationURI
	}

	_, _ = fmt.Fprintf(cmd.Root().ErrWriter,
		"open this url to log in:\n%s\nthe code is %s\n", verificationURL, deviceAuth.UserCode)

	token, err := oauthConfig.DeviceAccessToken(ctx, deviceAuth)
	if err != nil {
		return nil, fmt.Errorf("wait for device login: %w", err)
	}

	return token, nil
}
