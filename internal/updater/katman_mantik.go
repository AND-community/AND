package updater

import (
	"os"
	"path/filepath"
	"strings"
)

func katmanYoluEslesir(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	duzelt := func(p string) string {
		if g, err := filepath.EvalSymlinks(p); err == nil {
			p = g
		}
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		return filepath.Clean(p)
	}
	return duzelt(a) == duzelt(b)
}

func katmanSurumuOku(surumDosyasi string) string {
	b, err := os.ReadFile(surumDosyasi)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func katmanSurumuYaz(surumDosyasi, surum string) error {
	dizin := filepath.Dir(surumDosyasi)
	if err := os.MkdirAll(dizin, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dizin, ".surum-*")
	if err != nil {
		return err
	}
	tmpYol := tmp.Name()
	veri := []byte(strings.TrimSpace(surum) + "\n")
	if _, err := tmp.Write(veri); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpYol)
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpYol)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpYol)
		return err
	}
	if err := os.Rename(tmpYol, surumDosyasi); err != nil {
		_ = os.Remove(tmpYol)
		return err
	}
	return nil
}

func katmanGecisKarari(mevcutExe, mevcutSurum, katmanExe, katmanSurumDosyasi string, calistirilabilir func(os.FileInfo) bool) (string, bool) {
	if katmanExe == "" || katmanYoluEslesir(mevcutExe, katmanExe) {
		return "", false
	}
	katmanSurumu := katmanSurumuOku(katmanSurumDosyasi)
	if katmanSurumu == "" {
		return "", false
	}
	info, err := os.Stat(katmanExe)
	if err != nil || info.IsDir() {
		return "", false
	}
	if calistirilabilir != nil && !calistirilabilir(info) {
		return "", false
	}
	if isNewer(katmanSurumu, mevcutSurum) {
		return katmanExe, true
	}
	_ = os.Remove(katmanSurumDosyasi)
	return "", false
}
