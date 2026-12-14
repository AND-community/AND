package masaustu

// eklenti.go — eklentilerin listelenmesi, açılıp kapatılması ve
// başlatılması. Eklentiler terminal programlarıdır; masaüstü arayüzü onları
// kendi penceresinin içinde, bir sözde terminalde çalıştırır (bkz.
// terminal.go). İzinleri onaylı eklentiler AND açılınca arka planda başlar.
// Sözde terminal yoksa ya da kullanıcı isterse eklenti kendi konsol
// penceresinde açılır (bkz. konsol_*.go). İzin onayı, uyumluluk ve bütünlük
// denetimleri terminal arayüzündekilerin aynısıdır (bkz. tui/izin.go).

import (
	"cmp"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/wasmeklenti"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/ui"
)

type izinOzeti struct {
	Baslik   string `json:"baslik"`
	Aciklama string `json:"aciklama"`
}

type eklentiBilgisi struct {
	Ad       string `json:"ad"`
	Etiket   string `json:"etiket"`
	Aciklama string `json:"aciklama,omitempty"`
	Surum    string `json:"surum,omitempty"`
	Yazar    string `json:"yazar,omitempty"`
	Etkin    bool   `json:"etkin"`
	Harici   bool   `json:"harici,omitempty"`
	// Resmi, eklentinin Ayarlar'dan kaldırılabilen bir resmi eklenti
	// olmasıdır (bkz. resmi.go).
	Resmi            bool        `json:"resmi,omitempty"`
	Wasm             bool        `json:"wasm,omitempty"`
	WebUI            bool        `json:"webUI,omitempty"`
	Tema             bool        `json:"tema,omitempty"`
	Imzali           bool        `json:"imzali,omitempty"`
	YayinciParmakIzi string      `json:"yayinciParmakIzi,omitempty"`
	VeriBoyutu       int64       `json:"veriBoyutu,omitempty"`
	VeriDosyaSayisi  int         `json:"veriDosyaSayisi,omitempty"`
	Calisiyor        bool        `json:"calisiyor,omitempty"`
	BellekBayt       uint64      `json:"bellekBayt,omitempty"`
	GuncellemeAdresi string      `json:"guncellemeAdresi,omitempty"`
	Simge            string      `json:"simge,omitempty"`
	Izinler          []izinOzeti `json:"izinler,omitempty"`
	// Kategori, eklentinin bölümünün etkin dildeki başlığıdır (bkz.
	// pluginapi.EklentiKategorileri); liste bölüm sırasına göre dizilir.
	Kategori     string `json:"kategori"`
	KategoriKodu string `json:"kategoriKodu"`
	sira         int
}

// menuOgesi, kenar çubuğundaki bir eklentidir.
type menuOgesi struct {
	Ad           string `json:"ad"`
	Etiket       string `json:"etiket"`
	Kategori     string `json:"kategori"`
	KategoriKodu string `json:"kategoriKodu"`
	// Arayuz, eklentinin AND'ın bileşenleriyle (terminal yerine) açılacağıdır.
	Arayuz bool `json:"arayuz"`
	sira   int
}

// kategorisi, eklentinin bölüm başlığı (etkin dilde) ve bölümün sırasıdır.
func kategorisi(p pluginmgr.Plugin) (string, int) {
	k, sira := pluginapi.EklentiKategorisiBul(p.Manifest.Category)
	return dil.T(k.Baslik), sira
}

// etiketi, eklentinin etkin dildeki görünen adıdır; manifest metinleri
// eklentinin kendi beyanıdır ve temizlenerek gösterilir.
func etiketi(p pluginmgr.Plugin) string {
	ad := p.Label()
	if ad == "" {
		ad = p.Name()
	}
	return dil.T(pluginui.Safe(ad))
}

func izinOzetleri(izinler []string) []izinOzeti {
	var out []izinOzeti
	for _, iz := range izinler {
		if b, ok := pluginapi.IzinBul(iz); ok {
			out = append(out, izinOzeti{Baslik: dil.T(b.Baslik), Aciklama: dil.T(b.Aciklama)})
		}
	}
	return out
}

// menuEklentileri, kenar çubuğunda gösterilen (etkin, arayüzü olan)
// eklentilerdir; tema eklentileri ayrı bir arayüz açmaz. Liste bölüm
// sırasına, bölüm içinde ada göre dizilidir.
func (d *cekirdek) menuEklentileri() []menuOgesi {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []menuOgesi
	for _, p := range d.eklentiler {
		if !p.Enabled || p.Label() == "" || p.Manifest.Category == pluginapi.KategoriTema {
			continue
		}
		kat, sira := kategorisi(p)
		out = append(out, menuOgesi{Ad: p.Name(), Etiket: etiketi(p), Kategori: kat, KategoriKodu: p.Manifest.Category,
			Arayuz: arayuzKipinde(p), sira: sira})
	}
	slices.SortStableFunc(out, func(a, b menuOgesi) int {
		return cmp.Or(cmp.Compare(a.sira, b.sira), strings.Compare(a.Etiket, b.Etiket))
	})
	return out
}

func (u *Uygulama) eklentiListesi(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	d.mu.Lock()
	liste := make([]eklentiBilgisi, 0, len(d.eklentiler))
	for _, p := range d.eklentiler {
		kat, sira := kategorisi(p)
		bilgi := eklentiBilgisi{
			Ad: p.Name(), Etiket: etiketi(p), Aciklama: dil.T(pluginui.Safe(p.Manifest.Description)),
			Surum: pluginui.Safe(p.Manifest.Version), Yazar: pluginui.Safe(p.Manifest.Author),
			Etkin: p.Enabled, Harici: p.Harici, Resmi: d.resmiMi(p), Wasm: p.WasmMi(), WebUI: p.Manifest.WebUI != "", Tema: p.Manifest.Category == pluginapi.KategoriTema,
			Izinler: izinOzetleri(p.Manifest.Permissions), Kategori: kat, KategoriKodu: p.Manifest.Category, sira: sira,
		}
		if p.Harici {
			if kb, ok := p.KurulumBilgisi(); ok {
				bilgi.Imzali = kb.Imzali
				bilgi.YayinciParmakIzi = pluginmgr.AnahtarParmakIzi(kb.YayinciAnahtari)
				bilgi.GuncellemeAdresi = kb.UpdateURL
			}
			if bilgi.GuncellemeAdresi == "" {
				bilgi.GuncellemeAdresi = p.Manifest.UpdateURL
			}
			bilgi.Simge = pluginmgr.SimgeDataURI(filepath.Dir(p.ExePath))
		}
		if p.WasmMi() {
			vb, vs, _ := wasmeklenti.VeriBoyutu(u.dir, p.Name())
			bilgi.VeriBoyutu = vb
			bilgi.VeriDosyaSayisi = vs
		}
		if oz, calisiyor := u.calisanOturum(p.Name()); calisiyor {
			bilgi.Calisiyor = true
			if oz.Tur == oturumArayuz {
				if ao := u.arayuz.bul(oz.ID); ao != nil && ao.wasmBellek != nil {
					bilgi.BellekBayt = ao.wasmBellek.Load()
				}
			}
		}
		liste = append(liste, bilgi)
	}
	d.mu.Unlock()
	slices.SortStableFunc(liste, func(a, b eklentiBilgisi) int {
		return cmp.Or(cmp.Compare(a.sira, b.sira), strings.Compare(a.Etiket, b.Etiket))
	})
	jsonYaz(w, map[string]any{"eklentiler": liste})
}

func (u *Uygulama) eklentiEtkin(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Ad    string `json:"ad"`
		Etkin bool   `json:"etkin"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	d.mu.Lock()
	bulundu := false
	onceki := make(map[int]bool)
	for i := range d.eklentiler {
		if d.eklentiler[i].Name() == istek.Ad {
			onceki[i] = d.eklentiler[i].Enabled
			d.eklentiler[i].Enabled = istek.Etkin
			bulundu = true
		}
	}
	var err error
	if bulundu {
		err = pluginmgr.SaveState(d.eklentiler, u.dir)
		if err != nil {
			for i, eski := range onceki {
				d.eklentiler[i].Enabled = eski
			}
		}
	}
	d.mu.Unlock()
	if bulundu && err == nil {
		if !istek.Etkin {
			// Kapatılan eklenti menüden kalkar; içeride çalışıyorsa durdurulur.
			if t := u.term.calisan(istek.Ad); t != nil {
				_ = t.p.Durdur()
			}
			if o := u.arayuz.calisan(istek.Ad); o != nil {
				o.durdur()
			}
		} else {
			// Yeniden etkinleştirilince eski bitmiş oturumlar temizlenir;
			// böylece eklenti açıldığında "kapandı" ekranında takılı kalmaz.
			u.term.mu.Lock()
			for id, t := range u.term.liste {
				if t.ad == istek.Ad && t.bilgi().Bitti {
					delete(u.term.liste, id)
				}
			}
			u.term.mu.Unlock()
			u.arayuz.mu.Lock()
			for id, o := range u.arayuz.liste {
				if o.ad == istek.Ad && o.bittiMi() {
					delete(u.arayuz.liste, id)
				}
			}
			u.arayuz.mu.Unlock()
		}
	}
	switch {
	case !bulundu:
		hataYaz(w, http.StatusNotFound, "")
	case err != nil:
		hataYaz(w, http.StatusInternalServerError, err.Error())
	default:
		menu := d.menuEklentileri()
		u.yayin.gonder("menu", menu)
		if d.Bildirim != nil {
			u.yayin.gonder("bildirim", bildirim.Olay{
				Tur:       bildirim.OlayAyarlar,
				Okunmamis: d.gecerliOkunmamisSayisi(),
				Ayarlar:   d.Bildirim.Ayarlar(),
			})
		}
		jsonYaz(w, map[string]any{"menu": menu})
	}
}

// eklentiAc, eklentiyi AND'ın penceresinin içinde (gomulu) ya da kendi konsol
// penceresinde başlatır. İstenen izinler henüz onaylanmadıysa önce onları
// (açıklamalarıyla) döner; arayüz kullanıcıya sorar ve onayla birlikte
// yeniden çağırır.
func (u *Uygulama) eklentiAc(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Ad   string `json:"ad"`
		Onay bool   `json:"onay"`
		// Gomulu, eklentinin AND'ın penceresinin içinde (sutun×satir
		// boyutunda bir terminalde) açılmasıdır; yoksa kendi penceresinde.
		Gomulu bool `json:"gomulu"`
		Sutun  int  `json:"sutun"`
		Satir  int  `json:"satir"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	d.mu.Lock()
	var pl *pluginmgr.Plugin
	for i := range d.eklentiler {
		if d.eklentiler[i].Name() == istek.Ad && d.eklentiler[i].Enabled {
			p := d.eklentiler[i]
			pl = &p
		}
	}
	d.mu.Unlock()
	if pl == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	// İçeride zaten çalışıyorsa yenisi başlatılmaz, o gösterilir.
	if oz, ok := u.calisanOturum(istek.Ad); ok && (istek.Gomulu || oz.Tur == oturumArayuz) {
		cevap := map[string]any{"acildi": true, "oturum": oz.ID, "tur": oz.Tur}
		if oz.Tur == oturumArayuz {
			if ao := u.arayuz.bul(oz.ID); ao != nil {
				if ui := ao.webUIAdresi(); ui != "" {
					cevap["webUI"] = ui
				}
			}
		}
		jsonYaz(w, cevap)
		return
	}
	gomulu := d.GomuluEklentiler != nil && d.GomuluEklentiler[pl.Name()] != nil
	if err := pluginmgr.Uyumlu(*pl); err != nil {
		hataYaz(w, http.StatusConflict, err.Error())
		return
	}
	if !gomulu {
		if err := pluginmgr.Dogrula(*pl); err != nil {
			hataYaz(w, http.StatusConflict, err.Error())
			return
		}
	}
	if d.APIAdresi == "" {
		hataYaz(w, http.StatusServiceUnavailable, dil.T("plugin API sunucusu başlatılamadı:"))
		return
	}
	istenen := pl.Manifest.Permissions
	if !gomulu && !pluginmgr.IzinOnayli(u.dir, pl.Name(), istenen) {
		if !istek.Onay {
			o := map[string]any{
				"izinGerekli": true,
				"baslik":      dil.F("%s şu izinleri istiyor", etiketi(*pl)),
				"izinler":     izinOzetleri(istenen),
				"not": dil.T("Her eklenti, herkese açık içeriği (forum, siteler, genel sohbet, kimliğin) izinsiz okuyabilir. ") +
					dil.T("Bu izinleri yalnızca güvendiğin eklentilere ver; Ayarlar › Eklentiler'den istediğin zaman geri alabilirsin."),
			}
			if pl.Harici {
				o["uyari"] = dil.T("Bu eklenti AND'la birlikte gelmedi: sen dışarıdan kurdun ve AND geliştiricileri onu incelemedi.")
			}
			jsonYaz(w, o)
			return
		}
		if err := pluginmgr.IzinOnayla(u.dir, pl.Name(), istenen); err != nil {
			hataYaz(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	// Arayüz kipindeki eklenti ve taşınabilir WASM (.and) eklentileri her zaman
	// AND'ın içinde açılır: masaüstünde ya da mobilde terminal süreci açılmaz.
	if istek.Gomulu || gomulu || pl.WasmMi() || arayuzKipinde(*pl) {
		oz, err := u.icerideBaslat(d, *pl, istek.Sutun, istek.Satir)
		if err == nil {
			cevap := map[string]any{"acildi": true, "oturum": oz.ID, "tur": oz.Tur}
			if oz.Tur == oturumArayuz {
				if ao := u.arayuz.bul(oz.ID); ao != nil {
					if ui := ao.webUIAdresi(); ui != "" {
						cevap["webUI"] = ui
					}
				}
			}
			jsonYaz(w, cevap)
			return
		}
		if !errors.Is(err, errPTYYok) {
			hataYaz(w, http.StatusInternalServerError, err.Error())
			return
		}
		// Sözde terminal yoksa (eski Windows, Linux) kendi penceresinde açılır.
	}
	anahtar, geriAl := d.eklentiAnahtari(*pl)
	cmd := pl.Launch(d.APIAdresi, anahtar, u.dir)
	bekle, err := konsoldaBaslat(cmd)
	if err != nil {
		geriAl()
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	ad := pl.Name()
	go func() {
		if err := bekle(); err != nil {
			log.Printf("masaüstü: eklenti %s: %v", ad, err)
		}
		geriAl()
	}()
	jsonYaz(w, map[string]bool{"acildi": true})
}

// eklentiAnahtari, eklentiye yalnızca onaylanan izinlerini taşıyan bir API
// anahtarı ve eklenti kapanınca onu geçersiz kılan işlevi döner.
func (d *cekirdek) eklentiAnahtari(pl pluginmgr.Plugin) (string, func()) {
	if d.EklentiAnahtari != nil {
		if a, g, err := d.EklentiAnahtari(pl.Name(), pl.Manifest.Permissions); err == nil {
			return a, g
		}
	}
	return "", func() {}
}

// Oturum türleri: eklenti AND'ın bileşenleriyle (arayüz kipi) ya da bir
// sözde terminalde çalışır.
const (
	oturumArayuz   = "arayuz"
	oturumTerminal = "terminal"
)

// oturumOzeti, AND'ın içinde açılmış bir eklentinin oturumudur.
type oturumOzeti struct {
	ID, Tur string
}

// arayuzKipinde, eklentinin bu AND'da arayüz kipinde (terminal yerine AND'ın
// bileşenleriyle) açılıp açılmayacağıdır: manifest'teki sürüm 1 ile AND'ın
// konuştuğu sürüm arasındaysa.
// webUIHazirla, eklentinin Web UI'sini (manifest web_ui) oturuma bağlar.
// Manifest'te web_ui olup dosyaları henüz yoksa (eklenti gömülü sayfasını
// açılışta kendisi çıkarabilir) eklentinin sonraki ekranlarında yeniden arar.
func (u *Uygulama) webUIHazirla(o *arayuzOturumu, pl pluginmgr.Plugin) {
	if dizin, giris, ok := pl.WebUIDizini(); ok {
		u.arayuz.webUIBagla(o, dizin, giris)
		return
	}
	if pl.Manifest.WebUI == "" {
		return
	}
	o.mu.Lock()
	if !o.bitti {
		o.webUIBul = pl.WebUIDizini
	}
	o.mu.Unlock()
}

// webUIBulan, zengin sayfasını kendisi çıkaran süreç-içi bir eklentidir (ör.
// mobilde DeltaX): sayfanın klasörünü söyler; dosyalar henüz yoksa ok=false.
// Süreç-içi eklentinin exe'si olmadığından sayfa manifest'teki web_ui'den
// bulunamaz.
type webUIBulan interface {
	WebUIDizini() (dizin, giris string, ok bool)
}

// icWebUIHazirla, süreç-içi eklentinin Web UI'sini oturuma bağlar: dosyalar
// hazırsa hemen, değilse eklentinin sonraki ekranlarında (bkz. webUIGecBagla).
// Sayfa her zamanki gibi yalnızca o klasörden (os.OpenRoot) ve korumalı
// alanda sunulur.
func (u *Uygulama) icWebUIHazirla(o *arayuzOturumu, m arayuz.Model) {
	b, ok := m.(webUIBulan)
	if !ok {
		return
	}
	if dizin, giris, ok := b.WebUIDizini(); ok {
		u.arayuz.webUIBagla(o, dizin, giris)
		return
	}
	o.mu.Lock()
	if !o.bitti {
		o.webUIBul = b.WebUIDizini
	}
	o.mu.Unlock()
}

func arayuzKipinde(pl pluginmgr.Plugin) bool {
	return pl.Manifest.UI >= 1 && pl.Manifest.UI <= arayuz.Surum
}

// calisanOturum, ad adlı eklentinin içeride hâlâ çalışan oturumudur.
func (u *Uygulama) calisanOturum(ad string) (oturumOzeti, bool) {
	if o := u.arayuz.calisan(ad); o != nil {
		return oturumOzeti{o.id, oturumArayuz}, true
	}
	if t := u.term.calisan(ad); t != nil {
		return oturumOzeti{t.id, oturumTerminal}, true
	}
	return oturumOzeti{}, false
}

// eklentiDurdurBekle, ad adlı eklenti çalışıyorsa durdurur ve kapanmasını bekler.
func (u *Uygulama) eklentiDurdurBekle(ad string) {
	var bekle []<-chan struct{}
	if t := u.term.calisan(ad); t != nil {
		_ = t.p.Durdur()
		bekle = append(bekle, t.p.Bitti())
	}
	if o := u.arayuz.calisan(ad); o != nil {
		o.durdur()
		bekle = append(bekle, o.bittiC)
	}
	son := time.Now().Add(kaldirmaBeklemesi)
	for _, c := range bekle {
		select {
		case <-c:
		case <-time.After(time.Until(son)):
		}
	}
}

func (u *Uygulama) eklentiVeriTemizle(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Ad string `json:"ad"`
	}
	if jsonOku(r, &istek) != nil || strings.TrimSpace(istek.Ad) == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	d.mu.Lock()
	var pl *pluginmgr.Plugin
	for i := range d.eklentiler {
		if d.eklentiler[i].Name() == istek.Ad && d.eklentiler[i].WasmMi() {
			p := d.eklentiler[i]
			pl = &p
			break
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

	u.eklentiDurdurBekle(pl.Name())
	if err := wasmeklenti.VeriTemizle(u.dir, pl.Name()); err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonYaz(w, map[string]any{
		"tamam":      true,
		"veriBoyutu": 0,
		"mesaj":      dil.F("%s verileri temizlendi.", etiketi(*pl)),
	})
}

func (u *Uygulama) eklentiYenidenBaslat(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Ad string `json:"ad"`
	}
	if jsonOku(r, &istek) != nil || strings.TrimSpace(istek.Ad) == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	d.mu.Lock()
	var pl *pluginmgr.Plugin
	for i := range d.eklentiler {
		if d.eklentiler[i].Name() == istek.Ad && d.eklentiler[i].Enabled {
			p := d.eklentiler[i]
			pl = &p
			break
		}
	}
	d.mu.Unlock()
	if pl == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	gomulu := d.GomuluEklentiler != nil && d.GomuluEklentiler[pl.Name()] != nil
	if err := pluginmgr.Uyumlu(*pl); err != nil {
		hataYaz(w, http.StatusConflict, err.Error())
		return
	}
	if !gomulu {
		if err := pluginmgr.Dogrula(*pl); err != nil {
			hataYaz(w, http.StatusConflict, err.Error())
			return
		}
		if !pluginmgr.IzinOnayli(u.dir, pl.Name(), pl.Manifest.Permissions) {
			hataYaz(w, http.StatusForbidden, dil.T("Eklentinin yeni izinleri için önce yeniden onay gerekiyor."))
			return
		}
	}
	u.eklentiDurdurBekle(pl.Name())
	oz, err := u.icerideBaslat(d, *pl, kendiligindenSutun, kendiligindenSatir)
	if err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	cevap := map[string]any{
		"acildi": true,
		"oturum": oz.ID,
		"tur":    oz.Tur,
		"mesaj":  dil.F("%s yeniden başlatıldı.", etiketi(*pl)),
	}
	if oz.Tur == oturumArayuz {
		if ao := u.arayuz.bul(oz.ID); ao != nil {
			if ui := ao.webUIAdresi(); ui != "" {
				cevap["webUI"] = ui
			}
		}
	}
	jsonYaz(w, cevap)
}

// icerideBaslat, (izinleri onaylanmış) eklentiyi AND'ın penceresinin içinde
// başlatır: arayüz kipini destekliyorsa AND'ın bileşenleriyle, yoksa
// sutun×satir boyutunda bir sözde terminalde. Eklenti zaten içeride
// çalışıyorsa yenisi başlatılmaz, o döner. Eklenti içeride çalıştığını bilir:
// kendi çerçevesini çizmez (bkz. ui.Gomulu). Terminal gerekirken sözde
// terminal yoksa errPTYYok döner.
func (u *Uygulama) icerideBaslat(d *cekirdek, pl pluginmgr.Plugin, sutun, satir int) (oturumOzeti, error) {
	// Arayüzden açma ile açılıştaki kendiliğinden başlatma aynı anda aynı
	// eklentiyi iki kez başlatmasın.
	u.baslatmaMu.Lock()
	defer u.baslatmaMu.Unlock()
	if oz, ok := u.calisanOturum(pl.Name()); ok {
		return oz, nil
	}
	anahtar, geriAl := d.eklentiAnahtari(pl)
	if d.GomuluEklentiler != nil {
		if fabrika := d.GomuluEklentiler[pl.Name()]; fabrika != nil {
			var istemci *pluginapi.Client
			if d.APIAdresi != "" {
				istemci = pluginapi.NewClient(d.APIAdresi, anahtar)
			}
			m := fabrika(istemci, u.dir)
			o, err := u.arayuz.icBaslat(pl.Name(), etiketi(pl), m, geriAl)
			if err != nil {
				geriAl()
				return oturumOzeti{}, err
			}
			u.icWebUIHazirla(o, m)
			return oturumOzeti{o.id, oturumArayuz}, nil
		}
	}
	if pl.WasmMi() {
		o, err := u.arayuz.wasmBaslat(pl.Name(), etiketi(pl), wasmeklenti.OturumAyar{
			Ad:          pl.Name(),
			WasmYolu:    pl.ExePath,
			VeriDizini:  u.dir,
			APIAdresi:   d.APIAdresi,
			APIAnahtari: anahtar,
			Dil:         dil.Etkin(),
		}, geriAl)
		if err != nil {
			geriAl()
			return oturumOzeti{}, err
		}
		u.webUIHazirla(o, pl)
		return oturumOzeti{o.id, oturumArayuz}, nil
	}
	if arayuzKipinde(pl) {
		cmd := pl.Launch(d.APIAdresi, anahtar, u.dir, ui.GomuluOrtamDegiskeni+"=1",
			arayuz.OrtamDegiskeni+"="+strconv.Itoa(arayuz.Surum))
		o, err := u.arayuz.baslat(pl.Name(), etiketi(pl), cmd, geriAl)
		if err != nil {
			geriAl()
			return oturumOzeti{}, err
		}
		u.webUIHazirla(o, pl)
		return oturumOzeti{o.id, oturumArayuz}, nil
	}
	cmd := pl.Launch(d.APIAdresi, anahtar, u.dir, ui.GomuluOrtamDegiskeni+"=1")
	t, err := u.term.baslat(pl.Name(), etiketi(pl), cmd, sutun, satir, geriAl)
	if err != nil {
		geriAl()
		return oturumOzeti{}, err
	}
	return oturumOzeti{t.id, oturumTerminal}, nil
}

// Açılışta kendiliğinden başlatılan eklentilerin terminal boyutu. Arayüz
// eklentiyi ilk gösterdiğinde terminali kendi ölçüsüne getirir; eklenti
// ekranını o boyuta göre yeniden çizer.
const (
	kendiligindenSutun = 120
	kendiligindenSatir = 36
)

// kendiligindenBaslayacaklar, AND açılınca arka planda başlatılacak
// eklentilerdir: etkin, kenar çubuğunda görünen (tema eklentisi değil),
// bu AND'la uyumlu, bütünlüğü doğrulanmış ve istediği izinleri kullanıcının
// daha önce onayladığı eklentiler. İzni hiç onaylanmamış bir eklenti
// kendiliğinden başlamaz: onay ilk açılışta sorulur. Hiç izin istemeyen bir
// eklentinin onay kaydı olmaz; o da yalnızca kullanıcı açınca başlar (böylece
// dışarıdan kurulup hiç açılmamış bir eklenti arka planda çalışmaz).
func (d *cekirdek) kendiligindenBaslayacaklar(dir string) []pluginmgr.Plugin {
	d.mu.Lock()
	adaylar := append([]pluginmgr.Plugin(nil), d.eklentiler...)
	d.mu.Unlock()
	var out []pluginmgr.Plugin
	for _, p := range adaylar {
		if !p.Enabled || p.Label() == "" || p.Manifest.Category == pluginapi.KategoriTema {
			continue
		}
		gomulu := d.GomuluEklentiler != nil && d.GomuluEklentiler[p.Name()] != nil
		if pluginmgr.Uyumlu(p) != nil || (!gomulu && pluginmgr.Dogrula(p) != nil) {
			continue
		}
		if !gomulu && (len(p.Manifest.Permissions) == 0 || !pluginmgr.IzinOnayli(dir, p.Name(), p.Manifest.Permissions)) {
			continue
		}
		out = append(out, p)
	}
	return out
}

// eklentileriBaslat, AND açılınca kendiligindenBaslayacaklar'ı arka planda,
// AND'ın penceresinin içinde başlatır: kenar çubuğunda baştan çalışıyor
// görünürler ve tıklanınca beklemeden açılırlar. Sözde terminal yoksa
// terminal eklentileri başlatılmaz (ayrı konsol pencereleri açılmaz). Başlayan olursa
// arayüze "terminaller" olayı gider.
func (u *Uygulama) eklentileriBaslat(d *cekirdek) {
	if d.APIAdresi == "" {
		return
	}
	basladi := 0
	for _, pl := range d.kendiligindenBaslayacaklar(u.dir) {
		select {
		case <-u.bitti:
			return
		default:
		}
		if _, err := u.icerideBaslat(d, pl, kendiligindenSutun, kendiligindenSatir); err != nil {
			if errors.Is(err, errPTYYok) {
				continue // terminal eklentisi; arayüz kipindekiler yine başlar
			}
			log.Printf("masaüstü: eklenti %s kendiliğinden başlatılamadı: %v", pl.Name(), err)
			continue
		}
		basladi++
	}
	if basladi > 0 {
		u.yayin.gonder("terminaller", true)
	}
}
