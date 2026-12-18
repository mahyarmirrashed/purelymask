package store

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
)

type approvedDomain struct {
	bun.BaseModel `bun:"table:approved_domains"`

	Name string `bun:",pk"`
}

func (s *Store) CreateApprovedDomain(ctx context.Context, name string) error {
	row := approvedDomain{Name: name}

	_, err := s.db.NewInsert().Model(&row).Exec(ctx)
	if isUniqueConstraint(err) {
		return fmt.Errorf("create approved domain: %w", ErrExists)
	}

	if err != nil {
		return fmt.Errorf("create approved domain: %w", err)
	}

	return nil
}

func (s *Store) DeleteApprovedDomain(ctx context.Context, name string) error {
	row := approvedDomain{Name: name}

	result, err := s.db.NewDelete().Model(&row).WherePK().Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete approved domain: %w", err)
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete approved domain: %w", err)
	}

	if deleted == 0 {
		return fmt.Errorf("delete approved domain: %w", ErrNotFound)
	}

	return nil
}

func (s *Store) ListApprovedDomains(ctx context.Context) ([]string, error) {
	var names []string

	err := s.db.NewSelect().
		Model((*approvedDomain)(nil)).
		Column("name").
		Order("name").
		Scan(ctx, &names)
	if err != nil {
		return nil, fmt.Errorf("list approved domains: %w", err)
	}

	return names, nil
}
