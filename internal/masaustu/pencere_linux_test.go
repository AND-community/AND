//go:build linux && !android

package masaustu

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestLinuxYardimcilar(t *testing.T) {
	if !koyuTemaTercihMi([3]uint8{8, 8, 11}) {
		t.Fatal("koyu zemin için dark theme true olmalı")
	}
	if koyuTemaTercihMi([3]uint8{245, 245, 248}) {
		t.Fatal("açık zemin için dark theme false olmalı")
	}
	yol, args, ok := linuxTarayiciAciciSec(func(name string) (string, error) {
		if name == "gio" {
			return "/usr/bin/gio", nil
		}
		return "", errors.New("yok")
	})
	if !ok || yol != "/usr/bin/gio" || len(args) != 1 || args[0] != "open" {
		t.Fatalf("gio fallback bekleniyordu: ok=%v yol=%q args=%v", ok, yol, args)
	}
}

func TestLinuxWebKitPencereAcKapat(t *testing.T) {
	if os.Getenv("AND_TEST_LINUX_WINDOW") != "1" {
		t.Skip("yalnızca AND_TEST_LINUX_WINDOW=1 ve grafik ekran/xvfb altında çalışır")
	}

	var istendi atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		istendi.Store(true)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><html><body>AND Test</body></html>"))
	}))
	defer srv.Close()

	p, err := webkitPencereAc(srv.URL, t.TempDir(), [3]uint8{8, 8, 11})
	if err != nil {
		t.Fatalf("webkitPencereAc başarısız: %v", err)
	}

	son := time.Now().Add(10 * time.Second)
	for time.Now().Before(son) && !istendi.Load() {
		time.Sleep(100 * time.Millisecond)
	}
	if !istendi.Load() {
		p.kapat()
		t.Fatal("WebKitGTK penceresi verilen yerel URL'yi 10 sn içinde yüklemedi")
	}

	p.oneGetir()
	p.kapat()

	select {
	case <-p.kapandi():
	case <-time.After(5 * time.Second):
		t.Fatal("kapat() sonrası pencere 5 sn içinde kapanmadı")
	}
}
