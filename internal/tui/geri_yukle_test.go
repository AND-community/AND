package tui

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/hesap"
)

// Kurtarma koduyla geri yükleme: kayıt ekranında kurtarma kodu "kimliğini
// başka bir cihazda ya da şifreni unutursan geri getirmenin tek yolu" diye
// gösteriliyordu ama arayüzde bu kodu girecek bir yer yoktu — kimlik dosyası
// kaybolan ya da şifresini unutan kullanıcı kimliğini (ve onunla şifreli DM
// geçmişini, moderatörlüğünü, site sayfalarını) geri dönüşsüz kaybediyordu.

func tusGir(t *testing.T, m loginModel, tuslar ...tea.KeyMsg) loginModel {
	t.Helper()
	for _, k := range tuslar {
		yeni, _ := m.Update(k)
		m = yeni.(loginModel)
	}
	return m
}

var (
	tusCtrlR = tea.KeyMsg{Type: tea.KeyCtrlR}
	tusEnter = tea.KeyMsg{Type: tea.KeyEnter}
)

// koduGir, ctrl+r ile geri yüklemeyi açar, kodu girer ve diğer cihaz
// aramasını (kimlikAl kancasıyla) bitirir. Aranırken şifre sorulmaz.
func koduGir(t *testing.T, m loginModel, kod string) loginModel {
	t.Helper()
	m = tusGir(t, m, tusCtrlR)
	if m.stage != stageRestoreCode {
		t.Fatalf("ctrl+r kurtarma kodu aşamasını açmalı, aşama %v", m.stage)
	}
	m = tusGir(t, m, harfGir(kod))
	yeni, cmd := m.Update(tusEnter)
	m = yeni.(loginModel)
	if m.stage != stageRestoreForm {
		t.Fatalf("geçerli kod şifre formuna geçmeli, aşama %v, hata %v", m.stage, m.err)
	}
	if m.restoreUzakDurum != "araniyor" || cmd == nil {
		t.Fatalf("kod kabul edilince diğer cihaz aranmalı, durum %q", m.restoreUzakDurum)
	}
	if g := ansi.Strip(m.View()); strings.Contains(g, "❯ şifre") || !strings.Contains(g, "aranıyor") {
		t.Fatalf("aranırken şifre sorulmamalı, arandığı söylenmeli:\n%s", g)
	}
	return aramaSonucu(t, m, cmd)
}

// geriYuklemeFormunaGel, kodu girer; diğer cihaz bulunamazsa uyarıdan
// enter ile bilgisayar olmadan devam eder.
func geriYuklemeFormunaGel(t *testing.T, m loginModel, kod string) loginModel {
	t.Helper()
	m = koduGir(t, m, kod)
	if m.restoreUzakDurum == "yok" {
		m = tusGir(t, m, tusEnter)
		if !m.sifreSoruluyor() {
			t.Fatal("bulunamadı uyarısında enter bilgisayar olmadan devam etmeli")
		}
	}
	return m
}

// aramaSonucu, diğer cihaz arama komutunu (kimlikAl kancasıyla) çalıştırır
// ve sonucunu modele verir.
func aramaSonucu(t *testing.T, m loginModel, cmd tea.Cmd) loginModel {
	t.Helper()
	msg, ok := cmd().(restoreUzakMsg)
	if !ok {
		t.Fatal("arama komutu restoreUzakMsg döndürmeli")
	}
	yeni, _ := m.Update(msg)
	return yeni.(loginModel)
}

// Testlerde ağ aranmaz: varsayılan olarak diğer cihaz bulunamaz.
func TestMain(m *testing.M) {
	kimlikAl = func(context.Context, ed25519.PrivateKey) (esle.Paket, error) {
		return esle.Paket{}, esle.ErrKimlikYok
	}
	os.Exit(m.Run())
}

// bilgisayarKur, hesabın "Umut" adıyla ve bilgisayar-sifresi ile açık
// olduğu bir bilgisayarı taklit eder: kimlikAl, oradaki kimlik dosyasını
// (esle.KimlikAl'ın getirdiği paketi) döndürür.
func bilgisayarKur(t *testing.T) *stdcrypto.Identity {
	t.Helper()
	pc, _ := stdcrypto.GenerateIdentity()
	pc.SetName("Umut")
	yol := filepath.Join(t.TempDir(), "identity.dat")
	if err := pc.SaveEncrypted(yol, "bilgisayar-sifresi"); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(yol)
	if err != nil {
		t.Fatal(err)
	}
	onceki := kimlikAl
	t.Cleanup(func() { kimlikAl = onceki })
	kimlikAl = func(_ context.Context, anahtar ed25519.PrivateKey) (esle.Paket, error) {
		if !bytes.Equal(anahtar.Public().(ed25519.PublicKey), pc.PublicKey()) {
			return esle.Paket{}, esle.ErrKimlikYok
		}
		return esle.Paket{Kimlik: blob, Ad: "Umut", Gonderen: "MASAUSTU"}, nil
	}
	return pc
}

// TestGeriYukle_BilgisayardanAdVeAyniSifre: kodla geri yüklemede ad
// bilgisayardan gelir ("adsız" kalmaz), "İki cihazda aynı şifre" kendiliğinden
// seçilir ve yazılan şifre bilgisayardaki kimlik dosyasıyla denetlenir:
// yanlışı kabul edilmez, doğrusuyla girilir; tekrarı sorulmaz.
func TestGeriYukle_BilgisayardanAdVeAyniSifre(t *testing.T) {
	pc := bilgisayarKur(t)
	dir := t.TempDir()
	yol := filepath.Join(dir, "identity.dat")
	m := newLoginModel(yol, true)
	m.dataDir = dir

	m = geriYuklemeFormunaGel(t, m, pc.RecoveryCode())
	if m.restoreUzakDurum != "bulundu" || m.restoreAd != "Umut" || !m.restoreAyni {
		t.Fatalf("bilgisayar bulunmalı, ad gelmeli, aynı şifre seçilmeli: durum %q ad %q aynı %v", m.restoreUzakDurum, m.restoreAd, m.restoreAyni)
	}
	gorunum := ansi.Strip(m.View())
	if !strings.Contains(gorunum, "Umut") || !strings.Contains(gorunum, "MASAUSTU") || strings.Contains(gorunum, "şifre (tekrar)") {
		t.Fatalf("ad ve kaynak cihaz görünmeli, tekrar alanı görünmemeli:\n%s", gorunum)
	}

	m.restoreInputs[geriSifre].SetValue("yanlis-sifre-1")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageRestoreForm || m.err == nil || !strings.Contains(m.err.Error(), "şifre yanlış") {
		t.Fatalf("yanlış şifre kabul edilmemeli, aşama %v, hata %v", m.stage, m.err)
	}
	if m.restoreInputs[geriSifre].Value() != "" {
		t.Fatal("yanlış şifre alanı temizlenmeli")
	}

	m.restoreInputs[geriSifre].SetValue("bilgisayar-sifresi")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageDone || m.identity == nil || m.identity.Name() != "Umut" {
		t.Fatalf("doğru şifreyle girilmeli, aşama %v, hata %v", m.stage, m.err)
	}
	acilan, err := stdcrypto.LoadEncrypted(yol, "bilgisayar-sifresi")
	if err != nil || acilan.Name() != "Umut" || !bytes.Equal(acilan.PublicKey(), pc.PublicKey()) {
		t.Fatalf("dosya bilgisayardaki şifreyle ve adla açılmalı: %v", err)
	}
	if c := hesap.CihazlarOku(dir); len(c) != 1 || c[0].Ad != "MASAUSTU" || c[0].Yon != hesap.YonBuraya {
		t.Fatalf("bilgisayar bağlı cihazlara yazılmalı: %+v", c)
	}
}

// TestGeriYukle_BilgisayardanAdFarkliSifre: bilgisayar bulunsa da "İki
// cihazda farklı şifre" seçilirse bu cihaza yeni bir şifre (tekrarıyla)
// belirlenir; ad yine bilgisayardan gelir.
func TestGeriYukle_BilgisayardanAdFarkliSifre(t *testing.T) {
	pc := bilgisayarKur(t)
	dir := t.TempDir()
	yol := filepath.Join(dir, "identity.dat")
	m := newLoginModel(yol, true)
	m.dataDir = dir

	m = geriYuklemeFormunaGel(t, m, pc.RecoveryCode())
	m.restoreFocus = geriSecim
	m = tusGir(t, m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
	if m.restoreAyni || m.tekrarGizli() {
		t.Fatal("boşluk farklı şifreyi seçmeli ve tekrar alanını göstermeli")
	}
	m = formuDoldur(m, "telefon-sifresi-9", "telefon-sifresi-9")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageDone || m.identity.Name() != "Umut" {
		t.Fatalf("farklı şifreyle geri yüklenmeli, aşama %v, hata %v", m.stage, m.err)
	}
	if _, err := stdcrypto.LoadEncrypted(yol, "telefon-sifresi-9"); err != nil {
		t.Fatalf("dosya yeni şifreyle açılmalı: %v", err)
	}
}

// TestGeriYukle_BilgisayarYok: diğer cihaz bulunamazsa şifre hemen
// sorulmaz; önce uyarı çıkar (ctrl+r yeniden arar). Şifre ancak enter ile
// bilgisayar olmadan devam edilince sorulur; aranırken kayıt yapılmaz.
func TestGeriYukle_BilgisayarYok(t *testing.T) {
	asil, _ := stdcrypto.GenerateIdentity()
	yol := filepath.Join(t.TempDir(), "identity.dat")
	m := newLoginModel(yol, true)
	m = koduGir(t, m, asil.RecoveryCode())
	if m.restoreUzakDurum != "yok" || m.restoreAyni {
		t.Fatalf("bulunamadı denmeli ve farklı şifre seçili kalmalı: durum %q", m.restoreUzakDurum)
	}
	g := ansi.Strip(m.View())
	for _, s := range []string{"bulunamadı", "AND açık olmalı", "Wi-Fi", "ctrl+r", "bilgisayar olmadan devam"} {
		if !strings.Contains(g, s) {
			t.Fatalf("uyarıda %q görünmeli:\n%s", s, g)
		}
	}
	if strings.Contains(g, "❯ şifre") || strings.Contains(g, "İki cihazda") {
		t.Fatalf("bulunamadı uyarısında şifre sorulmamalı:\n%s", g)
	}
	// Uyarıdayken yazılanlar şifre alanına gitmez.
	m = tusGir(t, m, harfGir("abc"))
	if m.restoreInputs[geriSifre].Value() != "" {
		t.Fatal("uyarıdayken şifre alanı yazılmamalı")
	}

	// ctrl+r yeniden arar; aranırken kayıt yapılmaz, eski sonuç yok sayılır.
	yeni, cmd := m.Update(tusCtrlR)
	m = yeni.(loginModel)
	if m.restoreUzakDurum != "araniyor" || cmd == nil {
		t.Fatalf("ctrl+r yeniden aramalı, durum %q", m.restoreUzakDurum)
	}
	eskiArama := m.restoreArama - 1
	m = tusGir(t, m, tusEnter)
	if m.stage != stageRestoreForm || m.sifreSoruluyor() {
		t.Fatalf("aranırken kayıt yapılmamalı ve şifre sorulmamalı, aşama %v", m.stage)
	}
	yeni, _ = m.Update(restoreUzakMsg{arama: eskiArama, paket: esle.Paket{Ad: "eski"}})
	if m = yeni.(loginModel); m.restoreUzakDurum != "araniyor" {
		t.Fatalf("eski arama sonucu yok sayılmalı, durum %q", m.restoreUzakDurum)
	}
	m = aramaSonucu(t, m, cmd)
	if m.restoreUzakDurum != "yok" || m.sifreSoruluyor() {
		t.Fatalf("yine bulunamayınca uyarı dönmeli, durum %q", m.restoreUzakDurum)
	}

	// Bilgisayar olmadan devam: şifre sorulur ve kayıt yapılır.
	m = tusGir(t, m, tusEnter)
	if !m.sifreSoruluyor() || m.restoreFocus != geriSifre {
		t.Fatal("enter bilgisayar olmadan devam etmeli ve şifre alanına geçmeli")
	}
	if g := ansi.Strip(m.View()); !strings.Contains(g, "❯ şifre (tekrar)") || !strings.Contains(g, "bulunamadı") {
		t.Fatalf("devam edince şifre alanları ve bulunamadı notu görünmeli:\n%s", g)
	}
	m = formuDoldur(m, "yeni-sifre-123", "yeni-sifre-123")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageDone {
		t.Fatalf("bilgisayar olmadan kayıt yapılmalı, aşama %v, hata %v", m.stage, m.err)
	}
	if _, err := stdcrypto.LoadEncrypted(yol, "yeni-sifre-123"); err != nil {
		t.Fatalf("kimlik yeni şifreyle açılmalı: %v", err)
	}
}

func harfGir(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func formuDoldur(m loginModel, sifre, tekrar string) loginModel {
	m.restoreInputs[geriSifre].SetValue(sifre)
	m.restoreInputs[geriTekrar].SetValue(tekrar)
	m.restoreFocus = geriTekrar
	return m
}

// TestGeriYukle_YeniCihazdaKodla: kimlik dosyası olmayan bir cihazda kayıt
// yerine kurtarma koduyla aynı kimlik geri getirilir.
func TestGeriYukle_YeniCihazdaKodla(t *testing.T) {
	asil, _ := stdcrypto.GenerateIdentity()
	dir := t.TempDir()
	yol := filepath.Join(dir, "identity.dat")
	m := newLoginModel(yol, true)
	m.dataDir = dir

	m = geriYuklemeFormunaGel(t, m, strings.ToLower(asil.RecoveryCode()))
	m = formuDoldur(m, "yeni-sifre-123", "yeni-sifre-123")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageDone || m.identity == nil {
		t.Fatalf("geri yükleme bitmeli, aşama %v, hata %v", m.stage, m.err)
	}
	if string(m.identity.PublicKey()) != string(asil.PublicKey()) {
		t.Fatal("geri yüklenen kimlik asıl kimlik olmalı")
	}
	acilan, err := stdcrypto.LoadEncrypted(yol, "yeni-sifre-123")
	if err != nil {
		t.Fatalf("yeni şifreyle kimlik dosyası açılmalı: %v", err)
	}
	if string(acilan.PublicKey()) != string(asil.PublicKey()) || acilan.Name() != "" {
		t.Fatalf("kaydedilen kimlik yanlış: ad %q", acilan.Name())
	}
}

// TestGeriYukle_SifremiUnuttum: şifresi unutulan kimlik dosyası silinmez,
// kenara alınır; yeni dosya yeni şifreyle açılır.
func TestGeriYukle_SifremiUnuttum(t *testing.T) {
	asil, _ := stdcrypto.GenerateIdentity()
	asil.SetName("alice")
	dir := t.TempDir()
	yol := filepath.Join(dir, "identity.dat")
	if err := asil.SaveEncrypted(yol, "unutulan-sifre"); err != nil {
		t.Fatal(err)
	}
	m := newLoginModel(yol, false)
	m.dataDir = dir

	m = geriYuklemeFormunaGel(t, m, asil.RecoveryCode())
	m = formuDoldur(m, "yeni-sifre-123", "yeni-sifre-123")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageDone {
		t.Fatalf("geri yükleme bitmeli, aşama %v, hata %v", m.stage, m.err)
	}
	if _, err := stdcrypto.LoadEncrypted(yol, "yeni-sifre-123"); err != nil {
		t.Fatalf("kimlik yeni şifreyle açılmalı: %v", err)
	}
	eskiler, _ := filepath.Glob(yol + ".eski-*")
	if len(eskiler) != 1 {
		t.Fatalf("eski kimlik dosyası kenara alınmalı, bulunan: %v", eskiler)
	}
	if eski, err := stdcrypto.LoadEncrypted(eskiler[0], "unutulan-sifre"); err != nil || string(eski.PublicKey()) != string(asil.PublicKey()) {
		t.Fatalf("kenardaki dosya eski şifreyle açılan özgün dosya olmalı: %v", err)
	}
}

// TestGeriYukle_GecersizKod: eksik yazılmış kod reddedilir, aşamada kalınır.
func TestGeriYukle_GecersizKod(t *testing.T) {
	asil, _ := stdcrypto.GenerateIdentity()
	m := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true)
	m = tusGir(t, m, tusCtrlR, harfGir(asil.RecoveryCode()[:30]), tusEnter)
	if m.stage != stageRestoreCode || m.err == nil {
		t.Fatalf("eksik kod reddedilmeli, aşama %v, hata %v", m.stage, m.err)
	}
}

// TestGeriYukle_FarkliKimlikOnaySorar: bu cihazda son kullanılan kimlik
// biliniyorsa ve kod başka bir kimlik üretiyorsa (büyük olasılıkla yazım
// hatası) kayıt hemen yapılmaz; ancak ikinci onayla yapılır.
func TestGeriYukle_FarkliKimlikOnaySorar(t *testing.T) {
	bilinen, _ := stdcrypto.GenerateIdentity()
	bilinen.SetName("alice")
	baska, _ := stdcrypto.GenerateIdentity()
	dir := t.TempDir()
	kimlikOzetiYaz(dir, bilinen)

	m := newLoginModel(filepath.Join(dir, "identity.dat"), true)
	m.dataDir = dir
	m = geriYuklemeFormunaGel(t, m, baska.RecoveryCode())
	if m.eslesme != eslesmeFarkli {
		t.Fatalf("farklı kimlik fark edilmeli, eşleşme %v", m.eslesme)
	}
	m = formuDoldur(m, "yeni-sifre-123", "yeni-sifre-123")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageRestoreForm || m.err == nil {
		t.Fatalf("ilk denemede onay istenmeli, aşama %v", m.stage)
	}
	m = tusGir(t, m, tusEnter)
	if m.stage != stageDone || string(m.identity.PublicKey()) != string(baska.PublicKey()) {
		t.Fatalf("ikinci onayla geri yüklenmeli, aşama %v, hata %v", m.stage, m.err)
	}
}

// TestGeriYukle_AyniKimlikAdiDoldurur: kod bu cihazda son kullanılan
// kimliği üretiyorsa bu gösterilir ve görünen ad (sorulmadan) oradan alınır.
func TestGeriYukle_AyniKimlikAdiDoldurur(t *testing.T) {
	bilinen, _ := stdcrypto.GenerateIdentity()
	bilinen.SetName("alice")
	dir := t.TempDir()
	kimlikOzetiYaz(dir, bilinen)

	m := newLoginModel(filepath.Join(dir, "identity.dat"), true)
	m.dataDir = dir
	m = geriYuklemeFormunaGel(t, m, bilinen.RecoveryCode())
	if m.eslesme != eslesmeAyni {
		t.Fatalf("aynı kimlik tanınmalı, eşleşme %v", m.eslesme)
	}
	if !strings.Contains(m.View(), "alice") {
		t.Fatal("bilinen ad formda gösterilmeli")
	}
	m = formuDoldur(m, "yeni-sifre-123", "yeni-sifre-123")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageDone || m.identity.Name() != "alice" {
		t.Fatalf("ad özetten alınmalı, aşama %v, hata %v", m.stage, m.err)
	}
}

// TestGeriYukle_EscGeriDoner: esc bir önceki aşamaya döner, AND'dan çıkmaz.
func TestGeriYukle_EscGeriDoner(t *testing.T) {
	asil, _ := stdcrypto.GenerateIdentity()
	m := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true)
	m = geriYuklemeFormunaGel(t, m, asil.RecoveryCode())
	m = tusGir(t, m, esc())
	if m.stage != stageRestoreCode || m.cancelled {
		t.Fatalf("formda esc koda dönmeli, aşama %v", m.stage)
	}
	m = tusGir(t, m, esc())
	if m.stage != stageForm || m.cancelled {
		t.Fatalf("kodda esc ilk forma dönmeli, aşama %v", m.stage)
	}
}

// TestKimlikOzeti: girişten sonra yazılan özet, geri yüklemede karşılaştırma
// için okunur; olmayan özet nil döner.
func TestKimlikOzeti(t *testing.T) {
	dir := t.TempDir()
	if o := kimlikOzetiOku(dir); o != nil {
		t.Fatalf("özet yokken nil beklenirdi: %+v", o)
	}
	id, _ := stdcrypto.GenerateIdentity()
	id.SetName("alice")
	kimlikOzetiYaz(dir, id)
	o := kimlikOzetiOku(dir)
	if o == nil || o.Ad != "alice" || !o.ayniMi(id) {
		t.Fatalf("özet yazılıp okunmalı: %+v", o)
	}
}

// TestGiris_KucukTerminaldeFormKirpilmaz: 80×24'te kart sıkıştırılır;
// formun son alanı ve hata bildirimi kırpılmaz. (Eskiden kayıt formunun
// "Şifre (tekrar)" kutusu bu boyutta kartın altından taşıp görünmüyordu.)
func TestGiris_KucukTerminaldeFormKirpilmaz(t *testing.T) {
	gid, _ := stdcrypto.GenerateIdentity()
	kayit := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true)
	geri := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true).geriYuklemeFormu(gid)
	geri.eslesme = eslesmeFarkli
	uyarili := geri
	uyarili.err = errors.New("bu kod, bu cihazda son açılan kimlikten farklı bir kimlik üretiyor; kodu düzeltmek için esc, yine de devam etmek için tekrar enter")
	ayniSifre := uyarili
	ayniSifre.restoreAyni = true
	for ad, m := range map[string]loginModel{"kayıt": kayit, "geri yükleme": geri, "uyarılı geri yükleme": uyarili, "diğer cihaz şifresiyle uyarılı geri yükleme": ayniSifre} {
		mm, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		duz := ansi.Strip(mm.(loginModel).View())
		if !strings.Contains(duz, "❯ şifre (tekrar)") {
			t.Errorf("%s 80x24: son alanın kutusu görünmeli:\n%s", ad, duz)
		}
		if m.err != nil && !strings.Contains(duz, "Bu kod, bu cihazda") {
			t.Errorf("%s 80x24: hata bildirimi görünmeli:\n%s", ad, duz)
		}
	}
}
