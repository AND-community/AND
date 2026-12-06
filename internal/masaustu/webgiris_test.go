package masaustu

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	agiris "github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/internal/bildirim"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/webgiris"
)

func bosPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// webGirisli, AND ile Giriş servisi çalışan bir masaüstü denemesi kurar.
func webGirisli(t *testing.T) (*deneme, *webgiris.Servis) {
	t.Helper()
	d := yeniDeneme(t)
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName("Deniz")
	s, err := webgiris.Yeni(t.TempDir(), "test", bosPort(t), bosPort(t), bosPort(t))
	if err != nil {
		t.Fatal(err)
	}
	s.KimlikAyarla(id)
	ctx, iptal := context.WithCancel(context.Background())
	t.Cleanup(iptal)
	if err := s.Baslat(ctx); err != nil {
		t.Fatal(err)
	}
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{Kimlik: id, WebGiris: s}))
	return d, s
}

// kopruyeIstek, köprüye tarayıcı gibi bir giriş isteği yapar; yanıt
// gövdesi kanaldan gelir.
func kopruyeIstek(t *testing.T, s *webgiris.Servis, ist agiris.Istek) chan map[string]string {
	t.Helper()
	b, _ := json.Marshal(ist)
	r, _ := http.NewRequest("POST", "http://127.0.0.1:"+strconv.Itoa(s.Port())+"/giris/v1", bytes.NewReader(b))
	r.Header.Set("Origin", ist.Koken)
	r.Header.Set("Content-Type", "application/json")
	y, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	c := make(chan map[string]string, 1)
	go func() {
		defer y.Body.Close()
		var m map[string]string
		veri, _ := io.ReadAll(y.Body)
		json.Unmarshal(veri, &m)
		c <- m
	}()
	return c
}

func TestWebGiris_OnayKarar(t *testing.T) {
	d, s := webGirisli(t)
	ist, _ := agiris.IstekUret("https://ornek.com", "", "Örnek", []string{"ad", "and_kimligi"}, []string{"ad"}, time.Now())
	yanit := kopruyeIstek(t, s, ist)
	var bekleyen map[string]any
	for i := 0; i < 100; i++ {
		o := jsonCoz(t, d.al("/api/webgiris"))
		if b := o["bekleyenler"].([]any); len(b) == 1 {
			bekleyen = b[0].(map[string]any)
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if bekleyen == nil {
		t.Fatal("bekleyen onay yok")
	}
	if bekleyen["ad"] != "Deniz" || !strings.HasPrefix(bekleyen["peer"].(string), "12D3KooW") || bekleyen["kanal"] != "yerel" || bekleyen["ilk"] != true {
		t.Errorf("onay = %v", bekleyen)
	}
	w := d.gonder("/api/webgiris/karar", map[string]any{"id": bekleyen["id"], "onay": true, "ad": true, "and_kimligi": false, "hatirla": true})
	if w.Code != http.StatusOK {
		t.Fatalf("karar = %d %s", w.Code, w.Body)
	}
	m := <-yanit
	k, err := agiris.Dogrula(m["belge"], agiris.Beklenen{Koken: "https://ornek.com"}, ist, time.Now())
	if err != nil || k.Ad != "Deniz" || k.AndKimligi != "" {
		t.Fatalf("belge %+v %v", k, err)
	}
	o := jsonCoz(t, d.al("/api/webgiris"))
	siteler := o["siteler"].([]any)
	if len(siteler) != 1 || siteler[0].(map[string]any)["alan"] != "ornek.com" || siteler[0].(map[string]any)["hatirla"] != true {
		t.Fatalf("siteler = %v", o["siteler"])
	}
	if w := d.gonder("/api/webgiris/karar", map[string]any{"id": "yok", "onay": true}); w.Code != http.StatusConflict {
		t.Errorf("olmayan onay = %d", w.Code)
	}
}

// TestWebGiris_OnceYerelAdresOnayi: daha önce tarayıcı doğrulamasıyla girilen
// siteye Kodla giriş'le (bağlantı kanalı) gelen onay, diyaloğa "once_yerel"
// olarak gider; "adres" işaretlenmeden onay 400 alır ve açık kalır.
func TestWebGiris_OnceYerelAdresOnayi(t *testing.T) {
	var h http.Handler
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.ServeHTTP(w, r) }))
	t.Cleanup(site.Close)
	h, err := agiris.Isleyici(agiris.Ayar{Koken: site.URL, Ad: "Yerel Site", Istenenler: []string{"ad"}, Gelistirici: true,
		GirisYapildi: func(http.ResponseWriter, *http.Request, agiris.Kullanici) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.Post(site.URL+"/and-giris/baslat", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	var b struct {
		Istek agiris.Istek `json:"istek"`
	}
	json.NewDecoder(r.Body).Decode(&b)
	r.Body.Close()
	var cerez *http.Cookie
	for _, c := range r.Cookies() {
		if c.Name == "and_giris" {
			cerez = c
		}
	}

	dir := t.TempDir()
	simdi := time.Now().UTC()
	kayit, _ := json.Marshal([]webgiris.SiteKaydi{{Alan: b.Istek.Alan, Koken: site.URL, Ilk: simdi, Son: simdi,
		Istenenler: []string{"ad"}, Paylasilanlar: []string{"ad"}, Yerel: true}})
	if err := os.WriteFile(filepath.Join(dir, "giris_siteler.json"), kayit, 0o600); err != nil {
		t.Fatal(err)
	}
	d := yeniDeneme(t)
	id, _ := stdcrypto.GenerateIdentity()
	s, err := webgiris.Yeni(dir, "test", bosPort(t), bosPort(t), bosPort(t))
	if err != nil {
		t.Fatal(err)
	}
	s.KimlikAyarla(id)
	if err := s.AyarlarKaydet(webgiris.Ayarlar{Acik: true, Gelistirici: true}); err != nil {
		t.Fatal(err)
	}
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{Kimlik: id, WebGiris: s}))

	if w := d.gonder("/api/webgiris/kod", map[string]string{"adres": site.URL, "kod": b.Istek.Kod}); w.Code != http.StatusOK {
		t.Fatalf("kodla giriş = %d %s", w.Code, w.Body)
	}
	var bekleyen map[string]any
	for i := 0; i < 250 && bekleyen == nil; i++ {
		if l := jsonCoz(t, d.al("/api/webgiris"))["bekleyenler"].([]any); len(l) == 1 {
			bekleyen = l[0].(map[string]any)
		} else {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if bekleyen == nil {
		t.Fatal("bekleyen onay yok")
	}
	if bekleyen["kanal"] != "baglanti" || bekleyen["once_yerel"] != true {
		t.Fatalf("onay = %v", bekleyen)
	}
	w := d.gonder("/api/webgiris/karar", map[string]any{"id": bekleyen["id"], "onay": true, "ad": true})
	if w.Code != http.StatusBadRequest || !strings.Contains(jsonCoz(t, w)["hata"].(string), "adres çubuğuna") {
		t.Fatalf("adres işaretsiz onay = %d %s", w.Code, w.Body)
	}
	if l := s.Bekleyenler(); len(l) != 1 {
		t.Fatalf("işaretsiz onay, onayı kapattı: %v", l)
	}
	if w := d.gonder("/api/webgiris/karar", map[string]any{"id": bekleyen["id"], "onay": true, "ad": true, "adres": true}); w.Code != http.StatusOK {
		t.Fatalf("adresli onay = %d %s", w.Code, w.Body)
	}
	for i := 0; ; i++ {
		q, _ := http.NewRequest("GET", site.URL+"/and-giris/durum?id="+b.Istek.ID, nil)
		q.AddCookie(cerez)
		y, err := http.DefaultClient.Do(q)
		if err != nil {
			t.Fatal(err)
		}
		var durum struct {
			Durum string `json:"durum"`
		}
		json.NewDecoder(y.Body).Decode(&durum)
		y.Body.Close()
		if durum.Durum == "tamam" {
			break
		}
		if i > 250 {
			t.Fatalf("site girişi almadı: %s", durum.Durum)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestWebGiris_AyarUnutKod(t *testing.T) {
	d, s := webGirisli(t)
	o := jsonCoz(t, d.al("/api/webgiris"))
	if o["var"] != true || o["acik"] != true || o["gelistirici"] != false {
		t.Fatalf("durum = %v", o)
	}
	if o := jsonCoz(t, d.gonder("/api/webgiris/ayar", map[string]bool{"acik": true, "gelistirici": true})); o["gelistirici"] != true || !s.Ayarlar().Gelistirici {
		t.Fatalf("ayar = %v", o)
	}
	if w := d.gonder("/api/webgiris/unut", map[string]string{"alan": "ornek.com"}); w.Code != http.StatusOK {
		t.Errorf("unut = %d", w.Code)
	}
	w := d.gonder("/api/webgiris/kod", map[string]string{"adres": "ornek.com", "kod": "123"})
	if w.Code != http.StatusBadRequest || !strings.Contains(jsonCoz(t, w)["hata"].(string), "K7Q4-M2XD") {
		t.Errorf("geçersiz kod = %d %s", w.Code, w.Body)
	}
	if w := d.gonder("/api/webgiris/kod", map[string]string{"adres": "10.0.0.1", "kod": "K7Q4-M2XD"}); w.Code != http.StatusOK {
		t.Errorf("geçerli biçimli kod = %d %s", w.Code, w.Body)
	}
}

func TestWebGiris_Yokken(t *testing.T) {
	d, _ := cekirdekli(t)
	if o := jsonCoz(t, d.al("/api/webgiris")); o["var"] != false {
		t.Fatalf("servissiz = %v", o)
	}
	if w := d.gonder("/api/webgiris/karar", map[string]any{"id": "x"}); w.Code != http.StatusConflict {
		t.Errorf("servissiz karar = %d", w.Code)
	}
}

// TestWebGiris_OlaylarAkisa: servisin olayları canlı akışa "webgiris" olarak
// gider.
func TestWebGiris_OlaylarAkisa(t *testing.T) {
	d, s := webGirisli(t)
	ctx, iptal := context.WithCancel(context.Background())
	r := httptest.NewRequest("GET", "/api/olaylar", nil).WithContext(ctx)
	r.AddCookie(d.cerez)
	w := httptest.NewRecorder()
	bitti := make(chan struct{})
	go func() {
		r.Host = d.u.sv.adres
		d.u.sv.srv.Handler.ServeHTTP(w, r)
		close(bitti)
	}()
	for i := 0; !d.u.yayin.baglandiMi(); i++ {
		if i > 200 {
			t.Fatal("abone olunmadı")
		}
		time.Sleep(5 * time.Millisecond)
	}
	go d.u.webGirisIlet(ctx, d.u.cek.Load())
	ist, _ := agiris.IstekUret("https://ornek.com", "", "Örnek", []string{"ad"}, nil, time.Now())
	kopruyeIstek(t, s, ist)
	time.Sleep(300 * time.Millisecond)
	iptal()
	<-bitti
	if !strings.Contains(w.Body.String(), "event: webgiris\n") || !strings.Contains(w.Body.String(), `"tur":"onay"`) {
		t.Fatalf("olay akışı: %q", w.Body.String())
	}
}

// webGirisBildirimleri, merkezdeki AND ile Giriş onay bildirimleridir.
func webGirisBildirimleri(m *bildirim.Merkez) []bildirim.Bildirim {
	var sonuc []bildirim.Bildirim
	for _, b := range m.Listele(bildirim.Filtre{Kaynak: bildirim.KaynakAND}) {
		if strings.HasPrefix(b.Grup, "webgiris:") {
			sonuc = append(sonuc, b)
		}
	}
	return sonuc
}

// TestWebGiris_GomuluKipteBildirim: pencere yokken (telefondaki AND) yerel
// köprüden gelen onay bildirim merkezine eklenir; karar verilince silinir.
func TestWebGiris_GomuluKipteBildirim(t *testing.T) {
	d, s := webGirisli(t)
	merkez := bildirim.Yeni(t.TempDir())
	cek := d.u.cek.Load()
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{Kimlik: cek.Kimlik, WebGiris: s, Bildirim: merkez}))
	ctx, iptal := context.WithCancel(context.Background())
	t.Cleanup(iptal)
	go d.u.webGirisIlet(ctx, d.u.cek.Load())

	ist, _ := agiris.IstekUret("https://ornek.com", "", "Örnek Mağaza", []string{"ad"}, nil, time.Now())
	yanit := kopruyeIstek(t, s, ist)
	var bs []bildirim.Bildirim
	for i := 0; i < 100 && len(bs) == 0; i++ {
		time.Sleep(20 * time.Millisecond)
		bs = webGirisBildirimleri(merkez)
	}
	if len(bs) != 1 {
		t.Fatalf("onay bildirimi = %+v", bs)
	}
	bekleyen := s.Bekleyenler()
	if len(bekleyen) != 1 {
		t.Fatalf("bekleyen = %d", len(bekleyen))
	}
	b := bs[0]
	if b.Hedef != "ayarlar/webgiris" || b.Grup != "webgiris:"+bekleyen[0].ID || b.Baslik == "" {
		t.Fatalf("bildirim = %+v", b)
	}
	// Bildirim, tarayıcının doğruladığı alanı gösterir; sitenin kendi
	// verdiği adı değil (taklit site "PayPal" diyebilir). Onay penceresinin
	// başlığı da alanı kullanır.
	if !strings.Contains(b.Metin, "ornek.com") || strings.Contains(b.Metin, "Örnek Mağaza") {
		t.Fatalf("bildirim metni doğrulanmış alanı göstermeli: %q", b.Metin)
	}
	w := d.gonder("/api/webgiris/karar", map[string]any{"id": bekleyen[0].ID, "onay": false})
	if w.Code != http.StatusOK {
		t.Fatalf("karar = %d %s", w.Code, w.Body)
	}
	<-yanit
	if bs := webGirisBildirimleri(merkez); len(bs) != 0 {
		t.Fatalf("karardan sonra bildirim kaldı: %+v", bs)
	}
}

// TestWebGiris_BildirimYalnizcaGomuluVeYerel: bağlantı kanalı (and:// ya da
// Kodla giriş AND'ı zaten öne getirir) ve masaüstü penceresi bildirim eklemez;
// iptal edilen onayın bildirimi silinir.
func TestWebGiris_BildirimYalnizcaGomuluVeYerel(t *testing.T) {
	d := yeniDeneme(t)
	merkez := bildirim.Yeni(t.TempDir())
	cek := yeniCekirdek(d.u.dir, Cekirdek{Bildirim: merkez})
	ist, _ := agiris.IstekUret("https://ornek.com", "", "Örnek", []string{"ad"}, nil, time.Now())

	d.u.webGirisBildir(cek, webgiris.Onay{ID: "b1", Istek: ist, Kanal: agiris.KanalBaglanti})
	if bs := webGirisBildirimleri(merkez); len(bs) != 0 {
		t.Fatalf("bağlantı kanalında bildirim: %+v", bs)
	}
	d.u.pen = &sahteArkaPlanPencere{c: make(chan struct{})}
	d.u.webGirisBildir(cek, webgiris.Onay{ID: "y1", Istek: ist, Kanal: agiris.KanalYerel})
	if bs := webGirisBildirimleri(merkez); len(bs) != 0 {
		t.Fatalf("masaüstünde bildirim: %+v", bs)
	}
	d.u.pen = nil
	d.u.webGirisBildir(cek, webgiris.Onay{ID: "y2", Istek: ist, Kanal: agiris.KanalYerel})
	if bs := webGirisBildirimleri(merkez); len(bs) != 1 || !strings.Contains(bs[0].Metin, "ornek.com") && !strings.Contains(bs[0].Metin, "Örnek") {
		t.Fatalf("gömülü kipte yerel onay bildirimi = %+v", bs)
	}
	d.u.webGirisBildirimiSil(cek, "y2")
	if bs := webGirisBildirimleri(merkez); len(bs) != 0 {
		t.Fatalf("iptalden sonra bildirim kaldı: %+v", bs)
	}
	// Bildirim merkezi yokken (kimlik açılmadan) sessizce geçer.
	d.u.webGirisBildir(yeniCekirdek(d.u.dir, Cekirdek{}), webgiris.Onay{ID: "y3", Istek: ist, Kanal: agiris.KanalYerel})
}
