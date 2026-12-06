package giris

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/maphash"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Sunucu sınırları.
const (
	govdeSiniri     = 16 << 10
	kodDenemeSiniri = 5  // bir kod en çok bu kadar kez getirilebilir
	ipDakikaSiniri  = 30 // bir IP dakikada en çok bu kadar kod sorgusu yapar
	cerezAdi        = "and_giris"
	varsayilanOnek  = "/and-giris"
)

// Ayar, Isleyici'nin ayarlarıdır. Yalnızca Koken zorunludur.
type Ayar struct {
	// Koken, sitenin adresidir (ör. https://ornek.com). Ters vekil arkasında
	// da yalnızca bu kullanılır; isteğin Host başlığına bakılmaz.
	Koken string
	// Alan, kullanıcı kimliklerinin bağlı olduğu addır; boşsa kökenin ana
	// bilgisayarı. Değişirse kullanıcı kimlikleri de değişir.
	Alan string
	// Ad, AND'ın onay penceresinde görünen site adıdır (bilgi amaçlı).
	Ad string
	// Istenenler: IstenenAd ve/veya IstenenAndKimligi; boşsa yalnızca ad.
	Istenenler []string
	// Zorunlu, istenenlerden kullanıcının paylaşmak zorunda olduklarıdır.
	Zorunlu []string
	// YalnizYerel, yalnızca kökeni tarayıcıdan doğrulanmış (yerel köprü)
	// girişleri kabul eder.
	YalnizYerel bool
	// Onek, uç noktaların yol önekidir; varsayılan "/and-giris".
	Onek string
	// Depo, istekleri saklar; varsayılan BellekDepo (tek süreç).
	Depo Depo
	// GirisYapildi, doğrulanmış kullanıcıyı sitenin kendi hesaplarına verir
	// (hesabı bulur ya da açar); her zaman kullanıcının kendi tarayıcısından
	// gelen istekte çağrılır, böylece site burada kendi oturum çerezini
	// koyabilir. Hata dönerse giriş olmaz ve hatanın metni ziyaretçiye
	// gösterilir. Nil ise hazır oturum kullanılır (bkz. Site.Kullanicisi).
	GirisYapildi func(w http.ResponseWriter, r *http.Request, k Kullanici) error
	// Oturum, GirisYapildi verildiğinde de hazır oturumu açar.
	Oturum bool
	// OturumAnahtari, hazır oturum çerezini imzalar (en az 32 karakter);
	// boşsa AND_GIRIS_ANAHTAR ortam değişkeni, o da boşsa bu sürece özel
	// rastgele bir anahtar (süreç yeniden başlayınca oturumlar kapanır).
	OturumAnahtari string
	// Saat, şimdiki zamandır (test için); varsayılan time.Now.
	Saat func() time.Time
	// Gelistirici, http://localhost kökenlerine izin verir.
	Gelistirici bool
}

// Site, AND ile Giriş'in site tarafıdır: uç noktaları sunan bir
// http.Handler ve hazır oturumdaki kullanıcıyı veren Kullanicisi.
type Site struct {
	a      Ayar
	kesif  string // keşif belgesinin adresi
	yol    string // AND'a elle yazılacak adres (kesif_yolu)
	ipMu   sync.Mutex
	ipler  map[string][]time.Time
	ipSil  time.Time // IP sayaçlarının son ayıklanması
	beklen Beklenen
	// kilitler, aynı isteğin kaydını okuyup güncelleyen işlemleri sıraya
	// sokar: eşzamanlı iki yanıt/doğrulama/yoklama tek giriş yaptırır.
	kilitler [64]sync.Mutex
	tohum    maphash.Seed
	// anahtar, hazır oturumun imza anahtarıdır; nil ise hazır oturum kapalı.
	anahtar      []byte
	oturumDurumu string // saglik için: yok, gecici ya da kalici
}

// Isleyici, AND ile Giriş'in site tarafını kurar. Site sitenin köküne
// bağlanır: "/.well-known/and-giris.json" ve Onek altındaki baslat, istek,
// yanit, durum, dogrula, saglik (hazır oturumda ayrıca ben ve cikis)
// uçlarını sunar; diğer yollar 404'tür (bir yönlendiriciye
// "/.well-known/and-giris.json" ve Onek+"/" olarak da bağlanabilir).
func Isleyici(a Ayar) (*Site, error) {
	koken, err := KokenNormalize(a.Koken, a.Gelistirici)
	if err != nil {
		return nil, fmt.Errorf("giris: Koken: %w", err)
	}
	a.Koken = koken
	anahtar, oturumDurumu := []byte(nil), "yok"
	if a.GirisYapildi == nil || a.Oturum {
		if anahtar, oturumDurumu, err = oturumAnahtariSec(a.OturumAnahtari); err != nil {
			return nil, fmt.Errorf("giris: %w", err)
		}
	}
	if a.Onek == "" {
		a.Onek = varsayilanOnek
	}
	if !strings.HasPrefix(a.Onek, "/") || strings.HasSuffix(a.Onek, "/") {
		return nil, fmt.Errorf("giris: Onek \"/\" ile başlamalı ve onunla bitmemeli: %q", a.Onek)
	}
	if len(a.Istenenler) == 0 {
		a.Istenenler = []string{IstenenAd}
	}
	if a.Depo == nil {
		a.Depo = BellekDepo()
	}
	if a.Saat == nil {
		a.Saat = time.Now
	}
	ornek, err := IstekUret(a.Koken, a.Alan, a.Ad, a.Istenenler, a.Zorunlu, time.Now())
	if err != nil {
		return nil, fmt.Errorf("giris: %w", err)
	}
	a.Alan = ornek.Alan
	h := &Site{a: a, kesif: a.Koken + "/.well-known/and-giris.json", ipler: map[string][]time.Time{}, tohum: maphash.MakeSeed(),
		yol:     strings.TrimPrefix(strings.TrimPrefix(a.Koken, "https://"), "http://"),
		beklen:  Beklenen{Koken: a.Koken, Alan: a.Alan, YalnizYerel: a.YalnizYerel, Zorunlu: a.Zorunlu},
		anahtar: anahtar, oturumDurumu: oturumDurumu}
	return h, nil
}

func (h *Site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	yol := r.URL.Path
	if yol == "/.well-known/and-giris.json" {
		h.yalnizGet(w, r, h.kesifBelgesi)
		return
	}
	ad, ok := strings.CutPrefix(yol, h.a.Onek+"/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	switch ad {
	case "baslat":
		h.yalnizPost(w, r, h.baslat)
	case "istek":
		h.yalnizGet(w, r, h.istekGetir)
	case "yanit":
		h.yalnizPost(w, r, h.yanit)
	case "durum":
		h.yalnizGet(w, r, h.durum)
	case "dogrula":
		h.yalnizPost(w, r, h.dogrula)
	case "saglik":
		h.yalnizGet(w, r, h.saglik)
	case "ben":
		if h.anahtar == nil {
			http.NotFound(w, r)
			return
		}
		h.yalnizGet(w, r, h.ben)
	case "cikis":
		if h.anahtar == nil {
			http.NotFound(w, r)
			return
		}
		h.yalnizPost(w, r, h.cikis)
	default:
		http.NotFound(w, r)
	}
}

func (h *Site) yalnizGet(w http.ResponseWriter, r *http.Request, f http.HandlerFunc) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		hataYaz(w, http.StatusMethodNotAllowed, "bicim", "yalnızca GET")
		return
	}
	f(w, r)
}

func (h *Site) yalnizPost(w http.ResponseWriter, r *http.Request, f http.HandlerFunc) {
	if r.Method != http.MethodPost {
		hataYaz(w, http.StatusMethodNotAllowed, "bicim", "yalnızca POST")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, govdeSiniri)
	f(w, r)
}

func jsonYaz(w http.ResponseWriter, kod int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(kod)
	e := json.NewEncoder(w)
	e.SetEscapeHTML(false)
	_ = e.Encode(v)
}

func hataYaz(w http.ResponseWriter, kod int, hata, ileti string) {
	jsonYaz(w, kod, map[string]string{"hata": hata, "ileti": ileti})
}

// icHata, beklenmeyen bir hatayı sunucu günlüğüne yazar; yanıtta ayrıntı
// (depo adresi, dosya yolu…) dönmez.
func icHata(w http.ResponseWriter, hata string, err error) {
	log.Printf("and-giris: %s: %v", hata, err)
	hataYaz(w, http.StatusInternalServerError, hata, "sunucu hatası")
}

// yabanciKoken, isteğin tarayıcıda başka bir siteden yapıldığıdır. Origin
// yoksa (tarayıcı dışı) ya da "null"sa (Referrer-Policy: no-referrer olan
// sayfalar aynı kökende de "null" yollar) yabancı sayılmaz; tarayıcı
// çerezleri zaten SameSite=Lax ile başka sitelerin POST'una eklemez.
func (h *Site) yabanciKoken(r *http.Request) bool {
	o := r.Header.Get("Origin")
	return o != "" && o != "null" && o != h.a.Koken
}

// kilit, id'nin kilidini alır ve bırakma işlevini döndürür.
func (h *Site) kilit(id string) func() {
	m := &h.kilitler[maphash.String(h.tohum, id)%uint64(len(h.kilitler))]
	m.Lock()
	return m.Unlock
}

// dogrulamaHatasi, Dogrula'nın hatasını yanıta yazar.
func dogrulamaHatasi(w http.ResponseWriter, err error) {
	kod := HataKodu(err)
	if kod == "" {
		kod = "bicim"
	}
	hataYaz(w, http.StatusBadRequest, kod, err.Error())
}

func (h *Site) kesifBelgesi(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	jsonYaz(w, http.StatusOK, map[string]any{"surum": Surum, "ad": h.a.Ad,
		"istek_adresi": h.a.Koken + h.a.Onek + "/istek", "yanit_adresi": h.a.Koken + h.a.Onek + "/yanit"})
}

func (h *Site) saglik(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	jsonYaz(w, http.StatusOK, map[string]any{"surum": Surum, "koken": h.a.Koken, "alan": h.a.Alan,
		"saat": h.a.Saat().Unix(), "kesif": true, "oturum": h.oturumDurumu})
}

func ozet(s string) string {
	t := sha256.Sum256([]byte(s))
	return hex.EncodeToString(t[:])
}

// tarayiciCerezi, isteğin and_giris çerezidir (yoksa boş).
func tarayiciCerezi(r *http.Request) string {
	c, err := r.Cookie(cerezAdi)
	if err != nil || len(c.Value) < 32 || len(c.Value) > 64 {
		return ""
	}
	return c.Value
}

func (h *Site) baslat(w http.ResponseWriter, r *http.Request) {
	if h.yabanciKoken(r) {
		hataYaz(w, http.StatusForbidden, "koken", "giriş yalnızca bu sitenin sayfasından başlatılabilir")
		return
	}
	ist, err := IstekUret(h.a.Koken, h.a.Alan, h.a.Ad, h.a.Istenenler, h.a.Zorunlu, h.a.Saat())
	if err != nil {
		icHata(w, "bicim", err)
		return
	}
	// Aynı tarayıcının açık başka bir girişi varsa çerez paylaşılır.
	cerez := tarayiciCerezi(r)
	if cerez == "" {
		cerez = rastgele(32)
	}
	if err := h.a.Depo.Kaydet(Kayit{Istek: ist, TarayiciOzeti: ozet(cerez), Durum: DurumBekliyor}); err != nil {
		icHata(w, "depo", err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cerezAdi, Value: cerez, Path: h.a.Onek, MaxAge: int(IstekOmru / time.Second),
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: strings.HasPrefix(h.a.Koken, "https://")})
	jsonYaz(w, http.StatusOK, map[string]any{"istek": ist, "kesif": h.kesif, "kesif_yolu": h.yol})
}

// ipSiniri, bu IP'nin son bir dakikadaki kod sorgularını sayar; sınır
// aşıldıysa false döner. IP, bağlantının adresidir (X-Forwarded-For'a
// güvenilmez: ters vekil arkasında bütün istemciler tek IP'den gelir ve
// sınır onların toplamına uygulanır).
func (h *Site) ipSiniri(r *http.Request) bool {
	ip := ipAnahtari(r.RemoteAddr)
	simdi := h.a.Saat()
	h.ipMu.Lock()
	defer h.ipMu.Unlock()
	// Dakikada bir, son dakikada sorgusu olmayan IP'ler silinir.
	if simdi.Sub(h.ipSil) >= time.Minute {
		for a, ts := range h.ipler {
			if len(ts) == 0 || simdi.Sub(ts[len(ts)-1]) >= time.Minute {
				delete(h.ipler, a)
			}
		}
		h.ipSil = simdi
	}
	var son []time.Time
	for _, t := range h.ipler[ip] {
		if simdi.Sub(t) < time.Minute {
			son = append(son, t)
		}
	}
	if len(son) >= ipDakikaSiniri {
		h.ipler[ip] = son
		return false
	}
	h.ipler[ip] = append(son, simdi)
	return true
}

// ipAnahtari, sayacın anahtarıdır: IPv4 adresinin kendisi, IPv6'da /64 ağı
// (bir bağlantı bütün bir /64'ü kullanabilir; adres değiştirerek sınır aşılmaz).
func ipAnahtari(uzak string) string {
	a, _, err := net.SplitHostPort(uzak)
	if err != nil {
		a = uzak
	}
	ip := net.ParseIP(a)
	if ip == nil {
		return a
	}
	if ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
	}
	return ip.String()
}

// acikMi, kaydın hâlâ belge bekleyip beklemediğidir.
func (h *Site) acikMi(k Kayit) bool {
	return k.Durum == DurumBekliyor && !h.a.Saat().After(k.Istek.Bitis)
}

func (h *Site) istekGetir(w http.ResponseWriter, r *http.Request) {
	if !h.ipSiniri(r) {
		hataYaz(w, http.StatusTooManyRequests, "sinir", "çok fazla kod denemesi; bir dakika sonra yeniden dene")
		return
	}
	kod, ok := KodNormalize(r.URL.Query().Get("kod"))
	if !ok {
		hataYaz(w, http.StatusNotFound, "bulunamadi", "kod geçersiz")
		return
	}
	k, ok := h.a.Depo.Kod(kod)
	if !ok || !h.acikMi(k) {
		hataYaz(w, http.StatusNotFound, "bulunamadi", "bu kodla açık bir giriş isteği yok")
		return
	}
	k.Denemeler++
	if err := h.a.Depo.Guncelle(k); err != nil {
		icHata(w, "depo", err)
		return
	}
	if k.Denemeler > kodDenemeSiniri {
		hataYaz(w, http.StatusTooManyRequests, "sinir", "bu kod çok kez denendi; sayfada girişi yeniden başlat")
		return
	}
	jsonYaz(w, http.StatusOK, map[string]any{"istek": k.Istek})
}

// belgeOku, gövdedeki {"belge": …}'yi ve ait olduğu kaydı bulur. Kayıt,
// isteğin kilidi alınarak okunur; çağıran işini bitirince birak'ı çağırır
// (ok false ise kilit alınmamıştır).
func (h *Site) belgeOku(w http.ResponseWriter, r *http.Request) (belge string, k Kayit, birak func(), ok bool) {
	var g struct {
		Belge string `json:"belge"`
	}
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil || g.Belge == "" {
		hataYaz(w, http.StatusBadRequest, "bicim", "gövde {\"belge\": \"…\"} olmalı")
		return "", Kayit{}, nil, false
	}
	y, err := Ayristir(g.Belge)
	if err != nil {
		dogrulamaHatasi(w, err)
		return "", Kayit{}, nil, false
	}
	birak = h.kilit(y.Istek)
	k, ok = h.a.Depo.ID(y.Istek)
	if !ok {
		birak()
		hataYaz(w, http.StatusBadRequest, "istek", ErrIstek.Error())
		return "", Kayit{}, nil, false
	}
	return g.Belge, k, birak, true
}

func cerezTutar(r *http.Request, k Kayit) bool {
	c := tarayiciCerezi(r)
	return c != "" && subtle.ConstantTimeCompare([]byte(ozet(c)), []byte(k.TarayiciOzeti)) == 1
}

// yanit, AND'ın yol 1'de gönderdiği belgeyi doğrular; giriş tarayıcının
// durum yoklamasında yapılır.
func (h *Site) yanit(w http.ResponseWriter, r *http.Request) {
	belge, k, birak, ok := h.belgeOku(w, r)
	if !ok {
		return
	}
	defer birak()
	if !h.acikMi(k) {
		hataYaz(w, http.StatusBadRequest, "istek", "bu istek artık açık değil")
		return
	}
	kul, err := Dogrula(belge, h.beklen, k.Istek, h.a.Saat())
	if err != nil {
		dogrulamaHatasi(w, err)
		return
	}
	k.Durum, k.Kullanici = DurumTamam, &kul
	if err := h.a.Depo.Guncelle(k); err != nil {
		icHata(w, "depo", err)
		return
	}
	jsonYaz(w, http.StatusOK, map[string]string{"durum": DurumTamam})
}

// girisYap, kullanıcıyı siteye verir ve isteği kapatır.
func (h *Site) girisYap(w http.ResponseWriter, r *http.Request, k Kayit, kul Kullanici) bool {
	k.Durum, k.Kullanici = DurumKullanildi, &kul
	if err := h.a.Depo.Guncelle(k); err != nil {
		icHata(w, "depo", err)
		return false
	}
	if h.a.GirisYapildi != nil {
		if err := h.a.GirisYapildi(w, r, kul); err != nil {
			hataYaz(w, http.StatusForbidden, "site", err.Error())
			return false
		}
	}
	if h.anahtar != nil {
		h.oturumAc(w, kul)
	}
	return true
}

func (h *Site) durum(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	defer h.kilit(id)()
	k, ok := h.a.Depo.ID(id)
	if !ok {
		hataYaz(w, http.StatusNotFound, "bulunamadi", "istek bulunamadı")
		return
	}
	if !cerezTutar(r, k) {
		hataYaz(w, http.StatusForbidden, "cerez", "bu giriş bu tarayıcıda başlatılmadı")
		return
	}
	switch {
	case k.Durum == DurumTamam && k.Kullanici != nil:
		if h.girisYap(w, r, k, *k.Kullanici) {
			jsonYaz(w, http.StatusOK, map[string]any{"durum": DurumTamam, "kullanici": k.Kullanici})
		}
	case h.acikMi(k):
		jsonYaz(w, http.StatusOK, map[string]string{"durum": DurumBekliyor})
	default:
		jsonYaz(w, http.StatusOK, map[string]string{"durum": "suresi_doldu"})
	}
}

// dogrula, yerel köprüden sayfaya dönen belgeyi doğrular ve giriş yapar.
func (h *Site) dogrula(w http.ResponseWriter, r *http.Request) {
	if h.yabanciKoken(r) {
		hataYaz(w, http.StatusForbidden, "koken", "giriş yalnızca bu sitenin sayfasından tamamlanabilir")
		return
	}
	belge, k, birak, ok := h.belgeOku(w, r)
	if !ok {
		return
	}
	defer birak()
	if !cerezTutar(r, k) {
		hataYaz(w, http.StatusForbidden, "cerez", "bu giriş bu tarayıcıda başlatılmadı")
		return
	}
	if k.Durum != DurumBekliyor {
		hataYaz(w, http.StatusBadRequest, "istek", "bu istek zaten kullanıldı")
		return
	}
	kul, err := Dogrula(belge, h.beklen, k.Istek, h.a.Saat())
	if err != nil {
		dogrulamaHatasi(w, err)
		return
	}
	if h.girisYap(w, r, k, kul) {
		jsonYaz(w, http.StatusOK, map[string]any{"kullanici": kul})
	}
}
