package api_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/api"
	"github.com/mahyarmirrashed/purelymask/internal/auth"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

const (
	aliceAuthorization = "Bearer alice-token"
	exampleDestination = "me@example.org"
	otherDestination   = "other@example.org"
)

var aliceUser = store.User{ID: 1, Role: store.RoleUser, DefaultDestination: exampleDestination}

type fakeAuthenticator struct {
	users map[string]store.User
	err   error
}

type fakeService struct {
	updatedUser    store.User
	err            error
	calls          int
	gotUser        store.User
	gotDestination string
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

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any

	err := json.Unmarshal(recorder.Body.Bytes(), &body)
	if err != nil {
		t.Fatalf("decode body %q: %v", recorder.Body.String(), err)
	}

	return body
}

func newRouter(authenticator api.Authenticator, service api.Service) http.Handler {
	return api.NewRouter(authenticator, service, slog.New(slog.DiscardHandler))
}

func newRouterWithAlice(service api.Service) http.Handler {
	authenticator := &fakeAuthenticator{users: map[string]store.User{"alice-token": aliceUser}}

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
