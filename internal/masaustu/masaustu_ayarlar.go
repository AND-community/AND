package masaustu

// masaustu_ayarlar.go — masaüstü penceresine özgü kullanıcı tercihleri
// (ör. pencere kapatıldığında sistem tepsisinde arka planda çalışma).
// Veri dizinindeki masaustu.json dosyasında saklanır.

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/dosya"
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
	_, ok := u.pen.(arkaPlanPenceresi)
	return ok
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
