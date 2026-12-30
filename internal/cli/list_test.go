package cli_test

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestListPrintsOneLinePerAlias(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"aliases", []string{"aliases"}},
		{"aliases list", []string{"aliases", "list"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aliases := []map[string]any{
				{"id": 7, "address": "x7k2q9m4@example.com", "state": "enabled", "site": "github.com", "note": "newsletters"},
				{"id": 8, "address": "quietotter4k@example.org", "state": "disabled", "site": "", "note": ""},
			}
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			respondToMe(apiServer, "user")
			apiServer.respond("GET /v1/aliases", http.StatusOK, aliases)
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, tt.arguments...)

			want := "7  x7k2q9m4@example.com      enabled   github.com  newsletters\n" +
				"8  quietotter4k@example.org  disabled\n"
			if got := trimLineEnds(output.stdout); got != want {
				t.Errorf("output = %q, want %q", got, want)
			}
		})
	}
}

func TestListLeavesOutDeletedAliasesWithoutShowDeleted(t *testing.T) {
	current := []map[string]any{
		{"id": 7, "address": "x7k2q9m4@example.com", "state": "enabled", "site": "", "note": ""},
	}
	deleted := []map[string]any{
		{"id": 3, "address": "gone1234@example.com", "state": "deleted", "site": "", "note": ""},
	}
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	respondToMe(apiServer, "user")
	respondToListByState(apiServer, "GET /v1/aliases", current, deleted)
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "aliases", "list")

	want := "7  x7k2q9m4@example.com  enabled\n"
	if got := trimLineEnds(output.stdout); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}

	if got := apiServer.requestCount(); got != 2 {
		t.Errorf("requests = %d, want 2, the role and the aliases", got)
	}
}

func TestListPrintsDeletedAliasesInIdOrderWithShowDeleted(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"aliases", []string{"aliases", "--show-deleted"}},
		{"aliases list", []string{"aliases", "list", "--show-deleted"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := []map[string]any{
				{"id": 7, "address": "x7k2q9m4@example.com", "state": "enabled", "site": "", "note": ""},
				{"id": 9, "address": "quietotter4k@example.org", "state": "disabled", "site": "", "note": ""},
			}
			deleted := []map[string]any{
				{"id": 3, "address": "gone1234@example.com", "state": "deleted", "site": "", "note": ""},
				{"id": 8, "address": "gone5678@example.com", "state": "deleted", "site": "", "note": ""},
			}
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			respondToMe(apiServer, "user")
			respondToListByState(apiServer, "GET /v1/aliases", current, deleted)
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, tt.arguments...)

			want := "3  gone1234@example.com      deleted\n" +
				"7  x7k2q9m4@example.com      enabled\n" +
				"8  gone5678@example.com      deleted\n" +
				"9  quietotter4k@example.org  disabled\n"
			if got := trimLineEnds(output.stdout); got != want {
				t.Errorf("output = %q, want %q", got, want)
			}

			if got := apiServer.requestCount(); got != 3 {
				t.Errorf("requests = %d, want 3, the role and the two lists", got)
			}
		})
	}
}

func TestListPrintsNothingWhenShowDeletedFailsToFindTheDeletedAliases(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	respondToMe(apiServer, "user")
	apiServer.mux.HandleFunc("GET /v1/aliases", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") == "deleted" {
			w.WriteHeader(http.StatusInternalServerError)
			writeJSON(w, map[string]string{"error": "internal error"})

			return
		}

		writeJSON(w, []map[string]any{{"id": 7, "address": "x7k2q9m4@example.com", "state": "enabled"}})
	})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output, err := runCommand(cli.Options{ConfigPath: path}, "aliases", "list", "--show-deleted")
	if err == nil || !strings.Contains(err.Error(), "internal error") {
		t.Errorf("error = %v, want one that holds the server's message", err)
	}

	if output.stdout != "" {
		t.Errorf("output = %q, want nothing", output.stdout)
	}
}

func TestListShowsEveryUsersAliasesWithTheirOwnersToAnAdmin(t *testing.T) {
	aliases := []map[string]any{
		{
			"id": 7, "address": "x7k2q9m4@example.com", "state": "enabled", "site": "github.com", "note": "newsletters",
			"ownerId": 1, "ownerUsername": "alice.smith",
		},
		{
			"id": 8, "address": "quietotter4k@example.org", "state": "disabled", "site": "", "note": "",
			"ownerId": 3, "ownerUsername": "",
		},
	}
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	respondToMe(apiServer, "admin")
	apiServer.respond("GET /v1/admin/aliases", http.StatusOK, aliases)
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "aliases", "list")

	want := "7  alice.smith  x7k2q9m4@example.com      enabled   github.com  newsletters\n" +
		"8  user 3       quietotter4k@example.org  disabled\n"
	if got := trimLineEnds(output.stdout); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestListPrintsDeletedAliasesOfEveryUserToAnAdminWithShowDeleted(t *testing.T) {
	current := []map[string]any{
		{"id": 7, "address": "x7k2q9m4@example.com", "state": "enabled", "ownerId": 1, "ownerUsername": "alice"},
	}
	deleted := []map[string]any{
		{"id": 3, "address": "gone1234@example.com", "state": "deleted", "ownerId": 2, "ownerUsername": "bob"},
	}
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	respondToMe(apiServer, "admin")
	respondToListByState(apiServer, "GET /v1/admin/aliases", current, deleted)
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "aliases", "list", "--show-deleted")

	want := "3  bob    gone1234@example.com  deleted\n" +
		"7  alice  x7k2q9m4@example.com  enabled\n"
	if got := trimLineEnds(output.stdout); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestListPrintsNothingWhenThereAreNoAliases(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	respondToMe(apiServer, "user")
	apiServer.respond("GET /v1/aliases", http.StatusOK, []map[string]any{})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "aliases", "list")

	if output.stdout != "" {
		t.Errorf("output = %q, want nothing", output.stdout)
	}
}

func TestListRequiresLoginWhenThereIsNoConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	_, err := runCommand(cli.Options{ConfigPath: path}, "aliases", "list")
	if !errors.Is(err, cli.ErrLoginRequired) {
		t.Errorf("error = %v, want %v", err, cli.ErrLoginRequired)
	}
}

func TestListRequiresLoginAfterLogout(t *testing.T) {
	path := createConfigFile(t, "http://unused.example.com", "", nil)

	_, err := runCommand(cli.Options{ConfigPath: path}, "aliases", "list")
	if !errors.Is(err, cli.ErrLoginRequired) {
		t.Errorf("error = %v, want %v", err, cli.ErrLoginRequired)
	}
}

func TestListReportsTheMessageOfAServerError(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	respondToMe(apiServer, "user")
	apiServer.respond("GET /v1/aliases", http.StatusInternalServerError, map[string]string{"error": "internal error"})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	_, err := runCommand(cli.Options{ConfigPath: path}, "aliases", "list")
	if err == nil || !strings.Contains(err.Error(), "internal error") {
		t.Errorf("error = %v, want one that holds the server's message", err)
	}
}

func TestListRefreshesAnExpiredAccessTokenAndSavesTheNewTokens(t *testing.T) {
	identityProvider := newFakeIdentityProvider(t, "")
	apiServer := newFakeAPIServer(t, refreshedAccessToken)
	respondToMe(apiServer, "user")
	apiServer.respond("GET /v1/aliases", http.StatusOK, []map[string]any{})
	path := createConfigFile(t, apiServer.URL, identityProvider.URL+"/token", exampleExpiredToken())

	mustRunCommand(t, cli.Options{ConfigPath: path}, "aliases", "list")

	got, err := cli.LoadConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got.Token == nil {
		t.Fatal("token = nil, want the refreshed one")
	}

	if got.Token.AccessToken != refreshedAccessToken || got.Token.RefreshToken != refreshedRefreshToken {
		t.Errorf("token = %+v, want the refreshed access and refresh tokens", got.Token)
	}
}

func TestListRequiresLoginWhenTheProviderRefusesTheRefreshToken(t *testing.T) {
	identityProvider := newFakeIdentityProvider(t, "")
	apiServer := newFakeAPIServer(t, refreshedAccessToken)
	apiServer.respond("GET /v1/aliases", http.StatusOK, []map[string]any{})
	token := exampleExpiredToken()
	token.RefreshToken = "revoked-refresh-token"
	path := createConfigFile(t, apiServer.URL, identityProvider.URL+"/token", token)

	_, err := runCommand(cli.Options{ConfigPath: path}, "aliases", "list")
	if !errors.Is(err, cli.ErrLoginRequired) {
		t.Errorf("error = %v, want %v", err, cli.ErrLoginRequired)
	}
}

func trimLineEnds(text string) string {
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}

	return strings.Join(lines, "\n")
}

func respondToListByState(apiServer *fakeAPIServer, pattern string, currentAliases, deletedAliases []map[string]any) {
	apiServer.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") == "deleted" {
			writeJSON(w, deletedAliases)

			return
		}

		writeJSON(w, currentAliases)
	})
}

func respondToMe(apiServer *fakeAPIServer, role string) {
	apiServer.respond("GET /v1/me", http.StatusOK, map[string]any{"id": 1, "role": role, "defaultDestination": ""})
}
