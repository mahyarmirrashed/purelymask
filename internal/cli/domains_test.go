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
				{"name": "example.com", "symbolicSubaddressing": true},
				{"name": "example.org", "symbolicSubaddressing": false},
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
