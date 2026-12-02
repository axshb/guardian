package store

import (
	"log"
	"time"
)

type viewKey struct {
	assetID string
	domain  string
}

type ReferrerView struct {
	Domain    string `json:"domain"`
	Count     int    `json:"count"`
	FirstSeen int64  `json:"first_seen"`
	LastSeen  int64  `json:"last_seen"`
}

type AssetStats struct {
	Total     int            `json:"total"`
	Referrers []ReferrerView `json:"referrers"`
}

func (s *Store) RecordView(assetID, domain string) {
	s.viewMu.Lock()
	s.pendingViews[viewKey{assetID: assetID, domain: domain}]++
	s.viewMu.Unlock()
}

func (s *Store) viewFlusher() {
	defer close(s.flusherDone)
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.flushPending()
		case <-s.stopFlusher:
			return
		}
	}
}

func (s *Store) flushPending() {
	s.viewMu.Lock()
	batch := s.pendingViews
	if len(batch) > 0 {
		s.pendingViews = make(map[viewKey]int)
	}
	s.viewMu.Unlock()

	if len(batch) > 0 {
		s.flushViews(batch)
	}
}

func (s *Store) flushViews(batch map[viewKey]int) {
	tx, err := s.db.Begin()
	if err != nil {
		log.Printf("flush views begin tx: %v", err)
		return
	}
	defer tx.Rollback()

	now := time.Now().Unix()

	stmt, err := tx.Prepare(
		`INSERT INTO asset_views (asset_id, domain, count, first_seen, last_seen) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(asset_id, domain) DO UPDATE SET count = count + excluded.count, last_seen = excluded.last_seen`)
	if err != nil {
		log.Printf("flush views: %v", err)
		return
	}
	defer stmt.Close()

	for k, count := range batch {
		if _, err := stmt.Exec(k.assetID, k.domain, count, now, now); err != nil {
			log.Printf("flush views: %v", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		log.Printf("flush views: %v", err)
	}
}

func (s *Store) GetAssetStats(assetID string) (*AssetStats, error) {
	var total int
	err := s.db.QueryRow(
		`SELECT COALESCE(SUM(count), 0) FROM asset_views WHERE asset_id = ?`, assetID).Scan(&total)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(
		`SELECT domain, count, first_seen, last_seen FROM asset_views
		 WHERE asset_id = ? ORDER BY count DESC`, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	refs := []ReferrerView{}
	for rows.Next() {
		var r ReferrerView
		if err := rows.Scan(&r.Domain, &r.Count, &r.FirstSeen, &r.LastSeen); err != nil {
			return nil, err
		}
		refs = append(refs, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &AssetStats{Total: total, Referrers: refs}, nil
}
