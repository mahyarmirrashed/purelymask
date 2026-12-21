package purelymail_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
)

const (
	emptySuccess = `{"type":"success","result":{}}`
	testToken    = "test-token-value"
)

type receivedRequest struct {
	path    string
	token   string
	payload map[string]any
}

func TestCheckAccountCredit(t *testing.T) {
	var received receivedRequest

	client := newTestClient(t, respondWithAndCapture(t, `{"type":"success","result":{"credit":"12.50"}}`, &received))

	credit, err := client.CheckAccountCredit(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if received.path != "/api/v0/checkAccountCredit" {
		t.Errorf("got path %q", received.path)
	}
	if credit != "12.50" {
		t.Errorf("got %q", credit)
	}
}

func TestCreateRoutingRule(t *testing.T) {
	var received receivedRequest

	client := newTestClient(t, respondWithAndCapture(t, emptySuccess, &received))

	request := purelymail.CreateRoutingRuleRequest{
		DomainName:      "example.com",
		MatchUser:       "x7k2",
		TargetAddresses: []string{"spam@example.com"},
	}
	if err := client.CreateRoutingRule(context.Background(), request); err != nil {
		t.Fatal(err)
	}

	wantPayload := map[string]any{
		"domainName":      "example.com",
		"matchUser":       "x7k2",
		"targetAddresses": []any{"spam@example.com"},
		"prefix":          false,
		"catchall":        false,
	}
	if received.path != "/api/v0/createRoutingRule" {
		t.Errorf("got path %q", received.path)
	}
	if received.token != testToken {
		t.Errorf("got token %q", received.token)
	}
	if !reflect.DeepEqual(received.payload, wantPayload) {
		t.Errorf("got payload %v, want %v", received.payload, wantPayload)
	}
}

func TestDeleteRoutingRule(t *testing.T) {
	var received receivedRequest

	client := newTestClient(t, respondWithAndCapture(t, emptySuccess, &received))

	if err := client.DeleteRoutingRule(context.Background(), 42); err != nil {
		t.Fatal(err)
	}

	wantPayload := map[string]any{"routingRuleId": float64(42)}
	if received.path != "/api/v0/deleteRoutingRule" {
		t.Errorf("got path %q", received.path)
	}
	if !reflect.DeepEqual(received.payload, wantPayload) {
		t.Errorf("got payload %v, want %v", received.payload, wantPayload)
	}
}

func TestFindRoutingRuleID(t *testing.T) {
	const rulesResponse = `{"type":"success","result":{"rules":[
		{"id":1,"domainName":"example.com","prefix":true,"matchUser":"x7k2","targetAddresses":[],"catchall":false},
		{"id":2,"domainName":"other.com","prefix":false,"matchUser":"x7k2","targetAddresses":[],"catchall":false},
		{"id":3,"domainName":"example.com","prefix":false,"matchUser":"x7k2","targetAddresses":[],"catchall":false}
	]}}`

	tests := []struct {
		name       string
		domainName string
		matchUser  string
		wantID     int64
		wantErr    error
	}{
		{"exact rule, skipping a prefix rule", "example.com", "x7k2", 3, nil},
		{"same user on another domain", "other.com", "x7k2", 2, nil},
		{"no such user", "example.com", "zzzz", 0, purelymail.ErrRuleNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := newTestClient(t, respondWith(rulesResponse))

			id, err := client.FindRoutingRuleID(context.Background(), test.domainName, test.matchUser)
			if !errors.Is(err, test.wantErr) || id != test.wantID {
				t.Errorf("got id %d err %v", id, err)
			}
		})
	}
}

func TestListDomains(t *testing.T) {
	var received receivedRequest

	const domainsResponse = `{"type":"success","result":{"domains":[
		{"name":"example.com","allowAccountReset":true,"symbolicSubaddressing":true,"isShared":true}
	]}}`

	client := newTestClient(t, respondWithAndCapture(t, domainsResponse, &received))

	domains, err := client.ListDomains(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	wantDomains := []purelymail.Domain{
		{Name: "example.com", AllowAccountReset: true, SymbolicSubaddressing: true, IsShared: true},
	}
	wantPayload := map[string]any{"includeShared": false}
	if received.path != "/api/v0/listDomains" {
		t.Errorf("got path %q", received.path)
	}
	if !reflect.DeepEqual(received.payload, wantPayload) {
		t.Errorf("got payload %v, want %v", received.payload, wantPayload)
	}
	if !reflect.DeepEqual(domains, wantDomains) {
		t.Errorf("got %+v, want %+v", domains, wantDomains)
	}
}

func TestListRoutingRules(t *testing.T) {
	var received receivedRequest

	const rulesResponse = `{"type":"success","result":{"rules":[
		{"id":7,"domainName":"example.com","prefix":false,"matchUser":"x7k2",
		 "targetAddresses":["spam@example.com","other@example.com"],"catchall":false},
		{"id":8,"domainName":"example.com","prefix":true,"matchUser":"","targetAddresses":["all@example.com"],"catchall":true}
	]}}`

	client := newTestClient(t, respondWithAndCapture(t, rulesResponse, &received))

	rules, err := client.ListRoutingRules(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	wantRules := []purelymail.RoutingRule{
		{
			ID:              7,
			DomainName:      "example.com",
			MatchUser:       "x7k2",
			TargetAddresses: []string{"spam@example.com", "other@example.com"},
		},
		{ID: 8, DomainName: "example.com", Prefix: true, TargetAddresses: []string{"all@example.com"}, Catchall: true},
	}
	if received.path != "/api/v0/listRoutingRules" {
		t.Errorf("got path %q", received.path)
	}
	if !reflect.DeepEqual(rules, wantRules) {
		t.Errorf("got %+v, want %+v", rules, wantRules)
	}
}

func TestContextDeadline(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// Read the body so the server notices the client hanging up
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := client.CheckAccountCredit(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want deadline exceeded", err)
	}
}

func TestPurelymailRequestFailures(t *testing.T) {
	const errorResponse = `{"type":"error","code":"invalidToken","message":"bad"}`

	tests := []struct {
		name         string
		status       int
		body         string
		wantContains string
	}{
		{"error response with 200", http.StatusOK, errorResponse, "invalidToken"},
		{"non-200 with an error response", http.StatusUnauthorized, errorResponse, "401"},
		{"non-200 without a json body", http.StatusBadGateway, `<html>bad gateway</html>`, "502"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, test.body)
			})

			_, err := client.CheckAccountCredit(context.Background())

			if err == nil || !strings.Contains(err.Error(), test.wantContains) {
				t.Fatalf("got %v, want it to contain %q", err, test.wantContains)
			}
			if strings.Contains(err.Error(), testToken) {
				t.Error("error contains the token")
			}
		})
	}
}

func TestPurelymailUnreadableResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"not json", `not json`},
		{"result is a string, not an object", `{"type":"success","result":"oops"}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := newTestClient(t, respondWith(test.body))

			_, err := client.CheckAccountCredit(context.Background())
			if err == nil {
				t.Fatal("want an error for a 200 with an unreadable body")
			}
		})
	}
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *purelymail.Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return purelymail.New(server.URL, testToken)
}

func respondWith(response string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, response)
	}
}

func respondWithAndCapture(t *testing.T, response string, received *receivedRequest) http.HandlerFunc {
	t.Helper()

	return func(w http.ResponseWriter, r *http.Request) {
		received.path = r.URL.Path
		received.token = r.Header.Get(purelymail.TokenHeader)

		err := json.NewDecoder(r.Body).Decode(&received.payload)
		if err != nil {
			t.Errorf("decode request payload: %v", err)
		}

		_, _ = io.WriteString(w, response)
	}
}
