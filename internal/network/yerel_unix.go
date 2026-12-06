//go:build !windows

package network

import (
	"syscall"

	"golang.org/x/sys/unix"
)

func yerelSoketAyarla(_, _ string, c syscall.RawConn) error {
	var sonHata error
	_ = c.Control(func(fd uintptr) {
		if err := unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEADDR, 1); err != nil {
			sonHata = err
		}
		_ = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_BROADCAST, 1)
	})
	return sonHata
}
