package store_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestCreateApprovedDomain(t *testing.T) {
	testStore := newTestStore(t)

	err := testStore.CreateApprovedDomain(t.Context(), exampleDomain)
	if err != nil {
		t.Fatalf("create approved domain: %v", err)
	}

	got := listTestApprovedDomains(t, testStore)

	want := []string{exampleDomain}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCreateApprovedDomainRejectsSameDomain(t *testing.T) {
	testStore := newTestStore(t)

	createTestApprovedDomain(t, testStore, exampleDomain)

	err := testStore.CreateApprovedDomain(t.Context(), exampleDomain)
	if !errors.Is(err, store.ErrExists) {
		t.Errorf("error = %v, want ErrExists", err)
	}
}

func TestDeleteApprovedDomainAmongNoDomains(t *testing.T) {
	testStore := newTestStore(t)

	err := testStore.DeleteApprovedDomain(t.Context(), exampleDomain)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteApprovedDomainAmongSeveralDomains(t *testing.T) {
	testStore := newTestStore(t)

	createTestApprovedDomain(t, testStore, "a.example.com")
	createTestApprovedDomain(t, testStore, "b.example.com")

	err := testStore.DeleteApprovedDomain(t.Context(), "a.example.com")
	if err != nil {
		t.Fatalf("delete approved domain: %v", err)
	}

	got := listTestApprovedDomains(t, testStore)

	want := []string{"b.example.com"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestListApprovedDomainsAmongNoDomains(t *testing.T) {
	testStore := newTestStore(t)

	got := listTestApprovedDomains(t, testStore)

	if len(got) != 0 {
		t.Errorf("got %v, want nothing", got)
	}
}

func TestListApprovedDomainsAmongSeveralDomains(t *testing.T) {
	testStore := newTestStore(t)

	createTestApprovedDomain(t, testStore, "b.example.com")
	createTestApprovedDomain(t, testStore, "a.example.com")

	got := listTestApprovedDomains(t, testStore)

	want := []string{"a.example.com", "b.example.com"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func createTestApprovedDomain(t *testing.T, testStore *store.Store, name string) {
	t.Helper()

	err := testStore.CreateApprovedDomain(t.Context(), name)
	if err != nil {
		t.Fatalf("create approved domain %s: %v", name, err)
	}
}

func listTestApprovedDomains(t *testing.T, testStore *store.Store) []string {
	t.Helper()

	names, err := testStore.ListApprovedDomains(t.Context())
	if err != nil {
		t.Fatalf("list approved domains: %v", err)
	}

	return names
}
