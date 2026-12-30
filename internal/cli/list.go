package cli

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"text/tabwriter"

	"github.com/urfave/cli/v3"
)

const columnPadding = 2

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

	table := tabwriter.NewWriter(cmd.Root().Writer, 0, 0, columnPadding, ' ', 0)

	for _, alias := range aliases {
		_, _ = fmt.Fprintf(table, "%d\t%s\t%s\t%s\t%s\n",
			alias.ID, alias.Address, alias.State, alias.Site, alias.Note)
	}

	return table.Flush()
}
