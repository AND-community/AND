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
	eklentiler, fabrikalar := mobilGomuluEklentiler()
	if len(eklentiler) != 1 || eklentiler[0].Name() != "ozel_chat" {
		t.Fatalf("yalnızca ozel_chat gömülü eklentisi beklenirdi, gelen: %+v", eklentiler)
	}
	for _, e := range eklentiler {
		f, ok := fabrikalar[e.Name()]
		if !ok || f == nil {
			t.Fatalf("%s için gömülü fabrika yok", e.Name())
		}
		ekran := f(nil, "").Arayuz()
		if ekran.Baslik == "" || ekran.Govde == nil {
			t.Fatalf("%s geçerli bir başlangıç ekranı üretmedi: %+v", e.Name(), ekran)
		}
		arayuztest.Denetle(t, ekran)
	}
}

func TestMobilDMDiyalogHatasi(t *testing.T) {
	s := arayuztest.Yeni(yeniMobilDMModel(nil))
	s.Tikla("yeni")
	if s.Ekran().Diyalog == nil {
		t.Fatal("yeni DM diyaloğu açılmadı")
	}
	s.FormGonder("yeniDMForm", map[string]string{"peer": "gecersiz-id"})
	ekran := s.Ekran()
	if ekran.Diyalog == nil {
		t.Fatal("geçersiz Peer ID gönderilince diyalog kapanmamalı")
	}
	girdi, ok := arayuztest.Bul(ekran, "peer")
	if !ok || girdi.Hata == "" {
		t.Fatalf("diyalog içindeki peer alanında hata gösterilmeli, gelen: %+v", girdi)
	}
	arayuztest.Denetle(t, ekran)
}
