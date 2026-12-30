package service_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestListDomainsReturnsTheApprovedDomainsInOrder(t *testing.T) {
	env := newTestEnv(t)
	approveTestDomain(t, env, anotherDomain)

	got, err := env.service.ListDomains(t.Context())
	if err != nil {
		t.Fatalf("list domains: %v", err)
	}

	want := []string{anotherDomain, exampleDomain}
	if !slices.Equal(got, want) {
		t.Errorf("domains = %v, want %v", got, want)
	}
}

func TestListDomainsDoesNotNeedPurelymail(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.fail(opListDomains)

	got, err := env.service.ListDomains(t.Context())
	if err != nil {
		t.Fatalf("list domains: %v", err)
	}

	if !slices.Equal(got, []string{exampleDomain}) {
		t.Errorf("domains = %v, want %v", got, []string{exampleDomain})
	}
}

func TestListAllDomainsReturnsEveryDomainOnTheAccountApprovedOrNot(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.domains = append(env.purelymail.domains, purelymail.Domain{Name: unapprovedDomain})

	got, err := env.service.ListAllDomains(t.Context(), env.admin)
	if err != nil {
		t.Fatalf("list all domains: %v", err)
	}

	want := []string{exampleDomain, unapprovedDomain}
	if !slices.Equal(got, want) {
		t.Errorf("domains = %v, want %v", got, want)
	}
}

func TestListAllDomainsRejectsAUser(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.fail(opListDomains)

	_, err := env.service.ListAllDomains(t.Context(), env.alice)
	if !errors.Is(err, service.ErrForbidden) {
		t.Errorf("error = %v, want %v", err, service.ErrForbidden)
	}
}

func TestListAllDomainsWhenListingPurelymailDomainsFailsReturnsTheError(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.fail(opListDomains)

	_, err := env.service.ListAllDomains(t.Context(), env.admin)
	if !errors.Is(err, errFake) {
		t.Errorf("error = %v, want the fake failure", err)
	}
}

func TestApproveDomainLetsUsersCreateAliasesOnIt(t *testing.T) {
	env := newTestEnv(t)
	approveTestDomain(t, env, anotherDomain)

	got, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Domain: anotherDomain})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if got.Domain != anotherDomain {
		t.Errorf("domain = %q, want %q", got.Domain, anotherDomain)
	}
}

func TestApproveDomainMatchesPurelymailNamesIgnoringCase(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.domains = append(env.purelymail.domains, purelymail.Domain{Name: "Mixed.Example"})

	err := env.service.ApproveDomain(t.Context(), env.admin, "mixed.example")
	if err != nil {
		t.Fatalf("approve domain: %v", err)
	}

	assertDomainApproved(t, env, "mixed.example")
}

func TestApproveDomainRejectsANonAdmin(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.domains = append(env.purelymail.domains, purelymail.Domain{Name: anotherDomain})

	err := env.service.ApproveDomain(t.Context(), env.alice, anotherDomain)
	if !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, service.ErrForbidden)
	}

	_, err = env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Domain: anotherDomain})
	if !errors.Is(err, service.ErrInvalid) {
		t.Errorf("create error = %v, want %v, because the domain is not approved", err, service.ErrInvalid)
	}
}

func TestApproveDomainRejectsDomainThatPurelymailDoesNotList(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.ApproveDomain(t.Context(), env.admin, anotherDomain)
	if !errors.Is(err, service.ErrInvalid) {
		t.Errorf("error = %v, want %v", err, service.ErrInvalid)
	}
}

func TestApproveDomainWhenListingPurelymailDomainsFailsLeavesTheDomainUnapproved(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.domains = append(env.purelymail.domains, purelymail.Domain{Name: anotherDomain})
	env.purelymail.fail(opListDomains)

	err := env.service.ApproveDomain(t.Context(), env.admin, anotherDomain)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	got, err := env.store.ListApprovedDomains(t.Context())
	if err != nil {
		t.Fatalf("list approved domains: %v", err)
	}

	want := []string{exampleDomain}
	if !slices.Equal(got, want) {
		t.Errorf("approved domains = %v, want %v", got, want)
	}
}

func TestApproveDomainRejectsDomainThatIsAlreadyApproved(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.ApproveDomain(t.Context(), env.admin, exampleDomain)
	if !errors.Is(err, store.ErrExists) {
		t.Errorf("error = %v, want %v", err, store.ErrExists)
	}
}

func TestUnapproveDomainStopsNewAliasesOnIt(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("unapprove domain: %v", err)
	}

	_, err = env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{})
	if !errors.Is(err, service.ErrInvalid) {
		t.Errorf("error = %v, want %v", err, service.ErrInvalid)
	}
}

func TestUnapproveDomainDisablesEveryUsersEnabledAliasesAndRemovesTheirRules(t *testing.T) {
	env := newTestEnv(t)
	first := createTestAlias(t, env, env.alice)
	second := createTestAlias(t, env, env.bob)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("unapprove domain: %v", err)
	}

	for _, created := range []store.Alias{first, second} {
		got := findTestAlias(t, env, created.ID)

		if got.State != store.StateDisabled {
			t.Errorf("alias %d state = %q, want disabled", created.ID, got.State)
		}
	}

	if len(env.purelymail.rules) != 0 {
		t.Errorf("rules = %+v, want none", env.purelymail.rules)
	}
}

func TestUnapproveDomainLeavesAliasesOnOtherDomains(t *testing.T) {
	env := newTestEnv(t)
	approveTestDomain(t, env, anotherDomain)

	other, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Domain: anotherDomain})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	err = env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("unapprove domain: %v", err)
	}

	assertAliasUnchanged(t, env, other)

	if len(env.purelymail.rules) != 1 {
		t.Errorf("rules = %+v, want the one of the other domain", env.purelymail.rules)
	}
}

func TestUnapproveDomainLeavesDisabledAndDeletedAliases(t *testing.T) {
	env := newTestEnv(t)
	disabled := aliasInState(t, env, env.alice, store.StateDisabled)
	deleted := aliasInState(t, env, env.alice, store.StateDeleted)
	env.purelymail.fail(opDeleteRoutingRule) // would fail if it were called

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("unapprove domain: %v", err)
	}

	assertAliasUnchanged(t, env, disabled)
	assertAliasUnchanged(t, env, deleted)
}

func TestUnapproveDomainDisablesAPendingAliasWithNoRule(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAlias(t, env, env.bob)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("unapprove domain: %v", err)
	}

	got := findTestAlias(t, env, pending.ID)

	if got.State != store.StateDisabled || len(env.purelymail.rules) != 0 {
		t.Errorf("alias = %+v, rules = %+v, want disabled and no rules", got, env.purelymail.rules)
	}
}

func TestUnapproveDomainRemovesTheRuleOfAPendingAlias(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAliasWithRule(t, env, env.bob)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("unapprove domain: %v", err)
	}

	got := findTestAlias(t, env, pending.ID)

	if got.State != store.StateDisabled || len(env.purelymail.rules) != 0 {
		t.Errorf("alias = %+v, rules = %+v, want disabled and no rules", got, env.purelymail.rules)
	}
}

func TestUnapproveDomainDisablesPendingAndEnabledAliasesTogether(t *testing.T) {
	env := newTestEnv(t)
	pendingWithNoRule := createPendingAlias(t, env, env.alice)
	enabled := createTestAlias(t, env, env.alice)
	pendingWithRule := createPendingAliasWithRule(t, env, env.alice)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("unapprove domain: %v", err)
	}

	for _, created := range []store.Alias{pendingWithNoRule, enabled, pendingWithRule} {
		got := findTestAlias(t, env, created.ID)

		if got.State != store.StateDisabled {
			t.Errorf("alias %d state = %q, want disabled", created.ID, got.State)
		}
	}

	if len(env.purelymail.rules) != 0 {
		t.Errorf("rules = %+v, want none", env.purelymail.rules)
	}
}

func TestUnapproveDomainWhenTheRuleOfAPendingAliasCannotBeDeletedKeepsTheDomain(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAliasWithRule(t, env, env.bob)
	env.purelymail.fail(opDeleteRoutingRule)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	assertAliasUnchanged(t, env, pending)
	assertDomainApproved(t, env, exampleDomain)
}

func TestUnapproveDomainWhenLookingUpTheRuleOfAPendingAliasFailsKeepsTheDomain(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAlias(t, env, env.bob)
	env.purelymail.fail(opFindRoutingRuleID)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	assertAliasUnchanged(t, env, pending)
	assertDomainApproved(t, env, exampleDomain)
}

func TestUnapproveDomainWhenARuleCannotBeDeletedKeepsTheDomain(t *testing.T) {
	env := newTestEnv(t)
	enabled := createTestAlias(t, env, env.alice)
	env.purelymail.fail(opDeleteRoutingRule)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	assertAliasUnchanged(t, env, enabled)
	assertDomainApproved(t, env, exampleDomain)
}

func TestUnapproveDomainRejectsANonAdmin(t *testing.T) {
	env := newTestEnv(t)
	enabled := createTestAlias(t, env, env.alice)

	err := env.service.UnapproveDomain(t.Context(), env.alice, exampleDomain)
	if !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, service.ErrForbidden)
	}

	assertAliasUnchanged(t, env, enabled)
	assertDomainApproved(t, env, exampleDomain)
}

func TestUnapproveDomainRejectsDomainThatIsNotApproved(t *testing.T) {
	env := newTestEnv(t)

	err := env.service.UnapproveDomain(t.Context(), env.admin, anotherDomain)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want %v", err, store.ErrNotFound)
	}
}

func TestAliasesComeBackWhenTheDomainIsApprovedAgain(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	err := env.service.UnapproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("unapprove domain: %v", err)
	}

	err = env.service.ApproveDomain(t.Context(), env.admin, exampleDomain)
	if err != nil {
		t.Fatalf("approve domain: %v", err)
	}

	got, err := env.service.EnableAlias(t.Context(), env.alice, created.ID)
	if err != nil {
		t.Fatalf("enable: %v", err)
	}

	if got.State != store.StateEnabled {
		t.Errorf("state = %q, want enabled", got.State)
	}
}

func assertDomainApproved(t *testing.T, env *testEnv, domain string) {
	t.Helper()

	approved, err := env.store.ListApprovedDomains(t.Context())
	if err != nil {
		t.Fatalf("list approved domains: %v", err)
	}

	if !slices.Contains(approved, domain) {
		t.Errorf("approved domains = %v, want %q among them", approved, domain)
	}
}
