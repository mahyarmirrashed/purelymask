package api

import "net/http"

type OIDCSettings struct {
	Issuer   string `json:"issuer"`
	ClientID string `json:"clientId"`
	Audience string `json:"audience"`
}

func (s *server) handleGetOIDC(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.oidc)
}
