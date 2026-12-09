//go:build windows

package uygulama

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/webgiris"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	uninstallRegYolu = `Software\Microsoft\Windows\CurrentVersion\Uninstall\AND`
	baslangicRegYolu = `Software\Microsoft\Windows\CurrentVersion\Run`
	baslangicAd      = "AND"
	pencereSinifAdi  = "ANDMasaustu"
)

var (
	ole32                                    = windows.NewLazySystemDLL("ole32.dll")
	shell32App                               = windows.NewLazySystemDLL("shell32.dll")
	user32App                                = windows.NewLazySystemDLL("user32.dll")
	pCoCreateInstance                        = ole32.NewProc("CoCreateInstance")
	pSetCurrentProcessExplicitAppUserModelID = shell32App.NewProc("SetCurrentProcessExplicitAppUserModelID")
	pSHChangeNotify                          = shell32App.NewProc("SHChangeNotify")
	pFindWindowW                             = user32App.NewProc("FindWindowW")
	pPostMessageW                            = user32App.NewProc("PostMessageW")
	pMessageBoxW                             = user32App.NewProc("MessageBoxW")
)

// Destekli, uygulamanın Windows'a masaüstü uygulaması olarak kurulabildiğini
// bildirir.
func Destekli() bool { return true }

// UygulamaKimligiAyarla, Windows görev çubuğu ve bildirimlerinin pencereyi
// AND kısayollarıyla doğru eşlemesi için AppUserModelID atar.
func UygulamaKimligiAyarla() {
	if pSetCurrentProcessExplicitAppUserModelID.Find() != nil {
		return
	}
	id, err := windows.UTF16PtrFromString(AppUserModelID)
	if err != nil {
		return
	}
	pSetCurrentProcessExplicitAppUserModelID.Call(uintptr(unsafe.Pointer(id)))
}

// KurulumDizini, AND masaüstü uygulamasının yönetici izni gerektirmeden
// kurulduğu kullanıcı yerel program klasörüdür (%LocalAppData%\Programs\AND).
func KurulumDizini() (string, error) {
	base, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil || base == "" {
		base = os.Getenv("LocalAppData")
	}
	if base == "" {
		if u, uerr := os.UserConfigDir(); uerr == nil {
			base = filepath.Join(filepath.Dir(u), "Local")
		}
	}
	if base == "" {
		return "", errors.New(dil.T("Yerel uygulama klasörü bulunamadı."))
	}
	return filepath.Join(base, "Programs", "AND"), nil
}

func baslatMenuKisayolYolu() (string, error) {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0)
	if err != nil || dir == "" {
		if appData := os.Getenv("AppData"); appData != "" {
			dir = filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs")
		}
	}
	if dir == "" {
		return "", errors.New("Başlat menüsü klasörü bulunamadı")
	}
	return filepath.Join(dir, "AND.lnk"), nil
}

func masaustuKisayolYolu() (string, error) {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0)
	if err != nil || dir == "" {
		if home, herr := os.UserHomeDir(); herr == nil {
			dir = filepath.Join(home, "Desktop")
		}
	}
	if dir == "" {
		return "", errors.New("Masaüstü klasörü bulunamadı")
	}
	return filepath.Join(dir, "AND.lnk"), nil
}

func dosyaVar(yol string) bool {
	if yol == "" {
		return false
	}
	b, err := os.Stat(yol)
	return err == nil && !b.IsDir()
}

func baslangicVarMi() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, baslangicRegYolu, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(baslangicAd)
	return err == nil && strings.TrimSpace(v) != ""
}

// Durum, AND'ın Windows masaüstü uygulaması olarak kurulum ve kısayol
// durumunu döner.
func Durum() DurumBilgisi {
	d := DurumBilgisi{Destekli: true, Baslangic: baslangicVarMi()}
	dizin, err := KurulumDizini()
	if err != nil {
		return d
	}
	d.Dizin = dizin
	if exe, eerr := os.Executable(); eerr == nil {
		exeAbs, _ := filepath.Abs(exe)
		dizinAbs, _ := filepath.Abs(dizin)
		d.KuruluYerden = strings.EqualFold(filepath.Clean(filepath.Dir(exeAbs)), filepath.Clean(dizinAbs))
	}
	baslatYol, _ := baslatMenuKisayolYolu()
	masaustuYol, _ := masaustuKisayolYolu()
	d.BaslatMenuKisayolu = dosyaVar(baslatYol)
	d.MasaustuKisayolu = dosyaVar(masaustuYol)
	d.Kurulu = dosyaVar(filepath.Join(dizin, "and.exe")) && d.BaslatMenuKisayolu
	return d
}

// BaslangicAyarla, Windows oturumu açıldığında AND'ın otomatik başlatılmasını
// açar ya da kapatır (HKCU\Software\Microsoft\Windows\CurrentVersion\Run).
func BaslangicAyarla(acik bool) error {
	if !acik {
		k, err := registry.OpenKey(registry.CURRENT_USER, baslangicRegYolu, registry.SET_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer k.Close()
		if err := k.DeleteValue(baslangicAd); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	hedef, arg := calistirmaHedefi()
	komut := `"` + hedef + `"`
	if arg != "" {
		komut += " " + arg
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, baslangicRegYolu, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(baslangicAd, komut)
}

func calistirmaHedefi() (exe string, arg string) {
	if dizin, err := KurulumDizini(); err == nil {
		if m := filepath.Join(dizin, "and-masaustu.exe"); dosyaVar(m) {
			return m, ""
		}
		if a := filepath.Join(dizin, "and.exe"); dosyaVar(a) {
			return a, "--masaustu"
		}
	}
	if cur, err := os.Executable(); err == nil {
		yan := filepath.Join(filepath.Dir(cur), "and-masaustu.exe")
		if dosyaVar(yan) {
			return yan, ""
		}
		return cur, "--masaustu"
	}
	return "", ""
}

// KurZip, gömülü bir kurulum arşivinden AND masaüstü uygulamasını kurar.
func KurZip(zipVerisi []byte, surum string, sec KurSecenekleri) error {
	zr, err := zip.NewReader(bytes.NewReader(zipVerisi), int64(len(zipVerisi)))
	if err != nil {
		return fmt.Errorf("kurulum paketi okunamadı: %w", err)
	}
	izinli := map[string]bool{
		"and.exe":                 true,
		"and-masaustu.exe":        true,
		"andmod.exe":              true,
		"LICENSE.txt":             true,
		"THIRD_PARTY_NOTICES.txt": true,
	}
	dosyalar := make(map[string][]byte, len(izinli))
	for _, f := range zr.File {
		ad := filepath.Base(f.Name)
		if !izinli[ad] {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		veri, rerr := io.ReadAll(rc)
		_ = rc.Close()
		if rerr != nil {
			return rerr
		}
		dosyalar[ad] = veri
	}
	if len(dosyalar["and.exe"]) == 0 {
		return errors.New(dil.T("Kurulum paketi geçersiz: and.exe eksik."))
	}
	return kurDosyalar(dosyalar, surum, sec, "", true)
}

// MevcutDizindenKur, çalışmakta olan AND ikili dosyalarını standart uygulama
// klasörüne (%LocalAppData%\Programs\AND) kurar, kısayolları ve sistem kaydını
// oluşturur. Dönen bool, uygulamanın başka bir klasörden taşınıp yeniden
// başlatılması gerektiğini bildirir.
func MevcutDizindenKur(surum string, sec KurSecenekleri) (tasindi bool, err error) {
	curExe, err := os.Executable()
	if err != nil {
		return false, err
	}
	dizin, err := KurulumDizini()
	if err != nil {
		return false, err
	}
	curDir := filepath.Clean(filepath.Dir(curExe))
	hedefDir := filepath.Clean(dizin)
	tasindi = !strings.EqualFold(curDir, hedefDir)

	dosyalar := map[string][]byte{}
	if veri, rerr := os.ReadFile(curExe); rerr == nil {
		dosyalar["and.exe"] = veri
	} else {
		return false, rerr
	}
	for _, ad := range []string{"and-masaustu.exe", "andmod.exe", "LICENSE.txt", "THIRD_PARTY_NOTICES.txt"} {
		if veri, rerr := os.ReadFile(filepath.Join(curDir, ad)); rerr == nil {
			dosyalar[ad] = veri
		}
	}
	eskiEklentiler := ""
	if tasindi {
		aday := filepath.Join(curDir, "Eklentiler")
		if b, serr := os.Stat(aday); serr == nil && b.IsDir() {
			eskiEklentiler = aday
		}
	}
	if err := kurDosyalar(dosyalar, surum, sec, eskiEklentiler, false); err != nil {
		return false, err
	}
	return tasindi, nil
}

func acikPencereyiKapat() {
	sinif, _ := windows.UTF16PtrFromString(pencereSinifAdi)
	const wmClose = 0x0010
	for range 20 {
		h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(sinif)), 0)
		if h == 0 {
			return
		}
		pPostMessageW.Call(h, wmClose, 0, 0)
		time.Sleep(150 * time.Millisecond)
	}
}

func kurDosyalar(dosyalar map[string][]byte, surum string, sec KurSecenekleri, eskiEklentiler string, pencereKapat bool) error {
	dizin, err := KurulumDizini()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dizin, 0o755); err != nil {
		return err
	}

	// Başka bir kopya çalışıyorsa dosyaların kilidini açmak için pencereyi kapat.
	if pencereKapat {
		acikPencereyiKapat()
	}

	var toplamBayt int64
	for ad, veri := range dosyalar {
		toplamBayt += int64(len(veri))
		hedef := filepath.Join(dizin, ad)
		perm := os.FileMode(0o644)
		if strings.HasSuffix(strings.ToLower(ad), ".exe") {
			perm = 0o755
		}
		if err := atomikDosyaYaz(hedef, veri, perm); err != nil {
			return fmt.Errorf("%s yazılamadı: %w", ad, err)
		}
	}

	// Kullanıcı önceki taşınabilir klasörde resmi eklenti kurduysa onları da taşı.
	if eskiEklentiler != "" {
		_ = eklentileriKopyala(eskiEklentiler, filepath.Join(dizin, "Eklentiler"))
	}

	andExe := filepath.Join(dizin, "and.exe")
	masaustuExe := filepath.Join(dizin, "and-masaustu.exe")
	kisayolHedef, kisayolArg := masaustuExe, ""
	if !dosyaVar(masaustuExe) {
		kisayolHedef, kisayolArg = andExe, "--masaustu"
	}

	if baslatYol, berr := baslatMenuKisayolYolu(); berr == nil {
		if err := kisayolOlustur(baslatYol, kisayolHedef, kisayolArg, dizin, andExe); err != nil {
			return fmt.Errorf("Başlat menüsü kısayolu oluşturulamadı: %w", err)
		}
	}
	if masaustuYol, merr := masaustuKisayolYolu(); merr == nil {
		if sec.Masaustu {
			if err := kisayolOlustur(masaustuYol, kisayolHedef, kisayolArg, dizin, andExe); err != nil {
				return fmt.Errorf("Masaüstü kısayolu oluşturulamadı: %w", err)
			}
		}
	}
	if sec.BaslangicDegistir {
		if err := BaslangicAyarla(sec.Baslangic); err != nil {
			return err
		}
	} else if baslangicVarMi() {
		_ = BaslangicAyarla(true) // eski konumu yenisiyle güncelle
	}

	_ = kaldirmaKaydiYaz(dizin, andExe, surum, int(toplamBayt/1024))
	_ = webgiris.SemaKaydet(andExe)
	_ = UzantiKaydet(andExe)

	const shcneAssocChanged = 0x08000000
	pSHChangeNotify.Call(shcneAssocChanged, 0, 0, 0)
	return nil
}

func atomikDosyaYaz(hedef string, veri []byte, perm os.FileMode) error {
	gecici := hedef + ".new"
	if err := os.WriteFile(gecici, veri, perm); err != nil {
		return err
	}
	if err := os.Rename(gecici, hedef); err == nil {
		return nil
	}
	eski := hedef + ".old"
	_ = os.Remove(eski)
	if err := os.Rename(hedef, eski); err == nil {
		if err := os.Rename(gecici, hedef); err == nil {
			_ = os.Remove(eski)
			return nil
		}
		_ = os.Rename(eski, hedef)
	}
	// Son çare: mevcut dosyanın üzerine yaz.
	_ = os.Remove(gecici)
	return os.WriteFile(hedef, veri, perm)
}

func eklentileriKopyala(kaynak, hedef string) error {
	return filepath.WalkDir(kaynak, func(yol string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		goreli, rerr := filepath.Rel(kaynak, yol)
		if rerr != nil {
			return nil
		}
		dst := filepath.Join(hedef, goreli)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if dosyaVar(dst) {
			return nil
		}
		veri, rerr := os.ReadFile(yol)
		if rerr != nil {
			return nil
		}
		return os.WriteFile(dst, veri, 0o755)
	})
}

func kaldirmaKaydiYaz(dizin, andExe, surum string, kb int) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, uninstallRegYolu, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	temizSurum := strings.TrimPrefix(strings.TrimSpace(surum), "v")
	if temizSurum == "" {
		temizSurum = "1.0.0"
	}
	for ad, deger := range map[string]string{
		"DisplayName":          "AND",
		"DisplayVersion":       temizSurum,
		"Publisher":            "AND",
		"URLInfoAbout":         "https://github.com/AND-community/AND",
		"DisplayIcon":          `"` + andExe + `",0`,
		"InstallLocation":      dizin,
		"UninstallString":      `"` + andExe + `" --kaldir`,
		"QuietUninstallString": `"` + andExe + `" --kaldir --sessiz`,
	} {
		if err := k.SetStringValue(ad, deger); err != nil {
			return err
		}
	}
	_ = k.SetDWordValue("NoModify", 1)
	_ = k.SetDWordValue("NoRepair", 1)
	if kb > 0 {
		_ = k.SetDWordValue("EstimatedSize", uint32(kb))
	}
	return nil
}

// Baslat, kurulu AND masaüstü uygulamasını başlatır.
func Baslat() error {
	hedef, arg := calistirmaHedefi()
	if hedef == "" {
		return errors.New(dil.T("Kurulu AND uygulaması bulunamadı."))
	}
	var args []string
	if arg != "" {
		args = append(args, arg)
	}
	cmd := exec.Command(hedef, args...)
	cmd.Dir = filepath.Dir(hedef)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd.Start()
}

// Kaldir, AND kısayollarını, sistem kayıtlarını ve kurulum klasörünü
// kaldırır. veriSil doğruysa veriDizini de silinir.
func Kaldir(veriDizini string, veriSil bool) error {
	acikPencereyiKapat()
	time.Sleep(250 * time.Millisecond)

	if y, err := baslatMenuKisayolYolu(); err == nil {
		_ = os.Remove(y)
	}
	if y, err := masaustuKisayolYolu(); err == nil {
		_ = os.Remove(y)
	}
	_ = BaslangicAyarla(false)
	_ = registry.DeleteKey(registry.CURRENT_USER, uninstallRegYolu)
	_ = webgiris.SemaSil()
	_ = UzantiSil()

	dizin, err := KurulumDizini()
	if err == nil {
		kendi := false
		if exe, eerr := os.Executable(); eerr == nil {
			exeAbs, _ := filepath.Abs(exe)
			dizinAbs, _ := filepath.Abs(dizin)
			kendi = strings.EqualFold(filepath.Clean(filepath.Dir(exeAbs)), filepath.Clean(dizinAbs))
		}
		if kendi {
			// Çalışan binary kendi klasörünü silemeyeceği için süreç çıkınca temizle.
			komut := fmt.Sprintf(`ping -n 3 127.0.0.1 >nul & rmdir /s /q "%s"`, dizin)
			if veriSil && veriDizini != "" {
				komut += fmt.Sprintf(` & rmdir /s /q "%s"`, veriDizini)
			}
			cmd := exec.Command("cmd.exe", "/C", komut)
			cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
			_ = cmd.Start()
		} else {
			_ = os.RemoveAll(dizin)
			if veriSil && veriDizini != "" {
				_ = os.RemoveAll(veriDizini)
			}
		}
	} else if veriSil && veriDizini != "" {
		_ = os.RemoveAll(veriDizini)
	}
	return nil
}

// EtkilesimliKur, "and --kur" ile çalışan programın kendisini tek onayda
// Windows masaüstü uygulamasına kurar.
func EtkilesimliKur(surum string) error {
	if _, err := MevcutDizindenKur(surum, KurSecenekleri{Masaustu: true}); err != nil {
		return err
	}
	return Baslat()
}

// EtkilesimliKaldir, Windows "Program Ekle/Kaldır" ya da "and --kaldir"
// üzerinden kullanıcıya sorarak AND'ı kaldırır. Dönen bool kaldırıldı mı
// bilgisidir.
func EtkilesimliKaldir(veriDizini string) (bool, error) {
	if !sor(dil.T("AND kaldırılsın mı?"), dil.T("AND bilgisayardan ve Başlat Menüsü / Masaüstü kısayollarından kaldırılacak."), true) {
		return false, nil
	}
	veriSil := false
	if veriDizini != "" && dosyaVar(filepath.Join(veriDizini, "identity.dat")) {
		veriSil = sor(
			dil.T("Hesap verileri de silinsin mi?"),
			dil.T("Kimlik anahtarın ve yerel forum verilerin de silinsin mi? Hayır dersen yeniden kurduğunda hesabın korunur."),
			false,
		)
	}
	return true, Kaldir(veriDizini, veriSil)
}

func sor(baslik, mesaj string, varsayilanEvet bool) bool {
	const (
		mbYesNo      = 0x00000004
		mbIconQuest  = 0x00000020
		mbDefButton2 = 0x00000100
		idYes        = 6
	)
	mPtr, err := windows.UTF16PtrFromString(mesaj)
	if err != nil {
		return false
	}
	bPtr, _ := windows.UTF16PtrFromString(baslik)
	bayrak := uintptr(mbYesNo | mbIconQuest)
	if !varsayilanEvet {
		bayrak |= mbDefButton2
	}
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(bPtr)), bayrak)
	return r == idYes
}

// ── COM üzerinden Windows kısayolu (.lnk + AppUserModelID) ─────────────────

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	clsidShellLink    = guid{0x00021401, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIShellLinkW    = guid{0x000214F9, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIPersistFile   = guid{0x0000010B, 0x0000, 0x0000, [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIPropertyStore = guid{0x886D8EEB, 0x8CF2, 0x4446, [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	pkeyAppUserModel  = struct {
		fmtid guid
		pid   uint32
	}{guid{0x9F4C2855, 0x9F79, 0x4B39, [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}, 5}
)

type comObj struct {
	vtbl *[32]uintptr
}

func (o *comObj) call(slot int, args ...uintptr) uintptr {
	all := make([]uintptr, 0, len(args)+1)
	all = append(all, uintptr(unsafe.Pointer(o)))
	all = append(all, args...)
	r, _, _ := syscall.SyscallN(o.vtbl[slot], all...)
	return r
}

func (o *comObj) release() {
	if o != nil {
		o.call(2)
	}
}

func kisayolOlustur(lnkYolu, hedef, args, calismaDir, ikonExe string) error {
	if err := os.MkdirAll(filepath.Dir(lnkYolu), 0o755); err != nil {
		return err
	}
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil &&
		!errors.Is(err, syscall.Errno(windows.S_FALSE)) &&
		uint32(err.(syscall.Errno)) != 0x80010106 { // RPC_E_CHANGED_MODE
		return err
	} else if err == nil || errors.Is(err, syscall.Errno(windows.S_FALSE)) {
		defer windows.CoUninitialize()
	}

	const clsctxInprocServer = 1
	var sl *comObj
	hr, _, _ := pCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidShellLink)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIShellLinkW)),
		uintptr(unsafe.Pointer(&sl)),
	)
	if int32(hr) < 0 || sl == nil {
		return fmt.Errorf("CoCreateInstance IShellLinkW: 0x%x", uint32(hr))
	}
	defer sl.release()

	setStr := func(slot int, s string) error {
		p, err := windows.UTF16PtrFromString(s)
		if err != nil {
			return err
		}
		if hr := sl.call(slot, uintptr(unsafe.Pointer(p))); int32(hr) < 0 {
			return fmt.Errorf("IShellLinkW[%d]: 0x%x", slot, uint32(hr))
		}
		return nil
	}

	if err := setStr(20, hedef); err != nil { // SetPath
		return err
	}
	if args != "" {
		if err := setStr(11, args); err != nil { // SetArguments
			return err
		}
	}
	if calismaDir != "" {
		if err := setStr(9, calismaDir); err != nil { // SetWorkingDirectory
			return err
		}
	}
	_ = setStr(7, "AND") // SetDescription
	if ikonExe != "" {
		if p, err := windows.UTF16PtrFromString(ikonExe); err == nil {
			sl.call(17, uintptr(unsafe.Pointer(p)), 0) // SetIconLocation
		}
	}

	// AppUserModelID ekle (görev çubuğunda kısayol ve çalışan pencere birleşsin).
	var ps *comObj
	if hr := sl.call(0, uintptr(unsafe.Pointer(&iidIPropertyStore)), uintptr(unsafe.Pointer(&ps))); int32(hr) >= 0 && ps != nil {
		const vtLPWSTR = 31
		idPtr, _ := windows.UTF16PtrFromString(AppUserModelID)
		pv := struct {
			vt         uint16
			r1, r2, r3 uint16
			val        uintptr
			pad        uint64
		}{vt: vtLPWSTR, val: uintptr(unsafe.Pointer(idPtr))}
		ps.call(6, uintptr(unsafe.Pointer(&pkeyAppUserModel)), uintptr(unsafe.Pointer(&pv))) // SetValue
		ps.call(7)                                                                           // Commit
		ps.release()
	}

	var pf *comObj
	if hr := sl.call(0, uintptr(unsafe.Pointer(&iidIPersistFile)), uintptr(unsafe.Pointer(&pf))); int32(hr) < 0 || pf == nil {
		return fmt.Errorf("QueryInterface IPersistFile: 0x%x", uint32(hr))
	}
	defer pf.release()

	lnkPtr, err := windows.UTF16PtrFromString(lnkYolu)
	if err != nil {
		return err
	}
	if hr := pf.call(6, uintptr(unsafe.Pointer(lnkPtr)), 1); int32(hr) < 0 { // Save
		return fmt.Errorf("IPersistFile.Save: 0x%x", uint32(hr))
	}
	return nil
}
