package discord

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// sahteOturum, Yayinci'nin gönderdiklerini kaydeder.
type sahteOturum struct {
	mu        sync.Mutex
	kartlar   []*Etkinlik
	reddet    func(*Etkinlik) error
	bitti     chan struct{}
	kapatOnce sync.Once
	geldi     chan struct{}
}

func yeniSahteOturum() *sahteOturum {
	return &sahteOturum{bitti: make(chan struct{}), geldi: make(chan struct{}, 64)}
}

func (o *sahteOturum) Ayarla(ctx context.Context, e *Etkinlik) error {
	o.mu.Lock()
	o.kartlar = append(o.kartlar, e)
	r := o.reddet
	o.mu.Unlock()
	o.geldi <- struct{}{}
	if r != nil {
		return r(e)
	}
	return nil
}

func (o *sahteOturum) Bitti() <-chan struct{} { return o.bitti }
func (o *sahteOturum) Kapat() error {
	o.kapatOnce.Do(func() { close(o.bitti) })
	return nil
}

func (o *sahteOturum) gonderilenler() []*Etkinlik {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]*Etkinlik(nil), o.kartlar...)
}

func (o *sahteOturum) bekle(t *testing.T, n int) []*Etkinlik {
	t.Helper()
	son := time.After(3 * time.Second)
	for len(o.gonderilenler()) < n {
		select {
		case <-o.geldi:
		case <-son:
			t.Fatalf("%d kart beklenirdi, %d geldi", n, len(o.gonderilenler()))
		}
	}
	return o.gonderilenler()
}

func testYayinci(baglan func(context.Context, string) (oturum, error)) (*Yayinci, *gunlukKaydi) {
	g := &gunlukKaydi{}
	y := YeniYayinci(testKimlik)
	y.baglan = baglan
	y.enAzAralik = 30 * time.Millisecond
	y.ilkBekleme = 10 * time.Millisecond
	y.enUzunBekle = 40 * time.Millisecond
	y.gunluk = g.yaz
	return y, g
}

type gunlukKaydi struct {
	mu       sync.Mutex
	satirlar []string
}

func (g *gunlukKaydi) yaz(b string, a ...any) {
	g.mu.Lock()
	g.satirlar = append(g.satirlar, fmt.Sprintf(b, a...))
	g.mu.Unlock()
}

func (g *gunlukKaydi) say() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.satirlar)
}

func calistir(t *testing.T, y *Yayinci) (iptal func()) {
	ctx, c := context.WithCancel(context.Background())
	bitti := make(chan struct{})
	go func() { y.Calistir(ctx); close(bitti) }()
	return func() {
		c()
		select {
		case <-bitti:
		case <-time.After(2 * time.Second):
			t.Fatal("Calistir iptalden sonra dönmedi")
		}
	}
}

func TestYayinciDiscordAcilincaBaglanir(t *testing.T) {
	o := yeniSahteOturum()
	var mu sync.Mutex
	deneme := 0
	y, g := testYayinci(func(context.Context, string) (oturum, error) {
		mu.Lock()
		defer mu.Unlock()
		deneme++
		if deneme <= 3 {
			return nil, ErrDiscordYok
		}
		return o, nil
	})
	y.Guncelle(Etkinlik{Ayrinti: "AND açık"})
	iptal := calistir(t, y)
	k := o.bekle(t, 1)
	if k[0] == nil || k[0].Ayrinti != "AND açık" {
		t.Fatalf("ilk kart yanlış: %+v", k[0])
	}
	iptal()
	// Kapanışta kart kaldırılır.
	if k := o.gonderilenler(); k[len(k)-1] != nil {
		t.Fatalf("kapanışta kart kaldırılmadı: %+v", k[len(k)-1])
	}
	// Discord bulunamadı satırı her denemede değil, bir kez yazılır.
	if n := g.say(); n != 2 { // "bağlanılamadı" + "bağlandı"
		t.Fatalf("günlük satırı %d, 2 beklenirdi: %v", n, g.satirlar)
	}
}

func TestYayinciGuncellemeleriBirlestirir(t *testing.T) {
	o := yeniSahteOturum()
	y, _ := testYayinci(func(context.Context, string) (oturum, error) { return o, nil })
	y.Guncelle(Etkinlik{Durum: "1 eş"})
	iptal := calistir(t, y)
	defer iptal()
	o.bekle(t, 1)

	// Hız sınırı süresi içinde gelen güncellemelerden yalnızca sonuncusu
	// gönderilir.
	for n := 2; n <= 9; n++ {
		y.Guncelle(Etkinlik{Durum: fmt.Sprintf("%d eş", n)})
	}
	k := o.bekle(t, 2)
	time.Sleep(100 * time.Millisecond)
	k = o.gonderilenler()
	if len(k) != 2 || k[1].Durum != "9 eş" {
		t.Fatalf("birleştirilmiş tek güncelleme beklenirdi: %d kart, son %+v", len(k), k[len(k)-1])
	}

	// Aynı kart yeniden gönderilmez.
	y.Guncelle(Etkinlik{Durum: "9 eş"})
	time.Sleep(100 * time.Millisecond)
	if n := len(o.gonderilenler()); n != 2 {
		t.Fatalf("aynı kart yeniden gönderildi (%d)", n)
	}
}

func TestYayinciYenidenBaglanir(t *testing.T) {
	ilk, ikinci := yeniSahteOturum(), yeniSahteOturum()
	var mu sync.Mutex
	sira := []*sahteOturum{ilk, ikinci}
	y, _ := testYayinci(func(context.Context, string) (oturum, error) {
		mu.Lock()
		defer mu.Unlock()
		if len(sira) == 0 {
			return nil, ErrDiscordYok
		}
		o := sira[0]
		sira = sira[1:]
		return o, nil
	})
	y.Guncelle(Etkinlik{Ayrinti: "AND"})
	iptal := calistir(t, y)
	defer iptal()
	ilk.bekle(t, 1)
	_ = ilk.Kapat() // Discord yeniden başlatıldı
	if k := ikinci.bekle(t, 1); k[0] == nil || k[0].Ayrinti != "AND" {
		t.Fatalf("yeni bağlantıda kart yeniden gönderilmeli: %+v", k)
	}
}

func TestYayinciKaliciHatadaDurur(t *testing.T) {
	y, g := testYayinci(func(context.Context, string) (oturum, error) {
		return nil, &KapanisHatasi{Kod: 4000, Mesaj: "Invalid Client ID"}
	})
	bitti := make(chan struct{})
	go func() { y.Calistir(context.Background()); close(bitti) }()
	select {
	case <-bitti:
	case <-time.After(2 * time.Second):
		t.Fatal("geçersiz kimlikle yeniden denemeyi sürdürdü")
	}
	if g.say() != 1 {
		t.Fatalf("bir günlük satırı beklenirdi: %v", g.satirlar)
	}
}

func TestYayinciReddedilenKartiTekrarlamaz(t *testing.T) {
	o := yeniSahteOturum()
	o.reddet = func(e *Etkinlik) error {
		if e != nil && e.Durum == "kötü" {
			return &KomutHatasi{Kod: 4000, Mesaj: "geçersiz"}
		}
		return nil
	}
	y, _ := testYayinci(func(context.Context, string) (oturum, error) { return o, nil })
	y.Guncelle(Etkinlik{Durum: "kötü"})
	iptal := calistir(t, y)
	defer iptal()
	o.bekle(t, 1)
	y.uyar() // aynı kart için yeniden uyarı
	time.Sleep(100 * time.Millisecond)
	if n := len(o.gonderilenler()); n != 1 {
		t.Fatalf("reddedilen kart %d kez gönderildi", n)
	}
	select {
	case <-o.Bitti():
		t.Fatal("reddedilen kart bağlantıyı koparmamalı")
	default:
	}
	y.Guncelle(Etkinlik{Durum: "iyi"})
	if k := o.bekle(t, 2); k[1].Durum != "iyi" {
		t.Fatalf("düzeltilmiş kart gönderilmeli: %+v", k[1])
	}
}

func TestYayinciKaldir(t *testing.T) {
	o := yeniSahteOturum()
	y, _ := testYayinci(func(context.Context, string) (oturum, error) { return o, nil })
	y.Guncelle(Etkinlik{Ayrinti: "AND"})
	iptal := calistir(t, y)
	defer iptal()
	o.bekle(t, 1)
	y.Kaldir()
	if k := o.bekle(t, 2); k[1] != nil {
		t.Fatalf("kart kaldırılmalı: %+v", k[1])
	}
}
