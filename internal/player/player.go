// Package player envía órdenes a mpv.
package player

import (
	"bufio"
	"encoding/json"
	"time"
)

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

// Press simula que se presionó un botón en mpv.
func Press(key string) error { return command("keypress", key) }

// Loading muestra un aviso en la tele; con texto vacío lo quita.
func Loading(text string) error { return command("script-message", "loading", text) }

// Playing indica si mpv tiene un canal abierto o abriéndose.
func Playing() bool {
	c, err := dial()
	if err != nil {
		return false
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	request := map[string]any{"command": []string{"get_property", "idle-active"}, "request_id": 1}
	if err := json.NewEncoder(c).Encode(request); err != nil {
		return false
	}
	lines := bufio.NewScanner(c)
	for lines.Scan() {
		var reply struct {
			Data      any `json:"data"`
			RequestID int `json:"request_id"`
		}
		if json.Unmarshal(lines.Bytes(), &reply) == nil && reply.RequestID == 1 {
			idle, ok := reply.Data.(bool)
			return ok && !idle
		}
	}
	return false
}

func Running() bool {
	c, err := dial()
	if err != nil {
		return false
	}
	c.Close()
	return true
}