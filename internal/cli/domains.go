package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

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

func completeApprovedDomains(ctx context.Context, cmd *cli.Command, options Options) {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return
	}

	approved, err := fetchDomainNames(ctx, apiClient, "v1/domains")
	if err != nil {
		return
	}

	for _, name := range approved {
		_, _ = fmt.Fprintln(cmd.Root().Writer, name)
	}
}

func completeUnapprovedDomains(ctx context.Context, cmd *cli.Command, options Options) {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return
	}

	approved, err := fetchDomainNames(ctx, apiClient, "v1/domains")
	if err != nil {
		return
	}

	listed, err := fetchDomainNames(ctx, apiClient, "v1/admin/domains")
	if err != nil {
		return
	}

	for _, name := range listed {
		if !slices.Contains(approved, strings.ToLower(name)) {
			_, _ = fmt.Fprintln(cmd.Root().Writer, name)
		}
	}
}

func fetchDomainNames(ctx context.Context, apiClient *client, path string) ([]string, error) {
	var domains []struct {
		Name string `json:"name"`
	}

	err := apiClient.do(ctx, http.MethodGet, path, nil, &domains)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(domains))
	for _, domain := range domains {
		names = append(names, domain.Name)
	}

	return names, nil
}

func listDomains(ctx context.Context, cmd *cli.Command, options Options) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	names, err := fetchDomainNames(ctx, apiClient, "v1/domains")
	if err != nil {
		return err
	}

	for _, name := range names {
		_, _ = fmt.Fprintln(cmd.Root().Writer, name)
	}

	return nil
}

func unapproveDomain(ctx context.Context, cmd *cli.Command, options Options) error {
	if !cmd.Bool("yes") {
		_, _ = fmt.Fprintf(cmd.Root().ErrWriter,
			"unapprove %s? this disables every alias on it [y/N]: ", cmd.StringArg("name"))

		answer, _ := bufio.NewReader(cmd.Root().Reader).ReadString('\n')
		answer = strings.ToLower(strings.TrimSpace(answer))

		if answer != "y" && answer != "yes" {
			return errors.New("cancelled")
		}
	}

	return changeDomain(ctx, cmd, options, http.MethodDelete)
}
