package hesap

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
)

func testKimligi(t *testing.T, dosya, sifre, ad string) *stdcrypto.Identity {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName(ad)
	if err := id.SaveEncrypted(dosya, sifre); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestSifreDegistir(t *testing.T) {
	dosya := filepath.Join(t.TempDir(), "identity.dat")
	id := testKimligi(t, dosya, "eski-sifre-1", "Umut")
	once, _ := os.ReadFile(dosya)

	if _, err := SifreDegistir(dosya, "yanlis-sifre", "Yeni.Sifre-42", ""); !errors.Is(err, stdcrypto.ErrWrongPassphrase) {
		t.Fatalf("yanlış eski şifre: %v", err)
	}
	if sonra, _ := os.ReadFile(dosya); !bytes.Equal(once, sonra) {
		t.Fatal("yanlış eski şifreyle dosya değişmemeli")
	}

	yeni, err := SifreDegistir(dosya, "eski-sifre-1", "Yeni.Sifre-42", "")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(yeni.PublicKey(), id.PublicKey()) || yeni.Name() != "Umut" {
		t.Fatal("şifre değişince kimlik ve ad aynı kalmalı")
	}
	if _, err := stdcrypto.LoadEncrypted(dosya, "eski-sifre-1"); err == nil {
		t.Fatal("eski şifre artık açmamalı")
	}
	if a, err := stdcrypto.LoadEncrypted(dosya, "Yeni.Sifre-42"); err != nil || a.Name() != "Umut" {
		t.Fatalf("yeni şifreyle açılmalı: %v", err)
	}
}

func TestSifreDegistirAdsizDosyayaAdYazar(t *testing.T) {
	dosya := filepath.Join(t.TempDir(), "identity.dat")
	testKimligi(t, dosya, "eski-sifre-1", "")
	if _, err := SifreDegistir(dosya, "eski-sifre-1", "Yeni.Sifre-42", "Öğrenilen"); err != nil {
		t.Fatal(err)
	}
	if a, _ := stdcrypto.LoadEncrypted(dosya, "Yeni.Sifre-42"); a.Name() != "Öğrenilen" {
		t.Fatalf("adsız dosyaya bilinen ad yazılmalı, ad %q", a.Name())
	}
}

func TestCihazlar(t *testing.T) {
	dir := t.TempDir()
	if len(CihazlarOku(dir)) != 0 {
		t.Fatal("başta liste boş olmalı")
	}
	z := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	if err := CihazEkle(dir, Cihaz{ID: "a1", Ad: "Pixel 8", Zaman: z, Yon: YonBuradan}); err != nil {
		t.Fatal(err)
	}
	if err := CihazEkle(dir, Cihaz{ID: "b2", Ad: "MASAUSTU", Zaman: z.Add(time.Hour), Yon: YonBuraya}); err != nil {
		t.Fatal(err)
	}
	l := CihazlarOku(dir)
	if len(l) != 2 || l[0].ID != "b2" || l[1].Ad != "Pixel 8" {
		t.Fatalf("liste (en yeni başta) = %+v", l)
	}
	if err := CihazSil(dir, "b2"); err != nil {
		t.Fatal(err)
	}
	if l := CihazlarOku(dir); len(l) != 1 || l[0].ID != "a1" {
		t.Fatalf("silince = %+v", l)
	}
	if err := CihazSil(dir, "yok"); err == nil {
		t.Fatal("olmayan cihaz silinememeli")
	}
}

func TestCihazlarSinirli(t *testing.T) {
	dir := t.TempDir()
	for i := range cihazSiniri + 5 {
		_ = CihazEkle(dir, Cihaz{ID: string(rune('a'+i%26)) + string(rune('a'+i/26)), Ad: "x", Zaman: time.Unix(int64(i), 0)})
	}
	if n := len(CihazlarOku(dir)); n != cihazSiniri {
		t.Fatalf("liste %d kayıtta kalmalı, %d", cihazSiniri, n)
	}
}

func TestCihazAdi(t *testing.T) {
	if CihazAdi() == "" {
		t.Fatal("cihaz adı boş olmamalı")
	}
}

func TestAdSec(t *testing.T) {
	z := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	durumlar := []struct {
		adaylar []AdAdayi
		want    string
	}{
		{nil, ""},
		{[]AdAdayi{{"anonymous", z}, {"", z.Add(time.Hour)}}, ""},
		{[]AdAdayi{{"Eski Ad", z}, {"Yeni Ad", z.Add(time.Hour)}, {"anonymous", z.Add(2 * time.Hour)}}, "Yeni Ad"},
		{[]AdAdayi{{"  Umut  ", z}}, "Umut"},
	}
	for _, d := range durumlar {
		if got := AdSec(d.adaylar); got != d.want {
			t.Errorf("AdSec(%v) = %q, beklenen %q", d.adaylar, got, d.want)
		}
	}
}

// TestKimlikAdiEszamanli, adın bir yerde okunurken başka yerde (ağdan
// öğrenilince) yazılabildiğini sınar; yarış dedektörü (cgo ister) olmadan da
// eşzamanlı erişimin paniğe yol açmadığını gösterir.
func TestKimlikAdiEszamanli(t *testing.T) {
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 1000 {
				if i%2 == 0 {
					id.SetName("ad")
				} else {
					_ = id.Name()
				}
			}
		})
	}
	wg.Wait()
	if id.Name() != "ad" {
		t.Fatal("ad yazılmalı")
	}
}
