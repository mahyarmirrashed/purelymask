package cli_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestNewPrintsOnlyTheAddress(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("POST /v1/aliases", http.StatusCreated, map[string]any{
		"id": 7, "address": "x7k2q9m4@example.com", "state": "enabled",
	})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "new")

	if output.stdout != "x7k2q9m4@example.com\n" {
		t.Errorf("stdout = %q, want only the address and a newline", output.stdout)
	}

	if output.stderr != "" {
		t.Errorf("stderr = %q, want nothing", output.stderr)
	}
}

func TestNewSendsOnlyTheFlagsThatAreSet(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("POST /v1/aliases", http.StatusCreated, map[string]any{"address": "x7k2q9m4@example.com"})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	mustRunCommand(t, cli.Options{ConfigPath: path}, "new", "--site", "github.com")

	got := apiServer.lastRequestJSON(t)
	want := map[string]any{"site": "github.com"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("request body = %v, want %v", got, want)
	}
}

func TestNewSendsEveryFlagInTheRequestBody(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("POST /v1/aliases", http.StatusCreated, map[string]any{"address": "x7k2q9m4@example.com"})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	mustRunCommand(t, cli.Options{ConfigPath: path}, "new",
		"--domain", "example.org",
		"--mode", "words",
		"--site", "github.com",
		"--note", "for newsletters",
		"--destination", "me@example.com",
	)

	got := apiServer.lastRequestJSON(t)
	want := map[string]any{
		"domain":      "example.org",
		"mode":        "words",
		"site":        "github.com",
		"note":        "for newsletters",
		"destination": "me@example.com",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("request body = %v, want %v", got, want)
	}
}
