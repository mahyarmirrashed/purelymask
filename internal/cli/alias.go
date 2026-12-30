package cli

import (
	"context"
	"fmt"
	"net/http"

	"github.com/urfave/cli/v3"
)

func changeAlias(ctx context.Context, cmd *cli.Command, options Options, method, pathSuffix string) error {
	aliasID, err := idOf(cmd)
	if err != nil {
		return err
	}

	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	path := fmt.Sprintf("v1/aliases/%d%s", aliasID, pathSuffix)

	return apiClient.do(ctx, method, path, nil, nil)
}

func deleteAlias(ctx context.Context, cmd *cli.Command, options Options) error {
	aliasID, err := idOf(cmd)
	if err != nil {
		return err
	}

	err = confirm(cmd, fmt.Sprintf("delete alias %d? it can't be undone", aliasID))
	if err != nil {
		return err
	}

	return changeAlias(ctx, cmd, options, http.MethodDelete, "")
}
