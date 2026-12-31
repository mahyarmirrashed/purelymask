package service_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestCreateAlias(t *testing.T) {
	env := newTestEnv(t)

	got, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Site: exampleSite, Note: exampleNote})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if len(env.purelymail.rules) != 1 {
		t.Fatalf("rules = %+v, want one", env.purelymail.rules)
	}

	ruleID := env.purelymail.rules[0].ID
	want := store.Alias{
		ID:            got.ID,
		OwnerID:       env.alice.ID,
		Domain:        exampleDomain,
		LocalPart:     got.LocalPart,
		Destination:   exampleDestination,
		Site:          exampleSite,
		Note:          exampleNote,
		State:         store.StateEnabled,
		RoutingRuleID: &ruleID,
		CreatedAt:     got.CreatedAt,
		UpdatedAt:     got.UpdatedAt,
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestCreateAliasMakesOneRoutingRule(t *testing.T) {
	env := newTestEnv(t)

	got := createTestAlias(t, env, env.alice)

	want := []purelymail.RoutingRule{{
		ID:              *got.RoutingRuleID,
		DomainName:      exampleDomain,
		MatchUser:       got.LocalPart,
		TargetAddresses: []string{exampleDestination},
	}}
	if !reflect.DeepEqual(env.purelymail.rules, want) {
		t.Errorf("rules = %+v, want %+v", env.purelymail.rules, want)
	}
}

func TestCreateAliasWithDestinationIgnoresDefaultDestination(t *testing.T) {
	env := newTestEnv(t)

	got, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Destination: otherDestination})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if got.Destination != otherDestination {
		t.Errorf("destination = %q, want %q", got.Destination, otherDestination)
	}
}

func TestCreateAliasRejectsTheAdmin(t *testing.T) {
	env := newTestEnv(t)

	_, err := env.service.CreateAlias(t.Context(), env.admin, service.CreateParams{})
	if !errors.Is(err, service.ErrAdminOwnsNoAliases) {
		t.Errorf("error = %v, want %v", err, service.ErrAdminOwnsNoAliases)
	}
}

func TestCreateAliasRejectsNoDestinationAndNoDefault(t *testing.T) {
	env := newTestEnv(t)
	noDefault := mustCreateUser(t, env, "carol", "")

	_, err := env.service.CreateAlias(t.Context(), noDefault, service.CreateParams{})
	if !errors.Is(err, service.ErrNoDestination) {
		t.Errorf("error = %v, want %v", err, service.ErrNoDestination)
	}
}

func TestCreateAliasOnARandomApprovedDomainWhenNoneIsGiven(t *testing.T) {
	tests := []struct {
		name       string
		rng        service.RNG
		wantDomain string
	}{
		{"lowest number", func(int) int { return 0 }, anotherDomain},
		{"highest number", func(upperBound int) int { return upperBound - 1 }, exampleDomain},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)
			approveTestDomain(t, env, anotherDomain) // sorts before example.com

			got, err := env.newService(tt.rng).CreateAlias(t.Context(), env.alice, service.CreateParams{})
			if err != nil {
				t.Fatalf("create alias: %v", err)
			}

			if got.Domain != tt.wantDomain {
				t.Errorf("domain = %q, want %q", got.Domain, tt.wantDomain)
			}
		})
	}
}

func TestCreateAliasOnGivenDomain(t *testing.T) {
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

func TestCreateAliasRejectsDomainThatIsNotApproved(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.domains = append(env.purelymail.domains, purelymail.Domain{Name: unapprovedDomain})

	_, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Domain: unapprovedDomain})
	if !errors.Is(err, service.ErrInvalid) {
		t.Errorf("error = %v, want %v", err, service.ErrInvalid)
	}

	assertNoAliasesOrRules(t, env)
}

func TestCreateAliasWhenPurelymailDoesNotListTheDomainLeavesAPendingAlias(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.domains = nil

	_, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{})
	if !errors.Is(err, service.ErrInvalid) {
		t.Fatalf("error = %v, want %v", err, service.ErrInvalid)
	}

	// The row was written before the rule failed, so Reconcile has it to retry
	got := listTestAliases(t, env, env.alice)
	if len(got) != 1 || got[0].State != store.StatePending || len(env.purelymail.rules) != 0 {
		t.Errorf("aliases = %+v, rules = %+v, want one pending alias and no rules", got, env.purelymail.rules)
	}
}

func TestCreateAliasRejectsWhenNoDomainIsApproved(t *testing.T) {
	env := newTestEnv(t)

	err := env.store.DeleteApprovedDomain(t.Context(), exampleDomain)
	if err != nil {
		t.Fatalf("delete approved domain: %v", err)
	}

	_, err = env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{})
	if !errors.Is(err, service.ErrNoApprovedDomain) {
		t.Errorf("error = %v, want %v", err, service.ErrNoApprovedDomain)
	}
}

func TestCreateAliasRejectsDestinationsThatAreNotAddresses(t *testing.T) {
	tests := []struct {
		name        string
		destination string
	}{
		{"no at sign", "me.example.org"},
		{"two at signs", "me@home@example.org"},
		{"a space", "me @example.org"},
		{"a newline", "me@example.org\n"},
		{"a tab", "me\t@example.org"},
		{"no local part", "@example.org"},
		{"no domain", "me@"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)

			_, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Destination: tt.destination})
			if !errors.Is(err, service.ErrInvalid) {
				t.Errorf("error = %v, want %v", err, service.ErrInvalid)
			}

			assertNoAliasesOrRules(t, env)
		})
	}
}

func TestCreateAliasRejectsAddressInUse(t *testing.T) {
	env := newTestEnv(t)
	alwaysFirst := env.newService(func(int) int { return 0 })

	first, err := alwaysFirst.CreateAlias(t.Context(), env.alice, service.CreateParams{})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	_, err = alwaysFirst.CreateAlias(t.Context(), env.alice, service.CreateParams{})
	if !errors.Is(err, store.ErrExists) {
		t.Fatalf("error = %v, want %v", err, store.ErrExists)
	}

	// The first alias is untouched, and no second row or rule was made
	assertAliasUnchanged(t, env, first)

	aliases := listTestAliases(t, env, env.alice)
	if len(aliases) != 1 || len(env.purelymail.rules) != 1 {
		t.Errorf("aliases = %+v, rules = %+v, want one of each", aliases, env.purelymail.rules)
	}
}

func TestCreateAliasWhenTheRuleFailsLeavesAPendingAliasWithNoRule(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.fail(opCreateRoutingRule)

	_, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{})
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	got := listTestAliases(t, env, env.alice)
	if len(got) != 1 || got[0].State != store.StatePending {
		t.Errorf("aliases = %+v, want one pending alias", got)
	}

	if len(env.purelymail.rules) != 0 {
		t.Errorf("rules = %+v, want none", env.purelymail.rules)
	}
}

func TestCreateAliasWhenMarkingEnabledFailsLeavesAPendingAliasWithARule(t *testing.T) {
	env := newTestEnv(t)
	env.store.enableErr = errFake

	_, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{})
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	got := listTestAliases(t, env, env.alice)
	if len(got) != 1 || got[0].State != store.StatePending {
		t.Errorf("aliases = %+v, want one pending alias", got)
	}

	if len(env.purelymail.rules) != 1 {
		t.Errorf("rules = %+v, want one", env.purelymail.rules)
	}
}

func TestDisableAlias(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	got, err := env.service.DisableAlias(t.Context(), env.alice, created.ID)
	if err != nil {
		t.Fatalf("disable: %v", err)
	}

	want := created
	want.State = store.StateDisabled
	want.RoutingRuleID = nil
	want.UpdatedAt = got.UpdatedAt

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDisableAliasRemovesTheRoutingRule(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	disableTestAlias(t, env, env.alice, created.ID)

	if len(env.purelymail.rules) != 0 {
		t.Errorf("rules = %+v, want none", env.purelymail.rules)
	}
}

func TestDisableAliasByAdminOfAnotherUsersAlias(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	got := disableTestAlias(t, env, env.admin, created.ID)

	if got.State != store.StateDisabled {
		t.Errorf("state = %q, want disabled", got.State)
	}
}

func TestDisableAliasWhenTheRuleCannotBeDeletedKeepsTheAliasEnabled(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	env.purelymail.fail(opDeleteRoutingRule)

	_, err := env.service.DisableAlias(t.Context(), env.alice, created.ID)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	assertAliasUnchanged(t, env, created)
}

func TestEnableAlias(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	disableTestAlias(t, env, env.alice, created.ID)

	got, err := env.service.EnableAlias(t.Context(), env.alice, created.ID)
	if err != nil {
		t.Fatalf("enable: %v", err)
	}

	want := []purelymail.RoutingRule{{
		ID:              *got.RoutingRuleID,
		DomainName:      exampleDomain,
		MatchUser:       created.LocalPart,
		TargetAddresses: []string{exampleDestination},
	}}
	if got.State != store.StateEnabled || !reflect.DeepEqual(env.purelymail.rules, want) {
		t.Errorf("state = %q, rules = %+v, want enabled and %+v", got.State, env.purelymail.rules, want)
	}
}

func TestEnableAliasWhenTheRuleFailsKeepsTheAliasDisabled(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	disabled := disableTestAlias(t, env, env.alice, created.ID)
	env.purelymail.fail(opCreateRoutingRule)

	_, err := env.service.EnableAlias(t.Context(), env.alice, created.ID)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	assertAliasUnchanged(t, env, disabled)
}

func TestEnableAliasWhenPurelymailDoesNotListTheDomainKeepsTheAliasDisabled(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	disabled := disableTestAlias(t, env, env.alice, created.ID)
	env.purelymail.domains = nil

	_, err := env.service.EnableAlias(t.Context(), env.alice, created.ID)
	if !errors.Is(err, service.ErrInvalid) {
		t.Fatalf("error = %v, want %v", err, service.ErrInvalid)
	}

	assertAliasUnchanged(t, env, disabled)
}

func TestEnableAliasRejectsDomainThatIsNoLongerApproved(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	disabled := disableTestAlias(t, env, env.alice, created.ID)

	err := env.store.DeleteApprovedDomain(t.Context(), exampleDomain)
	if err != nil {
		t.Fatalf("delete approved domain: %v", err)
	}

	_, err = env.service.EnableAlias(t.Context(), env.alice, created.ID)
	if !errors.Is(err, service.ErrInvalid) {
		t.Fatalf("error = %v, want %v", err, service.ErrInvalid)
	}

	assertAliasUnchanged(t, env, disabled)
}

func TestDeleteAliasThatIsEnabledRemovesItsRule(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	got := deleteTestAlias(t, env, env.alice, created.ID)

	if got.State != store.StateDeleted || len(env.purelymail.rules) != 0 {
		t.Errorf("state = %q, rules = %+v, want deleted and no rules", got.State, env.purelymail.rules)
	}
}

func TestDeleteAliasThatIsDisabled(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	disableTestAlias(t, env, env.alice, created.ID)
	env.purelymail.fail(opDeleteRoutingRule) // would fail if it were called

	got := deleteTestAlias(t, env, env.alice, created.ID)

	if got.State != store.StateDeleted {
		t.Errorf("state = %q, want deleted", got.State)
	}
}

func TestDeleteAliasLeavesRulesWeDidNotCreate(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.addRule(exampleDomain, handmadeLocalPart, []string{handmadeDestination})
	created := createTestAlias(t, env, env.alice)

	deleteTestAlias(t, env, env.alice, created.ID)

	got := env.purelymail.rules
	if len(got) != 1 || got[0].MatchUser != handmadeLocalPart {
		t.Errorf("rules = %+v, want only the handmade rule", got)
	}
}

func TestDeleteAliasWhenTheRuleCannotBeDeletedKeepsTheAliasEnabled(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	env.purelymail.fail(opDeleteRoutingRule)

	_, err := env.service.DeleteAlias(t.Context(), env.alice, created.ID)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	assertAliasUnchanged(t, env, created)
}

func TestRetargetAliasThatIsEnabled(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	got, err := env.service.RetargetAlias(t.Context(), env.alice, created.ID, otherDestination)
	if err != nil {
		t.Fatalf("retarget: %v", err)
	}

	want := []purelymail.RoutingRule{{
		ID:              *got.RoutingRuleID,
		DomainName:      exampleDomain,
		MatchUser:       created.LocalPart,
		TargetAddresses: []string{otherDestination},
	}}
	if got.Destination != otherDestination || !reflect.DeepEqual(env.purelymail.rules, want) {
		t.Errorf(
			"destination = %q, rules = %+v, want %q and %+v",
			got.Destination, env.purelymail.rules, otherDestination, want,
		)
	}
}

func TestRetargetAliasThatIsDisabled(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	disableTestAlias(t, env, env.alice, created.ID)
	env.purelymail.fail(opCreateRoutingRule) // would fail if it were called

	got, err := env.service.RetargetAlias(t.Context(), env.alice, created.ID, otherDestination)
	if err != nil {
		t.Fatalf("retarget: %v", err)
	}

	if got.Destination != otherDestination || got.State != store.StateDisabled {
		t.Errorf("destination = %q, state = %q, want %q and disabled", got.Destination, got.State, otherDestination)
	}
}

func TestRetargetAliasRejectsDestinationsThatAreNotAddresses(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	_, err := env.service.RetargetAlias(t.Context(), env.alice, created.ID, "no-at-sign")
	if !errors.Is(err, service.ErrInvalid) {
		t.Fatalf("error = %v, want %v", err, service.ErrInvalid)
	}

	assertAliasUnchanged(t, env, created)
}

func TestRetargetAliasWhenTheOldRuleCannotBeDeletedKeepsTheAlias(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	env.purelymail.fail(opDeleteRoutingRule)

	_, err := env.service.RetargetAlias(t.Context(), env.alice, created.ID, otherDestination)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	assertAliasUnchanged(t, env, created)
}

func TestRetargetAliasWhenTheNewRuleFailsLeavesTheAliasDisabledWithTheNewDestination(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	env.purelymail.fail(opCreateRoutingRule)

	_, err := env.service.RetargetAlias(t.Context(), env.alice, created.ID, otherDestination)
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	// Reconcile does not repair a disabled alias
	reconcileTestAliases(t, env)

	got := findTestAlias(t, env, created.ID)

	if got.State != store.StateDisabled || got.Destination != otherDestination || len(env.purelymail.rules) != 0 {
		t.Errorf("alias = %+v, rules = %+v, want disabled with %q and no rules", got, env.purelymail.rules, otherDestination)
	}
}

func TestUpdateAliasNote(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	got, err := env.service.UpdateAliasNote(t.Context(), env.alice, created.ID, exampleNote)
	if err != nil {
		t.Fatalf("update note: %v", err)
	}

	if got.Note != exampleNote {
		t.Errorf("note = %q, want %q", got.Note, exampleNote)
	}
}

func TestUpdateAliasNoteOfAPendingAlias(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAlias(t, env, env.alice)

	got, err := env.service.UpdateAliasNote(t.Context(), env.alice, pending.ID, exampleNote)
	if err != nil {
		t.Fatalf("update note: %v", err)
	}

	if got.Note != exampleNote {
		t.Errorf("note = %q, want %q", got.Note, exampleNote)
	}
}

func TestUpdateAliasNoteRejectsDeletedAlias(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	deleteTestAlias(t, env, env.alice, created.ID)

	_, err := env.service.UpdateAliasNote(t.Context(), env.alice, created.ID, exampleNote)
	if !errors.Is(err, store.ErrDeleted) {
		t.Errorf("error = %v, want %v", err, store.ErrDeleted)
	}
}

func TestEveryChangeRejectsAnotherUsersAlias(t *testing.T) {
	for _, tt := range changes {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)
			created := createTestAlias(t, env, env.alice)

			err := tt.apply(t, env, env.bob, created.ID)
			if !errors.Is(err, store.ErrNotFound) {
				t.Fatalf("error = %v, want %v", err, store.ErrNotFound)
			}

			assertAliasUnchanged(t, env, created)
		})
	}
}

func TestEveryChangeRejectsAMissingAlias(t *testing.T) {
	const missingAliasID = 999

	for _, tt := range changes {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)

			err := tt.apply(t, env, env.alice, missingAliasID)
			if !errors.Is(err, store.ErrNotFound) {
				t.Errorf("error = %v, want %v", err, store.ErrNotFound)
			}
		})
	}
}

func TestEveryChangeRejectsAnAliasInTheWrongState(t *testing.T) {
	for _, tt := range changes {
		for _, state := range tt.wrongStates {
			t.Run(tt.name+" a "+string(state)+" alias", func(t *testing.T) {
				env := newTestEnv(t)
				created := aliasInState(t, env, env.alice, state)

				err := tt.apply(t, env, env.alice, created.ID)
				if !errors.Is(err, service.ErrState) {
					t.Fatalf("error = %v, want %v", err, service.ErrState)
				}

				assertAliasUnchanged(t, env, created)
			})
		}
	}
}

func TestFindAliasReturnsTheUsersAlias(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	got, err := env.service.FindAlias(t.Context(), env.alice, created.ID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}

	if !reflect.DeepEqual(got, created) {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestFindAliasReturnsAnyUsersAliasToTheAdmin(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)

	got, err := env.service.FindAlias(t.Context(), env.admin, created.ID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}

	if !reflect.DeepEqual(got, created) {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestFindAliasRejectsAnotherUsersAlias(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.bob)

	_, err := env.service.FindAlias(t.Context(), env.alice, created.ID)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want %v", err, store.ErrNotFound)
	}
}

func TestFindAliasRejectsAnAliasThatDoesNotExist(t *testing.T) {
	env := newTestEnv(t)

	_, err := env.service.FindAlias(t.Context(), env.alice, 999)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want %v", err, store.ErrNotFound)
	}
}

func TestListAliasesReturnsOnlyTheUsersAliases(t *testing.T) {
	env := newTestEnv(t)
	own := createTestAlias(t, env, env.alice)
	createTestAlias(t, env, env.bob)

	got := listTestAliases(t, env, env.alice)

	want := []store.Alias{own}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesBySite(t *testing.T) {
	env := newTestEnv(t)

	matching, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Site: exampleSite})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	createTestAlias(t, env, env.alice)

	got, err := env.service.ListAliases(t.Context(), env.alice, store.AliasFilter{Site: exampleSite})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	want := []store.Alias{matching}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAliasesByDomain(t *testing.T) {
	env := newTestEnv(t)
	approveTestDomain(t, env, anotherDomain)

	onExample, err := env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Domain: exampleDomain})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	_, err = env.service.CreateAlias(t.Context(), env.alice, service.CreateParams{Domain: anotherDomain})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := env.service.ListAliases(t.Context(), env.alice, store.AliasFilter{Domain: exampleDomain})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	want := []store.Alias{onExample}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesReturnsEveryUsersAliasesWithTheirOwners(t *testing.T) {
	env := newTestEnv(t)
	aliceAlias := createTestAlias(t, env, env.alice)
	bobAlias := createTestAlias(t, env, env.bob)

	got, err := env.service.ListAllAliases(t.Context(), env.admin, store.AliasFilter{})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}

	want := []service.AliasWithOwner{
		{Alias: aliceAlias, Owner: env.alice},
		{Alias: bobAlias, Owner: env.bob},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesByStateReturnsDeletedAliasesWithTheirOwners(t *testing.T) {
	env := newTestEnv(t)
	createTestAlias(t, env, env.alice)
	deleted := aliasInState(t, env, env.bob, store.StateDeleted)

	got, err := env.service.ListAllAliases(t.Context(), env.admin, store.AliasFilter{State: store.StateDeleted})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}

	want := []service.AliasWithOwner{{Alias: deleted, Owner: env.bob}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestListAllAliasesRejectsAUser(t *testing.T) {
	env := newTestEnv(t)
	createTestAlias(t, env, env.bob)

	_, err := env.service.ListAllAliases(t.Context(), env.alice, store.AliasFilter{})
	if !errors.Is(err, service.ErrForbidden) {
		t.Errorf("error = %v, want %v", err, service.ErrForbidden)
	}
}

// change is one service call that takes a user and an alias id
type change struct {
	name        string
	apply       func(t *testing.T, env *testEnv, user store.User, aliasID int64) error
	wrongStates []store.State // the states in which the change is refused
}

var changes = []change{
	{"disable", func(t *testing.T, env *testEnv, user store.User, aliasID int64) error {
		_, err := env.service.DisableAlias(t.Context(), user, aliasID)
		return err
	}, []store.State{store.StatePending, store.StateDisabled, store.StateDeleted}},
	{"enable", func(t *testing.T, env *testEnv, user store.User, aliasID int64) error {
		_, err := env.service.EnableAlias(t.Context(), user, aliasID)
		return err
	}, []store.State{store.StatePending, store.StateEnabled, store.StateDeleted}},
	{"delete", func(t *testing.T, env *testEnv, user store.User, aliasID int64) error {
		_, err := env.service.DeleteAlias(t.Context(), user, aliasID)
		return err
	}, []store.State{store.StatePending, store.StateDeleted}},
	{"retarget", func(t *testing.T, env *testEnv, user store.User, aliasID int64) error {
		_, err := env.service.RetargetAlias(t.Context(), user, aliasID, otherDestination)
		return err
	}, []store.State{store.StatePending, store.StateDeleted}},
	{"update note", func(t *testing.T, env *testEnv, user store.User, aliasID int64) error {
		_, err := env.service.UpdateAliasNote(t.Context(), user, aliasID, exampleNote)
		return err
	}, nil},
}
