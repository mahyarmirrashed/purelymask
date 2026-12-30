package cli

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/urfave/cli/v3"
)

func confirm(cmd *cli.Command, question string) error {
	if cmd.Bool("yes") {
		return nil
	}

	_, _ = fmt.Fprintf(cmd.Root().ErrWriter, "%s [y/N]: ", question)

	answer, _ := bufio.NewReader(cmd.Root().Reader).ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))

	if answer != "y" && answer != "yes" {
		return errors.New("cancelled")
	}

	return nil
}

func idOf(cmd *cli.Command) (int64, error) {
	text := cmd.StringArg("id")

	id, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("id must be a number, got %q", text)
	}

	return id, nil
}
