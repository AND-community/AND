package pluginmgr

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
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
