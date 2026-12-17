package main

import (
	"context"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lucian95511/and/internal/lisans"
	"github.com/lucian95511/and/internal/updater"
)

func komut(t *testing.T, args ...string) (bool, string) {
	t.Helper()
	var b strings.Builder
	bitti, err := komutSatiri(args, strings.NewReader(""), &b)
	if err != nil {
		t.Fatalf("komutSatiri(%q): %v", args, err)
	}
	return bitti, b.String()
}

func TestKomutSatiriSurumBilgisi(t *testing.T) {
	for _, bayrak := range []string{"--version", "-v"} {
		bitti, cikti := komut(t, bayrak)
		if !bitti {
			t.Fatalf("%s işlenmedi; arayüz açılırdı", bayrak)
		}
		for _, parca := range []string{updater.Version, runtime.Version(), runtime.GOOS + "/" + runtime.GOARCH, lisans.Ad, lisans.KaynakKodu, "--lisans"} {
			if !strings.Contains(cikti, parca) {
				t.Errorf("%s çıktısı %q içermiyor:\n%s", bayrak, parca, cikti)
			}
		}
	}
}

func TestKomutSatiriLisansMetinleriniYazar(t *testing.T) {
	for _, tt := range []struct {
		bayrak string
		want   string
	}{
		{"--lisans", lisans.Metin()},
		{"--license", lisans.Metin()},
		{"--ucuncu-taraf", lisans.UcuncuTaraf()},
		{"--third-party", lisans.UcuncuTaraf()},
	} {
		bitti, cikti := komut(t, tt.bayrak)
		if !bitti {
			t.Errorf("%s işlenmedi", tt.bayrak)
		}
		if cikti != tt.want {
			t.Errorf("%s yanlış metni yazdı (%d bayt, %d beklenirdi)", tt.bayrak, len(cikti), len(tt.want))
		}
	}
}

func TestKomutSatiriYardimHerBayragiAnlatir(t *testing.T) {
	for _, bayrak := range []string{"--help", "-h"} {
		bitti, cikti := komut(t, bayrak)
		if !bitti {
			t.Fatalf("%s işlenmedi", bayrak)
		}
		for _, b := range []string{"--version", "--lisans", "--ucuncu-taraf", "--help", "guncelle"} {
			if !strings.Contains(cikti, b) {
				t.Errorf("%s çıktısı %s bayrağını anlatmıyor:\n%s", bayrak, b, cikti)
			}
		}
	}
}

func TestKomutSatiriGuncelle(t *testing.T) {
	eskiDenetle := guncelleDenetleFn
	eskiBilgi := guncelleBilgiFn
	eskiUygula := guncelleUygulaFn
	eskiImza := guncelleImzaliMi
	t.Cleanup(func() {
		guncelleDenetleFn = eskiDenetle
		guncelleBilgiFn = eskiBilgi
		guncelleUygulaFn = eskiUygula
		guncelleImzaliMi = eskiImza
	})

	// 1) İmzasız kaynak derlemesi: yalnızca son sürümü bildirir, uygula çağrılmaz.
	uygulaSayisi := 0
	guncelleImzaliMi = func() bool { return false }
	guncelleBilgiFn = func(context.Context) (*updater.ReleaseInfo, error) {
		return &updater.ReleaseInfo{TagName: "v9.9.9"}, nil
	}
	guncelleUygulaFn = func(context.Context, *updater.ReleaseInfo) error {
		uygulaSayisi++
		return nil
	}
	bitti, cikti := komut(t, "guncelle")
	if !bitti || !strings.Contains(cikti, "v9.9.9") || uygulaSayisi != 0 {
		t.Fatalf("imzasız derleme yanıtı beklenmedik: bitti=%v uygula=%d cikti=%q", bitti, uygulaSayisi, cikti)
	}

	// 2) Resmi derleme zaten güncel.
	guncelleImzaliMi = func() bool { return true }
	guncelleDenetleFn = func(context.Context) (*updater.ReleaseInfo, error) { return nil, nil }
	bitti, cikti = komut(t, "update")
	if !bitti || !strings.Contains(cikti, updater.Version) || uygulaSayisi != 0 {
		t.Fatalf("güncel yanıtı beklenmedik: bitti=%v uygula=%d cikti=%q", bitti, uygulaSayisi, cikti)
	}

	// 3) Resmi derlemede yeni sürüm varsa uygulanır.
	guncelleDenetleFn = func(context.Context) (*updater.ReleaseInfo, error) {
		return &updater.ReleaseInfo{TagName: "v2.0.0"}, nil
	}
	bitti, cikti = komut(t, "guncelle")
	if !bitti || uygulaSayisi != 1 || !strings.Contains(cikti, "v2.0.0") {
		t.Fatalf("güncelleme uygulama beklenmedik: bitti=%v uygula=%d cikti=%q", bitti, uygulaSayisi, cikti)
	}
}

// "and guncelle" de yavaş bir bağlantıda bitebilsin: indirmeye en az 30
// dakika kalır (eskiden denetim dahil 2 dakikaydı).
func TestKomutSatiriGuncelle_IndirmeUzunSurebilir(t *testing.T) {
	eskiDenetle, eskiUygula, eskiImza := guncelleDenetleFn, guncelleUygulaFn, guncelleImzaliMi
	t.Cleanup(func() { guncelleDenetleFn, guncelleUygulaFn, guncelleImzaliMi = eskiDenetle, eskiUygula, eskiImza })
	guncelleImzaliMi = func() bool { return true }
	guncelleDenetleFn = func(context.Context) (*updater.ReleaseInfo, error) {
		return &updater.ReleaseInfo{TagName: "v2.0.0"}, nil
	}
	kalan := time.Duration(-1)
	guncelleUygulaFn = func(ctx context.Context, _ *updater.ReleaseInfo) error {
		kalan = time.Duration(math.MaxInt64)
		if son, ok := ctx.Deadline(); ok {
			kalan = time.Until(son)
		}
		return nil
	}
	if bitti, cikti := komut(t, "guncelle"); !bitti || !strings.Contains(cikti, "v2.0.0") {
		t.Fatalf("güncelleme uygulanmadı: %q", cikti)
	}
	if kalan < 29*time.Minute {
		t.Fatalf("indirmenin süresi %v; yavaş bağlantıda bitebilmesi için en az 30 dakika olmalı", kalan)
	}
}

func TestKomutSatiriBilinmeyenArgumandaArayuzAcilir(t *testing.T) {
	// Güncelleyici yeniden başlarken argümanları aynen geçirir; bilinmeyen
	// argümanlar eskisi gibi yok sayılır.
	for _, args := range [][]string{nil, {"--bilinmeyen"}, {"dosya.txt"}} {
		bitti, cikti := komut(t, args...)
		if bitti || cikti != "" {
			t.Errorf("komutSatiri(%q) = %v, %q; arayüz açılmalıydı", args, bitti, cikti)
		}
	}
}

func TestZamanliKapat_SuresiDoluncaDoner(t *testing.T) {
	engel := make(chan struct{})
	defer close(engel)

	bas := time.Now()
	zamanliKapat("takilan-kaynak", 60*time.Millisecond, func() error {
		<-engel
		return nil
	})
	if gecen := time.Since(bas); gecen > time.Second {
		t.Fatalf("zamanliKapat %v sürdü; süre sınırında dönmeliydi", gecen)
	}
}
