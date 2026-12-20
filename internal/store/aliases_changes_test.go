package store_test

import (
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

type aliasChange struct {
	name  string
	apply func(t *testing.T, testStore *store.Store, aliasID int64) (store.Alias, error)
}

var aliasChanges = []aliasChange{
	{"enable", func(t *testing.T, testStore *store.Store, aliasID int64) (store.Alias, error) {
		return testStore.EnableAlias(t.Context(), aliasID, exampleRoutingRuleID)
	}},
	{"disable", func(t *testing.T, testStore *store.Store, aliasID int64) (store.Alias, error) {
		return testStore.DisableAlias(t.Context(), aliasID)
	}},
	{"delete", func(t *testing.T, testStore *store.Store, aliasID int64) (store.Alias, error) {
		return testStore.DeleteAlias(t.Context(), aliasID)
	}},
	{"update destination", func(t *testing.T, testStore *store.Store, aliasID int64) (store.Alias, error) {
		return testStore.UpdateAliasDestination(t.Context(), aliasID, "new@example.org")
	}},
	{"update note", func(t *testing.T, testStore *store.Store, aliasID int64) (store.Alias, error) {
		return testStore.UpdateAliasNote(t.Context(), aliasID, exampleNote)
	}},
}

func TestEveryChangeRejectsADeletedAlias(t *testing.T) {
	for _, tt := range aliasChanges {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)
			owner := createTestUser(t, testStore, exampleName)
			alias := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

			deleteTestAlias(t, testStore, alias.ID)

			_, err := tt.apply(t, testStore, alias.ID)
			if !errors.Is(err, store.ErrDeleted) {
				t.Errorf("error = %v, want ErrDeleted", err)
			}
		})
	}
}

func TestChangesToADeletedAliasLeaveItUnchanged(t *testing.T) {
	for _, tt := range aliasChanges {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)
			owner := createTestUser(t, testStore, exampleName)
			alias := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

			deleted := deleteTestAlias(t, testStore, alias.ID)

			_, _ = tt.apply(t, testStore, alias.ID) // the error has its own test

			got, err := testStore.FindAliasByID(t.Context(), alias.ID)
			if err != nil {
				t.Fatalf("find alias by id: %v", err)
			}

			if !reflect.DeepEqual(got, deleted) {
				t.Errorf("got %+v, want %+v", got, deleted)
			}
		})
	}
}

func TestEveryChangeRejectsAMissingAlias(t *testing.T) {
	const missingAliasID = 999

	for _, tt := range aliasChanges {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)

			_, err := tt.apply(t, testStore, missingAliasID)
			if !errors.Is(err, store.ErrNotFound) {
				t.Errorf("error = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestChangesToAnAliasLeaveOtherAliasesUnchanged(t *testing.T) {
	for _, tt := range aliasChanges {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)
			owner := createTestUser(t, testStore, exampleName)
			target := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")
			other := createTestAlias(t, testStore, owner.ID, exampleDomain, "abd", "")

			_, err := tt.apply(t, testStore, target.ID)
			if err != nil {
				t.Fatalf("%s: %v", tt.name, err)
			}

			got, err := testStore.FindAliasByID(t.Context(), other.ID)
			if err != nil {
				t.Fatalf("find alias by id: %v", err)
			}

			if !reflect.DeepEqual(got, other) {
				t.Errorf("got %+v, want %+v", got, other)
			}
		})
	}
}

func TestChangesToAnAliasSetUpdatedAt(t *testing.T) {
	for _, tt := range aliasChanges {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				testStore := newTestStore(t)
				owner := createTestUser(t, testStore, exampleName)
				created := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

				time.Sleep(time.Hour)

				got, err := tt.apply(t, testStore, created.ID)
				if err != nil {
					t.Fatalf("%s: %v", tt.name, err)
				}

				if !got.UpdatedAt.Equal(time.Now()) {
					t.Errorf("updated at = %v, want %v", got.UpdatedAt, time.Now())
				}
			})
		})
	}
}
