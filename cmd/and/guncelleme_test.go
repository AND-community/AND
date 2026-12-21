package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/updater"
)

// sahteDeneme, guncellemeDongusu'na sırayla verilecek sonuçlardır.
type sahteDeneme struct {
	uygulandi bool
	err       error
}

// donguyuCalistir, döngüyü sonuclar bitene dek çalıştırır ve kaç kez
// denendiğini döndürür. Döngü 5 saniyede bitmezse test başarısız olur.
func donguyuCalistir(t *testing.T, z guncellemeZamanlari, sonuclar []sahteDeneme) int {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	deneme := 0
	bitti := make(chan struct{})
	go func() {
		defer close(bitti)
		guncellemeDongusu(ctx, z, func(context.Context) (bool, error) {
			if deneme >= len(sonuclar) {
				t.Errorf("döngü %d. kez denedi; %d deneme bekleniyordu", deneme+1, len(sonuclar))
				cancel()
				return false, nil
			}
			s := sonuclar[deneme]
			deneme++
			return s.uygulandi, s.err
		})
	}()
	select {
	case <-bitti:
	case <-time.After(5 * time.Second):
		cancel()
		<-bitti
		t.Fatalf("döngü bitmedi; %d deneme yapıldı", deneme)
	}
	return deneme
}

// İndirme ya da denetim başarısız olursa güncelleme bir sonraki açılışı
// beklemez, kısa süre sonra yeniden denenir. Eskiden tek bir hata (ör.
// yavaş bir indirme) güncellemeyi AND kapatılıp açılana dek erteliyordu.
func TestGuncellemeDongusu_HatadanSonraYenidenDener(t *testing.T) {
	z := guncellemeZamanlari{ilk: time.Millisecond, duzenli: time.Hour, hataSonrasi: time.Millisecond}
	hata := errors.New("indirme durdu")
	n := donguyuCalistir(t, z, []sahteDeneme{{err: hata}, {err: hata}, {uygulandi: true}})
	if n != 3 {
		t.Fatalf("%d deneme; 3 beklenirdi", n)
	}
}

// Yeni sürüm yokken döngü bitmez, düzenli aralıklarla yeniden bakar: AND
// günlerce açık kalsa da o arada çıkan sürümü alır.
func TestGuncellemeDongusu_DuzenliBakar(t *testing.T) {
	z := guncellemeZamanlari{ilk: time.Millisecond, duzenli: time.Millisecond, hataSonrasi: time.Hour}
	n := donguyuCalistir(t, z, []sahteDeneme{{}, {}, {uygulandi: true}})
	if n != 3 {
		t.Fatalf("%d deneme; 3 beklenirdi", n)
	}
}

// Güncelleme uygulandıktan sonra döngü durur: yeni exe diskte, yeniden
// başlatılmayı bekliyor; aynı sürüm ikinci kez indirilmemeli.
// (donguyuCalistir fazladan bir denemeyi hata sayar.)
func TestGuncellemeDongusu_UygulayincaDurur(t *testing.T) {
	z := guncellemeZamanlari{ilk: time.Millisecond, duzenli: time.Millisecond, hataSonrasi: time.Millisecond}
	if n := donguyuCalistir(t, z, []sahteDeneme{{uygulandi: true}}); n != 1 {
		t.Fatalf("%d deneme; 1 beklenirdi", n)
	}
}

// AND kapanırken döngü beklemeden çıkar; kapanış yüzünden kesilen bir
// deneme yeniden denenmez.
func TestGuncellemeDongusu_KapanistaCikar(t *testing.T) {
	z := guncellemeZamanlari{ilk: time.Hour, duzenli: time.Hour, hataSonrasi: time.Hour}
	ctx, cancel := context.WithCancel(context.Background())
	bitti := make(chan struct{})
	go func() {
		defer close(bitti)
		guncellemeDongusu(ctx, z, func(context.Context) (bool, error) {
			t.Error("ilk bakıştan önce kapanan döngü denememeli")
			return false, nil
		})
	}()
	cancel()
	select {
	case <-bitti:
	case <-time.After(5 * time.Second):
		t.Fatal("kapanışta döngü çıkmadı")
	}

	z = guncellemeZamanlari{ilk: time.Millisecond, duzenli: time.Millisecond, hataSonrasi: time.Millisecond}
	ctx, cancel = context.WithCancel(context.Background())
	deneme := 0
	bitti = make(chan struct{})
	go func() {
		defer close(bitti)
		guncellemeDongusu(ctx, z, func(ctx context.Context) (bool, error) {
			deneme++
			cancel() // kullanıcı indirme sürerken çıktı
			return false, ctx.Err()
		})
	}()
	select {
	case <-bitti:
	case <-time.After(5 * time.Second):
		t.Fatal("kapanışta kesilen deneme sonrası döngü çıkmadı")
	}
	if deneme != 1 {
		t.Fatalf("%d deneme; 1 beklenirdi", deneme)
	}
}

func TestGuncelleKomutu_ResmiEklentileriDeGunceller(t *testing.T) {
	oncekiDil := dil.Etkin()
	dil.Ayarla("tr")
	t.Cleanup(func() { dil.Ayarla(oncekiDil) })

	eskiDenetle, eskiUygula := guncelleDenetleFn, guncelleUygulaFn
	eskiEklentiUygula, eskiHedefler, eskiImza := guncelleEklentiUygulaFn, guncelleEklentiHedefleriFn, guncelleImzaliMi
	t.Cleanup(func() {
		guncelleDenetleFn, guncelleUygulaFn = eskiDenetle, eskiUygula
		guncelleEklentiUygulaFn, guncelleEklentiHedefleriFn, guncelleImzaliMi = eskiEklentiUygula, eskiHedefler, eskiImza
	})

	guncelleImzaliMi = func() bool { return true }
	guncelleDenetleFn = func(context.Context) (*updater.ReleaseInfo, error) {
		return &updater.ReleaseInfo{TagName: "v1.3.9"}, nil
	}
	guncelleUygulaFn = func(context.Context, *updater.ReleaseInfo) error { return nil }
	guncelleEklentiHedefleriFn = func() []updater.EklentiHedefi {
		return []updater.EklentiHedefi{{Ad: "DeltaX", ExeYolu: "/tmp/DeltaX"}}
	}
	var alinan []updater.EklentiHedefi
	guncelleEklentiUygulaFn = func(_ context.Context, _ *updater.ReleaseInfo, h []updater.EklentiHedefi) ([]string, []error) {
		alinan = h
		return []string{"DeltaX"}, nil
	}

	var buf bytes.Buffer
	if err := guncelleKomutu(&buf); err != nil {
		t.Fatalf("guncelleKomutu: %v", err)
	}
	if len(alinan) != 1 || alinan[0].Ad != "DeltaX" {
		t.Fatalf("eklenti hedefleri iletilmedi: %+v", alinan)
	}
	if !strings.Contains(buf.String(), "AND v1.3.9 ve 1 eklenti kuruldu.") {
		t.Fatalf("beklenen çıktı yok: %q", buf.String())
	}
}
