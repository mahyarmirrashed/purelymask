package api_test

import (
	"net/http"
	"testing"
	"testing/fstest"
)

const (
	exampleIndexPage = "the index page"
	exampleScript    = "the script"
)

func TestDashboardServesTheIndexPageAtItsRoot(t *testing.T) {
	handler := newRouterWithDashboard(exampleDashboardFiles())

	recorder := serve(handler, http.MethodGet, "/dashboard/", "", "")

	assertDashboardBody(t, recorder.Code, recorder.Body.String(), exampleIndexPage)
}

func TestDashboardServesAFileThatExists(t *testing.T) {
	handler := newRouterWithDashboard(exampleDashboardFiles())

	recorder := serve(handler, http.MethodGet, "/dashboard/_app/app.js", "", "")

	assertDashboardBody(t, recorder.Code, recorder.Body.String(), exampleScript)
}

func TestDashboardServesTheIndexPageForAPageOfTheApp(t *testing.T) {
	handler := newRouterWithDashboard(exampleDashboardFiles())

	recorder := serve(handler, http.MethodGet, "/dashboard/settings", "", "")

	assertDashboardBody(t, recorder.Code, recorder.Body.String(), exampleIndexPage)
}

func TestDashboardDoesNotListADirectory(t *testing.T) {
	handler := newRouterWithDashboard(exampleDashboardFiles())

	recorder := serve(handler, http.MethodGet, "/dashboard/_app/", "", "")

	assertDashboardBody(t, recorder.Code, recorder.Body.String(), exampleIndexPage)
}

func TestDashboardRedirectsToItsRootWithTheSlash(t *testing.T) {
	handler := newRouterWithDashboard(exampleDashboardFiles())

	recorder := serve(handler, http.MethodGet, "/dashboard", "", "")

	if recorder.Code != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusMovedPermanently)
	}

	if got := recorder.Header().Get("Location"); got != "/dashboard/" {
		t.Errorf("Location = %q, want %q", got, "/dashboard/")
	}
}

func TestDashboardAnswers405ToPost(t *testing.T) {
	handler := newRouterWithDashboard(exampleDashboardFiles())

	recorder := serve(handler, http.MethodPost, "/dashboard/", "", "")

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
}

func TestDashboardIsAbsentWithoutFiles(t *testing.T) {
	handler := newRouterWithDashboard(nil)

	recorder := serve(handler, http.MethodGet, "/dashboard/", "", "")

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestDashboardLeavesTheAPIAlone(t *testing.T) {
	handler := newRouterWithDashboard(exampleDashboardFiles())

	recorder := serve(handler, http.MethodGet, "/v1/me", "", "")

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func assertDashboardBody(t *testing.T, code int, body, want string) {
	t.Helper()

	if code != http.StatusOK {
		t.Fatalf("status = %d, want %d", code, http.StatusOK)
	}

	if body != want {
		t.Errorf("body = %q, want %q", body, want)
	}
}

func exampleDashboardFiles() fstest.MapFS {
	return fstest.MapFS{
		"index.html":  {Data: []byte(exampleIndexPage)},
		"_app/app.js": {Data: []byte(exampleScript)},
	}
}
