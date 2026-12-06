package giris

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// testSitesi, giris.Isleyici'yi bir test sitesi olarak kurar; girişler
// girisler'e yazılır.
type testSitesi struct {
	t        *testing.T
	h        *Site
	girisler []Kullanici
	simdi    time.Time
}

func yeniTestSitesi(t *testing.T, f ...func(*Ayar)) *testSitesi {
	t.Helper()
	s := &testSitesi{t: t, simdi: t0}
	a := Ayar{Koken: "https://ornek.com", Ad: "Örnek", Istenenler: []string{IstenenAd},
		Saat: func() time.Time { return s.simdi },
		GirisYapildi: func(w http.ResponseWriter, r *http.Request, k Kullanici) error {
			s.girisler = append(s.girisler, k)
			http.SetCookie(w, &http.Cookie{Name: "oturum", Value: "acik"})
			return nil
		}}
	for _, g := range f {
		g(&a)
	}
	h, err := Isleyici(a)
	if err != nil {
		t.Fatal(err)
	}
	s.h = h
	return s
}

// istek, siteye bir istek yapar; cerez boş değilse and_giris çerezi eklenir.
func (s *testSitesi) istek(yontem, yol, cerez string, govde any, basliklar ...string) *httptest.ResponseRecorder {
	s.t.Helper()
	var b []byte
	if govde != nil {
		b, _ = json.Marshal(govde)
	}
	r := httptest.NewRequest(yontem, "https://ornek.com"+yol, bytes.NewReader(b))
	r.RemoteAddr = "203.0.113.7:5555"
	if govde != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if cerez != "" {
		r.AddCookie(&http.Cookie{Name: "and_giris", Value: cerez})
	}
	for i := 0; i+1 < len(basliklar); i += 2 {
		if basliklar[i] == "Host" {
			r.Host = basliklar[i+1]
		} else {
			r.Header.Set(basliklar[i], basliklar[i+1])
		}
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, r)
	return w
}

type baslatYaniti struct {
	Istek     Istek  `json:"istek"`
	Kesif     string `json:"kesif"`
	KesifYolu string `json:"kesif_yolu"`
}

// baslat, girişi başlatır ve isteği ve tarayıcı çerezini döndürür.
func (s *testSitesi) baslat(basliklar ...string) (Istek, string, baslatYaniti) {
	s.t.Helper()
	w := s.istek("POST", "/and-giris/baslat", "", map[string]any{}, basliklar...)
	if w.Code != 200 {
		s.t.Fatalf("baslat %d: %s", w.Code, w.Body)
	}
	var y baslatYaniti
	if err := json.Unmarshal(w.Body.Bytes(), &y); err != nil {
		s.t.Fatal(err)
	}
	var cerez string
	for _, c := range w.Result().Cookies() {
		if c.Name == "and_giris" {
			cerez = c.Value
			if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || !c.Secure {
				s.t.Errorf("çerez özellikleri: %+v", c)
			}
		}
	}
	if cerez == "" {
		s.t.Fatal("and_giris çerezi yok")
	}
	return y.Istek, cerez, y
}

func hataKoduOku(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var h struct {
		Hata string `json:"hata"`
	}
	json.Unmarshal(w.Body.Bytes(), &h)
	return h.Hata
}

func andBelgesi(t *testing.T, ist Istek, kanal string, simdi time.Time) string {
	t.Helper()
	priv, peer := testKimlik()
	b, err := BelgeUret(priv, peer, "Umut", ist, kanal, Paylasim{Ad: true}, simdi)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestIsleyici_Yerel(t *testing.T) {
	s := yeniTestSitesi(t)
	ist, cerez, _ := s.baslat()
	belge := andBelgesi(t, ist, KanalYerel, t0)

	if w := s.istek("POST", "/and-giris/dogrula", "", map[string]string{"belge": belge}); w.Code != 403 || hataKoduOku(t, w) != "cerez" {
		t.Errorf("çerezsiz doğrulama %d %s", w.Code, w.Body)
	}
	w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": belge})
	if w.Code != 200 || len(s.girisler) != 1 || s.girisler[0].Ad != "Umut" || s.girisler[0].Kanal != KanalYerel {
		t.Fatalf("doğrulama %d %s, girişler %+v", w.Code, w.Body, s.girisler)
	}
	if !strings.Contains(w.Header().Get("Set-Cookie"), "oturum=acik") {
		t.Error("site kendi oturum çerezini koyamadı")
	}
	if w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": belge}); w.Code != 400 || hataKoduOku(t, w) != "istek" {
		t.Errorf("tekrar oynatma %d %s", w.Code, w.Body)
	}
	if len(s.girisler) != 1 {
		t.Errorf("giriş %d kez yapıldı", len(s.girisler))
	}
}

func TestIsleyici_Baglanti(t *testing.T) {
	s := yeniTestSitesi(t)
	ist, cerez, _ := s.baslat()
	w := s.istek("GET", "/and-giris/istek?kod="+url.QueryEscape(strings.ToLower(ist.Kod)), "", nil)
	if w.Code != 200 {
		t.Fatalf("istek?kod %d %s", w.Code, w.Body)
	}
	var alinan struct {
		Istek Istek `json:"istek"`
	}
	json.Unmarshal(w.Body.Bytes(), &alinan)
	if alinan.Istek.ID != ist.ID || alinan.Istek.Nonce != ist.Nonce {
		t.Fatalf("alınan istek %+v", alinan.Istek)
	}
	if w := s.istek("GET", "/and-giris/durum?id="+ist.ID, cerez, nil); !strings.Contains(w.Body.String(), `"bekliyor"`) {
		t.Errorf("onaydan önce durum %s", w.Body)
	}
	belge := andBelgesi(t, alinan.Istek, KanalBaglanti, t0)
	if w := s.istek("POST", "/and-giris/yanit", "", map[string]string{"belge": belge}); w.Code != 200 {
		t.Fatalf("yanit %d %s", w.Code, w.Body)
	}
	if len(s.girisler) != 0 {
		t.Fatal("giriş AND'ın isteğinde yapılmamalı")
	}
	if w := s.istek("GET", "/and-giris/durum?id="+ist.ID, "baska-tarayici", nil); w.Code != 403 {
		t.Errorf("başka tarayıcı durumu %d %s", w.Code, w.Body)
	}
	w = s.istek("GET", "/and-giris/durum?id="+ist.ID, cerez, nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"tamam"`) || len(s.girisler) != 1 || s.girisler[0].Kanal != KanalBaglanti {
		t.Fatalf("durum %d %s, girişler %+v", w.Code, w.Body, s.girisler)
	}
	if w := s.istek("GET", "/and-giris/istek?kod="+ist.Kod, "", nil); w.Code != 404 {
		t.Errorf("kullanılmış isteğin kodu %d", w.Code)
	}
	// Süresi dolan istek.
	ist2, cerez2, _ := s.baslat()
	s.simdi = t0.Add(12 * time.Minute)
	if w := s.istek("GET", "/and-giris/durum?id="+ist2.ID, cerez2, nil); !strings.Contains(w.Body.String(), `"suresi_doldu"`) {
		t.Errorf("süresi dolan durum %s", w.Body)
	}
}

func TestIsleyici_KodSiniri(t *testing.T) {
	s := yeniTestSitesi(t)
	ist, _, _ := s.baslat()
	for i := 1; i <= 6; i++ {
		w := s.istek("GET", "/and-giris/istek?kod="+ist.Kod, "", nil)
		if i <= 5 && w.Code != 200 {
			t.Fatalf("%d. getirme %d", i, w.Code)
		}
		if i == 6 && (w.Code != 429 || hataKoduOku(t, w) != "sinir") {
			t.Fatalf("6. getirme %d %s", w.Code, w.Body)
		}
	}
	// IP başına: dakikada 30 kod sorgusu.
	s2 := yeniTestSitesi(t)
	for i := 1; i <= 31; i++ {
		w := s2.istek("GET", "/and-giris/istek?kod=0000-0000", "", nil)
		if i <= 30 && w.Code != 404 {
			t.Fatalf("%d. yanlış kod %d", i, w.Code)
		}
		if i == 31 && w.Code != 429 {
			t.Fatalf("31. yanlış kod %d", w.Code)
		}
	}
}

func TestIsleyici_KesifVeSaglik(t *testing.T) {
	s := yeniTestSitesi(t)
	w := s.istek("GET", "/.well-known/and-giris.json", "", nil)
	var k struct {
		Surum       int    `json:"surum"`
		Ad          string `json:"ad"`
		IstekAdresi string `json:"istek_adresi"`
		YanitAdresi string `json:"yanit_adresi"`
	}
	json.Unmarshal(w.Body.Bytes(), &k)
	if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "*" || k.Surum != 1 ||
		k.YanitAdresi != "https://ornek.com/and-giris/yanit" || k.IstekAdresi != "https://ornek.com/and-giris/istek" || k.Ad != "Örnek" {
		t.Errorf("keşif %d %s %s", w.Code, w.Header(), w.Body)
	}
	w = s.istek("GET", "/and-giris/saglik", "", nil)
	var sg struct {
		Surum  int    `json:"surum"`
		Koken  string `json:"koken"`
		Alan   string `json:"alan"`
		Saat   int64  `json:"saat"`
		Kesif  bool   `json:"kesif"`
		Oturum string `json:"oturum"`
	}
	json.Unmarshal(w.Body.Bytes(), &sg)
	if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "*" || sg.Surum != 1 || sg.Koken != "https://ornek.com" ||
		sg.Alan != "ornek.com" || sg.Saat != t0.Unix() || !sg.Kesif || sg.Oturum != "yok" {
		t.Errorf("sağlık %d %s", w.Code, w.Body)
	}
	_, _, by := s.baslat()
	if by.Kesif != "https://ornek.com/.well-known/and-giris.json" || by.KesifYolu != "ornek.com" {
		t.Errorf("baslat keşif %+v", by)
	}
	if w := s.istek("GET", "/baska", "", nil); w.Code != 404 {
		t.Errorf("bilinmeyen yol %d", w.Code)
	}
}

// TestIsleyici_HostYokSayilir: ters vekil arkasında Host başlığı farklı olsa
// da köken yalnızca ayardan gelir.
func TestIsleyici_HostYokSayilir(t *testing.T) {
	s := yeniTestSitesi(t)
	ist, cerez, by := s.baslat("Host", "ic-sunucu:8080", "X-Forwarded-Host", "kotu.com")
	if ist.Koken != "https://ornek.com" || by.Kesif != "https://ornek.com/.well-known/and-giris.json" {
		t.Fatalf("köken istekten alındı: %+v %+v", ist, by)
	}
	belge := andBelgesi(t, ist, KanalYerel, t0)
	if w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": belge}, "Host", "ic-sunucu:8080"); w.Code != 200 {
		t.Fatalf("doğrulama %d %s", w.Code, w.Body)
	}
}

func TestIsleyici_YanlisAyar(t *testing.T) {
	gir := func(http.ResponseWriter, *http.Request, Kullanici) error { return nil }
	for _, v := range []struct {
		ayar  Ayar
		ileti string
	}{
		{Ayar{Koken: "http://ornek.com", GirisYapildi: gir}, "https"},
		{Ayar{Koken: "https://ornek.com", OturumAnahtari: "kisa"}, "OturumAnahtari"},
		{Ayar{Koken: "https://ornek.com", Alan: "baska.com", GirisYapildi: gir}, "alan"},
		{Ayar{Koken: "https://ornek.com", Istenenler: []string{"eposta"}, GirisYapildi: gir}, "eposta"},
		{Ayar{Koken: "https://ornek.com", Onek: "and-giris/", GirisYapildi: gir}, "Onek"},
	} {
		_, err := Isleyici(v.ayar)
		if err == nil || !strings.Contains(err.Error(), v.ileti) {
			t.Errorf("%+v: %v (beklenen ileti %q)", v.ayar, err, v.ileti)
		}
	}
	if _, err := Isleyici(Ayar{Koken: "http://localhost:3000", Gelistirici: true, GirisYapildi: gir}); err != nil {
		t.Errorf("geliştirici kipinde localhost: %v", err)
	}
}

// TestIsleyici_SaatKaymasi (Review Focus 1): kullanıcının saati kaymışsa
// hata kodu "saat"tir.
func TestIsleyici_SaatKaymasi(t *testing.T) {
	s := yeniTestSitesi(t)
	ist, cerez, _ := s.baslat()
	belge := andBelgesi(t, ist, KanalYerel, t0.Add(-5*time.Minute))
	if w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": belge}); w.Code != 400 || hataKoduOku(t, w) != "saat" {
		t.Errorf("saat kayması %d %s", w.Code, w.Body)
	}
}

// TestIsleyici_IkiSekme: aynı tarayıcıdan iki giriş başlatılırsa çerez
// paylaşılır; ikisi de tamamlanabilir.
func TestIsleyici_IkiSekme(t *testing.T) {
	s := yeniTestSitesi(t)
	ist1, cerez, _ := s.baslat()
	w := s.istek("POST", "/and-giris/baslat", cerez, map[string]any{})
	var y baslatYaniti
	json.Unmarshal(w.Body.Bytes(), &y)
	for _, c := range w.Result().Cookies() {
		if c.Name == "and_giris" && c.Value != cerez {
			t.Error("ikinci sekme çerezi değiştirdi")
		}
	}
	for _, ist := range []Istek{ist1, y.Istek} {
		if w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": andBelgesi(t, ist, KanalYerel, t0)}); w.Code != 200 {
			t.Errorf("sekme doğrulaması %d %s", w.Code, w.Body)
		}
	}
}
