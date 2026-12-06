// Package webgiris, "AND ile Giriş"in AND tarafıdır: web sitelerinin
// kullanıcıyı AND kimliğiyle tanıması için yerel köprü (127.0.0.1), and://
// bağlantıları, kodla giriş, onay penceresine giden olaylar, imzalı giriş
// belgesinin üretilmesi ve kullanıcının Bağlı siteler kaydı.
//
// Protokol (sitelere yönelik tanım): giris/PROTOKOL.md. Belge üretimi ve
// doğrulaması giris paketindedir; bu paket kullanıcıya sorar ve taşır.
package webgiris

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
)

// Sınırlar.
const (
	kararSuresi      = 3 * time.Minute // onay penceresi en çok bu kadar açık kalır
	toplamBekleyen   = 3               // aynı anda en çok bu kadar onay penceresi
	siteDakikaSiniri = 10              // bir site (kayıtlı alan adı) dakikada en çok bu kadar istek
	govdeSiniri      = 16 << 10
)

// varsayilanPortlar, yerel köprünün sırayla denediği portlardır.
var varsayilanPortlar = []int{47391, 47392, 47393}

// Onay, kullanıcıya sorulacak bir giriş isteğidir (onay penceresi).
type Onay struct {
	ID          string      `json:"id"`
	Istek       giris.Istek `json:"istek"`
	Kanal       string      `json:"kanal"`       // giris.KanalYerel ya da giris.KanalBaglanti
	Ilk         bool        `json:"ilk"`         // bu sitede ilk giriş (hesap açma)
	Gelistirici bool        `json:"gelistirici"` // geliştirici kipinde (http://localhost)
	// OnceYerel: bağlantı kanalında, bu siteye daha önce tarayıcının
	// doğruladığı yerel köprüden girilmişti ama bu kez köken doğrulanamadı.
	// Taklit bir site gerçek sitenin isteğini bu yoldan onaylatmaya
	// çalışıyor olabilir: arayüz uyarır, onay için Secim.Adres gerekir.
	OnceYerel bool `json:"once_yerel"`
	sira      int
}

// Secim, kullanıcının onay penceresindeki kararıdır.
type Secim struct {
	Onay       bool `json:"onay"`
	Ad         bool `json:"ad"`
	AndKimligi bool `json:"and_kimligi"`
	Hatirla    bool `json:"hatirla"`
	// Adres: kullanıcı, tarayıcısının adres çubuğunda sitenin adını
	// gördüğünü işaretledi (Onay.OnceYerel ise onay için gerekli).
	Adres bool `json:"adres"`
}

// Olay, arayüzlere giden olaydır: yeni bir onay, kapanması gereken bir onay
// (sayfa kapandı, süre doldu) ya da kısa bir bildirim.
type Olay struct {
	Onay     *Onay
	Iptal    string
	Bildirim string
	Hata     bool
}

type bekleyen struct {
	onay  Onay
	koken string
	karar chan Secim
}

// Servis, AND ile Giriş'in çalışan hâlidir.
type Servis struct {
	dataDir string
	surum   string
	portlar []int
	saat    func() time.Time

	mu          sync.Mutex
	kimlik      *stdcrypto.Identity
	ayar        Ayarlar
	siteler     map[string]SiteKaydi
	bekleyenler map[string]*bekleyen
	sira        int
	siteSayac   map[string][]time.Time
	olaylar     chan Olay
	ctx         context.Context
	dinleyici   net.Listener
	sunucu      *http.Server
	port        int
	devir       string // devir anahtarı (giris_devir.anahtar)
	// kuyruk, kimlik kilitliyken gelen and:// bağlantılarıdır; kilit
	// açılınca işlenir.
	kuyruk []string
	// tlsAyar, ağ istemcisinin TLS ayarıdır (yalnızca testler değiştirir).
	tlsAyar *tls.Config
}

// Yeni, veri dizinindeki ayar ve kayıtlarla servisi kurar; Baslat çağrılana
// dek dinlemez. portlar verilmezse köprü 47391, 47392, 47393'ü dener
// (testler kendi boş portlarını verir).
func Yeni(dataDir, surum string, portlar ...int) (*Servis, error) {
	if len(portlar) == 0 {
		portlar = varsayilanPortlar
	}
	return &Servis{dataDir: dataDir, surum: surum, portlar: portlar, saat: time.Now,
		ayar: ayarOku(dataDir), siteler: sitelerOku(dataDir), bekleyenler: map[string]*bekleyen{},
		siteSayac: map[string][]time.Time{}, olaylar: make(chan Olay, 64)}, nil
}

// SaatAyarla, servisin saatini değiştirir: önizleme ve uçtan uca testler
// saati yanlış bir bilgisayarı böyle canlandırır. Baslat'tan önce çağrılmalı.
func (s *Servis) SaatAyarla(saat func() time.Time) {
	s.saat = saat
}

// KimlikAyarla, kimliğin kilidi açılınca çağrılır; o zamana dek istekler
// "kilitli" yanıtını alır.
func (s *Servis) KimlikAyarla(id *stdcrypto.Identity) {
	s.mu.Lock()
	s.kimlik = id
	kuyruk := s.kuyruk
	s.kuyruk = nil
	ctx := s.ctx
	s.mu.Unlock()
	if ctx == nil {
		ctx = context.Background()
	}
	for _, b := range kuyruk {
		go func(b string) { _ = s.BaglantiAc(ctx, b) }(b)
	}
}

// Baslat, ayar açıksa yerel köprüyü dinlemeye başlar; ctx bitince durur.
func (s *Servis) Baslat(ctx context.Context) error {
	s.mu.Lock()
	s.ctx = ctx
	acik := s.ayar.Acik
	s.mu.Unlock()
	go func() {
		<-ctx.Done()
		s.durdur()
	}()
	if !acik {
		return nil
	}
	return s.dinle()
}

// Olaylar, arayüzlerin dinlediği olay kanalıdır. Kanal doluysa olay
// düşebilir; arayüz yeniden bağlanınca Bekleyenler ile eşitlenir.
func (s *Servis) Olaylar() <-chan Olay { return s.olaylar }

func (s *Servis) olay(o Olay) {
	select {
	case s.olaylar <- o:
	default:
	}
}

// Bekleyenler, kullanıcının kararını bekleyen onaylardır (geliş sırasıyla).
func (s *Servis) Bekleyenler() []Onay {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Onay, 0, len(s.bekleyenler))
	for _, b := range s.bekleyenler {
		out = append(out, b.onay)
	}
	slices.SortFunc(out, func(a, b Onay) int { return a.sira - b.sira })
	return out
}

var errOnayYok = errors.New("bu onay artık açık değil")

// ErrAdresDogrulanmadi: Onay.OnceYerel olan bir onay, Secim.Adres
// işaretlenmeden onaylanmak istendi; onay açık kalır.
var ErrAdresDogrulanmadi = errors.New("adres çubuğu doğrulanmadı")

// Karar, kullanıcının bir onaydaki kararını iletir.
func (s *Servis) Karar(id string, sec Secim) error {
	s.mu.Lock()
	b, ok := s.bekleyenler[id]
	if ok && sec.Onay && b.onay.OnceYerel && !sec.Adres {
		s.mu.Unlock()
		return ErrAdresDogrulanmadi
	}
	if ok {
		delete(s.bekleyenler, id)
	}
	s.mu.Unlock()
	if !ok {
		return errOnayYok
	}
	b.karar <- sec
	return nil
}

// Ayarlar, geçerli ayarlardır.
func (s *Servis) Ayarlar() Ayarlar {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ayar
}

// AyarlarKaydet, ayarları kaydeder; köprü açılıp kapanır.
func (s *Servis) AyarlarKaydet(a Ayarlar) error {
	if err := ayarYaz(s.dataDir, a); err != nil {
		return err
	}
	s.mu.Lock()
	eski := s.ayar
	s.ayar = a
	baslamis := s.ctx != nil
	s.mu.Unlock()
	switch {
	case baslamis && a.Acik && !eski.Acik:
		return s.dinle()
	case !a.Acik && eski.Acik:
		s.durdur()
	}
	return nil
}

// Siteler, AND ile giriş yapılmış siteler (son girişe göre).
func (s *Servis) Siteler() []SiteKaydi {
	s.mu.Lock()
	defer s.mu.Unlock()
	return siteListesi(s.siteler)
}

// Unut, bir sitenin yerel kaydını ve hatırlanmasını siler (sitedeki hesaba
// dokunmaz).
func (s *Servis) Unut(alan string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.siteler, alan)
	return sitelerYaz(s.dataDir, s.siteler)
}

// Port, yerel köprünün dinlediği porttur (dinlemiyorsa 0).
func (s *Servis) Port() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.port
}

func rastgeleKimlik() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// belgeUret, kimlikle giriş belgesini imzalar ve siteyi kaydeder.
func (s *Servis) belgeUret(ist giris.Istek, kanal string, sec Secim) (string, error) {
	s.mu.Lock()
	id := s.kimlik
	s.mu.Unlock()
	if id == nil {
		return "", errors.New("kimlik kilitli")
	}
	pub := id.PrivateKey().Public().(ed25519.PublicKey)
	belge, err := giris.BelgeUret(id.PrivateKey(), giris.PeerID(pub), id.Name(), ist, kanal,
		giris.Paylasim{Ad: sec.Ad, AndKimligi: sec.AndKimligi}, s.saat())
	if err != nil {
		return "", err
	}
	s.siteKaydet(ist, kanal, sec)
	return belge, nil
}

func (s *Servis) siteKaydet(ist giris.Istek, kanal string, sec Secim) {
	s.mu.Lock()
	defer s.mu.Unlock()
	simdi := s.saat().UTC()
	k, ok := s.siteler[ist.Alan]
	if !ok {
		k = SiteKaydi{Alan: ist.Alan, Ilk: simdi}
	}
	k.Koken, k.Ad, k.Son, k.Hatirla = ist.Koken, ist.Ad, simdi, sec.Hatirla
	k.Yerel = k.Yerel || kanal == giris.KanalYerel
	k.Istenenler = append([]string{}, ist.Istenenler...)
	k.Paylasilanlar = []string{}
	if sec.Ad && slices.Contains(ist.Istenenler, giris.IstenenAd) {
		k.Paylasilanlar = append(k.Paylasilanlar, giris.IstenenAd)
	}
	if sec.AndKimligi && slices.Contains(ist.Istenenler, giris.IstenenAndKimligi) {
		k.Paylasilanlar = append(k.Paylasilanlar, giris.IstenenAndKimligi)
	}
	s.siteler[ist.Alan] = k
	_ = sitelerYaz(s.dataDir, s.siteler)
}

// hatirlananSecim, hatırlanan bir sitenin bu istek için sormadan
// kullanılacak seçimidir; yoksa ok=false.
func (s *Servis) hatirlananSecim(ist giris.Istek) (Secim, bool) {
	k, ok := s.siteler[ist.Alan]
	if !ok || !k.Hatirla || k.Koken != ist.Koken {
		return Secim{}, false
	}
	for _, i := range ist.Istenenler {
		if !slices.Contains(k.Istenenler, i) {
			return Secim{}, false
		}
	}
	return Secim{Onay: true, Hatirla: true, Ad: slices.Contains(k.Paylasilanlar, giris.IstenenAd),
		AndKimligi: slices.Contains(k.Paylasilanlar, giris.IstenenAndKimligi)}, true
}

func girisBildirimi(alan string) string {
	return dil.F("%s sitesine AND ile giriş yapıldı", alan)
}
