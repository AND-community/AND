package pluginapi

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestOzelIPMi(t *testing.T) {
	engellenen := []string{
		"127.0.0.1", "10.0.0.1", "172.16.5.1", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "0.0.0.0", "0.0.0.1",
		"198.18.0.1", "240.0.0.1",
		"::1", "fc00::1", "fe80::1", "64:ff9b::7f00:1", "2002::1",
	}
	for _, s := range engellenen {
		if !OzelIPMi(net.ParseIP(s)) {
			t.Errorf("%s özel/yerel IP olarak engellenmeliydi", s)
		}
	}
	for _, acik := range []string{"93.184.216.34", "1.1.1.1", "2606:4700:4700::1111"} {
		if OzelIPMi(net.ParseIP(acik)) {
			t.Errorf("%s genel IP olarak kabul edilmeliydi", acik)
		}
	}
}

func TestAlanAdiTemizle(t *testing.T) {
	gecerli := map[string]string{
		"API.Open-Meteo.COM": "api.open-meteo.com",
		"  example.org ":     "example.org",
	}
	for in, want := range gecerli {
		got, ok := AlanAdiTemizle(in)
		if !ok || got != want {
			t.Errorf("AlanAdiTemizle(%q) = (%q, %v); (%q, true) beklenirdi", in, got, ok, want)
		}
	}
	gecersiz := []string{
		"", "localhost", "127.0.0.1", "*.example.com", "https://example.com",
		"example.com:443", "example.com/path", ".example.com", "-bad.example.com",
	}
	for _, in := range gecersiz {
		if got, ok := AlanAdiTemizle(in); ok {
			t.Errorf("AlanAdiTemizle(%q) reddedilmeliydi (%q döndü)", in, got)
		}
	}
}

func TestNetFetch_IzinAlanAdiVeYonlendirmeKorumasi(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)

	disSunucu := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			if r.Header.Get("Cookie") != "" || r.Header.Get("X-And-Token") != "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"hava":"gunesli"}`))
		case "/yonlendir-disari":
			http.Redirect(w, r, "https://baska.example.org/gizli", http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer disSunucu.Close()

	// TLS test sunucusunun sertifikasına güvenen özel netClient bağla.
	u, _ := url.Parse(disSunucu.URL)
	guvenliIstemci := disSunucu.Client()
	tr := guvenliIstemci.Transport.(*http.Transport).Clone()
	tr.DialContext = func(dialCtx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(dialCtx, network, u.Host)
	}
	guvenliIstemci.Transport = tr
	srv.netClient = guvenliIstemci

	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// 1) İzin olmadan -> 403
	izinsizTok, g1, err := srv.EklentiAnahtari("hava-izinsiz", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer g1()
	cIzinsiz := NewClient(addr, izinsizTok)
	var out NetFetchResp
	if err := cIzinsiz.postJSON("/api/v1/net/fetch", NetFetchReq{URL: "https://api.example.com/ok"}, &out); durumKodu(err) != http.StatusForbidden {
		t.Fatalf("network izni olmadan 403 beklenirdi, gelen: %v", err)
	}

	// 2) İzinli ama alan adı manifestte yok -> 403; izinli alan adı -> 200; http:// -> 400
	tok, g2, err := srv.EklentiAnahtari("hava", []string{IzinAg})
	if err != nil {
		t.Fatal(err)
	}
	defer g2()
	srv.EklentiKapsamiAyarla("hava", "yayinci1", []string{"api.example.com"})
	c := NewClient(addr, tok)

	if err := c.postJSON("/api/v1/net/fetch", NetFetchReq{URL: "https://izin-disi.example.org/ok"}, &out); durumKodu(err) != http.StatusForbidden {
		t.Fatalf("liste dışı alan adı 403 dönmeli, gelen: %v", err)
	}
	if err := c.postJSON("/api/v1/net/fetch", NetFetchReq{URL: "http://api.example.com/ok"}, &out); durumKodu(err) != http.StatusBadRequest {
		t.Fatalf("http şeması 400 dönmeli, gelen: %v", err)
	}
	if err := c.postJSON("/api/v1/net/fetch", NetFetchReq{
		URL:     "https://api.example.com/ok",
		Headers: map[string]string{"Cookie": "gizli=1", "X-And-Token": "sizma"},
	}, &out); err != nil {
		t.Fatalf("izinli net/fetch başarısız: %v", err)
	}
	if out.Status != http.StatusOK || !strings.Contains(out.Body, "gunesli") {
		t.Fatalf("beklenmeyen net/fetch yanıtı: %+v", out)
	}

	// 3) İzin dışı alan adına yönlendirme engellenmeli
	if err := c.postJSON("/api/v1/net/fetch", NetFetchReq{URL: "https://api.example.com/yonlendir-disari"}, &out); err == nil {
		t.Fatal("izin dışı yönlendirme reddedilmeliydi")
	}

	// 4) Farklı izinli alan adına yönlendirmede hassas başlıklar temizlenmeli
	baslikKontrol := make(chan http.Header, 1)
	sunucu2 := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/git":
			http.Redirect(w, r, "https://cdn.example.com/hedef", http.StatusFound)
		case "/hedef":
			baslikKontrol <- r.Header.Clone()
			_, _ = w.Write([]byte("ok"))
		}
	}))
	defer sunucu2.Close()
	u2, _ := url.Parse(sunucu2.URL)
	cl2 := sunucu2.Client()
	tr2 := cl2.Transport.(*http.Transport).Clone()
	tr2.DialContext = func(dialCtx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(dialCtx, network, u2.Host)
	}
	cl2.Transport = tr2
	srv.netClient = cl2
	srv.EklentiKapsamiAyarla("hava", "yayinci1", []string{"api.example.com", "cdn.example.com"})
	if err := c.postJSON("/api/v1/net/fetch", NetFetchReq{
		URL:     "https://api.example.com/git",
		Headers: map[string]string{"Authorization": "Bearer secret", "X-Api-Key": "k", "Accept": "application/json"},
	}, &out); err != nil {
		t.Fatalf("izinli yönlendirme başarısız: %v", err)
	}
	gelenBaslik := <-baslikKontrol
	if gelenBaslik.Get("Authorization") != "" || gelenBaslik.Get("X-Api-Key") != "" {
		t.Fatalf("cross-host yönlendirmede hassas başlıklar temizlenmeliydi: %v", gelenBaslik)
	}

	// 5) Gerçek istemcide 443 dışı port engellenmeli
	srv.netClient = nil
	if err := c.postJSON("/api/v1/net/fetch", NetFetchReq{URL: "https://api.example.com:8443/ok"}, &out); durumKodu(err) != http.StatusBadRequest {
		t.Fatalf("443 dışı port 400 dönmeli, gelen: %v", err)
	}
}
