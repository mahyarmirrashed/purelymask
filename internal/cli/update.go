package cli

import (
	"context"
	"fmt"
	"net/http"

	"github.com/urfave/cli/v3"
)

func updateAlias(ctx context.Context, cmd *cli.Command, options Options) error {
	aliasID, err := aliasIDOf(cmd)
	if err != nil {
		return err
	}

	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	path := fmt.Sprintf("v1/aliases/%d", aliasID)
	request := map[string]string{"note": cmd.String("note")}

	return apiClient.do(ctx, http.MethodPatch, path, request, nil)
}
