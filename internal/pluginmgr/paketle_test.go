package pluginmgr

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestPaketle_KaynakVeDerlemeArtiklariniHaricTutar(t *testing.T) {
	kok := t.TempDir()
	dosyalar := map[string]string{
		"plugin.json":       `{"name":"cokludil","label":"Çoklu Dil","version":"1.0.0","min_api":5,"ui":3}`,
		"plugin.wasm":       "\x00asm\x01\x00\x00\x00",
		"Cargo.toml":        "[package]\nname=\"x\"\n",
		"package.json":      "{}",
		"main.c":            "int main(){return 0;}",
		"src/main.rs":       "fn main(){}",
		"assembly/index.ts": "export function _start(): void {}",
		"target/release/x":  "binary-artik",
	}
	for rel, icerik := range dosyalar {
		tam := filepath.Join(kok, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(tam), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(tam, []byte(icerik), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cikti := filepath.Join(t.TempDir(), "cokludil.and")
	if _, err := Paketle(kok, cikti); err != nil {
		t.Fatalf("Paketle = %v", err)
	}

	zr, err := zip.OpenReader(cikti)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()

	var bulunan = map[string]bool{}
	for _, f := range zr.File {
		bulunan[f.Name] = true
	}
	if !bulunan["plugin.json"] || !bulunan["plugin.wasm"] {
		t.Fatalf("plugin.json ve plugin.wasm pakette olmalıydı: %v", bulunan)
	}
	for _, haric := range []string{"Cargo.toml", "package.json", "main.c", "src/main.rs", "assembly/index.ts", "target/release/x"} {
		if bulunan[haric] {
			t.Errorf("kaynak/derleme artığı %s .and paketine girmemeliydi", haric)
		}
	}
}
