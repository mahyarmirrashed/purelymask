package api

import (
	"net/http"

	"github.com/mahyarmirrashed/purelymask/internal/ascii"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

type meResponse struct {
	ID                 int64      `json:"id"`
	Username           string     `json:"username"`
	Role               store.Role `json:"role"`
	DefaultDestination string     `json:"defaultDestination"`
}

func (s *server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, newMeResponse(userOf(r)))
}

func (s *server) handlePatchMe(w http.ResponseWriter, r *http.Request) {
	var request struct {
		DefaultDestination string `json:"defaultDestination"`
	}

	err := decodeJSON(r, &request)
	if err != nil || !ascii.IsPrintable(request.DefaultDestination) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := s.service.UpdateDefaultDestination(r.Context(), userOf(r), request.DefaultDestination)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, newMeResponse(user))
}

func newMeResponse(user store.User) meResponse {
	return meResponse{
		ID:                 user.ID,
		Username:           user.Username,
		Role:               user.Role,
		DefaultDestination: user.DefaultDestination,
	}
}
