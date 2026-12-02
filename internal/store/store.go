package store

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"sync"
)

type Store struct {
	db        *sql.DB
	imagesDir string

	viewMu       sync.Mutex
	pendingViews map[viewKey]int
	stopFlusher  chan struct{}
	flusherDone  chan struct{}
}

func New(dbPath, imagesDir string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_journal_mode=WAL&_busy_timeout=5000&_txlock=immediate", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	s := &Store{
		db:           db,
		imagesDir:    imagesDir,
		pendingViews: make(map[viewKey]int),
		stopFlusher:  make(chan struct{}),
		flusherDone:  make(chan struct{}),
	}
	go s.viewFlusher()

	return s, nil
}

// Close stops the view flusher, writes any pending views and closes the database.
func (s *Store) Close() error {
	close(s.stopFlusher)
	<-s.flusherDone
	s.flushPending()
	return s.db.Close()
}

func (s *Store) DB() *sql.DB {
	return s.db
}

// Snapshot writes a consistent copy of the database to path, replacing any previous one.
func (s *Store) Snapshot(path string) error {
	tmp := path + ".tmp"
	if err := os.Remove(tmp); err != nil && !os.IsNotExist(err) {
		return err
	}
	if _, err := s.db.Exec(`VACUUM INTO ?`, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func migrate(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS art_pieces (
	id TEXT PRIMARY KEY,
	imgchest_url TEXT NOT NULL,
	album TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_art_pieces_album ON art_pieces(album);

CREATE TABLE IF NOT EXISTS asset_views (
	asset_id TEXT NOT NULL,
	domain TEXT NOT NULL,
	count INTEGER NOT NULL DEFAULT 0,
	first_seen INTEGER NOT NULL,
	last_seen INTEGER NOT NULL,
	PRIMARY KEY (asset_id, domain)
);

CREATE INDEX IF NOT EXISTS idx_views_asset ON asset_views(asset_id);

CREATE TABLE IF NOT EXISTS domains (
	domain TEXT PRIMARY KEY,
	banned INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT
);
`
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	// Add position column to art_pieces if missing
	_, _ = db.Exec(`ALTER TABLE art_pieces ADD COLUMN position INTEGER DEFAULT 0`)

	// Add content_type column to art_pieces if missing
	_, _ = db.Exec(`ALTER TABLE art_pieces ADD COLUMN content_type TEXT`)

	// Album ordering table
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS albums_meta (
		album TEXT PRIMARY KEY,
		position INTEGER NOT NULL DEFAULT 0
	)`)

	log.Println("database migrated")
	return nil
}
