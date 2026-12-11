package masaustu

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/storage"
	pkgvitrin "github.com/lucian95511/and/internal/vitrin"
)

func ornekAndArsivi(t *testing.T, ad string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range map[string][]byte{
		"plugin.json":          []byte(`{"name":"` + ad + `","label":"Vitrin Demo","version":"1.0.0","ui":3,"web_ui":"index.html"}`),
		"plugin.wasm":          []byte("\x00asm\x01\x00\x00\x00"),
		"assets/ui/index.html": []byte("<h1>Demo</h1>"),
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	sum := sha256.Sum256(b)
	return b, hex.EncodeToString(sum[:])
}

func TestVitrinAPI_YayinlaInceleVeKaldir(t *testing.T) {
	d := yeniDeneme(t)
	db, err := storage.Open(filepath.Join(t.TempDir(), "v.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName("gelistirici")
	magaza, err := pkgvitrin.Yeni(id, nil, nil, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{
		Kimlik: id,
		Vitrin: magaza,
	}))

	arsiv, dogruSHA := ornekAndArsivi(t, "vitrindemo")
	yanlisSHA := stringsRepeatHex('a')
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(arsiv)
	}))
	defer srv.Close()
	defer pluginmgr.DenemeIndirmeIstemcisi(srv.Client())()
	defer pkgvitrin.DenemeYerelURLIzinli()()

	// 1. Vitrinde yayınla
	w := d.gonder("/api/vitrin/yayinla", map[string]any{
		"ad":         "vitrindemo",
		"etiket":     "Vitrin Demo",
		"surum":      "1.0.0",
		"aciklama":   "P2P test eklentisi",
		"indirmeURL": srv.URL + "/vitrindemo.and",
		"sha256":     dogruSHA,
		"webUI":      true,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("yayinla = %d: %s", w.Code, w.Body.String())
	}

	// 2. Liste yayınlanan kaydı görmeli ve kendi=true dönmeli
	w = d.al("/api/vitrin")
	if w.Code != http.StatusOK {
		t.Fatalf("vitrin = %d: %s", w.Code, w.Body.String())
	}
	var listeResp struct {
		Etkin    bool               `json:"etkin"`
		Kayitlar []vitrinOgesiYanit `json:"kayitlar"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listeResp); err != nil {
		t.Fatal(err)
	}
	if !listeResp.Etkin || len(listeResp.Kayitlar) != 1 || !listeResp.Kayitlar[0].Kendi {
		t.Fatalf("vitrin listesi = %+v", listeResp)
	}

	// 3. İncele: SHA-256 doğrulamalı indirme önizleme oluşturur.
	w = d.gonder("/api/vitrin/incele", map[string]any{
		"yayinci": listeResp.Kayitlar[0].Yayinci,
		"ad":      "vitrindemo",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("incele = %d: %s", w.Code, w.Body.String())
	}
	if m := jsonCoz(t, w); m["paket"] == nil {
		t.Fatalf("incele paket boş: %v", m)
	}

	// 4. Farklı SHA-256 ile güncellenmiş kayıt incelemede reddedilir.
	_ = d.gonder("/api/vitrin/yayinla", map[string]any{
		"ad":         "vitrindemo",
		"etiket":     "Vitrin Demo",
		"surum":      "1.0.1",
		"indirmeURL": srv.URL + "/vitrindemo.and",
		"sha256":     yanlisSHA,
	})
	w = d.gonder("/api/vitrin/incele", map[string]any{
		"yayinci": listeResp.Kayitlar[0].Yayinci,
		"ad":      "vitrindemo",
	})
	if w.Code == http.StatusOK {
		t.Fatal("eşleşmeyen SHA-256 incelemesi reddedilmeliydi")
	}

	// 5. Vitrinden kaldır.
	w = d.gonder("/api/vitrin/kaldir", map[string]any{"ad": "vitrindemo"})
	if w.Code != http.StatusOK {
		t.Fatalf("kaldir = %d: %s", w.Code, w.Body.String())
	}
	w = d.al("/api/vitrin")
	_ = json.Unmarshal(w.Body.Bytes(), &listeResp)
	if len(listeResp.Kayitlar) != 0 {
		t.Fatalf("kaldir sonrası kayıtlar = %+v", listeResp.Kayitlar)
	}

	// 6. Yerel .and paketinden üstveri çıkarma (/api/vitrin/paketten-oku)
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	fw, err := mw.CreateFormFile("dosya", "vitrindemo.and")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(arsiv)
	_ = mw.Close()
	mpReq := httptest.NewRequest(http.MethodPost, "/api/vitrin/paketten-oku", &mpBuf)
	mpReq.AddCookie(d.cerez)
	mpReq.Header.Set(istekBasligi, "1")
	mpReq.Header.Set("Content-Type", mw.FormDataContentType())
	w = d.istek(mpReq)
	if w.Code != http.StatusOK {
		t.Fatalf("paketten-oku = %d: %s", w.Code, w.Body.String())
	}
	if m := jsonCoz(t, w); m["ad"] != "vitrindemo" || m["sha256"] != dogruSHA || m["webUI"] != true {
		t.Fatalf("paketten-oku eksik üstveri: %v", m)
	}

	// 7. Paket adı eşleşmeyen arşivi /api/vitrin/incele reddetmeli.
	farkliArsiv, farkliSHA := ornekAndArsivi(t, "baska_ad")
	srvFarkli := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		_, _ = rw.Write(farkliArsiv)
	}))
	defer srvFarkli.Close()
	defer pluginmgr.DenemeIndirmeIstemcisi(srvFarkli.Client())()
	_ = d.gonder("/api/vitrin/yayinla", map[string]any{
		"ad":         "beklenen_ad",
		"etiket":     "Beklenen",
		"surum":      "1.0.0",
		"indirmeURL": srvFarkli.URL + "/baska.and",
		"sha256":     farkliSHA,
	})
	w = d.gonder("/api/vitrin/incele", map[string]any{
		"yayinci": hex.EncodeToString(id.PublicKey()),
		"ad":      "beklenen_ad",
	})
	if w.Code == http.StatusOK {
		t.Fatal("paket adı vitrin adıyla eşleşmeyen arşiv incelemede reddedilmeliydi")
	}

	// 8. WASM olmayan (yerel ikili) paketi /api/vitrin/incele reddetmeli.
	var nativeBuf bytes.Buffer
	zw := zip.NewWriter(&nativeBuf)
	f1, _ := zw.Create("plugin.json")
	_, _ = f1.Write([]byte(`{"name":"native_app","label":"Native","version":"1.0.0","ui":3}`))
	f2, _ := zw.Create("and-plugin-native_app")
	_, _ = f2.Write([]byte("ELF-binary"))
	_ = zw.Close()
	nativeBytes := nativeBuf.Bytes()
	nSum := sha256.Sum256(nativeBytes)
	srvNative := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		_, _ = rw.Write(nativeBytes)
	}))
	defer srvNative.Close()
	defer pluginmgr.DenemeIndirmeIstemcisi(srvNative.Client())()
	_ = d.gonder("/api/vitrin/yayinla", map[string]any{
		"ad":         "native_app",
		"etiket":     "Native",
		"surum":      "1.0.0",
		"indirmeURL": srvNative.URL + "/native.zip",
		"sha256":     hex.EncodeToString(nSum[:]),
	})
	w = d.gonder("/api/vitrin/incele", map[string]any{
		"yayinci": hex.EncodeToString(id.PublicKey()),
		"ad":      "native_app",
	})
	if w.Code == http.StatusOK {
		t.Fatal("WASM olmayan yerel paket incelemede reddedilmeliydi")
	}
}

func stringsRepeatHex(b byte) string {
	out := make([]byte, 64)
	for i := range out {
		out[i] = b
	}
	return string(out)
}
