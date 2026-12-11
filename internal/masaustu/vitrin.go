package masaustu

// vitrin.go — merkeziyetsiz P2P Topluluk Vitrini HTTP uç noktaları.

import (
	"net/http"
	"slices"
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
	IzinKodlari []string    `json:"izinKodlari,omitempty"`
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
	kuruluYayinci := map[string]string{}
	kuruluVar := map[string]bool{}
	d.mu.Lock()
	for _, p := range d.eklentiler {
		adK := strings.ToLower(p.Name())
		kuruluVar[adK] = true
		if p.Harici {
			if kb, ok := p.KurulumBilgisi(); ok && kb.YayinciAnahtari != "" {
				kuruluYayinci[adK] = strings.ToLower(kb.YayinciAnahtari)
			}
		}
	}
	d.mu.Unlock()

	ham := d.Vitrin.Listele(arama)
	out := make([]vitrinOgesiYanit, 0, len(ham))
	for _, k := range ham {
		kat, _ := pluginapi.EklentiKategorisiBul(k.Kategori)
		adK := strings.ToLower(k.Ad)
		kurulu := kuruluVar[adK]
		if ky, varYay := kuruluYayinci[adK]; varYay && ky != "" && ky != k.Yayinci {
			kurulu = false
		}
		out = append(out, vitrinOgesiYanit{
			Ad:          k.Ad,
			Etiket:      pluginui.Safe(k.Etiket),
			Aciklama:    pluginui.Safe(k.Aciklama),
			Surum:       pluginui.Safe(k.Surum),
			Yazar:       pluginui.Safe(k.Yazar),
			Kategori:    dil.T(kat.Baslik),
			KategoriKod: kat.Ad,
			Izinler:     izinOzetleri(k.Izinler),
			IzinKodlari: slices.Clone(k.Izinler),
			WebUI:       k.WebUI,
			IndirmeURL:  k.IndirmeURL,
			SHA256:      k.SHA256,
			Yayinci:     k.Yayinci,
			ParmakIzi:   pluginmgr.AnahtarParmakIzi(k.Yayinci),
			Guncellendi: k.Guncellendi.UTC().Format(time.RFC3339),
			Kurulu:      kurulu,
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
	k, err := d.Vitrin.Yayinla(r.Context(), pkgvitrin.Girdi{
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
	k, err := d.Vitrin.Kaldir(r.Context(), strings.TrimSpace(istek.Ad))
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonYaz(w, map[string]any{
		"tamam": true,
		"mesaj": dil.F("%s vitrinden kaldırıldı.", k.Ad),
	})
}

func (u *Uygulama) vitrinPakettenOku(w http.ResponseWriter, r *http.Request, _ *cekirdek) {
	if err := r.ParseMultipartForm(enFazlaYuklemeBayt); err != nil {
		hataYaz(w, http.StatusBadRequest, dil.T("Paket okunamadı."))
		return
	}
	f, header, err := r.FormFile("dosya")
	if err != nil {
		hataYaz(w, http.StatusBadRequest, dil.T("Kurulacak paket dosyası seçilmedi."))
		return
	}
	defer f.Close()

	p, err := pluginmgr.HazirlaOkuyucu(f, header.Filename, pluginmgr.KullaniciDizini(u.dir), "")
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	defer p.Kapat()
	if !p.Wasm {
		hataYaz(w, http.StatusBadRequest, dil.T("Yalnızca taşınabilir WebAssembly (.and) paketleri vitrinde yayımlanabilir."))
		return
	}
	kat, _ := pluginapi.EklentiKategorisiBul(p.Manifest.Category)
	jsonYaz(w, map[string]any{
		"ad":       p.Manifest.Name,
		"etiket":   pluginui.Safe(p.Manifest.Label),
		"surum":    pluginui.Safe(p.Manifest.Version),
		"aciklama": pluginui.Safe(p.Manifest.Description),
		"kategori": kat.Ad,
		"izinler":  p.Manifest.Permissions,
		"webUI":    p.Manifest.WebUI != "",
		"sha256":   p.ArsivOzeti,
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
	if !p.Wasm {
		_ = p.Kapat()
		hataYaz(w, http.StatusBadRequest, dil.T("Vitrin kaydı geçerli bir WebAssembly (.and) paketi sunmuyor."))
		return
	}
	if p.Manifest.Name != k.Ad {
		_ = p.Kapat()
		hataYaz(w, http.StatusBadRequest, dil.F("Paket adı vitrin kaydıyla eşleşmiyor (beklenen %s, gelen %s).", k.Ad, p.Manifest.Name))
		return
	}
	if !p.Imzali {
		p.Uyarilar = append(p.Uyarilar, dil.T("Bu .and paketi geliştirici Ed25519 imzası taşımıyor; yalnızca vitrin SHA-256 özeti doğrulandı."))
	} else if !strings.EqualFold(p.YayinciAnahtari, k.Yayinci) {
		p.Uyarilar = append(p.Uyarilar, dil.T("Uyarı: Paketin içindeki Ed25519 geliştirici imzası vitrin yayıncısının kimliğiyle eşleşmiyor."))
	}
	aday := u.yeniAdayOlustur(p)
	u.paketler.yerlestir(aday)
	jsonYaz(w, map[string]any{"paket": aday.onizleme})
}
