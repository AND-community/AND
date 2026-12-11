//go:build linux && !android

package updater

import (
	"os"
	"path/filepath"
	"syscall"
)

func linuxKatmanDizini() (string, error) {
	if veri := os.Getenv("XDG_DATA_HOME"); veri != "" {
		return filepath.Join(veri, "and"), nil
	}
	ev, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(ev, ".local", "share", "and"), nil
}

func katmanExeYolu() (string, error) {
	dizin, err := linuxKatmanDizini()
	if err != nil {
		return "", err
	}
	return filepath.Join(dizin, "and"), nil
}

func katmanSurumYolu() (string, error) {
	dizin, err := linuxKatmanDizini()
	if err != nil {
		return "", err
	}
	return filepath.Join(dizin, ".surum"), nil
}

func dizinYazilabilirMi(dizin string) bool {
	f, err := os.CreateTemp(dizin, ".and-yaz-*")
	if err != nil {
		return false
	}
	ad := f.Name()
	_ = f.Close()
	_ = os.Remove(ad)
	return true
}

func guncellemeHedefYolu(exe string) (string, bool, error) {
	if dizinYazilabilirMi(filepath.Dir(exe)) {
		return exe, false, nil
	}
	hedef, err := katmanExeYolu()
	if err != nil {
		return "", false, err
	}
	if err := os.MkdirAll(filepath.Dir(hedef), 0o755); err != nil {
		return "", false, err
	}
	return hedef, true, nil
}

func katmanSurumuKaydet(hedef, surum string, katman bool) {
	if katman {
		_ = katmanSurumuYaz(filepath.Join(filepath.Dir(hedef), ".surum"), surum)
		return
	}
	if ke, err := katmanExeYolu(); err == nil && katmanYoluEslesir(hedef, ke) {
		_ = katmanSurumuYaz(filepath.Join(filepath.Dir(hedef), ".surum"), surum)
	}
}

// KullaniciKatmaninaGec, salt-okunur sistem kurulumundan (ör. .deb) açıldığında
// kullanıcı dizininde (~/.local/share/and/and) daha yeni bir güncellenmiş ikili
// varsa süreci ona devreder.
func KullaniciKatmaninaGec() {
	if os.Getenv("AND_KATMAN_ATLA") == "1" || UpdateSigningKeyHex == "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	katmanExe, err := katmanExeYolu()
	if err != nil {
		return
	}
	surumYol, err := katmanSurumYolu()
	if err != nil {
		return
	}
	hedef, gec := katmanGecisKarari(exe, Version, katmanExe, surumYol, func(fi os.FileInfo) bool {
		return fi.Mode()&0o111 != 0
	})
	if !gec {
		return
	}
	env := append(os.Environ(), "AND_KATMAN_ATLA=1")
	args := append([]string{hedef}, os.Args[1:]...)
	_ = syscall.Exec(hedef, args, env)
}

func katmanEskiyiTemizle() {
	ke, err := katmanExeYolu()
	if err != nil || ke == "" {
		return
	}
	_ = os.Remove(ke + ".old")
	_ = os.Remove(ke + ".new")
}
