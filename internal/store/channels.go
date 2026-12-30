package store

import (
	"encoding/json"
	"time"

	"mi-tv/internal/channels"
)

// Save agrega un canal que funciona, o lo actualiza y reactiva. No toca su número.
func (s *Store) Save(c channels.Channel) error {
	categories, err := json.Marshal(c.Categories)
	if err != nil {
		return err
	}
	urls, err := json.Marshal(c.URLs)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.Exec(`
		INSERT INTO channels (id, name, source, logo, categories, quality, urls, active, created_at, updated_at, checked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			updated_at = CASE WHEN name IS NOT excluded.name OR logo IS NOT excluded.logo
				OR categories IS NOT excluded.categories OR quality IS NOT excluded.quality
				OR urls IS NOT excluded.urls THEN excluded.updated_at ELSE updated_at END,
			name = excluded.name, source = excluded.source, logo = excluded.logo,
			categories = excluded.categories, quality = excluded.quality, urls = excluded.urls,
			active = 1, checked_at = excluded.checked_at`,
		c.ID, c.Name, c.Source, c.Logo, string(categories), c.Quality, string(urls), now, now, now)
	return err
}

// Deactivate apaga un canal guardado. Si no existe, no hace nada.
func (s *Store) Deactivate(id string) error {
	_, err := s.db.Exec(`UPDATE channels SET active = 0, checked_at = ? WHERE id = ?`,
		time.Now().UTC().Format(time.RFC3339), id)
	return err
}

// Channels devuelve todos los canales, ordenados por número.
func (s *Store) Channels() ([]channels.Channel, error) {
	rows, err := s.db.Query(`SELECT id, COALESCE(num, 0), name, source, logo, categories, quality, urls, active,
		COALESCE(checked_at, '') FROM channels ORDER BY num IS NULL, num, name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []channels.Channel{}
	for rows.Next() {
		var c channels.Channel
		var categories, urls string
		if err := rows.Scan(&c.ID, &c.Number, &c.Name, &c.Source, &c.Logo, &categories, &c.Quality, &urls, &c.Active, &c.CheckedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(categories), &c.Categories); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(urls), &c.URLs); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}