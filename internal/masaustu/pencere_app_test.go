//go:build (linux && !android) || darwin

package masaustu

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type sahteDosyaBilgi struct{ dir bool }

func (s sahteDosyaBilgi) Name() string       { return "browser" }
func (s sahteDosyaBilgi) Size() int64        { return 0 }
func (s sahteDosyaBilgi) Mode() os.FileMode  { return 0o755 }
func (s sahteDosyaBilgi) ModTime() time.Time { return time.Time{} }
func (s sahteDosyaBilgi) IsDir() bool        { return s.dir }
func (s sahteDosyaBilgi) Sys() any           { return nil }

func TestTarayiciUygulamaKomutu_Linux(t *testing.T) {
	yol, args, ok := tarayiciUygulamaKomutu(
		"linux",
		"http://127.0.0.1:4242/ac?kod=abc",
		"/tmp/and-veri",
		func(name string) (string, error) {
			if name == "chromium" {
				return "/usr/bin/chromium", nil
			}
			return "", errors.New("yok")
		},
		func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
	)
	if !ok {
		t.Fatal("chromium bulunamadı")
	}
	if yol != "/usr/bin/chromium" {
		t.Fatalf("yol = %q, beklenen /usr/bin/chromium", yol)
	}
	if !slices.Contains(args, "--app=http://127.0.0.1:4242/ac?kod=abc") {
		t.Fatalf("--app argümanı eksik: %v", args)
	}
	if !slices.Contains(args, "--user-data-dir="+filepath.Join("/tmp/and-veri", "tarayici")) {
		t.Fatalf("izole profil argümanı eksik: %v", args)
	}
	if !slices.Contains(args, "--class=AND") {
		t.Fatalf("--class=AND argümanı eksik: %v", args)
	}
}

func TestTarayiciUygulamaKomutu_Darwin(t *testing.T) {
	hedef := "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"
	yol, args, ok := tarayiciUygulamaKomutu(
		"darwin",
		"http://127.0.0.1:4242/ac?kod=xyz",
		"/tmp/and-mac",
		func(string) (string, error) { return "", errors.New("kullanılmaz") },
		func(p string) (os.FileInfo, error) {
			if p == hedef {
				return sahteDosyaBilgi{}, nil
			}
			return nil, os.ErrNotExist
		},
	)
	if !ok || yol != hedef {
		t.Fatalf("ok=%v yol=%q, beklenen %q", ok, yol, hedef)
	}
	if !slices.Contains(args, "--app=http://127.0.0.1:4242/ac?kod=xyz") {
		t.Fatalf("--app argümanı eksik: %v", args)
	}
}

func TestTarayiciUygulamaKomutu_Yok(t *testing.T) {
	_, _, ok := tarayiciUygulamaKomutu(
		"linux",
		"http://127.0.0.1:4242",
		"/tmp/yok",
		func(string) (string, error) { return "", errors.New("yok") },
		func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
	)
	if ok {
		t.Fatal("tarayıcı yokken ok=false olmalıydı")
	}
}
