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
	"github.com/lucian95511/and/internal/wasmeklenti"
	"github.com/lucian95511/and/pluginapi/pluginapitest"
)

func ornekAndPaketiUret(t *testing.T, ad, etiket string) (string, string) {
	return ornekAndPaketiUretAyarli(t, ad, etiket, "1.0.0", "", "")
}

func ornekAndPaketiUretImzali(t *testing.T, ad, etiket, anahtarYolu string) (string, string) {
	return ornekAndPaketiUretAyarli(t, ad, etiket, "1.0.0", "", anahtarYolu)
}

func ornekAndPaketiUretAyarli(t *testing.T, ad, etiket, surum, updateURL, anahtarYolu string) (string, string) {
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
	manifest := `{"name":"` + ad + `","label":"` + etiket + `","version":"` + surum + `","author":"Topluluk","ui":1`
	if updateURL != "" {
		manifest += `,"update_url":"` + updateURL + `"`
	}
	manifest += `}`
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
	sonuc, err := pluginmgr.PaketleAyarli(proje, paketYolu, pluginmgr.PaketleAyar{AnahtarYolu: anahtarYolu})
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

type sahteOneGetirPencere struct {
	c        chan struct{}
	oneGeldi chan struct{}
}

func (s *sahteOneGetirPencere) kapandi() <-chan struct{} { return s.c }
func (s *sahteOneGetirPencere) kapat()                   {}
func (s *sahteOneGetirPencere) oneGetir() {
	select {
	case s.oneGeldi <- struct{}{}:
	default:
	}
}

func TestMevcutPencereyiGosterDizinde(t *testing.T) {
	d := yeniDeneme(t)
	sahte := &sahteOneGetirPencere{c: make(chan struct{}), oneGeldi: make(chan struct{}, 1)}
	d.u.pen = sahte
	d.u.sv.baslat()
	d.u.eklentiDevirBaslat()
	t.Cleanup(d.u.eklentiDevirKapat)

	if !pencereOneGetirDevret(d.u.dir) {
		t.Fatal("pencereOneGetirDevret true dönmeliydi")
	}
	select {
	case <-sahte.oneGeldi:
	case <-time.After(time.Second):
		t.Fatal("oneGetir çağrılmadı")
	}
}

func TestPaket_ImzaTOFUveVeriTemizle(t *testing.T) {
	onceki := dil.Etkin()
	dil.Ayarla("tr")
	t.Cleanup(func() { dil.Ayarla(onceki) })

	anahtar1 := filepath.Join(t.TempDir(), "k1.key")
	_, iz1, err := pluginmgr.AnahtarUret(anahtar1)
	if err != nil {
		t.Fatal(err)
	}
	anahtar2 := filepath.Join(t.TempDir(), "k2.key")
	if _, _, err := pluginmgr.AnahtarUret(anahtar2); err != nil {
		t.Fatal(err)
	}

	p1, _ := ornekAndPaketiUretImzali(t, "imzali_ui", "İmzalı UI", anahtar1)
	d := yeniDeneme(t)
	t.Cleanup(func() { d.u.arayuz.hepsiniDurdur() })
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{}))

	yukle := func(yol string) map[string]any {
		t.Helper()
		var govde bytes.Buffer
		mw := multipart.NewWriter(&govde)
		fw, err := mw.CreateFormFile("dosya", filepath.Base(yol))
		if err != nil {
			t.Fatal(err)
		}
		ham, _ := os.ReadFile(yol)
		_, _ = fw.Write(ham)
		_ = mw.Close()
		r := httptest.NewRequest(http.MethodPost, "/api/eklenti/paket/yukle", &govde)
		r.Host = d.u.sv.adres
		r.AddCookie(&http.Cookie{Name: cerezAdi, Value: d.u.sv.oturum})
		r.Header.Set(istekBasligi, "1")
		r.Header.Set("Content-Type", mw.FormDataContentType())
		w := httptest.NewRecorder()
		d.u.sv.srv.Handler.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("yükle = %d %s", w.Code, w.Body.String())
		}
		return jsonCoz(t, w)["paket"].(map[string]any)
	}

	o1 := yukle(p1)
	if o1["imzali"] != true || o1["yayinciParmakIzi"] != iz1 {
		t.Fatalf("imza önizlemesi = %v", o1)
	}
	if w := d.gonder("/api/eklenti/paket/onayla", map[string]any{"id": o1["id"], "onay": true}); w.Code != http.StatusOK {
		t.Fatalf("onay 1 = %d %s", w.Code, w.Body.String())
	}

	veriYol := wasmeklenti.VeriDizini(d.u.dir, "imzali_ui")
	_ = os.MkdirAll(veriYol, 0o700)
	_ = os.WriteFile(filepath.Join(veriYol, "not.txt"), make([]byte, 512), 0o600)
	if k := kuruluEklentiler(t, d)["imzali_ui"]; k == nil || k["imzali"] != true || k["veriBoyutu"] != float64(512) {
		t.Fatalf("kurulu imzalı bilgi = %v", k)
	}

	if w := d.gonder("/api/eklenti/veri/temizle", map[string]string{"ad": "imzali_ui"}); w.Code != http.StatusOK {
		t.Fatalf("veri temizle = %d %s", w.Code, w.Body.String())
	}
	if k := kuruluEklentiler(t, d)["imzali_ui"]; k["veriBoyutu"] != nil && k["veriBoyutu"] != float64(0) {
		t.Fatalf("veri temizlenmedi = %v", k["veriBoyutu"])
	}

	// Farklı anahtarla imzalanmış güncellemede TOFU uyarısı görünmeli; onaysız 409, onaylı 200.
	p2, _ := ornekAndPaketiUretImzali(t, "imzali_ui", "İmzalı UI", anahtar2)
	o2 := yukle(p2)
	if u, _ := o2["tofuUyari"].(string); u == "" {
		t.Fatalf("TOFU uyarısı bekleniyordu: %v", o2)
	}
	if w := d.gonder("/api/eklenti/paket/onayla", map[string]any{"id": o2["id"], "onay": true}); w.Code != http.StatusConflict {
		t.Fatalf("onaysız anahtar değişimi 409 dönmeliydi, gelen %d", w.Code)
	}
	o2b := yukle(p2)
	if w := d.gonder("/api/eklenti/paket/onayla", map[string]any{"id": o2b["id"], "onay": true, "anahtarDegisimiOnay": true}); w.Code != http.StatusOK {
		t.Fatalf("onaylı anahtar değişimi = %d %s", w.Code, w.Body.String())
	}

	// veriSil: true ile kaldırılınca /data da silinmeli.
	_ = os.MkdirAll(veriYol, 0o700)
	_ = os.WriteFile(filepath.Join(veriYol, "artik.txt"), []byte("123"), 0o600)
	if w := d.gonder("/api/eklenti/kaldir", map[string]any{"ad": "imzali_ui", "veriSil": true}); w.Code != http.StatusOK {
		t.Fatalf("kaldır veriSil = %d %s", w.Code, w.Body.String())
	}
	if b, _, _ := wasmeklenti.VeriBoyutu(d.u.dir, "imzali_ui"); b != 0 {
		t.Fatalf("veriSil sonrası boyut = %d", b)
	}
}

func TestPaket_GuncelleDenetleVeYenidenBaslat(t *testing.T) {
	onceki := dil.Etkin()
	dil.Ayarla("tr")
	t.Cleanup(func() { dil.Ayarla(onceki) })

	var sunulan []byte
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oto.and" {
			_, _ = w.Write(sunulan)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	t.Cleanup(pluginmgr.DenemeIndirmeIstemcisi(srv.Client()))

	p1, _ := ornekAndPaketiUretAyarli(t, "oto_ui", "Oto UI", "1.0.0", srv.URL+"/oto.and", "")
	sunulan, _ = os.ReadFile(p1)

	d := yeniDeneme(t)
	t.Cleanup(func() { d.u.arayuz.hepsiniDurdur() })
	sn, err := pluginapitest.Yeni().Ornek().Baslat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer sn.Kapat()
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{
		APIAdresi: sn.Adres,
		EklentiAnahtari: func(_ string, _ []string) (string, func(), error) {
			return sn.Anahtar, func() {}, nil
		},
	}))

	// Kur
	r := httptest.NewRequest(http.MethodPost, "/api/eklenti/paket/adres", strings.NewReader(`{"adres":"`+srv.URL+`/oto.and"}`))
	r.Host = d.u.sv.adres
	r.AddCookie(&http.Cookie{Name: cerezAdi, Value: d.u.sv.oturum})
	r.Header.Set(istekBasligi, "1")
	w := httptest.NewRecorder()
	d.u.sv.srv.Handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("paket adres = %d %s", w.Code, w.Body.String())
	}
	oz1 := jsonCoz(t, w)["paket"].(map[string]any)
	if w := d.gonder("/api/eklenti/paket/onayla", map[string]any{"id": oz1["id"], "onay": true}); w.Code != http.StatusOK {
		t.Fatalf("onay 1 = %d %s", w.Code, w.Body.String())
	}

	// Başlat -> Çalışıyor ve BellekBayt görünmeli -> Yeniden başlat
	if w := d.gonder("/api/eklenti/ac", map[string]any{"ad": "oto_ui"}); w.Code != http.StatusOK {
		t.Fatalf("ac = %d %s", w.Code, w.Body.String())
	}
	time.Sleep(150 * time.Millisecond)
	info := kuruluEklentiler(t, d)["oto_ui"]
	if info["calisiyor"] != true || info["guncellemeAdresi"] != srv.URL+"/oto.and" {
		t.Fatalf("eklenti bilgisi = %v", info)
	}
	if w := d.gonder("/api/eklenti/yeniden-baslat", map[string]string{"ad": "oto_ui"}); w.Code != http.StatusOK {
		t.Fatalf("yeniden baslat = %d %s", w.Code, w.Body.String())
	}

	// Güncelleme denetle (aynı sürüm -> guncel: true)
	w1 := d.gonder("/api/eklenti/guncelle-denetle", map[string]string{"ad": "oto_ui"})
	if w1.Code != http.StatusOK || jsonCoz(t, w1)["guncel"] != true {
		t.Fatalf("guncel=true bekleniyordu: %d %s", w1.Code, w1.Body.String())
	}

	// Yeni sürüm (1.1.0) yükle -> guncel: false + önizleme
	p2, _ := ornekAndPaketiUretAyarli(t, "oto_ui", "Oto UI", "1.1.0", srv.URL+"/oto.and", "")
	sunulan, _ = os.ReadFile(p2)
	w2 := d.gonder("/api/eklenti/guncelle-denetle", map[string]string{"ad": "oto_ui"})
	if w2.Code != http.StatusOK {
		t.Fatalf("guncelle-denetle 2 = %d %s", w2.Code, w2.Body.String())
	}
	res2 := jsonCoz(t, w2)
	if res2["guncel"] != false {
		t.Fatalf("guncelleme bekleniyordu: %v", res2)
	}
	p2Oz := res2["paket"].(map[string]any)
	if w := d.gonder("/api/eklenti/paket/onayla", map[string]any{"id": p2Oz["id"], "onay": true}); w.Code != http.StatusOK {
		t.Fatalf("guncelleme onayi = %d %s", w.Code, w.Body.String())
	}
	if s, _ := kuruluEklentiler(t, d)["oto_ui"]["surum"].(string); s != "1.1.0" {
		t.Fatalf("güncellenen sürüm = %q", s)
	}
}
