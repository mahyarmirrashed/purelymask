package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/mahyarmirrashed/purelymask/internal/ascii"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

var (
	ErrDisabled        = errors.New("account is disabled")
	ErrUnauthenticated = errors.New("unauthenticated")
)

type UserStore interface {
	CreateUser(ctx context.Context, issuer, subject string) (store.User, error)
	FindUserByIdentity(ctx context.Context, issuer, subject string) (store.User, error)
	UpdateUserUsername(ctx context.Context, userID int64, username string) (store.User, error)
}

type Authenticator struct {
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier
	users    UserStore

	// ids of users already tried for username
	// avoids retry on every request if failed
	askedForUsername sync.Map
}

func New(ctx context.Context, issuerURL, audience string, users UserStore) (*Authenticator, error) {
	provider, err := oidc.NewProvider(ctx, issuerURL)
	if err != nil {
		return nil, fmt.Errorf("discover oidc provider: %w", err)
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: audience})

	return &Authenticator{provider: provider, verifier: verifier, users: users}, nil
}

func (a *Authenticator) Authenticate(ctx context.Context, accessToken string) (store.User, error) {
	token, err := a.verifier.Verify(ctx, accessToken)
	if err != nil {
		return store.User{}, fmt.Errorf("%w: %w", ErrUnauthenticated, err)
	}

	if token.Subject == "" || !ascii.IsPrintable(token.Subject) {
		return store.User{}, fmt.Errorf("%w: subject is empty or not printable ascii", ErrUnauthenticated)
	}

	user, err := a.findOrCreateUser(ctx, token.Issuer, token.Subject)
	if err != nil {
		return store.User{}, err
	}

	if user.State == store.StateDisabled {
		return store.User{}, ErrDisabled
	}

	if user.Username == "" {
		_, asked := a.askedForUsername.LoadOrStore(user.ID, true)
		if !asked {
			// Login never fails over the username
			named, err := a.fillUsername(ctx, user, accessToken)
			if err != nil {
				slog.WarnContext(ctx, "fill username failed", "user", user.ID, "err", err)
			} else {
				user = named
			}
		}
	}

	return user, nil
}

func (a *Authenticator) fillUsername(ctx context.Context, user store.User, accessToken string) (store.User, error) {
	tokenSource := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken, TokenType: "Bearer"})

	userInfo, err := a.provider.UserInfo(ctx, tokenSource)
	if err != nil {
		return store.User{}, fmt.Errorf("get username: %w", err)
	}

	var claims struct {
		PreferredUsername string `json:"preferred_username"`
	}

	err = userInfo.Claims(&claims)
	if err != nil {
		return store.User{}, fmt.Errorf("read username: %w", err)
	}

	if claims.PreferredUsername == "" || !ascii.IsPrintable(claims.PreferredUsername) {
		return store.User{}, errors.New("provider gave no usable username")
	}

	named, err := a.users.UpdateUserUsername(ctx, user.ID, claims.PreferredUsername)
	if err != nil {
		return store.User{}, fmt.Errorf("save username: %w", err)
	}

	return named, nil
}

func (a *Authenticator) findOrCreateUser(ctx context.Context, issuer, subject string) (store.User, error) {
	user, err := a.users.FindUserByIdentity(ctx, issuer, subject)
	if err == nil {
		// User found
		return user, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return store.User{}, fmt.Errorf("find user: %w", err)
	}

	// First login
	user, err = a.users.CreateUser(ctx, issuer, subject)

	// Handle case of double login at once, where earlier login created the user
	if errors.Is(err, store.ErrExists) {
		user, err = a.users.FindUserByIdentity(ctx, issuer, subject)
	}

	if err != nil {
		return store.User{}, fmt.Errorf("provision user: %w", err)
	}

	return user, nil
}
