package masaustu

import (
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type sahteArkaPlanPencere struct {
	c           chan struct{}
	arkaPlan    bool
	cagri       int
	kapatOnce   sync.Once
	kapatSayisi atomic.Int32
}

func (s *sahteArkaPlanPencere) kapandi() <-chan struct{} { return s.c }
func (s *sahteArkaPlanPencere) kapat() {
	s.kapatSayisi.Add(1)
	s.kapatOnce.Do(func() {
		if s.c != nil {
			close(s.c)
		}
	})
}
func (s *sahteArkaPlanPencere) oneGetir()                {}
func (s *sahteArkaPlanPencere) arkaPlandaTut(etkin bool) {
	s.arkaPlan = etkin
	s.cagri++
}

func TestMasaustuAyarlari_VarsayilanVeKayit(t *testing.T) {
	dir := t.TempDir()
	if !masaustuAyarlariOku(dir).ArkaPlan {
		t.Fatal("varsayılan olarak arka planda çalışma açık olmalı")
	}
	if err := masaustuAyarlariKaydet(dir, masaustuAyarlari{ArkaPlan: false}); err != nil {
		t.Fatalf("kaydet: %v", err)
	}
	if masaustuAyarlariOku(dir).ArkaPlan {
		t.Fatal("kaydedilen false değeri okunamadı")
	}
}

func TestMasaustuAyarlari_API(t *testing.T) {
	d := yeniDeneme(t)
	sahte := &sahteArkaPlanPencere{c: make(chan struct{})}
	d.u.pen = sahte
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{}))

	if o := jsonCoz(t, d.al("/api/oturum")); o["arkaPlanDestekli"] != true {
		t.Fatalf("oturum arkaPlanDestekli = %v", o["arkaPlanDestekli"])
	}

	o := jsonCoz(t, d.al("/api/masaustu/ayarlar"))
	if o["destekli"] != true || o["arkaPlan"] != true {
		t.Fatalf("ilk durum = %v", o)
	}

	w := d.gonder("/api/masaustu/ayarlar", map[string]bool{"arkaPlan": false})
	if w.Code != http.StatusOK {
		t.Fatalf("kapat = %d %s", w.Code, w.Body.String())
	}
	if o = jsonCoz(t, w); o["arkaPlan"] != false || sahte.arkaPlan || sahte.cagri != 1 {
		t.Fatalf("kapattıktan sonra = %v (sahte=%+v)", o, sahte)
	}
	if masaustuAyarlariOku(d.u.dir).ArkaPlan {
		t.Fatal("diske false olarak yazılmalıydı")
	}

	w = d.gonder("/api/masaustu/ayarlar", map[string]bool{"arkaPlan": true})
	if w.Code != http.StatusOK {
		t.Fatalf("aç = %d %s", w.Code, w.Body.String())
	}
	if o = jsonCoz(t, w); o["arkaPlan"] != true || !sahte.arkaPlan || sahte.cagri != 2 {
		t.Fatalf("açtıktan sonra = %v (sahte=%+v)", o, sahte)
	}

	if w := d.gonder("/api/masaustu/ayarlar", map[string]string{}); w.Code != http.StatusBadRequest {
		t.Fatalf("eksik alan = %d", w.Code)
	}
}

func TestKapatIstegi_PencereyiHemenKapatir(t *testing.T) {
	d := yeniDeneme(t)
	sahte := &sahteArkaPlanPencere{c: make(chan struct{})}
	d.u.pen = sahte

	w := d.gonder("/api/kapat", map[string]any{})
	if w.Code != http.StatusOK {
		t.Fatalf("/api/kapat = %d %s", w.Code, w.Body.String())
	}

	select {
	case <-d.u.bitti:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("bitti kanalı zamanında kapanmadı")
	}
	select {
	case <-sahte.kapandi():
	case <-time.After(500 * time.Millisecond):
		t.Fatal("pencere /api/kapat sonrası kapatılmadı")
	}
	if sahte.kapatSayisi.Load() < 1 {
		t.Fatalf("kapatSayisi = %d; en az 1 beklenirdi", sahte.kapatSayisi.Load())
	}

	// Kapat() birden fazla kez güvenle çağrılabilmeli (panik yok, tekrar pencere kapatmaz).
	d.u.Kapat()
	d.u.Kapat()
}
