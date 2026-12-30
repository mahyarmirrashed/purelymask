package api

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

const maxBodyBytes = 4 << 10

type Authenticator interface {
	Authenticate(ctx context.Context, accessToken string) (store.User, error)
}

type Service interface {
	ApproveDomain(ctx context.Context, user store.User, domain string) error
	CreateAlias(ctx context.Context, user store.User, params service.CreateParams) (store.Alias, error)
	DeleteAlias(ctx context.Context, user store.User, aliasID int64) (store.Alias, error)
	DisableAlias(ctx context.Context, user store.User, aliasID int64) (store.Alias, error)
	DisableUser(ctx context.Context, user store.User, userID int64) error
	EnableAlias(ctx context.Context, user store.User, aliasID int64) (store.Alias, error)
	EnableUser(ctx context.Context, user store.User, userID int64) error
	FindAlias(ctx context.Context, user store.User, aliasID int64) (store.Alias, error)
	ListAliases(ctx context.Context, user store.User, filter store.AliasFilter) ([]store.Alias, error)
	ListAllAliases(
		ctx context.Context,
		user store.User,
		filter store.AliasFilter,
	) ([]service.AliasWithOwner, error)
	ListDomains(ctx context.Context) ([]string, error)
	ListAllDomains(ctx context.Context, user store.User) ([]string, error)
	ListUsers(ctx context.Context, user store.User) ([]store.User, error)
	Reconcile(ctx context.Context) ([]store.Alias, error)
	UnapproveDomain(ctx context.Context, user store.User, domain string) error
	UpdateAliasNote(ctx context.Context, user store.User, aliasID int64, note string) (store.Alias, error)
	UpdateDefaultDestination(ctx context.Context, user store.User, destination string) (store.User, error)
}

type server struct {
	authenticator Authenticator
	service       Service
	oidc          OIDCSettings
	logger        *slog.Logger
}

func NewRouter(
	authenticator Authenticator,
	service Service,
	oidc OIDCSettings,
	dashboardFiles fs.FS,
	logger *slog.Logger,
) http.Handler {
	s := &server{authenticator: authenticator, service: service, oidc: oidc, logger: logger}

	router := chi.NewRouter()
	router.Get("/healthz", handleHealth)
	router.Get("/v1/oidc", s.handleGetOIDC)

	if dashboardFiles != nil {
		router.Get(dashboardPath, handleDashboardRedirect)
		router.Get(dashboardPath+"/*", newDashboardHandler(dashboardFiles))
	}

	router.Route("/v1", func(v1 chi.Router) {
		v1.Use(s.authenticate)

		v1.Get("/admin/aliases", s.handleListAllAliases)
		v1.Get("/admin/domains", s.handleListAllDomains)
		v1.Get("/admin/users", s.handleListUsers)
		v1.Post("/admin/users/{id}/disable", s.handleDisableUser)
		v1.Post("/admin/users/{id}/enable", s.handleEnableUser)

		v1.Get("/aliases", s.handleListAliases)
		v1.Post("/aliases", s.handleCreateAlias)
		v1.Get("/aliases/{id}", s.handleGetAlias)
		v1.Patch("/aliases/{id}", s.handleUpdateAliasNote)
		v1.Delete("/aliases/{id}", s.handleDeleteAlias)
		v1.Post("/aliases/{id}/disable", s.handleDisableAlias)
		v1.Post("/aliases/{id}/enable", s.handleEnableAlias)

		v1.Get("/domains", s.handleListDomains)
		v1.Put("/domains/{name}", s.handleApproveDomain)
		v1.Delete("/domains/{name}", s.handleUnapproveDomain)

		v1.Get("/me", s.handleGetMe)
		v1.Patch("/me", s.handlePatchMe)

		v1.Post("/reconcile", s.handleReconcile)
	})

	return http.MaxBytesHandler(router, maxBodyBytes)
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
