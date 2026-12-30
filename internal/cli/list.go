package cli

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/urfave/cli/v3"
)

func list(ctx context.Context, cmd *cli.Command, options Options) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	var aliases []aliasResponse

	err = apiClient.do(ctx, http.MethodGet, "v1/aliases", nil, &aliases)
	if err != nil {
		return err
	}

	if cmd.Bool("show-deleted") {
		var deleted []aliasResponse

		err = apiClient.do(ctx, http.MethodGet, "v1/aliases?state=deleted", nil, &deleted)
		if err != nil {
			return err
		}

		aliases = append(aliases, deleted...)

		slices.SortFunc(aliases, func(a, b aliasResponse) int { return cmp.Compare(a.ID, b.ID) })
	}

	for _, alias := range aliases {
		_, _ = fmt.Fprintf(cmd.Root().Writer, "%d\t%s\t%s\t%s\t%s\n",
			alias.ID, alias.Address, alias.State, alias.Site, alias.Note)
	}

	return nil
}
