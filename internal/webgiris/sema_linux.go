//go:build linux

package webgiris

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lucian95511/and/internal/dosya"
)

func masaustuDosyasi() (string, error) {
	veri := os.Getenv("XDG_DATA_HOME")
	if veri == "" {
		ev, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		veri = filepath.Join(ev, ".local", "share")
	}
	return filepath.Join(veri, "applications", semaAdi+"-giris.desktop"), nil
}

// SemaKaydet, and:// bağlantılarını bu AND'a yönlendirir (freedesktop
// .desktop dosyası ve xdg-mime varsayılanı).
func SemaKaydet(exe string) error {
	yol, err := masaustuDosyasi()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(yol), 0o755); err != nil {
		return err
	}
	icerik := strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=AND",
		`Exec="` + strings.ReplaceAll(exe, `"`, `\"`) + `" --giris %u`,
		"NoDisplay=true",
		"MimeType=x-scheme-handler/" + semaAdi + ";",
		"",
	}, "\n")
	if err := dosya.AtomikYaz(yol, []byte(icerik), 0o644); err != nil {
		return err
	}
	if xdg, err := exec.LookPath("xdg-mime"); err == nil {
		_ = exec.Command(xdg, "default", filepath.Base(yol), "x-scheme-handler/"+semaAdi).Run()
	}
	return nil
}

// SemaSil, SemaKaydet'in yazdığı .desktop dosyasını siler.
func SemaSil() error {
	yol, err := masaustuDosyasi()
	if err != nil {
		return err
	}
	if err := os.Remove(yol); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
