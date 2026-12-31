package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/mahyarmirrashed/purelymask/internal/purelymail"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

var (
	ErrAdminOwnsNoAliases = fmt.Errorf("the admin cannot own aliases: %w", ErrForbidden)
	ErrDisableAdmin       = fmt.Errorf("the admin cannot be disabled: %w", ErrInvalid)
	ErrForbidden          = errors.New("forbidden")
	ErrInvalid            = errors.New("invalid input")
	ErrNoApprovedDomain   = fmt.Errorf("no approved domain: %w", ErrInvalid)
	ErrNoDestination      = fmt.Errorf("no destination: %w", ErrInvalid)
	ErrState              = errors.New("unexpected state")
)

type Store interface {
	CreateAlias(ctx context.Context, params store.CreateAliasParams) (store.Alias, error)
	CreateApprovedDomain(ctx context.Context, name string) error
	DeleteAlias(ctx context.Context, aliasID int64) (store.Alias, error)
	DeleteApprovedDomain(ctx context.Context, name string) error
	DisableAlias(ctx context.Context, aliasID int64) (store.Alias, error)
	DisableUser(ctx context.Context, userID int64) (store.User, error)
	EnableAlias(ctx context.Context, aliasID, routingRuleID int64) (store.Alias, error)
	EnableUser(ctx context.Context, userID int64) (store.User, error)
	FindAliasByID(ctx context.Context, aliasID int64) (store.Alias, error)
	FindUserByID(ctx context.Context, userID int64) (store.User, error)
	ListAliases(ctx context.Context, ownerID int64, filter store.AliasFilter) ([]store.Alias, error)
	ListAllAliases(ctx context.Context, filter store.AliasFilter) ([]store.Alias, error)
	ListApprovedDomains(ctx context.Context) ([]string, error)
	ListUsers(ctx context.Context) ([]store.User, error)
	UpdateAliasDestination(ctx context.Context, aliasID int64, destination string) (store.Alias, error)
	UpdateAliasNote(ctx context.Context, aliasID int64, note string) (store.Alias, error)
	UpdateUserDefaultDestination(ctx context.Context, userID int64, destination string) (store.User, error)
}

type Purelymail interface {
	CreateRoutingRule(ctx context.Context, request purelymail.CreateRoutingRuleRequest) error
	DeleteRoutingRule(ctx context.Context, routingRuleID int64) error
	FindRoutingRuleID(ctx context.Context, domainName, matchUser string) (int64, error)
	ListDomains(ctx context.Context) ([]purelymail.Domain, error)
	ListRoutingRules(ctx context.Context) ([]purelymail.RoutingRule, error)
}

type Service struct {
	store      Store
	purelymail Purelymail
	rng        RNG
}

func New(store Store, purelymail Purelymail, rng RNG) *Service {
	return &Service{store: store, purelymail: purelymail, rng: rng}
}
