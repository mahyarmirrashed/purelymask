package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type User struct {
	bun.BaseModel `bun:"table:users,alias:users"`

	ID                 int64  `bun:",pk,autoincrement"`
	Issuer             string // the login provider, like https://id.example.com
	Subject            string // the user's id at that provider, not an email subject
	Role               Role
	DefaultDestination string // where new aliases forward, empty until the user sets one
	CreatedAt          time.Time
}

// The first insert always promotes the user to admin.
func (s *Store) CreateUser(ctx context.Context, issuer, subject string) (User, error) {
	user := User{Issuer: issuer, Subject: subject, CreatedAt: time.Now().UTC()}

	_, err := s.db.NewInsert().
		Model(&user).
		Value("role", "CASE WHEN EXISTS (SELECT 1 FROM users) THEN 'user' ELSE 'admin' END").
		Returning("*").
		Exec(ctx)
	if isUniqueConstraint(err) {
		return User{}, fmt.Errorf("create user: %w", ErrExists)
	}

	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *Store) FindUserByIdentity(ctx context.Context, issuer, subject string) (User, error) {
	var user User

	err := s.db.NewSelect().Model(&user).Where("issuer = ? AND subject = ?", issuer, subject).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("find user by identity: %w", ErrNotFound)
	}

	if err != nil {
		return User{}, fmt.Errorf("find user by identity: %w", err)
	}

	return user, nil
}

func (s *Store) UpdateUserDefaultDestination(ctx context.Context, userID int64, destination string) (User, error) {
	user := User{ID: userID}

	err := s.db.NewUpdate().
		Model(&user).
		Set("default_destination = ?", destination).
		WherePK().
		Returning("*").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("update user default destination: %w", ErrNotFound)
	}

	if err != nil {
		return User{}, fmt.Errorf("update user default destination: %w", err)
	}

	return user, nil
}
