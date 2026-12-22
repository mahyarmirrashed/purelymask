package cli

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/urfave/cli/v3"
)

func changeDomain(ctx context.Context, cmd *cli.Command, options Options, method string) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	path := "v1/domains/" + url.PathEscape(cmd.StringArg("name"))

	return apiClient.do(ctx, method, path, nil, nil)
}

func listDomains(ctx context.Context, cmd *cli.Command, options Options) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	var domains []struct {
		Name string `json:"name"`
	}

	err = apiClient.do(ctx, http.MethodGet, "v1/domains", nil, &domains)
	if err != nil {
		return err
	}

	for _, domain := range domains {
		_, _ = fmt.Fprintln(cmd.Root().Writer, domain.Name)
	}

	return nil
}
