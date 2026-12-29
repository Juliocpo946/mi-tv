package player

import "net"

func dial() (net.Conn, error) {
	return net.Dial("unix", "/tmp/mpv.sock")
}
