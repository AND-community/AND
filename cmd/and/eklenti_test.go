package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/wasmeklenti"
)

// eklentiTestOrtami, komutların gerçek veri dizinine dokunmaması için geçici
// bir veri dizini kurar ve arayüz dilini Türkçeye sabitler.
func eklentiTestOrtami(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	eski := eklentiVeriDizini
	eklentiVeriDizini = func() (string, error) { return dir, nil }
	onceki := dil.Etkin()
	dil.Ayarla("tr")
	t.Cleanup(func() {
		eklentiVeriDizini = eski
		dil.Ayarla(onceki)
	})
	return dir
}

func eklentiCalistir(t *testing.T, girdi string, args ...string) (string, error) {
	t.Helper()
	var b strings.Builder
	bitti, err := komutSatiri(append([]string{"eklenti"}, args...), strings.NewReader(girdi), &b)
	if !bitti {
		t.Fatalf("%q işlenmedi; arayüz açılırdı", args)
	}
	return b.String(), err
}

// ornekEklentiKlasoru, testin kendi ikilisini program olarak taşıyan bir
// eklenti klasörüdür (kurulum programı çalıştırmaz, yalnızca başlığını okur).
func ornekEklentiKlasoru(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	program, err := os.ReadFile(exe)
	if err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	manifest := `{"name":"hava","label":"Hava Durumu","version":"1.0.0","author":"Deneme","permissions":["forum"]}`
	if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	ek := ""
	if runtime.GOOS == "windows" {
		ek = ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, "and-plugin-hava"+ek), program, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func icermeli(t *testing.T, cikti string, parcalar ...string) {
	t.Helper()
	for _, p := range parcalar {
		if !strings.Contains(cikti, p) {
			t.Errorf("çıktıda %q yok:\n%s", p, cikti)
		}
	}
}

func TestEklentiKomutu_KurListeKaldir(t *testing.T) {
	dir := eklentiTestOrtami(t)
	paket := ornekEklentiKlasoru(t)

	cikti, err := eklentiCalistir(t, "", "dogrula", paket)
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "Hava Durumu (hava) v1.0.0", "Forum", "kurulabilir")
	if len(pluginmgr.Kurulumlar(dir)) != 0 {
		t.Fatal("dogrula hiçbir şey kurmamalı")
	}

	// Onay verilmezse kurulmaz.
	cikti, err = eklentiCalistir(t, "h\n", "kur", paket)
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "AND'la birlikte gelmiyor", "Kurulsun mu?", "Kurulmadı.")
	if len(pluginmgr.Kurulumlar(dir)) != 0 {
		t.Fatal("onaysız kurulum yapılmamalı")
	}

	cikti, err = eklentiCalistir(t, "e\n", "kur", paket)
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "✓ hava kuruldu", "ilk açtığında sorulacak")
	if _, ok := pluginmgr.Kurulumlar(dir)["hava"]; !ok {
		t.Fatal("kurulmadı")
	}

	cikti, err = eklentiCalistir(t, "", "liste")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "Dışarıdan kurulanlar", "hava", "v1.0.0", "Hava Durumu", "Forum")

	cikti, err = eklentiCalistir(t, "", "kur", "--evet", paket)
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "zaten kurulu (v1.0.0)", "✓ hava güncellendi")

	cikti, err = eklentiCalistir(t, "", "kaldir", "hava", "-e")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "✓ hava kaldırıldı.")
	if _, err := eklentiCalistir(t, "", "kaldir", "hava", "-e"); err == nil || !strings.Contains(err.Error(), "dışarıdan kurulmuş bir eklenti yok") {
		t.Fatalf("ikinci kaldırma: %v", err)
	}
}

func TestEklentiKomutu_IngilizceAdlar(t *testing.T) {
	eklentiTestOrtami(t)
	var b strings.Builder
	bitti, err := komutSatiri([]string{"plugin", "list"}, strings.NewReader(""), &b)
	if !bitti || err != nil {
		t.Fatalf("plugin list: %v %v", bitti, err)
	}
	icermeli(t, b.String(), "Dışarıdan kurulmuş eklenti yok")
}

func TestEklentiKomutu_Yeni(t *testing.T) {
	eklentiTestOrtami(t)
	hedef := filepath.Join(t.TempDir(), "hava")
	cikti, err := eklentiCalistir(t, "", "yeni", "hava", hedef, "--yazar", "Ayşe", "--modul=github.com/ayse/hava")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "✓ hava eklentisi oluşturuldu", "go run . --deneme", "and eklenti kur .")
	gomod, err := os.ReadFile(filepath.Join(hedef, "go.mod"))
	if err != nil || !strings.HasPrefix(string(gomod), "module github.com/ayse/hava") {
		t.Fatalf("go.mod: %v\n%s", err, gomod)
	}
	if _, err := eklentiCalistir(t, "", "yeni", "hava", hedef); err == nil {
		t.Fatal("dolu klasöre oluşturma reddedilmeli")
	}
	if _, err := eklentiCalistir(t, "", "yeni", "hava", t.TempDir()+"/x", "--and", t.TempDir()); err == nil {
		t.Fatal("AND olmayan bir --and klasörü reddedilmeli")
	}
}

func TestEklentiKomutu_Hatalar(t *testing.T) {
	eklentiTestOrtami(t)
	for _, args := range [][]string{
		{"bilinmez"},
		{"kur"},
		{"kur", "a", "b"},
		{"kaldir"},
		{"kur", "x", "--sha256"},
		{"kur", "x", "--bilinmez"},
		{"kur", filepath.Join(t.TempDir(), "yok.zip")},
		{"yeni"},
	} {
		if _, err := eklentiCalistir(t, "", args...); err == nil {
			t.Errorf("%q hata vermeliydi", args)
		}
	}
	cikti, err := eklentiCalistir(t, "")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "and eklenti <komut>", "kur <klasör|arşiv|https-adresi>", "yeni <ad> [klasör]")
}

func TestEklentiArgumanlari(t *testing.T) {
	b, err := eklentiArgumanlari([]string{"-e", "paket.zip", "--sha256=abc", "--and", "../AND", "--", "-tireli"})
	if err != nil {
		t.Fatal(err)
	}
	if !b.evet || b.sha256 != "abc" || b.and != "../AND" || strings.Join(b.konum, ",") != "paket.zip,-tireli" {
		t.Fatalf("bayraklar = %+v", b)
	}
}

func TestOnayla(t *testing.T) {
	var b strings.Builder
	for girdi, beklenen := range map[string]bool{"e\n": true, "EVET\n": true, "yes\r\n": true, "\n": false, "h\n": false, "": false, "evetmi\n": false} {
		if onayla(strings.NewReader(girdi), &b, "?") != beklenen {
			t.Errorf("onayla(%q) != %v", girdi, beklenen)
		}
	}
}

func TestEklentiKomutu_YeniWasmVePaketle(t *testing.T) {
	eklentiTestOrtami(t)
	hedef := filepath.Join(t.TempDir(), "wasm_eklenti")
	cikti, err := eklentiCalistir(t, "", "yeni", "wasm_eklenti", hedef, "--wasm")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "✓ wasm_eklenti eklentisi oluşturuldu", "and eklenti paketle .")

	// Geçerli WASM başlığı koyup paketle + kur + doğrula döngüsünü test et.
	if err := os.WriteFile(filepath.Join(hedef, "plugin.wasm"), []byte{0x00, 'a', 's', 'm', 0x01, 0x00, 0x00, 0x00}, 0o644); err != nil {
		t.Fatal(err)
	}
	paketYolu := filepath.Join(t.TempDir(), "wasm_eklenti.and")
	pCikti, err := eklentiCalistir(t, "", "paketle", hedef, "-o", paketYolu)
	if err != nil {
		t.Fatalf("paketle: %v", err)
	}
	icermeli(t, pCikti, "✓ ", "paketi oluşturuldu", "SHA-256:")

	dCikti, err := eklentiCalistir(t, "", "dogrula", paketYolu)
	if err != nil {
		t.Fatalf("dogrula .and: %v", err)
	}
	icermeli(t, dCikti, "wasm/wasi", "İzole korumalı alan (.and)")

	kCikti, err := eklentiCalistir(t, "", "kur", "--evet", paketYolu)
	if err != nil {
		t.Fatalf("kur .and: %v", err)
	}
	icermeli(t, kCikti, "✓ wasm_eklenti kuruldu")
}

func TestEklentiKomutu_ImzaVeVeriYonetimi(t *testing.T) {
	dir := eklentiTestOrtami(t)
	anahtar1 := filepath.Join(t.TempDir(), "dev1.key")
	a1Cikti, err := eklentiCalistir(t, "", "anahtar", anahtar1)
	if err != nil {
		t.Fatalf("anahtar 1: %v", err)
	}
	icermeli(t, a1Cikti, "Eklenti imza anahtarı oluşturuldu", "Parmak izi")

	anahtar2 := filepath.Join(t.TempDir(), "dev2.key")
	if _, err := eklentiCalistir(t, "", "anahtar", anahtar2); err != nil {
		t.Fatalf("anahtar 2: %v", err)
	}

	proje := t.TempDir()
	_ = os.WriteFile(filepath.Join(proje, "plugin.json"), []byte(`{"name":"imzali_cli","label":"İmzalı CLI","version":"1.0.0","ui":1}`), 0o644)
	_ = os.WriteFile(filepath.Join(proje, "plugin.wasm"), []byte{0x00, 'a', 's', 'm', 0x01, 0x00, 0x00, 0x00}, 0o644)

	paket1 := filepath.Join(t.TempDir(), "imzali_cli.and")
	pCikti, err := eklentiCalistir(t, "", "paketle", proje, "-o", paket1, "--imzala", anahtar1)
	if err != nil {
		t.Fatalf("paketle --imzala: %v", err)
	}
	icermeli(t, pCikti, "Geliştirici imzası eklendi")

	dCikti, err := eklentiCalistir(t, "", "dogrula", paket1)
	if err != nil {
		t.Fatalf("dogrula imzalı: %v", err)
	}
	icermeli(t, dCikti, "Geliştirici imzası doğrulandı")

	if _, err := eklentiCalistir(t, "", "kur", "-e", paket1); err != nil {
		t.Fatalf("kur imzalı: %v", err)
	}

	// Veri dizini oluştur ve listeleme + temizleme komutlarını doğrula.
	veriYol := wasmeklenti.VeriDizini(dir, "imzali_cli")
	_ = os.MkdirAll(veriYol, 0o700)
	_ = os.WriteFile(filepath.Join(veriYol, "durum.json"), make([]byte, 2048), 0o600)

	lCikti, err := eklentiCalistir(t, "", "liste")
	if err != nil {
		t.Fatalf("liste: %v", err)
	}
	icermeli(t, lCikti, "imzali_cli", "İmzalı:", "2.0 KB")

	vCikti, err := eklentiCalistir(t, "", "veri", "temizle", "imzali_cli", "-e")
	if err != nil {
		t.Fatalf("veri temizle: %v", err)
	}
	icermeli(t, vCikti, "✓ imzali_cli verileri temizlendi.")
	if b, _, _ := wasmeklenti.VeriBoyutu(dir, "imzali_cli"); b != 0 {
		t.Fatalf("veri boyutu temizlendikten sonra = %d", b)
	}

	// Farklı anahtarla imzalanan güncelleme TOFU ile engellenmeli; bayrakla geçmeli.
	paket2 := filepath.Join(t.TempDir(), "imzali_cli_v2.and")
	_ = os.WriteFile(filepath.Join(proje, "plugin.json"), []byte(`{"name":"imzali_cli","label":"İmzalı CLI","version":"1.1.0","ui":1}`), 0o644)
	if _, err := eklentiCalistir(t, "", "paketle", proje, "-o", paket2); err != nil {
		t.Fatal(err)
	}
	if _, err := eklentiCalistir(t, "", "imzala", paket2, anahtar2); err != nil {
		t.Fatalf("imzala: %v", err)
	}
	if _, err := eklentiCalistir(t, "", "kur", "-e", paket2); err == nil {
		t.Fatal("farklı anahtarla güncelleme varsayılan reddedilmeliydi")
	}
	if _, err := eklentiCalistir(t, "", "kur", "-e", "--anahtar-degisimi-evet", paket2); err != nil {
		t.Fatalf("anahtar değişimi onaylı kurulum geçmeliydi: %v", err)
	}

	_ = os.MkdirAll(veriYol, 0o700)
	_ = os.WriteFile(filepath.Join(veriYol, "silinecek.txt"), []byte("x"), 0o600)
	kCikti, err := eklentiCalistir(t, "", "kaldir", "imzali_cli", "-e", "--veri")
	if err != nil {
		t.Fatalf("kaldir --veri: %v", err)
	}
	icermeli(t, kCikti, "✓ imzali_cli kaldırıldı.", "✓ imzali_cli verileri temizlendi.")
	if b, _, _ := wasmeklenti.VeriBoyutu(dir, "imzali_cli"); b != 0 {
		t.Fatalf("--veri sonrası veri boyutu = %d", b)
	}
}

func TestEklentiKomutu_UpdateURL(t *testing.T) {
	dir := eklentiTestOrtami(t)
	anahtar := filepath.Join(t.TempDir(), "u.key")
	if _, _, err := pluginmgr.AnahtarUret(anahtar); err != nil {
		t.Fatal(err)
	}

	proje := t.TempDir()
	var guncelBayt []byte
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/app.and" {
			_, _ = w.Write(guncelBayt)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	t.Cleanup(pluginmgr.DenemeIndirmeIstemcisi(srv.Client()))

	yazManifest := func(surum string) {
		m := `{"name":"oto_cli","label":"Oto CLI","version":"` + surum + `","ui":1,"update_url":"` + srv.URL + `/app.and"}`
		_ = os.WriteFile(filepath.Join(proje, "plugin.json"), []byte(m), 0o644)
	}
	yazManifest("1.0.0")
	_ = os.WriteFile(filepath.Join(proje, "plugin.wasm"), []byte{0x00, 'a', 's', 'm', 0x01, 0x00, 0x00, 0x00}, 0o644)

	p1 := filepath.Join(t.TempDir(), "oto1.and")
	if _, err := eklentiCalistir(t, "", "paketle", proje, "-o", p1, "--imzala", anahtar); err != nil {
		t.Fatal(err)
	}
	guncelBayt, _ = os.ReadFile(p1)
	if _, err := eklentiCalistir(t, "", "kur", "-e", p1); err != nil {
		t.Fatal(err)
	}

	g1, err := eklentiCalistir(t, "", "guncelle", "oto_cli")
	if err != nil {
		t.Fatalf("guncelle 1: %v", err)
	}
	icermeli(t, g1, "zaten güncel")

	yazManifest("1.2.0")
	p2 := filepath.Join(t.TempDir(), "oto2.and")
	if _, err := eklentiCalistir(t, "", "paketle", proje, "-o", p2, "--imzala", anahtar); err != nil {
		t.Fatal(err)
	}
	guncelBayt, _ = os.ReadFile(p2)

	g2, err := eklentiCalistir(t, "", "guncelle", "oto_cli", "-e")
	if err != nil {
		t.Fatalf("guncelle 2: %v", err)
	}
	icermeli(t, g2, "✓ oto_cli güncellendi")
	if k := pluginmgr.Kurulumlar(dir)["oto_cli"]; k.Surum != "1.2.0" {
		t.Fatalf("güncellenen sürüm = %+v", k)
	}
}

func TestEklentiKomutu_CokluDilVeWebUI(t *testing.T) {
	eklentiTestOrtami(t)
	hedef := filepath.Join(t.TempDir(), "rust_web")
	cikti, err := eklentiCalistir(t, "", "yeni", "rust_web", hedef, "--dil", "rust", "--webui")
	if err != nil {
		t.Fatalf("rust --webui: %v", err)
	}
	icermeli(t, cikti, "✓ rust_web eklentisi oluşturuldu", "cargo build --target wasm32-wasip1 --release", "and eklenti paketle .")
	if _, err := os.Stat(filepath.Join(hedef, "assets", "ui", "index.html")); err != nil {
		t.Fatalf("assets/ui/index.html eksik: %v", err)
	}
}
