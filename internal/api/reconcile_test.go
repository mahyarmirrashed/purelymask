package api_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestReconcile(t *testing.T) {
	fake := &fakeService{aliases: []store.Alias{exampleAlias()}}
	handler := newRouterWithAdmin(fake)

	recorder := serve(handler, http.MethodPost, "/v1/reconcile", adminAuthorization, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	want := []map[string]any{exampleAliasBody}
	if got := decodeBodyList(t, recorder); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestReconcileAnswersWithAnEmptyListAndNotNull(t *testing.T) {
	handler := newRouterWithAdmin(&fakeService{})

	recorder := serve(handler, http.MethodPost, "/v1/reconcile", adminAuthorization, "")

	if got := strings.TrimSpace(recorder.Body.String()); got != "[]" {
		t.Errorf("body = %q, want %q", got, "[]")
	}
}

func TestReconcileRejectsANonAdmin(t *testing.T) {
	fake := &fakeService{}
	handler := newRouterWithAlice(fake)

	recorder := serve(handler, http.MethodPost, "/v1/reconcile", aliceAuthorization, "")

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}

	if fake.calls != 0 {
		t.Errorf("service was called %d times, want none", fake.calls)
	}
}

func TestReconcileFailureIsAnInternalErrorEvenWhenItWrapsAnInvalidInput(t *testing.T) {
	handler := newRouterWithAdmin(&fakeService{err: fmt.Errorf("repair: %w", service.ErrInvalid)})

	recorder := serve(handler, http.MethodPost, "/v1/reconcile", adminAuthorization, "")

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}
