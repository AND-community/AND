package main

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/updater"
)

// resmiTestOrtami, AND'ın klasörünü geçici bir klasör yapar ve GitHub yerine
// "gazetez" eklentisini sunan sahte bir sürüm kurar.
func resmiTestOrtami(t *testing.T, surumHatasi error) string {
	t.Helper()
	eklentiTestOrtami(t)
	andDir := t.TempDir()
	geriAl := pluginmgr.AndDiziniAyarla(andDir)
	eskiSurum, eskiKatalog, eskiKur := resmiSurumuAl, resmiKatalogAl, resmiEklentiyiKur
	resmiSurumuAl = func(context.Context) (*updater.ReleaseInfo, error) {
		if surumHatasi != nil {
			return nil, surumHatasi
		}
		return &updater.ReleaseInfo{TagName: "v9.0.0"}, nil
	}
	resmiKatalogAl = func(_ context.Context, _ *updater.ReleaseInfo, adlar []string) ([]updater.ResmiEklenti, error) {
		if len(adlar) != 1 || adlar[0] != "gazetez" {
			return nil, nil
		}
		return []updater.ResmiEklenti{{Ad: "gazetez", Manifest: []byte(`{"name":"gazetez","label":"Gazetez","version":"1.0.0","description":"Gazetez paylaşımları","permissions":["forum"]}`)}}, nil
	}
	resmiEklentiyiKur = func(_ context.Context, _ *updater.ReleaseInfo, ad, dizin string) (string, error) {
		klasor := filepath.Join(dizin, ad)
		if err := os.MkdirAll(klasor, 0o755); err != nil {
			return "", err
		}
		ek := ""
		if runtime.GOOS == "windows" {
			ek = ".exe"
		}
		exe := filepath.Join(klasor, "and-plugin-"+ad+ek)
		if err := os.WriteFile(exe, []byte("program"), 0o755); err != nil {
			return "", err
		}
		return exe, os.WriteFile(filepath.Join(klasor, "plugin.json"), []byte(`{"name":"gazetez","label":"Gazetez","version":"1.0.0"}`), 0o644)
	}
	t.Cleanup(func() {
		resmiSurumuAl, resmiKatalogAl, resmiEklentiyiKur = eskiSurum, eskiKatalog, eskiKur
		geriAl()
	})
	return andDir
}

func TestEklentiKomutu_ResmiKurListeKaldir(t *testing.T) {
	andDir := resmiTestOrtami(t, nil)
	klasor := filepath.Join(andDir, "Eklentiler", "gazetez")

	cikti, err := eklentiCalistir(t, "", "liste")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "Kurulabilecek resmi eklentiler: admin, DeltaX, gazetez, ozel_chat")

	cikti, err = eklentiCalistir(t, "h\n", "kur", "Gazetez")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "Gazetez (gazetez) v1.0.0", "AND v9.0.0 resmi sürümü", "Kurulsun mu?", "Kurulmadı.")
	if _, err := os.Stat(klasor); !os.IsNotExist(err) {
		t.Fatal("onaysız kurulum yapılmamalı")
	}

	cikti, err = eklentiCalistir(t, "", "kur", "gazetez", "-e")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "✓ gazetez kuruldu: "+klasor, "ilk açtığında sorulacak")

	cikti, err = eklentiCalistir(t, "", "liste")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "AND'ın Eklentiler klasöründekiler:", "gazetez", "Kurulabilecek resmi eklentiler: admin, DeltaX, ozel_chat (")
	cikti, err = eklentiCalistir(t, "", "kur", "gazetez")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "gazetez zaten kurulu.")

	cikti, err = eklentiCalistir(t, "", "kaldir", "gazetez", "-e")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "✓ gazetez kaldırıldı.")
	if _, err := os.Stat(klasor); !os.IsNotExist(err) {
		t.Fatal("klasör silinmeli")
	}
	if _, err := eklentiCalistir(t, "", "kaldir", "gazetez", "-e"); err == nil || !strings.Contains(err.Error(), "gazetez kurulu değil.") {
		t.Fatalf("kurulu olmayan resmi eklenti: %v", err)
	}
}

// Kurulum yavaş bir bağlantıda da bitebilsin: indirmeye en az 30 dakika
// kalır. Eskiden onay sorusunda geçen süre dahil her şey 5 dakikaya sığmak
// zorundaydı; 32 MB'lık DeltaX yavaş bağlantıda yarıda kesiliyordu.
func TestEklentiKomutu_ResmiKurulumUzunSurebilir(t *testing.T) {
	resmiTestOrtami(t, nil)
	eskiKur := resmiEklentiyiKur
	kalan := time.Duration(-1)
	resmiEklentiyiKur = func(ctx context.Context, info *updater.ReleaseInfo, ad, dizin string) (string, error) {
		kalan = time.Duration(math.MaxInt64)
		if son, ok := ctx.Deadline(); ok {
			kalan = time.Until(son)
		}
		return eskiKur(ctx, info, ad, dizin)
	}
	if _, err := eklentiCalistir(t, "", "kur", "gazetez", "-e"); err != nil {
		t.Fatal(err)
	}
	if kalan < 29*time.Minute {
		t.Fatalf("kurulumun süresi %v; yavaş bağlantıda bitebilmesi için en az 30 dakika olmalı", kalan)
	}
}

func TestEklentiKomutu_ResmiKaynaktanDerlenmis(t *testing.T) {
	resmiTestOrtami(t, updater.ErrResmiSurumDegil)
	_, err := eklentiCalistir(t, "", "kur", "gazetez", "-e")
	if err == nil || !strings.Contains(err.Error(), "hazır sürüm") {
		t.Fatalf("kaynaktan derlenmiş AND resmi eklenti kuramaz demeli: %v", err)
	}
}

func TestEklentiKomutu_ResmiYayimlanmamis(t *testing.T) {
	resmiTestOrtami(t, nil)
	_, err := eklentiCalistir(t, "", "kur", "admin", "-e")
	if err == nil || !strings.Contains(err.Error(), "yayımlanmamış") {
		t.Fatalf("sürümde olmayan eklenti: %v", err)
	}
}

func TestEklentiKomutu_YardimResmi(t *testing.T) {
	eklentiTestOrtami(t)
	cikti, err := eklentiCalistir(t, "", "yardim")
	if err != nil {
		t.Fatal(err)
	}
	icermeli(t, cikti, "kur <ad>", "resmi bir eklentiyi kurar: admin, DeltaX, gazetez, ozel_chat")
}
