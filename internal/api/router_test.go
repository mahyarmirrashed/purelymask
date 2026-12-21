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
