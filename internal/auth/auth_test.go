package auth_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/auth"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

const (
	exampleAudience = "https://purelymask.example.com"
	exampleSubject  = "alice"
	keyID           = "test-key"
)

var errFake = errors.New("fake failure")

// fakeIssuer serves a discovery document and a key set, and signs tokens with its key
type fakeIssuer struct {
	url string
	key *rsa.PrivateKey
}

// racingStore creates the user behind the back of the first lookup, as a second login at the same moment would
type racingStore struct {
	*store.Store

	t     *testing.T
	raced bool
}

type failingStore struct {
	*store.Store
}

// signingKey is made once, because generating an RSA key is slow
var signingKey = sync.OnceValue(func() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}

	return key
})

func (s *racingStore) FindUserByIdentity(ctx context.Context, issuer, subject string) (store.User, error) {
	if !s.raced {
		s.raced = true

		_, err := s.CreateUser(ctx, issuer, subject)
		if err != nil {
			s.t.Fatalf("create user: %v", err)
		}

		return store.User{}, store.ErrNotFound
	}

	return s.Store.FindUserByIdentity(ctx, issuer, subject)
}

func (s *failingStore) FindUserByIdentity(context.Context, string, string) (store.User, error) {
	return store.User{}, errFake
}

func TestAuthenticateCreatesTheFirstUserAsAdmin(t *testing.T) {
	issuer := newFakeIssuer(t)
	authenticator := newAuthenticator(t, newTestStore(t), issuer)

	got, err := authenticator.Authenticate(t.Context(), issuer.sign(t, issuer.claims()))
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}

	want := store.User{
		ID:        got.ID,
		Issuer:    issuer.url,
		Subject:   exampleSubject,
		Role:      store.RoleAdmin,
		CreatedAt: got.CreatedAt,
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestAuthenticateCreatesLaterUsersAsUsers(t *testing.T) {
	issuer := newFakeIssuer(t)
	authenticator := newAuthenticator(t, newTestStore(t), issuer)

	_, err := authenticator.Authenticate(t.Context(), issuer.sign(t, issuer.claims()))
	if err != nil {
		t.Fatalf("authenticate first user: %v", err)
	}

	claims := issuer.claims()
	claims["sub"] = "bob"

	got, err := authenticator.Authenticate(t.Context(), issuer.sign(t, claims))
	if err != nil {
		t.Fatalf("authenticate second user: %v", err)
	}

	if got.Role != store.RoleUser {
		t.Errorf("role = %q, want %q", got.Role, store.RoleUser)
	}
}

func TestAuthenticateReturnsTheSameUserOnALaterLogin(t *testing.T) {
	issuer := newFakeIssuer(t)
	authenticator := newAuthenticator(t, newTestStore(t), issuer)

	first, err := authenticator.Authenticate(t.Context(), issuer.sign(t, issuer.claims()))
	if err != nil {
		t.Fatalf("authenticate first login: %v", err)
	}

	second, err := authenticator.Authenticate(t.Context(), issuer.sign(t, issuer.claims()))
	if err != nil {
		t.Fatalf("authenticate second login: %v", err)
	}

	if second != first {
		t.Errorf("got %+v, want %+v", second, first)
	}
}

// Pocket ID puts its issuer in the audience next to the registered resource
func TestAuthenticateAcceptsAnAudienceListThatContainsTheAudience(t *testing.T) {
	issuer := newFakeIssuer(t)
	authenticator := newAuthenticator(t, newTestStore(t), issuer)

	claims := issuer.claims()
	claims["aud"] = []string{issuer.url, exampleAudience}

	_, err := authenticator.Authenticate(t.Context(), issuer.sign(t, claims))
	if err != nil {
		t.Errorf("authenticate: %v", err)
	}
}

func TestAuthenticateRejectsATokenThatShouldNotBeTrusted(t *testing.T) {
	tests := []struct {
		name   string
		change func(claims map[string]any)
	}{
		{"expired", func(claims map[string]any) { claims["exp"] = time.Now().Add(-time.Hour).Unix() }},
		{"another audience", func(claims map[string]any) { claims["aud"] = []string{"https://other.example.com"} }},
		{"no audience", func(claims map[string]any) { delete(claims, "aud") }},
		{"another issuer", func(claims map[string]any) { claims["iss"] = "https://other.example.com" }},
		{"no subject", func(claims map[string]any) { delete(claims, "sub") }},
		{"subject with a newline", func(claims map[string]any) { claims["sub"] = "ali\nce" }},
		{"subject with a NUL byte", func(claims map[string]any) { claims["sub"] = "ali\x00ce" }},
		{"subject with a non-ASCII character", func(claims map[string]any) { claims["sub"] = "alicé" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issuer := newFakeIssuer(t)
			authenticator := newAuthenticator(t, newTestStore(t), issuer)

			claims := issuer.claims()
			tt.change(claims)

			_, err := authenticator.Authenticate(t.Context(), issuer.sign(t, claims))
			if !errors.Is(err, auth.ErrUnauthenticated) {
				t.Errorf("error = %v, want %v", err, auth.ErrUnauthenticated)
			}
		})
	}
}

func TestAuthenticateRejectsATokenSignedWithAnotherKey(t *testing.T) {
	issuer := newFakeIssuer(t)
	authenticator := newAuthenticator(t, newTestStore(t), issuer)

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	forged := fakeIssuer{url: issuer.url, key: otherKey}

	_, err = authenticator.Authenticate(t.Context(), forged.sign(t, forged.claims()))
	if !errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("error = %v, want %v", err, auth.ErrUnauthenticated)
	}
}

func TestAuthenticateRejectsSomethingThatIsNotAToken(t *testing.T) {
	for _, accessToken := range []string{"", "not-a-token"} {
		t.Run(accessToken, func(t *testing.T) {
			issuer := newFakeIssuer(t)
			authenticator := newAuthenticator(t, newTestStore(t), issuer)

			_, err := authenticator.Authenticate(t.Context(), accessToken)
			if !errors.Is(err, auth.ErrUnauthenticated) {
				t.Errorf("error = %v, want %v", err, auth.ErrUnauthenticated)
			}
		})
	}
}

func TestAuthenticateRejectsWithoutCreatingAUser(t *testing.T) {
	issuer := newFakeIssuer(t)
	testStore := newTestStore(t)
	authenticator := newAuthenticator(t, testStore, issuer)

	claims := issuer.claims()
	claims["exp"] = time.Now().Add(-time.Hour).Unix()

	_, _ = authenticator.Authenticate(t.Context(), issuer.sign(t, claims))

	_, err := testStore.FindUserByIdentity(t.Context(), issuer.url, exampleSubject)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want %v, because no user should exist", err, store.ErrNotFound)
	}
}

func TestAuthenticateWhenAnotherLoginCreatesTheUserFirstReturnsThatUser(t *testing.T) {
	issuer := newFakeIssuer(t)
	racing := &racingStore{Store: newTestStore(t), t: t}
	authenticator := newAuthenticator(t, racing, issuer)

	got, err := authenticator.Authenticate(t.Context(), issuer.sign(t, issuer.claims()))
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}

	want, err := racing.Store.FindUserByIdentity(t.Context(), issuer.url, exampleSubject)
	if err != nil {
		t.Fatalf("find user: %v", err)
	}

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestAuthenticateWhenTheStoreFailsReturnsThatErrorAndNotUnauthenticated(t *testing.T) {
	issuer := newFakeIssuer(t)
	authenticator := newAuthenticator(t, &failingStore{Store: newTestStore(t)}, issuer)

	_, err := authenticator.Authenticate(t.Context(), issuer.sign(t, issuer.claims()))
	if !errors.Is(err, errFake) {
		t.Errorf("error = %v, want %v", err, errFake)
	}

	if errors.Is(err, auth.ErrUnauthenticated) {
		t.Errorf("error = %v, want one that is not %v, because the token was fine", err, auth.ErrUnauthenticated)
	}
}

func newAuthenticator(t *testing.T, users auth.UserStore, issuer *fakeIssuer) *auth.Authenticator {
	t.Helper()

	authenticator, err := auth.New(t.Context(), issuer.url, exampleAudience, users)
	if err != nil {
		t.Fatalf("new authenticator: %v", err)
	}

	return authenticator
}

func newFakeIssuer(t *testing.T) *fakeIssuer {
	t.Helper()

	issuer := &fakeIssuer{key: signingKey()}
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	issuer.url = server.URL

	t.Cleanup(server.Close)

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, map[string]any{
			"issuer":                                issuer.url,
			"jwks_uri":                              issuer.url + "/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})

	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		publicKey := issuer.key.PublicKey

		writeJSON(t, w, map[string]any{"keys": []map[string]string{{
			"kty": "RSA",
			"use": "sig",
			"alg": "RS256",
			"kid": keyID,
			"n":   base64.RawURLEncoding.EncodeToString(publicKey.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(publicKey.E)).Bytes()),
		}}})
	})

	return issuer
}

func newTestStore(t *testing.T) *store.Store {
	t.Helper()

	testStore, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}

	t.Cleanup(func() { _ = testStore.Close() })

	err = testStore.Migrate(t.Context())
	if err != nil {
		t.Fatalf("migrate store: %v", err)
	}

	return testStore
}

func writeJSON(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()

	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		t.Errorf("write json: %v", err)
	}
}

// claims are those of a good token, which a test then changes
func (issuer *fakeIssuer) claims() map[string]any {
	return map[string]any{
		"iss": issuer.url,
		"sub": exampleSubject,
		"aud": []string{exampleAudience},
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(time.Hour).Unix(),
	}
}

func (issuer *fakeIssuer) sign(t *testing.T, claims map[string]any) string {
	t.Helper()

	header := map[string]string{"alg": "RS256", "typ": "at+jwt", "kid": keyID}
	signingInput := encodeSegment(t, header) + "." + encodeSegment(t, claims)
	digest := sha256.Sum256([]byte(signingInput))

	signature, err := rsa.SignPKCS1v15(rand.Reader, issuer.key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func encodeSegment(t *testing.T, v any) string {
	t.Helper()

	encoded, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encode segment: %v", err)
	}

	return base64.RawURLEncoding.EncodeToString(encoded)
}
