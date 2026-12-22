package cli

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/mahyarmirrashed/purelymask/internal/version"
)

type Options struct {
	ConfigPath  string
	OpenBrowser func(url string) error
}

func New(options Options) *cli.Command {
	return &cli.Command{
		Name:    "purelymask",
		Usage:   "create disposable email masks",
		Version: version.Version,
		Commands: []*cli.Command{
			{
				Name: "login",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "server", Usage: "purelymaskd server url", Required: true},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return login(ctx, cmd, options)
				},
			},
			{
				Name: "logout",
				Action: func(_ context.Context, _ *cli.Command) error {
					return logout(options.ConfigPath)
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
