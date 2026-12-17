package main

import (
	"log/slog"
	"os"

	"github.com/mahyarmirrashed/purelymask/internal/api"
	"github.com/mahyarmirrashed/purelymask/internal/config"
)

func main() {
	listenAddress := config.Load().ListenAddress

	slog.Info("listening", "address", listenAddress)

	err := api.Serve(listenAddress, api.NewRouter())
	if err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
