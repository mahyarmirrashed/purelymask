package service_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

const (
	exampleDomain       = "example.com"
	anotherDomain       = "another.example"
	unapprovedDomain    = "unapproved.example"
	exampleDestination  = "me@example.org"
	otherDestination    = "other@example.org"
	exampleNote         = "for newsletters"
	exampleSite         = "github.com"
	handmadeLocalPart   = "handmade"
	handmadeDestination = "someone@example.org"
)

// operations of the fake, used to make one of them fail
const (
	opCreateRoutingRule = "CreateRoutingRule"
	opDeleteRoutingRule = "DeleteRoutingRule"
	opFindRoutingRuleID = "FindRoutingRuleID"
	opListDomains       = "ListDomains"
	opListRoutingRules  = "ListRoutingRules"
)

var errFake = errors.New("fake failure")

type testEnv struct {
	service    *service.Service
	store      *failingStore
	purelymail *fakePurelymail
	admin      store.User
	alice      store.User
	bob        store.User
}

// failingStore is the real store, except that EnableAlias can be made to fail
type failingStore struct {
	*store.Store

	enableErr error
}

type fakePurelymail struct {
	domains    []purelymail.Domain
	rules      []purelymail.RoutingRule
	nextRuleID int64
	failures   map[string]error // each one is returned once
}

func (f *failingStore) EnableAlias(ctx context.Context, aliasID, routingRuleID int64) (store.Alias, error) {
	if f.enableErr != nil {
		return store.Alias{}, f.enableErr
	}

	return f.Store.EnableAlias(ctx, aliasID, routingRuleID)
}

func (f *fakePurelymail) CreateRoutingRule(_ context.Context, request purelymail.CreateRoutingRuleRequest) error {
	err := f.takeFailure(opCreateRoutingRule)
	if err != nil {
		return err
	}

	for _, rule := range f.rules {
		if rule.DomainName == request.DomainName && rule.MatchUser == request.MatchUser && !rule.Prefix && !rule.Catchall {
			return errors.New("a rule for that address exists")
		}
	}

	f.addRule(request.DomainName, request.MatchUser, request.TargetAddresses)

	return nil
}

func (f *fakePurelymail) DeleteRoutingRule(_ context.Context, routingRuleID int64) error {
	err := f.takeFailure(opDeleteRoutingRule)
	if err != nil {
		return err
	}

	if !f.removeRule(routingRuleID) {
		return errors.New("no rule with that id")
	}

	return nil
}

func (f *fakePurelymail) FindRoutingRuleID(_ context.Context, domainName, matchUser string) (int64, error) {
	err := f.takeFailure(opFindRoutingRuleID)
	if err != nil {
		return 0, err
	}

	for _, rule := range f.rules {
		if rule.DomainName == domainName && rule.MatchUser == matchUser && !rule.Prefix && !rule.Catchall {
			return rule.ID, nil
		}
	}

	return 0, purelymail.ErrRuleNotFound
}

func (f *fakePurelymail) ListDomains(context.Context) ([]purelymail.Domain, error) {
	err := f.takeFailure(opListDomains)
	if err != nil {
		return nil, err
	}

	return f.domains, nil
}

func (f *fakePurelymail) ListRoutingRules(context.Context) ([]purelymail.RoutingRule, error) {
	err := f.takeFailure(opListRoutingRules)
	if err != nil {
		return nil, err
	}

	return slices.Clone(f.rules), nil
}

func (f *fakePurelymail) addRule(domainName, matchUser string, targetAddresses []string) int64 {
	f.nextRuleID++

	f.rules = append(f.rules, purelymail.RoutingRule{
		ID:              f.nextRuleID,
		DomainName:      domainName,
		MatchUser:       matchUser,
		TargetAddresses: targetAddresses,
	})

	return f.nextRuleID
}

func (f *fakePurelymail) fail(operation string) {
	f.failures[operation] = errFake
}

func (f *fakePurelymail) removeRule(routingRuleID int64) bool {
	before := len(f.rules)

	f.rules = slices.DeleteFunc(f.rules, func(rule purelymail.RoutingRule) bool {
		return rule.ID == routingRuleID
	})

	return len(f.rules) < before
}

func (f *fakePurelymail) takeFailure(operation string) error {
	err := f.failures[operation]
	delete(f.failures, operation)

	return err
}

func (e *testEnv) newService(rng service.RNG) *service.Service {
	return service.New(e.store, e.purelymail, rng)
}

func aliasInState(t *testing.T, env *testEnv, user store.User, state store.State) store.Alias {
	t.Helper()

	switch state {
	case store.StatePending:
		return createPendingAlias(t, env, user)
	case store.StateEnabled:
		return createTestAlias(t, env, user)
	case store.StateDisabled:
		created := createTestAlias(t, env, user)

		return disableTestAlias(t, env, user, created.ID)
	case store.StateDeleted:
		created := createTestAlias(t, env, user)

		return deleteTestAlias(t, env, user, created.ID)
	}

	t.Fatalf("no alias can be made in state %q", state)

	return store.Alias{}
}

func approveTestDomain(t *testing.T, env *testEnv, domain string) {
	t.Helper()

	env.purelymail.domains = append(env.purelymail.domains, purelymail.Domain{Name: domain})

	err := env.service.ApproveDomain(t.Context(), env.admin, domain)
	if err != nil {
		t.Fatalf("approve domain: %v", err)
	}
}

func assertAliasUnchanged(t *testing.T, env *testEnv, want store.Alias) {
	t.Helper()

	got, err := env.store.FindAliasByID(t.Context(), want.ID)
	if err != nil {
		t.Fatalf("find alias by id: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("alias = %+v, want %+v", got, want)
	}
}

func assertNoAliasesOrRules(t *testing.T, env *testEnv) {
	t.Helper()

	aliases, err := env.store.ListAllAliases(t.Context(), store.AliasFilter{})
	if err != nil {
		t.Fatalf("list all aliases: %v", err)
	}

	if len(aliases) != 0 || len(env.purelymail.rules) != 0 {
		t.Errorf("aliases = %+v, rules = %+v, want none", aliases, env.purelymail.rules)
	}
}

func createPendingAlias(t *testing.T, env *testEnv, user store.User) store.Alias {
	t.Helper()

	env.purelymail.fail(opCreateRoutingRule)

	_, err := env.service.CreateAlias(t.Context(), user, service.CreateParams{})
	if !errors.Is(err, errFake) {
		t.Fatalf("create: %v, want the fake failure", err)
	}

	aliases := listTestAliases(t, env, user)

	return aliases[len(aliases)-1]
}

// createPendingAliasWithRule is the crash after the rule exists and before the row is enabled
func createPendingAliasWithRule(t *testing.T, env *testEnv, user store.User) store.Alias {
	t.Helper()

	env.store.enableErr = errFake

	_, err := env.service.CreateAlias(t.Context(), user, service.CreateParams{})
	if !errors.Is(err, errFake) {
		t.Fatalf("create: %v, want the fake failure", err)
	}

	env.store.enableErr = nil

	aliases := listTestAliases(t, env, user)

	return aliases[len(aliases)-1]
}

func createTestAlias(t *testing.T, env *testEnv, user store.User) store.Alias {
	t.Helper()

	created, err := env.service.CreateAlias(t.Context(), user, service.CreateParams{})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	return created
}

func deleteTestAlias(t *testing.T, env *testEnv, user store.User, aliasID int64) store.Alias {
	t.Helper()

	deleted, err := env.service.DeleteAlias(t.Context(), user, aliasID)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}

	return deleted
}

func disableTestAlias(t *testing.T, env *testEnv, user store.User, aliasID int64) store.Alias {
	t.Helper()

	disabled, err := env.service.DisableAlias(t.Context(), user, aliasID)
	if err != nil {
		t.Fatalf("disable: %v", err)
	}

	return disabled
}

func findTestAlias(t *testing.T, env *testEnv, aliasID int64) store.Alias {
	t.Helper()

	got, err := env.store.FindAliasByID(t.Context(), aliasID)
	if err != nil {
		t.Fatalf("find alias by id: %v", err)
	}

	return got
}

func listTestAliases(t *testing.T, env *testEnv, user store.User) []store.Alias {
	t.Helper()

	aliases, err := env.service.ListAliases(t.Context(), user, store.AliasFilter{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	return aliases
}

func mustCreateUser(t *testing.T, env *testEnv, subject string, role store.Role, defaultDestination string) store.User {
	t.Helper()

	user, err := env.store.CreateUser(t.Context(), "https://id.example.com", subject, role)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if defaultDestination == "" {
		return user
	}

	user, err = env.store.UpdateUserDefaultDestination(t.Context(), user.ID, defaultDestination)
	if err != nil {
		t.Fatalf("update user default destination: %v", err)
	}

	return user
}

// newTestEnv has one approved domain, an admin, and two users with a default destination
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	realStore, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	t.Cleanup(func() { _ = realStore.Close() })

	err = realStore.Migrate(t.Context())
	if err != nil {
		t.Fatalf("migrate store: %v", err)
	}

	err = realStore.CreateApprovedDomain(t.Context(), exampleDomain)
	if err != nil {
		t.Fatalf("create approved domain: %v", err)
	}

	env := &testEnv{
		store: &failingStore{Store: realStore},
		purelymail: &fakePurelymail{
			domains:  []purelymail.Domain{{Name: exampleDomain}},
			failures: map[string]error{},
		},
	}
	env.service = env.newService(seededRNG())
	env.admin = mustCreateUser(t, env, "admin", store.RoleAdmin, exampleDestination)
	env.alice = mustCreateUser(t, env, "alice", store.RoleUser, exampleDestination)
	env.bob = mustCreateUser(t, env, "bob", store.RoleUser, exampleDestination)

	return env
}

func reconcileTestAliases(t *testing.T, env *testEnv) []store.Alias {
	t.Helper()

	repaired, err := env.service.Reconcile(t.Context())
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	return repaired
}

func seededRNG() service.RNG {
	return rand.New(rand.NewPCG(1, 2)).IntN
}
