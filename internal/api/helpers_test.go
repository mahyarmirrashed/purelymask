package api_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/api"
	"github.com/mahyarmirrashed/purelymask/internal/auth"
	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

const (
	aliceAuthorization = "Bearer alice-token"
	aliceUsername      = "alice"
	adminAuthorization = "Bearer admin-token"
	exampleDestination = "me@example.org"
	otherDestination   = "other@example.org"
)

var (
	aliceUser = store.User{
		ID:                 1,
		Username:           aliceUsername,
		Role:               store.RoleUser,
		DefaultDestination: exampleDestination,
	}
	adminUser = store.User{ID: 2, Role: store.RoleAdmin}
)

var exampleAliasBody = map[string]any{
	"id":          float64(7),
	"address":     "x7k2q9m4@example.com",
	"domain":      "example.com",
	"localPart":   "x7k2q9m4",
	"destination": exampleDestination,
	"site":        "github.com",
	"note":        "for newsletters",
	"state":       "enabled",
	"createdAt":   "2000-01-01T00:00:00Z",
	"updatedAt":   "2000-01-02T00:00:00Z",
}

var exampleOIDCSettings = api.OIDCSettings{
	Issuer:   "https://id.example.com",
	ClientID: "example-client-id",
	Audience: "https://purelymask.example.com",
}

type fakeAuthenticator struct {
	users map[string]store.User
	err   error
}

type fakeService struct {
	updatedUser       store.User
	domains           []string
	allDomains        []string
	alias             store.Alias
	aliases           []store.Alias
	aliasesWithOwners []service.AliasWithOwner
	users             []store.User
	err               error

	calls          int
	gotUser        store.User
	gotDestination string
	gotDomain      string
	gotParams      service.CreateParams
	gotFilter      store.AliasFilter
	gotAliasID     int64
	gotUserID      int64
	gotNote        string
}

func (f *fakeAuthenticator) Authenticate(_ context.Context, accessToken string) (store.User, error) {
	if f.err != nil {
		return store.User{}, f.err
	}

	user, found := f.users[accessToken]
	if !found {
		return store.User{}, auth.ErrUnauthenticated
	}

	return user, nil
}

func (f *fakeService) ApproveDomain(_ context.Context, user store.User, domain string) error {
	f.calls++
	f.gotUser = user
	f.gotDomain = domain

	return f.err
}

func (f *fakeService) CreateAlias(
	_ context.Context,
	user store.User,
	params service.CreateParams,
) (store.Alias, error) {
	f.calls++
	f.gotUser = user
	f.gotParams = params

	return f.alias, f.err
}

func (f *fakeService) DeleteAlias(_ context.Context, user store.User, aliasID int64) (store.Alias, error) {
	f.calls++
	f.gotUser = user
	f.gotAliasID = aliasID

	return f.alias, f.err
}

func (f *fakeService) DisableAlias(_ context.Context, user store.User, aliasID int64) (store.Alias, error) {
	f.calls++
	f.gotUser = user
	f.gotAliasID = aliasID

	return f.alias, f.err
}

func (f *fakeService) DisableUser(_ context.Context, user store.User, userID int64) error {
	f.calls++
	f.gotUser = user
	f.gotUserID = userID

	return f.err
}

func (f *fakeService) EnableAlias(_ context.Context, user store.User, aliasID int64) (store.Alias, error) {
	f.calls++
	f.gotUser = user
	f.gotAliasID = aliasID

	return f.alias, f.err
}

func (f *fakeService) EnableUser(_ context.Context, user store.User, userID int64) error {
	f.calls++
	f.gotUser = user
	f.gotUserID = userID

	return f.err
}

func (f *fakeService) FindAlias(_ context.Context, user store.User, aliasID int64) (store.Alias, error) {
	f.calls++
	f.gotUser = user
	f.gotAliasID = aliasID

	return f.alias, f.err
}

func (f *fakeService) ListAliases(
	_ context.Context,
	user store.User,
	filter store.AliasFilter,
) ([]store.Alias, error) {
	f.calls++
	f.gotUser = user
	f.gotFilter = filter

	return f.aliases, f.err
}

func (f *fakeService) ListAllAliases(
	_ context.Context,
	user store.User,
	filter store.AliasFilter,
) ([]service.AliasWithOwner, error) {
	f.calls++
	f.gotUser = user
	f.gotFilter = filter

	return f.aliasesWithOwners, f.err
}

func (f *fakeService) ListDomains(context.Context) ([]string, error) {
	f.calls++

	return f.domains, f.err
}

func (f *fakeService) ListAllDomains(_ context.Context, user store.User) ([]string, error) {
	f.calls++
	f.gotUser = user

	return f.allDomains, f.err
}

func (f *fakeService) ListUsers(_ context.Context, user store.User) ([]store.User, error) {
	f.calls++
	f.gotUser = user

	return f.users, f.err
}

func (f *fakeService) Reconcile(context.Context) ([]store.Alias, error) {
	f.calls++

	return f.aliases, f.err
}

func (f *fakeService) UnapproveDomain(_ context.Context, user store.User, domain string) error {
	f.calls++
	f.gotUser = user
	f.gotDomain = domain

	return f.err
}

func (f *fakeService) UpdateAliasNote(
	_ context.Context,
	user store.User,
	aliasID int64,
	note string,
) (store.Alias, error) {
	f.calls++
	f.gotUser = user
	f.gotAliasID = aliasID
	f.gotNote = note

	return f.alias, f.err
}

func (f *fakeService) UpdateDefaultDestination(
	_ context.Context,
	user store.User,
	destination string,
) (store.User, error) {
	f.calls++
	f.gotUser = user
	f.gotDestination = destination

	return f.updatedUser, f.err
}

func decodeBodyList(t *testing.T, recorder *httptest.ResponseRecorder) []map[string]any {
	t.Helper()

	var body []map[string]any

	err := json.Unmarshal(recorder.Body.Bytes(), &body)
	if err != nil {
		t.Fatalf("decode body %q: %v", recorder.Body.String(), err)
	}

	return body
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any

	err := json.Unmarshal(recorder.Body.Bytes(), &body)
	if err != nil {
		t.Fatalf("decode body %q: %v", recorder.Body.String(), err)
	}

	return body
}

func exampleAlias() store.Alias {
	ruleID := int64(5)

	return store.Alias{
		ID:            7,
		OwnerID:       aliceUser.ID,
		Domain:        "example.com",
		LocalPart:     "x7k2q9m4",
		Destination:   exampleDestination,
		Site:          "github.com",
		Note:          "for newsletters",
		State:         store.StateEnabled,
		RoutingRuleID: &ruleID,
		CreatedAt:     time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:     time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC),
	}
}

func newRouter(authenticator api.Authenticator, service api.Service) http.Handler {
	return api.NewRouter(authenticator, service, exampleOIDCSettings, nil, slog.New(slog.DiscardHandler))
}

func newRouterWithDashboard(dashboardFiles fs.FS) http.Handler {
	authenticator := &fakeAuthenticator{}

	return api.NewRouter(authenticator, &fakeService{}, exampleOIDCSettings, dashboardFiles, slog.New(slog.DiscardHandler))
}

func newRouterWithAlice(service api.Service) http.Handler {
	authenticator := &fakeAuthenticator{users: map[string]store.User{"alice-token": aliceUser}}

	return newRouter(authenticator, service)
}

func newRouterWithAdmin(service api.Service) http.Handler {
	authenticator := &fakeAuthenticator{users: map[string]store.User{"admin-token": adminUser}}

	return newRouter(authenticator, service)
}

func serve(handler http.Handler, method, path, authorization, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, strings.NewReader(body))

	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}

	handler.ServeHTTP(recorder, request)

	return recorder
}
