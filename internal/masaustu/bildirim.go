package masaustu

// bildirim.go — masaüstü arayüzünün bildirim merkezi uç noktaları:
// listeleme, okundu işaretleme, silme, temizleme, rahatsız etme ve kaynak
// bazlı sessize alma ayarları.

import (
	"net/http"
	"sort"

	"github.com/lucian95511/and/internal/bildirim"
)

type bildirimKaynagi struct {
	Ad     string `json:"ad"`
	Etiket string `json:"etiket"`
	Sessiz bool   `json:"sessiz,omitempty"`
}

func (u *Uygulama) bildirimListesi(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if d.Bildirim == nil {
		jsonYaz(w, map[string]any{
			"bildirimler": []bildirim.Bildirim{},
			"okunmamis":   0,
			"ayarlar":     bildirim.Ayarlar{},
			"kaynaklar":   []bildirimKaynagi{},
		})
		return
	}
	kaynak := r.URL.Query().Get("kaynak")
	sadeceOkunmamis := r.URL.Query().Get("okunmamis") == "1"
	liste := d.Bildirim.Listele(bildirim.Filtre{
		Kaynak:          kaynak,
		SadeceOkunmamis: sadeceOkunmamis,
	})
	if liste == nil {
		liste = []bildirim.Bildirim{}
	}
	ayarlar := d.Bildirim.Ayarlar()
	jsonYaz(w, map[string]any{
		"bildirimler": liste,
		"okunmamis":   d.Bildirim.OkunmamisSayisi(),
		"ayarlar":     ayarlar,
		"kaynaklar":   d.bildirimKaynaklari(liste, ayarlar),
	})
}

func (d *cekirdek) bildirimKaynaklari(liste []bildirim.Bildirim, ayarlar bildirim.Ayarlar) []bildirimKaynagi {
	etiket := map[string]string{
		bildirim.KaynakAND: "AND",
	}
	d.mu.Lock()
	for _, p := range d.eklentiler {
		if p.Enabled {
			etiket[p.Name()] = etiketi(p)
		}
	}
	d.mu.Unlock()
	for _, b := range liste {
		if _, ok := etiket[b.Kaynak]; !ok {
			if b.KaynakEtiket != "" {
				etiket[b.Kaynak] = b.KaynakEtiket
			} else {
				etiket[b.Kaynak] = b.Kaynak
			}
		}
	}
	for k := range ayarlar.SessizKaynaklar {
		if _, ok := etiket[k]; !ok {
			etiket[k] = k
		}
	}
	out := make([]bildirimKaynagi, 0, len(etiket))
	for ad, et := range etiket {
		out = append(out, bildirimKaynagi{
			Ad:     ad,
			Etiket: et,
			Sessiz: ayarlar.SessizKaynaklar[ad],
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Ad == bildirim.KaynakAND {
			return true
		}
		if out[j].Ad == bildirim.KaynakAND {
			return false
		}
		return out[i].Etiket < out[j].Etiket
	})
	return out
}

func (u *Uygulama) bildirimOkundu(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		ID     string `json:"id"`
		Hepsi  bool   `json:"hepsi"`
		Kaynak string `json:"kaynak"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if d.Bildirim == nil {
		jsonYaz(w, map[string]int{"okunmamis": 0})
		return
	}
	switch {
	case istek.Hepsi:
		d.Bildirim.HepsiniOkunduIsaretle(temiz(istek.Kaynak))
	case temiz(istek.ID) != "":
		d.Bildirim.OkunduIsaretle(temiz(istek.ID), "")
	default:
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	jsonYaz(w, map[string]int{"okunmamis": d.Bildirim.OkunmamisSayisi()})
}

func (u *Uygulama) bildirimSil(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		ID     string `json:"id"`
		Hepsi  bool   `json:"hepsi"`
		Kaynak string `json:"kaynak"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if d.Bildirim == nil {
		jsonYaz(w, map[string]int{"okunmamis": 0})
		return
	}
	switch {
	case istek.Hepsi:
		d.Bildirim.Temizle(temiz(istek.Kaynak))
	case temiz(istek.ID) != "":
		d.Bildirim.Sil(temiz(istek.ID), "")
	default:
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	jsonYaz(w, map[string]int{"okunmamis": d.Bildirim.OkunmamisSayisi()})
}

func (u *Uygulama) bildirimAyarla(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		RahatsizEtme *bool  `json:"rahatsizEtme"`
		SistemKapali *bool  `json:"sistemKapali"`
		Kaynak       string `json:"kaynak"`
		Sessiz       *bool  `json:"sessiz"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if d.Bildirim == nil {
		jsonYaz(w, map[string]any{"ayarlar": bildirim.Ayarlar{}})
		return
	}
	if istek.RahatsizEtme != nil {
		if err := d.Bildirim.RahatsizEtmeAyarla(*istek.RahatsizEtme); err != nil {
			hataYaz(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if istek.SistemKapali != nil {
		if err := d.Bildirim.SistemKapaliAyarla(*istek.SistemKapali); err != nil {
			hataYaz(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if k := temiz(istek.Kaynak); k != "" && istek.Sessiz != nil {
		if err := d.Bildirim.KaynakSessizAyarla(k, *istek.Sessiz); err != nil {
			hataYaz(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	jsonYaz(w, map[string]any{"ayarlar": d.Bildirim.Ayarlar()})
}
