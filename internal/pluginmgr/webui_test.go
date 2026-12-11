package pluginmgr

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lucian95511/and/pluginapi"
)

func TestWebUIYoluTemizleVePaketDogrulama(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
		ok   bool
	}{
		{"index.html", "index.html", true},
		{"assets/ui/index.html", "index.html", true},
		{"alt/sayfa.htm", "alt/sayfa.htm", true},
		{"../gizli.html", "", false},
		{"_and/sdk.js", "", false},
		{"app.js", "", false},
		{"/kok/index.html", "", false},
		{`alt\index.html`, "", false},
	} {
		got, ok := pluginapi.WebUIYoluTemizle(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("WebUIYoluTemizle(%q) = (%q, %v); (%q, %v) beklendi", tc.in, got, ok, tc.want, tc.ok)
		}
	}

	// Eksik assets/ui dosyası pakette reddedilmeli.
	kok := t.TempDir()
	_ = os.WriteFile(filepath.Join(kok, WasmProgramAdi), []byte("\x00asm\x01\x00\x00\x00"), 0o600)
	_ = os.WriteFile(filepath.Join(kok, ManifestDosyasi), []byte(`{"name":"deneme","label":"Deneme","ui":3,"web_ui":"index.html"}`), 0o600)
	if _, err := Hazirla(kok, "", ""); err == nil {
		t.Fatal("assets/ui yokken Hazirla hata döndürmeliydi")
	}

	// Geçerli assets/ui/index.html ile Hazirla başarılı olmalı ve WebUIDizini bulmalı.
	uiDir := filepath.Join(kok, "assets", "ui")
	_ = os.MkdirAll(uiDir, 0o700)
	_ = os.WriteFile(filepath.Join(uiDir, "index.html"), []byte("<h1>Merhaba</h1>"), 0o600)
	pkt, err := Hazirla(kok, "", "")
	if err != nil {
		t.Fatalf("geçerli web_ui paketi başarısız: %v", err)
	}
	defer pkt.Kapat()

	if pkt.Manifest.WebUI != "index.html" {
		t.Fatalf("Manifest.WebUI = %q, \"index.html\" beklendi", pkt.Manifest.WebUI)
	}
	pl := Plugin{Manifest: pkt.Manifest, ExePath: filepath.Join(pkt.Kok, WasmProgramAdi)}
	dizin, giris, ok := pl.WebUIDizini()
	if !ok || giris != "index.html" || dizin != filepath.Join(pkt.Kok, "assets", "ui") {
		t.Fatalf("WebUIDizini = (%q, %q, %v)", dizin, giris, ok)
	}
}
