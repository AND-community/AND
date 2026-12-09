//go:build windows

package uygulama

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKisayolOlustur(t *testing.T) {
	hedef, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	lnk := filepath.Join(t.TempDir(), "AND.lnk")
	if err := kisayolOlustur(lnk, hedef, "--masaustu", filepath.Dir(hedef), hedef); err != nil {
		t.Fatalf("kisayolOlustur: %v", err)
	}
	veri, err := os.ReadFile(lnk)
	if err != nil {
		t.Fatal(err)
	}
	// Windows Shell Link binary header begins with HeaderSize = 0x0000004C.
	if len(veri) < 76 || veri[0] != 0x4C || veri[1] != 0 || veri[2] != 0 || veri[3] != 0 {
		t.Fatalf("geçersiz .lnk başlığı: %d bayt", len(veri))
	}
}

func TestDurumVeKurulumDizini(t *testing.T) {
	dizin, err := KurulumDizini()
	if err != nil || dizin == "" {
		t.Fatalf("KurulumDizini hata=%v dizin=%q", err, dizin)
	}
	d := Durum()
	if !d.Destekli || d.Dizin != dizin {
		t.Fatalf("Durum beklenen destekli=true ve dizin=%q, gelen=%+v", dizin, d)
	}
}
