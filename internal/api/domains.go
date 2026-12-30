package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/mahyarmirrashed/purelymask/internal/ascii"
)

type domainResponse struct {
	Name string `json:"name"`
}

func (s *server) handleApproveDomain(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if !ascii.IsPrintable(name) {
		writeError(w, http.StatusBadRequest, "invalid domain")
		return
	}

	err := s.service.ApproveDomain(r.Context(), userOf(r), strings.ToLower(name))
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleListDomains(w http.ResponseWriter, r *http.Request) {
	domains, err := s.service.ListDomains(r.Context())
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	responses := make([]domainResponse, 0, len(domains))

	for _, name := range domains {
		responses = append(responses, domainResponse{Name: name})
	}

	writeJSON(w, http.StatusOK, responses)
}

func (s *server) handleListAllDomains(w http.ResponseWriter, r *http.Request) {
	domains, err := s.service.ListAllDomains(r.Context(), userOf(r))
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	responses := make([]domainResponse, 0, len(domains))

	for _, name := range domains {
		responses = append(responses, domainResponse{Name: name})
	}

	writeJSON(w, http.StatusOK, responses)
}

func (s *server) handleUnapproveDomain(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if !ascii.IsPrintable(name) {
		writeError(w, http.StatusBadRequest, "invalid domain")
		return
	}

	err := s.service.UnapproveDomain(r.Context(), userOf(r), strings.ToLower(name))
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
