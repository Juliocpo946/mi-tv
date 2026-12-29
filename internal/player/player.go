// Package player envía órdenes a mpv.
package player

import "encoding/json"

func command(args ...string) error {
	c, err := dial()
	if err != nil {
		return err
	}
	defer c.Close()
	return json.NewEncoder(c).Encode(map[string]any{"command": args})
}

func Load(url, title string) error {
	if err := command("set_property", "force-media-title", title); err != nil {
		return err
	}
	return command("loadfile", url)
}

func TogglePause() error { return command("cycle", "pause") }

func Running() bool {
	c, err := dial()
	if err != nil {
		return false
	}
	c.Close()
	return true
}