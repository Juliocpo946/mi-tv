package store

import (
	"cmp"
	"database/sql"
	"fmt"
	"slices"

	"mi-tv/internal/channels"
)

const (
	uncategorizedSize = 30 // canales sin categoría: del 1 al 30
	spareSlots        = 10 // lugares libres al final de cada bloque
	layoutVersion     = 1  // súbela para volver a numerar todo
)

type group struct {
	name       string
	categories []string
}

// El orden de esta lista define la numeración. Cada grupo comparte un bloque.
// Las categorías nuevas van al final, cada una con su propio bloque.
var groups = []group{
	{"General y Familia", []string{"General", "Family", "Public"}},
	{"Infantil y Juvenil", []string{"Kids", "Animation", "Teen"}},
	{"Películas y Series", []string{"Películas", "Movies", "Series", "Retro"}},
	{"Entretenimiento", []string{"Entretenimiento", "Entertainment", "Comedia", "Comedy", "Reality", "Competencia"}},
	{"Deportes", []string{"Deportes", "Sports"}},
	{"Música", []string{"Música", "Music"}},
	{"Noticias y Clima", []string{"Noticias", "News", "Weather"}},
	{"Documentales y Cultura", []string{"Curiosidad", "Investigación", "Documentary", "Culture"}},
	{"Estilo de Vida y Viajes", []string{"Estilo de Vida", "Lifestyle", "Travel"}},
}

type block struct {
	first, last int
	group       string
}

type place struct {
	group          string
	rank, position int
}

// placeOf ubica un canal según su primera categoría.
func placeOf(c channels.Channel) place {
	if len(c.Categories) == 0 {
		return place{rank: -1}
	}
	cat := c.Categories[0]
	for rank, g := range groups {
		if i := slices.Index(g.categories, cat); i >= 0 {
			return place{g.name, rank, i}
		}
	}
	return place{group: cat, rank: len(groups)}
}

func compareChannels(a, b channels.Channel) int {
	x, y := placeOf(a), placeOf(b)
	return cmp.Or(cmp.Compare(x.rank, y.rank), cmp.Compare(x.group, y.group),
		cmp.Compare(x.position, y.position), cmp.Compare(a.Name, b.Name))
}

// AssignNumbers numera los canales visibles que aún no tienen número.
// Todo ocurre en una transacción: un corte de luz no la deja a medias.
func (s *Store) AssignNumbers() error {
	all, err := s.Channels()
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	version := 0
	if err := tx.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version < layoutVersion {
		reset := fmt.Sprintf(`UPDATE channels SET num = NULL;
			DELETE FROM blocks;
			INSERT INTO blocks VALUES (1, %d, '');
			PRAGMA user_version = %d;`, uncategorizedSize, layoutVersion)
		if _, err := tx.Exec(reset); err != nil {
			return err
		}
		for i := range all {
			all[i].Number = 0
		}
	}

	used := map[int]bool{}
	pending := []channels.Channel{}
	for _, c := range all {
		switch {
		case channels.Hidden(c):
			if _, err := tx.Exec(`UPDATE channels SET num = NULL WHERE id = ?`, c.ID); err != nil {
				return err
			}
		case c.Number > 0:
			used[c.Number] = true
		default:
			pending = append(pending, c)
		}
	}
	slices.SortStableFunc(pending, compareChannels)

	blocks, err := readBlocks(tx)
	if err != nil {
		return err
	}
	end := 0
	for _, b := range blocks {
		end = max(end, b.last)
	}

	assign := func(c channels.Channel, n int) error {
		used[n] = true
		_, err := tx.Exec(`UPDATE channels SET num = ? WHERE id = ?`, n, c.ID)
		return err
	}

	for start := 0; start < len(pending); {
		name := placeOf(pending[start]).group
		stop := start
		for stop < len(pending) && placeOf(pending[stop]).group == name {
			stop++
		}
		waiting := pending[start:stop]
		start = stop

		// Primero los lugares libres de sus bloques.
		for _, b := range blocks {
			for n := b.first; b.group == name && n <= b.last && len(waiting) > 0; n++ {
				if used[n] {
					continue
				}
				if err := assign(waiting[0], n); err != nil {
					return err
				}
				waiting = waiting[1:]
			}
		}
		if len(waiting) == 0 {
			continue
		}

		// Si no caben, se abre un bloque al final.
		b := block{end + 1, end + len(waiting) + spareSlots, name}
		if _, err := tx.Exec(`INSERT INTO blocks VALUES (?, ?, ?)`, b.first, b.last, b.group); err != nil {
			return err
		}
		blocks = append(blocks, b)
		end = b.last
		for i, c := range waiting {
			if err := assign(c, b.first+i); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func readBlocks(tx *sql.Tx) ([]block, error) {
	rows, err := tx.Query(`SELECT first, last, category FROM blocks ORDER BY first`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []block{}
	for rows.Next() {
		var b block
		if err := rows.Scan(&b.first, &b.last, &b.group); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}