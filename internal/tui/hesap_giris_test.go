package tui

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/hesap"
)

// kilitAc, kilit açma formunu verilen şifreyle gönderir.
func kilitAc(m loginModel, sifre string) loginModel {
	m.inputs[0].SetValue(sifre)
	got, _ := m.submitForm()
	return got.(loginModel)
}

// TestLoginModel_UnlockBekletme: ilk birkaç yanlış deneme serbesttir; sonra
// bekletilir ve bekleme sürerken doğru şifre bile denenmez (masaüstündeki
// gibi; sayaç veri dizininde, iki arayüzde ortaktır).
func TestLoginModel_UnlockBekletme(t *testing.T) {
	dir := t.TempDir()
	yol := filepath.Join(dir, "identity.dat")
	id, _ := stdcrypto.GenerateIdentity()
	id.SetName("bob")
	if err := id.SaveEncrypted(yol, "dogru-sifre-42"); err != nil {
		t.Fatal(err)
	}
	m := newLoginModel(yol, false)
	m.dataDir = dir
	for i := 0; i < 3; i++ {
		m = kilitAc(m, "yanlis")
		if m.err == nil || strings.Contains(m.err.Error(), "sonra tekrar dene") {
			t.Fatalf("%d. yanlış deneme bekletmeden reddedilmeli: %v", i+1, m.err)
		}
	}
	m = kilitAc(m, "yanlis")
	if m.err == nil || !strings.Contains(m.err.Error(), "sonra tekrar dene") {
		t.Fatalf("4. yanlış denemeden sonra bekleme süresi söylenmeli: %v", m.err)
	}
	m = kilitAc(m, "dogru-sifre-42")
	var bh *hesap.BekleHatasi
	if m.stage != stageForm || m.identity != nil || !errors.As(m.err, &bh) {
		t.Fatalf("bekleme sürerken şifre denenmemeli: aşama %v, hata %v", m.stage, m.err)
	}
	if hesap.YeniBekletme(dir).Kalan() <= 0 {
		t.Fatal("bekleme veri dizinine yazılmalı (masaüstüyle ortak)")
	}
}

// TestLoginModel_UnlockOzettekiAdYazilir: kurtarma koduyla adsız geri
// yüklenen kimliğin adı sonradan özete yazılmışsa kilit açılırken sessizce
// dosyaya da yazılır; ad sorulmaz.
func TestLoginModel_UnlockOzettekiAdYazilir(t *testing.T) {
	dir := t.TempDir()
	yol := filepath.Join(dir, "identity.dat")
	id, _ := stdcrypto.GenerateIdentity()
	if err := id.SaveEncrypted(yol, "dogru-sifre-42"); err != nil {
		t.Fatal(err)
	}
	adli, _ := stdcrypto.LoadEncrypted(yol, "dogru-sifre-42")
	adli.SetName("alice")
	kimlikOzetiYaz(dir, adli)

	m := newLoginModel(yol, false)
	m.dataDir = dir
	m = kilitAc(m, "dogru-sifre-42")
	if m.stage != stageDone || m.identity.Name() != "alice" {
		t.Fatalf("ad özetten alınmalı, aşama %v, ad %q, hata %v", m.stage, m.identity.Name(), m.err)
	}
	if acilan, err := stdcrypto.LoadEncrypted(yol, "dogru-sifre-42"); err != nil || acilan.Name() != "alice" {
		t.Fatalf("ad dosyaya yazılmalı: %v", err)
	}
}

// TestLoginModel_RegisterZayifSifre: kayıtta yaygın ya da zayıf şifre
// reddedilir (masaüstündeki kurallar).
func TestLoginModel_RegisterZayifSifre(t *testing.T) {
	for _, sifre := range []string{"12345678", "password1", "qwertyuiop", "alice2024!"} {
		m := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true)
		m.inputs[fieldName].SetValue("alice")
		m.inputs[fieldPass].SetValue(sifre)
		m.inputs[fieldConfirm].SetValue(sifre)
		got, _ := m.submitForm()
		r := got.(loginModel)
		var sh hesap.SifreHatasi
		if r.stage != stageForm || !errors.As(r.err, &sh) {
			t.Errorf("%q reddedilmeli: aşama %v, hata %v", sifre, r.stage, r.err)
		}
	}
}

// TestGeriYukle_AdSorulmaz: geri yükleme formunda görünen ad alanı yoktur;
// yeni cihazda kimlik adsız kaydedilir (ad, AND açılınca ağdan öğrenilir).
func TestGeriYukle_AdSorulmaz(t *testing.T) {
	asil, _ := stdcrypto.GenerateIdentity()
	dir := t.TempDir()
	yol := filepath.Join(dir, "identity.dat")
	m := newLoginModel(yol, true)
	m.dataDir = dir
	m = geriYuklemeFormunaGel(t, m, asil.RecoveryCode())
	if len(m.restoreInputs) != 2 {
		t.Fatalf("formda yalnızca şifre ve tekrarı olmalı, alan sayısı %d", len(m.restoreInputs))
	}
	if v := ansi.Strip(m.View()); strings.Contains(v, "/32") || !strings.Contains(v, "AND açılınca ağdaki") {
		t.Fatalf("geri yükleme formunda ad alanı olmamalı, adın ağdan alınacağı söylenmeli:\n%s", v)
	}
	m = formuDoldur(m, "yeni-sifre-123", "yeni-sifre-123")
	m = tusGir(t, m, tusEnter)
	if m.stage != stageDone {
		t.Fatalf("geri yükleme bitmeli, aşama %v, hata %v", m.stage, m.err)
	}
	if acilan, err := stdcrypto.LoadEncrypted(yol, "yeni-sifre-123"); err != nil || acilan.Name() != "" {
		t.Fatalf("yeni cihazda kimlik adsız kaydedilmeli: %v", err)
	}
}

// TestGeriYukle_ZayifSifreReddedilir: geri yüklemede de güçlü şifre istenir.
func TestGeriYukle_ZayifSifreReddedilir(t *testing.T) {
	asil, _ := stdcrypto.GenerateIdentity()
	m := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true)
	m = geriYuklemeFormunaGel(t, m, asil.RecoveryCode())
	m = formuDoldur(m, "12345678", "12345678")
	m = tusGir(t, m, tusEnter)
	var sh hesap.SifreHatasi
	if m.stage != stageRestoreForm || !errors.As(m.err, &sh) {
		t.Fatalf("zayıf şifre reddedilmeli: aşama %v, hata %v", m.stage, m.err)
	}
}

// TestGeriYukle_DigerCihazSifresi: şifre alanlarının üstündeki seçenekten
// "İki cihazda aynı şifre" seçilince, diğer cihaz bulunamadıysa güç kuralı
// aranmaz (diğer cihazdaki şifre kural gelmeden belirlenmiş olabilir); en
// az 8 karakter ve tekrarı yine aranır. Varsayılan, kurala uyan yeni bir
// şifredir.
func TestGeriYukle_DigerCihazSifresi(t *testing.T) {
	asil, _ := stdcrypto.GenerateIdentity()
	yol := filepath.Join(t.TempDir(), "identity.dat")
	m := newLoginModel(yol, true)
	m = geriYuklemeFormunaGel(t, m, asil.RecoveryCode())
	duz := ansi.Strip(m.View())
	for _, s := range []string{"İki cihazda aynı şifre", "İki cihazda farklı şifre"} {
		if !strings.Contains(duz, s) {
			t.Fatalf("seçenek %q görünmeli:\n%s", s, duz)
		}
	}
	if m.restoreAyni {
		t.Fatal("varsayılan, bu cihaz için yeni şifre olmalı")
	}
	// İmleç şifre alanında başlar; yukarıdaki seçeneğe çıkılıp boşlukla seçilir.
	m = tusGir(t, m, tea.KeyMsg{Type: tea.KeyShiftTab}, tea.KeyMsg{Type: tea.KeySpace})
	if !m.restoreAyni {
		t.Fatal("boşluk, diğer cihazdaki şifre seçeneğini seçmeli")
	}
	if duz := ansi.Strip(m.View()); !strings.Contains(duz, "Diğer cihazdaki şifren") {
		t.Fatalf("alan etiketi diğer cihazdaki şifreyi sormalı:\n%s", duz)
	}
	m = tusGir(t, m, tusEnter)
	if m.restoreFocus != geriSifre {
		t.Fatal("seçenekte enter şifre alanına geçmeli")
	}

	m = tusGir(t, formuDoldur(m, "umut", "umut"), tusEnter)
	if m.stage != stageRestoreForm || !errors.Is(m.err, hesap.SifreKisa) {
		t.Fatalf("8 karakterden kısa reddedilmeli: %v", m.err)
	}
	m = tusGir(t, formuDoldur(m, "umut1995", "umut1995"), tusEnter)
	if m.stage != stageDone {
		t.Fatalf("diğer cihazdaki zayıf şifre kabul edilmeli: aşama %v, hata %v", m.stage, m.err)
	}
	if _, err := stdcrypto.LoadEncrypted(yol, "umut1995"); err != nil {
		t.Fatalf("kimlik diğer cihazdaki şifreyle açılmalı: %v", err)
	}
}
