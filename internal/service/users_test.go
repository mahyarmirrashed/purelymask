package service_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestDisableUserMarksTheUserDisabled(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	if got := findTestUser(t, env, env.alice.ID); got.State != store.StateDisabled {
		t.Errorf("state = %q, want disabled", got.State)
	}
}

func TestDisableUserDisablesTheUsersEnabledAliasesAndRemovesTheirRules(t *testing.T) {
	env := newTestEnv(t)
	first := createTestAlias(t, env, env.alice)
	second := createTestAlias(t, env, env.alice)

	err := env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	for _, created := range []store.Alias{first, second} {
		if got := findTestAlias(t, env, created.ID); got.State != store.StateDisabled {
			t.Errorf("alias %d state = %q, want disabled", created.ID, got.State)
		}
	}

	if len(env.purelymail.rules) != 0 {
		t.Errorf("rules = %+v, want none", env.purelymail.rules)
	}
}

func TestDisableUserLeavesOtherUsersAliasesAndRules(t *testing.T) {
	env := newTestEnv(t)
	createTestAlias(t, env, env.alice)
	other := createTestAlias(t, env, env.bob)

	err := env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	assertAliasUnchanged(t, env, other)

	if len(env.purelymail.rules) != 1 {
		t.Errorf("rules = %+v, want the one of the other user", env.purelymail.rules)
	}
}

func TestDisableUserLeavesDisabledAndDeletedAliases(t *testing.T) {
	env := newTestEnv(t)
	disabled := aliasInState(t, env, env.alice, store.StateDisabled)
	deleted := aliasInState(t, env, env.alice, store.StateDeleted)
	env.purelymail.fail(opDeleteRoutingRule) // would fail if it were called

	err := env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	assertAliasUnchanged(t, env, disabled)
	assertAliasUnchanged(t, env, deleted)
}

func TestDisableUserDisablesAPendingAliasWithNoRule(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAlias(t, env, env.alice)

	err := env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	got := findTestAlias(t, env, pending.ID)

	if got.State != store.StateDisabled || len(env.purelymail.rules) != 0 {
		t.Errorf("alias = %+v, rules = %+v, want disabled and no rules", got, env.purelymail.rules)
	}
}

func TestDisableUserRemovesTheRuleOfAPendingAlias(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAliasWithRule(t, env, env.alice)

	err := env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	got := findTestAlias(t, env, pending.ID)

	if got.State != store.StateDisabled || len(env.purelymail.rules) != 0 {
		t.Errorf("alias = %+v, rules = %+v, want disabled and no rules", got, env.purelymail.rules)
	}
}

func TestDisableUserWhenPurelymailFailsKeepsTheUserDisabledAndCanBeRepeated(t *testing.T) {
	env := newTestEnv(t)
	createTestAlias(t, env, env.alice)
	createTestAlias(t, env, env.alice)
	env.purelymail.fail(opDeleteRoutingRule)

	err := env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	if got := findTestUser(t, env, env.alice.ID); got.State != store.StateDisabled {
		t.Errorf("state = %q, want disabled even though an alias is still enabled", got.State)
	}

	err = env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("disable user again: %v", err)
	}

	for _, got := range listTestAliases(t, env, env.alice) {
		if got.State != store.StateDisabled {
			t.Errorf("alias %d state = %q, want disabled", got.ID, got.State)
		}
	}

	if len(env.purelymail.rules) != 0 {
		t.Errorf("rules = %+v, want none", env.purelymail.rules)
	}
}

func TestDisableUserRejectsANonAdmin(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.DisableUser(t.Context(), env.alice, env.bob.ID)
	if !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, service.ErrForbidden)
	}

	if got := findTestUser(t, env, env.bob.ID); got.State != store.StateEnabled {
		t.Errorf("state = %q, want enabled", got.State)
	}
}

func TestDisableUserRejectsTheAdmin(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.DisableUser(t.Context(), env.admin, env.admin.ID)
	if !errors.Is(err, service.ErrDisableAdmin) {
		t.Fatalf("error = %v, want %v", err, service.ErrDisableAdmin)
	}

	if got := findTestUser(t, env, env.admin.ID); got.State != store.StateEnabled {
		t.Errorf("state = %q, want enabled", got.State)
	}
}

func TestDisableUserRejectsAUserThatDoesNotExist(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.DisableUser(t.Context(), env.admin, 999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want %v", err, store.ErrNotFound)
	}
}

func TestEnableUserEnablesTheUserAndLeavesTheirAliasesDisabled(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	err := env.service.DisableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	err = env.service.EnableUser(t.Context(), env.admin, env.alice.ID)
	if err != nil {
		t.Fatalf("enable user: %v", err)
	}

	if got := findTestUser(t, env, env.alice.ID); got.State != store.StateEnabled {
		t.Errorf("state = %q, want enabled", got.State)
	}

	if got := findTestAlias(t, env, created.ID); got.State != store.StateDisabled {
		t.Errorf("alias state = %q, want it to stay disabled", got.State)
	}
}

func TestEnableUserRejectsANonAdmin(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.DisableUser(t.Context(), env.admin, env.bob.ID)
	if err != nil {
		t.Fatalf("disable user: %v", err)
	}

	err = env.service.EnableUser(t.Context(), env.alice, env.bob.ID)
	if !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, service.ErrForbidden)
	}

	if got := findTestUser(t, env, env.bob.ID); got.State != store.StateDisabled {
		t.Errorf("state = %q, want disabled", got.State)
	}
}

func TestEnableUserRejectsAUserThatDoesNotExist(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.EnableUser(t.Context(), env.admin, 999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want %v", err, store.ErrNotFound)
	}
}

func TestListUsersReturnsEveryUser(t *testing.T) {
	env := newTestEnv(t)

	got, err := env.service.ListUsers(t.Context(), env.admin)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}

	want := []store.User{env.admin, env.alice, env.bob}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListUsersRejectsANonAdmin(t *testing.T) {
	env := newTestEnv(t)

	_, err := env.service.ListUsers(t.Context(), env.alice)
	if !errors.Is(err, service.ErrForbidden) {
		t.Errorf("error = %v, want %v", err, service.ErrForbidden)
	}
}

func TestUpdateDefaultDestination(t *testing.T) {
	env := newTestEnv(t)

	got, err := env.service.UpdateDefaultDestination(t.Context(), env.alice, otherDestination)
	if err != nil {
		t.Fatalf("update default destination: %v", err)
	}

	if got.DefaultDestination != otherDestination {
		t.Errorf("default destination = %q, want %q", got.DefaultDestination, otherDestination)
	}
}

func TestUpdateDefaultDestinationRejectsANonAddress(t *testing.T) {
	env := newTestEnv(t)

	_, err := env.service.UpdateDefaultDestination(t.Context(), env.alice, "not an address")
	if !errors.Is(err, service.ErrInvalid) {
		t.Errorf("error = %v, want %v", err, service.ErrInvalid)
	}
}

func TestUpdateDefaultDestinationLeavesOtherUsersUnchanged(t *testing.T) {
	env := newTestEnv(t)

	_, err := env.service.UpdateDefaultDestination(t.Context(), env.alice, otherDestination)
	if err != nil {
		t.Fatalf("update default destination: %v", err)
	}

	got, err := env.store.FindUserByIdentity(t.Context(), env.bob.Issuer, env.bob.Subject)
	if err != nil {
		t.Fatalf("find user by identity: %v", err)
	}

	if got != env.bob {
		t.Errorf("got %+v, want %+v", got, env.bob)
	}
}

func findTestUser(t *testing.T, env *testEnv, userID int64) store.User {
	t.Helper()

	got, err := env.store.FindUserByID(t.Context(), userID)
	if err != nil {
		t.Fatalf("find user by id: %v", err)
	}

	return got
}
