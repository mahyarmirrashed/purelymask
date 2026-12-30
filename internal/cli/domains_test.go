package cli_test

import (
	"net/http"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/cli"
)

func TestDomainsPrintsOneNamePerLine(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"domains", []string{"domains"}},
		{"domains list", []string{"domains", "list"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			apiServer.respond("GET /v1/domains", http.StatusOK, []map[string]any{
				{"name": "example.com"},
				{"name": "example.org"},
			})
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, tt.arguments...)

			if output.stdout != "example.com\nexample.org\n" {
				t.Errorf("stdout = %q, want one name per line", output.stdout)
			}
		})
	}
}

func TestDomainsApproveAndUnapproveSendTheirRequestAndPrintNothing(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
		route     string
	}{
		{"approve", []string{"domains", "approve", "example.com"}, "PUT /v1/domains/example.com"},
		{"unapprove", []string{"domains", "unapprove", "example.com"}, "DELETE /v1/domains/example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			apiServer.respond(tt.route, http.StatusNoContent, map[string]any{})
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, tt.arguments...)

			if output != (commandOutput{}) {
				t.Errorf("output = %+v, want nothing", output)
			}
		})
	}
}

func TestDomainsApproveCompletesWithTheDomainsNotApprovedYet(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("GET /v1/domains", http.StatusOK, []map[string]any{
		{"name": "example.com"},
		{"name": "mixed.example"},
	})
	apiServer.respond("GET /v1/admin/domains", http.StatusOK, []map[string]any{
		{"name": "example.com"},
		{"name": "Mixed.Example"},
		{"name": "another.example"},
	})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "domains", "approve", "--generate-shell-completion")

	if output.stdout != "another.example\n" {
		t.Errorf("stdout = %q, want only the domain that is not approved", output.stdout)
	}
}

func TestDomainsUnapproveCompletesWithTheApprovedDomains(t *testing.T) {
	apiServer := newFakeAPIServer(t, exampleAccessToken)
	apiServer.respond("GET /v1/domains", http.StatusOK, []map[string]any{
		{"name": "example.com"},
		{"name": "example.org"},
	})
	path := createConfigFile(t, apiServer.URL, "", exampleToken())

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "domains", "unapprove", "--generate-shell-completion")

	if output.stdout != "example.com\nexample.org\n" {
		t.Errorf("stdout = %q, want the approved domains", output.stdout)
	}
}

func TestDomainsCompletionPrintsNothingWhenTheServerFails(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"approve", []string{"domains", "approve", "--generate-shell-completion"}},
		{"unapprove", []string{"domains", "unapprove", "--generate-shell-completion"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			failure := map[string]string{"error": "internal error"}
			apiServer.respond("GET /v1/domains", http.StatusInternalServerError, failure)
			apiServer.respond("GET /v1/admin/domains", http.StatusInternalServerError, failure)
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			output := mustRunCommand(t, cli.Options{ConfigPath: path}, tt.arguments...)

			if output != (commandOutput{}) {
				t.Errorf("output = %+v, want nothing", output)
			}
		})
	}
}

func TestDomainsCompletionPrintsNothingWhenThereIsNoLogin(t *testing.T) {
	path := createConfigFile(t, "http://unused.example.com", "", nil)

	output := mustRunCommand(t, cli.Options{ConfigPath: path}, "domains", "approve", "--generate-shell-completion")

	if output != (commandOutput{}) {
		t.Errorf("output = %+v, want nothing", output)
	}
}

func TestDomainsApproveAndUnapproveRejectAMissingNameBeforeCallingTheServer(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"approve", []string{"domains", "approve"}},
		{"unapprove", []string{"domains", "unapprove"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiServer := newFakeAPIServer(t, exampleAccessToken)
			path := createConfigFile(t, apiServer.URL, "", exampleToken())

			_, err := runCommand(cli.Options{ConfigPath: path}, tt.arguments...)
			if err == nil {
				t.Error("want an error, got nil")
			}

			if apiServer.requestCount() != 0 {
				t.Errorf("server got %d requests, want none", apiServer.requestCount())
			}
		})
	}
}
