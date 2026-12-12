package masaustu

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWebUISunucuGuvenlikVeKopru(t *testing.T) {
	d := yeniDeneme(t)

	uiDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(uiDir, "index.html"), []byte(`<!doctype html><script src="_and/sdk.js"></script>`), 0o600)
	_ = os.WriteFile(filepath.Join(uiDir, "stil.css"), []byte(`body{color:red}`), 0o600)
	_ = os.WriteFile(filepath.Join(uiDir, "simge.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), 0o600)

	eklentiOkur, andYazar := io.Pipe()
	t.Cleanup(func() {
		_ = andYazar.Close()
		_ = eklentiOkur.Close()
	})
	o := &arayuzOturumu{
		id:     "weboturum1",
		ad:     "ornekweb",
		etiket: "Örnek Web",
		giris:  andYazar,
		bittiC: make(chan struct{}),
		kuyruk: make(chan []byte, 16),
	}
	go o.yazici()
	d.u.arayuz.mu.Lock()
	d.u.arayuz.liste[o.id] = o
	d.u.arayuz.mu.Unlock()
	d.u.arayuz.webUIBagla(o, uiDir, "index.html")

	yol := o.webUIAdresi()
	if !strings.HasPrefix(yol, "/eklenti-ui/") || !strings.HasSuffix(yol, "/index.html") {
		t.Fatalf("beklenmeyen webUIAdresi: %q", yol)
	}

	// Çerezsiz ve Sec-Fetch-Site: cross-site istekleri (sandbox="allow-scripts"
	// opak null kökeni) geçerli oturum token'ı ile statik HTML/SDK alır.
	r := httptest.NewRequest("GET", yol, nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := d.istek(r)
	if w.Code != http.StatusOK {
		t.Fatalf("index.html = %d (%s)", w.Code, w.Body.String())
	}
	csp := w.Header().Get("Content-Security-Policy")
	for _, aranan := range []string{
		"default-src 'none'",
		"connect-src 'none'",
		"worker-src 'none'",
		"child-src 'none'",
		"frame-src 'none'",
		"frame-ancestors 'self'",
		"sandbox allow-scripts",
	} {
		if !strings.Contains(csp, aranan) {
			t.Errorf("Web UI CSP'de %q yok: %q", aranan, csp)
		}
	}
	if w.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Errorf("X-Frame-Options = %q", w.Header().Get("X-Frame-Options"))
	}

	// SVG dosyaları betik çalıştıramayan sıkı CSP almalı (allow-scripts yok).
	svgYol := strings.TrimSuffix(yol, "index.html") + "simge.svg"
	if wSVG := d.istek(httptest.NewRequest("GET", svgYol, nil)); wSVG.Code != http.StatusOK {
		t.Fatalf("simge.svg = %d", wSVG.Code)
	} else {
		svgCSP := wSVG.Header().Get("Content-Security-Policy")
		if !strings.Contains(svgCSP, "default-src 'none'") || !strings.Contains(svgCSP, "sandbox;") || strings.Contains(svgCSP, "allow-scripts") {
			t.Errorf("SVG CSP betik çalıştırmaya izin vermemeliydi: %q", svgCSP)
		}
	}

	// _and/sdk.js sanal yolu eklentiye sunulur.
	sdkYol := strings.TrimSuffix(yol, "index.html") + "_and/sdk.js"
	w = d.istek(httptest.NewRequest("GET", sdkYol, nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "window.AND") {
		t.Fatalf("_and/sdk.js = %d", w.Code)
	}
	// Sayfa panoya AND üzerinden yazar (korumalı sayfanın pano izni yoktur).
	if sdk := w.Body.String(); !strings.Contains(sdk, "copy: function") || !strings.Contains(sdk, `tur: "kopyala"`) {
		t.Error("SDK'da AND.copy yok")
	}
	if js, err := webDosyalari.ReadFile("web/eklentiler.js"); err != nil || !strings.Contains(string(js), `d.tur === "kopyala"`) {
		t.Errorf("masaüstü AND.copy isteğini işlemiyor (%v)", err)
	}

	// Dizin dışına çıkma (path traversal) ve geçersiz token reddedilir.
	kotuYol := strings.TrimSuffix(yol, "index.html") + "../secret.txt"
	w = d.istek(httptest.NewRequest("GET", kotuYol, nil))
	if w.Code != http.StatusNotFound && w.Code != http.StatusBadRequest && w.Code != http.StatusTemporaryRedirect {
		t.Errorf("path traversal = %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "" {
		if w2 := d.istek(httptest.NewRequest("GET", loc, nil)); w2.Code != http.StatusNotFound {
			t.Errorf("path traversal hedefi (%s) = %d", loc, w2.Code)
		}
	}
	kodluKotuYol := strings.TrimSuffix(yol, "index.html") + "..%2Fsecret.txt"
	if w := d.istek(httptest.NewRequest("GET", kodluKotuYol, nil)); w.Code != http.StatusNotFound && w.Code != http.StatusBadRequest {
		t.Errorf("kodlu path traversal = %d", w.Code)
	}
	if w := d.istek(httptest.NewRequest("GET", "/eklenti-ui/yanlistoken/index.html", nil)); w.Code != http.StatusNotFound {
		t.Errorf("yanlış token = %d", w.Code)
	}

	// /api/arayuz/web-mesaj ve /api/arayuz/dosya eklentiye satır olarak gider.
	gelenC := make(chan string, 4)
	go func() {
		buf := make([]byte, 4096)
		var birik []byte
		for len(gelenC) < 2 {
			n, err := eklentiOkur.Read(buf)
			if n > 0 {
				birik = append(birik, buf[:n]...)
				for {
					idx := strings.IndexByte(string(birik), '\n')
					if idx < 0 {
						break
					}
					gelenC <- string(birik[:idx])
					birik = birik[idx+1:]
				}
			}
			if err != nil {
				return
			}
		}
	}()

	w = d.gonder("/api/arayuz/web-mesaj", map[string]any{
		"id":   o.id,
		"veri": map[string]string{"olay": "merhaba"},
	})
	if w.Code != http.StatusOK {
		t.Fatalf("web-mesaj = %d: %s", w.Code, w.Body.String())
	}

	b64 := base64.StdEncoding.EncodeToString([]byte("selam"))
	w = d.gonder("/api/arayuz/dosya", map[string]any{
		"id": o.id, "istekId": "d1", "ad": "not.txt", "turMime": "text/plain", "boyut": 5, "veriBase64": b64,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("dosya sonuç = %d: %s", w.Code, w.Body.String())
	}

	var s1, s2 map[string]any
	_ = json.Unmarshal([]byte(<-gelenC), &s1)
	_ = json.Unmarshal([]byte(<-gelenC), &s2)
	if s1["tur"] != "webMesaj" || s2["tur"] != "dosyaSecildi" {
		t.Fatalf("beklenmeyen satırlar: s1=%v s2=%v", s1, s2)
	}

	// Oturum kapanınca Web UI token'ı iptal edilir.
	d.u.arayuz.uiTokenSil(o)
	if w := d.istek(httptest.NewRequest("GET", yol, nil)); w.Code != http.StatusNotFound {
		t.Errorf("iptal edilen token = %d, 404 beklendi", w.Code)
	}
}

// Manifest'inde web_ui olan eklentinin dosyaları oturum başlarken yoksa
// (eklenti gömülü sayfasını açılışta çıkarıyor) AND onları eklentinin sonraki
// ekranında bulup bağlar ve ekran yayınında adresi bildirir (sürüm 4).
func TestWebUIGecBaglanir(t *testing.T) {
	d := yeniDeneme(t)
	kok := t.TempDir()
	uiDir := filepath.Join(kok, "assets", "ui")
	aranma := 0
	o := &arayuzOturumu{id: "gecweb1", ad: "gecweb", etiket: "Geç Web", bittiC: make(chan struct{})}
	o.webUIBul = func() (string, string, bool) {
		aranma++
		if _, err := os.Stat(filepath.Join(uiDir, "index.html")); err != nil {
			return "", "", false
		}
		return uiDir, "index.html", true
	}
	d.u.arayuz.mu.Lock()
	d.u.arayuz.liste[o.id] = o
	d.u.arayuz.mu.Unlock()

	d.u.arayuz.ekranGeldi(o, json.RawMessage(`{"baslik":"bir"}`))
	if o.webUIAdresi() != "" {
		t.Fatal("dosyalar yokken Web UI bağlanmamalıydı")
	}
	if err := os.MkdirAll(uiDir, 0o700); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(uiDir, "index.html"), []byte(`<!doctype html>`), 0o600)
	time.Sleep(yayinAraligi + 10*time.Millisecond)
	d.u.arayuz.ekranGeldi(o, json.RawMessage(`{"baslik":"iki"}`))
	yol := o.webUIAdresi()
	if !strings.HasPrefix(yol, "/eklenti-ui/") || !strings.HasSuffix(yol, "/index.html") {
		t.Fatalf("dosyalar oluşunca Web UI bağlanmalıydı: %q", yol)
	}
	if w := d.istek(httptest.NewRequest("GET", yol, nil)); w.Code != http.StatusOK {
		t.Fatalf("geç bağlanan index.html = %d", w.Code)
	}
	var g struct {
		WebUI string `json:"webUI"`
	}
	if err := json.Unmarshal(d.al("/api/arayuz/ekran?id="+o.id).Body.Bytes(), &g); err != nil || g.WebUI != yol {
		t.Fatalf("ekran yanıtındaki webUI = %q (%v), %q beklendi", g.WebUI, err, yol)
	}
	// Bağlandıktan sonra bir daha aranmaz.
	once := aranma
	d.u.arayuz.ekranGeldi(o, json.RawMessage(`{"baslik":"üç"}`))
	if aranma != once {
		t.Fatalf("bağlı Web UI yeniden arandı (%d → %d)", once, aranma)
	}
}
