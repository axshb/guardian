package api

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/axshb/guardian/internal/store"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	store     *store.Store
	referrers *store.ReferrerManager
	client    *http.Client
	publicURL string
}

func NewHandler(s *store.Store, r *store.ReferrerManager, publicURL string) *Handler {
	// only the wait for headers is limited; slow viewers can take as long as they need
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	return &Handler{store: s, referrers: r, client: &http.Client{Transport: transport}, publicURL: publicURL}
}

func (h *Handler) RegisterPublic(r chi.Router) {
	r.Get("/health", health)
	r.Get("/robots.txt", robots)
	r.Get("/assets/{id}.{ext}", h.resolve)
	r.Get("/art/{id}", h.resolve)
	r.Get("/assets/{id}", h.resolve)
}

// no auth here: the admin port must sit behind an authenticating proxy
func (h *Handler) RegisterAdmin(r chi.Router) {
	r.Get("/api/info", h.info)
	r.Get("/api/assets/{id}/stats", h.assetStats)
	r.Get("/api/images/{id}/raw", h.rawImage)
	r.Get("/api/albums", h.getAlbums)
	r.Post("/api/albums", h.importImages)
	r.Put("/api/albums/reorder", h.reorderAlbums)
	r.Delete("/api/albums/{album}", h.deleteAlbum)
	r.Get("/api/albums/{album}/images", h.getAlbumImages)
	r.Put("/api/albums/{album}/reorder", h.reorderImages)
	r.Post("/api/albums/{album}/pull", h.pullAlbum)
	r.Post("/api/albums/{album}/upload", h.uploadImages)
	r.Put("/api/albums/{album}/images/{id}", h.replaceImage)
	r.Delete("/api/albums/{album}/images/{id}", h.deleteImage)
	r.Get("/api/referrers", h.getReferrers)
	r.Post("/api/referrers/set-redirect", h.setRedirectImage)
	r.Post("/api/referrers/ban", h.banDomain)
	r.Post("/api/referrers/unban", h.unbanDomain)
	r.Post("/api/referrers/forget", h.forgetDomain)
}

func health(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("ok"))
}

func robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("User-agent: *\nDisallow: /\n"))
}

func (h *Handler) info(w http.ResponseWriter, r *http.Request) {
	replyJSON(w, r, http.StatusOK, map[string]string{"publicUrl": h.publicURL}, nil)
}

// chi leaves params percent-encoded when the path has escapes like %26
func urlParam(r *http.Request, key string) string {
	v := chi.URLParam(r, key)
	if r.URL.RawPath == "" {
		return v
	}
	if u, err := url.PathUnescape(v); err == nil {
		return u
	}
	return v
}

func badRequest(w http.ResponseWriter) {
	http.Error(w, "bad request", http.StatusBadRequest)
}

func serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func reply(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func replyJSON(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
