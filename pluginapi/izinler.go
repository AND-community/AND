package pluginapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"

	"github.com/lucian95511/and/dil"
)

// APIVersion, eklenti API'sinin sürümüdür. Bir eklentinin manifest'indeki
// min_api bundan büyükse AND onu başlatmaz: eklenti daha yeni bir AND ister.
//
//	1: ilk sürüm (bu sabit ve /api/v1/version yoktu)
//	2: izin modeli ve /api/v1/version
//	3: imza izni ve POST /api/v1/sign (bkz. imza.go)
//	4: bildirim izni ve /api/v1/notify, /api/v1/notifications* (bkz. bildirim.go)
//	5: izole KV (/api/v1/kv/*), uygulama P2P kanalı (/api/v1/p2p/*),
//	   alan adı izinli HTTPS vekili (/api/v1/net/fetch) ve arka plan zamanlayıcısı
//	6: kendi cihazlar (/api/v1/devices*): aynı kimliğin yerel ağdaki öbür
//	   cihazlarındaki aynı eklentiye ileti ve dosya (bkz. kendicihaz.go)
const APIVersion = 6

// Eklenti izinleri. Her uç nokta routeTable'da bunlardan birini taşır.
// IzinTemel herkese açık okumalardır (kimlik, eşler, forum ve site içeriği,
// genel sohbet, tema); her eklentide vardır ve onay istemez.
const (
	IzinTemel      = "temel"
	IzinDM         = "dm"
	IzinDosya      = "file"
	IzinSohbet     = "chat"
	IzinForum      = "forum"
	IzinSite       = "site"
	IzinModerasyon = "moderation"
	IzinTema       = "theme"
	IzinImza       = "sign"
	IzinBildirim   = "notify"
	IzinP2PKanal   = "p2p"
	IzinAg         = "network"
	IzinArkaPlan   = "background"
)

// IzinBilgisi, onay ekranında bir iznin kullanıcıya nasıl anlatılacağıdır.
// Baslik ve Aciklama Türkçe kaynak metinlerdir; ekranda dil.T ile çevrilir.
type IzinBilgisi struct {
	Ad       string
	Baslik   string
	Aciklama string
}

// IzinBilgileri, onay istenebilecek izinlerdir; sırası ekrandaki sıradır.
var IzinBilgileri = []IzinBilgisi{
	{IzinDM, dil.K("Özel mesajlar"), dil.K("Özel mesaj geçmişini okuyabilir ve senin adına özel mesaj gönderebilir.")},
	{IzinDosya, dil.K("Dosya aktarımı"), dil.K("Senin adına dosya gönderebilir, gelen dosya isteklerini görüp yanıtlayabilir.")},
	{IzinSohbet, dil.K("Genel sohbet"), dil.K("Genel sohbete senin adına mesaj yazabilir.")},
	{IzinForum, dil.K("Forum"), dil.K("Senin adına konu açabilir ve yanıt yazabilir.")},
	{IzinSite, dil.K("Kişisel site"), dil.K("Kişisel sitende sayfa yayınlayabilir ve silebilir.")},
	{IzinModerasyon, dil.K("Moderasyon"), dil.K("Kurucu ya da moderatörsen senin yetkinle konu silebilir, ban kaldırabilir, moderatör atayabilir.")},
	{IzinTema, dil.K("Tema"), dil.K("AND'ın renk temasını değiştirebilir.")},
	{IzinImza, dil.K("Kimliğinle imzalama"), dil.K("Kendi verilerini (ör. DeltaX kayıtları) senin kimliğinle imzalayabilir. Bu imzalar AND'ın kendi mesajlarının yerine geçemez.")},
	{IzinBildirim, dil.K("Bildirimler"), dil.K("AND'ın bildirim merkezine bildirim gönderebilir ve kendi bildirimlerini yönetebilir.")},
	{IzinP2PKanal, dil.K("Uygulama P2P kanalı"), dil.K("Yalnızca kendi uygulama alanında eşlerle şifreli P2P mesajları ve oda yayınları paylaşabilir.")},
	{IzinAg, dil.K("İnternet erişimi (HTTPS)"), dil.K("Yalnızca manifestinde listelenen alan adlarına güvenli HTTPS isteği gönderebilir.")},
	{IzinArkaPlan, dil.K("Arka plan zamanlayıcısı"), dil.K("Ekranı kapalıyken bile belirlenen aralıklarla kısa arka plan görevleri çalıştırabilir.")},
}

// IzinBul, adı verilen iznin bilgisini döndürür.
func IzinBul(ad string) (IzinBilgisi, bool) {
	for _, b := range IzinBilgileri {
		if b.Ad == ad {
			return b, true
		}
	}
	return IzinBilgisi{}, false
}

type eklentiKapsam struct {
	yayinci    string
	alanAdlari map[string]bool
}

// AlanAdiTemizle, manifest'teki bir alan adını (scheme/port/path/IP/joker
// olmadan yalnızca geçerli DNS ana bilgisayar adı) doğrular ve küçük harfe
// çevirir.
func AlanAdiTemizle(ham string) (string, bool) {
	h := strings.ToLower(strings.TrimSpace(ham))
	if h == "" || len(h) > 253 || strings.HasPrefix(h, ".") || strings.HasSuffix(h, ".") {
		return "", false
	}
	if strings.ContainsAny(h, "/\\:?#@* \t\r\n") || net.ParseIP(h) != nil || !strings.Contains(h, ".") {
		return "", false
	}
	etiketler := strings.Split(h, ".")
	for _, et := range etiketler {
		if len(et) == 0 || len(et) > 63 || et[0] == '-' || et[len(et)-1] == '-' {
			return "", false
		}
		for i := 0; i < len(et); i++ {
			c := et[i]
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
				return "", false
			}
		}
	}
	return h, true
}

// EklentiKapsamiAyarla, eklentinin izole P2P yayıncı alanını ve manifest'te
// beyan edilen izinli HTTPS alan adlarını kaydeder.
func (s *Server) EklentiKapsamiAyarla(eklenti, yayinci string, alanAdlari []string) {
	ad := strings.TrimSpace(eklenti)
	if s == nil || ad == "" {
		return
	}
	temizAlanlar := make(map[string]bool, len(alanAdlari))
	for _, ham := range alanAdlari {
		if t, ok := AlanAdiTemizle(ham); ok {
			temizAlanlar[t] = true
		}
	}
	s.kapsamMu.Lock()
	defer s.kapsamMu.Unlock()
	if s.kapsamlar == nil {
		s.kapsamlar = map[string]eklentiKapsam{}
	}
	s.kapsamlar[ad] = eklentiKapsam{
		yayinci:    strings.TrimSpace(yayinci),
		alanAdlari: temizAlanlar,
	}
}

func (s *Server) eklentiKapsami(eklenti string) eklentiKapsam {
	s.kapsamMu.RLock()
	defer s.kapsamMu.RUnlock()
	return s.kapsamlar[eklenti]
}

// EklentiKapsamiSil, kaldırılan bir eklentinin kapsam kaydını ve varsa
// açık uygulama P2P kanal aboneliklerini temizler.
func (s *Server) EklentiKapsamiSil(eklenti string) {
	ad := strings.TrimSpace(eklenti)
	if s == nil || ad == "" {
		return
	}
	s.kapsamMu.Lock()
	eski, varMi := s.kapsamlar[ad]
	if varMi {
		delete(s.kapsamlar, ad)
	}
	s.kapsamMu.Unlock()

	if kapatabilen, ok := s.p2p.(interface{ AlanKapat(string) }); ok {
		if varMi && eski.yayinci != "" {
			kapatabilen.AlanKapat(eski.yayinci + "/" + ad)
		}
		kapatabilen.AlanKapat("yerel/" + ad)
	}
}

// BilinenIzinler, istenen'deki tanınan izinleri tekrarsız ve IzinBilgileri
// sırasıyla döndürür. Tanınmayan adlar (yazım hatası ya da daha yeni bir
// AND'ın izni) atılır: hiçbir şeye yetki vermezler.
func BilinenIzinler(istenen []string) []string {
	var out []string
	for _, b := range IzinBilgileri {
		for _, ad := range istenen {
			if ad == b.Ad {
				out = append(out, b.Ad)
				break
			}
		}
	}
	return out
}

// yetki, bir API anahtarının neye erişebildiğidir.
type yetki struct {
	eklenti string // anahtarın verildiği eklenti; "" ise AND'ın kendisi ya da harici araç
	tam     bool   // her uç noktaya erişir
	izinler map[string]bool
	kimlik  [sha256.Size]byte // anahtarın özeti; anahtarsız erişimde sıfır
}

func (y yetki) izinli(izin string) bool {
	return y.tam || izin == IzinTemel || y.izinler[izin]
}

type yetkiAnahtari struct{}

// anahtarOzeti, anahtar haritasının anahtarıdır. Ham anahtar yerine özeti
// tutmak, haritadaki aramanın zamanlamasının anahtar hakkında bilgi
// sızdırmasını önler: saldırganın tahmini yalnızca kendi tahmininin
// özetiyle karşılaştırılır.
func anahtarOzeti(anahtar string) [sha256.Size]byte {
	return sha256.Sum256([]byte(anahtar))
}

func yeniAnahtar() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func (s *Server) yetkiKaydet(anahtar string, y yetki) {
	s.yetkiMu.Lock()
	defer s.yetkiMu.Unlock()
	if s.yetkiler == nil {
		s.yetkiler = map[[sha256.Size]byte]yetki{}
	}
	y.kimlik = anahtarOzeti(anahtar)
	s.yetkiler[y.kimlik] = y
}

func (s *Server) yetkiBul(anahtar string) (yetki, bool) {
	if anahtar == "" {
		return yetki{}, false
	}
	s.yetkiMu.RLock()
	defer s.yetkiMu.RUnlock()
	y, ok := s.yetkiler[anahtarOzeti(anahtar)]
	return y, ok
}

// EklentiAnahtari, adı verilen eklenti için yalnızca izinler'i (tanınanları)
// taşıyan yeni bir API anahtarı üretir. AND her eklenti başlatışında yeni bir
// anahtar alır ve eklenti kapanınca geriAl'ı çağırır; anahtar o andan sonra
// geçersizdir. geriAl birden çok kez çağrılabilir.
func (s *Server) EklentiAnahtari(eklenti string, izinler []string) (anahtar string, geriAl func(), err error) {
	anahtar, err = yeniAnahtar()
	if err != nil {
		return "", nil, fmt.Errorf("pluginapi: eklenti anahtarı üretilemedi: %w", err)
	}
	y := yetki{eklenti: eklenti, izinler: map[string]bool{}}
	for _, iz := range BilinenIzinler(izinler) {
		y.izinler[iz] = true
	}
	s.yetkiKaydet(anahtar, y)
	oz := anahtarOzeti(anahtar)
	var once sync.Once
	return anahtar, func() {
		once.Do(func() {
			s.yetkiMu.Lock()
			delete(s.yetkiler, oz)
			s.yetkiMu.Unlock()
			if s.file != nil {
				s.dosyaYoklama.bitir(oz, s.file.Unsubscribe)
				s.onayYoklama.bitir(oz, s.file.UnsubscribeConsent)
			}
		})
	}, nil
}

// tamYetkiyle, isteğe tam yetki ekler. Yalnızca erişimi işletim sisteminin
// zaten "bu kullanıcı" ile sınırladığı harici dinleyicide kullanılır (bkz.
// enableExternalAPI): oradaki güvenilir araç (VS Code eklentisi) AND'ın kendi
// arayüzüyle eşdeğer erişime sahiptir.
func tamYetkiyle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), yetkiAnahtari{}, yetki{tam: true})))
	})
}

// izinDenetle, bir uç noktanın izin denetimidir. İstekte yetki yoksa
// (kimlik doğrulamadan geçmemiş bir istek) erişim reddedilir; varsayılan
// kapalıdır. okumaSerbest ise GET istekleri izin istemez: aynı yolda
// herkese açık okuma ve izin isteyen yazma birlikte durur (forum/post,
// theme).
func izinDenetle(izin string, okumaSerbest bool, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		y, ok := r.Context().Value(yetkiAnahtari{}).(yetki)
		if !ok {
			writeForbidden(w, "yetkisiz erişim")
			return
		}
		if (okumaSerbest && r.Method == http.MethodGet) || y.izinli(izin) {
			h(w, r)
			return
		}
		mesaj := fmt.Sprintf("bu eklentinin %q izni yok", izin)
		if b, ok := IzinBul(izin); ok {
			mesaj = fmt.Sprintf("bu eklentinin %q izni yok (%s); AND'da izin verilmeden bu işlem yapılamaz", izin, b.Baslik)
		}
		writeForbidden(w, mesaj)
	}
}

func writeForbidden(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	json.NewEncoder(w).Encode(errResp{Error: msg}) //nolint:errcheck
}

// VersionInfo, GET /api/v1/version yanıtıdır.
type VersionInfo struct {
	API int `json:"api"`
}

func (s *Server) getVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, VersionInfo{API: APIVersion})
}

// APIVersion, bağlı AND'ın eklenti API sürümünü döndürür. Sürüm ucu olmayan
// eski bir AND için 1 döner.
func (c *Client) APIVersion() (int, error) {
	var v VersionInfo
	if err := c.get("/api/v1/version", &v); err != nil {
		if IsNotFound(err) {
			return 1, nil
		}
		return 0, err
	}
	return v.API, nil
}
