package store_test

import (
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestCreateAlias(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	params := store.CreateAliasParams{
		OwnerID:     owner.ID,
		Domain:      exampleDomain,
		LocalPart:   exampleLocalPart,
		Destination: exampleDestination,
		Site:        "github.com",
		Note:        exampleNote,
	}

	got, err := testStore.CreateAlias(t.Context(), params)
	if err != nil {
		t.Fatalf("create alias: %v", err)
	}

	want := store.Alias{
		ID:          got.ID,
		OwnerID:     params.OwnerID,
		Domain:      params.Domain,
		LocalPart:   params.LocalPart,
		Destination: params.Destination,
		Site:        params.Site,
		Note:        params.Note,
		State:       store.StatePending,
		CreatedAt:   got.CreatedAt,
		UpdatedAt:   got.UpdatedAt,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCreateAliasSetsTimestamps(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		testStore := newTestStore(t)
		owner := createTestUser(t, testStore, exampleName)

		got := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

		if !got.CreatedAt.Equal(time.Now()) {
			t.Errorf("created at = %v, want %v", got.CreatedAt, time.Now())
		}

		if !got.UpdatedAt.Equal(time.Now()) {
			t.Errorf("updated at = %v, want %v", got.UpdatedAt, time.Now())
		}
	})
}

func TestCreateAliasRejectsUnknownOwner(t *testing.T) {
	testStore := newTestStore(t)

	params := store.CreateAliasParams{
		OwnerID:     999,
		Domain:      exampleDomain,
		LocalPart:   exampleLocalPart,
		Destination: exampleDestination,
	}

	_, err := testStore.CreateAlias(t.Context(), params)
	if err == nil {
		t.Error("want an error, got nil")
	}
}

func TestCreateAliasRejectsAddressInUse(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

	params := store.CreateAliasParams{
		OwnerID:     owner.ID,
		Domain:      exampleDomain,
		LocalPart:   exampleLocalPart,
		Destination: exampleDestination,
	}

	_, err := testStore.CreateAlias(t.Context(), params)
	if !errors.Is(err, store.ErrExists) {
		t.Errorf("error = %v, want ErrExists", err)
	}
}

func TestCreateAliasRejectsAddressInUseByAnotherOwner(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	other := createTestUser(t, testStore, "bob")

	createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

	params := store.CreateAliasParams{
		OwnerID:     other.ID,
		Domain:      exampleDomain,
		LocalPart:   exampleLocalPart,
		Destination: exampleDestination,
	}

	_, err := testStore.CreateAlias(t.Context(), params)
	if !errors.Is(err, store.ErrExists) {
		t.Errorf("error = %v, want ErrExists", err)
	}
}

func TestCreateAliasRejectsAddressOfDeletedAlias(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	existing := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

	deleteTestAlias(t, testStore, existing.ID)

	params := store.CreateAliasParams{
		OwnerID:     owner.ID,
		Domain:      exampleDomain,
		LocalPart:   exampleLocalPart,
		Destination: exampleDestination,
	}

	_, err := testStore.CreateAlias(t.Context(), params)
	if !errors.Is(err, store.ErrExists) {
		t.Errorf("error = %v, want ErrExists", err)
	}
}

func TestCreateAliasAllowsSameLocalPartOnAnotherDomain(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")
	createTestAlias(t, testStore, owner.ID, "example.org", exampleLocalPart, "")
}

func TestCreateAliasAllowsAnotherLocalPartOnTheSameDomain(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")
	createTestAlias(t, testStore, owner.ID, exampleDomain, "abd", "")
}

func TestFindAliasByIDAmongNoAddresses(t *testing.T) {
	testStore := newTestStore(t)

	_, err := testStore.FindAliasByID(t.Context(), 999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestFindAliasByIDAmongOneAddress(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	created := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "github.com")

	got, err := testStore.FindAliasByID(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("find alias by id: %v", err)
	}

	if !reflect.DeepEqual(got, created) {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestFindAliasByIDAmongSeveralAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	aliases := []store.Alias{
		createTestAlias(t, testStore, owner.ID, exampleDomain, "first", ""),
		createTestAlias(t, testStore, owner.ID, exampleDomain, "second", ""),
		createTestAlias(t, testStore, owner.ID, exampleDomain, "third", ""),
	}

	for _, want := range aliases {
		t.Run(want.LocalPart, func(t *testing.T) {
			got, err := testStore.FindAliasByID(t.Context(), want.ID)
			if err != nil {
				t.Fatalf("find alias by id: %v", err)
			}

			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestEnableAlias(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	created := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

	got, err := testStore.EnableAlias(t.Context(), created.ID, exampleRoutingRuleID)
	if err != nil {
		t.Fatalf("enable alias: %v", err)
	}

	routingRuleID := int64(exampleRoutingRuleID)

	want := created
	want.State = store.StateEnabled
	want.RoutingRuleID = &routingRuleID
	want.UpdatedAt = got.UpdatedAt

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestEnableAliasStoresNewRuleAfterDisable(t *testing.T) {
	const newRoutingRuleID = exampleRoutingRuleID + 1

	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	alias := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

	enableTestAlias(t, testStore, alias.ID)

	disableTestAlias(t, testStore, alias.ID)

	got, err := testStore.EnableAlias(t.Context(), alias.ID, newRoutingRuleID)
	if err != nil {
		t.Fatalf("enable alias again: %v", err)
	}

	if got.RoutingRuleID == nil || *got.RoutingRuleID != newRoutingRuleID {
		t.Errorf("routing rule id = %v, want %d", got.RoutingRuleID, newRoutingRuleID)
	}
}

func TestDisableAlias(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	created := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")
	enabled := enableTestAlias(t, testStore, created.ID)

	got := disableTestAlias(t, testStore, created.ID)

	want := enabled
	want.State = store.StateDisabled
	want.RoutingRuleID = nil
	want.UpdatedAt = got.UpdatedAt

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDeleteAlias(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	created := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")
	enabled := enableTestAlias(t, testStore, created.ID)

	got := deleteTestAlias(t, testStore, created.ID)

	want := enabled
	want.State = store.StateDeleted
	want.RoutingRuleID = nil
	want.UpdatedAt = got.UpdatedAt

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateAliasDestination(t *testing.T) {
	const newDestination = "new@example.org"

	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	created := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")
	enabled := enableTestAlias(t, testStore, created.ID)

	got, err := testStore.UpdateAliasDestination(t.Context(), created.ID, newDestination)
	if err != nil {
		t.Fatalf("update alias destination: %v", err)
	}

	want := enabled
	want.Destination = newDestination
	want.UpdatedAt = got.UpdatedAt

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateAliasNote(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	created := createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

	got, err := testStore.UpdateAliasNote(t.Context(), created.ID, exampleNote)
	if err != nil {
		t.Fatalf("update alias note: %v", err)
	}

	want := created
	want.Note = exampleNote
	want.UpdatedAt = got.UpdatedAt

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesAmongNoAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{})

	if len(got) != 0 {
		t.Errorf("got %+v, want nothing", got)
	}
}

func TestListAliasesAmongOneOwnAddress(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	alias := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "")

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{})

	want := []store.Alias{alias}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesAmongSeveralOwnAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	first := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "")
	second := createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "")
	third := createTestAlias(t, testStore, owner.ID, exampleDomain, "third", "")

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{})

	want := []store.Alias{first, second, third}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesAmongOwnAndOthersAddresses(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	first := createTestAlias(t, testStore, alice.ID, exampleDomain, "first", "")
	createTestAlias(t, testStore, bob.ID, exampleDomain, "second", "")
	third := createTestAlias(t, testStore, alice.ID, exampleDomain, "third", "")

	got := listTestAliases(t, testStore, alice.ID, store.AliasFilter{})

	want := []store.Alias{first, third}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesAmongOnlyOthersAddresses(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	createTestAlias(t, testStore, bob.ID, exampleDomain, "first", "")
	createTestAlias(t, testStore, bob.ID, exampleDomain, "second", "")

	got := listTestAliases(t, testStore, alice.ID, store.AliasFilter{})

	if len(got) != 0 {
		t.Errorf("got %+v, want nothing", got)
	}
}

func TestListAliasesForUnsetOwnerReturnsNothing(t *testing.T) {
	const unsetOwnerID = 0

	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)
	createTestAlias(t, testStore, owner.ID, exampleDomain, exampleLocalPart, "")

	got := listTestAliases(t, testStore, unsetOwnerID, store.AliasFilter{})

	if len(got) != 0 {
		t.Errorf("got %+v, want nothing", got)
	}
}

func TestListAliasesBySiteAmongOneMatchingAddress(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	alias := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "github.com")

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{Site: "github.com"})

	want := []store.Alias{alias}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesBySiteAmongSeveralMatchingAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	first := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "github.com")
	second := createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "github.com")

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{Site: "github.com"})

	want := []store.Alias{first, second}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesBySiteAmongOneMatchingOfSeveral(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	gitHubAlias := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "github.com")
	createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "shop.example")

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{Site: "github.com"})

	want := []store.Alias{gitHubAlias}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesBySiteAmongNoMatchingAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "shop.example")
	createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "news.example")

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{Site: "github.com"})

	if len(got) != 0 {
		t.Errorf("got %+v, want nothing", got)
	}
}

func TestListAliasesByStateAmongOneMatchingOfSeveral(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	enabled := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "")
	createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "")

	enabled = enableTestAlias(t, testStore, enabled.ID)

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{State: store.StateEnabled})

	want := []store.Alias{enabled}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesSkipsDeletedAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	kept := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "")
	removed := createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "")

	deleteTestAlias(t, testStore, removed.ID)

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{})

	want := []store.Alias{kept}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesByStateDeletedReturnsDeletedAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "")
	removed := createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "")

	removed = deleteTestAlias(t, testStore, removed.ID)

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{State: store.StateDeleted})

	want := []store.Alias{removed}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesIgnoresAnEmptySite(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	gitHubAlias := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "github.com")
	shopAlias := createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "shop.example")

	got := listTestAliases(t, testStore, owner.ID, store.AliasFilter{})

	want := []store.Alias{gitHubAlias, shopAlias}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesCombinesOwnerAndSite(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	createTestAlias(t, testStore, alice.ID, exampleDomain, "first", "github.com")
	createTestAlias(t, testStore, alice.ID, exampleDomain, "second", "shop.example")
	bobGitHub := createTestAlias(t, testStore, bob.ID, exampleDomain, "third", "github.com")

	got := listTestAliases(t, testStore, bob.ID, store.AliasFilter{Site: "github.com"})

	want := []store.Alias{bobGitHub}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesCombinesOwnerAndDomain(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	aliceOnDomain := createTestAlias(t, testStore, alice.ID, exampleDomain, "first", "")
	createTestAlias(t, testStore, alice.ID, "example.org", "second", "")
	createTestAlias(t, testStore, bob.ID, exampleDomain, "third", "")

	got := listTestAliases(t, testStore, alice.ID, store.AliasFilter{Domain: exampleDomain})

	want := []store.Alias{aliceOnDomain}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesCombinesOwnerAndState(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	aliceAlias := createTestAlias(t, testStore, alice.ID, exampleDomain, "first", "")
	bobAlias := createTestAlias(t, testStore, bob.ID, exampleDomain, "second", "")

	enableTestAlias(t, testStore, aliceAlias.ID)
	bobAlias = enableTestAlias(t, testStore, bobAlias.ID)

	got := listTestAliases(t, testStore, bob.ID, store.AliasFilter{State: store.StateEnabled})

	want := []store.Alias{bobAlias}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesAmongNoAddresses(t *testing.T) {
	testStore := newTestStore(t)

	got := listAllTestAliases(t, testStore, store.AliasFilter{})

	if len(got) != 0 {
		t.Errorf("got %+v, want nothing", got)
	}
}

func TestListAllAliasesAmongOneAddress(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	alias := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "")

	got := listAllTestAliases(t, testStore, store.AliasFilter{})

	want := []store.Alias{alias}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesAmongSeveralOwnersAddresses(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	aliceAlias := createTestAlias(t, testStore, alice.ID, exampleDomain, "first", "")
	bobAlias := createTestAlias(t, testStore, bob.ID, exampleDomain, "second", "")

	got := listAllTestAliases(t, testStore, store.AliasFilter{})

	want := []store.Alias{aliceAlias, bobAlias}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesBySite(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	aliceGitHub := createTestAlias(t, testStore, alice.ID, exampleDomain, "first", "github.com")
	createTestAlias(t, testStore, alice.ID, exampleDomain, "second", "shop.example")
	bobGitHub := createTestAlias(t, testStore, bob.ID, exampleDomain, "third", "github.com")

	got := listAllTestAliases(t, testStore, store.AliasFilter{Site: "github.com"})

	want := []store.Alias{aliceGitHub, bobGitHub}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesByDomain(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	aliceOnDomain := createTestAlias(t, testStore, alice.ID, exampleDomain, "first", "")
	createTestAlias(t, testStore, alice.ID, "example.org", "second", "")
	bobOnDomain := createTestAlias(t, testStore, bob.ID, exampleDomain, "third", "")

	got := listAllTestAliases(t, testStore, store.AliasFilter{Domain: exampleDomain})

	want := []store.Alias{aliceOnDomain, bobOnDomain}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesByState(t *testing.T) {
	testStore := newTestStore(t)
	alice := createTestUser(t, testStore, exampleName)
	bob := createTestUser(t, testStore, "bob")

	createTestAlias(t, testStore, alice.ID, exampleDomain, "first", "")
	bobAlias := createTestAlias(t, testStore, bob.ID, exampleDomain, "second", "")

	bobAlias = enableTestAlias(t, testStore, bobAlias.ID)

	got := listAllTestAliases(t, testStore, store.AliasFilter{State: store.StateEnabled})

	want := []store.Alias{bobAlias}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesSkipsDeletedAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	kept := createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "")
	removed := createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "")

	deleteTestAlias(t, testStore, removed.ID)

	got := listAllTestAliases(t, testStore, store.AliasFilter{})

	want := []store.Alias{kept}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesByStateDeletedReturnsDeletedAddresses(t *testing.T) {
	testStore := newTestStore(t)
	owner := createTestUser(t, testStore, exampleName)

	createTestAlias(t, testStore, owner.ID, exampleDomain, "first", "")
	removed := createTestAlias(t, testStore, owner.ID, exampleDomain, "second", "")

	removed = deleteTestAlias(t, testStore, removed.ID)

	got := listAllTestAliases(t, testStore, store.AliasFilter{State: store.StateDeleted})

	want := []store.Alias{removed}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func createTestAlias(t *testing.T, testStore *store.Store, ownerID int64, domain, localPart, site string) store.Alias {
	t.Helper()

	params := store.CreateAliasParams{
		OwnerID:     ownerID,
		Domain:      domain,
		LocalPart:   localPart,
		Destination: exampleDestination,
		Site:        site,
	}

	alias, err := testStore.CreateAlias(t.Context(), params)
	if err != nil {
		t.Fatalf("create alias %s@%s: %v", localPart, domain, err)
	}

	return alias
}

func deleteTestAlias(t *testing.T, testStore *store.Store, aliasID int64) store.Alias {
	t.Helper()

	alias, err := testStore.DeleteAlias(t.Context(), aliasID)
	if err != nil {
		t.Fatalf("delete alias %d: %v", aliasID, err)
	}

	return alias
}

func disableTestAlias(t *testing.T, testStore *store.Store, aliasID int64) store.Alias {
	t.Helper()

	alias, err := testStore.DisableAlias(t.Context(), aliasID)
	if err != nil {
		t.Fatalf("disable alias %d: %v", aliasID, err)
	}

	return alias
}

func enableTestAlias(t *testing.T, testStore *store.Store, aliasID int64) store.Alias {
	t.Helper()

	alias, err := testStore.EnableAlias(t.Context(), aliasID, exampleRoutingRuleID)
	if err != nil {
		t.Fatalf("enable alias %d: %v", aliasID, err)
	}

	return alias
}

func listAllTestAliases(t *testing.T, testStore *store.Store, filter store.AliasFilter) []store.Alias {
	t.Helper()

	aliases, err := testStore.ListAllAliases(t.Context(), filter)
	if err != nil {
		t.Fatalf("list all aliases: %v", err)
	}

	return aliases
}

func listTestAliases(t *testing.T, testStore *store.Store, ownerID int64, filter store.AliasFilter) []store.Alias {
	t.Helper()

	aliases, err := testStore.ListAliases(t.Context(), ownerID, filter)
	if err != nil {
		t.Fatalf("list aliases for owner %d: %v", ownerID, err)
	}

	return aliases
}
