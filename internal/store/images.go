package store

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Image struct {
	ID          string
	ImgchestURL string
	Album       string
	CreatedAt   string
	ContentType string
}

type AlbumInfo struct {
	Album            string `json:"album"`
	Count            int    `json:"count"`
	LocalCount       int    `json:"localCount"`
	Cover            string `json:"cover,omitempty"`
	CoverContentType string `json:"coverContentType,omitempty"`
	Position         int    `json:"position"`
}

type ImageInfo struct {
	ID          string `json:"id"`
	Views       int    `json:"views"`
	Position    int    `json:"position"`
	ContentType string `json:"contentType,omitempty"`
	Local       bool   `json:"local"`
}

func (s *Store) ImagePath(id string) string {
	// ids are derived from album names and may contain '/'
	return filepath.Join(s.imagesDir, url.PathEscape(id))
}

func (s *Store) HasLocal(id string) bool {
	_, err := os.Stat(s.ImagePath(id))
	return err == nil
}

// NewImageID builds the id for the i-th image added to an album in one batch.
func NewImageID(album string, i int) string {
	prefix := strings.ToLower(strings.ReplaceAll(album, " ", "-"))
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), i)
}

func (s *Store) FindImage(id string) (*Image, error) {
	row := s.db.QueryRow(
		`SELECT id, imgchest_url, album, created_at, content_type FROM art_pieces WHERE id = ?`, id)
	var img Image
	var ct sql.NullString
	err := row.Scan(&img.ID, &img.ImgchestURL, &img.Album, &img.CreatedAt, &ct)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if ct.Valid {
		img.ContentType = ct.String
	}
	return &img, nil
}

func (s *Store) SetImageContentType(id string, ct string) error {
	_, err := s.db.Exec(`UPDATE art_pieces SET content_type = ? WHERE id = ?`, ct, id)
	return err
}

func (s *Store) ImportImages(album string, urls []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().Format("2006-01-02 15:04:05")

	var nextPos int
	_ = tx.QueryRow(`SELECT COALESCE(MAX(position), 0) + 1 FROM art_pieces WHERE album = ?`, album).Scan(&nextPos)

	stmt, err := tx.Prepare(
		`INSERT INTO art_pieces (id, imgchest_url, album, created_at, position) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, url := range urls {
		if _, err := stmt.Exec(NewImageID(album, i), url, album, now, nextPos+i); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// AddLocalImage inserts an image that only exists as a local file, at the end of the album.
func (s *Store) AddLocalImage(id, album, contentType string) error {
	_, err := s.db.Exec(
		`INSERT INTO art_pieces (id, imgchest_url, album, created_at, position, content_type)
		 VALUES (?, '', ?, ?, (SELECT COALESCE(MAX(position), 0) + 1 FROM art_pieces WHERE album = ?), ?)`,
		id, album, time.Now().Format("2006-01-02 15:04:05"), album, contentType)
	return err
}

func (s *Store) AlbumImages(album string) ([]Image, error) {
	rows, err := s.db.Query(
		`SELECT id, imgchest_url, album, created_at, content_type FROM art_pieces
		 WHERE album = ? ORDER BY position ASC, created_at DESC`, album)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := []Image{}
	for rows.Next() {
		var img Image
		var ct sql.NullString
		if err := rows.Scan(&img.ID, &img.ImgchestURL, &img.Album, &img.CreatedAt, &ct); err != nil {
			return nil, err
		}
		img.ContentType = ct.String
		images = append(images, img)
	}
	return images, rows.Err()
}

func (s *Store) ListAlbums() ([]AlbumInfo, error) {
	rows, err := s.db.Query(
		`SELECT a.album, COUNT(*),
			(SELECT id FROM art_pieces WHERE album = a.album ORDER BY position ASC, created_at DESC LIMIT 1),
			(SELECT content_type FROM art_pieces WHERE album = a.album ORDER BY position ASC, created_at DESC LIMIT 1),
			COALESCE(m.position, 0)
		 FROM art_pieces a
		 LEFT JOIN albums_meta m ON a.album = m.album
		 GROUP BY a.album
		 ORDER BY COALESCE(m.position, 0) ASC, a.album ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	albums := []AlbumInfo{}
	for rows.Next() {
		var a AlbumInfo
		var ct sql.NullString
		if err := rows.Scan(&a.Album, &a.Count, &a.Cover, &ct, &a.Position); err != nil {
			return nil, err
		}
		if ct.Valid {
			a.CoverContentType = ct.String
		}
		albums = append(albums, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	localCounts, err := s.localCounts()
	if err != nil {
		return nil, err
	}
	for i := range albums {
		albums[i].LocalCount = localCounts[albums[i].Album]
	}
	return albums, nil
}

func (s *Store) localCounts() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT id, album FROM art_pieces`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var id, album string
		if err := rows.Scan(&id, &album); err != nil {
			return nil, err
		}
		if s.HasLocal(id) {
			counts[album]++
		}
	}
	return counts, rows.Err()
}

func (s *Store) ListImages(album string) ([]ImageInfo, error) {
	rows, err := s.db.Query(
		`SELECT a.id, COALESCE(SUM(v.count), 0), a.position, a.content_type FROM art_pieces a
		 LEFT JOIN asset_views v ON a.id = v.asset_id
		 WHERE a.album = ? GROUP BY a.id ORDER BY a.position ASC, a.created_at DESC`, album)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := []ImageInfo{}
	for rows.Next() {
		var img ImageInfo
		var ct sql.NullString
		if err := rows.Scan(&img.ID, &img.Views, &img.Position, &ct); err != nil {
			return nil, err
		}
		if ct.Valid {
			img.ContentType = ct.String
		}
		img.Local = s.HasLocal(img.ID)
		images = append(images, img)
	}
	return images, rows.Err()
}

// DeleteAlbum removes every asset in an album along with its views, ordering and local files.
func (s *Store) DeleteAlbum(album string) error {
	images, err := s.AlbumImages(album)
	if err != nil {
		return err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM asset_views WHERE asset_id IN (SELECT id FROM art_pieces WHERE album = ?)`, album); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM art_pieces WHERE album = ?`, album); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM albums_meta WHERE album = ?`, album); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	for _, img := range images {
		if err := s.removeLocal(img.ID); err != nil {
			return err
		}
	}
	return nil
}

// DeleteImage removes a single asset along with its views and local file.
func (s *Store) DeleteImage(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM asset_views WHERE asset_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM art_pieces WHERE id = ?`, id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return s.removeLocal(id)
}

func (s *Store) removeLocal(id string) error {
	err := os.Remove(s.ImagePath(id))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *Store) ReorderImages(album string, ids []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`UPDATE art_pieces SET position = ? WHERE id = ? AND album = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, id := range ids {
		if _, err := stmt.Exec(i, id, album); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ReorderAlbums(ids []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for i, album := range ids {
		_, err := tx.Exec(
			`INSERT INTO albums_meta (album, position) VALUES (?, ?)
			 ON CONFLICT(album) DO UPDATE SET position = excluded.position`,
			album, i)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
