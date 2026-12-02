package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/axshb/guardian/internal/store"
	"github.com/go-chi/chi/v5"
)

// resolve is the public image route: it enforces bans and counts the view.
func (h *Handler) resolve(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	id = strings.TrimSuffix(id, path.Ext(id))
	img := h.findImage(w, r, id)
	if img == nil {
		return
	}

	domain := store.ExtractHost(r.Header.Get("Referer"))
	if domain != "" && h.referrers.IsBanned(domain) {
		h.serveRedirectImage(w, r)
		return
	}
	if err := h.serveImage(w, r, img); err != nil {
		log.Printf("serve image %s: %v", id, err)
		return
	}

	if domain == "" {
		domain = "direct"
	}
	h.store.RecordView(id, domain)
}

// rawImage serves an image to the dashboard without ban checks or view counting.
func (h *Handler) rawImage(w http.ResponseWriter, r *http.Request) {
	img := h.findImage(w, r, urlParam(r, "id"))
	if img == nil {
		return
	}
	if err := h.serveImage(w, r, img); err != nil {
		log.Printf("serve image %s: %v", img.ID, err)
	}
}

// findImage returns nil after answering 404 or 500 when there is no image to serve.
func (h *Handler) findImage(w http.ResponseWriter, r *http.Request, id string) *store.Image {
	img, err := h.store.FindImage(id)
	if err != nil {
		serverError(w, r, err)
		return nil
	}
	if img == nil {
		http.Error(w, "not found", http.StatusNotFound)
	}
	return img
}

// serveImage writes the local copy of img, or proxies it from imgchest if there is none.
// On failure it has already answered; the returned error is for logging.
func (h *Handler) serveImage(w http.ResponseWriter, r *http.Request, img *store.Image) error {
	f, err := os.Open(h.store.ImagePath(img.ID))
	if err == nil {
		defer f.Close()
		setNoCacheHeaders(w)
		// ServeContent sniffs the type when none is set
		if img.ContentType != "" {
			w.Header().Set("Content-Type", img.ContentType)
		}
		http.ServeContent(w, r, "", time.Time{}, f)
		return nil
	}
	if !os.IsNotExist(err) {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return err
	}
	if img.ImgchestURL == "" {
		http.Error(w, "not found", http.StatusNotFound)
		return fmt.Errorf("no local file and no imgchest url")
	}

	resp, err := h.fetchFor(r, img.ImgchestURL)
	if err != nil {
		http.Error(w, "bad gateway", http.StatusBadGateway)
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "bad gateway", http.StatusBadGateway)
		return fmt.Errorf("upstream status %d", resp.StatusCode)
	}

	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "image/jpeg"
	}
	if img.ContentType == "" {
		go func() {
			if err := h.store.SetImageContentType(img.ID, ct); err != nil {
				log.Printf("store content_type %s: %v", img.ID, err)
			}
		}()
	}
	setNoCacheHeaders(w)
	w.Header().Set("Content-Type", ct)
	_, _ = io.Copy(w, resp.Body)
	return nil
}

// serveRedirectImage answers a banned referrer with the redirect image, or 403 if there is none.
func (h *Handler) serveRedirectImage(w http.ResponseWriter, r *http.Request) {
	redirectURL := h.referrers.GetRedirectImageUrl()
	if redirectURL == "" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	resp, err := h.fetchFor(r, redirectURL)
	if err == nil && resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		err = fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	if err != nil {
		log.Printf("fetch redirect image: %v", err)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	defer resp.Body.Close()

	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "image/jpeg"
	}
	setNoCacheHeaders(w)
	w.Header().Set("Content-Type", ct)
	_, _ = io.Copy(w, resp.Body)
}

// fetchFor GETs src for the lifetime of r, so the upstream request stops when the viewer leaves.
func (h *Handler) fetchFor(r *http.Request, src string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, src, nil)
	if err != nil {
		return nil, err
	}
	return h.client.Do(req)
}

func setNoCacheHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate, max-age=0, s-maxage=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "Thu, 01 Jan 1970 00:00:00 GMT")
}
