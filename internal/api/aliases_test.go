package api_test

import (
	"errors"
	"maps"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestCreateAlias(t *testing.T) {
	fake := &fakeService{alias: exampleAlias()}
	handler := newRouterWithAlice(fake)

	body := `{
		"domain": "example.com",
		"mode": "site",
		"site": "github.com",
		"note": "for newsletters",
		"destination": "other@example.org"
	}`
	recorder := serve(handler, http.MethodPost, "/v1/aliases", aliceAuthorization, body)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}

	wantParams := service.CreateParams{
		Domain:      "example.com",
		Mode:        service.ModeSite,
		Site:        "github.com",
		Note:        "for newsletters",
		Destination: otherDestination,
	}
	if fake.gotUser != aliceUser || fake.gotParams != wantParams {
		t.Errorf("service got %+v and %+v, want %+v and %+v", fake.gotUser, fake.gotParams, aliceUser, wantParams)
	}

	if got := decodeBody(t, recorder); !reflect.DeepEqual(got, exampleAliasBody) {
		t.Errorf("body = %v, want %v", got, exampleAliasBody)
	}
}

func TestCreateAliasLowercasesTheDomain(t *testing.T) {
	fake := &fakeService{}
	handler := newRouterWithAlice(fake)

	serve(handler, http.MethodPost, "/v1/aliases", aliceAuthorization, `{"domain":"Example.COM"}`)

	if fake.gotParams.Domain != "example.com" {
		t.Errorf("domain = %q, want %q", fake.gotParams.Domain, "example.com")
	}
}

func TestCreateAliasWithNoFieldsLeavesTheChoicesToTheService(t *testing.T) {
	fake := &fakeService{}
	handler := newRouterWithAlice(fake)

	recorder := serve(handler, http.MethodPost, "/v1/aliases", aliceAuthorization, `{}`)

	if recorder.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}

	if fake.gotParams != (service.CreateParams{}) {
		t.Errorf("params = %+v, want none", fake.gotParams)
	}
}

func TestCreateAliasRejectsABodyTheServiceShouldNotSee(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"not json", `{"domain":`},
		{"an unknown field", `{"owner":2}`},
		{"a domain with a newline", `{"domain":"ex\nample.com"}`},
		{"a mode with a NUL byte", `{"mode":"ran\u0000dom"}`},
		{"a site with a newline", `{"site":"git\nhub.com"}`},
		{"a note with a non-ASCII character", `{"note":"café"}`},
		{"a destination with a newline", `{"destination":"me@example.org\n"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeService{}
			handler := newRouterWithAlice(fake)

			recorder := serve(handler, http.MethodPost, "/v1/aliases", aliceAuthorization, tt.body)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}

			if fake.calls != 0 {
				t.Errorf("service was called %d times, want none", fake.calls)
			}
		})
	}
}

func TestCreateAliasAnswersWithTheServiceError(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{err: store.ErrExists})

	recorder := serve(handler, http.MethodPost, "/v1/aliases", aliceAuthorization, `{}`)

	if recorder.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusConflict)
	}
}

func TestListAliases(t *testing.T) {
	second := exampleAlias()
	second.ID = 8
	second.LocalPart = "quietotter4k"
	second.State = store.StateDisabled

	secondBody := maps.Clone(exampleAliasBody)
	secondBody["id"] = float64(8)
	secondBody["localPart"] = "quietotter4k"
	secondBody["address"] = "quietotter4k@example.com"
	secondBody["state"] = "disabled"

	fake := &fakeService{aliases: []store.Alias{exampleAlias(), second}}
	handler := newRouterWithAlice(fake)

	recorder := serve(handler, http.MethodGet, "/v1/aliases", aliceAuthorization, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	if fake.gotUser != aliceUser || fake.gotFilter != (store.AliasFilter{}) {
		t.Errorf("service got %+v and %+v, want %+v and no filter", fake.gotUser, fake.gotFilter, aliceUser)
	}

	want := []map[string]any{exampleAliasBody, secondBody}
	if got := decodeBodyList(t, recorder); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestListAliasesPassesTheFilterWithTheDomainInLowercase(t *testing.T) {
	fake := &fakeService{}
	handler := newRouterWithAlice(fake)

	serve(handler, http.MethodGet, "/v1/aliases?domain=Example.COM&site=github.com&state=enabled", aliceAuthorization, "")

	want := store.AliasFilter{Domain: "example.com", Site: "github.com", State: store.StateEnabled}
	if fake.gotFilter != want {
		t.Errorf("filter = %+v, want %+v", fake.gotFilter, want)
	}
}

func TestListAliasesAnswersWithAnEmptyListAndNotNull(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/aliases", aliceAuthorization, "")

	if got := strings.TrimSpace(recorder.Body.String()); got != "[]" {
		t.Errorf("body = %q, want %q", got, "[]")
	}
}

func TestListAliasesRejectsAQueryTheServiceShouldNotSee(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{"a domain with a newline", "domain=ex%0Aample.com"},
		{"a site with a NUL byte", "site=git%00hub.com"},
		{"a state with a non-ASCII character", "state=enabl%C3%A9d"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeService{}
			handler := newRouterWithAlice(fake)

			recorder := serve(handler, http.MethodGet, "/v1/aliases?"+tt.query, aliceAuthorization, "")

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}

			if fake.calls != 0 {
				t.Errorf("service was called %d times, want none", fake.calls)
			}
		})
	}
}

func TestListAliasesAnswersWithTheServiceError(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{err: errors.New("unexpected")})

	recorder := serve(handler, http.MethodGet, "/v1/aliases", aliceAuthorization, "")

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}
