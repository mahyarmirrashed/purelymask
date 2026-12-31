package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

type CreateParams struct {
	Domain      string // empty means a random approved domain
	Mode        Mode   // empty means random
	Site        string
	Note        string
	Destination string // empty means the user's default destination
}

type AliasWithOwner struct {
	Alias store.Alias
	Owner store.User
}

func (s *Service) CreateAlias(ctx context.Context, user store.User, params CreateParams) (store.Alias, error) {
	if isAdmin(user) {
		return store.Alias{}, fmt.Errorf("create alias: %w", ErrAdminOwnsNoAliases)
	}

	destination := params.Destination
	if destination == "" {
		destination = user.DefaultDestination
	}

	if destination == "" {
		return store.Alias{}, fmt.Errorf("create alias: %w", ErrNoDestination)
	}

	err := checkIsAddress(destination)
	if err != nil {
		return store.Alias{}, fmt.Errorf("create alias: %w", err)
	}

	domain := params.Domain

	if domain == "" {
		domain, err = s.randomApprovedDomain(ctx)
		if err != nil {
			return store.Alias{}, err
		}
	}

	err = s.checkDomainIsApproved(ctx, domain)
	if err != nil {
		return store.Alias{}, err
	}

	localPart, err := s.newLocalPart(params.Mode, params.Site)
	if err != nil {
		return store.Alias{}, err
	}

	pending, err := s.store.CreateAlias(ctx, store.CreateAliasParams{
		OwnerID:     user.ID,
		Domain:      domain,
		LocalPart:   localPart,
		Destination: destination,
		Site:        params.Site,
		Note:        params.Note,
	})
	if err != nil {
		return store.Alias{}, err
	}

	// Activation can fail, and the alias stays pending until Reconcile fixes it
	return s.activate(ctx, pending)
}

func (s *Service) DeleteAlias(ctx context.Context, user store.User, aliasID int64) (store.Alias, error) {
	alias, err := s.findAliasUserMayManage(ctx, user, aliasID)
	if err != nil {
		return store.Alias{}, err
	}

	isEnabled := alias.State == store.StateEnabled
	isDisabled := alias.State == store.StateDisabled

	if !isEnabled && !isDisabled {
		return store.Alias{}, fmt.Errorf("alias %d is %s: %w", alias.ID, alias.State, ErrState)
	}

	if isEnabled {
		_, err = s.deactivate(ctx, alias)
		if err != nil {
			return store.Alias{}, err
		}
	}

	return s.store.DeleteAlias(ctx, alias.ID)
}

func (s *Service) DisableAlias(ctx context.Context, user store.User, aliasID int64) (store.Alias, error) {
	alias, err := s.findAliasUserMayManage(ctx, user, aliasID)
	if err != nil {
		return store.Alias{}, err
	}

	isEnabled := alias.State == store.StateEnabled

	if !isEnabled {
		return store.Alias{}, fmt.Errorf("alias %d is %s: %w", alias.ID, alias.State, ErrState)
	}

	return s.deactivate(ctx, alias)
}

func (s *Service) EnableAlias(ctx context.Context, user store.User, aliasID int64) (store.Alias, error) {
	alias, err := s.findAliasUserMayManage(ctx, user, aliasID)
	if err != nil {
		return store.Alias{}, err
	}

	isDisabled := alias.State == store.StateDisabled

	if !isDisabled {
		return store.Alias{}, fmt.Errorf("alias %d is %s: %w", alias.ID, alias.State, ErrState)
	}

	// The domain may have lost its approval while the alias was disabled
	err = s.checkDomainIsApproved(ctx, alias.Domain)
	if err != nil {
		return store.Alias{}, err
	}

	return s.activate(ctx, alias)
}

func (s *Service) FindAlias(ctx context.Context, user store.User, aliasID int64) (store.Alias, error) {
	return s.findAliasUserMayManage(ctx, user, aliasID)
}

func (s *Service) ListAliases(ctx context.Context, user store.User, filter store.AliasFilter) ([]store.Alias, error) {
	return s.store.ListAliases(ctx, user.ID, filter)
}

func (s *Service) ListAllAliases(
	ctx context.Context,
	user store.User,
	filter store.AliasFilter,
) ([]AliasWithOwner, error) {
	err := checkIsAdmin(user)
	if err != nil {
		return nil, err
	}

	aliases, err := s.store.ListAllAliases(ctx, filter)
	if err != nil {
		return nil, err
	}

	users, err := s.store.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	ownerOf := make(map[int64]store.User, len(users))
	for _, owner := range users {
		ownerOf[owner.ID] = owner
	}

	aliasesWithOwners := make([]AliasWithOwner, 0, len(aliases))
	for _, alias := range aliases {
		owner := ownerOf[alias.OwnerID]
		aliasesWithOwners = append(aliasesWithOwners, AliasWithOwner{Alias: alias, Owner: owner})
	}

	return aliasesWithOwners, nil
}

func (s *Service) RetargetAlias(
	ctx context.Context,
	user store.User,
	aliasID int64,
	destination string,
) (store.Alias, error) {
	err := checkIsAddress(destination)
	if err != nil {
		return store.Alias{}, fmt.Errorf("retarget alias: %w", err)
	}

	alias, err := s.findAliasUserMayManage(ctx, user, aliasID)
	if err != nil {
		return store.Alias{}, err
	}

	isEnabled := alias.State == store.StateEnabled
	isDisabled := alias.State == store.StateDisabled

	if !isEnabled && !isDisabled {
		return store.Alias{}, fmt.Errorf("alias %d is %s: %w", alias.ID, alias.State, ErrState)
	}

	if isEnabled {
		_, err = s.deactivate(ctx, alias)
		if err != nil {
			return store.Alias{}, err
		}
	}

	retargeted, err := s.store.UpdateAliasDestination(ctx, alias.ID, destination)
	if err != nil {
		return store.Alias{}, err
	}

	if !isEnabled {
		return retargeted, nil
	}

	// Activation can fail, and the alias stays disabled until the user enables it
	return s.activate(ctx, retargeted)
}

func (s *Service) UpdateAliasNote(
	ctx context.Context,
	user store.User,
	aliasID int64,
	note string,
) (store.Alias, error) {
	alias, err := s.findAliasUserMayManage(ctx, user, aliasID)
	if err != nil {
		return store.Alias{}, err
	}

	return s.store.UpdateAliasNote(ctx, alias.ID, note)
}

func (s *Service) activate(ctx context.Context, alias store.Alias) (store.Alias, error) {
	err := s.checkListedByPurelymail(ctx, alias.Domain)
	if err != nil {
		return store.Alias{}, err
	}

	// Create the rule
	err = s.purelymail.CreateRoutingRule(ctx, purelymail.CreateRoutingRuleRequest{
		DomainName:      alias.Domain,
		MatchUser:       alias.LocalPart,
		TargetAddresses: []string{alias.Destination},
	})
	if err != nil {
		return store.Alias{}, fmt.Errorf("create routing rule of alias %d: %w", alias.ID, err)
	}

	// Find its id, because create returns none
	ruleID, err := s.purelymail.FindRoutingRuleID(ctx, alias.Domain, alias.LocalPart)
	if err != nil {
		return store.Alias{}, fmt.Errorf("find routing rule of alias %d: %w", alias.ID, err)
	}

	return s.store.EnableAlias(ctx, alias.ID, ruleID)
}

func (s *Service) deactivate(ctx context.Context, alias store.Alias) (store.Alias, error) {
	err := s.purelymail.DeleteRoutingRule(ctx, *alias.RoutingRuleID)
	if err != nil {
		return store.Alias{}, fmt.Errorf("delete routing rule of alias %d: %w", alias.ID, err)
	}

	return s.store.DisableAlias(ctx, alias.ID)
}

func (s *Service) disableAliases(ctx context.Context, aliases []store.Alias) error {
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
			_, err := s.deactivate(ctx, alias)
			if err != nil {
				return err
			}
		case store.StateDisabled, store.StateDeleted:
			// no rule to remove
		}
	}

	return nil
}

func (s *Service) findAliasUserMayManage(ctx context.Context, user store.User, aliasID int64) (store.Alias, error) {
	alias, err := s.store.FindAliasByID(ctx, aliasID)
	if err != nil {
		return store.Alias{}, err
	}

	// Returns ErrNotFound for another user's alias, so ids do not leak
	if !isOwner(user, alias) && !isAdmin(user) {
		return store.Alias{}, fmt.Errorf("find alias %d: %w", aliasID, store.ErrNotFound)
	}

	return alias, nil
}
