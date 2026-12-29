package store

import (
	"cmp"
	"slices"

	"mi-tv/internal/channels"
)

const (
	noCategory = 500  // aquí empiezan los canales sin categoría
	overflow   = 1000 // si las categorías no caben antes del 500, siguen aquí
)

// El orden de esta lista define la numeración.
// Las categorías que no estén aquí van después de Legislative.
var categoryOrder = []string{
	"General",
	"Movies", "Películas", "Series", "Animation", "Kids", "Family",
	"Entertainment", "Comedy", "Reality", "Music", "Zona Paranormal",
	"Sports", "Lifestyle", "Travel", "Culture", "News", "Weather",
	"Documentary", "Education", "Legislative",
}

type block struct {
	first, last int
	category    string
}

func category(c channels.Channel) string {
	if len(c.Categories) > 0 {
		return c.Categories[0]
	}
	return ""
}

// rank da la posición: las de la lista, luego las demás y al final sin categoría.
func rank(cat string) int {
	if cat == "" {
		return len(categoryOrder) + 1
	}
	if i := slices.Index(categoryOrder, cat); i >= 0 {
		return i
	}
	return len(categoryOrder)
}

// AssignNumbers numera solo los canales que aún no tienen número.
func (s *Store) AssignNumbers() error {
	all, err := s.Channels()
	if err != nil {
		return err
	}
	used := map[int]bool{}
	pending := []channels.Channel{}
	for _, c := range all {
		if c.Number > 0 {
			used[c.Number] = true
		} else {
			pending = append(pending, c)
		}
	}
	if len(pending) == 0 {
		return nil
	}
	slices.SortStableFunc(pending, func(a, b channels.Channel) int {
		x, y := category(a), category(b)
		return cmp.Or(cmp.Compare(rank(x), rank(y)), cmp.Compare(x, y))
	})

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`SELECT first, last, category FROM blocks ORDER BY first`)
	if err != nil {
		return err
	}
	defer rows.Close()
	blocks := []block{}
	for rows.Next() {
		var b block
		if err := rows.Scan(&b.first, &b.last, &b.category); err != nil {
			return err
		}
		blocks = append(blocks, b)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()

	assign := func(c channels.Channel, n int) error {
		used[n] = true
		_, err := tx.Exec(`UPDATE channels SET num = ? WHERE id = ?`, n, c.ID)
		return err
	}

	for start := 0; start < len(pending); {
		cat := category(pending[start])
		end := start
		for end < len(pending) && category(pending[end]) == cat {
			end++
		}
		group := pending[start:end]
		start = end

		// Primero los espacios libres de su categoría.
		for _, b := range blocks {
			for n := b.first; b.category == cat && n <= b.last && len(group) > 0; n++ {
				if used[n] {
					continue
				}
				if err := assign(group[0], n); err != nil {
					return err
				}
				group = group[1:]
			}
		}
		if len(group) == 0 {
			continue
		}

		// Si no caben, se busca un bloque libre con 9 lugares extra.
		size := len(group) + 9
		first := 1
		if cat == "" {
			first = noCategory
		}
		for moved := true; moved; {
			moved = false
			if cat != "" && first < overflow && first+size > noCategory {
				first, moved = overflow, true
			}
			for _, b := range blocks {
				if first <= b.last && first+size-1 >= b.first {
					first, moved = b.last+1, true
				}
			}
		}
		b := block{first, first + size - 1, cat}
		if _, err := tx.Exec(`INSERT INTO blocks VALUES (?, ?, ?)`, b.first, b.last, b.category); err != nil {
			return err
		}
		blocks = append(blocks, b)
		for i, c := range group {
			if err := assign(c, first+i); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}