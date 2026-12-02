package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strings"

	"github.com/axshb/guardian/internal/store"
)

const maxUploadBytes = 200 << 20

func (h *Handler) getAlbums(w http.ResponseWriter, r *http.Request) {
	albums, err := h.store.ListAlbums()
	replyJSON(w, r, http.StatusOK, albums, err)
}

func (h *Handler) getAlbumImages(w http.ResponseWriter, r *http.Request) {
	images, err := h.store.ListImages(urlParam(r, "album"))
	replyJSON(w, r, http.StatusOK, images, err)
}

func (h *Handler) assetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.store.GetAssetStats(urlParam(r, "id"))
	replyJSON(w, r, http.StatusOK, stats, err)
}

// importImages adds images by source URL, creating the album if it's new.
func (h *Handler) importImages(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Album string   `json:"album"`
		URLs  []string `json:"urls"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Album == "" || len(body.URLs) == 0 {
		badRequest(w)
		return
	}
	if err := h.store.ImportImages(body.Album, body.URLs); err != nil {
		serverError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) deleteAlbum(w http.ResponseWriter, r *http.Request) {
	reply(w, r, h.store.DeleteAlbum(urlParam(r, "album")))
}

func (h *Handler) deleteImage(w http.ResponseWriter, r *http.Request) {
	reply(w, r, h.store.DeleteImage(urlParam(r, "id")))
}

func (h *Handler) reorderAlbums(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []string `json:"ids"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.IDs) == 0 {
		badRequest(w)
		return
	}
	reply(w, r, h.store.ReorderAlbums(body.IDs))
}

func (h *Handler) reorderImages(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []string `json:"ids"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.IDs) == 0 {
		badRequest(w)
		return
	}
	reply(w, r, h.store.ReorderImages(urlParam(r, "album"), body.IDs))
}

// pullAlbum downloads every image in an album that has no local copy yet.
func (h *Handler) pullAlbum(w http.ResponseWriter, r *http.Request) {
	images, err := h.store.AlbumImages(urlParam(r, "album"))
	if err != nil {
		serverError(w, r, err)
		return
	}

	pulled, skipped, failed := 0, 0, []string{}
	for _, img := range images {
		if img.ImgchestURL == "" || h.store.HasLocal(img.ID) {
			skipped++
			continue
		}
		if err := h.pullImage(img); err != nil {
			log.Printf("pull image %s: %v", img.ID, err)
			failed = append(failed, img.ID)
			continue
		}
		pulled++
	}
	replyJSON(w, r, http.StatusOK, map[string]any{"pulled": pulled, "skipped": skipped, "failed": failed}, nil)
}

func (h *Handler) pullImage(img store.Image) error {
	resp, err := h.client.Get(img.ImgchestURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	// a 200 can still be an html error or challenge page
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/") {
		return fmt.Errorf("upstream content type %q", ct)
	}
	if err := writeImageFile(h.store.ImagePath(img.ID), resp.Body); err != nil {
		return err
	}
	return h.store.SetImageContentType(img.ID, ct)
}

// uploadImages stores uploaded files locally and appends them to an album.
func (h *Handler) uploadImages(w http.ResponseWriter, r *http.Request) {
	album := urlParam(r, "album")
	files := readFiles(w, r, "files")
	if len(files) == 0 {
		return
	}

	ids := []string{}
	for i, fh := range files {
		id := store.NewImageID(album, i)
		ct, err := h.writeUpload(id, fh)
		if err == nil {
			err = h.store.AddLocalImage(id, album, ct)
		}
		if err != nil {
			serverError(w, r, err)
			return
		}
		ids = append(ids, id)
	}
	replyJSON(w, r, http.StatusCreated, map[string]any{"ids": ids}, nil)
}

// replaceImage swaps the local file behind an image, keeping its id, link and views.
func (h *Handler) replaceImage(w http.ResponseWriter, r *http.Request) {
	img := h.findImage(w, r, urlParam(r, "id"))
	if img == nil {
		return
	}
	files := readFiles(w, r, "file")
	if len(files) == 0 {
		return
	}
	if len(files) > 1 {
		badRequest(w)
		return
	}
	ct, err := h.writeUpload(img.ID, files[0])
	if err == nil {
		err = h.store.SetImageContentType(img.ID, ct)
	}
	reply(w, r, err)
}

// readFiles returns the uploaded files in field, or nil after answering 400.
func readFiles(w http.ResponseWriter, r *http.Request, field string) []*multipart.FileHeader {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(32 << 20); err != nil || len(r.MultipartForm.File[field]) == 0 {
		badRequest(w)
		return nil
	}
	return r.MultipartForm.File[field]
}

// writeUpload stores an uploaded file as the local copy of id and returns its sniffed content type.
func (h *Handler) writeUpload(id string, fh *multipart.FileHeader) (string, error) {
	f, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return http.DetectContentType(head[:n]), writeImageFile(h.store.ImagePath(id), f)
}

// writeImageFile writes src to path via a temp file so readers never see a partial image.
func writeImageFile(path string, src io.Reader) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, src)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}
