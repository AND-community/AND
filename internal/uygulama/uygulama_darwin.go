//go:build darwin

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

const launchAgentAd = "org.andcommunity.and.plist"

// Destekli, uygulamanın macOS'ta ~/Applications/AND.app olarak kurulabildiğini
// bildirir.
func Destekli() bool { return true }

// UygulamaKimligiAyarla, macOS'ta Info.plist CFBundleIdentifier kullanılır.
func UygulamaKimligiAyarla() {}

// KurulumDizini, macOS'ta AND.app paketinin yoludur (~/Applications/AND.app).
func KurulumDizini() (string, error) {
	ev, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(ev, "Applications", "AND.app"), nil
}

func launchAgentYolu() (string, error) {
	ev, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(ev, "Library", "LaunchAgents", launchAgentAd), nil
}

func darwinDosyaVar(yol string) bool {
	if yol == "" {
		return false
	}
	b, err := os.Stat(yol)
	return err == nil && !b.IsDir()
}

// Durum, AND'ın macOS .app ve LaunchAgent durumunu döner.
func Durum() DurumBilgisi {
	d := DurumBilgisi{Destekli: true}
	appDir, err := KurulumDizini()
	if err != nil {
		return d
	}
	d.Dizin = appDir
	hedef := filepath.Join(appDir, "Contents", "MacOS", "and")
	d.Kurulu = darwinDosyaVar(hedef)
	d.BaslatMenuKisayolu = d.Kurulu
	if exe, eerr := os.Executable(); eerr == nil {
		if eAbs, a1 := filepath.Abs(exe); a1 == nil {
			if hAbs, a2 := filepath.Abs(hedef); a2 == nil {
				d.KuruluYerden = eAbs == hAbs
			}
		}
	}
	if la, err := launchAgentYolu(); err == nil {
		d.Baslangic = darwinDosyaVar(la)
	}
	return d
}

// BaslangicAyarla, ~/Library/LaunchAgents/org.andcommunity.and.plist yazar ya da siler.
func BaslangicAyarla(acik bool) error {
	yol, err := launchAgentYolu()
	if err != nil {
		return err
	}
	if !acik {
		if err := os.Remove(yol); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	appDir, err := KurulumDizini()
	if err != nil {
		return err
	}
	exe := filepath.Join(appDir, "Contents", "MacOS", "and")
	if !darwinDosyaVar(exe) {
		mevcut, merr := os.Executable()
		if merr != nil {
			return merr
		}
		exe = mevcut
	}
	if err := os.MkdirAll(filepath.Dir(yol), 0o755); err != nil {
		return err
	}
	plist := strings.Join([]string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">`,
		`<plist version="1.0"><dict>`,
		`  <key>Label</key><string>org.andcommunity.and</string>`,
		`  <key>ProgramArguments</key><array><string>` + xmlKacis(exe) + `</string><string>--arka-plan</string></array>`,
		`  <key>RunAtLoad</key><true/>`,
		`</dict></plist>`,
		"",
	}, "\n")
	return dosya.AtomikYaz(yol, []byte(plist), 0o644)
}

func xmlKacis(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func infoPlistMetni(surum string) string {
	v := strings.TrimPrefix(strings.TrimSpace(surum), "v")
	if v == "" {
		v = "1.0.0"
	}
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>AND</string>
  <key>CFBundleDisplayName</key><string>AND</string>
  <key>CFBundleIdentifier</key><string>org.andcommunity.and</string>
  <key>CFBundleVersion</key><string>` + xmlKacis(v) + `</string>
  <key>CFBundleShortVersionString</key><string>` + xmlKacis(v) + `</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleExecutable</key><string>and</string>
  <key>LSMinimumSystemVersion</key><string>12.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>CFBundleDocumentTypes</key>
  <array>
    <dict>
      <key>CFBundleTypeName</key><string>AND Eklenti Paketi</string>
      <key>CFBundleTypeRole</key><string>Editor</string>
      <key>LSItemContentTypes</key><array><string>org.andcommunity.plugin</string></array>
    </dict>
  </array>
  <key>UTExportedTypeDeclarations</key>
  <array>
    <dict>
      <key>UTTypeIdentifier</key><string>org.andcommunity.plugin</string>
      <key>UTTypeDescription</key><string>AND Eklenti Paketi</string>
      <key>UTTypeConformsTo</key><array><string>public.zip-archive</string></array>
      <key>UTTypeTagSpecification</key>
      <dict>
        <key>public.filename-extension</key><array><string>and</string></array>
        <key>public.mime-type</key><array><string>application/vnd.and.plugin</string></array>
      </dict>
    </dict>
  </array>
  <key>CFBundleURLTypes</key>
  <array>
    <dict>
      <key>CFBundleURLName</key><string>AND Web Login</string>
      <key>CFBundleURLSchemes</key><array><string>and</string></array>
    </dict>
  </array>
</dict>
</plist>
`
}

// MevcutDizindenKur, ~/Applications/AND.app paketini kurar ve .and + and://
// ilişkilerini kaydeder.
func MevcutDizindenKur(surum string, sec KurSecenekleri) (tasindi bool, err error) {
	appDir, err := KurulumDizini()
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
	macosDir := filepath.Join(appDir, "Contents", "MacOS")
	hedefExe := filepath.Join(macosDir, "and")
	kAbs, _ := filepath.Abs(kaynakExe)
	hAbs, _ := filepath.Abs(hedefExe)
	if kAbs != hAbs {
		if err := dosyaKopyala(kaynakExe, hedefExe, 0o755); err != nil {
			return false, err
		}
		tasindi = true
		andmod := filepath.Join(filepath.Dir(kaynakExe), "andmod")
		if darwinDosyaVar(andmod) {
			_ = dosyaKopyala(andmod, filepath.Join(macosDir, "andmod"), 0o755)
		}
	}
	if err := os.MkdirAll(filepath.Join(appDir, "Contents", "Resources"), 0o755); err != nil {
		return tasindi, err
	}
	if err := dosya.AtomikYaz(filepath.Join(appDir, "Contents", "Info.plist"), []byte(infoPlistMetni(surum)), 0o644); err != nil {
		return tasindi, err
	}
	if simge := simgeBaytlari(); len(simge) > 0 {
		_ = dosya.AtomikYaz(filepath.Join(appDir, "Contents", "Resources", "and.png"), simge, 0o644)
	}
	if sec.BaslangicDegistir {
		if err := BaslangicAyarla(sec.Baslangic); err != nil {
			return tasindi, err
		}
	}
	_ = UzantiKaydet(hedefExe)
	return tasindi, nil
}

func KurZip([]byte, string, KurSecenekleri) error {
	return errors.New("KurZip yalnızca Windows kurucusu içindir")
}

func Baslat() error {
	appDir, err := KurulumDizini()
	if err != nil {
		return err
	}
	if !darwinDosyaVar(filepath.Join(appDir, "Contents", "MacOS", "and")) {
		return errors.New("kurulu AND.app bulunamadı")
	}
	return exec.Command("open", "-a", appDir).Start()
}

func Kaldir(veriDizini string, veriSil bool) error {
	if la, err := launchAgentYolu(); err == nil {
		if rerr := os.Remove(la); rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
			return rerr
		}
	}
	_ = UzantiSil()
	if appDir, err := KurulumDizini(); err == nil {
		_ = os.RemoveAll(appDir)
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
