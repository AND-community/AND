//go:build linux

package uygulama

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxKurulumVeBaslangic(t *testing.T) {
	kok := t.TempDir()
	t.Setenv("HOME", kok)
	t.Setenv("XDG_DATA_HOME", filepath.Join(kok, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(kok, "config"))
	t.Setenv("PATH", "")

	SimgeKaydet(func() []byte { return []byte("\x89PNG\r\n\x1a\n") })
	t.Cleanup(func() { SimgeKaydet(nil) })

	tasindi, err := MevcutDizindenKur("v1.2.0", KurSecenekleri{
		Masaustu:          true,
		BaslangicDegistir: true,
		Baslangic:         true,
	})
	if err != nil {
		t.Fatalf("MevcutDizindenKur: %v", err)
	}
	if !tasindi {
		t.Fatal("geçici klasörden kurulurken tasindi true olmalıydı")
	}

	d := Durum()
	if !d.Destekli || !d.Kurulu || !d.BaslatMenuKisayolu || !d.MasaustuKisayolu || !d.Baslangic {
		t.Fatalf("Durum beklenmedik: %+v", d)
	}

	menu, err := os.ReadFile(filepath.Join(kok, "data", "applications", "and.desktop"))
	if err != nil || !strings.Contains(string(menu), "application/vnd.and.plugin") {
		t.Fatalf("and.desktop içeriği = %q, err=%v", menu, err)
	}

	if err := BaslangicAyarla(false); err != nil {
		t.Fatalf("BaslangicAyarla(false): %v", err)
	}
	if Durum().Baslangic {
		t.Fatal("autostart kaldırılmalıydı")
	}

	if err := Kaldir("", false); err != nil {
		t.Fatalf("Kaldir: %v", err)
	}
	if d2 := Durum(); d2.Kurulu || d2.BaslatMenuKisayolu || d2.MasaustuKisayolu {
		t.Fatalf("Kaldir sonrası Durum = %+v", d2)
	}
}
