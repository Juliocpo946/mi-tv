// Package store guarda favoritos, último canal y canales caídos.
package store

import (
	"database/sql"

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
		CREATE TABLE IF NOT EXISTS dead (id TEXT PRIMARY KEY);`)
	return &Store{db}, err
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

func (s *Store) SetStatus(id string, ok bool) error {
	q := `INSERT OR IGNORE INTO dead (id) VALUES (?)`
	if ok {
		q = `DELETE FROM dead WHERE id = ?`
	}
	_, err := s.db.Exec(q, id)
	return err
}

func (s *Store) Dead() map[string]bool {
	dead := map[string]bool{}
	rows, err := s.db.Query(`SELECT id FROM dead`)
	if err != nil {
		return dead
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			dead[id] = true
		}
	}
	return dead
}
