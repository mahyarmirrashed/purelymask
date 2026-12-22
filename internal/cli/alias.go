package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func changeAlias(ctx context.Context, cmd *cli.Command, options Options, method, pathSuffix string) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	path := fmt.Sprintf("v1/aliases/%d%s", cmd.Int64Arg("id"), pathSuffix)

	return apiClient.do(ctx, method, path, nil, nil)
}
