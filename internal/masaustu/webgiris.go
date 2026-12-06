package masaustu

// webgiris.go — "AND ile Giriş"in masaüstü yüzü: web sitelerinden gelen giriş
// isteklerinin onay diyaloğu (canlı akışta "webgiris" olayı), Ayarlar › Web
// siteleriyle giriş (aç/kapat, geliştirici kipi, Bağlı siteler, kodla giriş).
// İşin kendisi internal/webgiris'tedir.

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net/http"

	agiris "github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/webgiris"
)

// onayJSON, onay diyaloğunun verisidir: istek, kanal ve kullanıcının
// paylaşabileceği ad ve AND kimliği.
func onayJSON(o webgiris.Onay, d *cekirdek) map[string]any {
	ad, peer := "", ""
	if d.Kimlik != nil {
		ad = d.Kimlik.Name()
		peer = agiris.PeerID(d.Kimlik.PrivateKey().Public().(ed25519.PublicKey))
	}
	return map[string]any{"id": o.ID, "istek": o.Istek, "kanal": o.Kanal, "ilk": o.Ilk, "gelistirici": o.Gelistirici,
		"once_yerel": o.OnceYerel, "ad": ad, "peer": peer}
}

// webGirisIlet, servisin olaylarını arayüze iletir; yeni bir onayda
// pencere öne gelir.
func (u *Uygulama) webGirisIlet(ctx context.Context, d *cekirdek) {
	if d == nil || d.WebGiris == nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-u.bitti:
			return
		case o := <-d.WebGiris.Olaylar():
			switch {
			case o.Onay != nil:
				u.yayin.gonder("webgiris", map[string]any{"tur": "onay", "onay": onayJSON(*o.Onay, d)})
				if u.pen != nil {
					u.pen.oneGetir()
				}
				u.webGirisBildir(d, *o.Onay)
			case o.Iptal != "":
				u.yayin.gonder("webgiris", map[string]any{"tur": "iptal", "id": o.Iptal})
				u.webGirisBildirimiSil(d, o.Iptal)
			case o.Bildirim != "":
				u.yayin.gonder("webgiris", map[string]any{"tur": "bildirim", "metin": o.Bildirim, "hata": o.Hata})
			}
		}
	}
}

func webGirisDurumu(d *cekirdek) map[string]any {
	if d.WebGiris == nil {
		return map[string]any{"var": false}
	}
	a := d.WebGiris.Ayarlar()
	bekleyenler := []map[string]any{}
	for _, o := range d.WebGiris.Bekleyenler() {
		bekleyenler = append(bekleyenler, onayJSON(o, d))
	}
	return map[string]any{"var": true, "acik": a.Acik, "gelistirici": a.Gelistirici, "siteler": d.WebGiris.Siteler(), "bekleyenler": bekleyenler}
}

func (u *Uygulama) webGirisGetir(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	jsonYaz(w, webGirisDurumu(d))
}

// webGirisYok, servis yoksa (ör. çekirdek onsuz kuruldu) yanıtı yazar.
func webGirisYok(w http.ResponseWriter, d *cekirdek) bool {
	if d.WebGiris == nil {
		hataYaz(w, http.StatusConflict, dil.T("AND ile Giriş bu AND'da yok"))
		return true
	}
	return false
}

func (u *Uygulama) webGirisAyar(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Acik        bool `json:"acik"`
		Gelistirici bool `json:"gelistirici"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if webGirisYok(w, d) {
		return
	}
	if err := d.WebGiris.AyarlarKaydet(webgiris.Ayarlar{Acik: istek.Acik, Gelistirici: istek.Gelistirici}); err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	if d.WebGirisSema != nil {
		d.WebGirisSema(istek.Acik)
	}
	jsonYaz(w, webGirisDurumu(d))
}

func (u *Uygulama) webGirisKarar(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		ID         string `json:"id"`
		Onay       bool   `json:"onay"`
		Ad         bool   `json:"ad"`
		AndKimligi bool   `json:"and_kimligi"`
		Hatirla    bool   `json:"hatirla"`
		Adres      bool   `json:"adres"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if webGirisYok(w, d) {
		return
	}
	sec := webgiris.Secim{Onay: istek.Onay, Ad: istek.Ad, AndKimligi: istek.AndKimligi, Hatirla: istek.Hatirla, Adres: istek.Adres}
	if err := d.WebGiris.Karar(istek.ID, sec); err != nil {
		if errors.Is(err, webgiris.ErrAdresDogrulanmadi) {
			hataYaz(w, http.StatusBadRequest, dil.T("Onaylamak için önce adres çubuğuna bakıp kutuyu işaretle."))
			return
		}
		hataYaz(w, http.StatusConflict, dil.T("Bu giriş isteği artık açık değil."))
		return
	}
	u.webGirisBildirimiSil(d, istek.ID)
	jsonYaz(w, map[string]bool{"tamam": true})
}

// webGirisBildir: pencere yokken (gömülü kip: telefondaki AND) yerel köprüden
// gelen onay için bildirim ekler. Kullanıcı o sırada tarayıcıdadır; bildirime
// dokununca AND açılır ve arayüz bekleyen onayı gösterir. and:// ve Kodla
// giriş AND'ı zaten öne getirir; masaüstünde pencere öne gelir.
func (u *Uygulama) webGirisBildir(d *cekirdek, o webgiris.Onay) {
	if u.pen != nil || d == nil || d.Bildirim == nil || o.Kanal != agiris.KanalYerel {
		return
	}
	// Metin, tarayıcının doğruladığı alanı gösterir; sitenin kendi verdiği adı
	// değil (taklit site başka bir adla gelebilir). Onay penceresi de böyle.
	_, _, _ = d.Bildirim.Ekle(bildirim.Girdi{
		Kaynak: bildirim.KaynakAND,
		Baslik: dil.T("Giriş onayı"),
		Metin:  dil.F("%s AND ile giriş yapmak istiyor", o.Istek.Alan),
		Tur:    bildirim.TurUyari,
		Hedef:  "ayarlar/webgiris",
		Grup:   "webgiris:" + o.ID,
	})
}

// webGirisBildirimiSil, onay kararlaşınca ya da kapanınca bildirimini siler.
func (u *Uygulama) webGirisBildirimiSil(d *cekirdek, id string) {
	if d == nil || d.Bildirim == nil || id == "" {
		return
	}
	d.Bildirim.GrupSil(bildirim.KaynakAND, "webgiris:"+id)
}

func (u *Uygulama) webGirisUnut(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Alan string `json:"alan"`
	}
	if jsonOku(r, &istek) != nil || istek.Alan == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if webGirisYok(w, d) {
		return
	}
	if err := d.WebGiris.Unut(istek.Alan); err != nil {
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonYaz(w, webGirisDurumu(d))
}

// webGirisKod, Kodla giriş'i başlatır: adres ve kod hemen denetlenir, giriş
// arka planda sürer (onay diyaloğu ve sonuç bildirimi canlı akıştan gelir).
func (u *Uygulama) webGirisKod(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Adres string `json:"adres"`
		Kod   string `json:"kod"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if webGirisYok(w, d) {
		return
	}
	if err := d.WebGiris.KodDenetle(istek.Adres, istek.Kod); err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	go func() { _ = d.WebGiris.KodlaGiris(context.Background(), istek.Adres, istek.Kod) }()
	jsonYaz(w, map[string]bool{"tamam": true})
}
