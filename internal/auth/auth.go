package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/mahyarmirrashed/purelymask/internal/ascii"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

var ErrUnauthenticated = errors.New("unauthenticated")

type UserStore interface {
	CreateUser(ctx context.Context, issuer, subject string) (store.User, error)
	FindUserByIdentity(ctx context.Context, issuer, subject string) (store.User, error)
}

type Authenticator struct {
	verifier *oidc.IDTokenVerifier
	users    UserStore
}

func New(ctx context.Context, issuerURL, audience string, users UserStore) (*Authenticator, error) {
	provider, err := oidc.NewProvider(ctx, issuerURL)
	if err != nil {
		return nil, fmt.Errorf("discover oidc provider: %w", err)
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: audience})

	return &Authenticator{verifier: verifier, users: users}, nil
}

func (a *Authenticator) Authenticate(ctx context.Context, accessToken string) (store.User, error) {
	token, err := a.verifier.Verify(ctx, accessToken)
	if err != nil {
		return store.User{}, fmt.Errorf("%w: %w", ErrUnauthenticated, err)
	}

	if token.Subject == "" || !ascii.IsPrintable(token.Subject) {
		return store.User{}, fmt.Errorf("%w: subject is empty or not printable ascii", ErrUnauthenticated)
	}

	user, err := a.users.FindUserByIdentity(ctx, token.Issuer, token.Subject)
	if err == nil {
		// User found
		return user, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return store.User{}, fmt.Errorf("find user: %w", err)
	}

	// First login
	user, err = a.users.CreateUser(ctx, token.Issuer, token.Subject)

	// Handle case of double login at once, where earlier login created the user
	if errors.Is(err, store.ErrExists) {
		user, err = a.users.FindUserByIdentity(ctx, token.Issuer, token.Subject)
	}

	if err != nil {
		return store.User{}, fmt.Errorf("provision user: %w", err)
	}

	return user, nil
}
