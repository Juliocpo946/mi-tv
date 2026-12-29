package player

import (
	"net"

	"github.com/Microsoft/go-winio"
)

func dial() (net.Conn, error) {
	return winio.DialPipe(`\\.\pipe\mpv`, nil)
}
