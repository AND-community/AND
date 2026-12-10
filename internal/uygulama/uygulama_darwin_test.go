//go:build darwin

package uygulama

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDarwinKurulumVeBaslangic(t *testing.T) {
	kok := t.TempDir()
	t.Setenv("HOME", kok)
	t.Setenv("PATH", "")

	tasindi, err := MevcutDizindenKur("v1.2.0", KurSecenekleri{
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
	if !d.Destekli || !d.Kurulu || !d.Baslangic {
		t.Fatalf("Durum beklenmedik: %+v", d)
	}
	plist, err := os.ReadFile(filepath.Join(kok, "Applications", "AND.app", "Contents", "Info.plist"))
	if err != nil || !strings.Contains(string(plist), "org.andcommunity.plugin") {
		t.Fatalf("Info.plist = %q, err=%v", plist, err)
	}
	if err := Kaldir("", false); err != nil {
		t.Fatalf("Kaldir: %v", err)
	}
	if Durum().Kurulu {
		t.Fatal("AND.app kaldırılmalıydı")
	}
}
