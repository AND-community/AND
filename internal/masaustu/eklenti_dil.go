package masaustu

// eklenti_dil.go — kullanıcı arayüz dilini değiştirince açık eklentilerin
// de yeni dile geçmesi. Arayüz kipindeki eklentiye {"tur":"dil"} mesajı gider;
// yeni dile geçen eklenti aynı mesajla onaylar (bkz. arayuz.TurDil).
// Onaylamayan eklenti (eski sürümle derlenmiş, dil desteği olmayan ya da
// terminalde çalışan) açıldığı dilde kalır: kullanıcıya, yeniden
// başlatılınca geçeceği söylenir.

import (
	"slices"
	"strings"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
)

// dilOnaySuresi, dil değişince eklentilerin yeni dile geçtiğini onaylaması
// için beklenen süredir (testler kısaltır).
var dilOnaySuresi = 5 * time.Second

// eklentilereDilBildir, etkin dili açık eklentilere iletir; hiç beklemez.
func (u *Uygulama) eklentilereDilBildir() {
	kod := dil.Etkin()
	for _, o := range u.arayuz.oturumlar() {
		_ = o.gonder(arayuz.AndMesaji{Tur: arayuz.TurDil, Dil: kod})
	}
	if len(u.eskiDildekiler(kod)) == 0 {
		return
	}
	time.AfterFunc(dilOnaySuresi, func() {
		if dil.Etkin() != kod {
			return // dil yine değişti; o değişikliğin kendi denetimi var
		}
		if adlar := u.eskiDildekiler(kod); len(adlar) > 0 {
			u.yayin.gonder("eklenti-dil",
				dil.F("Yeni dile yeniden başlatılınca geçecek eklentiler: %s", strings.Join(u.eklentiEtiketleri(adlar), ", ")))
		}
	})
}

// eskiDildekiler, hâlâ çalışan ve kod dilinde olmayan eklentilerin adlarıdır.
func (u *Uygulama) eskiDildekiler(kod string) []string {
	var adlar []string
	for _, o := range u.arayuz.oturumlar() {
		o.mu.Lock()
		if !o.bitti && o.dil != kod {
			adlar = append(adlar, o.ad)
		}
		o.mu.Unlock()
	}
	u.term.mu.Lock()
	for _, t := range u.term.liste {
		t.mu.Lock()
		if !t.bitti && t.dil != kod {
			adlar = append(adlar, t.ad)
		}
		t.mu.Unlock()
	}
	u.term.mu.Unlock()
	slices.Sort(adlar)
	return slices.Compact(adlar)
}

// eklentiEtiketleri, eklenti adlarının etkin dildeki görünen adlarıdır.
func (u *Uygulama) eklentiEtiketleri(adlar []string) []string {
	etiketler := slices.Clone(adlar)
	d := u.cek.Load()
	if d == nil {
		return etiketler
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, ad := range adlar {
		for _, p := range d.eklentiler {
			if p.Name() == ad {
				etiketler[i] = etiketi(p)
			}
		}
	}
	return etiketler
}
