package pluginapi

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type sahteKendiCihaz struct {
	mu        sync.Mutex
	yok       bool // true: çevrimiçi cihaz yok
	iletiler  [][4]string
	dosyalar  [][4]string // alan, cihaz, kanal, ad
	icerikler [][]byte
	mesajlar  map[string][]OwnDeviceMessage
}

func (s *sahteKendiCihaz) OwnDevices() (OwnDevice, []OwnDevice) {
	return OwnDevice{ID: "aa", Name: "PC", Online: true}, []OwnDevice{{ID: "bb", Name: "Tel", Platform: "android", Online: true, LastSeen: time.Unix(100, 0).UTC()}}
}

func (s *sahteKendiCihaz) SendOwnDevice(_ context.Context, alan, cihaz, kanal string, yuk []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.yok {
		return ErrKendiCihazYok
	}
	s.iletiler = append(s.iletiler, [4]string{alan, cihaz, kanal, string(yuk)})
	return nil
}

func (s *sahteKendiCihaz) SendOwnDeviceFile(_ context.Context, alan, cihaz, kanal, ad string, r io.Reader, boyut int64) error {
	veri, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dosyalar = append(s.dosyalar, [4]string{alan, cihaz, kanal, ad})
	s.icerikler = append(s.icerikler, veri)
	return nil
}

func (s *sahteKendiCihaz) PollOwnDevice(alan string, since uint64) ([]OwnDeviceMessage, uint64) {
	var out []OwnDeviceMessage
	imlec := since
	for _, m := range s.mesajlar[alan] {
		if m.Seq > since {
			out = append(out, m)
			imlec = max(imlec, m.Seq)
		}
	}
	return out, imlec
}

func TestKendiCihazAPI_EtkinDegilken503(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)
	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tok, geri, _ := srv.EklentiAnahtari("DeltaX", []string{IzinP2PKanal})
	defer geri()
	if _, _, err := NewClient(addr, tok).OwnDevices(); durumKodu(err) != http.StatusServiceUnavailable {
		t.Fatalf("arka uç yokken 503 beklenirdi: %v", err)
	}
}

func TestKendiCihazAPI_IzinAdAlaniVeIstemci(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)
	arka := &sahteKendiCihaz{mesajlar: map[string][]OwnDeviceMessage{
		"resmi/DeltaX": {{Seq: 3, Device: "bb", DeviceName: "Tel", Channel: "deltax-cihaz", PayloadB64: "AAH/", At: time.Now()}},
	}}
	srv.KendiCihazAyarla(arka)
	srv.EklentiKapsamiAyarla("DeltaX", "resmi", nil)
	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// İzinsiz eklenti hiçbir uca erişemez.
	izinsizTok, g0, _ := srv.EklentiAnahtari("DeltaX", nil)
	defer g0()
	if _, _, err := NewClient(addr, izinsizTok).OwnDevices(); durumKodu(err) != http.StatusForbidden {
		t.Fatalf("p2p izni olmadan 403 beklenirdi: %v", err)
	}

	// Yalnızca p2p izni: liste, ileti ve çekme olur; dosya olmaz.
	p2pTok, g1, _ := srv.EklentiAnahtari("DeltaX", []string{IzinP2PKanal})
	defer g1()
	c := NewClient(addr, p2pTok)
	self, cihazlar, err := c.OwnDevices()
	if err != nil || self.ID != "aa" || len(cihazlar) != 1 || cihazlar[0].Name != "Tel" || !cihazlar[0].Online {
		t.Fatalf("OwnDevices: %+v %+v %v", self, cihazlar, err)
	}
	yuk := []byte{0, 1, 0xfe, 'z'}
	if err := c.OwnDeviceSend("bb", "deltax-cihaz", yuk); err != nil {
		t.Fatalf("OwnDeviceSend: %v", err)
	}
	if len(arka.iletiler) != 1 || arka.iletiler[0] != [4]string{"resmi/DeltaX", "bb", "deltax-cihaz", string(yuk)} {
		t.Fatalf("ileti arka uca yanlış gitti: %+v", arka.iletiler)
	}
	m, imlec, err := c.OwnDevicePoll(0)
	if err != nil || len(m) != 1 || imlec != 3 || !bytes.Equal(m[0].Veri(), []byte{0, 1, 0xff}) {
		t.Fatalf("OwnDevicePoll: %+v %d %v", m, imlec, err)
	}
	dosya := filepath.Join(t.TempDir(), "proje.pack")
	if err := os.WriteFile(dosya, []byte("paket içeriği"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := c.OwnDeviceSendFile("bb", "deltax-cihaz", dosya); !IsForbidden(err) {
		t.Fatalf("file izni olmadan dosya gönderimi 403 olmalı: %v", err)
	}

	// p2p + file: dosya gövdeyle gider, ad yalnızca son öğedir.
	tamTok, g2, _ := srv.EklentiAnahtari("DeltaX", []string{IzinP2PKanal, IzinDosya})
	defer g2()
	ct := NewClient(addr, tamTok)
	if err := ct.OwnDeviceSendFile("", "deltax-cihaz", dosya); err != nil {
		t.Fatalf("OwnDeviceSendFile: %v", err)
	}
	if len(arka.dosyalar) != 1 || arka.dosyalar[0] != [4]string{"resmi/DeltaX", "", "deltax-cihaz", "proje.pack"} || string(arka.icerikler[0]) != "paket içeriği" {
		t.Fatalf("dosya arka uca yanlış gitti: %+v %q", arka.dosyalar, arka.icerikler)
	}

	// Geçersiz girdiler 400; cihaz yoksa 409.
	var bos any
	for ad, req := range map[string]OwnDeviceSendReq{
		"büyük harfli cihaz":  {Device: "BB", Channel: "k", Payload: "x"},
		"geçersiz kanal":      {Device: "bb", Channel: "a/b", Payload: "x"},
		"boş yük":             {Device: "bb", Channel: "k"},
		"sınırı aşan yük":     {Device: "bb", Channel: "k", Payload: strings.Repeat("x", enBuyukP2PYuk+1)},
		"çok uzun cihaz kimi": {Device: strings.Repeat("a", 65), Channel: "k", Payload: "x"},
	} {
		if err := c.postJSON("/api/v1/devices/send", req, &bos); durumKodu(err) != http.StatusBadRequest {
			t.Errorf("%s: 400 beklenirdi: %v", ad, err)
		}
	}
	arka.mu.Lock()
	arka.yok = true
	arka.mu.Unlock()
	if err := c.OwnDeviceSend("", "k", []byte("x")); !IsNoOwnDevice(err) {
		t.Fatalf("cihaz yokken IsNoOwnDevice beklenirdi: %v", err)
	}
	if err := ct.OwnDeviceSendFile("bb", "k", filepath.Join(t.TempDir(), "yok.pack")); err == nil {
		t.Fatal("olmayan dosya hata vermeli")
	}
}

func TestKendiCihazAPI_DosyaBoyutuZorunlu(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)
	arka := &sahteKendiCihaz{}
	srv.KendiCihazAyarla(arka)
	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tok, geri, _ := srv.EklentiAnahtari("DeltaX", []string{IzinP2PKanal, IzinDosya})
	defer geri()
	// Uzunluğu bilinmeyen (chunked) gövde reddedilir.
	req, _ := http.NewRequest(http.MethodPost, "http://"+addr+"/api/v1/devices/file?channel=k&name=a", io.NopCloser(strings.NewReader("abc")))
	req.ContentLength = -1
	req.Header.Set("X-And-Token", tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || len(arka.dosyalar) != 0 {
		t.Fatalf("uzunluğu bilinmeyen gövde 400 olmalı: %d", resp.StatusCode)
	}
}

func TestDosyaAdiTemizle(t *testing.T) {
	for girdi, beklenen := range map[string]string{
		"proje.pack":             "proje.pack",
		`..\..\gizli\x.pack`:     "x.pack",
		"../../etc/passwd":       "passwd",
		"/":                      "",
		"":                       "",
		strings.Repeat("ğ", 200): strings.Repeat("ğ", 127),
	} {
		if g := dosyaAdiTemizle(girdi); g != beklenen {
			t.Errorf("dosyaAdiTemizle(%q) = %q, beklenen %q", girdi, g, beklenen)
		}
	}
}

// Kendi cihaz iletileri katalog/P2P yayınının dakikalık bütçesini paylaşmaz:
// p2p/publish sınırı dolmuşken bile eşitleme iletileri gider.
func TestKendiCihazAPI_P2PButcesindenAyri(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)
	srv.KendiCihazAyarla(&sahteKendiCihaz{})
	srv.EklentiKapsamiAyarla("DeltaX", "resmi", nil)
	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tok, g, _ := srv.EklentiAnahtari("DeltaX", []string{IzinP2PKanal, IzinDosya})
	defer g()
	for srv.p2pLimiter.allow() {
	}
	for srv.fileLimiter.allow() {
	}
	c := NewClient(addr, tok)
	for i := range 40 {
		if err := c.OwnDeviceSend("bb", "deltax-cihaz", []byte{byte(i)}); err != nil {
			t.Fatalf("%d. kendi cihaz iletisi P2P sınırına takıldı: %v", i+1, err)
		}
	}
	dosya := filepath.Join(t.TempDir(), "p.pack")
	if err := os.WriteFile(dosya, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		if err := c.OwnDeviceSendFile("bb", "deltax-cihaz", dosya); err != nil {
			t.Fatalf("%d. kendi cihaz dosyası file/send sınırına takıldı: %v", i+1, err)
		}
	}
}
