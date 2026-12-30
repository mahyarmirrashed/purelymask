package cli_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestAliasCommandsSendTheirRequestAndPrintNothing(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
		route     string
		status    int
	}{
		{"enable", []string{"aliases", "enable", "7"}, "POST /v1/aliases/7/enable", http.StatusOK},
		{"disable", []string{"aliases", "disable", "7"}, "POST /v1/aliases/7/disable", http.StatusOK},
		{"delete", []string{"aliases", "delete", "7", "--yes"}, "DELETE /v1/aliases/7", http.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			apiServer.respond(tt.route, tt.status, map[string]any{})
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, tt.arguments...)

			if output != (commandOutput{}) {
				t.Errorf("output = %+v, want nothing", output)
			}
		})
	}
}

func TestAliasDeleteAsksBeforeCallingTheServer(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"no", "n\n"},
		{"an empty line", "\n"},
		{"no answer at all", ""},
		{"something else", "maybe\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			_, err := runCommandWithInput(cli.Options{ConfigPath: path}, tt.input, "aliases", "delete", "7")
			if err == nil {
				t.Error("want an error, got nil")
			}

			if apiServer.requestCount() != 0 {
				t.Errorf("server got %d requests, want none", apiServer.requestCount())
			}
		})
	}
}

func TestAliasDeleteGoesOnWhenTheAnswerIsYes(t *testing.T) {
	for _, input := range []string{"y\n", "YES\n"} {
		t.Run(strings.TrimSpace(input), func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			apiServer.respond("DELETE /v1/aliases/7", http.StatusNoContent, map[string]any{})
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output, err := runCommandWithInput(cli.Options{ConfigPath: path}, input, "aliases", "delete", "7")
			if err != nil {
				t.Fatalf("run: %v", err)
			}

			if output.stdout != "" {
				t.Errorf("stdout = %q, want nothing", output.stdout)
			}

			if apiServer.requestCount() != 1 {
				t.Errorf("server got %d requests, want 1", apiServer.requestCount())
			}
		})
	}
}

func TestAliasDeleteSkipsTheQuestionWithYes(t *testing.T) {
	for _, flag := range []string{"--yes", "-y"} {
		t.Run(flag, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			apiServer.respond("DELETE /v1/aliases/7", http.StatusNoContent, map[string]any{})
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, "aliases", "delete", "7", flag)

			if output != (commandOutput{}) {
				t.Errorf("output = %+v, want nothing, not even the question", output)
			}

			if apiServer.requestCount() != 1 {
				t.Errorf("server got %d requests, want 1", apiServer.requestCount())
			}
		})
	}
}

func TestAliasCommandsRejectABadIdBeforeCallingTheServer(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"enable without an id", []string{"aliases", "enable"}},
		{"disable with a word", []string{"aliases", "disable", "abc"}},
		{"delete without an id", []string{"aliases", "delete"}},
		{"delete with a word", []string{"aliases", "delete", "abc"}},
		{"update with a word", []string{"aliases", "update", "abc", "--note", "text"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			_, err := runCommand(cli.Options{ConfigPath: path}, tt.arguments...)
			if err == nil {
				t.Error("want an error, got nil")
			} else if strings.Contains(err.Error(), "strconv") {
				t.Errorf("error = %q, want no Go internals in it", err)
			}

			if apiServer.requestCount() != 0 {
				t.Errorf("server got %d requests, want none", apiServer.requestCount())
			}
		})
	}
}
