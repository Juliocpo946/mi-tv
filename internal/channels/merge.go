package channels

// Merge junta la lista nueva con lo guardado, sin duplicar canales.
// Lo guardado que ya no viene en la lista se conserva para seguir revisándolo.
func Merge(fresh, saved []Channel) []Channel {
	byID := map[string]bool{}
	byName := map[string]string{}
	for _, c := range saved {
		byID[c.ID] = true
		byName[slug(c.Name)] = c.ID
	}

	used := map[string]bool{}
	for _, c := range fresh {
		if byID[c.ID] {
			used[c.ID] = true
		}
	}

	result := []Channel{}
	for _, c := range fresh {
		if !byID[c.ID] {
			// Mismo nombre con otro id: es el mismo canal.
			if id, ok := byName[slug(c.Name)]; ok && !used[id] {
				c.ID = id
				used[id] = true
			}
		}
		result = append(result, c)
	}
	for _, c := range saved {
		if !used[c.ID] {
			result = append(result, c)
		}
	}
	return result
}
