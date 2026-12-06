//go:build windows

package network

import (
	"syscall"

	"golang.org/x/sys/windows"
)

func yerelSoketAyarla(_, _ string, c syscall.RawConn) error {
	var sonHata error
	_ = c.Control(func(fd uintptr) {
		h := windows.Handle(fd)
		if err := windows.SetsockoptInt(h, windows.SOL_SOCKET, windows.SO_REUSEADDR, 1); err != nil {
			sonHata = err
		}
		_ = windows.SetsockoptInt(h, windows.SOL_SOCKET, windows.SO_BROADCAST, 1)
	})
	return sonHata
}
