package api_test

import (
	"net/http"
	"reflect"
	"testing"
)

func TestGetOIDCNeedsNoAuthentication(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/oidc", "", "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	want := map[string]any{
		"issuer":   "https://id.example.com",
		"clientId": "example-client-id",
		"audience": "https://purelymask.example.com",
	}

	got := decodeBody(t, recorder)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}
