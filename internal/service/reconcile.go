package service

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

type routingAddress struct {
	domain    string
	localPart string
}

// Reconcile gives every pending alias, and every enabled alias whose rule is missing or has
// another id, the rule it should have, and returns the aliases it repaired.
// It has no user, so callers must not expose it to non-admins.
func (s *Service) Reconcile(ctx context.Context) ([]store.Alias, error) {
	rules, err := s.purelymail.ListRoutingRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("reconcile: %w", err)
	}

	pending, err := s.store.ListAllAliases(ctx, store.AliasFilter{State: store.StatePending})
	if err != nil {
		return nil, fmt.Errorf("reconcile: %w", err)
	}

	enabled, err := s.store.ListAllAliases(ctx, store.AliasFilter{State: store.StateEnabled})
	if err != nil {
		return nil, fmt.Errorf("reconcile: %w", err)
	}

	ruleIDs := mapRoutingAddressesToRuleIDs(rules)

	var repaired []store.Alias

	var errs []error

	for _, alias := range slices.Concat(pending, enabled) {
		ruleID, found := ruleIDs[routingAddress{alias.Domain, alias.LocalPart}]

		// A pending alias has no stored rule id, so it is never skipped
		hasStoredRule := alias.RoutingRuleID != nil && *alias.RoutingRuleID == ruleID
		if hasStoredRule {
			continue
		}

		// Repair step
		var fixed store.Alias

		if found {
			// store the id of the alias's rule
			fixed, err = s.store.EnableAlias(ctx, alias.ID, ruleID)
		} else {
			// create the rule
			fixed, err = s.activate(ctx, alias)
		}

		if err != nil {
			errs = append(errs, fmt.Errorf("repair alias %d: %w", alias.ID, err))

			continue
		}

		repaired = append(repaired, fixed)
	}

	return repaired, errors.Join(errs...)
}

func mapRoutingAddressesToRuleIDs(rules []purelymail.RoutingRule) map[routingAddress]int64 {
	ruleIDs := make(map[routingAddress]int64, len(rules))

	for _, rule := range rules {
		if rule.Prefix || rule.Catchall {
			continue
		}

		ruleIDs[routingAddress{rule.DomainName, rule.MatchUser}] = rule.ID
	}

	return ruleIDs
}
