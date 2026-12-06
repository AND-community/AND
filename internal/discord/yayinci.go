package discord

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

// oturum, Yayinci'nin bir Discord bağlantısından beklediğidir (*Istemci;
// testlerde sahtesi).
type oturum interface {
	Ayarla(ctx context.Context, e *Etkinlik) error
	Bitti() <-chan struct{}
	Kapat() error
}

// Yayinci, Discord'daki kartı program açık kaldıkça güncel tutar: Discord
// kapalıysa aralıklarla yeniden dener, Discord yeniden başlatılırsa yeniden
// bağlanır, art arda gelen güncellemeleri birleştirir ve Discord'un hız
// sınırını (20 saniyede 5 SET_ACTIVITY) aşmaz. Güncelle eşzamanlı
// çağrılabilir; Calistir bir kez, kendi goroutine'inde çalıştırılır.
type Yayinci struct {
	uygulamaKimligi string

	mu      sync.Mutex
	istenen *Etkinlik // nil: kart yok
	degisti chan struct{}

	// Testler değiştirir.
	baglan      func(ctx context.Context, kimlik string) (oturum, error)
	enAzAralik  time.Duration // iki SET_ACTIVITY arasında
	ilkBekleme  time.Duration // Discord bulunamayınca ilk yeniden deneme
	enUzunBekle time.Duration // yeniden denemeler arasındaki en uzun süre
	gunluk      func(string, ...any)
}

// YeniYayinci, uygulamaKimligi (Discord Developer Portal'daki Application
// ID) ile kart gösteren bir Yayinci döndürür.
func YeniYayinci(uygulamaKimligi string) *Yayinci {
	return &Yayinci{
		uygulamaKimligi: uygulamaKimligi,
		degisti:         make(chan struct{}, 1),
		baglan: func(ctx context.Context, kimlik string) (oturum, error) {
			i, err := Baglan(ctx, kimlik)
			if err != nil {
				return nil, err // nil *Istemci, nil olmayan arayüz olmasın
			}
			return i, nil
		},
		enAzAralik:  4 * time.Second,
		ilkBekleme:  15 * time.Second,
		enUzunBekle: 2 * time.Minute,
		gunluk:      log.Printf,
	}
}

// Guncelle, gösterilecek kartı e yapar. Discord'a hemen (hız sınırı
// izin veriyorsa) ya da bağlanınca iletilir; aynı kart yeniden gönderilmez.
func (y *Yayinci) Guncelle(e Etkinlik) {
	t := e.temiz()
	y.mu.Lock()
	y.istenen = &t
	y.mu.Unlock()
	y.uyar()
}

// Kaldir, kartı kaldırır (bağlantı açık kalır).
func (y *Yayinci) Kaldir() {
	y.mu.Lock()
	y.istenen = nil
	y.mu.Unlock()
	y.uyar()
}

func (y *Yayinci) uyar() {
	select {
	case y.degisti <- struct{}{}:
	default:
	}
}

func (y *Yayinci) simdiki() *Etkinlik {
	y.mu.Lock()
	defer y.mu.Unlock()
	if y.istenen == nil {
		return nil
	}
	e := *y.istenen
	return &e
}

// Calistir, ctx bitene kadar Discord'a bağlı kalmaya çalışır ve kartı
// güncel tutar. ctx bitince kartı kaldırıp döner. Discord uygulama kimliğini
// tanımazsa (kalıcı hata) bunu günlüğe yazar ve döner.
func (y *Yayinci) Calistir(ctx context.Context) {
	bekle := y.ilkBekleme
	yokYazildi := false
	for ctx.Err() == nil {
		o, err := y.baglan(ctx, y.uygulamaKimligi)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			var kh *KapanisHatasi
			if errors.Is(err, ErrUygulamaKimligi) || (errors.As(err, &kh) && kh.Kalici()) {
				y.gunluk("discord: kart gösterilemiyor, uygulama kimliği geçersiz: %v", err)
				return
			}
			// Discord'un kapalı olması olağandır: günlüğe bir kez yazılır.
			if !yokYazildi {
				y.gunluk("discord: bağlanılamadı, arka planda yeniden denenecek: %v", err)
				yokYazildi = true
			}
			if !uyu(ctx, bekle) {
				return
			}
			bekle = min(bekle*2, y.enUzunBekle)
			continue
		}
		y.gunluk("discord: bağlandı, kart gösteriliyor")
		yokYazildi = false
		bekle = y.ilkBekleme
		err = y.sur(ctx, o)
		_ = o.Kapat()
		if ctx.Err() != nil {
			return
		}
		y.gunluk("discord: bağlantı koptu: %v", err)
		// Discord kapanıyor ya da yeniden başlıyor olabilir: biraz bekle.
		if !uyu(ctx, y.enAzAralik) {
			return
		}
	}
}

// sur, tek bir bağlantı boyunca kartı güncel tutar; bağlantı koptuğunda ya da
// ctx bittiğinde döner.
func (y *Yayinci) sur(ctx context.Context, o oturum) error {
	var (
		gonderilen  *Etkinlik
		ilk         = true
		sonGonderim time.Time
		reddedilen  *Etkinlik // Discord'un reddettiği son kart: yeniden denenmez
	)
	for {
		e := y.simdiki()
		ayni := !ilk && esitMi(e, gonderilen)
		reddedildi := e != nil && esitMi(e, reddedilen)
		if !ayni && !reddedildi {
			if kalan := y.enAzAralik - time.Since(sonGonderim); !sonGonderim.IsZero() && kalan > 0 {
				select {
				case <-ctx.Done():
					y.kartiKaldir(o)
					return ctx.Err()
				case <-o.Bitti():
					return ErrKapali
				case <-time.After(kalan):
				}
				continue // beklerken kart yine değişmiş olabilir
			}
			actx, iptal := context.WithTimeout(ctx, yanitSuresi)
			err := o.Ayarla(actx, e)
			iptal()
			sonGonderim = time.Now()
			var komut *KomutHatasi
			switch {
			case err == nil:
				gonderilen, ilk, reddedilen = e, false, nil
			case errors.As(err, &komut):
				y.gunluk("discord: kart reddedildi: %v", err)
				reddedilen = e
			case ctx.Err() != nil:
				y.kartiKaldir(o)
				return ctx.Err()
			default:
				return err // bağlantı koptu ya da Discord yanıt vermiyor
			}
		}
		select {
		case <-ctx.Done():
			y.kartiKaldir(o)
			return ctx.Err()
		case <-o.Bitti():
			return ErrKapali
		case <-y.degisti:
		}
	}
}

// kartiKaldir: bağlantı kapanınca Discord kartı zaten kaldırır; açıkça
// kaldırmak bunu kapanışı beklemeden yapar. Kapanışı geciktirmesin diye kısa.
func (y *Yayinci) kartiKaldir(o oturum) {
	ctx, iptal := context.WithTimeout(context.Background(), time.Second)
	defer iptal()
	_ = o.Ayarla(ctx, nil)
}

func esitMi(a, b *Etkinlik) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Esit(*b)
}

// uyu, d kadar bekler; ctx biterse false döner.
func uyu(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
