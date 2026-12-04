package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

const testKimlik = "123456789012345678"

// sahteDiscord, net.Pipe'ın öbür ucunda Discord'u taklit eder.
type sahteDiscord struct {
	t    *testing.T
	conn net.Conn
}

func (s *sahteDiscord) oku() (islemKodu, map[string]any) {
	s.t.Helper()
	_ = s.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	op, govde, err := cerceveOku(s.conn)
	if err != nil {
		s.t.Fatalf("sahte discord okuyamadı: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(govde, &m); err != nil {
		s.t.Fatalf("sahte discord çözemedi: %v (%s)", err, govde)
	}
	return op, m
}

func (s *sahteDiscord) yaz(op islemKodu, v any) {
	s.t.Helper()
	govde, _ := json.Marshal(v)
	_ = s.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if err := cerceveYaz(s.conn, op, govde); err != nil {
		s.t.Fatalf("sahte discord yazamadı: %v", err)
	}
}

// hazir, istemcinin el sıkışmasını karşılar (önce bir ping atar).
func (s *sahteDiscord) hazir() {
	s.t.Helper()
	op, m := s.oku()
	if op != opElSikis || m["client_id"] != testKimlik || m["v"] != float64(1) {
		s.t.Fatalf("el sıkışma yanlış: op=%d %v", op, m)
	}
	s.yaz(opPing, map[string]any{"n": 1})
	if op, m := s.oku(); op != opPong || m["n"] != float64(1) {
		s.t.Fatalf("ping'e pong beklenirdi: op=%d %v", op, m)
	}
	s.yaz(opCerceve, map[string]any{"cmd": "DISPATCH", "evt": "READY", "data": map[string]any{"v": 1}})
}

func baglanti(t *testing.T) (*Istemci, *sahteDiscord) {
	t.Helper()
	a, b := net.Pipe()
	s := &sahteDiscord{t: t, conn: b}
	t.Cleanup(func() { _ = a.Close(); _ = b.Close() })
	type sonuc struct {
		i   *Istemci
		err error
	}
	ch := make(chan sonuc, 1)
	go func() {
		i, err := elSikis(context.Background(), a, testKimlik, 42)
		ch <- sonuc{i, err}
	}()
	s.hazir()
	r := <-ch
	if r.err != nil {
		t.Fatalf("el sıkışma: %v", r.err)
	}
	return r.i, s
}

func TestCerceveGidisDonus(t *testing.T) {
	var buf bytes.Buffer
	if err := cerceveYaz(&buf, opCerceve, []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 8+7 {
		t.Fatalf("çerçeve uzunluğu %d", buf.Len())
	}
	op, govde, err := cerceveOku(&buf)
	if err != nil || op != opCerceve || string(govde) != `{"a":1}` {
		t.Fatalf("op=%d govde=%q err=%v", op, govde, err)
	}

	// Akıl dışı uzunluk okunmaz (bellek tüketmesin).
	buf.Reset()
	buf.Write([]byte{1, 0, 0, 0, 0xff, 0xff, 0xff, 0x7f})
	if _, _, err := cerceveOku(&buf); err == nil {
		t.Fatal("dev çerçeve kabul edildi")
	}
}

func TestAyarlaKartiGonderir(t *testing.T) {
	i, s := baglanti(t)
	basla := time.Unix(1_800_000_000, 500_000_000)
	e := &Etkinlik{
		Ayrinti:          "Sunucusuz, eşler arası iletişim",
		Durum:            "12 AND eşine bağlı",
		Baslangic:        basla,
		BuyukResim:       "https://ornek.test/logo.png",
		BuyukResimYazisi: "AND v1.2.3",
		Dugmeler: []Dugme{
			{Etiket: "Uygulamayı İndir", URL: "https://and-community.vercel.app/tr/"},
			{Etiket: "GitHub", URL: "https://github.com/lucian95511/and"},
		},
	}
	hata := make(chan error, 1)
	go func() { hata <- i.Ayarla(context.Background(), e) }()

	op, m := s.oku()
	if op != opCerceve || m["cmd"] != "SET_ACTIVITY" {
		t.Fatalf("SET_ACTIVITY beklenirdi: op=%d %v", op, m)
	}
	args := m["args"].(map[string]any)
	if args["pid"] != float64(42) {
		t.Errorf("pid=%v", args["pid"])
	}
	a := args["activity"].(map[string]any)
	if a["type"] != float64(0) || a["details"] != e.Ayrinti || a["state"] != e.Durum || a["instance"] != false {
		t.Errorf("kart yanlış: %v", a)
	}
	if ts := a["timestamps"].(map[string]any); ts["start"] != float64(1_800_000_000) {
		t.Errorf("başlangıç Unix saniyesi olmalı: %v", ts)
	}
	if as := a["assets"].(map[string]any); as["large_image"] != e.BuyukResim || as["large_text"] != "AND v1.2.3" {
		t.Errorf("görsel yanlış: %v", as)
	}
	if _, var_ := a["assets"].(map[string]any)["small_image"]; var_ {
		t.Error("boş küçük resim gönderilmemeli")
	}
	dugmeler := a["buttons"].([]any)
	if len(dugmeler) != 2 || dugmeler[0].(map[string]any)["label"] != "Uygulamayı İndir" ||
		dugmeler[1].(map[string]any)["url"] != "https://github.com/lucian95511/and" {
		t.Errorf("düğmeler yanlış: %v", dugmeler)
	}

	// Başka bir komutun yanıtı (yanlış nonce) bu çağrıyı bitirmez.
	s.yaz(opCerceve, map[string]any{"cmd": "SET_ACTIVITY", "nonce": "baska"})
	s.yaz(opCerceve, map[string]any{"cmd": "SET_ACTIVITY", "nonce": m["nonce"], "data": map[string]any{}})
	if err := <-hata; err != nil {
		t.Fatalf("Ayarla: %v", err)
	}
}

func TestAyarlaNilKartiKaldirir(t *testing.T) {
	i, s := baglanti(t)
	hata := make(chan error, 1)
	go func() { hata <- i.Ayarla(context.Background(), nil) }()
	_, m := s.oku()
	if _, var_ := m["args"].(map[string]any)["activity"]; var_ {
		t.Fatalf("kart kaldırılırken activity gönderilmemeli: %v", m)
	}
	s.yaz(opCerceve, map[string]any{"cmd": "SET_ACTIVITY", "nonce": m["nonce"]})
	if err := <-hata; err != nil {
		t.Fatal(err)
	}
}

func TestAyarlaReddedilince(t *testing.T) {
	i, s := baglanti(t)
	hata := make(chan error, 1)
	go func() { hata <- i.Ayarla(context.Background(), &Etkinlik{Ayrinti: "deneme"}) }()
	_, m := s.oku()
	s.yaz(opCerceve, map[string]any{
		"cmd": "SET_ACTIVITY", "evt": "ERROR", "nonce": m["nonce"],
		"data": map[string]any{"code": 4000, "message": "child \"activity\" fails"},
	})
	var kh *KomutHatasi
	if err := <-hata; !errors.As(err, &kh) || kh.Kod != 4000 {
		t.Fatalf("KomutHatasi beklenirdi: %v", err)
	}
	select {
	case <-i.Bitti():
		t.Fatal("reddedilen kart bağlantıyı kapatmamalı")
	default:
	}
}

func TestGecersizUygulamaKimligi(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	s := &sahteDiscord{t: t, conn: b}
	ch := make(chan error, 1)
	go func() {
		_, err := elSikis(context.Background(), a, testKimlik, 1)
		ch <- err
	}()
	s.oku()
	s.yaz(opKapat, map[string]any{"code": 4000, "message": "Invalid Client ID"})
	var kh *KapanisHatasi
	if err := <-ch; !errors.As(err, &kh) || !kh.Kalici() || kh.Mesaj != "Invalid Client ID" {
		t.Fatalf("kalıcı KapanisHatasi beklenirdi: %v", err)
	}
	if _, err := Baglan(context.Background(), "abc"); !errors.Is(err, ErrUygulamaKimligi) {
		t.Fatalf("sayısal olmayan kimlik reddedilmeli: %v", err)
	}
}

func TestElSikisIptal(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	ctx, iptal := context.WithCancel(context.Background())
	ch := make(chan error, 1)
	go func() {
		_, err := elSikis(ctx, a, testKimlik, 1)
		ch <- err
	}()
	(&sahteDiscord{t: t, conn: b}).oku() // el sıkışma geldi, yanıt verilmiyor
	iptal()
	select {
	case err := <-ch:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("context.Canceled beklenirdi: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("iptal el sıkışmayı bitirmedi")
	}
}

func TestBaglantiKopunca(t *testing.T) {
	i, s := baglanti(t)
	_ = s.conn.Close()
	select {
	case <-i.Bitti():
	case <-time.After(2 * time.Second):
		t.Fatal("Bitti kapanmadı")
	}
	if err := i.Ayarla(context.Background(), nil); !errors.Is(err, ErrKapali) {
		t.Fatalf("ErrKapali beklenirdi: %v", err)
	}
}

func TestTemiz(t *testing.T) {
	uzun := strings.Repeat("ş", 200)
	e := Etkinlik{
		Tur:       Tur(99),
		Ayrinti:   "  " + uzun + "  ",
		Durum:     "x", // tek karakter: Discord bütün kartı reddederdi
		Baslangic: time.Unix(100, 999),
		Dugmeler: []Dugme{
			{Etiket: "Geçersiz", URL: "javascript:alert(1)"},
			{Etiket: strings.Repeat("a", 40), URL: "https://a.test"},
			{Etiket: "İkinci", URL: "http://b.test"},
			{Etiket: "Üçüncü", URL: "https://c.test"},
		},
	}
	t2 := e.temiz()
	if r := []rune(t2.Ayrinti); len(r) != metinEnFazla || r[len(r)-1] != '…' {
		t.Errorf("ayrıntı sığdırılmadı: %d karakter", len(r))
	}
	if t2.Durum != "" {
		t.Errorf("tek karakterlik durum atılmalı: %q", t2.Durum)
	}
	if t2.Tur != Oynuyor {
		t.Errorf("bilinmeyen tür Oynuyor olmalı: %d", t2.Tur)
	}
	if !t2.Baslangic.Equal(time.Unix(100, 0)) {
		t.Errorf("başlangıç saniyeye yuvarlanmalı: %v", t2.Baslangic)
	}
	if len(t2.Dugmeler) != 2 || len([]rune(t2.Dugmeler[0].Etiket)) != etiketEnFazla || t2.Dugmeler[1].Etiket != "İkinci" {
		t.Errorf("düğmeler yanlış: %+v", t2.Dugmeler)
	}
	if !e.Esit(t2) {
		t.Error("bir kart temiz hâline eşit olmalı")
	}
	if e.Esit(Etkinlik{Ayrinti: "başka"}) {
		t.Error("farklı kartlar eşit çıktı")
	}
}
