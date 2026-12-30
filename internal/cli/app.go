package cli

import (
	"context"
	"net/http"

	"github.com/urfave/cli/v3"

	"github.com/mahyarmirrashed/purelymask/internal/version"
)

type Options struct {
	ConfigPath  string
	OpenBrowser func(url string) error
}

func New(options Options) *cli.Command {
	return &cli.Command{
		Name:                  "purelymask",
		Usage:                 "create disposable email masks",
		Version:               version.Version,
		EnableShellCompletion: true,
		Commands: []*cli.Command{
			{
				Name: "aliases",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "show-deleted", Usage: "list deleted addresses too"},
				},
				Commands: []*cli.Command{
					{
						Name:      "delete",
						Arguments: []cli.Argument{&cli.StringArg{Name: "id", Required: true}},
						Flags: []cli.Flag{
							&cli.BoolFlag{Name: "yes", Aliases: []string{"y"}, Usage: "delete without asking"},
						},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return deleteAlias(ctx, cmd, options)
						},
					},
					{
						Name:      "disable",
						Arguments: []cli.Argument{&cli.StringArg{Name: "id", Required: true}},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return changeAlias(ctx, cmd, options, http.MethodPost, "/disable")
						},
					},
					{
						Name:      "enable",
						Arguments: []cli.Argument{&cli.StringArg{Name: "id", Required: true}},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return changeAlias(ctx, cmd, options, http.MethodPost, "/enable")
						},
					},
					{
						Name: "list",
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return list(ctx, cmd, options)
						},
					},
					{
						Name: "new",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "domain", Usage: "domain of the address"},
							&cli.StringFlag{Name: "site", Usage: "site the address is for"},
							&cli.StringFlag{Name: "destination", Usage: "mailbox the address forwards to"},
							&cli.StringFlag{Name: "mode", Usage: "random, words or site"},
							&cli.StringFlag{Name: "note", Usage: "note about the address"},
						},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return createAlias(ctx, cmd, options)
						},
					},
					{
						Name:      "update",
						Arguments: []cli.Argument{&cli.StringArg{Name: "id", Required: true}},
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "note", Usage: "note about the address", Required: true},
						},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return updateAlias(ctx, cmd, options)
						},
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return list(ctx, cmd, options)
				},
			},
			{
				Name: "domains",
				Commands: []*cli.Command{
					{
						Name:      "approve",
						Arguments: []cli.Argument{&cli.StringArg{Name: "name", Required: true}},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return changeDomain(ctx, cmd, options, http.MethodPut)
						},
						ShellComplete: func(ctx context.Context, cmd *cli.Command) {
							completeUnapprovedDomains(ctx, cmd, options)
						},
					},
					{
						Name: "list",
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return listDomains(ctx, cmd, options)
						},
					},
					{
						Name:      "unapprove",
						Arguments: []cli.Argument{&cli.StringArg{Name: "name", Required: true}},
						Flags: []cli.Flag{
							&cli.BoolFlag{Name: "yes", Aliases: []string{"y"}, Usage: "unapprove without asking"},
						},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return unapproveDomain(ctx, cmd, options)
						},
						ShellComplete: func(ctx context.Context, cmd *cli.Command) {
							completeApprovedDomains(ctx, cmd, options)
						},
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return listDomains(ctx, cmd, options)
				},
			},
			{
				Name: "login",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "server", Usage: "purelymaskd server url", Required: true},
					&cli.BoolFlag{Name: "device", Usage: "log in with a code on another device"},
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
			{
				Name: "me",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "destination", Usage: "set the default destination"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return me(ctx, cmd, options)
				},
			},
			{
				Name: "new",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "domain", Usage: "domain of the address"},
					&cli.StringFlag{Name: "site", Usage: "site the address is for"},
					&cli.StringFlag{Name: "destination", Usage: "mailbox the address forwards to"},
					&cli.StringFlag{Name: "mode", Usage: "random, words or site"},
					&cli.StringFlag{Name: "note", Usage: "note about the address"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return createAlias(ctx, cmd, options)
				},
			},
			{
				Name: "users",
				Commands: []*cli.Command{
					{
						Name:      "disable",
						Arguments: []cli.Argument{&cli.StringArg{Name: "id", Required: true}},
						Flags: []cli.Flag{
							&cli.BoolFlag{Name: "yes", Aliases: []string{"y"}, Usage: "disable without asking"},
						},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return disableUser(ctx, cmd, options)
						},
					},
					{
						Name:      "enable",
						Arguments: []cli.Argument{&cli.StringArg{Name: "id", Required: true}},
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return enableUser(ctx, cmd, options)
						},
					},
					{
						Name: "list",
						Action: func(ctx context.Context, cmd *cli.Command) error {
							return listUsers(ctx, cmd, options)
						},
					},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return listUsers(ctx, cmd, options)
				},
			},
		},
	}
}
