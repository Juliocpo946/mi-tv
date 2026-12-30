package api

import (
	"net/http"
	"slices"

	"mi-tv/internal/player"
)

// Solo estos botones se pueden enviar desde la web.
var allowedKeys = []string{
	"UP", "DOWN", "LEFT", "RIGHT", "ENTER", "ESC",
	"VOLUME_UP", "VOLUME_DOWN", "MUTE",
	"0", "1", "2", "3", "4", "5", "6", "7", "8", "9",
}

func (s *Server) pressKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	// Estos nombres se traducen a la tecla de mpv.
	switch key {
	case "GUIDE":
		key = "?"
	case "DESCRIPTION":
		key = "+"
	default:
		if !slices.Contains(allowedKeys, key) {
			http.Error(w, "botón no permitido", http.StatusBadRequest)
			return
		}
	}
	if err := player.Press(key); err != nil {
		http.Error(w, "mpv no está abierto", http.StatusBadGateway)
	}
}