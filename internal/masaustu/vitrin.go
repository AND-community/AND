package masaustu

// vitrin.go — merkeziyetsiz P2P Topluluk Vitrini HTTP uç noktaları.

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	pkgvitrin "github.com/lucian95511/and/internal/vitrin"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
)

type vitrinOgesiYanit struct {
	Ad          string      `json:"ad"`
	Etiket      string      `json:"etiket"`
	Aciklama    string      `json:"aciklama,omitempty"`
	Surum       string      `json:"surum"`
	Yazar       string      `json:"yazar,omitempty"`
	Kategori    string      `json:"kategori"`
	KategoriKod string      `json:"kategoriKodu"`
	Izinler     []izinOzeti `json:"izinler,omitempty"`
	WebUI       bool        `json:"webUI,omitempty"`
	IndirmeURL  string      `json:"indirmeURL"`
	SHA256      string      `json:"sha256"`
	Yayinci     string      `json:"yayinci"`
	ParmakIzi   string      `json:"parmakIzi"`
	Guncellendi string      `json:"guncellendi"`
	Kurulu      bool        `json:"kurulu"`
	Kendi       bool        `json:"kendi"`
}

func (u *Uygulama) vitrinListesi(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if d.Vitrin == nil {
		jsonYaz(w, map[string]any{"etkin": false, "kayitlar": []vitrinOgesiYanit{}})
		return
	}
	arama := strings.TrimSpace(r.URL.Query().Get("arama"))
	kuruluAdlar := map[string]bool{}
	d.mu.Lock()
	for _, p := range d.eklentiler {
		kuruluAdlar[strings.ToLower(p.Name())] = true
	}
	d.mu.Unlock()

	ham := d.Vitrin.Listele(arama)
	out := make([]vitrinOgesiYanit, 0, len(ham))
	for _, k := range ham {
		kat, _ := pluginapi.EklentiKategorisiBul(k.Kategori)
		out = append(out, vitrinOgesiYanit{
			Ad:          k.Ad,
			Etiket:      pluginui.Safe(k.Etiket),
			Aciklama:    pluginui.Safe(k.Aciklama),
			Surum:       pluginui.Safe(k.Surum),
			Yazar:       pluginui.Safe(k.Yazar),
			Kategori:    dil.T(kat.Baslik),
			KategoriKod: kat.Ad,
			Izinler:     izinOzetleri(k.Izinler),
			WebUI:       k.WebUI,
			IndirmeURL:  k.IndirmeURL,
			SHA256:      k.SHA256,
			Yayinci:     k.Yayinci,
			ParmakIzi:   pluginmgr.AnahtarParmakIzi(k.Yayinci),
			Guncellendi: k.Guncellendi.UTC().Format(time.RFC3339),
			Kurulu:      kuruluAdlar[strings.ToLower(k.Ad)],
			Kendi:       d.anahtar != "" && k.Yayinci == d.anahtar,
		})
	}
	jsonYaz(w, map[string]any{"etkin": true, "kayitlar": out})
}

func (u *Uygulama) vitrinYayinla(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if d.Vitrin == nil {
		hataYaz(w, http.StatusServiceUnavailable, dil.T("Vitrin hizmeti henüz hazır değil."))
		return
	}
	var istek struct {
		Ad         string   `json:"ad"`
		Etiket     string   `json:"etiket"`
		Aciklama   string   `json:"aciklama"`
		Surum      string   `json:"surum"`
		Yazar      string   `json:"yazar"`
		Kategori   string   `json:"kategori"`
		Izinler    []string `json:"izinler"`
		WebUI      bool     `json:"webUI"`
		IndirmeURL string   `json:"indirmeURL"`
		SHA256     string   `json:"sha256"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	yazar := strings.TrimSpace(istek.Yazar)
	if yazar == "" && d.Kimlik != nil {
		yazar = d.Kimlik.Name()
	}
	k, err := d.Vitrin.Yayinla(context.Background(), pkgvitrin.Girdi{
		Ad:         istek.Ad,
		Etiket:     istek.Etiket,
		Aciklama:   istek.Aciklama,
		Surum:      istek.Surum,
		Yazar:      yazar,
		Kategori:   istek.Kategori,
		Izinler:    istek.Izinler,
		WebUI:      istek.WebUI,
		IndirmeURL: istek.IndirmeURL,
		SHA256:     istek.SHA256,
	})
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonYaz(w, map[string]any{
		"tamam": true,
		"mesaj": dil.F("%s vitrinde yayımlandı.", k.Etiket),
		"kayit": k,
	})
}

func (u *Uygulama) vitrinKaldir(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if d.Vitrin == nil {
		hataYaz(w, http.StatusServiceUnavailable, dil.T("Vitrin hizmeti henüz hazır değil."))
		return
	}
	var istek struct {
		Ad string `json:"ad"`
	}
	if jsonOku(r, &istek) != nil || strings.TrimSpace(istek.Ad) == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	k, err := d.Vitrin.Kaldir(context.Background(), strings.TrimSpace(istek.Ad))
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonYaz(w, map[string]any{
		"tamam": true,
		"mesaj": dil.F("%s vitrinden kaldırıldı.", k.Ad),
	})
}

func (u *Uygulama) vitrinIncele(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if d.Vitrin == nil {
		hataYaz(w, http.StatusServiceUnavailable, dil.T("Vitrin hizmeti henüz hazır değil."))
		return
	}
	var istek struct {
		Yayinci string `json:"yayinci"`
		Ad      string `json:"ad"`
	}
	if jsonOku(r, &istek) != nil || strings.TrimSpace(istek.Yayinci) == "" || strings.TrimSpace(istek.Ad) == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	k, ok := d.Vitrin.Bul(istek.Yayinci, istek.Ad)
	if !ok {
		hataYaz(w, http.StatusNotFound, dil.T("Vitrin kaydı bulunamadı."))
		return
	}
	p, err := pluginmgr.Hazirla(k.IndirmeURL, pluginmgr.KullaniciDizini(u.dir), k.SHA256)
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	aday := u.yeniAdayOlustur(p)
	u.paketler.yerlestir(aday)
	jsonYaz(w, map[string]any{"paket": aday.onizleme})
}
