// Package store guarda canales, favoritos y último canal.
package store

import (
	"database/sql"
	"strings"

	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // evita errores de base bloqueada
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS favorites (id TEXT PRIMARY KEY);
		CREATE TABLE IF NOT EXISTS last (n INTEGER PRIMARY KEY, id TEXT);
		CREATE TABLE IF NOT EXISTS channels (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, source TEXT, logo TEXT,
			categories TEXT, quality TEXT, urls TEXT, active INTEGER NOT NULL,
			created_at TEXT, updated_at TEXT, checked_at TEXT);
		CREATE TABLE IF NOT EXISTS blocks (first INTEGER PRIMARY KEY, last INTEGER, category TEXT);`)
	if err != nil {
		return nil, err
	}
	// Agrega la columna a bases creadas con la versión anterior.
	_, err = db.Exec(`ALTER TABLE channels ADD COLUMN num INTEGER`)
	if err != nil && !strings.Contains(err.Error(), "duplicate column") {
		return nil, err
	}
	_, err = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS channels_num ON channels(num)`)
	if err != nil {
		return nil, err
	}
	return &Store{db}, nil
}

func (s *Store) Set(id string, favorite bool) error {
	q := `DELETE FROM favorites WHERE id = ?`
	if favorite {
		q = `INSERT OR IGNORE INTO favorites (id) VALUES (?)`
	}
	_, err := s.db.Exec(q, id)
	return err
}

func (s *Store) List() ([]string, error) {
	rows, err := s.db.Query(`SELECT id FROM favorites`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) SetLast(id string) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO last VALUES (1, ?)`, id)
	return err
}

func (s *Store) Last() string {
	id := ""
	s.db.QueryRow(`SELECT id FROM last WHERE n = 1`).Scan(&id) // vacío si no hay
	return id
}