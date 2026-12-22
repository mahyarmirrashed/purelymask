package api_test

import (
	"net/http"
	"testing"
)

func TestHealthzNeedsNoAuthentication(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{})

	recorder := serve(handler, http.MethodGet, "/healthz", "", "")

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestARouteAnswersWithMethodNotAllowedForAMethodItDoesNotHave(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"put on aliases", http.MethodPut, "/v1/aliases"},
		{"post on one alias", http.MethodPost, "/v1/aliases/7"},
		{"get on enable", http.MethodGet, "/v1/aliases/7/enable"},
		{"delete on me", http.MethodDelete, "/v1/me"},
		{"post on domains", http.MethodPost, "/v1/domains"},
		{"get on reconcile", http.MethodGet, "/v1/reconcile"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeService{}
			handler := newRouterWithAlice(fake)

			recorder := serve(handler, tt.method, tt.path, aliceAuthorization, "")

			if recorder.Code != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
			}

			if fake.calls != 0 {
				t.Errorf("service was called %d times, want none", fake.calls)
			}
		})
	}
}
