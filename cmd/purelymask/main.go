package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func main() {
	err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "purelymask:", err)
		os.Exit(1)
	}
}

func run() error {
	configPath, err := cli.ConfigPath()
	if err != nil {
		return err
	}

	return cli.New(cli.Options{ConfigPath: configPath, OpenBrowser: cli.OpenBrowser}).Run(context.Background(), os.Args)
}
