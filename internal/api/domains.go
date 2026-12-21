package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/mahyarmirrashed/purelymask/internal/ascii"
)

type domainResponse struct {
	Name                  string `json:"name"`
	SymbolicSubaddressing bool   `json:"symbolicSubaddressing"`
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

	for _, domain := range domains {
		response := domainResponse{Name: domain.Name, SymbolicSubaddressing: domain.SymbolicSubaddressing}
		responses = append(responses, response)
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
