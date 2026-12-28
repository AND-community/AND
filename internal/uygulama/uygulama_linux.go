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
	"github.com/lucian95511/and/internal/webgiris"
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

func linuxMasaustuDizini() (string, error) {
	ev, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if cfg, cerr := linuxYapilandirmaDizini(); cerr == nil {
		if veri, rerr := os.ReadFile(filepath.Join(cfg, "user-dirs.dirs")); rerr == nil {
			if d := xdgUserDirCoz(string(veri), "XDG_DESKTOP_DIR", ev); d != "" {
				return d, nil
			}
		}
	}
	if xdg, lerr := exec.LookPath("xdg-user-dir"); lerr == nil {
		if cikti, rerr := exec.Command(xdg, "DESKTOP").Output(); rerr == nil {
			if d := strings.TrimSpace(string(cikti)); d != "" && filepath.IsAbs(d) {
				return d, nil
			}
		}
	}
	return filepath.Join(ev, "Desktop"), nil
}

// xdgUserDirCoz, ~/.config/user-dirs.dirs içeriğinden verilen anahtarın
// (ör. XDG_DESKTOP_DIR) yolunu çözer.
func xdgUserDirCoz(icerik, anahtar, ev string) string {
	onek := anahtar + "="
	for _, satir := range strings.Split(icerik, "\n") {
		satir = strings.TrimSpace(satir)
		if satir == "" || strings.HasPrefix(satir, "#") {
			continue
		}
		val, ok := strings.CutPrefix(satir, onek)
		if !ok {
			continue
		}
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"`)
		if val == "" {
			return ""
		}
		switch {
		case val == "$HOME":
			val = ev
		case strings.HasPrefix(val, "$HOME/"):
			val = filepath.Join(ev, strings.TrimPrefix(val, "$HOME/"))
		case strings.HasPrefix(val, "${HOME}/"):
			val = filepath.Join(ev, strings.TrimPrefix(val, "${HOME}/"))
		}
		if filepath.IsAbs(val) {
			return filepath.Clean(val)
		}
	}
	return ""
}

func linuxMasaustuKisayolYolu() (string, error) {
	d, err := linuxMasaustuDizini()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "AND.desktop"), nil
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
	startupNotify := "true"
	if arg != "" {
		execSatiri += " " + arg
		if arg == "--arka-plan" {
			startupNotify = "false"
		}
	} else {
		execSatiri += " --masaustu %u"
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
		"Keywords=p2p;forum;chat;deltax;and;",
		"StartupNotify=" + startupNotify,
		"StartupWMClass=AND",
	}
	if arg == "" {
		satirlar = append(satirlar, "MimeType=application/vnd.and.plugin;x-scheme-handler/and;")
	} else if arg == "--arka-plan" {
		satirlar = append(satirlar, "X-GNOME-Autostart-enabled=true")
	}
	return strings.Join(satirlar, "\n") + "\n"
}

// sistemMenuDosyasi, .deb paketinin yazdığı menü kaydıdır (testler değiştirir).
var sistemMenuDosyasi = "/usr/share/applications/and.desktop"

// MenuKisayoluKaydet, AND'ı uygulama menüsüne ekler: arşivden ya da kaynaktan
// çalıştıranlar da "and --kur" demeden AND'ı menüden açabilsin. Dosya
// kopyalamaz, kısayol verilen exe'yi gösterir. Paketle kurulmuş AND'a ve
// çalışan bir programı gösteren mevcut kısayola (kullanıcı düzenlemiş olabilir)
// dokunmaz; gösterdiği program silinmiş ya da taşınmışsa kısayolu yeniler.
func MenuKisayoluKaydet(exe string) error {
	if strings.TrimSpace(exe) == "" || linuxDosyaVar(sistemMenuDosyasi) {
		return nil
	}
	menuYol, err := linuxMenuKisayolYolu()
	if err != nil {
		return err
	}
	mevcut, err := os.ReadFile(menuYol)
	if err == nil {
		if hedef := desktopExecYolu(string(mevcut)); hedef == "" || linuxDosyaVar(hedef) {
			return nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if simge := simgeBaytlari(); len(simge) > 0 {
		if simgeYol, serr := linuxSimgeYolu(); serr == nil && !linuxDosyaVar(simgeYol) {
			_ = os.MkdirAll(filepath.Dir(simgeYol), 0o755)
			_ = dosya.AtomikYaz(simgeYol, simge, 0o644)
		}
	}
	if err := os.MkdirAll(filepath.Dir(menuYol), 0o755); err != nil {
		return err
	}
	if err := dosya.AtomikYaz(menuYol, []byte(desktopDosyasiMetni(exe, "")), 0o644); err != nil {
		return err
	}
	if udd, lerr := exec.LookPath("update-desktop-database"); lerr == nil {
		_ = exec.Command(udd, filepath.Dir(menuYol)).Run()
	}
	return nil
}

// desktopExecYolu, desktopDosyasiMetni'nin yazdığı biçimdeki (tırnaklı mutlak
// yol) Exec satırından programın yolunu okur; başka biçimde "" döner.
func desktopExecYolu(icerik string) string {
	for _, satir := range strings.Split(icerik, "\n") {
		val, ok := strings.CutPrefix(strings.TrimSpace(satir), `Exec="`)
		if !ok {
			continue
		}
		son := strings.LastIndex(val, `"`)
		if son < 0 {
			return ""
		}
		if yol := strings.ReplaceAll(val[:son], `\"`, `"`); filepath.IsAbs(yol) {
			return yol
		}
		return ""
	}
	return ""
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
		eskiEklentiler := filepath.Join(kaynakDir, "Eklentiler")
		if fi, serr := os.Stat(eskiEklentiler); serr == nil && fi.IsDir() {
			_ = eklentileriKopyala(eskiEklentiler, filepath.Join(dizin, "Eklentiler"))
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
	} else if bs, bserr := linuxBaslangicDosyaYolu(); bserr == nil && linuxDosyaVar(bs) {
		_ = BaslangicAyarla(true)
	}
	_ = UzantiKaydet(hedefExe)
	if xdg, err := exec.LookPath("xdg-mime"); err == nil {
		_ = exec.Command(xdg, "default", "and.desktop", "x-scheme-handler/and").Run()
	}
	if veri, verr := linuxVeriDizini(); verr == nil {
		if udd, err := exec.LookPath("update-desktop-database"); err == nil {
			_ = exec.Command(udd, filepath.Join(veri, "applications")).Run()
		}
		if guc, err := exec.LookPath("gtk-update-icon-cache"); err == nil {
			_ = exec.Command(guc, "-q", "-t", "-f", filepath.Join(veri, "icons", "hicolor")).Run()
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
	_ = webgiris.SemaSil()
	if dizin, err := KurulumDizini(); err == nil {
		_ = os.RemoveAll(dizin)
	}
	if veri, verr := linuxVeriDizini(); verr == nil {
		if udd, err := exec.LookPath("update-desktop-database"); err == nil {
			_ = exec.Command(udd, filepath.Join(veri, "applications")).Run()
		}
		if guc, err := exec.LookPath("gtk-update-icon-cache"); err == nil {
			_ = exec.Command(guc, "-q", "-t", "-f", filepath.Join(veri, "icons", "hicolor")).Run()
		}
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
