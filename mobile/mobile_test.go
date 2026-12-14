package mobile

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/lucian95511/and/arayuz/arayuztest"
)

type testDurumDinleyici struct {
	mu       sync.Mutex
	asamalar []string
}

func (d *testDurumDinleyici) DurumDegisti(asama string, _ int, _ int) {
	d.mu.Lock()
	d.asamalar = append(d.asamalar, asama)
	d.mu.Unlock()
}

type testBildirimDinleyici struct{}

func (testBildirimDinleyici) BildirimGoster(_, _, _, _, _, _, _ string, _ int) {}

func TestBaslatVeKapat(t *testing.T) {
	if _, err := Baslat("", nil, nil); err == nil {
		t.Fatal("boş veri dizini reddedilmeli")
	}

	dd := &testDurumDinleyici{}
	dugum, err := Baslat(t.TempDir(), testBildirimDinleyici{}, dd)
	if err != nil {
		t.Fatalf("Baslat: %v", err)
	}
	defer dugum.Kapat()

	adres := dugum.AcilisAdresi()
	if !strings.HasPrefix(adres, "http://127.0.0.1:") || !strings.Contains(adres, "/ac?kod=") {
		t.Fatalf("beklenmeyen açılış adresi: %q", adres)
	}
	if dugum.Adres() == "" {
		t.Fatal("Adres boş olmamalı")
	}

	var durum struct {
		Asama string `json:"asama"`
	}
	if err := json.Unmarshal([]byte(dugum.DurumJSON()), &durum); err != nil {
		t.Fatalf("DurumJSON: %v", err)
	}
	if durum.Asama != "giris" {
		t.Fatalf("ilk aşama 'giris' olmalı, gelen: %q", durum.Asama)
	}

	dugum.Kapat()
	// İkinci kez Kapat çağırmak güvenli olmalı.
	dugum.Kapat()

	dd.mu.Lock()
	defer dd.mu.Unlock()
	if len(dd.asamalar) < 2 || dd.asamalar[0] != "giris" || dd.asamalar[len(dd.asamalar)-1] != "kapandi" {
		t.Fatalf("beklenen durum geçişleri (giris -> kapandi), gelen: %v", dd.asamalar)
	}
}

func TestGomuluMobilEklentilerTanimli(t *testing.T) {
	dir := t.TempDir()
	eklentiler, katalog, fabrikalar := mobilGomuluEklentiler(dir)
	if len(eklentiler) != 0 {
		t.Fatalf("eklenti kurulmadan gömülü kurulu listesi boş olmalı, gelen: %+v", eklentiler)
	}
	// DeltaX ayrı depodadır; yalnızca "deltax" etiketiyle derlenince katılır
	// (bkz. eklentiler_deltax.go).
	if len(katalog) != len(mobilGomuluListesi) || len(fabrikalar) != len(mobilGomuluListesi) {
		t.Fatalf("mobil resmi katalog ve fabrika sayısı %d olmalı, gelen: %d / %d", len(mobilGomuluListesi), len(katalog), len(fabrikalar))
	}
	for _, ad := range []string{"admin", "gazetez", "ozel_chat", "site"} {
		if fabrikalar[ad] == nil {
			t.Errorf("%s mobil katalogda yok", ad)
		}
	}
}

func TestMobilOzelChatYeniDiyalogAcilir(t *testing.T) {
	f := mobilGomuluListesi[2].fabrika // ozel_chat
	s := arayuztest.Yeni(f(nil, t.TempDir()))
	s.Tikla("yeniKonusma")
	if s.Ekran().Diyalog == nil {
		t.Fatal("yeni konuşma diyaloğu açılmadı")
	}
	arayuztest.Denetle(t, s.Ekran())
}
