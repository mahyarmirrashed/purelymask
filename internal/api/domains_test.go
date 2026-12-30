package api_test

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/service"
)

func TestListDomains(t *testing.T) {
	fake := &fakeService{domains: []string{"example.com", "another.example"}}
	handler := newRouterWithAlice(fake)

	recorder := serve(handler, http.MethodGet, "/v1/domains", aliceAuthorization, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	want := []map[string]any{
		{"name": "example.com"},
		{"name": "another.example"},
	}
	if got := decodeBodyList(t, recorder); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestListDomainsAnswersWithAnEmptyListAndNotNull(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/domains", aliceAuthorization, "")

	if got := strings.TrimSpace(recorder.Body.String()); got != "[]" {
		t.Errorf("body = %q, want %q", got, "[]")
	}
}

func TestListDomainsAnswersWithTheServiceError(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{err: errors.New("unexpected")})

	recorder := serve(handler, http.MethodGet, "/v1/domains", aliceAuthorization, "")

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestListAllDomains(t *testing.T) {
	fake := &fakeService{allDomains: []string{"example.com", "another.example"}}
	handler := newRouterWithAdmin(fake)

	recorder := serve(handler, http.MethodGet, "/v1/admin/domains", adminAuthorization, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	if fake.gotUser != adminUser {
		t.Errorf("service got %+v, want %+v", fake.gotUser, adminUser)
	}

	want := []map[string]any{
		{"name": "example.com"},
		{"name": "another.example"},
	}
	if got := decodeBodyList(t, recorder); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestListAllDomainsAnswersWithAnEmptyListAndNotNull(t *testing.T) {
	handler := newRouterWithAdmin(&fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/admin/domains", adminAuthorization, "")

	if got := strings.TrimSpace(recorder.Body.String()); got != "[]" {
		t.Errorf("body = %q, want %q", got, "[]")
	}
}

func TestListAllDomainsRejectsANonAdmin(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{err: service.ErrForbidden})

	recorder := serve(handler, http.MethodGet, "/v1/admin/domains", aliceAuthorization, "")

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestListAllDomainsAnswersWithTheServiceError(t *testing.T) {
	handler := newRouterWithAdmin(&fakeService{err: errors.New("unexpected")})

	recorder := serve(handler, http.MethodGet, "/v1/admin/domains", adminAuthorization, "")

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestChangingADomain(t *testing.T) {
	methods := []string{http.MethodPut, http.MethodDelete}

	for _, method := range methods {
		t.Run(method+" passes the user and the name in lowercase", func(t *testing.T) {
			fake := &fakeService{}
			handler := newRouterWithAlice(fake)

			recorder := serve(handler, method, "/v1/domains/Example.COM", aliceAuthorization, "")

			if recorder.Code != http.StatusNoContent {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusNoContent)
			}

			if fake.gotUser != aliceUser || fake.gotDomain != "example.com" {
				t.Errorf("service got %+v and %q, want %+v and %q",
					fake.gotUser, fake.gotDomain, aliceUser, "example.com")
			}
		})

		t.Run(method+" answers with the service error", func(t *testing.T) {
			handler := newRouterWithAlice(&fakeService{err: service.ErrForbidden})

			recorder := serve(handler, method, "/v1/domains/example.com", aliceAuthorization, "")

			if recorder.Code != http.StatusForbidden {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
			}
		})
	}
}

func TestChangingADomainRejectsANameTheServiceShouldNotSee(t *testing.T) {
	methods := []string{http.MethodPut, http.MethodDelete}
	names := []struct {
		description string
		name        string
	}{
		{"a newline", "ex%0Aample.com"},
		{"a NUL byte", "ex%00ample.com"},
		{"a non-ASCII character", "ex%C3%A9mple.com"},
	}

	for _, method := range methods {
		for _, tt := range names {
			t.Run(method+" with "+tt.description, func(t *testing.T) {
				fake := &fakeService{}
				handler := newRouterWithAlice(fake)

				recorder := serve(handler, method, "/v1/domains/"+tt.name, aliceAuthorization, "")

				if recorder.Code != http.StatusBadRequest {
					t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
				}

				if fake.calls != 0 {
					t.Errorf("service was called %d times, want none", fake.calls)
				}
			})
		}
	}
}
