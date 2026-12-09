package masaustu

// guncelleme.go — masaüstü ve Android için birleşik güncelleme durumu, elle
// denetleme/indirme denetleyicisi ve /api/guncelleme uç noktaları.

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/updater"
)

// GuncellemeAsamasi değerleri.
const (
	GuncellemeBosta        = "bosta"
	GuncellemeDenetleniyor = "denetleniyor"
	GuncellemeIndiriliyor  = "indiriliyor"
	GuncellemeMevcut       = "mevcut"
	GuncellemeHazir        = "hazir"
	GuncellemeYuklenebilir = "yuklenebilir"
	GuncellemeGuncel       = "guncel"
	GuncellemeHata         = "hata"
)

// GuncellemeDurumu, arayüze sunulan anlık güncelleme durumudur.
type GuncellemeDurumu struct {
	Destekli    bool   `json:"destekli"`
	Mobil       bool   `json:"mobil"`
	Otomatik    bool   `json:"otomatik"`
	OrtamKapali bool   `json:"ortamKapali"`
	Asama       string `json:"asama"`
	Mevcut      string `json:"mevcut"`
	Derleme     string `json:"derleme,omitempty"`
	YeniSurum   string `json:"yeniSurum,omitempty"`
	Bildirim    string `json:"bildirim,omitempty"`
	Hata        string `json:"hata,omitempty"`
	ApkYolu     string `json:"apkYolu,omitempty"`
}

// GuncellemeDenetim, masaüstü veya mobil çekirdeğin arayüze bağladığı
// güncelleme denetleyicisidir.
type GuncellemeDenetim interface {
	Durum() GuncellemeDurumu
	OtomatikAyarla(acik bool) (GuncellemeDurumu, error)
	Denetle() (GuncellemeDurumu, error)
	Uygula() (GuncellemeDurumu, error)
	Olaylar() <-chan GuncellemeDurumu
}

// GuncellemeAyari, YeniGuncellemeYoneticisi yapılandırmasıdır.
type GuncellemeAyari struct {
	Ctx         context.Context
	Dir         string
	Destekli    bool
	Mobil       bool
	OrtamKapali bool
	DenetleFn   func(ctx context.Context) (yeniSurum string, hedef any, err error)
	UygulaFn    func(ctx context.Context, hedef any) (bildirim, apkYolu string, err error)
	BilgiFn     func(ctx context.Context) (yeniSurum string, err error)
}

// GuncellemeYoneticisi, durum geçişlerini eşzamanlı güvenli biçimde yürütür.
type GuncellemeYoneticisi struct {
	ayar   GuncellemeAyari
	olayCh chan GuncellemeDurumu

	mu        sync.Mutex
	durum     GuncellemeDurumu
	bekleyen  any
	bildirildi string
}

// YeniGuncellemeYoneticisi, masaüstü ve mobil tarafından paylaşılan denetleyiciyi kurar.
func YeniGuncellemeYoneticisi(ayar GuncellemeAyari) *GuncellemeYoneticisi {
	if ayar.Ctx == nil {
		ayar.Ctx = context.Background()
	}
	otomatik := OtomatikGuncellemeAcik(ayar.Dir)
	if ayar.OrtamKapali {
		otomatik = false
	}
	return &GuncellemeYoneticisi{
		ayar:   ayar,
		olayCh: make(chan GuncellemeDurumu, 16),
		durum: GuncellemeDurumu{
			Destekli:    ayar.Destekli,
			Mobil:       ayar.Mobil,
			Otomatik:    otomatik,
			OrtamKapali: ayar.OrtamKapali,
			Asama:       GuncellemeBosta,
			Mevcut:      updater.Version,
			Derleme:     updater.DerlemeKodu(),
		},
	}
}

func (y *GuncellemeYoneticisi) Olaylar() <-chan GuncellemeDurumu { return y.olayCh }

func (y *GuncellemeYoneticisi) Durum() GuncellemeDurumu {
	y.mu.Lock()
	defer y.mu.Unlock()
	return y.durum
}

func (y *GuncellemeYoneticisi) yayinla(d GuncellemeDurumu) {
	select {
	case y.olayCh <- d:
	default:
	}
}

func (y *GuncellemeYoneticisi) OtomatikAyarla(acik bool) (GuncellemeDurumu, error) {
	if y.ayar.OrtamKapali {
		return y.Durum(), nil
	}
	if err := OtomatikGuncellemeKaydet(y.ayar.Dir, acik); err != nil {
		return y.Durum(), err
	}
	y.mu.Lock()
	y.durum.Otomatik = acik
	d := y.durum
	y.mu.Unlock()
	y.yayinla(d)
	if acik && d.Asama == GuncellemeBosta {
		return y.Denetle()
	}
	return d, nil
}

// OtomatikSurumHazir, arka plan otomatik güncelleme döngüsü yeni bir sürüm
// indirip uyguladığında durumu "hazir" olarak günceller.
func (y *GuncellemeYoneticisi) OtomatikSurumHazir(surum, bildirim string) {
	y.mu.Lock()
	y.durum.Asama = GuncellemeHazir
	y.durum.YeniSurum = surum
	y.durum.Bildirim = bildirim
	y.durum.Hata = ""
	d := y.durum
	y.mu.Unlock()
	y.yayinla(d)
}

// Denetle, arka planda yeni sürüm kontrolü başlatır (devam ediyorsa dokunmaz).
func (y *GuncellemeYoneticisi) Denetle() (GuncellemeDurumu, error) {
	return y.denetleIc(false)
}

// ArkaPlanDenetle, yalnızca otomatik güncelleme açıksa ve henüz denetim
// yapılmıyorsa arka planda sürüm kontrolü yapar.
func (y *GuncellemeYoneticisi) ArkaPlanDenetle() (bool, error) {
	y.mu.Lock()
	if !y.ayar.Destekli || y.ayar.OrtamKapali || !y.durum.Otomatik {
		y.mu.Unlock()
		return false, nil
	}
	if y.durum.Asama == GuncellemeHazir || y.durum.Asama == GuncellemeYuklenebilir {
		y.mu.Unlock()
		return true, nil
	}
	y.mu.Unlock()
	d, err := y.denetleIc(true)
	if err != nil {
		return false, err
	}
	return d.Asama == GuncellemeHazir || d.Asama == GuncellemeMevcut || d.Asama == GuncellemeYuklenebilir, nil
}

func (y *GuncellemeYoneticisi) denetleIc(otomatik bool) (GuncellemeDurumu, error) {
	y.mu.Lock()
	if y.durum.Asama == GuncellemeDenetleniyor || y.durum.Asama == GuncellemeIndiriliyor ||
		y.durum.Asama == GuncellemeHazir || y.durum.Asama == GuncellemeYuklenebilir {
		d := y.durum
		y.mu.Unlock()
		return d, nil
	}
	if !y.ayar.Destekli && y.ayar.BilgiFn == nil {
		d := y.durum
		y.mu.Unlock()
		return d, nil
	}
	y.durum.Asama = GuncellemeDenetleniyor
	y.durum.Hata = ""
	d := y.durum
	y.mu.Unlock()
	if !otomatik {
		y.yayinla(d)
	}

	ctx, cancel := context.WithTimeout(y.ayar.Ctx, 25*time.Second)
	defer cancel()

	if !y.ayar.Destekli && y.ayar.BilgiFn != nil {
		yeniSurum, err := y.ayar.BilgiFn(ctx)
		return y.denetimSonucu(yeniSurum, nil, err, false)
	}
	if y.ayar.DenetleFn == nil {
		return y.denetimSonucu("", nil, nil, false)
	}
	yeniSurum, hedef, err := y.ayar.DenetleFn(ctx)
	d, _ = y.denetimSonucu(yeniSurum, hedef, err, otomatik)
	// Masaüstünde yeni sürüm bulunduğunda indirme arka planda başlar.
	if err == nil && hedef != nil && !y.ayar.Mobil {
		return y.Uygula()
	}
	return d, err
}

func (y *GuncellemeYoneticisi) denetimSonucu(yeniSurum string, hedef any, err error, sessiz bool) (GuncellemeDurumu, error) {
	y.mu.Lock()
	if err != nil {
		if sessiz {
			y.durum.Asama = GuncellemeBosta
		} else {
			y.durum.Asama = GuncellemeHata
			y.durum.Hata = err.Error()
		}
		d := y.durum
		y.mu.Unlock()
		if !sessiz {
			y.yayinla(d)
		}
		return d, err
	}
	if yeniSurum == "" {
		y.durum.Asama = GuncellemeGuncel
		y.durum.YeniSurum = ""
		y.durum.Bildirim = ""
		y.durum.Hata = ""
		y.bekleyen = nil
		d := y.durum
		y.mu.Unlock()
		if !sessiz {
			y.yayinla(d)
		}
		return d, nil
	}
	y.durum.Asama = GuncellemeMevcut
	y.durum.YeniSurum = yeniSurum
	y.durum.Hata = ""
	y.bekleyen = hedef
	y.durum.Bildirim = dil.F("Yeni sürüm hazır: %s", yeniSurum)
	d := y.durum
	y.mu.Unlock()
	if y.ayar.Mobil || !y.ayar.Destekli {
		y.yayinla(d)
	}
	return d, nil
}

// Uygula, bekleyen güncellemeyi arka planda indirip doğrular; ilerleme ve
// sonuç SSE ("guncelleme") ile arayüze iletilir.
func (y *GuncellemeYoneticisi) Uygula() (GuncellemeDurumu, error) {
	y.mu.Lock()
	if !y.ayar.Destekli || y.ayar.UygulaFn == nil {
		d := y.durum
		y.mu.Unlock()
		return d, nil
	}
	if y.durum.Asama == GuncellemeIndiriliyor || y.durum.Asama == GuncellemeHazir || y.durum.Asama == GuncellemeYuklenebilir {
		d := y.durum
		y.mu.Unlock()
		return d, nil
	}
	hedef := y.bekleyen
	if hedef == nil {
		d := y.durum
		y.mu.Unlock()
		return d, nil
	}
	y.durum.Asama = GuncellemeIndiriliyor
	y.durum.Hata = ""
	d := y.durum
	y.mu.Unlock()
	y.yayinla(d)

	go y.uygulaArkaPlanda(hedef)
	return d, nil
}

func (y *GuncellemeYoneticisi) uygulaArkaPlanda(hedef any) {
	ctx, cancel := context.WithTimeout(y.ayar.Ctx, 30*time.Minute)
	defer cancel()
	bildirimMetni, apkYolu, err := y.ayar.UygulaFn(ctx, hedef)
	y.mu.Lock()
	if err != nil {
		y.durum.Asama = GuncellemeHata
		y.durum.Hata = err.Error()
		d := y.durum
		y.mu.Unlock()
		y.yayinla(d)
		return
	}
	if y.ayar.Mobil {
		y.durum.Asama = GuncellemeYuklenebilir
		y.durum.ApkYolu = apkYolu
		y.durum.Bildirim = bildirimMetni
	} else {
		y.durum.Asama = GuncellemeHazir
		y.durum.Bildirim = bildirimMetni
	}
	y.durum.Hata = ""
	d := y.durum
	y.mu.Unlock()
	y.yayinla(d)
}

// ─── HTTP uç noktaları ve olay iletimi ──────────────────────────────────────

func (u *Uygulama) guncellemeIlet(ctx context.Context, d *cekirdek) {
	if d == nil || d.GuncellemeDenetim == nil {
		return
	}
	ch := d.GuncellemeDenetim.Olaylar()
	if ch == nil {
		return
	}
	sonBildirim := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-u.bitti:
			return
		case gd, ok := <-ch:
			if !ok {
				return
			}
			if gd.Bildirim != "" && (gd.Asama == GuncellemeHazir || (gd.Mobil && gd.Asama == GuncellemeMevcut)) {
				u.guncelleme.Store(&gd.Bildirim)
			} else if gd.Asama == GuncellemeGuncel {
				u.guncelleme.Store(nil)
			}
			u.yayin.gonder("guncelleme", gd)
			u.yayin.gonder("durum", u.durumOzeti(d))
			anahtar := gd.Asama + ":" + gd.YeniSurum
			if d.Bildirim != nil && anahtar != sonBildirim &&
				((gd.Mobil && gd.Asama == GuncellemeMevcut && gd.YeniSurum != "") || (!gd.Mobil && gd.Asama == GuncellemeHazir && gd.Bildirim != "")) {
				sonBildirim = anahtar
				metin := gd.Bildirim
				if gd.Mobil {
					metin = dil.F("AND %s yüklenmeye hazır", gd.YeniSurum)
				}
				_, _, _ = d.Bildirim.Ekle(bildirim.Girdi{
					Kaynak:       bildirim.KaynakAND,
					KaynakEtiket: "AND",
					Baslik:       dil.T("Yeni sürüm hazır"),
					Metin:        metin,
					Tur:          bildirim.TurIyi,
					Hedef:        "ayarlar/sistem",
					Grup:         "guncelleme",
				})
			}
		}
	}
}

func guncellemeDurumuGetir(d *cekirdek) GuncellemeDurumu {
	if d != nil && d.GuncellemeDenetim != nil {
		return d.GuncellemeDenetim.Durum()
	}
	return GuncellemeDurumu{
		Asama:   GuncellemeBosta,
		Mevcut:  updater.Version,
		Derleme: updater.DerlemeKodu(),
	}
}

func (u *Uygulama) guncellemeGetir(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	jsonYaz(w, guncellemeDurumuGetir(d))
}

func (u *Uygulama) guncellemeOtomatik(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if d == nil || d.GuncellemeDenetim == nil {
		hataYaz(w, http.StatusConflict, "")
		return
	}
	var istek struct {
		Otomatik *bool `json:"otomatik"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&istek) != nil || istek.Otomatik == nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	gd, err := d.GuncellemeDenetim.OtomatikAyarla(*istek.Otomatik)
	if err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonYaz(w, gd)
}

func (u *Uygulama) guncellemeDenetle(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	if d == nil || d.GuncellemeDenetim == nil {
		hataYaz(w, http.StatusConflict, "")
		return
	}
	gd, err := d.GuncellemeDenetim.Denetle()
	if err != nil && !strings.Contains(gd.Asama, GuncellemeHata) {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonYaz(w, gd)
}

func (u *Uygulama) guncellemeUygula(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	if d == nil || d.GuncellemeDenetim == nil {
		hataYaz(w, http.StatusConflict, "")
		return
	}
	gd, err := d.GuncellemeDenetim.Uygula()
	if err != nil && gd.Asama != GuncellemeHata {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonYaz(w, gd)
}
