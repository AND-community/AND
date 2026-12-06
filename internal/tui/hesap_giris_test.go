package tui

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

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
