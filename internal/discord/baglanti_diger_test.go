//go:build !windows

package discord

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIpcDizinleri(t *testing.T) {
	ortam := map[string]string{"XDG_RUNTIME_DIR": "/run/user/1000", "TMPDIR": "/tmp"}
	d := ipcDizinleri(func(k string) string { return ortam[k] })
	if len(d) == 0 || d[0] != "/run/user/1000" {
		t.Fatalf("XDG_RUNTIME_DIR önce denenmeli: %v", d)
	}
	goruldu := map[string]bool{}
	for _, x := range d {
		if goruldu[x] {
			t.Fatalf("%s iki kez denenecek", x)
		}
		goruldu[x] = true
	}
}

// TestBaglanUnixSoketi, Baglan'ı gerçek bir unix soketindeki sahte Discord'la
// uçtan uca dener: soket bulunur, el sıkışılır, kart gider.
func TestBaglanUnixSoketi(t *testing.T) {
	dizin, err := os.MkdirTemp("", "dc")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dizin)
	yol := filepath.Join(dizin, "discord-ipc-0")
	if len(yol) > 100 {
		t.Skip("unix soket yolu bu sistemde fazla uzun")
	}
	t.Setenv("XDG_RUNTIME_DIR", dizin)

	ctx, iptal := context.WithTimeout(context.Background(), 5*time.Second)
	defer iptal()
	if _, err := Baglan(ctx, testKimlik); !errors.Is(err, ErrDiscordYok) {
		t.Fatalf("soket yokken ErrDiscordYok beklenirdi: %v", err)
	}

	ln, err := net.Listen("unix", yol)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		s := &sahteDiscord{t: t, conn: c}
		s.hazir()
		_, m := s.oku()
		s.yaz(opCerceve, map[string]any{"cmd": "SET_ACTIVITY", "nonce": m["nonce"]})
	}()

	i, err := Baglan(ctx, testKimlik)
	if err != nil {
		t.Fatalf("Baglan: %v", err)
	}
	defer i.Kapat()
	if err := i.Ayarla(ctx, &Etkinlik{Ayrinti: "AND"}); err != nil {
		t.Fatalf("Ayarla: %v", err)
	}
}
