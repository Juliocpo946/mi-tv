package main

import (
	"net"

	"github.com/Microsoft/go-winio"
)

func dialMPV() (net.Conn, error) {
	return winio.DialPipe(`\\.\pipe\mpv`, nil)
}