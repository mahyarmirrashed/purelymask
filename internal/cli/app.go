package cli

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/mahyarmirrashed/purelymask/internal/version"
)

func New(configPath string) *cli.Command {
	return &cli.Command{
		Name:    "purelymask",
		Usage:   "create disposable email masks",
		Version: version.Version,
		Commands: []*cli.Command{
			{
				Name: "logout",
				Action: func(_ context.Context, _ *cli.Command) error {
					return logout(configPath)
				},
			},
		},
	}
}

func logout(configPath string) error {
	config, err := LoadConfig(configPath)
	if err != nil {
		return err
	}

	if config.Token == nil {
		return nil
	}

	config.Token = nil

	return SaveConfig(configPath, config)
}
