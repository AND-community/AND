// Package esle, "Bilgisayardan bağla"nın yerel ağ protokolüdür
// (and-esle-v1): hesabı olan bir cihaz (sunucu; ör. bilgisayar) kısa süreli
// bir oturum açar, aynı ağdaki yeni cihaz (istemci; ör. telefon) onu UDP
// yayınıyla bulur ya da adresini elle girer, iki ekranda aynı 6 haneli kod
// görünür, kullanıcı hesabı veren cihazda onaylar ve şifreli kanaldan kimlik
// dosyası (identity.dat — hâlâ hesabın şifresiyle şifreli) yeni cihaza geçer.
//
// Oturum kuralları: aynı anda tek bekleyen istek; oturum en çok Sure kadar
// açık kalır; en çok azamiBaglanti el sıkışma kabul edilir; bir ret ya da
// başarılı bir aktarım oturumu kapatır.
package esle

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	// Protokol, el sıkışmadaki ve keşifteki protokol adıdır.
	Protokol = "and-esle-v1"

	// KesifPortu, bağlama oturumu açıkken sunucunun dinlediği UDP portudur
	// (yerel keşfin 41739'undan ayrı).
	KesifPortu = 41740

	// VarsayilanSure, bir bağlama oturumunun açık kalabileceği süredir.
	VarsayilanSure = 5 * time.Minute

	azamiBaglanti = 3
	elSuresi      = 10 * time.Second

	hataMesgul = "mesgul"
	hataSinir  = "sinir"
	hataKapali = "kapali"
)

var (
	ErrReddedildi = errors.New("esle: istek reddedildi")
	ErrMesgul     = errors.New("esle: başka bir istek onay bekliyor")
	ErrSinir      = errors.New("esle: bu oturumda deneme sınırı doldu")
	ErrKapali     = errors.New("esle: bağlama oturumu kapalı")
	ErrIstekYok   = errors.New("esle: böyle bekleyen bir istek yok")
	ErrProtokol   = errors.New("esle: protokol hatası")
)

// Paket, onaydan sonra yeni cihaza giden hesap bilgisidir.
type Paket struct {
	Kimlik     []byte `json:"kimlik"`      // identity.dat baytları (şifreli)
	Ad         string `json:"ad"`          // görünen ad (dosyada yoksa da)
	KisaKimlik string `json:"kisa_kimlik"` // karşılaştırma için kısa Peer ID
	Gonderen   string `json:"gonderen"`    // hesabı veren cihazın adı
}

// Istek, onay bekleyen bir bağlantı isteğidir.
type Istek struct {
	ID       string
	CihazAdi string
	Kod      string
}

// Olay, sunucunun arayüze bildirdiği bir gelişmedir; her olayda alanlardan
// yalnızca biri doludur.
type Olay struct {
	Istek *Istek // yeni istek: kodlar karşılaştırılıp onaylanmalı
	Iptal string // bekleyen ya da onaylanan istek bağlantı kopunca düştü (ID)
	Tamam string // hesap aktarıldı ve yeni cihaz kaydetti (cihaz adı)
	Hata  string // paket hazırlanamadı
	Bitti bool   // oturum kapandı; ardından kanal kapanır
}

// SunucuAyar, bir bağlama oturumunun seçenekleridir.
type SunucuAyar struct {
	CihazAdi string                // keşifte ve yeni cihazda görünen ad
	Paket    func() (Paket, error) // onaydan sonra çağrılır
	Dinle    string                // dinlenecek adres; boşsa tüm arayüzler
	UDPPort  int                   // 0: KesifPortu, <0: keşif kapalı
	Sure     time.Duration         // 0: VarsayilanSure
}

type bekleyen struct {
	id    string
	karar chan bool
}

// Sunucu, açık bir bağlama oturumudur.
type Sunucu struct {
	ayar    SunucuAyar
	ln      net.Listener
	udp     net.PacketConn
	olaylar chan Olay
	ctx     context.Context
	iptal   context.CancelFunc
	zaman   *time.Timer

	mu           sync.Mutex
	sayi         int
	aktif        bool
	bekleyen     *bekleyen
	kapandi      bool
	kanalKapandi bool
	baglantilar  map[net.Conn]struct{}
}

// Baslat, bir bağlama oturumu açar.
func Baslat(ctx context.Context, ayar SunucuAyar) (*Sunucu, error) {
	if ayar.Paket == nil {
		return nil, errors.New("esle: Paket işlevi yok")
	}
	if ayar.Sure <= 0 {
		ayar.Sure = VarsayilanSure
	}
	ln, err := net.Listen("tcp4", net.JoinHostPort(ayar.Dinle, "0"))
	if err != nil {
		return nil, err
	}
	s := &Sunucu{ayar: ayar, ln: ln, olaylar: make(chan Olay, 64), baglantilar: map[net.Conn]struct{}{}}
	s.ctx, s.iptal = context.WithCancel(ctx)
	if ayar.UDPPort >= 0 {
		port := ayar.UDPPort
		if port == 0 {
			port = KesifPortu
		}
		// Keşif portu tutulamazsa (ör. başka bir AND açık) elle adres yine
		// çalışır; oturum açılır.
		if u, err := net.ListenPacket("udp4", net.JoinHostPort(ayar.Dinle, strconv.Itoa(port))); err != nil {
			log.Printf("esle: keşif portu %d açılamadı: %v", port, err)
		} else {
			s.udp = u
			go s.kesifDinle()
		}
	}
	// Süre çok kısaysa zamanlayıcı atamadan önce çalışabilir: alan kilitle
	// yazılır ve Kapat'ta kilitle okunur.
	s.mu.Lock()
	s.zaman = time.AfterFunc(ayar.Sure, s.Kapat)
	s.mu.Unlock()
	context.AfterFunc(s.ctx, s.Kapat)
	go s.kabulEt()
	return s, nil
}

// Port, oturumun TCP portudur.
func (s *Sunucu) Port() int { return s.ln.Addr().(*net.TCPAddr).Port }

// Adresler, yeni cihazda elle girilebilecek "ip:port" adresleridir (yerel
// ağdaki IPv4 adresleri; Android'de arayüzler okunamadığı için boş olabilir).
func (s *Sunucu) Adresler() []string {
	var out []string
	for _, ip := range yerelIPler() {
		out = append(out, net.JoinHostPort(ip.String(), strconv.Itoa(s.Port())))
	}
	return out
}

// Olaylar, oturumun olay kanalıdır; Bitti olayından sonra kapanır.
func (s *Sunucu) Olaylar() <-chan Olay { return s.olaylar }

// Karar, bekleyen bir isteği onaylar ya da reddeder.
func (s *Sunucu) Karar(id string, onay bool) error {
	s.mu.Lock()
	b := s.bekleyen
	if b == nil || b.id != id {
		s.mu.Unlock()
		return ErrIstekYok
	}
	s.bekleyen = nil
	s.mu.Unlock()
	b.karar <- onay
	return nil
}

// Kapat, oturumu kapatır: dinleme ve bağlantılar kapanır, Bitti olayı
// gönderilir. Birden çok kez çağrılabilir.
func (s *Sunucu) Kapat() {
	s.mu.Lock()
	if s.kapandi {
		s.mu.Unlock()
		return
	}
	s.kapandi = true
	for c := range s.baglantilar {
		_ = c.Close()
	}
	zaman := s.zaman
	s.mu.Unlock()
	if zaman != nil {
		zaman.Stop()
	}
	s.iptal()
	_ = s.ln.Close()
	if s.udp != nil {
		_ = s.udp.Close()
	}
	s.gonder(Olay{Bitti: true})
	s.mu.Lock()
	s.kanalKapandi = true
	close(s.olaylar)
	s.mu.Unlock()
}

func (s *Sunucu) gonder(o Olay) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.kanalKapandi {
		return
	}
	select {
	case s.olaylar <- o:
	default:
		log.Printf("esle: olay kuyruğu dolu, olay düştü")
	}
}

func (s *Sunucu) kabulEt() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		if s.kapandi {
			s.mu.Unlock()
			_ = c.Close()
			return
		}
		s.baglantilar[c] = struct{}{}
		s.mu.Unlock()
		go func() {
			defer func() {
				s.mu.Lock()
				delete(s.baglantilar, c)
				s.mu.Unlock()
				_ = c.Close()
			}()
			s.karsila(c)
		}()
	}
}

// yerAyir, yeni bir el sıkışmaya yer olup olmadığıdır; yoksa karşıya
// gönderilecek hata kodu döner.
func (s *Sunucu) yerAyir() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.kapandi:
		return hataKapali
	case s.aktif:
		return hataMesgul
	case s.sayi >= azamiBaglanti:
		return hataSinir
	}
	s.sayi++
	s.aktif = true
	return ""
}

func (s *Sunucu) yerBirak(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.aktif = false
	if s.bekleyen != nil && s.bekleyen.id == id {
		s.bekleyen = nil
	}
}

type adMesaji struct {
	Ad string `json:"ad"`
}

type sunucuMesaji struct {
	Tur   string `json:"tur"` // paket | red | hata
	Paket *Paket `json:"paket,omitempty"`
	Metin string `json:"metin,omitempty"`
}

type istemciMesaji struct {
	Tur string `json:"tur"` // tamam
}

func (s *Sunucu) karsila(c net.Conn) {
	_ = c.SetDeadline(time.Now().Add(elSuresi))
	ilk, err := merhabaOku(c)
	if err != nil {
		return
	}
	if h := s.yerAyir(); h != "" {
		_ = merhabaYaz(c, merhaba{P: Protokol, Hata: h})
		return
	}
	id := hex.EncodeToString(rastgele(8))
	birak := sync.OnceFunc(func() { s.yerBirak(id) })
	defer birak()

	k, kod, err := sunucuEl(c, ilk)
	if err != nil {
		return
	}
	var ad adMesaji
	if k.oku(&ad) != nil {
		return
	}
	cihaz := temizAd(ad.Ad)
	_ = c.SetDeadline(time.Time{})

	karar := make(chan bool, 1)
	s.mu.Lock()
	s.bekleyen = &bekleyen{id: id, karar: karar}
	s.mu.Unlock()
	s.gonder(Olay{Istek: &Istek{ID: id, CihazAdi: cihaz, Kod: kod}})

	// Sonraki çerçeve ("tamam") ya da bağlantının kopması.
	var son istemciMesaji
	okundu := make(chan error, 1)
	go func() { okundu <- k.oku(&son) }()

	select {
	case onay := <-karar:
		if !onay {
			_ = k.yaz(sunucuMesaji{Tur: "red"})
			s.Kapat()
			return
		}
	case <-okundu:
		birak()
		s.gonder(Olay{Iptal: id})
		return
	case <-s.ctx.Done():
		return
	}

	p, err := s.ayar.Paket()
	if err != nil {
		_ = k.yaz(sunucuMesaji{Tur: "hata", Metin: err.Error()})
		birak()
		s.gonder(Olay{Hata: err.Error()})
		return
	}
	if err := k.yaz(sunucuMesaji{Tur: "paket", Paket: &p}); err != nil {
		birak()
		s.gonder(Olay{Iptal: id})
		return
	}
	select {
	case err := <-okundu:
		if err == nil && son.Tur == "tamam" {
			s.gonder(Olay{Tamam: cihaz})
			s.Kapat()
			return
		}
		birak()
		s.gonder(Olay{Iptal: id})
	case <-s.ctx.Done():
	}
}

// gosterilebilir, karşıdan gelen bir metni denetim karakterlerinden (ör.
// terminal kaçış dizileri) arındırır ve en çok azami karaktere kısaltır.
func gosterilebilir(s string, azami int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if r := []rune(s); len(r) > azami {
		s = string(r[:azami])
	}
	return s
}

// temizAd, karşıdan gelen cihaz adını gösterilebilir kılar.
func temizAd(ad string) string {
	ad = gosterilebilir(ad, 40)
	if ad == "" {
		ad = "?"
	}
	return ad
}

// KodGoster, 6 haneli kodun okunaklı biçimidir ("042 917").
func KodGoster(kod string) string {
	if len(kod) != 6 {
		return kod
	}
	return kod[:3] + " " + kod[3:]
}

// Baglanti, yeni cihaz tarafındaki bir bağlama denemesidir.
type Baglanti struct {
	Kod string // hesabı veren cihazdakiyle karşılaştırılacak kod
	c   net.Conn
	k   *kanal
}

// Baglan, adresteki oturuma bağlanır ve el sıkışır; dönen Kod iki ekranda
// karşılaştırılır.
func Baglan(ctx context.Context, adres, cihazAdi string) (*Baglanti, error) {
	d := net.Dialer{Timeout: elSuresi}
	c, err := d.DialContext(ctx, "tcp4", adres)
	if err != nil {
		return nil, err
	}
	_ = c.SetDeadline(time.Now().Add(elSuresi))
	k, kod, err := istemciEl(c)
	if err == nil {
		err = k.yaz(adMesaji{Ad: cihazAdi})
	}
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	_ = c.SetDeadline(time.Time{})
	return &Baglanti{Kod: kod, c: c, k: k}, nil
}

// UzakHata, hesabı veren cihazın paketi hazırlayamadığıdır.
type UzakHata struct{ Metin string }

func (h *UzakHata) Error() string { return h.Metin }

// Bekle, hesabı veren cihazdaki kararı bekler: onaylanırsa paketi, reddedilirse
// ErrReddedildi döndürür.
func (b *Baglanti) Bekle(ctx context.Context) (Paket, error) {
	dur := context.AfterFunc(ctx, func() { _ = b.c.SetReadDeadline(time.Unix(1, 0)) })
	defer dur()
	var m sunucuMesaji
	if err := b.k.oku(&m); err != nil {
		if ctx.Err() != nil {
			return Paket{}, ctx.Err()
		}
		return Paket{}, fmt.Errorf("esle: bağlantı koptu: %w", err)
	}
	switch m.Tur {
	case "paket":
		if m.Paket != nil {
			return paketTemizle(*m.Paket), nil
		}
	case "red":
		return Paket{}, ErrReddedildi
	case "hata":
		return Paket{}, &UzakHata{Metin: gosterilebilir(m.Metin, 200)}
	}
	return Paket{}, fmt.Errorf("%w: beklenmeyen mesaj", ErrProtokol)
}

// paketTemizle, karşı cihazdan gelen paketin metinlerini arındırır: ad,
// kısa kimlik ve cihaz adı ekranda gösterilir ve bağlı cihazlar listesine
// yazılır (terminal arayüzünde de).
func paketTemizle(p Paket) Paket {
	p.Ad, p.KisaKimlik, p.Gonderen = gosterilebilir(p.Ad, 64), gosterilebilir(p.KisaKimlik, 40), temizAd(p.Gonderen)
	return p
}

// Tamam, paketin kaydedildiğini hesabı veren cihaza bildirir.
func (b *Baglanti) Tamam() error {
	_ = b.c.SetWriteDeadline(time.Now().Add(elSuresi))
	return b.k.yaz(istemciMesaji{Tur: "tamam"})
}

// Kapat, bağlantıyı kapatır.
func (b *Baglanti) Kapat() { _ = b.c.Close() }

// yerelIPler, bu cihazın yerel ağdaki IPv4 adresleridir.
func yerelIPler() []net.IP {
	if runtime.GOOS == "android" {
		return nil
	}
	var out []net.IP
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				if v4 := n.IP.To4(); v4 != nil && !v4.IsLinkLocalUnicast() {
					out = append(out, v4)
				}
			}
		}
	}
	return out
}
