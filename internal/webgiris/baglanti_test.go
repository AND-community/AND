package webgiris

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/AND-community/AND/giris"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
)

// tlsSite, giris.Isleyici'yi TLS ile sunan sahte bir sitedir.
type tlsSite struct {
	ts       *httptest.Server
	girisler int
}

func yeniTLSSite(t *testing.T) *tlsSite {
	t.Helper()
	s := &tlsSite{}
	var h http.Handler
	s.ts = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.ServeHTTP(w, r) }))
	t.Cleanup(s.ts.Close)
	var err error
	h, err = giris.Isleyici(giris.Ayar{Koken: s.ts.URL, Ad: "TLS Site", Istenenler: []string{giris.IstenenAd},
		GirisYapildi: func(http.ResponseWriter, *http.Request, giris.Kullanici) error { s.girisler++; return nil }})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// baslat, siteye tarayıcı gibi girişi başlatır; istek ve çerez döner.
func (s *tlsSite) baslat(t *testing.T) (giris.Istek, *http.Cookie) {
	t.Helper()
	r, err := s.ts.Client().Post(s.ts.URL+"/and-giris/baslat", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var y struct {
		Istek giris.Istek `json:"istek"`
	}
	json.NewDecoder(r.Body).Decode(&y)
	for _, c := range r.Cookies() {
		if c.Name == "and_giris" {
			return y.Istek, c
		}
	}
	t.Fatal("çerez yok")
	return giris.Istek{}, nil
}

func (s *tlsSite) durum(t *testing.T, id string, c *http.Cookie) string {
	t.Helper()
	r, _ := http.NewRequest("GET", s.ts.URL+"/and-giris/durum?id="+id, nil)
	r.AddCookie(c)
	y, err := s.ts.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer y.Body.Close()
	var d struct {
		Durum string `json:"durum"`
	}
	json.NewDecoder(y.Body).Decode(&d)
	return d.Durum
}

// siteyeGuven, servisin ağ istemcisinin test sitesinin sertifikasına
// güvenmesini sağlar (adres denetimi yerinde kalır).
func siteyeGuven(s *testServisi, site *httptest.Server) {
	s.Servis.tlsAyar = site.Client().Transport.(*http.Transport).TLSClientConfig
}

func baglantiAdresi(site, kod, kesif string) string {
	q := url.Values{"site": {site}, "kod": {kod}}
	if kesif != "" {
		q.Set("kesif", kesif)
	}
	return "and://giris?" + q.Encode()
}

func TestBaglanti_Akis(t *testing.T) {
	site := yeniTLSSite(t)
	s := yeniTestServisi(t, true, Ayarlar{Acik: true, Gelistirici: true})
	siteyeGuven(s, site.ts)
	ist, cerez := site.baslat(t)
	hata := make(chan error, 1)
	go func() {
		hata <- s.BaglantiAc(context.Background(), baglantiAdresi(site.ts.URL, strings.ToLower(ist.Kod), ""))
	}()
	o := s.olayBekle()
	if o.Onay == nil || o.Onay.Kanal != giris.KanalBaglanti || o.Onay.Istek.ID != ist.ID {
		t.Fatalf("onay %+v", o)
	}
	if site.durum(t, ist.ID, cerez) != "bekliyor" {
		t.Error("onaydan önce tamamlandı")
	}
	s.Karar(o.Onay.ID, Secim{Onay: true, Ad: true})
	if b := s.olayBekle(); b.Bildirim == "" || b.Hata {
		t.Fatalf("sonuç bildirimi %+v", b)
	}
	if err := <-hata; err != nil {
		t.Fatal(err)
	}
	if d := site.durum(t, ist.ID, cerez); d != "tamam" || site.girisler != 1 {
		t.Fatalf("sitede durum %s, giriş %d", d, site.girisler)
	}
}

func TestBaglanti_Ret(t *testing.T) {
	site := yeniTLSSite(t)
	s := yeniTestServisi(t, true, Ayarlar{Acik: true, Gelistirici: true})
	siteyeGuven(s, site.ts)
	ist, cerez := site.baslat(t)
	hata := make(chan error, 1)
	go func() { hata <- s.BaglantiAc(context.Background(), baglantiAdresi(site.ts.URL, ist.Kod, "")) }()
	o := s.olayBekle()
	s.Karar(o.Onay.ID, Secim{Onay: false})
	if err := <-hata; err != nil {
		t.Fatal(err)
	}
	if d := site.durum(t, ist.ID, cerez); d != "bekliyor" {
		t.Errorf("reddedilen giriş %s", d)
	}
}

// Daha önce tarayıcının doğruladığı yerel yoldan girilmiş bir siteye bağlantı
// yoluyla (and:// ya da kod) istek gelirse onay bunu bildirir ve kullanıcı
// adres çubuğunu doğruladığını işaretlemeden onay kabul edilmez: taklit bir
// site, gerçek sitenin isteğini bu yoldan onaylatmaya çalışıyor olabilir.
func TestBaglanti_OnceYerelGirilenSite(t *testing.T) {
	site := yeniTLSSite(t)
	s := yeniTestServisi(t, true, Ayarlar{Acik: true, Gelistirici: true})
	siteyeGuven(s, site.ts)
	hata := make(chan error, 1)
	baglantiyla := func() (giris.Istek, *http.Cookie, Onay) {
		t.Helper()
		ist, cerez := site.baslat(t)
		go func() { hata <- s.BaglantiAc(context.Background(), baglantiAdresi(site.ts.URL, ist.Kod, "")) }()
		o := s.olayBekle()
		if o.Onay == nil || o.Onay.Kanal != giris.KanalBaglanti {
			t.Fatalf("onay %+v", o)
		}
		return ist, cerez, *o.Onay
	}
	bitir := func() {
		t.Helper()
		if b := s.olayBekle(); b.Bildirim == "" || b.Hata {
			t.Fatalf("sonuç bildirimi %+v", b)
		}
		if err := <-hata; err != nil {
			t.Fatal(err)
		}
	}

	// Yerel girişi olmayan site: uyarı yok, adres işareti gerekmez.
	_, _, o := baglantiyla()
	if o.OnceYerel {
		t.Fatal("yerel girişi olmayan site için uyarı")
	}
	if err := s.Karar(o.ID, Secim{Onay: true, Ad: true}); err != nil {
		t.Fatal(err)
	}
	bitir()
	if k := s.Siteler(); len(k) != 1 || k[0].Yerel {
		t.Fatalf("bağlantıyla giriş yerel sayıldı: %+v", k)
	}

	// Yerel köprüden giriş: köken tarayıcıdan doğrulandı.
	yist, _ := site.baslat(t)
	r, err := s.gonder(context.Background(), site.ts.URL, yist)
	if err != nil {
		t.Fatal(err)
	}
	yo := s.olayBekle()
	if yo.Onay == nil || yo.Onay.Kanal != giris.KanalYerel || yo.Onay.OnceYerel {
		t.Fatalf("yerel onay %+v", yo)
	}
	if err := s.Karar(yo.Onay.ID, Secim{Onay: true, Ad: true}); err != nil {
		t.Fatal(err)
	}
	if g := govdeJSON(t, r); g["belge"] == "" {
		t.Fatalf("yerel giriş %v", g)
	}
	if k := s.Siteler(); len(k) != 1 || !k[0].Yerel {
		t.Fatalf("yerel giriş kaydedilmedi: %+v", k)
	}
	if v, _ := os.ReadFile(filepath.Join(s.dir, sitelerDosyasi)); !strings.Contains(string(v), `"yerel": true`) {
		t.Errorf("giris_siteler.json yerel girişi tutmuyor: %s", v)
	}

	// Aynı siteye yeniden bağlantı yoluyla: uyarı var; adres işaretlenmeden
	// onay reddedilir ve onay açık kalır. Ret için işaret gerekmez.
	ist, cerez, o := baglantiyla()
	if !o.OnceYerel {
		t.Fatal("daha önce yerel girilen site için uyarı yok")
	}
	if err := s.Karar(o.ID, Secim{Onay: true, Ad: true}); !errors.Is(err, ErrAdresDogrulanmadi) {
		t.Fatalf("adres işaretlenmeden onay: %v", err)
	}
	if b := s.Bekleyenler(); len(b) != 1 || b[0].ID != o.ID || !b[0].OnceYerel {
		t.Fatalf("işaretsiz onay, onayı kapattı: %+v", b)
	}
	if err := s.Karar(o.ID, Secim{Onay: true, Ad: true, Adres: true}); err != nil {
		t.Fatal(err)
	}
	bitir()
	// Site girişi, tarayıcı durumu sorunca tamamlar: ilk girişte sorulmadı.
	if d := site.durum(t, ist.ID, cerez); d != "tamam" || site.girisler != 1 {
		t.Fatalf("sitede durum %s, giriş %d", d, site.girisler)
	}
	if k := s.Siteler(); len(k) != 1 || !k[0].Yerel {
		t.Fatalf("bağlantıyla giriş yerel işaretini sildi: %+v", k)
	}

	_, _, o = baglantiyla()
	if err := s.Karar(o.ID, Secim{Onay: false}); err != nil {
		t.Fatalf("ret için adres işareti istendi: %v", err)
	}
	if err := <-hata; err != nil {
		t.Fatal(err)
	}
}

func TestBaglanti_Kurallar(t *testing.T) {
	yonlendiren := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://baska.example/", http.StatusFound)
	}))
	defer yonlendiren.Close()
	buyuk := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(bytes.Repeat([]byte("a"), 65<<10))
	}))
	defer buyuk.Close()

	gel := yeniTestServisi(t, true, Ayarlar{Acik: true, Gelistirici: true})
	normal := yeniTestServisi(t, true)
	for _, v := range []struct {
		ad   string
		s    *testServisi
		site *httptest.Server
		link string
	}{
		{"keşif başka kökende", gel, nil, baglantiAdresi("https://a.example", "K7Q4-M2XD", "https://b.example/.well-known/and-giris.json")},
		{"http site, geliştirici kapalı", normal, nil, baglantiAdresi("http://localhost:3000", "K7Q4-M2XD", "")},
		{"yönlendirme", gel, yonlendiren, baglantiAdresi(yonlendiren.URL, "K7Q4-M2XD", "")},
		{"65 KB yanıt", gel, buyuk, baglantiAdresi(buyuk.URL, "K7Q4-M2XD", "")},
		{"özel ağ adresi", gel, nil, baglantiAdresi("https://10.0.0.1", "K7Q4-M2XD", "")},
		{"loopback, geliştirici kapalı", normal, buyuk, baglantiAdresi(buyuk.URL, "K7Q4-M2XD", "")},
	} {
		t.Run(v.ad, func(t *testing.T) {
			if v.site != nil {
				siteyeGuven(v.s, v.site)
			}
			ctx, iptal := context.WithTimeout(context.Background(), 5*time.Second)
			defer iptal()
			if err := v.s.BaglantiAc(ctx, v.link); err == nil {
				t.Error("hata bekleniyordu")
			}
			for {
				select {
				case o := <-v.s.Olaylar():
					if o.Onay != nil {
						t.Fatalf("onay penceresi açılmamalıydı: %+v", o)
					}
					continue
				default:
				}
				break
			}
		})
	}
}

func TestBaglanti_Ayristirma(t *testing.T) {
	s := yeniTestServisi(t, true)
	for _, l := range []string{
		"and://giris?site=https://ornek.com",
		"and://giris?site=ornek&kod=K7Q4-M2XD",
		"and://baska?site=https://ornek.com&kod=K7Q4-M2XD",
		"https://giris?site=https://ornek.com&kod=K7Q4-M2XD",
		"and://giris?site=https://ornek.com&kod=K7Q4-M2X",
	} {
		if _, err := baglantiAyristir(l, false); err == nil {
			t.Errorf("%s kabul edildi", l)
		}
	}
	b, err := baglantiAyristir("and://giris?site=https://Ornek.com/&kod=k7q4m2xd", false)
	if err != nil || b.koken != "https://ornek.com" || b.kod != "K7Q4M2XD" || b.kesif != "https://ornek.com/.well-known/and-giris.json" {
		t.Errorf("ayrıştırma %+v %v", b, err)
	}
	_ = s
}

func TestKodlaGiris_Adresler(t *testing.T) {
	for _, v := range []struct {
		adres        string
		gel          bool
		koken, kesif string
	}{
		{"ornek.com", false, "https://ornek.com", "https://ornek.com/.well-known/and-giris.json"},
		{"https://ornek.com/", false, "https://ornek.com", "https://ornek.com/.well-known/and-giris.json"},
		{"ornek.com/and-giris.php", false, "https://ornek.com", "https://ornek.com/and-giris.php?u=kesif"},
		{"ornek.com/wp-json/and-giris/v1", false, "https://ornek.com", "https://ornek.com/wp-json/and-giris/v1/kesif"},
		{"localhost:3000", true, "http://localhost:3000", "http://localhost:3000/.well-known/and-giris.json"},
	} {
		koken, kesif, err := adresCoz(v.adres, v.gel)
		if err != nil || koken != v.koken || kesif != v.kesif {
			t.Errorf("%s → %s %s %v", v.adres, koken, kesif, err)
		}
	}
	// Telefondan bilgisayardaki siteye "localhost" yazan kullanıcıya neden
	// olmadığı söylenir: localhost o cihazın kendisidir.
	if _, _, err := adresCoz("localhost:3000", false); err == nil || !strings.Contains(err.Error(), "bu cihazın kendisi") {
		t.Errorf("geliştirici kapalıyken localhost: %v", err)
	}
}

func TestDevir(t *testing.T) {
	s := yeniTestServisi(t, true)
	link := baglantiAdresi("https://10.0.0.1", "K7Q4-M2XD", "")
	if !Devret(s.dir, link) {
		t.Fatal("devir başarısız")
	}
	if o := s.olayBekle(); !o.Hata || o.Bildirim == "" {
		t.Errorf("devredilen bağlantı işlenmedi: %+v", o)
	}
	devirIstegi := func(anahtar, origin string) int {
		r, _ := http.NewRequest("POST", "http://127.0.0.1:"+strconv.Itoa(s.Port())+"/giris/v1/devir", strings.NewReader(`{"baglanti":"`+link+`"}`))
		r.Header.Set("X-AND-Devir", anahtar)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		y, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		y.Body.Close()
		return y.StatusCode
	}
	if k := devirIstegi("yanlis", ""); k != 403 {
		t.Errorf("yanlış anahtar %d", k)
	}
	icerik, _ := os.ReadFile(filepath.Join(s.dir, devirDosyasi))
	anahtar := strings.Fields(string(icerik))[1]
	if k := devirIstegi(anahtar, "https://kotu.com"); k != 403 {
		t.Errorf("Origin'li devir %d", k)
	}
	if Devret(t.TempDir(), link) {
		t.Error("çalışan AND yokken devir başarılı sayıldı")
	}
}

func TestBaglanti_KilitliyseBekler(t *testing.T) {
	site := yeniTLSSite(t)
	s := yeniTestServisi(t, false, Ayarlar{Acik: true, Gelistirici: true})
	siteyeGuven(s, site.ts)
	ist, _ := site.baslat(t)
	if err := s.BaglantiAc(context.Background(), baglantiAdresi(site.ts.URL, ist.Kod, "")); err != nil {
		t.Fatal(err)
	}
	olayYok(t, s)
	id := yeniKimlik(t)
	s.KimlikAyarla(id)
	if o := s.olayBekle(); o.Onay == nil {
		t.Fatalf("kilit açılınca onay bekleniyordu: %+v", o)
	}
}

func yeniKimlik(t *testing.T) *stdcrypto.Identity {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName("Umut")
	return id
}
