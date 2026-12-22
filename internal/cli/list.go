package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

type aliasResponse struct {
	ID      int64  `json:"id"`
	Address string `json:"address"`
	Site    string `json:"site"`
	Note    string `json:"note"`
	State   string `json:"state"`
}

func list(ctx context.Context, cmd *cli.Command, options Options) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	var aliases []aliasResponse

	err = apiClient.get(ctx, "v1/aliases", &aliases)
	if err != nil {
		return err
	}

	for _, alias := range aliases {
		_, _ = fmt.Fprintf(cmd.Root().Writer, "%d\t%s\t%s\t%s\t%s\n",
			alias.ID, alias.Address, alias.State, alias.Site, alias.Note)
	}

	return nil
}
