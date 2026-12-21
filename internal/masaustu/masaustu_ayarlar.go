package masaustu

// masaustu_ayarlar.go — masaüstü penceresine özgü kullanıcı tercihleri
// (ör. pencere kapatıldığında sistem tepsisinde arka planda çalışma).
// Veri dizinindeki masaustu.json dosyasında saklanır.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/uygulama"
)

const masaustuAyarDosyasi = "masaustu.json"

type masaustuAyarlari struct {
	ArkaPlan           bool  `json:"arkaPlan"`
	OtomatikGuncelleme *bool `json:"otomatikGuncelleme,omitempty"`
}

// OtomatikGuncellemeAcik, masaustu.json'daki otomatik güncelleme tercihidir
// (tanımlı değilse varsayılan olarak açıktır).
func OtomatikGuncellemeAcik(dir string) bool {
	a := masaustuAyarlariOku(dir)
	if a.OtomatikGuncelleme != nil {
		return *a.OtomatikGuncelleme
	}
	return true
}

// OtomatikGuncellemeKaydet, otomatik güncelleme tercihini diske yazar.
func OtomatikGuncellemeKaydet(dir string, acik bool) error {
	a := masaustuAyarlariOku(dir)
	a.OtomatikGuncelleme = &acik
	return masaustuAyarlariKaydet(dir, a)
}

func varsayilanMasaustuAyarlari() masaustuAyarlari {
	return masaustuAyarlari{ArkaPlan: true}
}

func masaustuAyarlariOku(dir string) masaustuAyarlari {
	a := varsayilanMasaustuAyarlari()
	if dir == "" {
		return a
	}
	veri, err := os.ReadFile(filepath.Join(dir, masaustuAyarDosyasi))
	if err != nil {
		return a
	}
	_ = json.Unmarshal(veri, &a)
	return a
}

func masaustuAyarlariKaydet(dir string, a masaustuAyarlari) error {
	if dir == "" {
		return nil
	}
	veri, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	return dosya.HizliAtomikYaz(filepath.Join(dir, masaustuAyarDosyasi), append(veri, '\n'), 0o600)
}

func (u *Uygulama) arkaPlanDestekli() bool {
	if _, ok := u.pen.(arkaPlanPenceresi); !ok {
		return false
	}
	if k, ok := u.pen.(arkaPlanKontrollu); ok {
		return k.arkaPlanDestekli()
	}
	return true
}

func (u *Uygulama) masaustuAyarYaniti() map[string]bool {
	a := masaustuAyarlariOku(u.dir)
	return map[string]bool{
		"destekli": u.arkaPlanDestekli(),
		"arkaPlan": a.ArkaPlan,
	}
}

func (u *Uygulama) masaustuAyarlariGetir(w http.ResponseWriter, _ *http.Request) {
	jsonYaz(w, u.masaustuAyarYaniti())
}

func (u *Uygulama) masaustuAyarlariKaydetIstek(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		ArkaPlan *bool `json:"arkaPlan"`
	}
	if jsonOku(r, &istek) != nil || istek.ArkaPlan == nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	a := masaustuAyarlariOku(u.dir)
	a.ArkaPlan = *istek.ArkaPlan
	if err := masaustuAyarlariKaydet(u.dir, a); err != nil {
		hataYaz(w, http.StatusInternalServerError, dil.T("Ayarlar kaydedilemedi: ")+err.Error())
		return
	}
	if ap, ok := u.pen.(arkaPlanPenceresi); ok {
		ap.arkaPlandaTut(a.ArkaPlan)
	}
	yanit := map[string]bool{
		"destekli": u.arkaPlanDestekli(),
		"arkaPlan": a.ArkaPlan,
	}
	u.yayin.gonder("masaustu-ayarlar", yanit)
	jsonYaz(w, yanit)
}

func (u *Uygulama) uygulamaDurumu(w http.ResponseWriter, _ *http.Request) {
	jsonYaz(w, uygulama.Durum())
}

func (u *Uygulama) uygulamaBaslangic(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Acik *bool `json:"acik"`
	}
	if jsonOku(r, &istek) != nil || istek.Acik == nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if err := uygulama.BaslangicAyarla(*istek.Acik); err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonYaz(w, uygulama.Durum())
}

func (u *Uygulama) uygulamaKur(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Masaustu *bool `json:"masaustu"`
	}
	_ = jsonOku(r, &istek)
	masaustu := true
	if istek.Masaustu != nil {
		masaustu = *istek.Masaustu
	}
	tasindi, err := uygulama.MevcutDizindenKur(updater.Version, uygulama.KurSecenekleri{Masaustu: masaustu})
	if err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	yanit := map[string]any{
		"durum":             uygulama.Durum(),
		"yenidenBaslatildi": tasindi,
	}
	if tasindi {
		if err := uygulama.Baslat(); err != nil {
			yanit["yenidenBaslatildi"] = false
		} else {
			go func() {
				time.Sleep(200 * time.Millisecond)
				u.bitir()
				if u.pen != nil {
					u.pen.kapat()
				}
			}()
		}
	}
	jsonYaz(w, yanit)
}
