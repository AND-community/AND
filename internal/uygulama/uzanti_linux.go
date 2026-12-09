//go:build linux

package uygulama

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lucian95511/and/internal/dosya"
)

func linuxVeriDizini() (string, error) {
	veri := os.Getenv("XDG_DATA_HOME")
	if veri == "" {
		ev, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		veri = filepath.Join(ev, ".local", "share")
	}
	return veri, nil
}

// UzantiKaydet, Linux masaüstü ortamları için .and MIME türünü ve .desktop
// başlatıcısını kullanıcının XDG veri dizinine kaydeder.
func UzantiKaydet(exe string) error {
	if strings.TrimSpace(exe) == "" {
		return nil
	}
	veri, err := linuxVeriDizini()
	if err != nil {
		return err
	}
	mimeDosyasi := filepath.Join(veri, "mime", "packages", "and-eklenti.xml")
	if err := os.MkdirAll(filepath.Dir(mimeDosyasi), 0o755); err != nil {
		return err
	}
	mimeXML := `<?xml version="1.0" encoding="UTF-8"?>
<mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
  <mime-type type="application/vnd.and.plugin">
    <comment>AND Eklenti Paketi</comment>
    <sub-class-of type="application/zip"/>
    <glob pattern="*.and"/>
  </mime-type>
</mime-info>
`
	if err := dosya.AtomikYaz(mimeDosyasi, []byte(mimeXML), 0o644); err != nil {
		return err
	}

	desktopDosyasi := filepath.Join(veri, "applications", "and-eklenti.desktop")
	if err := os.MkdirAll(filepath.Dir(desktopDosyasi), 0o755); err != nil {
		return err
	}
	icerik := strings.Join([]string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=AND",
		`Exec="` + strings.ReplaceAll(exe, `"`, `\"`) + `" --eklenti-ac %f`,
		"NoDisplay=true",
		"MimeType=application/vnd.and.plugin;",
		"",
	}, "\n")
	if err := dosya.AtomikYaz(desktopDosyasi, []byte(icerik), 0o644); err != nil {
		return err
	}
	if umd, err := exec.LookPath("update-mime-database"); err == nil {
		_ = exec.Command(umd, filepath.Join(veri, "mime")).Run()
	}
	if xdg, err := exec.LookPath("xdg-mime"); err == nil {
		_ = exec.Command(xdg, "default", filepath.Base(desktopDosyasi), "application/vnd.and.plugin").Run()
	}
	return nil
}

// UzantiSil, Linux'ta UzantiKaydet tarafından yazılan dosyaları siler.
func UzantiSil() error {
	veri, err := linuxVeriDizini()
	if err != nil {
		return err
	}
	for _, yol := range []string{
		filepath.Join(veri, "applications", "and-eklenti.desktop"),
		filepath.Join(veri, "mime", "packages", "and-eklenti.xml"),
	} {
		if err := os.Remove(yol); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if umd, err := exec.LookPath("update-mime-database"); err == nil {
		_ = exec.Command(umd, filepath.Join(veri, "mime")).Run()
	}
	return nil
}
