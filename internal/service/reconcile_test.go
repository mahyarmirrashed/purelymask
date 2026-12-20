package service_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func TestReconcileWithNothingToDo(t *testing.T) {
	env := newTestEnv(t)

	repaired, err := env.service.Reconcile(t.Context())
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	if len(repaired) != 0 {
		t.Errorf("repaired = %+v, want none", repaired)
	}
}

func TestReconcileEnablesAPendingAliasWhoseRuleExists(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAliasWithRule(t, env, env.alice)

	reconcileTestAliases(t, env)

	got := findTestAlias(t, env, pending.ID)
	ruleID := env.purelymail.rules[0].ID

	if got.State != store.StateEnabled || got.RoutingRuleID == nil || *got.RoutingRuleID != ruleID {
		t.Errorf("alias = %+v, want enabled with rule id %d", got, ruleID)
	}

	if len(env.purelymail.rules) != 1 {
		t.Errorf("rules = %+v, want the one that was there", env.purelymail.rules)
	}
}

func TestReconcileCreatesTheRuleOfAPendingAliasWithNoRule(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAlias(t, env, env.alice)

	reconcileTestAliases(t, env)

	got := findTestAlias(t, env, pending.ID)

	want := []purelymail.RoutingRule{{
		ID:              1,
		DomainName:      exampleDomain,
		MatchUser:       pending.LocalPart,
		TargetAddresses: []string{exampleDestination},
	}}
	if got.State != store.StateEnabled || !reflect.DeepEqual(env.purelymail.rules, want) {
		t.Errorf("state = %q, rules = %+v, want enabled and %+v", got.State, env.purelymail.rules, want)
	}
}

func TestReconcileKeepsGoingAfterOneAliasFails(t *testing.T) {
	env := newTestEnv(t)
	first := createPendingAlias(t, env, env.alice)
	second := createPendingAlias(t, env, env.alice)
	env.purelymail.fail(opCreateRoutingRule)

	_, err := env.service.Reconcile(t.Context())
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	gotFirst := findTestAlias(t, env, first.ID)
	gotSecond := findTestAlias(t, env, second.ID)

	if gotFirst.State != store.StatePending || gotSecond.State != store.StateEnabled {
		t.Errorf("states = %q and %q, want pending and enabled", gotFirst.State, gotSecond.State)
	}
}

func TestReconcileWhenListingRulesFailsChangesNothing(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAlias(t, env, env.alice)
	env.purelymail.fail(opListRoutingRules)

	_, err := env.service.Reconcile(t.Context())
	if !errors.Is(err, errFake) {
		t.Fatalf("error = %v, want the fake failure", err)
	}

	assertAliasUnchanged(t, env, pending)
}

func TestReconcileLeavesAnEnabledAliasWithItsRule(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	rulesBefore := slices.Clone(env.purelymail.rules)

	repaired := reconcileTestAliases(t, env)

	if len(repaired) != 0 || !reflect.DeepEqual(env.purelymail.rules, rulesBefore) {
		t.Errorf("repaired = %+v, rules = %+v, want none and %+v", repaired, env.purelymail.rules, rulesBefore)
	}

	assertAliasUnchanged(t, env, created)
}

func TestReconcileRecreatesTheRuleOfAnEnabledAliasWhoseRuleIsGone(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	env.purelymail.removeRule(*created.RoutingRuleID)

	reconcileTestAliases(t, env)

	got := findTestAlias(t, env, created.ID)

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

func TestReconcileStoresTheIdOfARuleThatHasAnotherId(t *testing.T) {
	env := newTestEnv(t)
	created := createTestAlias(t, env, env.alice)
	env.purelymail.removeRule(*created.RoutingRuleID)
	otherRuleID := env.purelymail.addRule(exampleDomain, created.LocalPart, []string{exampleDestination})

	reconcileTestAliases(t, env)

	got := findTestAlias(t, env, created.ID)

	if *got.RoutingRuleID != otherRuleID || len(env.purelymail.rules) != 1 {
		t.Errorf("rule id = %d, rules = %+v, want %d and no new rule", *got.RoutingRuleID, env.purelymail.rules, otherRuleID)
	}
}

func TestReconcileReturnsTheAliasesItRepaired(t *testing.T) {
	env := newTestEnv(t)
	pending := createPendingAlias(t, env, env.alice)
	enabled := createTestAlias(t, env, env.alice)
	createTestAlias(t, env, env.alice) // keeps its rule
	env.purelymail.removeRule(*enabled.RoutingRuleID)

	repaired := reconcileTestAliases(t, env)

	var got []int64
	for _, alias := range repaired {
		got = append(got, alias.ID)
	}

	want := []int64{pending.ID, enabled.ID}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("repaired ids = %v, want %v", got, want)
	}
}

func TestReconcileIgnoresPrefixAndCatchallRulesWhenMatchingAPendingAlias(t *testing.T) {
	tests := []struct {
		name string
		rule purelymail.RoutingRule
	}{
		{"prefix", purelymail.RoutingRule{Prefix: true}},
		{"catchall", purelymail.RoutingRule{Catchall: true}},
	}

	const otherRuleID = 100

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)
			pending := createPendingAlias(t, env, env.alice)

			otherRule := tt.rule
			otherRule.ID = otherRuleID
			otherRule.DomainName = exampleDomain
			otherRule.MatchUser = pending.LocalPart
			env.purelymail.rules = append(env.purelymail.rules, otherRule)

			reconcileTestAliases(t, env)

			got := findTestAlias(t, env, pending.ID)

			if got.State != store.StateEnabled || *got.RoutingRuleID == otherRuleID {
				t.Errorf("alias = %+v, want enabled with a rule of its own, not rule %d", got, otherRuleID)
			}
		})
	}
}

func TestReconcileLeavesDisabledAndDeletedAliasesWithoutRules(t *testing.T) {
	env := newTestEnv(t)
	aliasInState(t, env, env.alice, store.StateDisabled)
	aliasInState(t, env, env.alice, store.StateDeleted)

	repaired := reconcileTestAliases(t, env)

	if len(repaired) != 0 || len(env.purelymail.rules) != 0 {
		t.Errorf("repaired = %+v, rules = %+v, want none", repaired, env.purelymail.rules)
	}
}

func TestReconcileLeavesRulesWeDoNotKnow(t *testing.T) {
	env := newTestEnv(t)
	env.purelymail.addRule(exampleDomain, handmadeLocalPart, []string{handmadeDestination})
	createPendingAlias(t, env, env.alice)

	reconcileTestAliases(t, env)

	var handmade []purelymail.RoutingRule

	for _, rule := range env.purelymail.rules {
		if rule.MatchUser == handmadeLocalPart {
			handmade = append(handmade, rule)
		}
	}

	if len(handmade) != 1 {
		t.Errorf("handmade rules = %+v, want the one that was there", handmade)
	}
}
