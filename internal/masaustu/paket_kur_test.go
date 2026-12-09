package masaustu

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi/pluginapitest"
)

func ornekAndPaketiUret(t *testing.T, ad, etiket string) (string, string) {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go aracı yok")
	}
	repoKok, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	proje := t.TempDir()
	goMod := "module example.com/pakettest\n\ngo 1.26.4\n\n" +
		"require github.com/lucian95511/and v0.0.0-00010101000000-000000000000\n" +
		"replace github.com/lucian95511/and => \"" + filepath.ToSlash(repoKok) + "\"\n"
	if err := os.WriteFile(filepath.Join(proje, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	if sum, err := os.ReadFile(filepath.Join(repoKok, "go.sum")); err == nil {
		_ = os.WriteFile(filepath.Join(proje, "go.sum"), sum, 0o644)
	}
	manifest := `{"name":"` + ad + `","label":"` + etiket + `","version":"1.0.0","author":"Topluluk","ui":1}`
	if err := os.WriteFile(filepath.Join(proje, "plugin.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	mainGo := `package main

import (
	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/wasmsdk"
)

type u struct{ c *wasmsdk.Client }

func (x *u) Basla(o *wasmsdk.Oturum, _ arayuz.Merhaba) {
	id, _ := x.c.Identity()
	o.Ekran(arayuz.Ekran{Baslik: "Merhaba " + id.Name})
}
func (x *u) Olay(*wasmsdk.Oturum, arayuz.Olay) {}

func main() { _ = wasmsdk.Calistir(&u{c: wasmsdk.NewClient()}) }
`
	if err := os.WriteFile(filepath.Join(proje, "main.go"), []byte(mainGo), 0o644); err != nil {
		t.Fatal(err)
	}
	wasmYolu := filepath.Join(proje, "plugin.wasm")
	cmd := exec.Command(goBin, "build", "-mod=mod", "-o", wasmYolu, ".")
	cmd.Dir = proje
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "GOWORK=off")
	if cikti, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("wasm derlenemedi: %v\n%s", err, cikti)
	}
	paketYolu := filepath.Join(t.TempDir(), ad+".and")
	sonuc, err := pluginmgr.Paketle(proje, paketYolu)
	if err != nil {
		t.Fatalf("Paketle: %v", err)
	}
	return paketYolu, sonuc.Ozet
}

func TestPaket_YukleOnaylaCalistirVeKaldir(t *testing.T) {
	onceki := dil.Etkin()
	dil.Ayarla("tr")
	t.Cleanup(func() { dil.Ayarla(onceki) })

	paketYolu, ozet := ornekAndPaketiUret(t, "topluluk_deneme", "Topluluk Deneme")

	sn, err := pluginapitest.Yeni().Ornek().Baslat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer sn.Kapat()

	d := yeniDeneme(t)
	t.Cleanup(func() { d.u.arayuz.hepsiniDurdur() })
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{
		APIAdresi: sn.Adres,
		EklentiAnahtari: func(_ string, _ []string) (string, func(), error) {
			return sn.Anahtar, func() {}, nil
		},
	}))

	// 1. Multipart .and yükleme önizlemesi
	var govde bytes.Buffer
	mw := multipart.NewWriter(&govde)
	fw, err := mw.CreateFormFile("dosya", filepath.Base(paketYolu))
	if err != nil {
		t.Fatal(err)
	}
	ham, err := os.ReadFile(paketYolu)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(ham); err != nil {
		t.Fatal(err)
	}
	_ = mw.Close()

	r := httptest.NewRequest(http.MethodPost, "/api/eklenti/paket/yukle", &govde)
	r.Host = d.u.sv.adres
	r.AddCookie(&http.Cookie{Name: cerezAdi, Value: d.u.sv.oturum})
	r.Header.Set(istekBasligi, "1")
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	d.u.sv.srv.Handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("paket yükleme = %d %s", w.Code, w.Body.String())
	}
	yukResp := jsonCoz(t, w)
	paketBilgi := yukResp["paket"].(map[string]any)
	if paketBilgi["ad"] != "topluluk_deneme" || paketBilgi["wasm"] != true || paketBilgi["arsivOzeti"] != ozet {
		t.Fatalf("önizleme beklenmedik: %v", paketBilgi)
	}

	// 2. Kurulum onayı
	onayW := d.gonder("/api/eklenti/paket/onayla", map[string]any{"id": paketBilgi["id"], "onay": true})
	if onayW.Code != http.StatusOK {
		t.Fatalf("paket onayı = %d %s", onayW.Code, onayW.Body.String())
	}
	onayResp := jsonCoz(t, onayW)
	if onayResp["kuruldu"] != true || !menudeMi(onayResp["menu"], "topluluk_deneme") {
		t.Fatalf("onay yanıtı beklenmedik: %v", onayResp)
	}

	kurulular := kuruluEklentiler(t, d)
	k := kurulular["topluluk_deneme"]
	if k == nil || k["harici"] != true || k["wasm"] != true {
		t.Fatalf("kurulu listesi beklenmedik: %v", k)
	}

	// 3. Kurulan .and eklentisini başlat ve WASM ekranını doğrula
	acW := d.gonder("/api/eklenti/ac", map[string]any{"ad": "topluluk_deneme"})
	if acW.Code != http.StatusOK {
		t.Fatalf("eklenti aç = %d %s", acW.Code, acW.Body.String())
	}
	acResp := jsonCoz(t, acW)
	oturumID, _ := acResp["oturum"].(string)
	if oturumID == "" || acResp["tur"] != oturumArayuz {
		t.Fatalf("oturum beklenmedik: %v", acResp)
	}

	son := time.Now().Add(45 * time.Second)
	var ekranBaslik string
	for time.Now().Before(son) {
		ew := d.al("/api/arayuz/ekran?id=" + oturumID)
		if ew.Code == http.StatusOK {
			var res map[string]any
			if json.Unmarshal(ew.Body.Bytes(), &res) == nil {
				if ek, ok := res["ekran"].(map[string]any); ok {
					ekranBaslik, _ = ek["baslik"].(string)
					if strings.HasPrefix(ekranBaslik, "Merhaba ") {
						break
					}
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !strings.HasPrefix(ekranBaslik, "Merhaba ") {
		t.Fatalf("WASM eklenti ekranı gelmedi; son başlık=%q", ekranBaslik)
	}

	// 4. Kaldır (çalışan WASM oturumunu durdurup diski temizlemeli)
	kaldirW := d.gonder("/api/eklenti/kaldir", map[string]string{"ad": "topluluk_deneme"})
	if kaldirW.Code != http.StatusOK {
		t.Fatalf("kaldır = %d %s", kaldirW.Code, kaldirW.Body.String())
	}
	if menudeMi(jsonCoz(t, kaldirW)["menu"], "topluluk_deneme") || kuruluEklentiler(t, d)["topluluk_deneme"] != nil {
		t.Fatal("kaldırılan .and eklentisi menüde/listede kalmamalı")
	}
}

func TestPaket_DevretVeBekleyen(t *testing.T) {
	onceki := dil.Etkin()
	dil.Ayarla("tr")
	t.Cleanup(func() { dil.Ayarla(onceki) })

	paketYolu, _ := ornekAndPaketiUret(t, "devir_deneme", "Devir Deneme")

	d := yeniDeneme(t)
	t.Cleanup(func() { d.u.arayuz.hepsiniDurdur() })
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{}))
	d.u.sv.baslat()
	d.u.eklentiDevirBaslat()
	t.Cleanup(d.u.eklentiDevirKapat)

	if !EklentiDevret(d.u.dir, paketYolu) {
		t.Fatal("EklentiDevret true dönmeliydi")
	}

	son := time.Now().Add(3 * time.Second)
	var bekleyen map[string]any
	for time.Now().Before(son) {
		bw := d.al("/api/eklenti/paket/bekleyen")
		if bw.Code == http.StatusOK {
			m := jsonCoz(t, bw)
			if p, ok := m["paket"].(map[string]any); ok {
				bekleyen = p
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	if bekleyen == nil || bekleyen["ad"] != "devir_deneme" {
		t.Fatalf("bekleyen paket beklenmedik: %v", bekleyen)
	}

	// Vazgeçme geçici dosyayı temizlemeli ve bekleyeni sıfırlamalı.
	redW := d.gonder("/api/eklenti/paket/onayla", map[string]any{"id": bekleyen["id"], "onay": false})
	if redW.Code != http.StatusOK {
		t.Fatalf("red = %d %s", redW.Code, redW.Body.String())
	}
	bw := d.al("/api/eklenti/paket/bekleyen")
	if m := jsonCoz(t, bw); m["paket"] != nil {
		t.Fatalf("vazgeçtikten sonra bekleyen nil olmalı: %v", m)
	}
}
