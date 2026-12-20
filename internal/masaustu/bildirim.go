package masaustu

// bildirim.go — masaüstü arayüzünün bildirim merkezi uç noktaları:
// listeleme, okundu işaretleme, silme, temizleme, rahatsız etme ve kaynak
// bazlı sessize alma ayarları.

import (
	"net/http"
	"slices"
	"sort"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

type bildirimKaynagi struct {
	Ad        string `json:"ad"`
	Etiket    string `json:"etiket"`
	Sessiz    bool   `json:"sessiz,omitempty"`
	Okunmamis int    `json:"okunmamis,omitempty"`
}

// bildirimDesteklerMi, kurulu ve etkin bir eklentinin bildirim sisteminde
// yer alıp almayacağını döndürür: yalnızca kurulu, etkin, tema dışı ve
// bildirim izni ("notify") beyan eden eklentiler bildirim sisteminde görünür.
func bildirimDesteklerMi(p pluginmgr.Plugin) bool {
	return p.Enabled &&
		p.Manifest.Category != pluginapi.KategoriTema &&
		slices.Contains(p.Manifest.Permissions, pluginapi.IzinBildirim)
}

// yukluBildirimKaynaklari, bildirim gösterebilecek geçerli kaynakları döndürür:
// AND çekirdeği, yerleşik Forum ile şu an kurulu, etkin ve bildirim destekleyen eklentiler.
func (d *cekirdek) yukluBildirimKaynaklari() map[string]string {
	etiket := map[string]string{
		bildirim.KaynakAND:   "AND",
		bildirim.KaynakForum: dil.T("Forum"),
	}
	d.mu.Lock()
	for _, p := range d.eklentiler {
		if bildirimDesteklerMi(p) {
			etiket[p.Name()] = etiketi(p)
		}
	}
	d.mu.Unlock()
	return etiket
}

// BildirimKaynagiGecerli, belirtilen bildirim kaynağının AND çekirdeği,
// yerleşik Forum ya da şu an kurulu ve etkin bir eklentiye ait olup olmadığını döndürür.
func (u *Uygulama) BildirimKaynagiGecerli(kaynak string) bool {
	if kaynak == "" || kaynak == bildirim.KaynakAND || kaynak == bildirim.KaynakForum {
		return true
	}
	if u == nil {
		return false
	}
	d := u.cek.Load()
	if d == nil {
		return false
	}
	return d.gecerliBildirimKaynagi(kaynak)
}

// GecerliOkunmamisSayisi, yalnızca etkin ve bildirim destekleyen kaynakların
// okunmamış bildirim sayısını döndürür.
func (u *Uygulama) GecerliOkunmamisSayisi() int {
	if u == nil {
		return 0
	}
	d := u.cek.Load()
	if d == nil {
		return 0
	}
	return d.gecerliOkunmamisSayisi()
}

func (d *cekirdek) gecerliBildirimKaynagi(kaynak string) bool {
	if kaynak == "" || kaynak == bildirim.KaynakAND || kaynak == bildirim.KaynakForum {
		return true
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, p := range d.eklentiler {
		if bildirimDesteklerMi(p) && p.Name() == kaynak {
			return true
		}
	}
	return false
}

func (d *cekirdek) gecerliOkunmamisSayisi() int {
	if d.Bildirim == nil {
		return 0
	}
	izinli := d.yukluBildirimKaynaklari()
	n := 0
	for _, b := range d.Bildirim.Listele(bildirim.Filtre{SadeceOkunmamis: true}) {
		if _, ok := izinli[b.Kaynak]; ok {
			n++
		}
	}
	return n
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
	izinli := d.yukluBildirimKaynaklari()
	kaynak := r.URL.Query().Get("kaynak")
	sadeceOkunmamis := r.URL.Query().Get("okunmamis") == "1"
	ham := d.Bildirim.Listele(bildirim.Filtre{
		Kaynak:          kaynak,
		SadeceOkunmamis: sadeceOkunmamis,
	})
	liste := make([]bildirim.Bildirim, 0, len(ham))
	for _, b := range ham {
		if _, ok := izinli[b.Kaynak]; ok {
			liste = append(liste, b)
		}
	}
	kaynakOkunmamis := map[string]int{}
	for _, b := range d.Bildirim.Listele(bildirim.Filtre{SadeceOkunmamis: true}) {
		if _, ok := izinli[b.Kaynak]; ok {
			kaynakOkunmamis[b.Kaynak]++
		}
	}
	ayarlar := d.Bildirim.Ayarlar()
	jsonYaz(w, map[string]any{
		"bildirimler": liste,
		"okunmamis":   d.gecerliOkunmamisSayisi(),
		"ayarlar":     ayarlar,
		"kaynaklar":   bildirimKaynakListesi(izinli, ayarlar, kaynakOkunmamis),
	})
}

func bildirimKaynakListesi(etiket map[string]string, ayarlar bildirim.Ayarlar, okunmamis map[string]int) []bildirimKaynagi {
	out := make([]bildirimKaynagi, 0, len(etiket))
	for ad, et := range etiket {
		out = append(out, bildirimKaynagi{
			Ad:        ad,
			Etiket:    et,
			Sessiz:    ayarlar.SessizKaynaklar[ad],
			Okunmamis: okunmamis[ad],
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
		Grup   string `json:"grup"`
		Okundu *bool  `json:"okundu"`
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
		if istek.Okundu != nil && !*istek.Okundu {
			d.Bildirim.OkunmadiIsaretle(temiz(istek.ID), "")
		} else {
			d.Bildirim.OkunduIsaretle(temiz(istek.ID), "")
		}
	case temiz(istek.Grup) != "":
		d.Bildirim.GrupOkunduIsaretle(temiz(istek.Kaynak), temiz(istek.Grup))
	default:
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	jsonYaz(w, map[string]int{"okunmamis": d.gecerliOkunmamisSayisi()})
}

func (u *Uygulama) bildirimSil(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		ID           string `json:"id"`
		Hepsi        bool   `json:"hepsi"`
		SadeceOkunan bool   `json:"sadeceOkunan"`
		Kaynak       string `json:"kaynak"`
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
	case istek.SadeceOkunan:
		d.Bildirim.OkunanlariTemizle(temiz(istek.Kaynak))
	case istek.Hepsi:
		d.Bildirim.Temizle(temiz(istek.Kaynak))
	case temiz(istek.ID) != "":
		d.Bildirim.Sil(temiz(istek.ID), "")
	default:
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	jsonYaz(w, map[string]int{"okunmamis": d.gecerliOkunmamisSayisi()})
}

func (u *Uygulama) bildirimAyarla(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		RahatsizEtme   *bool  `json:"rahatsizEtme"`
		RahatsizSureDk *int   `json:"rahatsizSureDk"`
		SistemKapali   *bool  `json:"sistemKapali"`
		SesKapali      *bool  `json:"sesKapali"`
		Kaynak         string `json:"kaynak"`
		Sessiz         *bool  `json:"sessiz"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if d.Bildirim == nil {
		jsonYaz(w, map[string]any{"ayarlar": bildirim.Ayarlar{}})
		return
	}
	if istek.RahatsizSureDk != nil {
		dk := *istek.RahatsizSureDk
		var err error
		switch {
		case dk < 0:
			err = d.Bildirim.RahatsizEtmeAyarla(false)
		case dk == 0:
			err = d.Bildirim.RahatsizEtmeSureliAyarla(0)
		default:
			if dk > 24*60 {
				dk = 24 * 60
			}
			err = d.Bildirim.RahatsizEtmeSureliAyarla(time.Duration(dk) * time.Minute)
		}
		if err != nil {
			hataYaz(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else if istek.RahatsizEtme != nil {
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
	if istek.SesKapali != nil {
		if err := d.Bildirim.SesKapaliAyarla(*istek.SesKapali); err != nil {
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

func (u *Uygulama) bildirimTest(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	if d.Bildirim == nil {
		hataYaz(w, http.StatusServiceUnavailable, "")
		return
	}
	b, goster, err := d.Bildirim.Ekle(bildirim.Girdi{
		Kaynak:       bildirim.KaynakAND,
		KaynakEtiket: "AND",
		Baslik:       dil.T("Test bildirimi"),
		Metin:        dil.T("Bildirim sistemi düzgün çalışıyor."),
		Tur:          bildirim.TurIyi,
		Grup:         "test",
	})
	if err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonYaz(w, map[string]any{"ok": true, "bildirim": b, "goster": goster})
}
