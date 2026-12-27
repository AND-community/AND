package masaustu

// api.go — arayüzün çağırdığı uç noktalar. Metinler sunucuda etkin dile
// çevrilir (terminal arayüzüyle aynı çeviriler); ağdan gelen içerik hiçbir
// zaman HTML olarak değil, düz metin olarak gönderilir ve arayüz onu
// textContent ile yazar.

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bbcode"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/lisans"
	"github.com/lucian95511/and/internal/profile"
	"github.com/lucian95511/and/internal/tui"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/uygulama"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/protokol"
)

func (u *Uygulama) rotalar() {
	m := u.sv.mux
	// Her aşamada
	m.HandleFunc("GET /api/baslangic", u.baslangic)
	m.HandleFunc("POST /api/dil", u.dilSec)
	m.HandleFunc("GET /api/olaylar", u.yayin.isle)
	m.HandleFunc("POST /api/kapat", u.kapatIstegi)
	m.HandleFunc("POST /api/disari", u.disariAc)
	// Giriş
	m.HandleFunc("POST /api/giris", u.girisAc)
	m.HandleFunc("POST /api/kayit", u.kayitOl)
	m.HandleFunc("GET /api/kayit/kod", u.kayitKodu)
	m.HandleFunc("POST /api/kayit/dogrula", u.kayitDogrula)
	m.HandleFunc("POST /api/kayit/geri", u.kayitGeri)
	m.HandleFunc("POST /api/ad", u.adVer)
	m.HandleFunc("POST /api/sifre-gucu", u.sifreGucu)
	m.HandleFunc("POST /api/geri-yukleme", u.geriYuklemeyeGec)
	m.HandleFunc("POST /api/geri-yukleme/kod", u.geriYuklemeKodu)
	m.HandleFunc("GET /api/geri-yukleme/bilgi", u.geriYuklemeBilgisi)
	m.HandleFunc("POST /api/geri-yukleme/kaydet", u.geriYukle)
	m.HandleFunc("POST /api/geri-yukleme/ara", u.geriYuklemeAra)
	m.HandleFunc("POST /api/esle", u.esleyeGec)
	m.HandleFunc("POST /api/esle/ara", u.esleAra)
	m.HandleFunc("POST /api/esle/baglan", u.esleBaglan)
	m.HandleFunc("GET /api/esle/durum", u.esleDurum)
	m.HandleFunc("POST /api/esle/kaydet", u.esleKaydet)
	// Uygulama (çekirdek hazırken)
	m.HandleFunc("GET /api/oturum", u.cekirdekle(u.oturum))
	m.HandleFunc("GET /api/kurallar", u.kurallar)
	m.HandleFunc("POST /api/kurallar", u.kurallariKabulEt)
	m.HandleFunc("GET /api/forum", u.cekirdekle(u.forumOzeti))
	m.HandleFunc("GET /api/forum/konu", u.cekirdekle(u.konuGetir))
	m.HandleFunc("POST /api/forum/konu", u.cekirdekle(u.konuAc))
	m.HandleFunc("POST /api/forum/yanit", u.cekirdekle(u.yanitYaz))
	m.HandleFunc("POST /api/forum/sil", u.cekirdekle(u.konuSil))
	m.HandleFunc("GET /api/forum/profil", u.cekirdekle(u.yazarProfili))
	m.HandleFunc("POST /api/moderator", u.cekirdekle(u.moderatorAta))
	m.HandleFunc("GET /api/profil", u.cekirdekle(u.profilGetir))
	m.HandleFunc("POST /api/profil", u.cekirdekle(u.profilKaydet))
	m.HandleFunc("POST /api/profil/kurtarma-kodu", u.cekirdekle(u.profilKurtarmaKodu))
	m.HandleFunc("GET /api/hesap", u.cekirdekle(u.hesapGetir))
	m.HandleFunc("POST /api/hesap/sifre", u.cekirdekle(u.hesapSifre))
	m.HandleFunc("POST /api/hesap/cihaz-sil", u.cekirdekle(u.hesapCihazSil))
	m.HandleFunc("GET /api/cihaz-ekle", u.cekirdekle(u.cihazEkleDurumu))
	m.HandleFunc("POST /api/cihaz-ekle", u.cekirdekle(u.cihazEkle))
	m.HandleFunc("POST /api/cihaz-ekle/karar", u.cekirdekle(u.cihazEkleKarar))
	m.HandleFunc("POST /api/cihaz-ekle/kapat", u.cekirdekle(u.cihazEkleKapat))
	m.HandleFunc("GET /api/temalar", u.temalar)
	m.HandleFunc("POST /api/tema", u.temaSec)
	m.HandleFunc("GET /api/tema/ozel", u.temaOzelOnizle)
	m.HandleFunc("POST /api/tema/ozel", u.temaOzel)
	m.HandleFunc("GET /api/eklentiler", u.cekirdekle(u.eklentiListesi))
	m.HandleFunc("POST /api/eklenti/etkin", u.cekirdekle(u.eklentiEtkin))
	m.HandleFunc("POST /api/eklenti/ac", u.cekirdekle(u.eklentiAc))
	m.HandleFunc("GET /api/eklentiler/resmi", u.cekirdekle(u.resmiEklentiListesi))
	m.HandleFunc("GET /api/vitrin", u.cekirdekle(u.vitrinListesi))
	m.HandleFunc("POST /api/vitrin/yayinla", u.cekirdekle(u.vitrinYayinla))
	m.HandleFunc("POST /api/vitrin/paketten-oku", u.cekirdekle(u.vitrinPakettenOku))
	m.HandleFunc("POST /api/vitrin/kaldir", u.cekirdekle(u.vitrinKaldir))
	m.HandleFunc("POST /api/vitrin/incele", u.cekirdekle(u.vitrinIncele))
	m.HandleFunc("POST /api/eklenti/kur", u.cekirdekle(u.resmiEklentiKur))
	m.HandleFunc("POST /api/eklenti/kaldir", u.cekirdekle(u.resmiEklentiKaldir))
	m.HandleFunc("POST /api/eklenti/paket/yukle", u.cekirdekle(u.paketYukle))
	m.HandleFunc("POST /api/eklenti/paket/adres", u.cekirdekle(u.paketAdres))
	m.HandleFunc("GET /api/eklenti/paket/bekleyen", u.cekirdekle(u.paketBekleyen))
	m.HandleFunc("POST /api/eklenti/paket/onayla", u.cekirdekle(u.paketOnayla))
	m.HandleFunc("POST /api/eklenti/veri/temizle", u.cekirdekle(u.eklentiVeriTemizle))
	m.HandleFunc("POST /api/eklenti/yeniden-baslat", u.cekirdekle(u.eklentiYenidenBaslat))
	m.HandleFunc("POST /api/eklenti/guncelle-denetle", u.cekirdekle(u.eklentiGuncelleDenetle))
	m.HandleFunc("POST /devir/eklenti", u.eklentiDevirAl)
	m.HandleFunc("POST /devir/one-getir", u.pencereOneGetirDevirAl)
	m.HandleFunc("GET /api/harici", u.cekirdekle(u.hariciDurumu))
	m.HandleFunc("POST /api/harici", u.cekirdekle(u.hariciAyarla))
	m.HandleFunc("GET /api/webgiris", u.cekirdekle(u.webGirisGetir))
	m.HandleFunc("POST /api/webgiris/ayar", u.cekirdekle(u.webGirisAyar))
	m.HandleFunc("POST /api/webgiris/karar", u.cekirdekle(u.webGirisKarar))
	m.HandleFunc("POST /api/webgiris/unut", u.cekirdekle(u.webGirisUnut))
	m.HandleFunc("POST /api/webgiris/kod", u.cekirdekle(u.webGirisKod))
	m.HandleFunc("GET /api/masaustu/ayarlar", u.masaustuAyarlariGetir)
	m.HandleFunc("POST /api/masaustu/ayarlar", u.masaustuAyarlariKaydetIstek)
	m.HandleFunc("GET /api/uygulama/durum", u.uygulamaDurumu)
	m.HandleFunc("POST /api/uygulama/baslangic", u.uygulamaBaslangic)
	m.HandleFunc("POST /api/uygulama/kur", u.uygulamaKur)
	m.HandleFunc("GET /api/guncelleme", u.cekirdekle(u.guncellemeGetir))
	m.HandleFunc("POST /api/guncelleme/otomatik", u.cekirdekle(u.guncellemeOtomatik))
	m.HandleFunc("POST /api/guncelleme/denetle", u.cekirdekle(u.guncellemeDenetle))
	m.HandleFunc("POST /api/guncelleme/uygula", u.cekirdekle(u.guncellemeUygula))
	// AND'ın içinde çalışan eklentilerin terminalleri (bkz. terminal.go).
	m.HandleFunc("GET /api/terminal/akis", u.term.yayin.isle)
	m.HandleFunc("GET /api/terminal/liste", u.terminalListesi)
	m.HandleFunc("GET /api/terminal/gecmis", u.terminalGecmisi)
	m.HandleFunc("POST /api/terminal/yaz", u.terminaleYaz)
	m.HandleFunc("POST /api/terminal/boyut", u.terminaliBoyutla)
	m.HandleFunc("POST /api/terminal/kapat", u.terminaliKapat)
	// Arayüz kipindeki eklentiler (bkz. arayuz.go).
	m.HandleFunc("GET /api/arayuz/akis", u.arayuz.yayin.isle)
	m.HandleFunc("GET /api/arayuz/ekran", u.arayuzEkrani)
	m.HandleFunc("POST /api/arayuz/olay", u.arayuzOlayi)
	m.HandleFunc("POST /api/arayuz/web-mesaj", u.arayuzWebMesaj)
	m.HandleFunc("POST /api/arayuz/dosya", u.arayuzDosyaSonuc)
	m.HandleFunc("POST /api/arayuz/gorunur", u.arayuzGorunur)
	m.HandleFunc("POST /api/arayuz/git", u.arayuzGit)
	m.HandleFunc("POST /api/arayuz/kapat", u.arayuzuKapat)
	m.HandleFunc("GET /eklenti-ui/{token}/{yol...}", u.eklentiUIHizmeti)
	m.HandleFunc("GET /api/eklenti/oturumlar", u.eklentiOturumlari)
	m.HandleFunc("GET /api/bildirimler", u.cekirdekle(u.bildirimListesi))
	m.HandleFunc("POST /api/bildirim/okundu", u.cekirdekle(u.bildirimOkundu))
	m.HandleFunc("POST /api/bildirim/sil", u.cekirdekle(u.bildirimSil))
	m.HandleFunc("POST /api/bildirim/ayarlar", u.cekirdekle(u.bildirimAyarla))
	m.HandleFunc("POST /api/bildirim/test", u.cekirdekle(u.bildirimTest))
	m.HandleFunc("GET /api/ag", u.cekirdekle(u.agDurumu))
	m.HandleFunc("GET /api/hakkinda", u.hakkinda)
}

// cekirdekle, çekirdek henüz kurulmadıysa isteği 503 ile geri çevirir.
func (u *Uygulama) cekirdekle(f func(http.ResponseWriter, *http.Request, *cekirdek)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d := u.cek.Load()
		if d == nil {
			hataYaz(w, http.StatusServiceUnavailable, dil.T("AND başlatılıyor…"))
			return
		}
		f(w, r, d)
	}
}

// ─── Her aşamada ────────────────────────────────────────────────────────────

func (u *Uygulama) baslangic(w http.ResponseWriter, _ *http.Request) {
	asama := u.giris.durum()
	if asama == asamaBasliyor && u.cek.Load() != nil {
		asama = "uygulama"
	}
	diller := make([]map[string]string, len(dil.Diller))
	for i, d := range dil.Diller {
		diller[i] = map[string]string{"kod": d.Kod, "ad": d.Ad}
	}
	baslangicHatasi := ""
	if p := u.baslangicHata.Load(); p != nil {
		baslangicHatasi = *p
	}
	baslangicAdimi := ""
	if p := u.baslangicAdim.Load(); p != nil {
		baslangicAdimi = *p
	}
	jsonYaz(w, map[string]any{
		"asama":           asama,
		"baslangicHatasi": baslangicHatasi,
		"baslangicAdimi":  baslangicAdimi,
		"dil":             dil.Etkin(),
		"diller":          diller,
		"surum":           updater.Version,
		"metinler":        arayuzMetinleri(),
		"tema":            temaRenkleri(tui.TemaOku(u.dir)),
	})
}

func (u *Uygulama) dilSec(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Kod string `json:"kod"`
	}
	onceki := dil.Etkin()
	if jsonOku(r, &istek) != nil || !dil.Ayarla(istek.Kod) {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if err := dil.Kaydet(u.dir, istek.Kod); err != nil {
		hataYaz(w, http.StatusInternalServerError, dil.T("Dil seçimi kaydedilemedi: ")+err.Error())
		return
	}
	if dil.Etkin() != onceki {
		u.eklentilereDilBildir()
	}
	jsonYaz(w, map[string]any{"dil": dil.Etkin(), "metinler": arayuzMetinleri()})
}

func (u *Uygulama) kapatIstegi(w http.ResponseWriter, _ *http.Request) {
	jsonYaz(w, map[string]bool{"tamam": true})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	go func() {
		time.Sleep(30 * time.Millisecond)
		if u.pen != nil {
			go u.pen.kapat()
		}
		u.bitir()
	}()
}

// disariAc, içerikteki bir web bağlantısını (kullanıcı onayladıktan sonra)
// varsayılan tarayıcıda açar. Yalnızca http ve https adresleri açılır.
func (u *Uygulama) disariAc(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Adres string `json:"adres"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	a, err := url.Parse(temiz(istek.Adres))
	if err != nil || (a.Scheme != "http" && a.Scheme != "https") || a.Host == "" || a.User != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if err := tarayicidaAc(a.String()); err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

// ─── Oturum ve kurallar ─────────────────────────────────────────────────────

func (u *Uygulama) oturum(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	ad := ""
	if d.Kimlik != nil {
		ad = d.Kimlik.Name()
	}
	jsonYaz(w, map[string]any{
		"ad":                 ad,
		"anahtar":            d.anahtar,
		"peerID":             d.peerID,
		"rol":                d.rol(d.anahtar),
		"kurucu":             d.Kurucu,
		"surum":              updater.Version,
		"uyari":              d.Uyari,
		"kurallarOnayli":     tui.KurallarOnaylandi(u.dir),
		"menu":               d.menuEklentileri(),
		"arkaPlanDestekli":   u.arkaPlanDestekli(),
		"guncellemeDestekli": d.GuncellemeDenetim != nil,
		"uygulamaDestekli":   uygulama.Destekli(),
	})
}

func (u *Uygulama) kurallar(w http.ResponseWriter, _ *http.Request) {
	jsonYaz(w, map[string]any{
		"surum":    tui.KurallarSurumu,
		"giris":    dil.T("AND'ı kullanmadan önce gizlilik özetini ve topluluk kurallarını oku. Kabul ettiğinde bu ekran, kurallar değişene kadar bir daha gösterilmez."),
		"gizlilik": tui.GizlilikMaddeleri(),
		"kurallar": tui.KuralMaddeleri(),
		"not":      dil.T("Bunları istediğin zaman ana menüdeki AND hakkında ekranından yeniden okuyabilirsin."),
		"onayli":   tui.KurallarOnaylandi(u.dir),
	})
}

func (u *Uygulama) kurallariKabulEt(w http.ResponseWriter, _ *http.Request) {
	if err := tui.KurallariOnayla(u.dir); err != nil {
		hataYaz(w, http.StatusInternalServerError, dil.T("Onay kaydedilemedi: ")+err.Error())
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

// ─── Forum ──────────────────────────────────────────────────────────────────

type konuOzeti struct {
	ID           string    `json:"id"`
	Kategori     string    `json:"kategori"`
	KategoriAd   string    `json:"kategoriAd"`
	Baslik       string    `json:"baslik"`
	Yazar        string    `json:"yazar"`
	YazarAnahtar string    `json:"yazarAnahtar,omitempty"`
	YazarKisa    string    `json:"yazarKisa"`
	Rol          string    `json:"rol,omitempty"`
	Zaman        time.Time `json:"zaman"`
	SonEtkinlik  time.Time `json:"sonEtkinlik"`
	Yanit        int       `json:"yanit"`
	Kendi        bool      `json:"kendi,omitempty"`
	// Silinebilir: kendi konusu ya da kurucu/moderatör yetkisiyle silinebilir.
	Silinebilir bool `json:"silinebilir,omitempty"`
}

func kisaAnahtar(a string) string {
	if len(a) <= 8 {
		return a
	}
	return a[:8]
}

func (d *cekirdek) konuOzeti(p *forum.Post) konuOzeti {
	yanitlar := d.Forum.Replies(p.ID)
	son := p.CreatedAt
	for _, r := range yanitlar {
		if r.CreatedAt.After(son) {
			son = r.CreatedAt
		}
	}
	return konuOzeti{
		ID: p.ID, Kategori: p.Category, KategoriAd: dil.T(p.Category),
		Baslik: p.Title, Yazar: p.AuthorName, YazarAnahtar: p.AuthorKey, YazarKisa: kisaAnahtar(p.AuthorKey),
		Rol: d.rol(p.AuthorKey), Zaman: p.CreatedAt, SonEtkinlik: son, Yanit: len(yanitlar),
		Kendi:       p.AuthorKey == d.anahtar,
		Silinebilir: p.AuthorKey == d.anahtar || d.Moderasyon.silebilir(p.AuthorKey),
	}
}

type yanitBilgisi struct {
	ID           string         `json:"id"`
	Yazar        string         `json:"yazar"`
	YazarAnahtar string         `json:"yazarAnahtar,omitempty"`
	YazarKisa    string         `json:"yazarKisa"`
	Rol          string         `json:"rol,omitempty"`
	Zaman        time.Time      `json:"zaman"`
	Govde        []bbcode.Parca `json:"govde"`
	Kendi        bool           `json:"kendi,omitempty"`
	Silinebilir  bool           `json:"silinebilir,omitempty"`
}

// forumOzeti, kategorileri (konu sayılarıyla) ve seçilen kategorinin
// konularını son etkinliğe göre sıralı döner. Kategori boşsa bütün konular.
func (u *Uygulama) forumOzeti(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if d.Forum == nil {
		hataYaz(w, http.StatusServiceUnavailable, "")
		return
	}
	sayilar := d.Forum.CategoryCounts()
	kategoriler := make([]map[string]any, 0, len(protokol.Kategoriler))
	for _, k := range protokol.Kategoriler {
		kategoriler = append(kategoriler, map[string]any{"ad": k, "etiket": dil.T(k), "sayi": sayilar[k]})
	}
	secili := r.URL.Query().Get("kategori")
	var konular []*forum.Post
	if secili != "" && protokol.GecerliKategori(secili) {
		konular = d.Forum.PostsByCategory(secili)
	} else {
		konular = d.Forum.AllInMemoryPosts()
	}
	ozetler := make([]konuOzeti, 0, len(konular))
	for _, p := range konular {
		ozetler = append(ozetler, d.konuOzeti(p))
	}
	sort.Slice(ozetler, func(i, j int) bool { return ozetler[i].SonEtkinlik.After(ozetler[j].SonEtkinlik) })
	jsonYaz(w, map[string]any{
		"kategoriler": kategoriler,
		"toplam":      d.Forum.TotalPosts(),
		"konular":     ozetler,
	})
}

func (u *Uygulama) konuGetir(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	if d.Forum == nil {
		hataYaz(w, http.StatusServiceUnavailable, "")
		return
	}
	id := r.URL.Query().Get("id")
	p := d.Forum.PostByID(id)
	if p == nil {
		hataYaz(w, http.StatusNotFound, dil.T("Konu bulunamadı; silinmiş ya da süresi dolmuş olabilir."))
		return
	}
	yanitlar := d.Forum.Replies(p.ID)
	sort.SliceStable(yanitlar, func(i, j int) bool { return yanitlar[i].CreatedAt.Before(yanitlar[j].CreatedAt) })
	liste := make([]yanitBilgisi, len(yanitlar))
	for i, y := range yanitlar {
		liste[i] = yanitBilgisi{
			ID: y.ID, Yazar: y.AuthorName, YazarAnahtar: y.AuthorKey, YazarKisa: kisaAnahtar(y.AuthorKey),
			Rol: d.rol(y.AuthorKey), Zaman: y.CreatedAt, Govde: bbcode.Parcala(y.Body),
			Kendi: y.AuthorKey == d.anahtar, Silinebilir: d.Moderasyon.silebilir(y.AuthorKey),
		}
	}
	jsonYaz(w, map[string]any{
		"konu":     d.konuOzeti(p),
		"govde":    bbcode.Parcala(p.Body),
		"yanitlar": liste,
		"sinir":    forum.MaxBodyBytes,
	})
}

// icerikDenetle, bir konu ya da yanıt metnini doğrular; sorun yoksa boş döner.
func icerikDenetle(icerik string, bosHata string) string {
	return icerikDenetleTur(icerik, bosHata, false)
}

func icerikDenetleTur(icerik string, bosHata string, konu bool) string {
	switch {
	case icerik == "":
		return bosHata
	case !bbcode.Dengeli(icerik):
		return dil.T("Kapanmamış [code] etiketi var, kontrol edin")
	case len(icerik) > forum.MaxBodyBytes:
		if konu {
			return dil.F("İçerik çok uzun (%d/%d bayt)", len(icerik), forum.MaxBodyBytes)
		}
		return dil.F("Yanıt çok uzun (%d/%d bayt)", len(icerik), forum.MaxBodyBytes)
	}
	return ""
}

const enUzunBaslik = 100

func (u *Uygulama) konuAc(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Kategori string `json:"kategori"`
		Baslik   string `json:"baslik"`
		Metin    string `json:"metin"`
	}
	if jsonOku(r, &istek) != nil || d.Forum == nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	baslik, metin := temiz(istek.Baslik), temiz(istek.Metin)
	switch {
	case !protokol.GecerliKategori(istek.Kategori):
		hataYaz(w, http.StatusBadRequest, dil.T("Bir kategori seç."))
		return
	case baslik == "":
		hataYaz(w, http.StatusBadRequest, dil.T("Başlık boş olamaz"))
		return
	case len([]rune(baslik)) > enUzunBaslik:
		hataYaz(w, http.StatusBadRequest, dil.F("Başlık en çok %d karakter olabilir.", enUzunBaslik))
		return
	}
	if h := icerikDenetleTur(metin, dil.T("İçerik boş olamaz"), true); h != "" {
		hataYaz(w, http.StatusBadRequest, h)
		return
	}
	p, err := d.Forum.CreatePost(r.Context(), istek.Kategori, baslik, metin)
	if err != nil {
		hataYaz(w, http.StatusBadGateway, err.Error())
		return
	}
	u.yayin.gonder("forum", map[string]string{"tur": "konu", "konu": p.ID, "kategori": p.Category})
	jsonYaz(w, map[string]string{"id": p.ID})
}

func (u *Uygulama) yanitYaz(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Konu  string `json:"konu"`
		Metin string `json:"metin"`
	}
	if jsonOku(r, &istek) != nil || d.Forum == nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if d.Forum.PostByID(istek.Konu) == nil {
		hataYaz(w, http.StatusNotFound, dil.T("Konu bulunamadı; silinmiş ya da süresi dolmuş olabilir."))
		return
	}
	metin := temiz(istek.Metin)
	if h := icerikDenetle(metin, dil.T("Yanıt boş olamaz")); h != "" {
		hataYaz(w, http.StatusBadRequest, h)
		return
	}
	if _, err := d.Forum.CreateReply(r.Context(), istek.Konu, metin); err != nil {
		hataYaz(w, http.StatusBadGateway, err.Error())
		return
	}
	u.yayin.gonder("forum", map[string]string{"tur": "yanit", "konu": istek.Konu})
	jsonYaz(w, map[string]bool{"tamam": true})
}

func (u *Uygulama) konuSil(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		ID string `json:"id"`
	}
	if jsonOku(r, &istek) != nil || d.Forum == nil || istek.ID == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	p := d.Forum.PostByID(istek.ID)
	if p == nil {
		if y := d.Forum.ReplyByID(istek.ID); y != nil {
			u.yanitSilIstegi(w, r, d, y)
			return
		}
		hataYaz(w, http.StatusNotFound, dil.T("Konu bulunamadı; silinmiş ya da süresi dolmuş olabilir."))
		return
	}
	var err error
	switch {
	case p.AuthorKey == d.anahtar:
		err = d.Forum.DeleteOwnPost(r.Context(), istek.ID)
	case d.Moderasyon.silebilir(p.AuthorKey):
		err = d.Moderasyon.sil(r.Context(), istek.ID)
	default:
		hataYaz(w, http.StatusForbidden, "")
		return
	}
	if err != nil {
		hataYaz(w, http.StatusBadGateway, err.Error())
		return
	}
	u.yayin.gonder("forum", map[string]string{"tur": "silindi", "konu": istek.ID})
	jsonYaz(w, map[string]bool{"tamam": true})
}

func (u *Uygulama) yazarProfili(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	anahtar := strings.TrimSpace(r.URL.Query().Get("anahtar"))
	if anahtar == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	ad := strings.TrimSpace(r.URL.Query().Get("ad"))
	o := map[string]any{
		"ad":      ad,
		"anahtar": anahtar,
		"kisa":    kisaAnahtar(anahtar),
		"rol":     d.rol(anahtar),
		"kendi":   anahtar == d.anahtar,
		// moderator: kurucunun verdiği geçerli bir sertifikası var;
		// atayabilir: bu düğüm (kurucu) moderatörlük verip alabilir.
		"moderator":  d.Moderasyon.moderatorMu(anahtar),
		"atayabilir": d.Moderasyon.atayabilir(anahtar),
	}
	if d.Profil != nil {
		if p := d.Profil.Get(anahtar); p != nil {
			o["bio"], o["durum"], o["baglanti"], o["github"] = p.Bio, p.Status, p.Link, p.GitHubUser
			etiketler := make([]string, 0, len(p.Tags))
			for _, et := range p.Tags {
				etiketler = append(etiketler, dil.T(et))
			}
			o["etiketler"] = etiketler
		}
	}
	if d.Forum != nil {
		konu, yanit, katilim := d.Forum.AuthorStats(anahtar)
		o["konuSayisi"], o["yanitSayisi"] = konu, yanit
		if !katilim.IsZero() {
			o["katilim"] = katilim
		}
	}
	jsonYaz(w, o)
}

// ─── Profil ─────────────────────────────────────────────────────────────────

func (u *Uygulama) profilGetir(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	o := map[string]any{
		"ad": d.Kimlik.Name(), "anahtar": d.anahtar, "peerID": d.peerID, "rol": d.rol(d.anahtar),
		"sinir": map[string]int{"bio": profile.MaxBioBytes, "durum": profile.MaxStatusBytes,
			"baglanti": profile.MaxLinkBytes, "etiket": profile.MaxTags},
	}
	kategoriler := make([]map[string]string, len(protokol.Kategoriler))
	for i, k := range protokol.Kategoriler {
		kategoriler[i] = map[string]string{"ad": k, "etiket": dil.T(k)}
	}
	o["kategoriler"] = kategoriler
	if d.Profil != nil {
		if p := d.Profil.Get(d.anahtar); p != nil {
			o["bio"], o["durum"], o["baglanti"], o["etiketler"], o["github"] = p.Bio, p.Status, p.Link, p.Tags, p.GitHubUser
		}
	}
	if d.Forum != nil {
		konu, yanit, katilim := d.Forum.AuthorStats(d.anahtar)
		o["konuSayisi"], o["yanitSayisi"] = konu, yanit
		if !katilim.IsZero() {
			o["katilim"] = katilim
		}
	}
	jsonYaz(w, o)
}

func (u *Uygulama) profilKaydet(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Bio       string   `json:"bio"`
		Durum     string   `json:"durum"`
		Baglanti  string   `json:"baglanti"`
		Etiketler []string `json:"etiketler"`
	}
	if jsonOku(r, &istek) != nil || d.Profil == nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	var etiketler []string
	for _, k := range protokol.Kategoriler {
		if slices.Contains(istek.Etiketler, k) {
			etiketler = append(etiketler, k)
		}
	}
	if len(etiketler) > profile.MaxTags {
		etiketler = etiketler[:profile.MaxTags]
	}
	github := ""
	if p := d.Profil.Get(d.anahtar); p != nil {
		github = p.GitHubUser // ayrı bir akışla doğrulanır; burada korunur
	}
	err := d.Profil.PublishOwn(r.Context(), profile.OwnUpdate{
		Bio: temiz(istek.Bio), Status: temiz(istek.Durum), Link: temiz(istek.Baglanti), Tags: etiketler, GitHubUser: github,
	})
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

// profilKurtarmaKodu, kimlik dosyasını şifreyle doğrulayarak kullanıcının
// kurtarma kodunu döndürür. Yanlış şifrede 401 döner; kod kalıcı tutulmaz.
func (u *Uygulama) profilKurtarmaKodu(w http.ResponseWriter, r *http.Request, _ *cekirdek) {
	var istek struct {
		Sifre string `json:"sifre"`
	}
	if jsonOku(r, &istek) != nil || istek.Sifre == "" {
		hataYaz(w, http.StatusBadRequest, dil.T("şifre boş olamaz"))
		return
	}
	if u.giris == nil || u.giris.dosya == "" {
		hataYaz(w, http.StatusServiceUnavailable, dil.T("Bir şeyler ters gitti."))
		return
	}
	if u.bekletmede(w) {
		return
	}
	id, err := stdcrypto.LoadEncrypted(u.giris.dosya, istek.Sifre)
	if err != nil {
		if errors.Is(err, stdcrypto.ErrWrongPassphrase) {
			u.yanlisSifre(w, dil.T("şifre yanlış, tekrar dene"))
			return
		}
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	u.bekletme.Sifirla()
	jsonYaz(w, map[string]string{"kod": id.RecoveryCode()})
}

// ─── Hakkında ───────────────────────────────────────────────────────────────

func (u *Uygulama) hakkinda(w http.ResponseWriter, r *http.Request) {
	bilesen := len(lisans.Moduller())
	switch r.URL.Query().Get("sekme") {
	case "lisans":
		jsonYaz(w, map[string]any{
			"giris": dil.T("GNU Affero Genel Kamu Lisansı, sürüm 3. Aşağıdaki resmî İngilizce metin bağlayıcıdır."),
			"metin": lisans.Metin(),
		})
	case "ucuncu":
		jsonYaz(w, map[string]any{
			"giris": dil.F("AND %d açık kaynak bileşen içerir; her biri kendi lisansıyla dağıtılır. Aşağıdaki özgün İngilizce bildirim her bileşenin lisans metnini içerir.", bilesen),
			"metin": lisans.UcuncuTaraf(),
		})
	default:
		jsonYaz(w, map[string]any{
			"bilgiler": [][2]string{
				{dil.T("Sürüm"), updater.Version},
				{dil.T("Derleme"), updater.DerlemeSatiri()},
				{dil.T("Lisans"), lisans.Ad},
				{dil.T("Kaynak kodu"), lisans.KaynakKodu},
				{dil.T("Veri dizini"), u.dir},
			},
			"yasal": []string{
				dil.T("Telif hakkı (C) 2026 AND katkıcıları"),
				dil.T("Bu program özgür yazılımdır: GNU AGPL-3.0 koşullarıyla değiştirip yeniden dağıtabilirsin.") + " " +
					dil.T("Program yararlı olması umuduyla dağıtılır."),
				dil.T("Yasaların izin verdiği ölçüde HİÇBİR GARANTİSİ YOKTUR.") + " " +
					dil.T("Satılabilirlik ya da belirli bir amaca uygunluk garantisi de verilmez; ayrıntılar Lisans sekmesindedir."),
				dil.T("AND'ı değiştirip ağ üzerinden başkalarının kullanımına sunarsan, lisansın 13. maddesi gereği değiştirdiğin sürümün kaynak kodunu da onlara sunmalısın."),
			},
			"ucuncu":        dil.F("AND %d açık kaynak bileşen içerir; her biri kendi lisansıyla dağıtılır. Lisans metinleri Üçüncü taraf sekmesinde ve and --ucuncu-taraf çıktısındadır.", bilesen),
			"guvenlik":      dil.T("Güvenlik açıklarını herkese açık bir issue yerine SECURITY.md'deki adrese bildir."),
			"gizlilikGiris": dil.T("AND'ın hangi verileri nerede tuttuğu ve kimlerin görebileceği:"),
			"gizlilik":      tui.GizlilikMaddeleri(),
			"gizlilikNot": dil.F("Bu cihazdaki verilerin %s dizinindedir; AND'ı kaldırırken bu dizini silerek hepsini silebilirsin. Başka eşlere yayılmış içerik bundan etkilenmez.", u.dir) +
				" " + dil.T("Tamamı: depodaki GIZLILIK.md."),
			"kurallarGiris": dil.T("AND'ı kullanırken şu kurallara uyarsın:"),
			"kurallar":      tui.KuralMaddeleri(),
			"kurallarNot":   dil.F("Kuralların sürümü: %d. Tamamı: depodaki KULLANIM_KOSULLARI.md.", tui.KurallarSurumu),
		})
	}
}

// guvenliMetin, eşlerin kendi beyan ettiği kısa bir metni (ör. sürüm)
// kontrol karakterlerinden temizler.
func guvenliMetin(s string) string { return strings.TrimSpace(pluginui.Safe(s)) }
