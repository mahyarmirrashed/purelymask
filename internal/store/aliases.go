package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type State string

const (
	StatePending  State = "pending"
	StateEnabled  State = "enabled"
	StateDisabled State = "disabled"
	StateDeleted  State = "deleted"
)

func (s State) IsValid() bool {
	switch s {
	case StatePending, StateEnabled, StateDisabled, StateDeleted:
		return true
	}

	return false
}

type Alias struct {
	bun.BaseModel `bun:"table:aliases,alias:aliases"`

	ID            int64 `bun:",pk,autoincrement"`
	OwnerID       int64
	Domain        string
	LocalPart     string // x7k2q9m4 in x7k2q9m4@example.com
	Destination   string // where forwarded mail goes, like me@example.org
	Site          string // the site it's for, like github.com
	Note          string
	State         State
	RoutingRuleID *int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type CreateAliasParams struct {
	OwnerID     int64
	Domain      string
	LocalPart   string
	Destination string
	Site        string
	Note        string
}

type AliasFilter struct {
	Domain string
	Site   string
	State  State
}

func (s *Store) CreateAlias(ctx context.Context, params CreateAliasParams) (Alias, error) {
	now := time.Now().UTC()

	alias := Alias{
		OwnerID:     params.OwnerID,
		Domain:      params.Domain,
		LocalPart:   params.LocalPart,
		Destination: params.Destination,
		Site:        params.Site,
		Note:        params.Note,
		State:       StatePending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err := s.db.NewInsert().Model(&alias).Returning("*").Exec(ctx)
	if isUniqueConstraint(err) {
		return Alias{}, fmt.Errorf("create alias %s@%s: %w", params.LocalPart, params.Domain, ErrExists)
	}

	if err != nil {
		return Alias{}, fmt.Errorf("create alias: %w", err)
	}

	return alias, nil
}

func (s *Store) DeleteAlias(ctx context.Context, aliasID int64) (Alias, error) {
	alias, err := s.updateAliasState(ctx, aliasID, StateDeleted, nil)
	if err != nil {
		return Alias{}, fmt.Errorf("delete alias: %w", err)
	}

	return alias, nil
}

func (s *Store) DisableAlias(ctx context.Context, aliasID int64) (Alias, error) {
	alias, err := s.updateAliasState(ctx, aliasID, StateDisabled, nil)
	if err != nil {
		return Alias{}, fmt.Errorf("disable alias: %w", err)
	}

	return alias, nil
}

func (s *Store) EnableAlias(ctx context.Context, aliasID, routingRuleID int64) (Alias, error) {
	alias, err := s.updateAliasState(ctx, aliasID, StateEnabled, &routingRuleID)
	if err != nil {
		return Alias{}, fmt.Errorf("enable alias: %w", err)
	}

	return alias, nil
}

func (s *Store) FindAliasByID(ctx context.Context, aliasID int64) (Alias, error) {
	var alias Alias

	err := s.db.NewSelect().Model(&alias).Where("id = ?", aliasID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return Alias{}, fmt.Errorf("find alias by id: %w", ErrNotFound)
	}

	if err != nil {
		return Alias{}, fmt.Errorf("find alias by id: %w", err)
	}

	return alias, nil
}

func (s *Store) ListAliases(ctx context.Context, ownerID int64, filter AliasFilter) ([]Alias, error) {
	aliases, err := s.listAliases(ctx, &ownerID, filter)
	if err != nil {
		return nil, fmt.Errorf("list aliases: %w", err)
	}

	return aliases, nil
}

func (s *Store) ListAllAliases(ctx context.Context, filter AliasFilter) ([]Alias, error) {
	aliases, err := s.listAliases(ctx, nil, filter)
	if err != nil {
		return nil, fmt.Errorf("list all aliases: %w", err)
	}

	return aliases, nil
}

func (s *Store) UpdateAliasDestination(ctx context.Context, aliasID int64, destination string) (Alias, error) {
	alias := Alias{ID: aliasID}

	err := s.db.NewUpdate().
		Model(&alias).
		Set("destination = ?", destination).
		Set("updated_at = ?", time.Now().UTC()).
		WherePK().
		Returning("*").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return Alias{}, fmt.Errorf("update alias destination: %w", ErrNotFound)
	}

	if isTriggerConstraint(err) {
		return Alias{}, fmt.Errorf("update alias destination: %w", ErrDeleted)
	}

	if err != nil {
		return Alias{}, fmt.Errorf("update alias destination: %w", err)
	}

	return alias, nil
}

func (s *Store) UpdateAliasNote(ctx context.Context, aliasID int64, note string) (Alias, error) {
	alias := Alias{ID: aliasID}

	err := s.db.NewUpdate().
		Model(&alias).
		Set("note = ?", note).
		Set("updated_at = ?", time.Now().UTC()).
		WherePK().
		Returning("*").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return Alias{}, fmt.Errorf("update alias note: %w", ErrNotFound)
	}

	if isTriggerConstraint(err) {
		return Alias{}, fmt.Errorf("update alias note: %w", ErrDeleted)
	}

	if err != nil {
		return Alias{}, fmt.Errorf("update alias note: %w", err)
	}

	return alias, nil
}

func (s *Store) listAliases(ctx context.Context, ownerID *int64, filter AliasFilter) ([]Alias, error) {
	var aliases []Alias

	query := s.db.NewSelect().Model(&aliases).Order("id")

	if ownerID != nil {
		query.Where("owner_id = ?", *ownerID)
	}

	if filter.Domain != "" {
		query.Where("domain = ?", filter.Domain)
	}

	if filter.Site != "" {
		query.Where("site = ?", filter.Site)
	}

	if filter.State != "" {
		query.Where("state = ?", filter.State)
	} else {
		query.Where("state != ?", StateDeleted)
	}

	err := query.Scan(ctx)

	return aliases, err
}

func (s *Store) updateAliasState(ctx context.Context, aliasID int64, state State, routingRuleID *int64) (Alias, error) {
	alias := Alias{ID: aliasID}

	err := s.db.NewUpdate().
		Model(&alias).
		Set("state = ?", state).
		Set("routing_rule_id = ?", routingRuleID).
		Set("updated_at = ?", time.Now().UTC()).
		WherePK().
		Returning("*").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return Alias{}, ErrNotFound
	}

	if isTriggerConstraint(err) {
		return Alias{}, ErrDeleted
	}

	return alias, err
}
