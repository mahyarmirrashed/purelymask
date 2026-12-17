package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/mahyarmirrashed/purelymask/internal/version"
)

func main() {
	app := &cli.Command{
		Name:    "purelymask",
		Usage:   "create disposable email masks on your own domains",
		Version: version.Version,
	}

	err := app.Run(context.Background(), os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "purelymask:", err)
		os.Exit(1)
	}
}
