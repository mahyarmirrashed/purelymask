package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

type Domain struct {
	Name                  string
	SymbolicSubaddressing bool
}

func (s *Service) ApproveDomain(ctx context.Context, user store.User, domain string) error {
	err := checkIsAdmin(user)
	if err != nil {
		return err
	}

	err = s.checkListedByPurelymail(ctx, domain)
	if err != nil {
		return err
	}

	return s.store.CreateApprovedDomain(ctx, domain)
}

func (s *Service) ListDomains(ctx context.Context) ([]Domain, error) {
	approved, err := s.store.ListApprovedDomains(ctx)
	if err != nil {
		return nil, err
	}

	listed, err := s.purelymail.ListDomains(ctx)
	if err != nil {
		return nil, fmt.Errorf("list purelymail domains: %w", err)
	}

	symbolicSubaddressing := func(name string) bool {
		for _, candidate := range listed {
			if strings.EqualFold(candidate.Name, name) {
				return candidate.SymbolicSubaddressing
			}
		}

		return false
	}

	domains := make([]Domain, 0, len(approved))
	for _, name := range approved {
		domain := Domain{
			Name:                  name,
			SymbolicSubaddressing: symbolicSubaddressing(name),
		}

		domains = append(domains, domain)
	}

	return domains, nil
}

func (s *Service) UnapproveDomain(ctx context.Context, user store.User, domain string) error {
	err := checkIsAdmin(user)
	if err != nil {
		return err
	}

	aliases, err := s.store.ListAllAliases(ctx, store.AliasFilter{Domain: domain})
	if err != nil {
		return err
	}

	// Disable every alias that has a rule, so no rule outlives its approval
	for _, alias := range aliases {
		switch alias.State {
		case store.StatePending:
			// A pending alias has no stored rule id, so look its rule up by address
			ruleID, err := s.purelymail.FindRoutingRuleID(ctx, alias.Domain, alias.LocalPart)

			switch {
			case err == nil:
				err = s.purelymail.DeleteRoutingRule(ctx, ruleID)
				if err != nil {
					return fmt.Errorf("delete routing rule of alias %d: %w", alias.ID, err)
				}
			case errors.Is(err, purelymail.ErrRuleNotFound):
				// no rule, nothing to delete
			default:
				return fmt.Errorf("find routing rule of alias %d: %w", alias.ID, err)
			}

			_, err = s.store.DisableAlias(ctx, alias.ID)
			if err != nil {
				return err
			}
		case store.StateEnabled:
			_, err = s.deactivate(ctx, alias)
			if err != nil {
				return err
			}
		case store.StateDisabled, store.StateDeleted:
			// no rule to remove
		}
	}

	return s.store.DeleteApprovedDomain(ctx, domain)
}

func (s *Service) checkDomainIsApproved(ctx context.Context, domain string) error {
	approved, err := s.store.ListApprovedDomains(ctx)
	if err != nil {
		return err
	}

	if !slices.Contains(approved, domain) {
		return fmt.Errorf("domain %s is not approved: %w", domain, ErrInvalid)
	}

	return nil
}

func (s *Service) checkListedByPurelymail(ctx context.Context, domain string) error {
	domains, err := s.purelymail.ListDomains(ctx)
	if err != nil {
		return fmt.Errorf("list purelymail domains: %w", err)
	}

	for _, listed := range domains {
		if strings.EqualFold(listed.Name, domain) {
			return nil
		}
	}

	return fmt.Errorf("domain %s is not listed by purelymail: %w", domain, ErrInvalid)
}

func (s *Service) randomApprovedDomain(ctx context.Context) (string, error) {
	approved, err := s.store.ListApprovedDomains(ctx)
	if err != nil {
		return "", err
	}

	if len(approved) == 0 {
		return "", fmt.Errorf("no approved domain: %w", ErrInvalid)
	}

	randomIndex := s.rng(len(approved))

	return approved[randomIndex], nil
}
