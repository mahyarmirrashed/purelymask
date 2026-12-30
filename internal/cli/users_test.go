package cli_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestUsersPrintsOneLinePerUser(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"users", []string{"users"}},
		{"users list", []string{"users", "list"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			apiServer.respond("GET /v1/admin/users", http.StatusOK, []map[string]any{
				{"id": 1, "username": "alice.smith", "role": "admin", "state": "enabled"},
				{"id": 2, "username": "", "role": "user", "state": "disabled"},
			})
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, tt.arguments...)

			want := "1  alice.smith  admin  enabled\n" +
				"2  user 2       user   disabled\n"
			if got := trimLineEnds(output.stdout); got != want {
				t.Errorf("output = %q, want %q", got, want)
			}
		})
	}
}

func TestUsersReportsTheMessageOfAServerError(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("GET /v1/admin/users", http.StatusForbidden, map[string]string{"error": "only an admin can do that"})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	_, err := runCommand(cli.Options{ConfigPath: path}, "users", "list")
	if err == nil || !strings.Contains(err.Error(), "only an admin can do that") {
		t.Errorf("error = %v, want one that holds the server's message", err)
	}
}

func TestUsersEnableSendsItsRequestAndPrintsNothing(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("POST /v1/admin/users/7/enable", http.StatusNoContent, map[string]any{})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "users", "enable", "7")

	if output != (commandOutput{}) {
		t.Errorf("output = %+v, want nothing", output)
	}

	if apiServer.requestCount() != 1 {
		t.Errorf("server got %d requests, want 1", apiServer.requestCount())
	}
}

func TestUsersDisableAsksBeforeCallingTheServer(t *testing.T) {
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

			_, err := runCommandWithInput(cli.Options{ConfigPath: path}, tt.input, "users", "disable", "7")
			if err == nil {
				t.Error("want an error, got nil")
			}

			if apiServer.requestCount() != 0 {
				t.Errorf("server got %d requests, want none", apiServer.requestCount())
			}
		})
	}
}

func TestUsersDisableGoesOnWhenTheAnswerIsYes(t *testing.T) {
	for _, input := range []string{"y\n", "YES\n"} {
		t.Run(strings.TrimSpace(input), func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			apiServer.respond("POST /v1/admin/users/7/disable", http.StatusNoContent, map[string]any{})
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output, err := runCommandWithInput(cli.Options{ConfigPath: path}, input, "users", "disable", "7")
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

func TestUsersDisableSkipsTheQuestionWithYes(t *testing.T) {
	for _, flag := range []string{"--yes", "-y"} {
		t.Run(flag, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			apiServer.respond("POST /v1/admin/users/7/disable", http.StatusNoContent, map[string]any{})
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, "users", "disable", "7", flag)

			if output != (commandOutput{}) {
				t.Errorf("output = %+v, want nothing, not even the question", output)
			}

			if apiServer.requestCount() != 1 {
				t.Errorf("server got %d requests, want 1", apiServer.requestCount())
			}
		})
	}
}

func TestUsersEnableAndDisableRejectABadIDBeforeCallingTheServer(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"enable without an id", []string{"users", "enable"}},
		{"enable with a word", []string{"users", "enable", "abc"}},
		{"disable without an id", []string{"users", "disable"}},
		{"disable with a word", []string{"users", "disable", "abc"}},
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
