package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/urfave/cli/v3"
)

func idOf(cmd *cli.Command) (int64, error) {
	text := cmd.StringArg("id")

	id, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("id must be a number, got %q", text)
	}

	return id, nil
}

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

	if !cmd.Bool("yes") {
		_, _ = fmt.Fprintf(cmd.Root().ErrWriter, "delete alias %d? it can't be undone [y/N]: ", aliasID)

		answer, _ := bufio.NewReader(cmd.Root().Reader).ReadString('\n')
		answer = strings.ToLower(strings.TrimSpace(answer))

		if answer != "y" && answer != "yes" {
			return errors.New("cancelled")
		}
	}

	return changeAlias(ctx, cmd, options, http.MethodDelete, "")
}
