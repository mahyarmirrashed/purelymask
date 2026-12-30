package api

import (
	"net/http"

	"github.com/mahyarmirrashed/purelymask/internal/store"
)

type userResponse struct {
	ID       int64       `json:"id"`
	Username string      `json:"username"`
	Role     store.Role  `json:"role"`
	State    store.State `json:"state"`
}

func (s *server) handleDisableUser(w http.ResponseWriter, r *http.Request) {
	userID, err := idOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	err = s.service.DisableUser(r.Context(), userOf(r), userID)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleEnableUser(w http.ResponseWriter, r *http.Request) {
	userID, err := idOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	err = s.service.EnableUser(r.Context(), userOf(r), userID)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.service.ListUsers(r.Context(), userOf(r))
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	responses := make([]userResponse, 0, len(users))

	for _, user := range users {
		responses = append(responses, userResponse{
			ID:       user.ID,
			Username: user.Username,
			Role:     user.Role,
			State:    user.State,
		})
	}

	writeJSON(w, http.StatusOK, responses)
}
