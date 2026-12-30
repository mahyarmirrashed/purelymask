package cli

import (
	"context"
	"fmt"
	"net/http"

	"github.com/urfave/cli/v3"
)

const adminRole = "admin"

type meResponse struct {
	Role               string `json:"role"`
	DefaultDestination string `json:"defaultDestination"`
}

func me(ctx context.Context, cmd *cli.Command, options Options) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	var response meResponse

	if cmd.IsSet("destination") {
		request := map[string]string{"defaultDestination": cmd.String("destination")}
		err = apiClient.do(ctx, http.MethodPatch, "v1/me", request, &response)
	} else {
		err = apiClient.do(ctx, http.MethodGet, "v1/me", nil, &response)
	}

	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(cmd.Root().Writer, "%s\t%s\n", response.Role, response.DefaultDestination)

	return nil
}
