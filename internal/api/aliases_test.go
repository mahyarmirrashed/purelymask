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

func TestCreateAliasLowercasesTheSite(t *testing.T) {
	fake := &fakeService{}
	handler := newRouterWithAlice(fake)

	serve(handler, http.MethodPost, "/v1/aliases", aliceAuthorization, `{"site":"GitHub.COM"}`)

	if fake.gotParams.Site != "github.com" {
		t.Errorf("site = %q, want %q", fake.gotParams.Site, "github.com")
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

func TestListAliasesPassesTheFilterWithTheDomainAndSiteInLowercase(t *testing.T) {
	fake := &fakeService{}
	handler := newRouterWithAlice(fake)

	serve(handler, http.MethodGet, "/v1/aliases?domain=Example.COM&site=GitHub.COM&state=enabled", aliceAuthorization, "")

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
		{"an unknown state", "state=archived"},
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

var routesOfOneAlias = []struct {
	name   string
	method string
	suffix string
	body   string
}{
	{"get", http.MethodGet, "", ""},
	{"update the note", http.MethodPatch, "", `{"note":"for banks"}`},
	{"delete", http.MethodDelete, "", ""},
	{"disable", http.MethodPost, "/disable", ""},
	{"enable", http.MethodPost, "/enable", ""},
}

func TestGetAlias(t *testing.T) {
	fake := &fakeService{alias: exampleAlias()}
	handler := newRouterWithAlice(fake)

	recorder := serve(handler, http.MethodGet, "/v1/aliases/7", aliceAuthorization, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	if fake.gotUser != aliceUser || fake.gotAliasID != 7 {
		t.Errorf("service got %+v and %d, want %+v and 7", fake.gotUser, fake.gotAliasID, aliceUser)
	}

	if got := decodeBody(t, recorder); !reflect.DeepEqual(got, exampleAliasBody) {
		t.Errorf("body = %v, want %v", got, exampleAliasBody)
	}
}

func TestListAllAliases(t *testing.T) {
	fake := &fakeService{aliasesWithOwners: []service.AliasWithOwner{{Alias: exampleAlias(), Owner: aliceUser}}}
	handler := newRouterWithAdmin(fake)

	recorder := serve(handler, http.MethodGet, "/v1/admin/aliases", adminAuthorization, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	if fake.gotUser != adminUser {
		t.Errorf("service got %+v, want %+v", fake.gotUser, adminUser)
	}

	bodyWithOwner := maps.Clone(exampleAliasBody)
	bodyWithOwner["ownerId"] = float64(aliceUser.ID)
	bodyWithOwner["ownerUsername"] = aliceUsername

	want := []map[string]any{bodyWithOwner}
	if got := decodeBodyList(t, recorder); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestListAllAliasesPassesTheStateAsTheFilter(t *testing.T) {
	fake := &fakeService{}
	handler := newRouterWithAdmin(fake)

	serve(handler, http.MethodGet, "/v1/admin/aliases?state=deleted", adminAuthorization, "")

	want := store.AliasFilter{State: store.StateDeleted}
	if fake.gotFilter != want {
		t.Errorf("filter = %+v, want %+v", fake.gotFilter, want)
	}
}

func TestListAllAliasesRejectsAnUnknownState(t *testing.T) {
	fake := &fakeService{}
	handler := newRouterWithAdmin(fake)

	recorder := serve(handler, http.MethodGet, "/v1/admin/aliases?state=archived", adminAuthorization, "")

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}

	if fake.calls != 0 {
		t.Errorf("service was called %d times, want none", fake.calls)
	}
}

func TestListAllAliasesAnswersWithAnEmptyListAndNotNull(t *testing.T) {
	handler := newRouterWithAdmin(&fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/admin/aliases", adminAuthorization, "")

	if got := strings.TrimSpace(recorder.Body.String()); got != "[]" {
		t.Errorf("body = %q, want %q", got, "[]")
	}
}

func TestListAllAliasesRejectsANonAdmin(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{err: service.ErrForbidden})

	recorder := serve(handler, http.MethodGet, "/v1/admin/aliases", aliceAuthorization, "")

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestListAllAliasesAnswersWithTheServiceError(t *testing.T) {
	handler := newRouterWithAdmin(&fakeService{err: errors.New("unexpected")})

	recorder := serve(handler, http.MethodGet, "/v1/admin/aliases", adminAuthorization, "")

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestEnableAndDisableAlias(t *testing.T) {
	for _, action := range []string{"enable", "disable"} {
		t.Run(action, func(t *testing.T) {
			fake := &fakeService{alias: exampleAlias()}
			handler := newRouterWithAlice(fake)

			recorder := serve(handler, http.MethodPost, "/v1/aliases/7/"+action, aliceAuthorization, "")

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}

			if fake.gotUser != aliceUser || fake.gotAliasID != 7 {
				t.Errorf("service got %+v and %d, want %+v and 7", fake.gotUser, fake.gotAliasID, aliceUser)
			}

			if got := decodeBody(t, recorder); !reflect.DeepEqual(got, exampleAliasBody) {
				t.Errorf("body = %v, want %v", got, exampleAliasBody)
			}
		})
	}
}

func TestDeleteAlias(t *testing.T) {
	fake := &fakeService{alias: exampleAlias()}
	handler := newRouterWithAlice(fake)

	recorder := serve(handler, http.MethodDelete, "/v1/aliases/7", aliceAuthorization, "")

	if recorder.Code != http.StatusNoContent {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}

	if recorder.Body.Len() != 0 {
		t.Errorf("body = %q, want none", recorder.Body.String())
	}

	if fake.gotUser != aliceUser || fake.gotAliasID != 7 {
		t.Errorf("service got %+v and %d, want %+v and 7", fake.gotUser, fake.gotAliasID, aliceUser)
	}
}

func TestUpdateAliasNote(t *testing.T) {
	fake := &fakeService{alias: exampleAlias()}
	handler := newRouterWithAlice(fake)

	recorder := serve(handler, http.MethodPatch, "/v1/aliases/7", aliceAuthorization, `{"note":"for banks"}`)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	if fake.gotUser != aliceUser || fake.gotAliasID != 7 || fake.gotNote != "for banks" {
		t.Errorf("service got %+v, %d and %q, want %+v, 7 and %q",
			fake.gotUser, fake.gotAliasID, fake.gotNote, aliceUser, "for banks")
	}

	if got := decodeBody(t, recorder); !reflect.DeepEqual(got, exampleAliasBody) {
		t.Errorf("body = %v, want %v", got, exampleAliasBody)
	}
}

func TestUpdateAliasNoteWithAnEmptyNoteClearsTheNote(t *testing.T) {
	fake := &fakeService{alias: exampleAlias()}
	handler := newRouterWithAlice(fake)

	recorder := serve(handler, http.MethodPatch, "/v1/aliases/7", aliceAuthorization, `{"note":""}`)

	if recorder.Code != http.StatusOK || fake.calls != 1 || fake.gotNote != "" {
		t.Errorf("status = %d, calls = %d, note = %q, want %d, 1 and an empty note",
			recorder.Code, fake.calls, fake.gotNote, http.StatusOK)
	}
}

func TestUpdateAliasNoteRejectsABodyTheServiceShouldNotSee(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"not json", `{"note":`},
		{"no note, which must not clear it", `{}`},
		{"an unknown field", `{"note":"x","state":"deleted"}`},
		{"a note with a newline", `{"note":"for\nbanks"}`},
		{"a note with a NUL byte", `{"note":"for\u0000banks"}`},
		{"a note with a non-ASCII character", `{"note":"café"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeService{}
			handler := newRouterWithAlice(fake)

			recorder := serve(handler, http.MethodPatch, "/v1/aliases/7", aliceAuthorization, tt.body)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}

			if fake.calls != 0 {
				t.Errorf("service was called %d times, want none", fake.calls)
			}
		})
	}
}

func TestRoutesOfOneAliasRejectAnIdThatIsNotAPositiveNumber(t *testing.T) {
	ids := []string{"abc", "7x", "1.5", "99999999999999999999", "0", "-1"}

	for _, route := range routesOfOneAlias {
		for _, id := range ids {
			t.Run(route.name+" with "+id, func(t *testing.T) {
				fake := &fakeService{}
				handler := newRouterWithAlice(fake)

				path := "/v1/aliases/" + id + route.suffix
				recorder := serve(handler, route.method, path, aliceAuthorization, route.body)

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

func TestRoutesOfOneAliasAnswerWithTheServiceError(t *testing.T) {
	for _, route := range routesOfOneAlias {
		t.Run(route.name, func(t *testing.T) {
			handler := newRouterWithAlice(&fakeService{err: store.ErrNotFound})

			recorder := serve(handler, route.method, "/v1/aliases/7"+route.suffix, aliceAuthorization, route.body)

			if recorder.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
			}
		})
	}
}
