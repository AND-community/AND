package masaustu

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	agiris "github.com/AND-community/AND/giris"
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
