package store_test

import (
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestCreateUserMakesFirstUserAdmin(t *testing.T) {
	testStore := newTestStore(t)

	got, err := testStore.CreateUser(t.Context(), exampleIssuer, exampleName)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	want := store.User{
		ID:        got.ID,
		Issuer:    exampleIssuer,
		Subject:   exampleName,
		Role:      store.RoleAdmin,
		State:     store.StateEnabled,
		CreatedAt: got.CreatedAt,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCreateUserMakesLaterUsersUsers(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)

	got := createTestUser(t, testStore, "bob")

	if got.Role != store.RoleUser {
		t.Errorf("role = %q, want %q", got.Role, store.RoleUser)
	}
}

func TestCreateUserSetsCreatedAt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		testStore := newTestStore(t)

		got := createTestUser(t, testStore, exampleName)

		if !got.CreatedAt.Equal(time.Now()) {
			t.Errorf("created at = %v, want %v", got.CreatedAt, time.Now())
		}
	})
}

func TestCreateUserRejectsSameIssuerAndSubject(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)

	_, err := testStore.CreateUser(t.Context(), exampleIssuer, exampleName)
	if !errors.Is(err, store.ErrExists) {
		t.Errorf("error = %v, want ErrExists", err)
	}
}

func TestCreateUserAllowsSameSubjectFromOtherIssuer(t *testing.T) {
	testStore := newTestStore(t)

	createTestUser(t, testStore, exampleName)
	createTestUserFromIssuer(t, testStore, "https://other.example.com", exampleName)
}

func TestFindUserByIdentityAmongNoUsers(t *testing.T) {
	testStore := newTestStore(t)

	_, err := testStore.FindUserByIdentity(t.Context(), exampleIssuer, exampleName)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestFindUserByIdentityAmongOneUser(t *testing.T) {
	testStore := newTestStore(t)
	created := createTestUser(t, testStore, exampleName)

	got, err := testStore.FindUserByIdentity(t.Context(), created.Issuer, created.Subject)
	if err != nil {
		t.Fatalf("find user by identity: %v", err)
	}

	if got != created {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestFindUserByIdentityAmongSeveralUsers(t *testing.T) {
	testStore := newTestStore(t)

	tests := []struct {
		name string
		want store.User
	}{
		{"alice", createTestUser(t, testStore, exampleName)},
		{"bob", createTestUser(t, testStore, "bob")},
		{"alice at another issuer", createTestUserFromIssuer(t, testStore, "https://other.example.com", exampleName)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testStore.FindUserByIdentity(t.Context(), tt.want.Issuer, tt.want.Subject)
			if err != nil {
				t.Fatalf("find user by identity: %v", err)
			}

			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFindUserByIdentityAmongUsersWithoutThatSubject(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)

	_, err := testStore.FindUserByIdentity(t.Context(), exampleIssuer, "carol")
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestFindUserByIdentityAmongUsersWithoutThatIssuer(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)

	_, err := testStore.FindUserByIdentity(t.Context(), "https://other.example.com", exampleName)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestListUsersAmongNoUsers(t *testing.T) {
	testStore := newTestStore(t)

	got, err := testStore.ListUsers(t.Context())
	if err != nil {
		t.Fatalf("list users: %v", err)
	}

	if len(got) != 0 {
		t.Errorf("got %+v, want no users", got)
	}
}

func TestListUsersAmongSeveralUsers(t *testing.T) {
	testStore := newTestStore(t)
	first := createTestUser(t, testStore, exampleName)
	second := createTestUser(t, testStore, "bob")

	got, err := testStore.ListUsers(t.Context())
	if err != nil {
		t.Fatalf("list users: %v", err)
	}

	want := []store.User{first, second}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateUserDefaultDestination(t *testing.T) {
	testStore := newTestStore(t)
	created := createTestUser(t, testStore, exampleName)

	got, err := testStore.UpdateUserDefaultDestination(t.Context(), created.ID, exampleDestination)
	if err != nil {
		t.Fatalf("update user default destination: %v", err)
	}

	want := created
	want.DefaultDestination = exampleDestination

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateUserDefaultDestinationAmongNoUsers(t *testing.T) {
	testStore := newTestStore(t)

	_, err := testStore.UpdateUserDefaultDestination(t.Context(), 999, exampleDestination)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateUserDefaultDestinationLeavesOtherUsersUnchanged(t *testing.T) {
	testStore := newTestStore(t)
	target := createTestUser(t, testStore, exampleName)
	other := createTestUser(t, testStore, "bob")

	_, err := testStore.UpdateUserDefaultDestination(t.Context(), target.ID, exampleDestination)
	if err != nil {
		t.Fatalf("update user default destination: %v", err)
	}

	got, err := testStore.FindUserByIdentity(t.Context(), other.Issuer, other.Subject)
	if err != nil {
		t.Fatalf("find user by identity: %v", err)
	}

	if got != other {
		t.Errorf("got %+v, want %+v", got, other)
	}
}

func TestUpdateUserUsername(t *testing.T) {
	testStore := newTestStore(t)
	created := createTestUser(t, testStore, exampleName)

	got, err := testStore.UpdateUserUsername(t.Context(), created.ID, exampleUsername)
	if err != nil {
		t.Fatalf("update user username: %v", err)
	}

	want := created
	want.Username = exampleUsername

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateUserUsernameAmongNoUsers(t *testing.T) {
	testStore := newTestStore(t)

	_, err := testStore.UpdateUserUsername(t.Context(), 999, exampleUsername)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateUserUsernameLeavesOtherUsersUnchanged(t *testing.T) {
	testStore := newTestStore(t)
	target := createTestUser(t, testStore, exampleName)
	other := createTestUser(t, testStore, "bob")

	_, err := testStore.UpdateUserUsername(t.Context(), target.ID, exampleUsername)
	if err != nil {
		t.Fatalf("update user username: %v", err)
	}

	got, err := testStore.FindUserByIdentity(t.Context(), other.Issuer, other.Subject)
	if err != nil {
		t.Fatalf("find user by identity: %v", err)
	}

	if got != other {
		t.Errorf("got %+v, want %+v", got, other)
	}
}

func TestUpdateUserUsernameAcceptsTheSameUsernameAgain(t *testing.T) {
	testStore := newTestStore(t)
	created := createTestUser(t, testStore, exampleName)

	_, err := testStore.UpdateUserUsername(t.Context(), created.ID, exampleUsername)
	if err != nil {
		t.Fatalf("update user username: %v", err)
	}

	_, err = testStore.UpdateUserUsername(t.Context(), created.ID, exampleUsername)
	if err != nil {
		t.Errorf("update user username again: %v", err)
	}
}

func TestUpdateUserUsernameRejectsAnotherUsername(t *testing.T) {
	testStore := newTestStore(t)
	created := createTestUser(t, testStore, exampleName)

	_, err := testStore.UpdateUserUsername(t.Context(), created.ID, exampleUsername)
	if err != nil {
		t.Fatalf("update user username: %v", err)
	}

	_, err = testStore.UpdateUserUsername(t.Context(), created.ID, "someone.else")
	if err == nil {
		t.Fatal("error = nil, want the username to be refused")
	}

	got, err := testStore.FindUserByIdentity(t.Context(), created.Issuer, created.Subject)
	if err != nil {
		t.Fatalf("find user by identity: %v", err)
	}

	if got.Username != exampleUsername {
		t.Errorf("username = %q, want %q", got.Username, exampleUsername)
	}
}

func TestFindUserByIDAmongNoUsers(t *testing.T) {
	testStore := newTestStore(t)

	_, err := testStore.FindUserByID(t.Context(), 1)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestFindUserByIDAmongSeveralUsers(t *testing.T) {
	testStore := newTestStore(t)

	tests := []struct {
		name string
		want store.User
	}{
		{"alice", createTestUser(t, testStore, exampleName)},
		{"bob", createTestUser(t, testStore, "bob")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testStore.FindUserByID(t.Context(), tt.want.ID)
			if err != nil {
				t.Fatalf("find user by id: %v", err)
			}

			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFindUserByIDAmongUsersWithoutThatID(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)

	_, err := testStore.FindUserByID(t.Context(), 999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDisableUser(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)
	created := createTestUser(t, testStore, "bob")

	got, err := testStore.DisableUser(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	want := created
	want.State = store.StateDisabled

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDisableUserAmongNoUsers(t *testing.T) {
	testStore := newTestStore(t)

	_, err := testStore.DisableUser(t.Context(), 999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDisableUserTwice(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)
	created := createTestUser(t, testStore, "bob")

	disableTestUser(t, testStore, created.ID)

	_, err := testStore.DisableUser(t.Context(), created.ID)
	if err != nil {
		t.Errorf("disable user again: %v", err)
	}
}

func TestDisableUserLeavesOtherUsersUnchanged(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)
	target := createTestUser(t, testStore, "bob")
	other := createTestUser(t, testStore, "carol")

	disableTestUser(t, testStore, target.ID)

	got, err := testStore.FindUserByID(t.Context(), other.ID)
	if err != nil {
		t.Fatalf("find user by id: %v", err)
	}

	if got != other {
		t.Errorf("got %+v, want %+v", got, other)
	}
}

func TestDisableUserRejectsTheAdmin(t *testing.T) {
	testStore := newTestStore(t)
	admin := createTestUser(t, testStore, exampleName)

	_, err := testStore.DisableUser(t.Context(), admin.ID)
	if err == nil {
		t.Fatal("error = nil, want the admin to be refused")
	}

	got, err := testStore.FindUserByID(t.Context(), admin.ID)
	if err != nil {
		t.Fatalf("find user by id: %v", err)
	}

	if got != admin {
		t.Errorf("got %+v, want %+v", got, admin)
	}
}

func TestEnableUser(t *testing.T) {
	testStore := newTestStore(t)
	createTestUser(t, testStore, exampleName)
	created := createTestUser(t, testStore, "bob")

	disableTestUser(t, testStore, created.ID)

	got, err := testStore.EnableUser(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("enable user: %v", err)
	}

	if got != created {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestEnableUserAmongNoUsers(t *testing.T) {
	testStore := newTestStore(t)

	_, err := testStore.EnableUser(t.Context(), 999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestEnableUserAlreadyEnabled(t *testing.T) {
	testStore := newTestStore(t)
	created := createTestUser(t, testStore, exampleName)

	_, err := testStore.EnableUser(t.Context(), created.ID)
	if err != nil {
		t.Errorf("enable user: %v", err)
	}
}

func disableTestUser(t *testing.T, testStore *store.Store, userID int64) store.User {
	t.Helper()

	user, err := testStore.DisableUser(t.Context(), userID)
	if err != nil {
		t.Fatalf("disable user %d: %v", userID, err)
	}

	return user
}

func createTestUser(t *testing.T, testStore *store.Store, name string) store.User {
	t.Helper()

	return createTestUserFromIssuer(t, testStore, exampleIssuer, name)
}

func createTestUserFromIssuer(t *testing.T, testStore *store.Store, issuer, name string) store.User {
	t.Helper()

	user, err := testStore.CreateUser(t.Context(), issuer, name)
	if err != nil {
		t.Fatalf("create user %s at %s: %v", name, issuer, err)
	}

	return user
}
