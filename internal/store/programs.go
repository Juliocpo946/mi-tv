package store

import "time"

// Tareas que se ejecutan una vez al día.
const (
	GuideRun  = 1
	ScanRun   = 2
	ScanStart = 3 // inicio de una revisión sin terminar
)

type Program struct {
	ChannelID   string    `json:"-"`
	Start       time.Time `json:"start"`
	Stop        time.Time `json:"stop"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
}

func (s *Store) EnsureGuide() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS programs (
			channel_id TEXT, start INTEGER, stop INTEGER, title TEXT, description TEXT,
			PRIMARY KEY (channel_id, start));
		CREATE TABLE IF NOT EXISTS guide_run (n INTEGER PRIMARY KEY, day TEXT);`)
	return err
}

// RunDay devuelve el último día en que terminó la tarea.
func (s *Store) RunDay(run int) string {
	day := ""
	s.db.QueryRow(`SELECT day FROM guide_run WHERE n = ?`, run).Scan(&day) // vacío si no hay
	return day
}

func (s *Store) SetRunDay(run int, day string) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO guide_run VALUES (?, ?)`, run, day)
	return err
}

// SavePrograms reemplaza la programación de un canal a partir del primer programa nuevo.
func (s *Store) SavePrograms(id string, list []Program) error {
	if len(list) == 0 {
		return nil
	}
	first := list[0].Start
	for _, p := range list {
		if p.Start.Before(first) {
			first = p.Start
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM programs WHERE channel_id = ? AND stop > ?`, id, first.Unix()); err != nil {
		return err
	}
	for _, p := range list {
		_, err := tx.Exec(`INSERT OR REPLACE INTO programs VALUES (?, ?, ?, ?, ?)`,
			id, p.Start.Unix(), p.Stop.Unix(), p.Title, p.Description)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) DeleteProgramsBefore(t time.Time) error {
	_, err := s.db.Exec(`DELETE FROM programs WHERE stop <= ?`, t.Unix())
	return err
}

func (s *Store) Programs(id string) ([]Program, error) {
	rows, err := s.db.Query(`SELECT start, stop, title, description FROM programs
		WHERE channel_id = ? AND stop > ? ORDER BY start`, id, time.Now().Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Program{}
	for rows.Next() {
		p := Program{ChannelID: id}
		var start, stop int64
		if err := rows.Scan(&start, &stop, &p.Title, &p.Description); err != nil {
			return nil, err
		}
		p.Start, p.Stop = time.Unix(start, 0), time.Unix(stop, 0)
		list = append(list, p)
	}
	return list, rows.Err()
}