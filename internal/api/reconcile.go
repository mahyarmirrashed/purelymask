package api

import (
	"net/http"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func (s *server) handleReconcile(w http.ResponseWriter, r *http.Request) {
	if userOf(r).Role != store.RoleAdmin {
		writeError(w, http.StatusForbidden, "only an admin can do that")
		return
	}

	aliases, err := s.service.Reconcile(r.Context())
	if err != nil {
		// Every failure here is the server's
		s.writeInternalError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponses(aliases))
}
