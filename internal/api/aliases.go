package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/mahyarmirrashed/purelymask/internal/ascii"
	"github.com/mahyarmirrashed/purelymask/internal/service"
	"github.com/mahyarmirrashed/purelymask/internal/store"
)

type aliasResponse struct {
	ID          int64       `json:"id"`
	Address     string      `json:"address"`
	Domain      string      `json:"domain"`
	LocalPart   string      `json:"localPart"`
	Destination string      `json:"destination"`
	Site        string      `json:"site"`
	Note        string      `json:"note"`
	State       store.State `json:"state"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}

func (s *server) handleCreateAlias(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Domain      string `json:"domain"`
		Mode        string `json:"mode"`
		Site        string `json:"site"`
		Note        string `json:"note"`
		Destination string `json:"destination"`
	}

	err := decodeJSON(r, &request)
	isPrintable := ascii.IsPrintable(request.Domain) &&
		ascii.IsPrintable(request.Mode) &&
		ascii.IsPrintable(request.Site) &&
		ascii.IsPrintable(request.Note) &&
		ascii.IsPrintable(request.Destination)

	if err != nil || !isPrintable {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	params := service.CreateParams{
		Domain:      strings.ToLower(request.Domain),
		Mode:        service.Mode(request.Mode),
		Site:        request.Site,
		Note:        request.Note,
		Destination: request.Destination,
	}

	alias, err := s.service.CreateAlias(r.Context(), userOf(r), params)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusCreated, newAliasResponse(alias))
}

func (s *server) handleListAliases(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	domain := query.Get("domain")
	site := query.Get("site")
	state := query.Get("state")

	isPrintable := ascii.IsPrintable(domain) && ascii.IsPrintable(site) && ascii.IsPrintable(state)
	if !isPrintable {
		writeError(w, http.StatusBadRequest, "invalid query")
		return
	}

	filter := store.AliasFilter{
		Domain: strings.ToLower(domain),
		Site:   site,
		State:  store.State(state),
	}

	aliases, err := s.service.ListAliases(r.Context(), userOf(r), filter)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponses(aliases))
}

func newAliasResponse(alias store.Alias) aliasResponse {
	return aliasResponse{
		ID:          alias.ID,
		Address:     alias.LocalPart + "@" + alias.Domain,
		Domain:      alias.Domain,
		LocalPart:   alias.LocalPart,
		Destination: alias.Destination,
		Site:        alias.Site,
		Note:        alias.Note,
		State:       alias.State,
		CreatedAt:   alias.CreatedAt,
		UpdatedAt:   alias.UpdatedAt,
	}
}

func newAliasResponses(aliases []store.Alias) []aliasResponse {
	responses := make([]aliasResponse, 0, len(aliases))

	for _, alias := range aliases {
		responses = append(responses, newAliasResponse(alias))
	}

	return responses
}
