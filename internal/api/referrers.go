package api

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) getReferrers(w http.ResponseWriter, r *http.Request) {
	domains, err := h.referrers.ListReferrersDetailed()
	body := map[string]any{"domains": domains, "redirectImage": h.referrers.GetRedirectImageUrl()}
	replyJSON(w, r, http.StatusOK, body, err)
}

func (h *Handler) setRedirectImage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		badRequest(w)
		return
	}
	reply(w, r, h.referrers.SetRedirectImage(body.URL))
}

func (h *Handler) banDomain(w http.ResponseWriter, r *http.Request) {
	domain := readDomain(w, r)
	if domain == "" {
		return
	}
	// direct views have no referrer to ban
	if domain == "direct" {
		badRequest(w)
		return
	}
	reply(w, r, h.referrers.SetBanned(domain, true))
}

func (h *Handler) unbanDomain(w http.ResponseWriter, r *http.Request) {
	if domain := readDomain(w, r); domain != "" {
		reply(w, r, h.referrers.SetBanned(domain, false))
	}
}

func (h *Handler) forgetDomain(w http.ResponseWriter, r *http.Request) {
	if domain := readDomain(w, r); domain != "" {
		reply(w, r, h.referrers.ForgetDomain(domain))
	}
}

// readDomain returns the body's domain, or "" after answering 400.
func readDomain(w http.ResponseWriter, r *http.Request) string {
	var body struct {
		Domain string `json:"domain"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Domain == "" {
		badRequest(w)
		return ""
	}
	return body.Domain
}
