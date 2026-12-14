package mobile

import (
	"os"
	"path/filepath"
	"testing"
)

// Android'de ev uygulamanın files klasörü, geçici klasör onun and_gecici'si
// olur: eklentilerin geçici dosyaları gönderilebilir, veri dizini ev
// klasörünün içinde ama ondan ayrı kalır.
func TestAndroidKlasorleri(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("TMPDIR", "")
	files := t.TempDir()
	androidKlasorleriniKur(filepath.Join(files, "and_veri"))
	if ev := os.Getenv("HOME"); ev != files {
		t.Errorf("HOME = %q; %q beklenirdi", ev, files)
	}
	gecici := os.Getenv("TMPDIR")
	if gecici != filepath.Join(files, "and_gecici") {
		t.Fatalf("TMPDIR = %q", gecici)
	}
	if st, err := os.Stat(gecici); err != nil || !st.IsDir() {
		t.Fatalf("geçici klasör yok: %v", err)
	}

	// Göreli ya da kökteki bir veri dizininde dokunulmaz.
	t.Setenv("HOME", "ayni")
	for _, d := range []string{"and_veri", string(filepath.Separator) + "and_veri"} {
		androidKlasorleriniKur(d)
		if ev := os.Getenv("HOME"); ev != "ayni" {
			t.Errorf("%q için HOME değişti: %q", d, ev)
		}
	}
}
