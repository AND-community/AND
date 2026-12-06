package giris

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Bellek deposu sınırsız büyümez: en eski kayıtlar düşer.
func TestBellekDepo_Sinir(t *testing.T) {
	d := BellekDepo().(*bellekDepo)
	for i := 0; i <= bellekDepoSiniri; i++ {
		d.Kaydet(Kayit{Istek: Istek{ID: fmt.Sprintf("id-%06d", i), Kod: fmt.Sprintf("%04d-%04d", i/10000, i%10000)}, Durum: DurumBekliyor})
	}
	if len(d.idIle) != bellekDepoSiniri || len(d.kodIle) != bellekDepoSiniri {
		t.Fatalf("kayıt %d, kod %d; sınır %d", len(d.idIle), len(d.kodIle), bellekDepoSiniri)
	}
	if _, ok := d.ID("id-000000"); ok {
		t.Error("en eski kayıt düşmeliydi")
	}
	if _, ok := d.ID(fmt.Sprintf("id-%06d", bellekDepoSiniri)); !ok {
		t.Error("en yeni kayıt kalmalı")
	}
}

// IP sayaçları dakikası geçince silinir; IPv6 adresleri /64 ağına göre sayılır.
func TestIsleyici_IPSayaclari(t *testing.T) {
	s := yeniTestSitesi(t)
	for i := 0; i < 50; i++ {
		r := httptest.NewRequest("GET", "https://ornek.com/and-giris/istek?kod=0000-0000", nil)
		r.RemoteAddr = fmt.Sprintf("198.51.100.%d:1000", i)
		s.h.ServeHTTP(httptest.NewRecorder(), r)
	}
	s.simdi = s.simdi.Add(2 * time.Minute)
	s.istek("GET", "/and-giris/istek?kod=0000-0000", "", nil)
	s.h.ipMu.Lock()
	n := len(s.h.ipler)
	s.h.ipMu.Unlock()
	if n != 1 {
		t.Errorf("eski IP sayaçları silinmedi: %d", n)
	}
	s2 := yeniTestSitesi(t)
	son := 0
	for i := 1; i <= ipDakikaSiniri+1; i++ {
		r := httptest.NewRequest("GET", "https://ornek.com/and-giris/istek?kod=0000-0000", nil)
		r.RemoteAddr = fmt.Sprintf("[2001:db8:1:2::%x]:1000", i)
		w := httptest.NewRecorder()
		s2.h.ServeHTTP(w, r)
		son = w.Code
	}
	if son != 429 {
		t.Errorf("aynı /64'ten %d. sorgu %d; 429 bekleniyordu", ipDakikaSiniri+1, son)
	}
}

// yavasDepo, okumayı geciktirerek eşzamanlı isteklerin yarışını görünür kılar.
type yavasDepo struct{ Depo }

func (d yavasDepo) ID(id string) (Kayit, bool) {
	time.Sleep(20 * time.Millisecond)
	return d.Depo.ID(id)
}

// Aynı istek iki kez giriş yaptıramaz: eşzamanlı durum yoklamalarından
// yalnızca biri girişi tamamlar.
func TestIsleyici_CiftKullanimYarisi(t *testing.T) {
	var mu sync.Mutex
	girisler := 0
	s := yeniTestSitesi(t, func(a *Ayar) {
		a.Depo = yavasDepo{BellekDepo()}
		a.GirisYapildi = func(http.ResponseWriter, *http.Request, Kullanici) error {
			mu.Lock()
			girisler++
			mu.Unlock()
			return nil
		}
	})
	ist, cerez, _ := s.baslat()
	if w := s.istek("POST", "/and-giris/yanit", "", map[string]string{"belge": andBelgesi(t, ist, KanalBaglanti, s.simdi)}); w.Code != 200 {
		t.Fatalf("yanit %d %s", w.Code, w.Body)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := httptest.NewRequest("GET", "https://ornek.com/and-giris/durum?id="+ist.ID, nil)
			r.AddCookie(&http.Cookie{Name: "and_giris", Value: cerez})
			s.h.ServeHTTP(httptest.NewRecorder(), r)
		}()
	}
	wg.Wait()
	if girisler != 1 {
		t.Errorf("durum yarışı: %d giriş", girisler)
	}

	girisler = 0
	ist, cerez, _ = s.baslat()
	belge := andBelgesi(t, ist, KanalYerel, s.simdi)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := httptest.NewRequest("POST", "https://ornek.com/and-giris/dogrula", strings.NewReader(`{"belge":"`+belge+`"}`))
			r.AddCookie(&http.Cookie{Name: "and_giris", Value: cerez})
			s.h.ServeHTTP(httptest.NewRecorder(), r)
		}()
	}
	wg.Wait()
	if girisler != 1 {
		t.Errorf("dogrula yarışı: %d giriş", girisler)
	}
}

// Tarayıcıdan gelen yazma istekleri başka bir siteden yapılamaz.
func TestIsleyici_OriginDenetimi(t *testing.T) {
	s := yeniTestSitesi(t)
	if w := s.istek("POST", "/and-giris/baslat", "", map[string]any{}, "Origin", "https://kotu.com"); w.Code != 403 || hataKoduOku(t, w) != "koken" {
		t.Errorf("başka kökenden baslat %d %s", w.Code, w.Body)
	}
	s.baslat("Origin", "https://ornek.com")
	ist, cerez, _ := s.baslat()
	belge := andBelgesi(t, ist, KanalYerel, s.simdi)
	if w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": belge}, "Origin", "https://kotu.com"); w.Code != 403 || hataKoduOku(t, w) != "koken" {
		t.Errorf("başka kökenden dogrula %d %s", w.Code, w.Body)
	}
	if len(s.girisler) != 0 {
		t.Error("başka kökenden giriş yapıldı")
	}
	if w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": belge}, "Origin", "https://ornek.com"); w.Code != 200 {
		t.Errorf("aynı kökenden dogrula %d %s", w.Code, w.Body)
	}
}

type bozukDepo struct{ Depo }

func (bozukDepo) Kaydet(Kayit) error {
	return errors.New("dial tcp 10.0.0.5:6379: parola=gizli123")
}

// Beklenmeyen hatanın ayrıntısı (sunucu adresleri, yollar) yanıtta dönmez;
// JSON yanıtları türü tahmin edilmeden okunur.
func TestIsleyici_GenelHataVeBasliklar(t *testing.T) {
	s := yeniTestSitesi(t, func(a *Ayar) { a.Depo = bozukDepo{BellekDepo()} })
	w := s.istek("POST", "/and-giris/baslat", "", map[string]any{})
	if w.Code != 500 || strings.Contains(w.Body.String(), "gizli123") || strings.Contains(w.Body.String(), "10.0.0.5") {
		t.Errorf("iç hata sızdı: %d %s", w.Code, w.Body)
	}
	for _, yol := range []string{"/and-giris/saglik", "/.well-known/and-giris.json", "/and-giris/durum?id=yok"} {
		if w := s.istek("GET", yol, "", nil); w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: nosniff yok", yol)
		}
	}
}
