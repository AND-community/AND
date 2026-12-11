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

// Destekli, uygulamanın Linux'ta XDG masaüstü uygulaması olarak kurulabildiğini
// bildirir.
func Destekli() bool { return true }

// UygulamaKimligiAyarla, Linux'ta boş işlemdir (.desktop WMClass kullanılır).
func UygulamaKimligiAyarla() {}

// KurulumDizini, Linux'ta AND uygulama klasörüdür ($XDG_DATA_HOME/and).
func KurulumDizini() (string, error) {
	veri, err := linuxVeriDizini()
	if err != nil {
		return "", err
	}
	return filepath.Join(veri, "and"), nil
}

func linuxYapilandirmaDizini() (string, error) {
	if c := os.Getenv("XDG_CONFIG_HOME"); c != "" {
		return c, nil
	}
	ev, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(ev, ".config"), nil
}

func linuxMenuKisayolYolu() (string, error) {
	veri, err := linuxVeriDizini()
	if err != nil {
		return "", err
	}
	return filepath.Join(veri, "applications", "and.desktop"), nil
}

func linuxMasaustuKisayolYolu() (string, error) {
	ev, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(ev, "Desktop", "AND.desktop"), nil
}

func linuxBaslangicDosyaYolu() (string, error) {
	cfg, err := linuxYapilandirmaDizini()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, "autostart", "and.desktop"), nil
}

func linuxSimgeYolu() (string, error) {
	veri, err := linuxVeriDizini()
	if err != nil {
		return "", err
	}
	return filepath.Join(veri, "icons", "hicolor", "256x256", "apps", "and.png"), nil
}

func linuxDosyaVar(yol string) bool {
	if yol == "" {
		return false
	}
	b, err := os.Stat(yol)
	return err == nil && !b.IsDir()
}

func linuxYolEslesir(a, b string) bool {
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

// Durum, AND'ın Linux masaüstü kurulum ve otomatik başlatma durumunu döner.
func Durum() DurumBilgisi {
	d := DurumBilgisi{Destekli: true}
	dizin, err := KurulumDizini()
	if err != nil {
		return d
	}
	d.Dizin = dizin
	hedef := filepath.Join(dizin, "and")
	d.Kurulu = linuxDosyaVar(hedef)
	exe, eerr := os.Executable()
	if eerr == nil && linuxYolEslesir(exe, hedef) {
		d.KuruluYerden = true
	}
	if m, merr := linuxMenuKisayolYolu(); merr == nil {
		d.BaslatMenuKisayolu = linuxDosyaVar(m)
	}
	if ms, mserr := linuxMasaustuKisayolYolu(); mserr == nil {
		d.MasaustuKisayolu = linuxDosyaVar(ms)
	}
	if bs, bserr := linuxBaslangicDosyaYolu(); bserr == nil {
		d.Baslangic = linuxDosyaVar(bs)
	}
	sistemKurulu := linuxDosyaVar("/usr/bin/and") && linuxDosyaVar("/usr/share/applications/and.desktop")
	if sistemKurulu {
		d.Kurulu = true
		d.BaslatMenuKisayolu = true
		if eerr == nil && linuxYolEslesir(exe, "/usr/bin/and") {
			d.KuruluYerden = true
		}
	}
	return d
}

// BaslangicAyarla, ~/.config/autostart/and.desktop dosyasını yazar ya da siler.
func BaslangicAyarla(acik bool) error {
	yol, err := linuxBaslangicDosyaYolu()
	if err != nil {
		return err
	}
	if !acik {
		if err := os.Remove(yol); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	dizin, err := KurulumDizini()
	if err != nil {
		return err
	}
	exe := filepath.Join(dizin, "and")
	if !linuxDosyaVar(exe) {
		mevcut, merr := os.Executable()
		if merr != nil {
			return merr
		}
		exe = mevcut
	}
	if err := os.MkdirAll(filepath.Dir(yol), 0o755); err != nil {
		return err
	}
	icerik := desktopDosyasiMetni(exe, "--arka-plan")
	return dosya.AtomikYaz(yol, []byte(icerik), 0o644)
}

func desktopDosyasiMetni(exe, arg string) string {
	execSatiri := `"` + strings.ReplaceAll(exe, `"`, `\"`) + `"`
	if arg != "" {
		execSatiri += " " + arg
	} else {
		execSatiri += " --masaustu"
	}
	satirlar := []string{
		"[Desktop Entry]",
		"Type=Application",
		"Name=AND",
		"Comment=Peer-to-peer network without a central server",
		"Exec=" + execSatiri,
		"Icon=and",
		"Terminal=false",
		"Categories=Network;Chat;",
		"StartupNotify=true",
		"StartupWMClass=AND",
	}
	if arg == "" {
		satirlar = append(satirlar, "MimeType=application/vnd.and.plugin;x-scheme-handler/and;")
	}
	return strings.Join(satirlar, "\n") + "\n"
}

// MevcutDizindenKur, çalışan AND ikilisini ~/.local/share/and altına kopyalar,
// uygulama menüsü / masaüstü başlatıcısını ve .and + and:// uzantılarını kaydeder.
func MevcutDizindenKur(_ string, sec KurSecenekleri) (tasindi bool, err error) {
	dizin, err := KurulumDizini()
	if err != nil {
		return false, err
	}
	kaynakExe, err := os.Executable()
	if err != nil {
		return false, err
	}
	if gercek, rerr := filepath.EvalSymlinks(kaynakExe); rerr == nil {
		kaynakExe = gercek
	}
	hedefExe := filepath.Join(dizin, "and")
	kaynakDir := filepath.Dir(kaynakExe)

	kAbs, _ := filepath.Abs(kaynakExe)
	hAbs, _ := filepath.Abs(hedefExe)
	if kAbs != hAbs {
		if err := dosyaKopyala(kaynakExe, hedefExe, 0o755); err != nil {
			return false, err
		}
		tasindi = true
		andmod := filepath.Join(kaynakDir, "andmod")
		if linuxDosyaVar(andmod) {
			_ = dosyaKopyala(andmod, filepath.Join(dizin, "andmod"), 0o755)
		}
	}

	if simge := simgeBaytlari(); len(simge) > 0 {
		if simgeYol, serr := linuxSimgeYolu(); serr == nil {
			_ = os.MkdirAll(filepath.Dir(simgeYol), 0o755)
			_ = dosya.AtomikYaz(simgeYol, simge, 0o644)
		}
	}

	menuIcerik := desktopDosyasiMetni(hedefExe, "")
	if menuYol, merr := linuxMenuKisayolYolu(); merr == nil {
		if err := os.MkdirAll(filepath.Dir(menuYol), 0o755); err != nil {
			return tasindi, err
		}
		if err := dosya.AtomikYaz(menuYol, []byte(menuIcerik), 0o644); err != nil {
			return tasindi, err
		}
	}
	if sec.Masaustu {
		if msYol, mserr := linuxMasaustuKisayolYolu(); mserr == nil {
			_ = os.MkdirAll(filepath.Dir(msYol), 0o755)
			_ = dosya.AtomikYaz(msYol, []byte(menuIcerik), 0o755)
		}
	}
	if sec.BaslangicDegistir {
		if err := BaslangicAyarla(sec.Baslangic); err != nil {
			return tasindi, err
		}
	}
	_ = UzantiKaydet(hedefExe)
	if xdg, err := exec.LookPath("xdg-mime"); err == nil {
		_ = exec.Command(xdg, "default", "and.desktop", "x-scheme-handler/and").Run()
	}
	if udd, err := exec.LookPath("update-desktop-database"); err == nil {
		if veri, verr := linuxVeriDizini(); verr == nil {
			_ = exec.Command(udd, filepath.Join(veri, "applications")).Run()
		}
	}
	return tasindi, nil
}

// KurZip, Linux'ta desteklenmez (paket kurulumu .deb veya .tar.gz + MevcutDizindenKur iledir).
func KurZip([]byte, string, KurSecenekleri) error {
	return errors.New("KurZip yalnızca Windows kurucusu içindir")
}

// Baslat, kurulu ~/.local/share/and/and ikilisini başlatır.
func Baslat() error {
	dizin, err := KurulumDizini()
	if err != nil {
		return err
	}
	exe := filepath.Join(dizin, "and")
	if !linuxDosyaVar(exe) {
		return errors.New("kurulu AND bulunamadı")
	}
	cmd := exec.Command(exe, "--masaustu")
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}

// Kaldir, Linux'taki kullanıcı düzeyi AND kurulumunu ve kısayollarını kaldırır.
func Kaldir(veriDizini string, veriSil bool) error {
	for _, fn := range []func() (string, error){
		linuxMenuKisayolYolu,
		linuxMasaustuKisayolYolu,
		linuxBaslangicDosyaYolu,
		linuxSimgeYolu,
	} {
		if yol, err := fn(); err == nil {
			if rerr := os.Remove(yol); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
				return rerr
			}
		}
	}
	_ = UzantiSil()
	if dizin, err := KurulumDizini(); err == nil {
		_ = os.RemoveAll(dizin)
	}
	if veriSil && strings.TrimSpace(veriDizini) != "" {
		_ = os.RemoveAll(veriDizini)
	}
	return nil
}

func EtkilesimliKur(surum string) error {
	tasindi, err := MevcutDizindenKur(surum, KurSecenekleri{Masaustu: true})
	if err != nil {
		return err
	}
	if tasindi {
		return Baslat()
	}
	return nil
}

func EtkilesimliKaldir(veriDizini string) (bool, error) {
	if err := Kaldir(veriDizini, false); err != nil {
		return false, err
	}
	return true, nil
}
