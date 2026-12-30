package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

func decodeJSON(r *http.Request, v any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// The status is already sent, so a failed write has nobody to tell
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)

	writeError(w, http.StatusInternalServerError, "internal error")
}

func (s *server) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrNoDestination):
		writeError(w, http.StatusBadRequest, "no destination: pass one or set a default")
	case errors.Is(err, service.ErrNoApprovedDomain):
		writeError(w, http.StatusBadRequest, "no approved domain")
	case errors.Is(err, service.ErrDisableAdmin):
		writeError(w, http.StatusBadRequest, "the admin cannot be disabled")
	case errors.Is(err, service.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid input")
	case errors.Is(err, service.ErrForbidden):
		writeError(w, http.StatusForbidden, "only an admin can do that")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, service.ErrState),
		errors.Is(err, store.ErrExists),
		errors.Is(err, store.ErrDeleted):
		writeError(w, http.StatusConflict, "conflict")
	default:
		s.writeInternalError(w, r, err)
	}
}
