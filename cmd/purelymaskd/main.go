package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/mahyarmirrashed/purelymask/dashboard"
	"github.com/mahyarmirrashed/purelymask/internal/api"
	"github.com/mahyarmirrashed/purelymask/internal/auth"
	"github.com/mahyarmirrashed/purelymask/internal/config"
	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func main() {
	err := run()
	if err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()

	settings, err := config.Load()
	if err != nil {
		return err
	}

	database, err := store.Open(ctx, settings.DatabasePath)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}

	defer func() { _ = database.Close() }()

	err = database.Migrate(ctx)
	if err != nil {
		return fmt.Errorf("migrate store: %w", err)
	}

	purelymailClient := purelymail.New(purelymail.DefaultBaseURL, settings.PurelymailToken)
	aliasService := service.New(database, purelymailClient, service.CryptoRNG)

	authenticator, err := auth.New(ctx, settings.OIDCIssuer, settings.OIDCAudience, database)
	if err != nil {
		return fmt.Errorf("create authenticator: %w", err)
	}

	oidcSettings := api.OIDCSettings{
		Issuer:   settings.OIDCIssuer,
		ClientID: settings.OIDCClientID,
		Audience: settings.OIDCAudience,
	}

	repaired, err := aliasService.Reconcile(ctx)
	if err != nil {
		slog.Error("reconcile failed", "err", err)
	} else {
		slog.Info("reconciled", "repaired", len(repaired))
	}

	dashboardFiles, err := dashboard.Files()
	if err != nil {
		slog.Warn("serving no dashboard", "err", err)
	}

	router := api.NewRouter(authenticator, aliasService, oidcSettings, dashboardFiles, slog.Default())

	slog.Info("listening", "address", settings.ListenAddress)

	return api.Serve(settings.ListenAddress, router)
}
