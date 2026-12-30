package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/mahyarmirrashed/purelymask/internal/auth"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

type userContextKey struct{}

func (s *server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accessToken, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found {
			writeUnauthenticated(w)
			return
		}

		user, err := s.authenticator.Authenticate(r.Context(), accessToken)
		if errors.Is(err, auth.ErrUnauthenticated) {
			writeUnauthenticated(w)
			return
		} else if errors.Is(err, auth.ErrDisabled) {
			writeError(w, http.StatusForbidden, "your account is disabled")
			return
		} else if err != nil {
			s.writeInternalError(w, r, err)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userOf(r *http.Request) store.User {
	user, _ := r.Context().Value(userContextKey{}).(store.User)

	return user
}

func writeUnauthenticated(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, http.StatusUnauthorized, "unauthenticated")
}
