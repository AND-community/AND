package webgiris

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"

	"github.com/AND-community/AND/giris"
)

// bosPortlar, sırayla boş üç yerel port bulur.
func bosPortlar(t *testing.T) []int {
	t.Helper()
	var out []int
	for range 3 {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, l.Addr().(*net.TCPAddr).Port)
		l.Close()
	}
	return out
}

type testServisi struct {
	*Servis
	t     *testing.T
	dir   string
	iptal context.CancelFunc
}

func yeniTestServisi(t *testing.T, kimlikli bool, ayar ...Ayarlar) *testServisi {
	t.Helper()
	dir := t.TempDir()
	if len(ayar) > 0 {
		v, _ := json.Marshal(ayar[0])
		os.WriteFile(filepath.Join(dir, ayarDosyasi), v, 0o600)
	}
	s, err := Yeni(dir, "test")
	if err != nil {
		t.Fatal(err)
	}
	s.portlar = bosPortlar(t)
	if kimlikli {
		id, err := stdcrypto.GenerateIdentity()
		if err != nil {
			t.Fatal(err)
		}
		id.SetName("Umut")
		s.KimlikAyarla(id)
	}
	ctx, iptal := context.WithCancel(context.Background())
	if err := s.Baslat(ctx); err != nil {
		t.Fatal(err)
	}
	ts := &testServisi{Servis: s, t: t, dir: dir, iptal: iptal}
	t.Cleanup(iptal)
	return ts
}

func istekOlustur(t *testing.T, koken string, istenenler ...string) giris.Istek {
	t.Helper()
	ist, err := giris.IstekUret(koken, "", "Örnek", istenenler, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return ist
}

// gonder, köprüye tarayıcı gibi (Origin başlığıyla) istek yapar; yanıt
// başlıkları gelince döner (gövde karar verilince gelir).
func (s *testServisi) gonder(ctx context.Context, origin string, ist giris.Istek) (*http.Response, error) {
	b, _ := json.Marshal(ist)
	r, _ := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:"+strconv.Itoa(s.Port())+"/giris/v1", bytes.NewReader(b))
	r.Header.Set("Content-Type", "application/json")
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	return http.DefaultClient.Do(r)
}

func (s *testServisi) olayBekle() Olay {
	s.t.Helper()
	select {
	case o := <-s.Olaylar():
		return o
	case <-time.After(5 * time.Second):
		s.t.Fatal("olay gelmedi")
		return Olay{}
	}
}

func olayYok(t *testing.T, s *testServisi) {
	t.Helper()
	select {
	case o := <-s.Olaylar():
		t.Fatalf("beklenmeyen olay: %+v", o)
	case <-time.After(150 * time.Millisecond):
	}
}

func govdeJSON(t *testing.T, r *http.Response) map[string]string {
	t.Helper()
	defer r.Body.Close()
	var m map[string]string
	b, _ := io.ReadAll(r.Body)
	json.Unmarshal(b, &m)
	return m
}

func TestKopru_OriginBaglama(t *testing.T) {
	s := yeniTestServisi(t, true)
	r, err := s.gonder(context.Background(), "https://kotu.com", istekOlustur(t, "https://ornek.com", "ad"))
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != 400 {
		t.Errorf("başka köken %d", r.StatusCode)
	}
	r, _ = s.gonder(context.Background(), "", istekOlustur(t, "https://ornek.com", "ad"))
	if r.StatusCode != 400 {
		t.Errorf("Origin'siz %d", r.StatusCode)
	}
	olayYok(t, s)
}

func TestKopru_Onay(t *testing.T) {
	s := yeniTestServisi(t, true)
	ist := istekOlustur(t, "https://ornek.com", "ad")
	r, err := s.gonder(context.Background(), "https://ornek.com", ist)
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != 200 || r.Header.Get("Access-Control-Allow-Origin") != "https://ornek.com" {
		t.Fatalf("başlıklar kabulde gelmeli: %d %v", r.StatusCode, r.Header)
	}
	o := s.olayBekle()
	if o.Onay == nil || o.Onay.Istek.ID != ist.ID || o.Onay.Kanal != giris.KanalYerel || !o.Onay.Ilk {
		t.Fatalf("onay olayı %+v", o)
	}
	if b := s.Bekleyenler(); len(b) != 1 || b[0].ID != o.Onay.ID {
		t.Errorf("bekleyenler %+v", b)
	}
	if err := s.Karar(o.Onay.ID, Secim{Onay: true, Ad: true}); err != nil {
		t.Fatal(err)
	}
	g := govdeJSON(t, r)
	k, err := giris.Dogrula(g["belge"], giris.Beklenen{Koken: "https://ornek.com", Alan: "ornek.com"}, ist, time.Now())
	if err != nil || k.Kanal != giris.KanalYerel || k.Ad != "Umut" {
		t.Fatalf("belge %+v %v (%v)", k, err, g)
	}
	siteler := s.Siteler()
	if len(siteler) != 1 || siteler[0].Alan != "ornek.com" || siteler[0].Hatirla || strings.Join(siteler[0].Paylasilanlar, ",") != "ad" {
		t.Errorf("siteler %+v", siteler)
	}
	if _, err := os.Stat(filepath.Join(s.dir, sitelerDosyasi)); err != nil {
		t.Error("giris_siteler.json yazılmadı")
	}
	if err := s.Karar(o.Onay.ID, Secim{Onay: true}); err == nil {
		t.Error("kapanmış onaya ikinci karar")
	}
}

func TestKopru_Ret(t *testing.T) {
	s := yeniTestServisi(t, true)
	r, _ := s.gonder(context.Background(), "https://ornek.com", istekOlustur(t, "https://ornek.com", "ad"))
	o := s.olayBekle()
	s.Karar(o.Onay.ID, Secim{Onay: false})
	if g := govdeJSON(t, r); g["hata"] != "reddedildi" || g["belge"] != "" {
		t.Errorf("ret gövdesi %v", g)
	}
	if len(s.Siteler()) != 0 {
		t.Error("reddedilen site kaydedildi")
	}
}

// TestKopru_BekleyenVeSinir (Review Focus 3): aynı kökenden ikinci istek
// 409, dördüncü farklı köken 429.
func TestKopru_BekleyenVeSinir(t *testing.T) {
	s := yeniTestServisi(t, true)
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	for _, k := range []string{"https://a.com", "https://b.com", "https://c.com"} {
		if _, err := s.gonder(ctx, k, istekOlustur(t, k, "ad")); err != nil {
			t.Fatal(err)
		}
		s.olayBekle()
	}
	r, _ := s.gonder(ctx, "https://a.com", istekOlustur(t, "https://a.com", "ad"))
	if r.StatusCode != 409 || govdeJSON(t, r)["hata"] != "bekleyen" {
		t.Errorf("aynı köken %d", r.StatusCode)
	}
	r, _ = s.gonder(ctx, "https://d.com", istekOlustur(t, "https://d.com", "ad"))
	if r.StatusCode != 429 {
		t.Errorf("dördüncü köken %d", r.StatusCode)
	}
}

// TestKopru_SiteBasinaSinir: bir sitenin (kayıtlı alan adının) alt alanları
// tek site sayılır: biri onay beklerken diğerinin isteği 409 alır, dakikalık
// sınır da site başınadır; alt alan değiştirmek onay pencerelerini çoğaltmaz.
// github.io gibi kamu soneklerinin altındaki siteler ayrı sitelerdir.
func TestKopru_SiteBasinaSinir(t *testing.T) {
	s := yeniTestServisi(t, true)
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	onayOlayi := func() Olay {
		for {
			if o := s.olayBekle(); o.Onay != nil {
				return o
			}
		}
	}
	// kabulEdilir, isteğin onaya düştüğünü denetler ve reddederek yer açar.
	kabulEdilir := func(koken string) {
		t.Helper()
		r, err := s.gonder(ctx, koken, istekOlustur(t, koken, "ad"))
		if err != nil {
			t.Fatal(err)
		}
		if r.StatusCode != 200 {
			t.Fatalf("%s: %d %v", koken, r.StatusCode, govdeJSON(t, r))
		}
		s.Karar(onayOlayi().Onay.ID, Secim{})
		govdeJSON(t, r)
	}

	r, err := s.gonder(ctx, "https://a.ornek.com", istekOlustur(t, "https://a.ornek.com", "ad"))
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("ilk istek: %v %v", r, err)
	}
	o := onayOlayi()
	// Beklenmeyen kabulde gövde karar gelene dek gelmez: okumadan dur.
	r2, _ := s.gonder(ctx, "https://b.ornek.com", istekOlustur(t, "https://b.ornek.com", "ad"))
	if r2.StatusCode != 409 {
		t.Fatalf("aynı sitenin başka alt alanı onay beklerken %d (409 beklenirdi)", r2.StatusCode)
	}
	if g := govdeJSON(t, r2); g["hata"] != "bekleyen" {
		t.Errorf("409 gövdesi %v", g)
	}
	kabulEdilir("https://ali.github.io")
	kabulEdilir("https://veli.github.io")
	s.Karar(o.Onay.ID, Secim{})
	govdeJSON(t, r)

	// a.ornek.com bir istek saydı; dokuz alt alan daha sınırı doldurur.
	for i := 1; i < siteDakikaSiniri; i++ {
		kabulEdilir(fmt.Sprintf("https://x%d.ornek.com", i))
	}
	r3, _ := s.gonder(ctx, "https://son.ornek.com", istekOlustur(t, "https://son.ornek.com", "ad"))
	if r3.StatusCode != 429 {
		t.Fatalf("dakikalık sınır alt alanla aşıldı: %d", r3.StatusCode)
	}
	r3.Body.Close()
	kabulEdilir("https://ornek.net") // başka site etkilenmez
}

// TestKopru_Iptal (Review Focus 5): sayfa kapanınca onay penceresi kapanır.
func TestKopru_Iptal(t *testing.T) {
	s := yeniTestServisi(t, true)
	ctx, iptal := context.WithCancel(context.Background())
	r, err := s.gonder(ctx, "https://ornek.com", istekOlustur(t, "https://ornek.com", "ad"))
	if err != nil {
		t.Fatal(err)
	}
	o := s.olayBekle()
	iptal()
	r.Body.Close()
	if p := s.olayBekle(); p.Iptal != o.Onay.ID {
		t.Fatalf("iptal olayı %+v", p)
	}
	if len(s.Bekleyenler()) != 0 {
		t.Error("iptal edilen onay bekliyor")
	}
}

func TestKopru_Kilitli(t *testing.T) {
	s := yeniTestServisi(t, false)
	r, err := s.gonder(context.Background(), "https://ornek.com", istekOlustur(t, "https://ornek.com", "ad"))
	if err != nil {
		t.Fatal(err)
	}
	if r.StatusCode != 503 || govdeJSON(t, r)["hata"] != "kilitli" {
		t.Errorf("kilitli %d", r.StatusCode)
	}
	olayYok(t, s)
}

func TestKopru_Hatirla(t *testing.T) {
	s := yeniTestServisi(t, true)
	r, _ := s.gonder(context.Background(), "https://ornek.com", istekOlustur(t, "https://ornek.com", "ad"))
	o := s.olayBekle()
	s.Karar(o.Onay.ID, Secim{Onay: true, Ad: true, Hatirla: true})
	govdeJSON(t, r)

	ist := istekOlustur(t, "https://ornek.com", "ad")
	r, _ = s.gonder(context.Background(), "https://ornek.com", ist)
	g := govdeJSON(t, r)
	if k, err := giris.Dogrula(g["belge"], giris.Beklenen{Koken: "https://ornek.com"}, ist, time.Now()); err != nil || k.Ad != "Umut" {
		t.Fatalf("hatırlanan giriş %v %v", k, err)
	}
	if b := s.olayBekle(); b.Bildirim == "" || b.Onay != nil {
		t.Fatalf("hatırlanan girişte bildirim bekleniyordu: %+v", b)
	}
	// Site daha fazlasını isterse yine sorulur.
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	s.gonder(ctx, "https://ornek.com", istekOlustur(t, "https://ornek.com", "ad", "and_kimligi"))
	if b := s.olayBekle(); b.Onay == nil || b.Onay.Ilk {
		t.Fatalf("fazlası istenince onay bekleniyordu: %+v", b)
	}
}

func TestKopru_CORS(t *testing.T) {
	s := yeniTestServisi(t, true)
	on := func(origin string) *http.Response {
		r, _ := http.NewRequest("OPTIONS", "http://127.0.0.1:"+strconv.Itoa(s.Port())+"/giris/v1", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("Access-Control-Request-Method", "POST")
		r.Header.Set("Access-Control-Request-Private-Network", "true")
		y, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		y.Body.Close()
		return y
	}
	y := on("https://ornek.com")
	if y.Header.Get("Access-Control-Allow-Origin") != "https://ornek.com" || y.Header.Get("Access-Control-Allow-Private-Network") != "true" ||
		!strings.Contains(y.Header.Get("Access-Control-Allow-Headers"), "Content-Type") {
		t.Errorf("ön kontrol %d %v", y.StatusCode, y.Header)
	}
	for _, k := range []string{"http://ornek.com", "http://localhost:3000"} {
		if y := on(k); y.Header.Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s kabul edildi", k)
		}
	}
	g := yeniTestServisi(t, true, Ayarlar{Acik: true, Gelistirici: true})
	r, _ := g.gonder(context.Background(), "http://localhost:3000", istekOlustur(t, "http://localhost:3000", "ad"))
	if r.StatusCode != 200 {
		t.Errorf("geliştirici kipinde localhost %d", r.StatusCode)
	}
	if o := g.olayBekle(); o.Onay == nil || !o.Onay.Gelistirici {
		t.Errorf("geliştirici onayı %+v", o)
	}
}

func TestKopru_PortCakismasi(t *testing.T) {
	dir := t.TempDir()
	s, _ := Yeni(dir, "test")
	s.portlar = bosPortlar(t)
	dolu, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(s.portlar[0]))
	if err != nil {
		t.Fatal(err)
	}
	defer dolu.Close()
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	if err := s.Baslat(ctx); err != nil {
		t.Fatal(err)
	}
	if s.Port() != s.portlar[1] {
		t.Errorf("port %d, beklenen %d", s.Port(), s.portlar[1])
	}
}

func TestAyar_Kapali(t *testing.T) {
	s := yeniTestServisi(t, true, Ayarlar{Acik: false})
	if s.Port() != 0 {
		t.Fatalf("kapalıyken port %d", s.Port())
	}
	if !s.Ayarlar().Acik {
		if err := s.AyarlarKaydet(Ayarlar{Acik: true}); err != nil {
			t.Fatal(err)
		}
	}
	if s.Port() == 0 {
		t.Error("açılınca köprü dinlemiyor")
	}
	if err := s.AyarlarKaydet(Ayarlar{Acik: false}); err != nil {
		t.Fatal(err)
	}
	if s.Port() != 0 {
		t.Error("kapatılınca köprü hâlâ dinliyor")
	}
}

func TestSiteler_Unut(t *testing.T) {
	s := yeniTestServisi(t, true)
	r, _ := s.gonder(context.Background(), "https://ornek.com", istekOlustur(t, "https://ornek.com", "ad"))
	o := s.olayBekle()
	s.Karar(o.Onay.ID, Secim{Onay: true, Hatirla: true})
	govdeJSON(t, r)
	if err := s.Unut("ornek.com"); err != nil {
		t.Fatal(err)
	}
	if len(s.Siteler()) != 0 {
		t.Error("unutulan site kaldı")
	}
	// Yeniden açılan servis kaydı dosyadan okur.
	s2, _ := Yeni(s.dir, "test")
	if len(s2.Siteler()) != 0 {
		t.Error("dosyadan okunan kayıt unutulmamış")
	}
}

// TestSaatAyarla: önizleme ve uçtan uca testler AND'ın saatini kaydırabilir
// (saati yanlış bir bilgisayarı canlandırmak için); belge o saatle imzalanır.
func TestSaatAyarla(t *testing.T) {
	dir := t.TempDir()
	s, err := Yeni(dir, "test", bosPortlar(t)...)
	if err != nil {
		t.Fatal(err)
	}
	geri := time.Now().Add(-5 * time.Minute)
	s.SaatAyarla(func() time.Time { return geri })
	s.KimlikAyarla(yeniKimlik(t))
	ctx, iptal := context.WithCancel(context.Background())
	t.Cleanup(iptal)
	if err := s.Baslat(ctx); err != nil {
		t.Fatal(err)
	}
	ts := &testServisi{Servis: s, t: t, dir: dir, iptal: iptal}
	ist := istekOlustur(t, "https://ornek.com", "ad")
	r, err := ts.gonder(ctx, "https://ornek.com", ist)
	if err != nil {
		t.Fatal(err)
	}
	o := ts.olayBekle()
	if err := s.Karar(o.Onay.ID, Secim{Onay: true}); err != nil {
		t.Fatal(err)
	}
	belge := govdeJSON(t, r)["belge"]
	b := giris.Beklenen{Koken: "https://ornek.com", Alan: "ornek.com"}
	if _, err := giris.Dogrula(belge, b, ist, time.Now()); !errors.Is(err, giris.ErrSaat) {
		t.Fatalf("5 dk geri saatle imzalanan belge sitede saat hatası vermeli: %v", err)
	}
	if _, err := giris.Dogrula(belge, b, ist, geri); err != nil {
		t.Fatalf("belge kaydırılmış saatle geçerli olmalı: %v", err)
	}
}
