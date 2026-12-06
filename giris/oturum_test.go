package giris

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

const testAnahtari = "test-anahtari-test-anahtari-test-anahtari"

// oturumCerezi, yanıttaki and_giris_oturum Set-Cookie satırıdır (yoksa boş).
func oturumCerezi(w *httptest.ResponseRecorder) string {
	for _, c := range w.Result().Header.Values("Set-Cookie") {
		if strings.HasPrefix(c, "and_giris_oturum=") {
			return c
		}
	}
	return ""
}

func oturumDegeri(w *httptest.ResponseRecorder) string {
	c := oturumCerezi(w)
	if c == "" {
		return ""
	}
	return strings.SplitN(strings.SplitN(c, ";", 2)[0], "=", 2)[1]
}

func cerezliIstek(deger string) *http.Request {
	r := httptest.NewRequest("GET", "https://ornek.com/hesap", nil)
	r.Header.Set("Cookie", "x=1; and_giris_oturum="+deger)
	return r
}

func testKimlikSub(t *testing.T) string {
	t.Helper()
	priv, _ := testKimlik()
	return base64.RawURLEncoding.EncodeToString(SiteAnahtari(priv, "ornek.com").Public().(ed25519.PublicKey))
}

func hazirOturumluSite(t *testing.T, f ...func(*Ayar)) *testSitesi {
	return yeniTestSitesi(t, append([]func(*Ayar){func(a *Ayar) { a.GirisYapildi = nil; a.OturumAnahtari = testAnahtari }}, f...)...)
}

func TestOturum_Hazir(t *testing.T) {
	s := hazirOturumluSite(t)
	ist, cerez, _ := s.baslat()
	w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": andBelgesi(t, ist, KanalYerel, t0)})
	if w.Code != 200 {
		t.Fatalf("doğrulama %d %s", w.Code, w.Body)
	}
	if c := oturumCerezi(w); !regexp.MustCompile(`^and_giris_oturum=[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax$`).MatchString(c) {
		t.Fatalf("oturum çerezi: %q", c)
	}
	deger := oturumDegeri(w)
	beklenen := Kullanici{Kimlik: testKimlikSub(t), Ad: "Umut", Kanal: KanalYerel}

	w = s.istek("GET", "/and-giris/ben", "", nil, "Cookie", "x=1; and_giris_oturum="+deger)
	var ben struct {
		Kullanici *Kullanici `json:"kullanici"`
	}
	json.Unmarshal(w.Body.Bytes(), &ben)
	if w.Code != 200 || ben.Kullanici == nil || *ben.Kullanici != beklenen || w.Header().Get("Cache-Control") != "no-store" ||
		w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("ben %d %s %v", w.Code, w.Body, w.Header())
	}
	if k, ok := s.h.Kullanicisi(cerezliIstek(deger)); !ok || k != beklenen {
		t.Fatalf("Kullanicisi = %+v, %v", k, ok)
	}

	// Değiştirilmiş, eksik ya da süresi geçmiş çerez kimseyi tanıtmaz.
	yuk, imza, _ := strings.Cut(deger, ".")
	ham, _ := base64.RawURLEncoding.DecodeString(yuk)
	var y map[string]any
	json.Unmarshal(ham, &y)
	y["kimlik"] = strings.Repeat("A", 43)
	ham, _ = json.Marshal(y)
	sahte := base64.RawURLEncoding.EncodeToString(ham) + "." + imza
	for _, c := range []string{sahte, yuk, yuk + ".", "bozuk", ""} {
		if k, ok := s.h.Kullanicisi(cerezliIstek(c)); ok {
			t.Errorf("%q kabul edildi: %+v", c, k)
		}
	}
	if w := s.istek("GET", "/and-giris/ben", "", nil, "Cookie", "and_giris_oturum="+sahte); strings.TrimSpace(w.Body.String()) != `{"kullanici":null}` {
		t.Errorf("sahte çerezle ben: %s", w.Body)
	}
	s.simdi = t0.Add(30*24*time.Hour - time.Second)
	if _, ok := s.h.Kullanicisi(cerezliIstek(deger)); !ok {
		t.Error("30 günden önce oturum geçerli olmalı")
	}
	s.simdi = t0.Add(30*24*time.Hour + time.Second)
	if _, ok := s.h.Kullanicisi(cerezliIstek(deger)); ok {
		t.Error("30 gün sonra oturum geçersiz olmalı")
	}
	s.simdi = t0

	// Çıkış: yalnızca POST, başka kökenden değil; ?sonra yalnızca bu sitenin yolu.
	if w := s.istek("GET", "/and-giris/cikis", "", nil); w.Code != 405 {
		t.Errorf("GET cikis %d", w.Code)
	}
	w = s.istek("POST", "/and-giris/cikis", "", nil, "Origin", "https://kotu.com", "Cookie", "and_giris_oturum="+deger)
	if w.Code != 403 || oturumCerezi(w) != "" {
		t.Errorf("başka kökenden çıkış %d %q", w.Code, oturumCerezi(w))
	}
	w = s.istek("POST", "/and-giris/cikis?sonra=%2Fhesap%3Fa%3D1", "", nil, "Origin", "https://ornek.com")
	if w.Code != 303 || w.Header().Get("Location") != "/hesap?a=1" ||
		oturumCerezi(w) != "and_giris_oturum=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax" {
		t.Errorf("çıkış %d %v", w.Code, w.Header())
	}
	for _, sonra := range []string{"//kotu.com", `/\kotu.com`, "https://kotu.com", "hesap", "/a\r\nX: y"} {
		w := s.istek("POST", "/and-giris/cikis?sonra="+url.QueryEscape(sonra), "", nil)
		if w.Code != 303 || w.Header().Get("Location") != "/" {
			t.Errorf("sonra=%q: %d %q", sonra, w.Code, w.Header().Get("Location"))
		}
	}
}

func TestOturum_KodlaGiristeDurumda(t *testing.T) {
	s := hazirOturumluSite(t)
	ist, cerez, _ := s.baslat()
	w := s.istek("POST", "/and-giris/yanit", "", map[string]string{"belge": andBelgesi(t, ist, KanalBaglanti, t0)})
	if w.Code != 200 || oturumCerezi(w) != "" {
		t.Fatalf("yanit %d, oturum çerezi %q (AND'ın isteğine verilmez)", w.Code, oturumCerezi(w))
	}
	w = s.istek("GET", "/and-giris/durum?id="+ist.ID, cerez, nil)
	k, ok := s.h.Kullanicisi(cerezliIstek(oturumDegeri(w)))
	if !ok || k.Kanal != KanalBaglanti {
		t.Fatalf("durum %s: %+v %v", w.Body, k, ok)
	}
}

func TestOturum_GirisYapildiIle(t *testing.T) {
	s := yeniTestSitesi(t)
	if w := s.istek("GET", "/and-giris/ben", "", nil); w.Code != 404 {
		t.Errorf("ben %d", w.Code)
	}
	if w := s.istek("POST", "/and-giris/cikis", "", nil); w.Code != 404 {
		t.Errorf("cikis %d", w.Code)
	}
	if _, ok := s.h.Kullanicisi(cerezliIstek("x")); ok {
		t.Error("hazır oturum kapalıyken kullanıcı var")
	}
	s2 := yeniTestSitesi(t, func(a *Ayar) { a.Oturum = true; a.OturumAnahtari = testAnahtari })
	ist, cerez, _ := s2.baslat()
	w := s2.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": andBelgesi(t, ist, KanalYerel, t0)})
	if w.Code != 200 || oturumCerezi(w) == "" || !strings.Contains(strings.Join(w.Result().Header.Values("Set-Cookie"), "\n"), "oturum=acik") {
		t.Fatalf("ikisi birden %d %v", w.Code, w.Result().Header.Values("Set-Cookie"))
	}
	s3 := yeniTestSitesi(t, func(a *Ayar) {
		a.Oturum = true
		a.OturumAnahtari = testAnahtari
		a.GirisYapildi = func(http.ResponseWriter, *http.Request, Kullanici) error { return errors.New("Kayıt kapalı.") }
	})
	ist, cerez, _ = s3.baslat()
	w = s3.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": andBelgesi(t, ist, KanalYerel, t0)})
	if w.Code != 403 || oturumCerezi(w) != "" {
		t.Fatalf("reddedilen giriş %d %q", w.Code, oturumCerezi(w))
	}
}

func TestOturum_Anahtar(t *testing.T) {
	cerezle := func(f ...func(*Ayar)) (string, string, *Site) {
		s := hazirOturumluSite(t, f...)
		ist, cerez, _ := s.baslat()
		w := s.istek("POST", "/and-giris/dogrula", cerez, map[string]string{"belge": andBelgesi(t, ist, KanalYerel, t0)})
		var sg struct {
			Oturum string `json:"oturum"`
		}
		json.Unmarshal(s.istek("GET", "/and-giris/saglik", "", nil).Body.Bytes(), &sg)
		return oturumDegeri(w), sg.Oturum, s.h
	}
	ortamsiz := func(a *Ayar) { a.OturumAnahtari = "" }

	t.Setenv("AND_GIRIS_ANAHTAR", "kisa")
	if _, err := Isleyici(Ayar{Koken: "https://ornek.com"}); err == nil || !strings.Contains(err.Error(), "AND_GIRIS_ANAHTAR") {
		t.Errorf("kısa ortam anahtarı: %v", err)
	}
	t.Setenv("AND_GIRIS_ANAHTAR", testAnahtari)
	a, durum, _ := cerezle(ortamsiz)
	_, _, b := cerezle(ortamsiz)
	if durum != "kalici" {
		t.Errorf("durum %q", durum)
	}
	if _, ok := b.Kullanicisi(cerezliIstek(a)); !ok {
		t.Error("AND_GIRIS_ANAHTAR paylaşılmalı")
	}
	c, _, _ := cerezle(func(a *Ayar) { a.OturumAnahtari = testAnahtari + "x" })
	if _, ok := b.Kullanicisi(cerezliIstek(c)); ok {
		t.Error("ayardaki anahtar ortamdakinden önce gelmeli")
	}
	baska, err := Isleyici(Ayar{Koken: "https://baska.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := baska.Kullanicisi(cerezliIstek(a)); ok {
		t.Error("anahtar başka kökende geçmemeli")
	}

	t.Setenv("AND_GIRIS_ANAHTAR", "")
	g1, durum, u1 := cerezle(ortamsiz)
	_, _, u2 := cerezle(ortamsiz)
	if durum != "gecici" {
		t.Errorf("durum %q", durum)
	}
	if _, ok := u1.Kullanicisi(cerezliIstek(g1)); !ok {
		t.Error("geçici anahtar kendi çerezini tanımalı")
	}
	if _, ok := u2.Kullanicisi(cerezliIstek(g1)); ok {
		t.Error("geçici anahtarlar birbirinin çerezini tanımamalı")
	}
}
