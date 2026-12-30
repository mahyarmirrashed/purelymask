package cli

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/urfave/cli/v3"
)

const columnPadding = 2

func list(ctx context.Context, cmd *cli.Command, options Options) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	// Admin sees every user's aliases
	// Users only see their aliases
	var me meResponse

	err = apiClient.do(ctx, http.MethodGet, "v1/me", nil, &me)
	if err != nil {
		return err
	}

	isAdmin := me.Role == adminRole

	path := "v1/aliases"
	if isAdmin {
		path = "v1/admin/aliases"
	}

	var aliases []aliasWithOwnerResponse

	err = apiClient.do(ctx, http.MethodGet, path, nil, &aliases)
	if err != nil {
		return err
	}

	if cmd.Bool("show-deleted") {
		var deleted []aliasWithOwnerResponse

		err = apiClient.do(ctx, http.MethodGet, path+"?state=deleted", nil, &deleted)
		if err != nil {
			return err
		}

		aliases = append(aliases, deleted...)

		slices.SortFunc(aliases, func(a, b aliasWithOwnerResponse) int { return cmp.Compare(a.ID, b.ID) })
	}

	table := tabwriter.NewWriter(cmd.Root().Writer, 0, 0, columnPadding, ' ', 0)

	for _, alias := range aliases {
		fields := []string{strconv.FormatInt(alias.ID, 10)}
		if isAdmin {
			fields = append(fields, userLabel(alias.OwnerUsername, alias.OwnerID))
		}

		fields = append(fields, alias.Address, alias.State, alias.Site, alias.Note)

		_, _ = fmt.Fprintln(table, strings.Join(fields, "\t"))
	}

	return table.Flush()
}
