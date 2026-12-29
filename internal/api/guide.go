package api

import (
	"bufio"
	"compress/gzip"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"mi-tv/internal/store"
)

var guideURLs = []string{
	"https://raw.githubusercontent.com/matthuisman/i.mjh.nz/master/PlutoTV/mx.xml.gz",
	"https://raw.githubusercontent.com/acidjesuz/EPGTalk/master/Latino_guide.xml.gz",
	"https://epgshare01.online/epgshare01/epg_ripper_MX1.xml.gz",
}

var (
	extra    = regexp.MustCompile(`\([^)]*\)|^canal[ .]|\.mx$`)
	symbols  = regexp.MustCompile(`[^a-z0-9]+`)
	noAccent = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")
)

// nameKey simplifica un nombre para poder compararlo.
func nameKey(name string) string {
	name = extra.ReplaceAllString(strings.ToLower(name), "")
	return symbols.ReplaceAllString(noAccent.Replace(name), "")
}

type xmlChannel struct {
	ID    string   `xml:"id,attr"`
	Names []string `xml:"display-name"`
}

type xmlProgram struct {
	Channel string `xml:"channel,attr"`
	Start   string `xml:"start,attr"`
	Stop    string `xml:"stop,attr"`
	Title   string `xml:"title"`
	Desc    string `xml:"desc"`
}

// readGuide descarga una guía y junta los programas por canal nuestro.
func readGuide(url string, byID, byName map[string]string, from, to time.Time) (map[string][]store.Program, error) {
	client := &http.Client{Timeout: 2 * time.Minute}
	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la guía respondió %s", res.Status)
	}

	buf := bufio.NewReader(res.Body)
	var body io.Reader = buf
	if head, err := buf.Peek(2); err == nil && head[0] == 0x1f && head[1] == 0x8b {
		if body, err = gzip.NewReader(buf); err != nil {
			return nil, err
		}
	}

	match := map[string]string{} // id de la guía -> id nuestro
	result := map[string][]store.Program{}
	source := map[string]string{} // evita mezclar dos canales de la guía
	dec := xml.NewDecoder(body)
	for {
		token, err := dec.Token()
		if err == io.EOF {
			return result, nil
		}
		if err != nil {
			return nil, err
		}
		el, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		switch el.Name.Local {
		case "channel":
			var c xmlChannel
			if err := dec.DecodeElement(&c, &el); err != nil {
				return nil, err
			}
			if id, ok := byID[c.ID]; ok {
				match[c.ID] = id
				continue
			}
			for _, name := range append(c.Names, c.ID) {
				if id, ok := byName[nameKey(name)]; ok {
					match[c.ID] = id
					break
				}
			}
		case "programme":
			var p xmlProgram
			if err := dec.DecodeElement(&p, &el); err != nil {
				return nil, err
			}
			id, ok := match[p.Channel]
			if !ok || (source[id] != "" && source[id] != p.Channel) {
				continue
			}
			start, err1 := time.Parse("20060102150405 -0700", p.Start)
			stop, err2 := time.Parse("20060102150405 -0700", p.Stop)
			if err1 != nil || err2 != nil || !stop.After(from) || !start.Before(to) {
				continue
			}
			source[id] = p.Channel
			result[id] = append(result[id], store.Program{ChannelID: id, Start: start, Stop: stop, Title: p.Title, Description: p.Desc})
		}
	}
}

// updateGuide trae hoy y mañana, una sola vez al día.
func (s *Server) updateGuide() {
	now := time.Now()
	day := now.Format("2006-01-02")
	if s.db.GuideDay() == day {
		return
	}
	list := s.all()
	byID, byName := map[string]string{}, map[string]string{}
	for _, c := range list {
		if c.Active {
			byID[c.ID] = c.ID
			byName[nameKey(c.Name)] = c.ID
		}
	}
	if len(byID) == 0 {
		return
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	done := map[string]bool{}
	complete := true
	for _, url := range guideURLs {
		guide, err := readGuide(url, byID, byName, today, today.AddDate(0, 0, 2))
		if err != nil {
			log.Println("guía:", url, err)
			complete = false
			continue
		}
		for id, programs := range guide {
			if done[id] {
				continue
			}
			if err := s.db.SavePrograms(id, programs); err != nil {
				log.Println(err)
				complete = false
				continue
			}
			done[id] = true
		}
	}
	if err := s.db.DeleteProgramsBefore(today); err != nil {
		log.Println(err)
	}
	log.Printf("guía: %d de %d canales con programación", len(done), len(byID))
	if complete {
		if err := s.db.SetGuideDay(day); err != nil {
			log.Println(err)
		}
	}
}

func (s *Server) programs(w http.ResponseWriter, r *http.Request) {
	list, err := s.db.Programs(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, list)
}