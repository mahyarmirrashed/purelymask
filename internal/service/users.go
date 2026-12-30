package service

import (
	"context"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func (s *Service) DisableUser(ctx context.Context, user store.User, userID int64) error {
	err := checkIsAdmin(user)
	if err != nil {
		return err
	}

	target, err := s.store.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}

	if isAdmin(target) {
		return ErrDisableAdmin
	}

	// Disable the user first, so no new alias can appear after we list theirs
	_, err = s.store.DisableUser(ctx, target.ID)
	if err != nil {
		return err
	}

	aliases, err := s.store.ListAliases(ctx, target.ID, store.AliasFilter{})
	if err != nil {
		return err
	}

	return s.disableAliases(ctx, aliases)
}

func (s *Service) EnableUser(ctx context.Context, user store.User, userID int64) error {
	err := checkIsAdmin(user)
	if err != nil {
		return err
	}

	_, err = s.store.EnableUser(ctx, userID)

	return err
}

func (s *Service) ListUsers(ctx context.Context, user store.User) ([]store.User, error) {
	err := checkIsAdmin(user)
	if err != nil {
		return nil, err
	}

	return s.store.ListUsers(ctx)
}

func (s *Service) UpdateDefaultDestination(
	ctx context.Context,
	user store.User,
	destination string,
) (store.User, error) {
	err := checkIsAddress(destination)
	if err != nil {
		return store.User{}, err
	}

	return s.store.UpdateUserDefaultDestination(ctx, user.ID, destination)
}
