package store_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

var specialCharacters = []struct {
	name  string
	value string
}{
	{"empty", ""},
	{"sql injection", "'; DROP TABLE aliases; --"},
	{"single quote", "it's"},
	{"double quote", `say "hi"`},
	{"backslash", `back\slash`},
	{"percent and question mark", "100% sure?"},
	{"placeholder lookalikes", "?0 ?1 :name @param $1"},
	{"new line", "first\nsecond"},
	{"unicode", "café 日本語 🙂"},
}

func TestUserKeepsSpecialCharacters(t *testing.T) {
	for _, tt := range specialCharacters {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)
			created := createTestUserFromIssuer(t, testStore, tt.value, tt.value)

			_, err := testStore.UpdateUserDefaultDestination(t.Context(), created.ID, tt.value)
			if err != nil {
				t.Fatalf("update user default destination: %v", err)
			}

			got, err := testStore.FindUserByIdentity(t.Context(), tt.value, tt.value)
			if err != nil {
				t.Fatalf("find user by identity: %v", err)
			}

			want := store.User{
				ID:                 created.ID,
				Issuer:             tt.value,
				Subject:            tt.value,
				Role:               store.RoleAdmin,
				State:              store.StateEnabled,
				DefaultDestination: tt.value,
				CreatedAt:          created.CreatedAt,
			}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestApprovedDomainKeepsSpecialCharacters(t *testing.T) {
	for _, tt := range specialCharacters {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)

			createTestApprovedDomain(t, testStore, tt.value)

			got := listTestApprovedDomains(t, testStore)

			want := []string{tt.value}
			if !slices.Equal(got, want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestAliasKeepsSpecialCharacters(t *testing.T) {
	for _, tt := range specialCharacters {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)
			owner := createTestUser(t, testStore, exampleName)

			params := store.CreateAliasParams{
				OwnerID:     owner.ID,
				Domain:      tt.value,
				LocalPart:   tt.value,
				Destination: tt.value,
				Site:        tt.value,
				Note:        tt.value,
			}

			created, err := testStore.CreateAlias(t.Context(), params)
			if err != nil {
				t.Fatalf("create alias: %v", err)
			}

			got, err := testStore.FindAliasByID(t.Context(), created.ID)
			if err != nil {
				t.Fatalf("find alias by id: %v", err)
			}

			want := store.Alias{
				ID:          created.ID,
				OwnerID:     owner.ID,
				Domain:      tt.value,
				LocalPart:   tt.value,
				Destination: tt.value,
				Site:        tt.value,
				Note:        tt.value,
				State:       store.StatePending,
				CreatedAt:   created.CreatedAt,
				UpdatedAt:   created.UpdatedAt,
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestAliasNoteKeepsSpecialCharacters(t *testing.T) {
	for _, tt := range specialCharacters {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)
			owner := createTestUser(t, testStore, exampleName)
			created := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

			got, err := testStore.UpdateAliasNote(t.Context(), created.ID, tt.value)
			if err != nil {
				t.Fatalf("update alias note: %v", err)
			}

			if got.Note != tt.value {
				t.Errorf("note = %q, want %q", got.Note, tt.value)
			}
		})
	}
}

func TestListAliasesBySiteKeepsSpecialCharacters(t *testing.T) {
	for _, tt := range specialCharacters {
		t.Run(tt.name, func(t *testing.T) {
			testStore := newTestStore(t)
			owner := createTestUser(t, testStore, exampleName)

			alias := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, tt.value)

			got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{Site: tt.value})

			want := []store.Alias{alias}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}
