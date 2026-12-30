package api_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/auth"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestAuthenticateRejectsARequestWithoutAValidBearerToken(t *testing.T) {
	tests := []struct {
		name          string
		authorization string
	}{
		{"no header", ""},
		{"no token", "Bearer "},
		{"another scheme", "Basic alice-token"},
		{"a token nobody has", "Bearer another-token"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newRouterWithAlice(&fakeService{})

			recorder := serve(handler, http.MethodGet, "/v1/me", tt.authorization, "")

			if recorder.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
			}

			if got := recorder.Header().Get("WWW-Authenticate"); got != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want %q", got, "Bearer")
			}
		})
	}
}

func TestAuthenticateAnswersADisabledUserWithForbidden(t *testing.T) {
	authenticator := &fakeAuthenticator{err: auth.ErrDisabled}
	fake := &fakeService{}
	handler := newRouter(authenticator, fake)

	recorder := serve(handler, http.MethodGet, "/v1/me", aliceAuthorization, "")

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}

	if fake.calls != 0 {
		t.Errorf("service was called %d times, want none", fake.calls)
	}
}

func TestAuthenticateWhenTheAuthenticatorFailsAnswersWithoutItsText(t *testing.T) {
	authenticator := &fakeAuthenticator{err: errors.New("database password is hunter2")}
	handler := newRouter(authenticator, &fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/me", aliceAuthorization, "")

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}

	if strings.Contains(recorder.Body.String(), "hunter2") {
		t.Errorf("body = %q, want none of the error text", recorder.Body.String())
	}
}

func TestAuthenticateGivesTheHandlerTheUserOfTheToken(t *testing.T) {
	bob := store.User{ID: 2, Role: store.RoleAdmin}
	authenticator := &fakeAuthenticator{users: map[string]store.User{"alice-token": aliceUser, "bob-token": bob}}
	handler := newRouter(authenticator, &fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/me", "Bearer bob-token", "")

	got := decodeBody(t, recorder)
	if got["id"] != float64(bob.ID) {
		t.Errorf("id = %v, want %d", got["id"], bob.ID)
	}
}
