package pluginmgr

import (
	"archive/zip"
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gecerliWasmBasligi, asgari geçerli bir WebAssembly modülü bayt dizisidir
// (\0asm sürüm 1). programPlatformu gerçek modül içeriğini çalıştırmaz; yalnızca
// başlığı denetler.
var gecerliWasmBasligi = []byte{0x00, 'a', 's', 'm', 0x01, 0x00, 0x00, 0x00}

func zipBaytlariUret(t *testing.T, dosyalar map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for ad, icerik := range dosyalar {
		w, err := zw.Create(ad)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(icerik); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWasmPaket_PaketleHazirlaKurKaldir(t *testing.T) {
	kaynak := t.TempDir()
	manifest := `{"name":"hava_wasm","label":"Hava Durumu","version":"1.2.0","author":"Topluluk","ui":1,"permissions":["notify"]}`
	if err := os.WriteFile(filepath.Join(kaynak, "plugin.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(kaynak, "plugin.wasm"), gecerliWasmBasligi, 0o644); err != nil {
		t.Fatal(err)
	}
	// Kaynak Go dosyaları .and paketine dahil edilmemeli.
	if err := os.WriteFile(filepath.Join(kaynak, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(kaynak, "README.md"), []byte("# Hava\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	hedef := filepath.Join(t.TempDir(), "cikti", "hava_wasm.and")
	sonuc, err := Paketle(kaynak, hedef)
	if err != nil {
		t.Fatalf("Paketle: %v", err)
	}
	if sonuc.DosyaSayisi != 3 { // plugin.json + plugin.wasm + README.md
		t.Fatalf("DosyaSayisi = %d, beklenen 3", sonuc.DosyaSayisi)
	}
	if sonuc.Manifest.Name != "hava_wasm" || sonuc.Ozet == "" {
		t.Fatalf("sonuç beklenmedik: %+v", sonuc)
	}

	dataDir := t.TempDir()
	p, err := Hazirla(hedef, KullaniciDizini(dataDir), sonuc.Ozet)
	if err != nil {
		t.Fatalf("Hazirla: %v", err)
	}
	defer p.Kapat()
	if !p.Wasm || p.Platform != "wasm/wasi" || filepath.Base(p.Program) != "plugin.wasm" {
		t.Fatalf("hazırlanan WASM paketi beklenmedik: Wasm=%v Platform=%s Program=%s", p.Wasm, p.Platform, p.Program)
	}
	if _, err := os.Stat(filepath.Join(p.Kok, "main.go")); !os.IsNotExist(err) {
		t.Fatal("main.go paket içine alınmamalıydı")
	}

	k, guncelleme, err := Kur(dataDir, p)
	if err != nil {
		t.Fatalf("Kur: %v", err)
	}
	if guncelleme || !k.Wasm || k.Program != "plugin.wasm" {
		t.Fatalf("kurulum kaydı = %+v, guncelleme=%v", k, guncelleme)
	}

	harici := DiscoverHarici(dataDir, nil)
	if len(harici) != 1 || !harici[0].WasmMi() || harici[0].Name() != "hava_wasm" {
		t.Fatalf("DiscoverHarici = %+v", harici)
	}
	if err := Dogrula(harici[0]); err != nil {
		t.Fatalf("Dogrula: %v", err)
	}

	// Okuyucudan hazırlama (tarayıcı yüklemesi).
	ham, _ := os.ReadFile(hedef)
	p2, err := HazirlaOkuyucu(bytes.NewReader(ham), "yuklenen.and", KullaniciDizini(dataDir), "")
	if err != nil {
		t.Fatalf("HazirlaOkuyucu: %v", err)
	}
	if !p2.Wasm || p2.Kaynak != "yuklenen.and" {
		t.Fatalf("p2 = %+v", p2)
	}
	_ = p2.Kapat()

	if err := Kaldir(dataDir, "hava_wasm"); err != nil {
		t.Fatalf("Kaldir: %v", err)
	}
	if len(DiscoverHarici(dataDir, nil)) != 0 {
		t.Fatal("kaldırılan eklenti hâlâ görünüyor")
	}
}

func TestWasmPaket_Reddedilenler(t *testing.T) {
	t.Run("ui_eksik", func(t *testing.T) {
		z := zipBaytlariUret(t, map[string][]byte{
			"plugin.json": []byte(`{"name":"deneme","label":"Deneme","version":"1.0.0"}`),
			"plugin.wasm": gecerliWasmBasligi,
		})
		yol := filepath.Join(t.TempDir(), "deneme.and")
		_ = os.WriteFile(yol, z, 0o644)
		if _, err := Hazirla(yol, "", ""); err == nil {
			t.Fatal("ui: 1 olmayan .and paketi reddedilmeli")
		}
	})

	t.Run("bozuk_wasm_basligi", func(t *testing.T) {
		z := zipBaytlariUret(t, map[string][]byte{
			"plugin.json": []byte(`{"name":"deneme","label":"Deneme","version":"1.0.0","ui":1}`),
			"plugin.wasm": []byte("MZnotwasm"),
		})
		yol := filepath.Join(t.TempDir(), "sahte.and")
		_ = os.WriteFile(yol, z, 0o644)
		if _, err := Hazirla(yol, "", ""); err == nil {
			t.Fatal("geçersiz WASM başlığı reddedilmeli")
		}
	})

	t.Run("zip_slip", func(t *testing.T) {
		z := zipBaytlariUret(t, map[string][]byte{
			"../kacak.txt": []byte("x"),
			"plugin.json":  []byte(`{"name":"deneme","label":"Deneme","version":"1.0.0","ui":1}`),
			"plugin.wasm":  gecerliWasmBasligi,
		})
		yol := filepath.Join(t.TempDir(), "kacak.and")
		_ = os.WriteFile(yol, z, 0o644)
		if _, err := Hazirla(yol, "", ""); err == nil {
			t.Fatal("zip slip yolu reddedilmeli")
		}
	})
}

func testPNGUret(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestWasmPaket_DeterministikAndignoreVeSimge(t *testing.T) {
	kaynak := t.TempDir()
	_ = os.WriteFile(filepath.Join(kaynak, "plugin.json"), []byte(`{"name":"simge_deneme","label":"Simge","version":"1.0.0","ui":1}`), 0o644)
	_ = os.WriteFile(filepath.Join(kaynak, "plugin.wasm"), gecerliWasmBasligi, 0o644)
	_ = os.WriteFile(filepath.Join(kaynak, "icon.png"), testPNGUret(t), 0o644)
	_ = os.WriteFile(filepath.Join(kaynak, ".andignore"), []byte("# yorum\ngecici/\n*.bak\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(kaynak, "gecici"), 0o755)
	_ = os.WriteFile(filepath.Join(kaynak, "gecici", "gizli.txt"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(kaynak, "eski.bak"), []byte("x"), 0o644)
	_ = os.MkdirAll(filepath.Join(kaynak, "assets"), 0o755)
	_ = os.WriteFile(filepath.Join(kaynak, "assets", "bilgi.txt"), []byte("varlik"), 0o644)

	cikti1 := filepath.Join(t.TempDir(), "bir.and")
	s1, err := Paketle(kaynak, cikti1)
	if err != nil {
		t.Fatalf("Paketle 1: %v", err)
	}

	// Dosya değiştirme zamanı değişse bile .and arşivi deterministik olmalı.
	eskiZaman := time.Date(2024, 5, 10, 12, 0, 0, 0, time.UTC)
	_ = os.Chtimes(filepath.Join(kaynak, "assets", "bilgi.txt"), eskiZaman, eskiZaman)
	cikti2 := filepath.Join(t.TempDir(), "iki.and")
	s2, err := Paketle(kaynak, cikti2)
	if err != nil {
		t.Fatalf("Paketle 2: %v", err)
	}
	if s1.Ozet != s2.Ozet {
		t.Fatalf("deterministik olmayan özetler: %s != %s", s1.Ozet, s2.Ozet)
	}

	p, err := Hazirla(cikti1, "", "")
	if err != nil {
		t.Fatalf("Hazirla: %v", err)
	}
	defer p.Kapat()
	if !strings.HasPrefix(p.Simge, "data:image/png;base64,") {
		t.Fatalf("Simge beklenmedik: %q", p.Simge)
	}
	if _, err := os.Stat(filepath.Join(p.Kok, "eski.bak")); !os.IsNotExist(err) {
		t.Fatal(".andignore *.bak dosyasını atlamalıydı")
	}
	if _, err := os.Stat(filepath.Join(p.Kok, "gecici")); !os.IsNotExist(err) {
		t.Fatal(".andignore gecici/ klasörünü atlamalıydı")
	}
}

func TestWasmPaket_ImzaVeTOFU(t *testing.T) {
	anahtar1 := filepath.Join(t.TempDir(), "dev1.key")
	acik1, iz1, err := AnahtarUret(anahtar1)
	if err != nil {
		t.Fatalf("AnahtarUret 1: %v", err)
	}
	anahtar2 := filepath.Join(t.TempDir(), "dev2.key")
	_, _, err = AnahtarUret(anahtar2)
	if err != nil {
		t.Fatalf("AnahtarUret 2: %v", err)
	}

	kaynak := t.TempDir()
	_ = os.WriteFile(filepath.Join(kaynak, "plugin.json"), []byte(`{"name":"imzali_eklenti","label":"İmzalı","version":"1.0.0","ui":1}`), 0o644)
	_ = os.WriteFile(filepath.Join(kaynak, "plugin.wasm"), gecerliWasmBasligi, 0o644)
	_ = os.MkdirAll(filepath.Join(kaynak, "assets"), 0o755)
	_ = os.WriteFile(filepath.Join(kaynak, "assets", "sablon.txt"), []byte("merhaba"), 0o644)

	imzaliAnd := filepath.Join(t.TempDir(), "imzali.and")
	sonuc, err := PaketleAyarli(kaynak, imzaliAnd, PaketleAyar{AnahtarYolu: anahtar1})
	if err != nil {
		t.Fatalf("PaketleAyarli: %v", err)
	}
	if !sonuc.Imzali || sonuc.YayinciAnahtari != acik1 || sonuc.ParmakIzi != iz1 {
		t.Fatalf("imza sonucu beklenmedik: %+v", sonuc)
	}

	dataDir := t.TempDir()
	p, err := Hazirla(imzaliAnd, KullaniciDizini(dataDir), "")
	if err != nil {
		t.Fatalf("Hazirla imzalı: %v", err)
	}
	if !p.Imzali || p.ParmakIzi != iz1 {
		t.Fatalf("Hazirla imza bilgisi eksik: Imzali=%v ParmakIzi=%s", p.Imzali, p.ParmakIzi)
	}
	if _, _, err := Kur(dataDir, p); err != nil {
		_ = p.Kapat()
		t.Fatalf("Kur imzalı: %v", err)
	}
	_ = p.Kapat()

	// Kurulum sonrası asset dosyası ya da ekstra dosya değişirse Dogrula reddetmeli.
	harici := DiscoverHarici(dataDir, nil)
	if len(harici) != 1 {
		t.Fatalf("DiscoverHarici len=%d", len(harici))
	}
	assetYolu := filepath.Join(filepath.Dir(harici[0].ExePath), "assets", "sablon.txt")
	_ = os.WriteFile(assetYolu, []byte("kurcalandi"), 0o644)
	if err := Dogrula(harici[0]); err == nil {
		t.Fatal("değişen asset dosyası Dogrula tarafından reddedilmeli")
	}
	_ = os.WriteFile(assetYolu, []byte("merhaba"), 0o644)
	if err := Dogrula(harici[0]); err != nil {
		t.Fatalf("geri alınınca Dogrula geçmeli: %v", err)
	}

	// Kurcalanmış .and arşivi (içindeki asset değişmiş) Hazirla tarafından reddedilmeli.
	bozukZip := zipBaytlariUret(t, map[string][]byte{
		"plugin.json":       []byte(`{"name":"imzali_eklenti","label":"İmzalı","version":"1.0.1","ui":1}`),
		"plugin.wasm":       gecerliWasmBasligi,
		"assets/sablon.txt": []byte("degisti"),
		ImzaDosyasi: func() []byte {
			b, _ := os.ReadFile(filepath.Join(filepath.Dir(harici[0].ExePath), ImzaDosyasi))
			return b
		}(),
	})
	bozukYol := filepath.Join(t.TempDir(), "kurcalanmis.and")
	_ = os.WriteFile(bozukYol, bozukZip, 0o644)
	if _, err := Hazirla(bozukYol, "", ""); err == nil {
		t.Fatal("imzası dosya içeriğiyle uyuşmayan .and reddedilmeli")
	}

	// PaketiImzala + TOFU koruması (farklı anahtarla güncelleme varsayılan reddedilmeli).
	imzasiz := filepath.Join(t.TempDir(), "imzasiz.and")
	_ = os.WriteFile(filepath.Join(kaynak, "plugin.json"), []byte(`{"name":"imzali_eklenti","label":"İmzalı","version":"1.1.0","ui":1}`), 0o644)
	if _, err := Paketle(kaynak, imzasiz); err != nil {
		t.Fatal(err)
	}
	pImzasiz, err := Hazirla(imzasiz, KullaniciDizini(dataDir), "")
	if err != nil {
		t.Fatal(err)
	}
	if TOFUHatasi(dataDir, pImzasiz) == "" {
		t.Fatal("TOFUHatasi imzasız güncelleme için uyarı vermeliydi")
	}
	if _, _, err := Kur(dataDir, pImzasiz); !errors.Is(err, ErrImzaAnahtariDegisti) {
		t.Fatalf("imzalıdan imzasıza sessiz güncelleme reddedilmeliydi, err=%v", err)
	}
	_ = pImzasiz.Kapat()

	if s2, err := PaketiImzala(imzasiz, anahtar2); err != nil || !s2.Imzali {
		t.Fatalf("PaketiImzala 2: %+v err=%v", s2, err)
	}
	pFarkli, err := Hazirla(imzasiz, KullaniciDizini(dataDir), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Kur(dataDir, pFarkli); !errors.Is(err, ErrImzaAnahtariDegisti) {
		t.Fatalf("farklı anahtarla güncelleme reddedilmeliydi, err=%v", err)
	}
	// Açık onayla anahtar değişimi geçebilmeli.
	pFarkli.AnahtarDegisimiIzinli = true
	if _, guncelleme, err := Kur(dataDir, pFarkli); err != nil || !guncelleme {
		t.Fatalf("onaylı anahtar değişimi geçmeliydi: err=%v guncelleme=%v", err, guncelleme)
	}
	_ = pFarkli.Kapat()
}
