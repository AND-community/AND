package masaustu

// resmi.go — resmi eklentilerin Ayarlar › Eklentiler'den kurulup
// kaldırılması. Hazır sürüm arşivi yalnızca AND'ı taşır; kullanıcı istediği
// resmi eklentiyi tek tıkla kurar. Eklenti AND'ın kendi sürümünün yayınından
// indirilir ve imzalı özet dosyasıyla doğrulanır (bkz. updater/resmi.go),
// AND'ın yanındaki Eklentiler/<ad>/ klasörüne kurulur ve AND yeniden
// başlamadan menüde görünür.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/wasmeklenti"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
)

// GitHub'a giden adımlar; testler değiştirir.
var (
	resmiSurumuAl     = updater.KendiSurumu
	resmiKatalogAl    = updater.ResmiEklentiler
	resmiEklentiyiKur = updater.ResmiEklentiKur
	resmiKatalogOmru  = 15 * time.Minute
	kaldirmaBeklemesi = durdurmaSuresi + 3*time.Second
)

// resmiDurum, resmi eklenti kataloğunun önbelleği ve kurulumların sırasıdır.
type resmiDurum struct {
	mu      sync.Mutex
	info    *updater.ReleaseInfo
	katalog []updater.ResmiEklenti
	zaman   time.Time
	// isMu, bir anda yalnızca bir kurulum ya da kaldırma yapılmasını sağlar.
	isMu sync.Mutex
}

type resmiEklentiBilgisi struct {
	Ad           string      `json:"ad"`
	Etiket       string      `json:"etiket"`
	Aciklama     string      `json:"aciklama,omitempty"`
	Surum        string      `json:"surum,omitempty"`
	Izinler      []izinOzeti `json:"izinler,omitempty"`
	Kategori     string      `json:"kategori"`
	KategoriKodu string      `json:"kategoriKodu"`
	Kurulu       bool        `json:"kurulu"`
	sira         int
}

// resmiKatalog, AND'ın sürümünde yayımlanan resmi eklentilerdir; başarılı
// sonuç bir süre saklanır (sekme her açıldığında GitHub'a gidilmez).
func (u *Uygulama) resmiKatalog(ctx context.Context) (*updater.ReleaseInfo, []updater.ResmiEklenti, error) {
	u.resmi.mu.Lock()
	defer u.resmi.mu.Unlock()
	if u.resmi.info != nil && time.Since(u.resmi.zaman) < resmiKatalogOmru {
		return u.resmi.info, u.resmi.katalog, nil
	}
	info, err := resmiSurumuAl(ctx)
	if err != nil {
		return nil, nil, err
	}
	katalog, err := resmiKatalogAl(ctx, info, pluginmgr.ResmiAdlar)
	if err != nil {
		return nil, nil, err
	}
	u.resmi.info, u.resmi.katalog, u.resmi.zaman = info, katalog, time.Now()
	return info, katalog, nil
}

// resmiHataMetni, kataloğun alınamamasını kullanıcıya anlatır.
func resmiHataMetni(err error) string {
	if errors.Is(err, updater.ErrResmiSurumDegil) {
		return dil.T("Resmi eklentiler yalnızca AND'ın hazır sürümlerinden kurulabilir. AND'ı kaynaktan derlediysen eklentileri de derle (bkz. README).")
	}
	return err.Error()
}

const mobilKuruluDosyaAdi = "mobil_eklentiler.json"

// MobilKuruluEklentiler, dir içindeki mobil_eklentiler.json'da kayıtlı
// kurulu resmi eklentileri katalogdan seçip (state'deki etkin/kapalı durumu
// uygulanmış olarak) döner. Dosya yoksa ya da boşsa nil döner: eklentiler
// kullanıcı kurmadan sistemde görünmez.
func MobilKuruluEklentiler(dir string, katalog []pluginmgr.Plugin) []pluginmgr.Plugin {
	if dir == "" || len(katalog) == 0 {
		return nil
	}
	veri, err := os.ReadFile(filepath.Join(dir, mobilKuruluDosyaAdi))
	if err != nil {
		return nil
	}
	var adlar []string
	if json.Unmarshal(veri, &adlar) != nil || len(adlar) == 0 {
		return nil
	}
	secilen := make([]pluginmgr.Plugin, 0, len(adlar))
	eklendi := make(map[string]bool, len(adlar))
	for _, ad := range adlar {
		if eklendi[ad] {
			continue
		}
		for _, k := range katalog {
			if k.Name() == ad {
				k.Enabled = true
				secilen = append(secilen, k)
				eklendi[ad] = true
				break
			}
		}
	}
	if len(secilen) == 0 {
		return nil
	}
	pluginmgr.ApplySavedState(secilen, dir)
	return secilen
}

func (d *cekirdek) resmiGomuluBul(ad string) (pluginmgr.Plugin, bool) {
	for _, g := range d.ResmiGomulu {
		if g.Name() == ad {
			return g, true
		}
	}
	return pluginmgr.Plugin{}, false
}

func (d *cekirdek) resmiMi(p pluginmgr.Plugin) bool {
	if pluginmgr.ResmiMi(p) {
		return true
	}
	if p.Harici {
		return false
	}
	_, ok := d.resmiGomuluBul(p.Name())
	return ok
}

func gomuluKurululariKaydet(dir string, eklentiler, katalog []pluginmgr.Plugin) error {
	if dir == "" {
		return nil
	}
	katalogAd := make(map[string]bool, len(katalog))
	for _, k := range katalog {
		katalogAd[k.Name()] = true
	}
	var adlar []string
	goruldu := map[string]bool{}
	for _, p := range eklentiler {
		if p.Harici || !katalogAd[p.Name()] || goruldu[p.Name()] {
			continue
		}
		adlar = append(adlar, p.Name())
		goruldu[p.Name()] = true
	}
	if adlar == nil {
		adlar = []string{}
	}
	veri, err := json.MarshalIndent(adlar, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, mobilKuruluDosyaAdi), veri, 0o600)
}

// kuruluAdlar, AND'ın şu an bildiği, dışarıdan kurulmamış eklentilerin
// adlarıdır.
func (d *cekirdek) kuruluAdlar() map[string]bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := map[string]bool{}
	for _, p := range d.eklentiler {
		if !p.Harici {
			out[p.Name()] = true
		}
	}
	return out
}

func (u *Uygulama) resmiEklentiListesi(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if len(d.ResmiGomulu) > 0 {
		kurulu := d.kuruluAdlar()
		liste := make([]resmiEklentiBilgisi, 0, len(d.ResmiGomulu))
		for _, g := range d.ResmiGomulu {
			m := g.Manifest
			kat, sira := kategorisi(g)
			liste = append(liste, resmiEklentiBilgisi{
				Ad: m.Name, Etiket: etiketi(g), Aciklama: dil.T(pluginui.Safe(m.Description)),
				Surum: pluginui.Safe(m.Version), Izinler: izinOzetleri(m.Permissions),
				Kategori: kat, KategoriKodu: m.Category, Kurulu: kurulu[m.Name], sira: sira,
			})
		}
		slices.SortStableFunc(liste, func(a, b resmiEklentiBilgisi) int {
			return cmp.Or(cmp.Compare(a.sira, b.sira), strings.Compare(a.Etiket, b.Etiket))
		})
		jsonYaz(w, map[string]any{"eklentiler": liste})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	_, katalog, err := u.resmiKatalog(ctx)
	if err != nil {
		jsonYaz(w, map[string]any{"eklentiler": []resmiEklentiBilgisi{}, "hata": resmiHataMetni(err)})
		return
	}
	kurulu := d.kuruluAdlar()
	liste := make([]resmiEklentiBilgisi, 0, len(katalog))
	for _, k := range katalog {
		m, err := pluginmgr.ManifestCoz(k.Manifest)
		if err != nil || m.Name != k.Ad {
			continue
		}
		p := pluginmgr.Plugin{Manifest: m}
		kat, sira := kategorisi(p)
		liste = append(liste, resmiEklentiBilgisi{
			Ad: m.Name, Etiket: etiketi(p), Aciklama: dil.T(pluginui.Safe(m.Description)),
			Surum: pluginui.Safe(m.Version), Izinler: izinOzetleri(m.Permissions),
			Kategori: kat, KategoriKodu: m.Category, Kurulu: kurulu[m.Name], sira: sira,
		})
	}
	slices.SortStableFunc(liste, func(a, b resmiEklentiBilgisi) int {
		return cmp.Or(cmp.Compare(a.sira, b.sira), strings.Compare(a.Etiket, b.Etiket))
	})
	jsonYaz(w, map[string]any{"eklentiler": liste})
}

func (u *Uygulama) resmiEklentiKur(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Ad string `json:"ad"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if len(d.ResmiGomulu) > 0 {
		u.resmiGomuluKur(w, d, istek.Ad)
		return
	}
	ad, ok := pluginmgr.ResmiAd(istek.Ad)
	if !ok {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	if !u.resmi.isMu.TryLock() {
		hataYaz(w, http.StatusConflict, dil.T("Başka bir eklenti kuruluyor ya da kaldırılıyor; bitince yeniden dene."))
		return
	}
	defer u.resmi.isMu.Unlock()
	if d.kuruluAdlar()[ad] {
		hataYaz(w, http.StatusConflict, dil.F("%s zaten kurulu.", ad))
		return
	}
	// Kurulum istekten bağımsız sürer: arayüz yenilenirse yarıda kalmaz.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	info, _, err := u.resmiKatalog(ctx)
	if err != nil {
		hataYaz(w, http.StatusBadGateway, resmiHataMetni(err))
		return
	}
	dizin, err := pluginmgr.ResmiDizin()
	if err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	exe, err := resmiEklentiyiKur(ctx, info, ad, dizin)
	if err != nil {
		hataYaz(w, http.StatusBadGateway, dil.F("%s kurulamadı: %v", ad, err))
		return
	}
	var yeni *pluginmgr.Plugin
	for _, p := range pluginmgr.DiscoverWithState(u.dir) {
		if !p.Harici && p.Name() == ad && filepath.Clean(p.ExePath) == filepath.Clean(exe) {
			p := p
			yeni = &p
		}
	}
	if yeni == nil {
		hataYaz(w, http.StatusInternalServerError, dil.F("%s kuruldu ama AND onu bulamadı; AND'ı yeniden başlat.", ad))
		return
	}
	// Kullanıcı kurduğu eklentiyi kullanmak ister: daha önce kapatılmış olsa
	// da açık gelir.
	yeni.Enabled = true
	d.mu.Lock()
	d.eklentiler = slices.DeleteFunc(d.eklentiler, func(p pluginmgr.Plugin) bool { return !p.Harici && p.Name() == ad })
	d.eklentiler = append(d.eklentiler, *yeni)
	_ = pluginmgr.SaveState(d.eklentiler, u.dir)
	d.mu.Unlock()
	if d.EklentiKapsami != nil {
		d.EklentiKapsami(yeni.Name(), "resmi", yeni.Manifest.Domains)
	}
	menu := d.menuEklentileri()
	u.yayin.gonder("menu", menu)
	jsonYaz(w, map[string]any{"menu": menu, "mesaj": dil.F("%s kuruldu.", etiketi(*yeni)),
		"izinli": len(yeni.Manifest.Permissions) == 0 || pluginmgr.IzinOnayli(u.dir, ad, yeni.Manifest.Permissions),
		"tema":   yeni.Manifest.Category == pluginapi.KategoriTema})
}

func (u *Uygulama) resmiEklentiKaldir(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Ad      string `json:"ad"`
		VeriSil bool   `json:"veriSil"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	d.mu.Lock()
	var pl *pluginmgr.Plugin
	for i := range d.eklentiler {
		if d.eklentiler[i].Name() == istek.Ad && (d.resmiMi(d.eklentiler[i]) || d.eklentiler[i].Harici) {
			p := d.eklentiler[i]
			pl = &p
		}
	}
	d.mu.Unlock()
	if pl == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	if !u.resmi.isMu.TryLock() {
		hataYaz(w, http.StatusConflict, dil.T("Başka bir eklenti kuruluyor ya da kaldırılıyor; bitince yeniden dene."))
		return
	}
	defer u.resmi.isMu.Unlock()

	// Çalışıyorsa önce durdurulur: Windows çalışan programın klasörünü
	// taşıtmaz. Süreç kapanıp dosyaları bırakana dek birkaç kez denenir.
	u.eklentiDurdurBekle(pl.Name())
	son := time.Now().Add(kaldirmaBeklemesi)
	var err error
	switch {
	case pl.Harici:
		for {
			if err = pluginmgr.Kaldir(u.dir, pl.Name()); err == nil || time.Now().After(son) {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if err != nil {
			hataYaz(w, http.StatusConflict, err.Error())
			return
		}
		if istek.VeriSil {
			_ = wasmeklenti.VeriTemizle(u.dir, pl.Name())
		}
	case pluginmgr.ResmiMi(*pl):
		for {
			if err = pluginmgr.ResmiKaldir(u.dir, *pl); err == nil || time.Now().After(son) {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if err != nil {
			hataYaz(w, http.StatusConflict, err.Error())
			return
		}
	}
	d.mu.Lock()
	if pl.Harici {
		d.eklentiler = slices.DeleteFunc(d.eklentiler, func(p pluginmgr.Plugin) bool { return p.Harici && p.Name() == pl.Name() })
		_ = pluginmgr.SaveState(d.eklentiler, u.dir)
	} else {
		d.eklentiler = slices.DeleteFunc(d.eklentiler, func(p pluginmgr.Plugin) bool { return !p.Harici && p.Name() == pl.Name() })
		if len(d.ResmiGomulu) > 0 {
			_ = gomuluKurululariKaydet(u.dir, d.eklentiler, d.ResmiGomulu)
			_ = pluginmgr.SaveState(d.eklentiler, u.dir)
		}
	}
	d.mu.Unlock()
	if d.EklentiKapsamiSil != nil {
		d.EklentiKapsamiSil(pl.Name())
	}
	menu := d.menuEklentileri()
	u.yayin.gonder("menu", menu)
	if d.Bildirim != nil {
		u.yayin.gonder("bildirim", bildirim.Olay{
			Tur:       bildirim.OlayAyarlar,
			Okunmamis: d.gecerliOkunmamisSayisi(),
			Ayarlar:   d.Bildirim.Ayarlar(),
		})
	}
	jsonYaz(w, map[string]any{"menu": menu, "mesaj": dil.F("%s kaldırıldı.", etiketi(*pl))})
}

func (u *Uygulama) resmiGomuluKur(w http.ResponseWriter, d *cekirdek, ad string) {
	g, ok := d.resmiGomuluBul(ad)
	if !ok {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	if !u.resmi.isMu.TryLock() {
		hataYaz(w, http.StatusConflict, dil.T("Başka bir eklenti kuruluyor ya da kaldırılıyor; bitince yeniden dene."))
		return
	}
	defer u.resmi.isMu.Unlock()
	if d.kuruluAdlar()[g.Name()] {
		hataYaz(w, http.StatusConflict, dil.F("%s zaten kurulu.", g.Name()))
		return
	}
	g.Enabled = true
	d.mu.Lock()
	d.eklentiler = slices.DeleteFunc(d.eklentiler, func(p pluginmgr.Plugin) bool { return !p.Harici && p.Name() == g.Name() })
	d.eklentiler = append(d.eklentiler, g)
	err := gomuluKurululariKaydet(u.dir, d.eklentiler, d.ResmiGomulu)
	if err == nil {
		err = pluginmgr.SaveState(d.eklentiler, u.dir)
	}
	d.mu.Unlock()
	if err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	if d.EklentiKapsami != nil {
		d.EklentiKapsami(g.Name(), "resmi", g.Manifest.Domains)
	}
	menu := d.menuEklentileri()
	u.yayin.gonder("menu", menu)
	if d.Bildirim != nil {
		u.yayin.gonder("bildirim", bildirim.Olay{
			Tur:       bildirim.OlayAyarlar,
			Okunmamis: d.gecerliOkunmamisSayisi(),
			Ayarlar:   d.Bildirim.Ayarlar(),
		})
	}
	jsonYaz(w, map[string]any{
		"menu":   menu,
		"mesaj":  dil.F("%s kuruldu.", etiketi(g)),
		"izinli": true,
		"tema":   g.Manifest.Category == pluginapi.KategoriTema,
	})
}
