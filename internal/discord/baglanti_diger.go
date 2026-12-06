//go:build !windows

package discord

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
)

// ipcDizinleri, Discord'un unix soketini koyabileceği dizinlerdir: önce
// ortam değişkenlerindeki geçici dizinler, sonra Flatpak/Snap kurulumlarının
// alt dizinleri.
func ipcDizinleri(ortam func(string) string) []string {
	var tabanlar []string
	for _, ad := range []string{"XDG_RUNTIME_DIR", "TMPDIR", "TMP", "TEMP"} {
		if d := ortam(ad); d != "" {
			tabanlar = append(tabanlar, d)
		}
	}
	tabanlar = append(tabanlar, "/tmp")
	altlar := []string{
		"",
		"app/com.discordapp.Discord",
		"app/com.discordapp.DiscordCanary",
		"snap.discord",
		"snap.discord-canary",
		".flatpak/dev.vencord.Vesktop/xdg-run",
	}
	goruldu := map[string]bool{}
	var out []string
	for _, t := range tabanlar {
		for _, a := range altlar {
			d := filepath.Join(t, a)
			if !goruldu[d] {
				goruldu[d] = true
				out = append(out, d)
			}
		}
	}
	return out
}

// ipcBaglan, Discord'un unix soketini bulur (bkz. windows sürümündeki not).
func ipcBaglan(ctx context.Context) (net.Conn, error) {
	var (
		d       net.Dialer
		sonHata error
	)
	for _, dizin := range ipcDizinleri(os.Getenv) {
		for n := 0; n < 10; n++ {
			yol := filepath.Join(dizin, fmt.Sprintf("discord-ipc-%d", n))
			if _, err := os.Stat(yol); err != nil {
				continue
			}
			c, err := d.DialContext(ctx, "unix", yol)
			if err == nil {
				return c, nil
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			sonHata = err
		}
	}
	if sonHata != nil {
		return nil, fmt.Errorf("%w (%v)", ErrDiscordYok, sonHata)
	}
	return nil, ErrDiscordYok
}
