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

type aliasWithOwnerResponse struct {
	aliasResponse

	OwnerID       int64  `json:"ownerId"`
	OwnerUsername string `json:"ownerUsername"`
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
		Site:        strings.ToLower(request.Site),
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

func (s *server) handleDeleteAlias(w http.ResponseWriter, r *http.Request) {
	aliasID, err := idOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alias id")
		return
	}

	_, err = s.service.DeleteAlias(r.Context(), userOf(r), aliasID)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleDisableAlias(w http.ResponseWriter, r *http.Request) {
	aliasID, err := idOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alias id")
		return
	}

	alias, err := s.service.DisableAlias(r.Context(), userOf(r), aliasID)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponse(alias))
}

func (s *server) handleEnableAlias(w http.ResponseWriter, r *http.Request) {
	aliasID, err := idOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alias id")
		return
	}

	alias, err := s.service.EnableAlias(r.Context(), userOf(r), aliasID)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponse(alias))
}

func (s *server) handleGetAlias(w http.ResponseWriter, r *http.Request) {
	aliasID, err := idOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alias id")
		return
	}

	alias, err := s.service.FindAlias(r.Context(), userOf(r), aliasID)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponse(alias))
}

func (s *server) handleListAliases(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	domain := query.Get("domain")
	site := query.Get("site")
	state := query.Get("state")

	isValid := state == "" || store.State(state).IsValid()
	isPrintable := ascii.IsPrintable(domain) && ascii.IsPrintable(site)

	if !isPrintable || !isValid {
		writeError(w, http.StatusBadRequest, "invalid query")
		return
	}

	filter := store.AliasFilter{
		Domain: strings.ToLower(domain),
		Site:   strings.ToLower(site),
		State:  store.State(state),
	}

	aliases, err := s.service.ListAliases(r.Context(), userOf(r), filter)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponses(aliases))
}

func (s *server) handleListAllAliases(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")

	isValid := state == "" || store.State(state).IsValid()
	if !isValid {
		writeError(w, http.StatusBadRequest, "invalid query")
		return
	}

	filter := store.AliasFilter{State: store.State(state)}

	aliasesWithOwners, err := s.service.ListAllAliases(r.Context(), userOf(r), filter)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	responses := make([]aliasWithOwnerResponse, 0, len(aliasesWithOwners))

	for _, aliasWithOwner := range aliasesWithOwners {
		responses = append(responses, aliasWithOwnerResponse{
			aliasResponse: newAliasResponse(aliasWithOwner.Alias),
			OwnerID:       aliasWithOwner.Owner.ID,
			OwnerUsername: aliasWithOwner.Owner.Username,
		})
	}

	writeJSON(w, http.StatusOK, responses)
}

func (s *server) handleUpdateAliasNote(w http.ResponseWriter, r *http.Request) {
	aliasID, err := idOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alias id")
		return
	}

	var request struct {
		Note *string `json:"note"`
	}

	err = decodeJSON(r, &request)
	if err != nil || request.Note == nil || !ascii.IsPrintable(*request.Note) {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	alias, err := s.service.UpdateAliasNote(r.Context(), userOf(r), aliasID, *request.Note)
	if err != nil {
		s.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponse(alias))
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
