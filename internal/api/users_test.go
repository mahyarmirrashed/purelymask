package api_test

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

var routesOfOneUser = []struct {
	name   string
	suffix string
}{
	{"disable", "/disable"},
	{"enable", "/enable"},
}

func TestListUsers(t *testing.T) {
	fake := &fakeService{users: []store.User{
		{ID: 1, Username: aliceUsername, Role: store.RoleUser, State: store.StateDisabled},
		{ID: 2, Role: store.RoleAdmin, State: store.StateEnabled},
	}}
	handler := newRouterWithAdmin(fake)

	recorder := serve(handler, http.MethodGet, "/v1/admin/users", adminAuthorization, "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	if fake.gotUser != adminUser {
		t.Errorf("service got %+v, want %+v", fake.gotUser, adminUser)
	}

	want := []map[string]any{
		{"id": float64(1), "username": aliceUsername, "role": "user", "state": "disabled"},
		{"id": float64(2), "username": "", "role": "admin", "state": "enabled"},
	}
	if got := decodeBodyList(t, recorder); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestListUsersAnswersWithAnEmptyListAndNotNull(t *testing.T) {
	handler := newRouterWithAdmin(&fakeService{})

	recorder := serve(handler, http.MethodGet, "/v1/admin/users", adminAuthorization, "")

	if got := strings.TrimSpace(recorder.Body.String()); got != "[]" {
		t.Errorf("body = %q, want %q", got, "[]")
	}
}

func TestListUsersRejectsANonAdmin(t *testing.T) {
	handler := newRouterWithAlice(&fakeService{err: service.ErrForbidden})

	recorder := serve(handler, http.MethodGet, "/v1/admin/users", aliceAuthorization, "")

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestListUsersAnswersWithTheServiceError(t *testing.T) {
	handler := newRouterWithAdmin(&fakeService{err: errors.New("unexpected")})

	recorder := serve(handler, http.MethodGet, "/v1/admin/users", adminAuthorization, "")

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestDisableAndEnableUserPassTheUserAndTheIDAndAnswerWithNoContent(t *testing.T) {
	for _, route := range routesOfOneUser {
		t.Run(route.name, func(t *testing.T) {
			fake := &fakeService{}
			handler := newRouterWithAdmin(fake)

			recorder := serve(handler, http.MethodPost, "/v1/admin/users/7"+route.suffix, adminAuthorization, "")

			if recorder.Code != http.StatusNoContent {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusNoContent)
			}

			if fake.gotUser != adminUser || fake.gotUserID != 7 {
				t.Errorf("service got %+v and %d, want %+v and 7", fake.gotUser, fake.gotUserID, adminUser)
			}
		})
	}
}

func TestDisableAndEnableUserRejectAnIDThatIsNotAPositiveNumber(t *testing.T) {
	ids := []string{"abc", "7x", "1.5", "99999999999999999999", "0", "-1"}

	for _, route := range routesOfOneUser {
		for _, id := range ids {
			t.Run(route.name+" with "+id, func(t *testing.T) {
				fake := &fakeService{}
				handler := newRouterWithAdmin(fake)

				recorder := serve(handler, http.MethodPost, "/v1/admin/users/"+id+route.suffix, adminAuthorization, "")

				if recorder.Code != http.StatusBadRequest {
					t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
				}

				if fake.calls != 0 {
					t.Errorf("service was called %d times, want none", fake.calls)
				}
			})
		}
	}
}

func TestDisableAndEnableUserRejectANonAdmin(t *testing.T) {
	for _, route := range routesOfOneUser {
		t.Run(route.name, func(t *testing.T) {
			handler := newRouterWithAlice(&fakeService{err: service.ErrForbidden})

			recorder := serve(handler, http.MethodPost, "/v1/admin/users/7"+route.suffix, aliceAuthorization, "")

			if recorder.Code != http.StatusForbidden {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
			}
		})
	}
}

func TestDisableAndEnableUserAnswerWithTheServiceError(t *testing.T) {
	for _, route := range routesOfOneUser {
		t.Run(route.name, func(t *testing.T) {
			handler := newRouterWithAdmin(&fakeService{err: store.ErrNotFound})

			recorder := serve(handler, http.MethodPost, "/v1/admin/users/7"+route.suffix, adminAuthorization, "")

			if recorder.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
			}
		})
	}
}
