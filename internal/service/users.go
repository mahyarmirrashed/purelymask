package service

import (
	"context"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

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
