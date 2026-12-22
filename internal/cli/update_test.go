package cli_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestUpdateSendsTheNote(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("PATCH /v1/aliases/7", http.StatusOK, map[string]any{})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "aliases", "update", "7", "--note", "for newsletters")

	got := apiServer.lastRequestJSON(t)
	want := map[string]any{"note": "for newsletters"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("request body = %v, want %v", got, want)
	}

	if output != (commandOutput{}) {
		t.Errorf("output = %+v, want nothing", output)
	}
}

func TestUpdateSendsAnEmptyNoteToClearIt(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("PATCH /v1/aliases/7", http.StatusOK, map[string]any{})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	mustRunCommand(t, cli.Options{ConfigPath: path}, "aliases", "update", "7", "--note", "")

	got := apiServer.lastRequestJSON(t)
	want := map[string]any{"note": ""}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("request body = %v, want %v", got, want)
	}
}

func TestUpdateRejectsAMissingNoteBeforeCallingTheServer(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	_, err := runCommand(cli.Options{ConfigPath: path}, "aliases", "update", "7")
	if err == nil {
		t.Error("want an error, got nil")
	}

	if apiServer.requestCount() != 0 {
		t.Errorf("server got %d requests, want none", apiServer.requestCount())
	}
}
