package api_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestGetMe(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/me", aliceAuthorization, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}

	want := map[string]any{
		"id":                 float64(1),
		"username":           aliceUsername,
		"role":               "user",
		"defaultDestination": exampleDestination,
	}
	if got := decodeBody(t, recorder); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestPatchMe(t *testing.T) {
	updated := aliceUser
	updated.DefaultDestination = otherDestination
	service := &fakeService{updatedUser: updated}
	handler := newRouterWithAlice(service)

	body := `{"defaultDestination":"` + otherDestination + `"}`
	recorder := serve(handler, http.MethodPatch, "/v1/me", aliceAuthorization, body)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	if service.gotUser != aliceUser || service.gotDestination != otherDestination {
		t.Errorf("service got %+v and %q, want %+v and %q",
			service.gotUser, service.gotDestination, aliceUser, otherDestination)
	}

	want := map[string]any{
		"id":                 float64(1),
		"username":           aliceUsername,
		"role":               "user",
		"defaultDestination": otherDestination,
	}
	if got := decodeBody(t, recorder); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestPatchMeRejectsABodyTheServiceShouldNotSee(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"not json", `{"defaultDestination":`},
		{"empty body", ``},
		{"an unknown field", `{"defaultDestination":"me@example.org","role":"admin"}`},
		{"a newline", `{"defaultDestination":"me@example.org\n"}`},
		{"a NUL byte", `{"defaultDestination":"me@example.org\u0000"}`},
		{"a non-ASCII character", `{"defaultDestination":"mé@example.org"}`},
		{"a body over the size limit", `{"defaultDestination":"` + strings.Repeat("a", 1<<20) + `"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeService{}
			handler := newRouterWithAlice(service)

			recorder := serve(handler, http.MethodPatch, "/v1/me", aliceAuthorization, tt.body)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}

			if service.calls != 0 {
				t.Errorf("service was called %d times, want none", service.calls)
			}
		})
	}
}

func TestPatchMeAnswersWithTheServiceError(t *testing.T) {
	service := &fakeService{err: store.ErrNotFound}
	handler := newRouterWithAlice(service)

	body := `{"defaultDestination":"` + otherDestination + `"}`
	recorder := serve(handler, http.MethodPatch, "/v1/me", aliceAuthorization, body)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}
