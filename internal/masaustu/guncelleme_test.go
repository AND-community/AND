package masaustu

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestGuncellemeYoneticisi_MasaustuVeMobil(t *testing.T) {
	d := yeniDeneme(t)

	// Masaüstü yöneticisi: denetle -> arka planda uygula -> hazir.
	uygulandi := make(chan struct{})
	mg := YeniGuncellemeYoneticisi(GuncellemeAyari{
		Ctx:      t.Context(),
		Dir:      d.u.dir,
		Destekli: true,
		DenetleFn: func(context.Context) (string, any, error) {
			return "v2.0.0", "hedef-v2", nil
		},
		UygulaFn: func(context.Context, any) (string, string, error) {
			defer close(uygulandi)
			return "v2.0.0 indirildi", "", nil
		},
	})
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{GuncellemeDenetim: mg}))

	if w := d.al("/api/guncelleme"); w.Code != http.StatusOK {
		t.Fatalf("GET /api/guncelleme = %d", w.Code)
	}
	if w := d.gonder("/api/guncelleme/denetle", nil); w.Code != http.StatusOK {
		t.Fatalf("POST /api/guncelleme/denetle = %d", w.Code)
	}
	select {
	case <-uygulandi:
	case <-time.After(3 * time.Second):
		t.Fatal("masaüstü uygulama tamamlanmadı")
	}
	for range 20 {
		if mg.Durum().Asama == GuncellemeHazir {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if mg.Durum().Asama != GuncellemeHazir || mg.Durum().YeniSurum != "v2.0.0" {
		t.Fatalf("masaüstü durum = %+v", mg.Durum())
	}

	// Otomatik güncelleme tercihi diske yazılmalı.
	if w := d.gonder("/api/guncelleme/otomatik", map[string]bool{"otomatik": false}); w.Code != http.StatusOK {
		t.Fatalf("POST /api/guncelleme/otomatik = %d", w.Code)
	}
	if OtomatikGuncellemeAcik(d.u.dir) {
		t.Fatal("otomatik güncelleme kapanmalıydı")
	}
	if ok, err := mg.ArkaPlanDenetle(); err != nil || ok {
		t.Fatalf("kapalıyken arka plan denetlemesi çalışmamalıydı: ok=%v err=%v", ok, err)
	}
}

func TestGuncellemeYoneticisi_MobilAkis(t *testing.T) {
	d := yeniDeneme(t)
	mobil := YeniGuncellemeYoneticisi(GuncellemeAyari{
		Ctx:      t.Context(),
		Dir:      d.u.dir,
		Destekli: true,
		Mobil:    true,
		DenetleFn: func(context.Context) (string, any, error) {
			return "v2.1.0", "apk-hedef", nil
		},
		UygulaFn: func(context.Context, any) (string, string, error) {
			return "AND v2.1.0 yüklemeye hazır", "/data/user/0/org.andcommunity.and/files/and_veri/guncelleme/AND-android.apk", nil
		},
	})
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{GuncellemeDenetim: mobil}))

	res := jsonCoz(t, d.gonder("/api/guncelleme/denetle", nil))
	if res["asama"] != GuncellemeMevcut || res["yeniSurum"] != "v2.1.0" {
		t.Fatalf("mobil denetle kullanıcı onayı beklemeliydi: %+v", res)
	}
	if w := d.gonder("/api/guncelleme/uygula", nil); w.Code != http.StatusOK {
		t.Fatalf("POST /api/guncelleme/uygula = %d", w.Code)
	}
	for range 30 {
		if mobil.Durum().Asama == GuncellemeYuklenebilir {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	son := mobil.Durum()
	if son.Asama != GuncellemeYuklenebilir || son.ApkYolu == "" {
		t.Fatalf("mobil APK hazır olmalıydı: %+v", son)
	}
}
