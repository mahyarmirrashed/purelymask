package cli_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestMePrintsTheRoleAndTheDefaultDestination(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("GET /v1/me", http.StatusOK, map[string]any{
		"id": 1, "role": "admin", "defaultDestination": "me@example.com",
	})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "me")

	if output.stdout != "admin\tme@example.com\n" {
		t.Errorf("stdout = %q, want the role and the destination", output.stdout)
	}
}

func TestMeSetsTheDefaultDestination(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("PATCH /v1/me", http.StatusOK, map[string]any{
		"id": 1, "role": "user", "defaultDestination": "new@example.com",
	})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "me", "--destination", "new@example.com")

	got := apiServer.lastRequestJSON(t)
	want := map[string]any{"defaultDestination": "new@example.com"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("request body = %v, want %v", got, want)
	}

	if output.stdout != "user\tnew@example.com\n" {
		t.Errorf("stdout = %q, want the role and the new destination", output.stdout)
	}
}
