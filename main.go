package main

import (
	"bytes"
	"context"
	"embed"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/axshb/guardian/internal/api"
	"github.com/axshb/guardian/internal/config"
	"github.com/axshb/guardian/internal/store"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	_ "modernc.org/sqlite"
)

//go:embed dashboard/dist/*
var spaFiles embed.FS

var spaFS fs.FS

func init() {
	var err error
	spaFS, err = fs.Sub(spaFiles, "dashboard/dist")
	if err != nil {
		log.Fatalf("spa fs: %v", err)
	}
}

func main() {
	cfg := config.Load()

	imagesDir := filepath.Join(cfg.DataPath, "images")
	backupDir := filepath.Join(cfg.DataPath, "backup")
	for _, dir := range []string{imagesDir, backupDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	s, err := store.New(cfg.DBPath, imagesDir)
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	refs := store.NewReferrerManager(s.DB())
	h := api.NewHandler(s, refs, cfg.PublicURL)

	public := chi.NewRouter()
	public.Use(chiMiddleware.Recoverer)
	public.Use(chiMiddleware.StripSlashes)
	h.RegisterPublic(public)

	admin := chi.NewRouter()
	admin.Use(chiMiddleware.Recoverer)
	admin.Use(chiMiddleware.StripSlashes)
	h.RegisterAdmin(admin)
	admin.Get("/*", spaHandler)

	publicSrv := &http.Server{Addr: ":" + cfg.Port, Handler: public, ReadHeaderTimeout: 10 * time.Second}
	adminSrv := &http.Server{Addr: ":" + cfg.AdminPort, Handler: http.NewCrossOriginProtection().Handler(admin)}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go listen(publicSrv, "public")
	go listen(adminSrv, "admin")
	go snapshotLoop(ctx, s, filepath.Join(backupDir, "assets.db"))

	<-ctx.Done()
	log.Println("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := publicSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown public: %v", err)
	}
	if err := adminSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown admin: %v", err)
	}
	if err := s.Close(); err != nil {
		log.Printf("close store: %v", err)
	}
}

func listen(srv *http.Server, name string) {
	log.Printf("guardian %s listening on %s", name, srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("%s server: %v", name, err)
	}
}

// snapshotLoop keeps a consistent copy of the database at path for file-level backups.
func snapshotLoop(ctx context.Context, s *store.Store, path string) {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if err := s.Snapshot(path); err != nil {
			log.Printf("snapshot: %v", err)
		}
		timer.Reset(time.Hour)
	}
}

// spaHandler serves the dashboard SPA for any non-API route.
func spaHandler(w http.ResponseWriter, r *http.Request) {
	filePath := strings.TrimPrefix(r.URL.Path, "/")
	if filePath == "" {
		filePath = "index.html"
	}

	// Try to serve the exact file; http.ServeContent detects Content-Type from filename.
	data, err := fs.ReadFile(spaFS, filePath)
	if err == nil {
		http.ServeContent(w, r, path.Base(filePath), time.Time{}, bytes.NewReader(data))
		return
	}

	// Fallback to index.html for SPA client-side routing
	index, err := spaFS.Open("index.html")
	if err != nil {
		http.Error(w, "SPA not found", http.StatusInternalServerError)
		return
	}
	defer index.Close()
	indexData, _ := io.ReadAll(index)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(indexData))
}
