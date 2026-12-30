package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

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

func (s *Service) ListDomains(ctx context.Context) ([]string, error) {
	return s.store.ListApprovedDomains(ctx)
}

func (s *Service) ListAllDomains(ctx context.Context, user store.User) ([]string, error) {
	err := checkIsAdmin(user)
	if err != nil {
		return nil, err
	}

	listed, err := s.purelymail.ListDomains(ctx)
	if err != nil {
		return nil, fmt.Errorf("list purelymail domains: %w", err)
	}

	names := make([]string, 0, len(listed))
	for _, domain := range listed {
		names = append(names, domain.Name)
	}

	return names, nil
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
	err = s.disableAliases(ctx, aliases)
	if err != nil {
		return err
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
		return "", ErrNoApprovedDomain
	}

	randomIndex := s.rng(len(approved))

	return approved[randomIndex], nil
}
