package cli

import (
	"context"
	"fmt"
	"net/http"

	"github.com/urfave/cli/v3"
)

type createAliasRequest struct {
	Domain      string `json:"domain,omitempty"`
	Mode        string `json:"mode,omitempty"`
	Site        string `json:"site,omitempty"`
	Note        string `json:"note,omitempty"`
	Destination string `json:"destination,omitempty"`
}

func createAlias(ctx context.Context, cmd *cli.Command, options Options) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	request := createAliasRequest{
		Domain:      cmd.String("domain"),
		Mode:        cmd.String("mode"),
		Site:        cmd.String("site"),
		Note:        cmd.String("note"),
		Destination: cmd.String("destination"),
	}

	var alias aliasResponse

	err = apiClient.do(ctx, http.MethodPost, "v1/aliases", request, &alias)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(cmd.Root().Writer, alias.Address)

	return nil
}
