package channels

import (
	"bufio"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type Channel struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"-"`
}

var extinf = regexp.MustCompile(`^#EXTINF:-?\d+(?:\s+[\w-]+="[^"]*")*\s*,(.*)$`)

func Load(listURL string) ([]Channel, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	res, err := client.Get(listURL)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la lista respondió %s", res.Status)
	}

	list := []Channel{}
	name := ""
	sc := bufio.NewScanner(res.Body)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if m := extinf.FindStringSubmatch(line); m != nil {
			name = m[1]
		} else if name != "" && strings.HasPrefix(line, "http") {
			list = append(list, Channel{ID: len(list), Name: name, URL: line})
			name = ""
		}
	}
	return list, sc.Err()
}