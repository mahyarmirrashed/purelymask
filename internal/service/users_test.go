package service_test

import (
	"errors"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/service"
)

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
