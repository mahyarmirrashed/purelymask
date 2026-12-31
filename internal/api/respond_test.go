package api_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestServiceErrorsMapToStatuses(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"invalid", service.ErrInvalid, http.StatusBadRequest},
		{"no destination", service.ErrNoDestination, http.StatusBadRequest},
		{"no approved domain", service.ErrNoApprovedDomain, http.StatusBadRequest},
		{"disable admin", service.ErrDisableAdmin, http.StatusBadRequest},
		{"forbidden", service.ErrForbidden, http.StatusForbidden},
		{"admin owns aliases", service.ErrAdminOwnsNoAliases, http.StatusForbidden},
		{"not found", store.ErrNotFound, http.StatusNotFound},
		{"wrong state", service.ErrState, http.StatusConflict},
		{"exists", store.ErrExists, http.StatusConflict},
		{"deleted", store.ErrDeleted, http.StatusConflict},
		{"anything else", errors.New("unexpected"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newRouterWithAlice(&fakeService{err: fmt.Errorf("update: %w", tt.err)})

			body := `{"defaultDestination":"` + otherDestination + `"}`
			recorder := serve(handler, http.MethodPatch, "/v1/me", aliceAuthorization, body)

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
		})
	}
}

func TestInvalidInputErrorsHaveDistinctMessages(t *testing.T) {
	seen := map[string]bool{}

	for _, err := range []error{
		service.ErrInvalid,
		service.ErrNoDestination,
		service.ErrNoApprovedDomain,
		service.ErrDisableAdmin,
	} {
		handler := newRouterWithAlice(&fakeService{err: err})

		body := `{"defaultDestination":"` + otherDestination + `"}`
		recorder := serve(handler, http.MethodPatch, "/v1/me", aliceAuthorization, body)

		message, _ := decodeBody(t, recorder)["error"].(string)
		if seen[message] {
			t.Errorf("message %q for %v is already used by another error", message, err)
		}

		seen[message] = true
	}
}

func TestServiceErrorTextDoesNotReachTheClient(t *testing.T) {
	cause := errors.New("purelymail answered: token abc123 is not valid")
	handler := newRouterWithAlice(&fakeService{err: cause})

	body := `{"defaultDestination":"` + otherDestination + `"}`
	recorder := serve(handler, http.MethodPatch, "/v1/me", aliceAuthorization, body)

	if strings.Contains(recorder.Body.String(), "abc123") {
		t.Errorf("body = %q, want none of the error text", recorder.Body.String())
	}
}
