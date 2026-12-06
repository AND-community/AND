package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/hesap"
)

// hesapSekmesiAc, Ayarlar › Hesap'ı açar; kimlik veri dizinine
// "eski-sifre-42" ile kaydedilir.
func hesapSekmesiAc(t *testing.T) appModel {
	t.Helper()
	m := dilTestModeli(t, 100, 40)
	if err := m.identity.SaveEncrypted(filepath.Join(m.dataDir, "identity.dat"), "eski-sifre-42"); err != nil {
		t.Fatal(err)
	}
	m.screen = screenSettings
	m.settingsTab, m.settingsIdx = settingsHesap, 0
	m.syncSettingsVP()
	return m
}

// TestAyarlar_HesapSekmesi: sekme adı, kimliği, bu cihazı ve bağlı
// cihazları gösterir; u + e bir cihazı listeden kaldırır.
func TestAyarlar_HesapSekmesi(t *testing.T) {
	m := hesapSekmesiAc(t)
	if err := hesap.CihazEkle(m.dataDir, hesap.Cihaz{ID: "c1", Ad: "Pixel 8", Zaman: time.Now().Add(-time.Hour), Yon: hesap.YonBuradan}); err != nil {
		t.Fatal(err)
	}
	m.syncSettingsVP()
	duz := ansi.Strip(m.View())
	for _, beklenen := range []string{"Hesap", "alice", KisaKimlik(m.identity), "Şifreyi değiştir", "Cihazlar", "Pixel 8", "Cihaz ekle"} {
		if !strings.Contains(duz, beklenen) {
			t.Fatalf("sekmede %q yok:\n%s", beklenen, duz)
		}
	}
	m = tusla(t, m, "down", "u")
	if duz := ansi.Strip(m.View()); !strings.Contains(duz, "Pixel 8 listeden kaldırılsın mı?") {
		t.Fatalf("kaldırma onayı sorulmalı:\n%s", duz)
	}
	m = tusla(t, m, "e")
	if l := hesap.CihazlarOku(m.dataDir); len(l) != 0 {
		t.Fatalf("cihaz listeden kaldırılmalı: %v", l)
	}
	if m.screen != screenSettings {
		t.Fatal("ayarlarda kalınmalı")
	}
}

// TestAyarlar_HesapSifreDegistir: enter şifre formunu açar; yazılan h/l
// sekme değiştirmez; yanlış mevcut şifre ve zayıf yeni şifre reddedilir;
// doğrusuyla dosya yeni şifreyle açılır.
func TestAyarlar_HesapSifreDegistir(t *testing.T) {
	m := hesapSekmesiAc(t)
	yol := filepath.Join(m.dataDir, "identity.dat")
	m = tusla(t, m, "enter")
	if !m.hsSifreFormu {
		t.Fatal("enter şifre formunu açmalı")
	}
	doldur := func(m appModel, eski, yeni, tekrar string) appModel {
		m = tusla(t, m, eski, "enter", yeni, "enter", tekrar)
		return tusla(t, m, "enter")
	}

	m = doldur(m, "yanlis-hl", "Yeni-Sifre-2026!", "Yeni-Sifre-2026!")
	if m.settingsTab != settingsHesap || !m.hsNotHata || !strings.Contains(m.hsNot, "mevcut şifre yanlış") {
		t.Fatalf("yanlış mevcut şifre söylenmeli: sekme %d, not %q", m.settingsTab, m.hsNot)
	}
	if _, err := stdcrypto.LoadEncrypted(yol, "eski-sifre-42"); err != nil {
		t.Fatal("yanlış denemede dosyaya dokunulmamalı")
	}

	m = doldur(m, "eski-sifre-42", "12345678", "12345678")
	if !m.hsNotHata || !m.hsSifreFormu {
		t.Fatalf("zayıf şifre reddedilmeli, not %q", m.hsNot)
	}

	m = doldur(m, "eski-sifre-42", "Yeni-Sifre-2026!", "Yeni-Sifre-2026!")
	if m.hsNotHata || m.hsSifreFormu {
		t.Fatalf("şifre değişmeli, form kapanmalı: not %q", m.hsNot)
	}
	if _, err := stdcrypto.LoadEncrypted(yol, "Yeni-Sifre-2026!"); err != nil {
		t.Fatalf("dosya yeni şifreyle açılmalı: %v", err)
	}
	if hesap.YeniBekletme(m.dataDir).Kalan() != 0 {
		t.Fatal("doğru şifreden sonra bekletme sıfırlanmalı")
	}
}

// TestAyarlar_HesapSifreBekletme: çok sayıda yanlış mevcut şifreden sonra
// bekletilir (kilit açmayla ortak sayaç).
func TestAyarlar_HesapSifreBekletme(t *testing.T) {
	m := hesapSekmesiAc(t)
	m = tusla(t, m, "enter")
	for range 4 {
		// Hatadan sonra form açık kalır, alanlar boşalır, imleç ilk alana döner.
		m = tusla(t, m, "yanlis", "enter", "Yeni-Sifre-2026!", "enter", "Yeni-Sifre-2026!", "enter")
		if !m.hsSifreFormu {
			t.Fatal("hatadan sonra form açık kalmalı")
		}
	}
	if !strings.Contains(m.hsNot, "sonra tekrar dene") {
		t.Fatalf("bekleme süresi söylenmeli: %q", m.hsNot)
	}
	if hesap.YeniBekletme(m.dataDir).Kalan() <= 0 {
		t.Fatal("bekletme kaydedilmeli")
	}
}

// TestAyarlar_HesapCihazAdiKacisDizisi: listedeki cihaz adı (dosyadan
// gelir) terminale kaçış dizisi olarak yazılmaz.
func TestAyarlar_HesapCihazAdiKacisDizisi(t *testing.T) {
	m := hesapSekmesiAc(t)
	if err := hesap.CihazEkle(m.dataDir, hesap.Cihaz{ID: "c1", Ad: "Kotu\x1b[2JCihaz", Zaman: time.Now(), Yon: hesap.YonBuraya}); err != nil {
		t.Fatal(err)
	}
	m.syncSettingsVP()
	if v := m.View(); strings.Contains(v, "\x1b[2J") || !strings.Contains(ansi.Strip(v), "Kotu") {
		t.Fatalf("cihaz adı arındırılmalı:\n%q", ansi.Strip(v))
	}
}
