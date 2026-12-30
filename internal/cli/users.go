package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"text/tabwriter"

	"github.com/urfave/cli/v3"
)

func changeUser(ctx context.Context, cmd *cli.Command, options Options, pathSuffix string) error {
	userID, err := idOf(cmd)
	if err != nil {
		return err
	}

	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	path := fmt.Sprintf("v1/admin/users/%d%s", userID, pathSuffix)

	return apiClient.do(ctx, http.MethodPost, path, nil, nil)
}

func disableUser(ctx context.Context, cmd *cli.Command, options Options) error {
	userID, err := idOf(cmd)
	if err != nil {
		return err
	}

	if !cmd.Bool("yes") {
		_, _ = fmt.Fprintf(cmd.Root().ErrWriter,
			"disable user %d? this disables all their aliases [y/N]: ", userID)

		answer, _ := bufio.NewReader(cmd.Root().Reader).ReadString('\n')
		answer = strings.ToLower(strings.TrimSpace(answer))

		if answer != "y" && answer != "yes" {
			return errors.New("cancelled")
		}
	}

	return changeUser(ctx, cmd, options, "/disable")
}

func enableUser(ctx context.Context, cmd *cli.Command, options Options) error {
	return changeUser(ctx, cmd, options, "/enable")
}

func listUsers(ctx context.Context, cmd *cli.Command, options Options) error {
	apiClient, err := newClient(ctx, options.ConfigPath)
	if err != nil {
		return err
	}

	var users []struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
		Role     string `json:"role"`
		State    string `json:"state"`
	}

	err = apiClient.do(ctx, http.MethodGet, "v1/admin/users", nil, &users)
	if err != nil {
		return err
	}

	table := tabwriter.NewWriter(cmd.Root().Writer, 0, 0, columnPadding, ' ', 0)

	for _, user := range users {
		username := user.Username
		if username == "" {
			username = fmt.Sprintf("user %d", user.ID)
		}

		_, _ = fmt.Fprintf(table, "%d\t%s\t%s\t%s\n", user.ID, username, user.Role, user.State)
	}

	return table.Flush()
}
