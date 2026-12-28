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
	if err != nil || !strings.Contains(string(menu), "application/vnd.and.plugin") || !strings.Contains(string(menu), "--masaustu %u") {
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

// TestMenuKisayoluKaydet: kısayol yoksa eklenir, çalışan bir kısayola
// dokunulmaz, programı silinmiş kısayol yenilenir, paketle kurulu AND atlanır.
func TestMenuKisayoluKaydet(t *testing.T) {
	kok := t.TempDir()
	t.Setenv("HOME", kok)
	t.Setenv("XDG_DATA_HOME", filepath.Join(kok, "data"))
	t.Setenv("PATH", "")
	eski := sistemMenuDosyasi
	t.Cleanup(func() { sistemMenuDosyasi = eski; SimgeKaydet(nil) })
	sistemMenuDosyasi = filepath.Join(kok, "sistem.desktop")
	SimgeKaydet(func() []byte { return []byte("\x89PNG\r\n\x1a\n") })

	yaz := func(yol, icerik string) {
		t.Helper()
		if err := os.WriteFile(yol, []byte(icerik), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	menu := filepath.Join(kok, "data", "applications", "and.desktop")
	kaydet := func(exe string) string {
		t.Helper()
		if err := MenuKisayoluKaydet(exe); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(menu)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(b)
	}

	birinci, ikinci := filepath.Join(kok, "AND 1"), filepath.Join(kok, "and2")
	yaz(birinci, "")
	yaz(ikinci, "")

	yaz(sistemMenuDosyasi, "")
	if got := kaydet(birinci); got != "" {
		t.Fatalf("paketle kurulu AND varken kısayol yazılmamalı: %q", got)
	}
	if err := os.Remove(sistemMenuDosyasi); err != nil {
		t.Fatal(err)
	}

	if got := kaydet(birinci); desktopExecYolu(got) != birinci || strings.Contains(got, "NoDisplay") {
		t.Fatalf("kısayol eklenmedi: %q", got)
	}
	if simge, _ := linuxSimgeYolu(); !linuxDosyaVar(simge) {
		t.Fatal("simge yazılmadı")
	}
	if got := kaydet(ikinci); desktopExecYolu(got) != birinci {
		t.Fatalf("çalışan kısayol değiştirilmemeli: %q", got)
	}
	if err := os.Remove(birinci); err != nil {
		t.Fatal(err)
	}
	if got := kaydet(ikinci); desktopExecYolu(got) != ikinci {
		t.Fatalf("programı silinmiş kısayol yenilenmeliydi: %q", got)
	}
	ozel := "[Desktop Entry]\nExec=and --terminal\n"
	yaz(menu, ozel)
	if got := kaydet(ikinci); got != ozel {
		t.Fatalf("kullanıcının kısayolu değiştirilmemeli: %q", got)
	}
}

func TestLinuxYerelMasaustuVeEklentiKopyalama(t *testing.T) {
	kok := t.TempDir()
	t.Setenv("HOME", kok)
	t.Setenv("XDG_DATA_HOME", filepath.Join(kok, "data"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(kok, "config"))
	t.Setenv("PATH", "")

	cfg := filepath.Join(kok, "config")
	if err := os.MkdirAll(cfg, 0o755); err != nil {
		t.Fatal(err)
	}
	userDirs := "# XDG user dirs\nXDG_DESKTOP_DIR=\"$HOME/Masaüstü\"\n"
	if err := os.WriteFile(filepath.Join(cfg, "user-dirs.dirs"), []byte(userDirs), 0o644); err != nil {
		t.Fatal(err)
	}
	msYol, err := linuxMasaustuKisayolYolu()
	if err != nil {
		t.Fatal(err)
	}
	beklenen := filepath.Join(kok, "Masaüstü", "AND.desktop")
	if msYol != beklenen {
		t.Fatalf("masaustu yolu = %q, beklenen %q", msYol, beklenen)
	}

	kaynak := t.TempDir()
	hedef := t.TempDir()
	alt := filepath.Join(kaynak, "ornek")
	if err := os.MkdirAll(alt, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(alt, "plugin.json"), []byte(`{"name":"ornek"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := eklentileriKopyala(kaynak, hedef); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(hedef, "ornek", "plugin.json")); err != nil {
		t.Fatalf("eklentileriKopyala kopyalamadı: %v", err)
	}
}
