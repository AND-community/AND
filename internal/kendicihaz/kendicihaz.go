// Package kendicihaz, and-cihaz-v1'dir: aynı kimliğin yerel ağdaki öbür
// cihazlarıyla kimliği karşılıklı kanıtlanan, uçtan uca şifreli kanal.
// Eklentilerin kendi cihazlar API'sinin (pluginapi/kendicihaz.go) arka
// ucudur.
//
// AND'da Peer ID kimlik anahtarından türer: aynı hesabın bilgisayarı ve
// telefonu ağda aynı eştir ve libp2p kendine bağlanmaz. Bu paket o cihazları
// libp2p'nin dışında, yerel ağda konuşturur.
//
// Bağlantı başına tek iş yapılır (istek → yanıt → kapan):
//
//  1. esle kanalı (X25519, taahhüt, HKDF-SHA256, yön başına AES-256-GCM,
//     sayaç nonce) "and-cihaz-v1" adıyla kurulur; bkz. esle/disa.go.
//  2. İstemci, kanalın bağlam değerini kimlik anahtarıyla imzalar:
//     "and-cihaz-v1 istemci " ‖ bag. Sunucu anahtarın kendi kimliği
//     olduğunu ve imzayı denetler.
//  3. Sunucu aynısını "sunucu" rolüyle yapar; istemci denetler ve ancak o
//     zaman isteğini gönderir. Roller ayrı olduğundan (iki uç aynı anahtarı
//     taşır) bir imza öbürünün yerine geçmez; bağlam her kanala özgü
//     olduğundan imza başka bir kanala taşınamaz.
//  4. İstek: tanis (yalnızca tanışma), ileti (≤ 48 KiB) ya da dosya
//     (≤ 1 GiB, parçalı, SHA-256 denetimli).
//
// Keşif internal/network/yerel.go'nun ilanındaki "kc" portuyla olur. İlan
// şifresiz ve sahtelenebilir; cihaz listesine yalnızca kimliğini kanıtlayan
// uç girer.
package kendicihaz

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/pluginapi"
)

// Protokol, el sıkışmanın, anahtar türetmenin ve kimlik imzalarının
// protokol adıdır.
const Protokol = "and-cihaz-v1"

const (
	azamiBaglanti    = 4                // aynı anda karşılanan gelen bağlantı
	elSuresi         = 10 * time.Second // el sıkışma ve istek okuma süresi
	parcaSuresi      = 30 * time.Second // dosyada bir parçanın en uzun beklemesi
	azamiIleti       = 48 << 10
	azamiDosya       = pluginapi.KendiCihazAzamiDosya
	varsayilanGelen  = 2 << 30  // gelen kutusundaki dosyaların toplam sınırı
	kutuBoyu         = 500      // ad alanı başına tutulan kayıt
	azamiAlan        = 64       // gelen kutusu açılabilecek ad alanı
	varsayilanBellek = 32 << 20 // kutulardaki ileti yüklerinin toplam sınırı
	azamiCihaz       = 32       // hatırlanan kendi cihaz
	parcaBoyu        = 60 << 10
	cevrimiciSure    = 75 * time.Second // son kanıttan bu yana çevrimiçi sayılma
	dogrulamaAraligi = 30 * time.Second // bir adrese yeniden doğrulama aralığı
)

var (
	// ErrKanit: karşı taraf aynı kimliği kanıtlayamadı.
	ErrKanit = errors.New("kendi cihaz: karşı taraf aynı kimliği kanıtlayamadı")
	// ErrBaskaCihaz: hedef adreste beklenen değil başka bir kendi cihaz var.
	ErrBaskaCihaz = errors.New("kendi cihaz: adreste başka bir cihaz yanıt verdi")

	reCihazID = regexp.MustCompile(`^[0-9a-f]{32}$`)
	rePlatf   = regexp.MustCompile(`^[a-z0-9]{1,16}$`)
	reKanal   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

// Cihaz, bir kurulumun el sıkışmada bildirdiği bilgidir. ID kalıcıdır
// (bkz. KaliciKimlik); Port, cihazın and-cihaz-v1 dinleme portudur.
type Cihaz struct {
	ID       string `json:"id"`
	Ad       string `json:"ad"`
	Platform string `json:"platform,omitempty"`
	Port     int    `json:"port,omitempty"`
}

// kanit, istemcinin kimlik kanıtıdır.
type kanit struct {
	Anahtar []byte `json:"anahtar"`
	Imza    []byte `json:"imza"`
	Cihaz   Cihaz  `json:"cihaz"`
}

// kanitYaniti, sunucunun kanıtıdır (ya da reddi).
type kanitYaniti struct {
	Imza  []byte `json:"imza,omitempty"`
	Cihaz Cihaz  `json:"cihaz"`
	Hata  string `json:"hata,omitempty"`
}

// istek, kanıtlardan sonra istemcinin tek isteğidir. ileti'de ardından
// yükü taşıyan bir ham çerçeve, dosya'da sunucu "hazır" dedikten sonra
// toplamı Boyut olan ham çerçeveler gelir.
type istek struct {
	Tur   string `json:"tur"` // tanis | ileti | dosya
	Alan  string `json:"alan,omitempty"`
	Kanal string `json:"kanal,omitempty"`
	Boyut int64  `json:"boyut,omitempty"`
	Ad    string `json:"ad,omitempty"`
	Ozet  []byte `json:"ozet,omitempty"` // dosyanın SHA-256'sı
}

// yanit, sunucunun isteğe yanıtıdır.
type yanit struct {
	Tamam bool   `json:"tamam,omitempty"`
	Hata  string `json:"hata,omitempty"` // dolu | gecersiz | bozuk
}

const (
	hataDolu     = "dolu"
	hataGecersiz = "gecersiz"
	hataBozuk    = "bozuk"
	hataKanit    = "kanit"
)

func uzakHata(h string) error {
	switch h {
	case hataDolu:
		return errors.New("kendi cihaz: karşı cihazda yer yok")
	case hataBozuk:
		return errors.New("kendi cihaz: dosya karşıya bozuk ulaştı")
	case hataKanit:
		return ErrKanit
	default:
		return errors.New("kendi cihaz: karşı cihaz isteği reddetti")
	}
}

func imzaMetni(rol string, bag []byte) []byte {
	return append([]byte(Protokol+" "+rol+" "), bag...)
}

// Ayar, servisin ayarlarıdır.
type Ayar struct {
	Anahtar ed25519.PrivateKey // bu cihazda açık kimliğin anahtarı
	Cihaz   Cihaz              // ID (KaliciKimlik), Ad, Platform; Port'u servis koyar
	Dizin   string             // gelen/ ve giden/ dosyalarının kökü (AND veri klasöründe)
	Dinle   string             // dinlenecek IPv4 adresi; boşsa tüm arayüzler
}

type kayit struct {
	bilgi Cihaz
	adres string // ip:port
	son   time.Time
}

// kutuKaydi, kutudaki bir ileti ya da dosyadır; yük çekilirken JSON
// alanlarına çevrilir (bellekte tek kopya).
type kutuKaydi struct {
	m    pluginapi.OwnDeviceMessage
	yuk  []byte
	sira uint64 // tüm kutular boyunca geliş sırası (en eskiyi bulmak için)
}

type kutu struct {
	kayitlar []kutuKaydi
	sonSeq   uint64
}

// Servis, and-cihaz-v1 sunucusu ve istemcisidir.
type Servis struct {
	ayar   Ayar
	pub    ed25519.PublicKey
	ln     net.Listener
	yer    chan struct{}
	gelen  string
	giden  string
	ctx    context.Context
	iptal  context.CancelFunc
	simdi  func() time.Time
	sinirG int64 // gelen kutusundaki dosyaların toplam sınırı
	sinirB int   // kutulardaki ileti yüklerinin toplam sınırı

	mu          sync.Mutex
	kapandi     bool
	baglantilar map[net.Conn]struct{}
	cihazlar    map[string]*kayit
	denemeler   map[string]time.Time
	kutular     map[string]*kutu
	rezerve     int64  // alınmakta olan dosyalar için ayrılan yer
	bellek      int    // kutulardaki ileti yüklerinin toplamı
	sira        uint64 // son kutu kaydının geliş sırası
}

// KaliciKimlik, dosyadaki kalıcı cihaz kimliğini okur; yoksa ya da bozuksa
// yenisini üretip yazar (0600).
func KaliciKimlik(dosya string) (string, error) {
	if b, err := os.ReadFile(dosya); err == nil {
		if id := strings.TrimSpace(string(b)); reCihazID.MatchString(id) {
			return id, nil
		}
	}
	var r [16]byte
	if _, err := rand.Read(r[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(r[:])
	if err := os.MkdirAll(filepath.Dir(dosya), 0o700); err != nil {
		return "", err
	}
	gecici := dosya + ".yeni"
	if err := os.WriteFile(gecici, []byte(id+"\n"), 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(gecici, dosya); err != nil {
		_ = os.Remove(gecici)
		return "", err
	}
	return id, nil
}

// Baslat, servisi açar: rastgele bir TCP portunu dinler ve önceki
// çalışmadan kalan gelen/giden dosyalarını siler.
func Baslat(ayar Ayar) (*Servis, error) {
	if len(ayar.Anahtar) != ed25519.PrivateKeySize {
		return nil, errors.New("kendi cihaz: geçersiz kimlik anahtarı")
	}
	if !reCihazID.MatchString(ayar.Cihaz.ID) || ayar.Dizin == "" {
		return nil, errors.New("kendi cihaz: cihaz kimliği ve klasör gerekli")
	}
	ayar.Cihaz.Ad = adTemizle(ayar.Cihaz.Ad)
	if !rePlatf.MatchString(ayar.Cihaz.Platform) {
		ayar.Cihaz.Platform = ""
	}
	s := &Servis{
		ayar:        ayar,
		pub:         ayar.Anahtar.Public().(ed25519.PublicKey),
		yer:         make(chan struct{}, azamiBaglanti),
		gelen:       filepath.Join(ayar.Dizin, "gelen"),
		giden:       filepath.Join(ayar.Dizin, "giden"),
		simdi:       time.Now,
		sinirG:      varsayilanGelen,
		sinirB:      varsayilanBellek,
		baglantilar: map[net.Conn]struct{}{},
		cihazlar:    map[string]*kayit{},
		denemeler:   map[string]time.Time{},
		kutular:     map[string]*kutu{},
	}
	for _, d := range []string{s.gelen, s.giden} {
		if err := os.RemoveAll(d); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	ln, err := net.Listen("tcp4", net.JoinHostPort(ayar.Dinle, "0"))
	if err != nil {
		return nil, err
	}
	s.ln = ln
	s.ayar.Cihaz.Port = ln.Addr().(*net.TCPAddr).Port
	s.ctx, s.iptal = context.WithCancel(context.Background())
	go s.kabulEt()
	return s, nil
}

// Port, servisin TCP portudur (yerel keşif ilanındaki "kc").
func (s *Servis) Port() int { return s.ayar.Cihaz.Port }

// Kapat, dinlemeyi, açık bağlantıları ve arka plan doğrulamalarını kapatır;
// birden çok kez çağrılabilir.
func (s *Servis) Kapat() {
	s.mu.Lock()
	if s.kapandi {
		s.mu.Unlock()
		return
	}
	s.kapandi = true
	for c := range s.baglantilar {
		_ = c.Close()
	}
	s.mu.Unlock()
	s.iptal()
	_ = s.ln.Close()
}

// adTemizle, cihaz adını görüntülenebilir ve kısa tutar.
func adTemizle(ad string) string {
	ad = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, ad))
	if r := []rune(ad); len(r) > 40 {
		ad = string(r[:40])
	}
	if ad == "" {
		return "AND"
	}
	return ad
}

// gecerliCihaz, karşı tarafın bildirdiği cihaz bilgisini denetler ve
// temizler.
func (s *Servis) gecerliCihaz(c Cihaz) (Cihaz, bool) {
	if !reCihazID.MatchString(c.ID) || c.ID == s.ayar.Cihaz.ID || c.Port < 0 || c.Port > 65535 {
		return c, false
	}
	c.Ad = adTemizle(c.Ad)
	if !rePlatf.MatchString(c.Platform) {
		c.Platform = ""
	}
	return c, true
}

func gecerliAlan(alan string) bool {
	if alan == "" || len(alan) > 200 || !utf8.ValidString(alan) {
		return false
	}
	return !strings.ContainsFunc(alan, unicode.IsControl)
}

// dosyaAdiTemizle, gelen dosya adını yalnızca bilgi olarak tutulacak hâle
// getirir; ad hiçbir zaman yol olarak kullanılmaz.
func dosyaAdiTemizle(ad string) string {
	ad = path.Base(strings.ReplaceAll(ad, "\\", "/"))
	ad = adTemizle(ad)
	if ad == "." || ad == "/" {
		return ""
	}
	return ad
}

// kaydet, kimliğini kanıtlamış bir cihazı (adresi biliniyorsa onunla)
// kaydeder.
func (s *Servis) kaydet(bilgi Cihaz, adres string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.cihazlar[bilgi.ID]
	if k == nil {
		if len(s.cihazlar) >= azamiCihaz {
			var eskiID string
			var eski time.Time
			for id, x := range s.cihazlar {
				if eskiID == "" || x.son.Before(eski) {
					eskiID, eski = id, x.son
				}
			}
			delete(s.cihazlar, eskiID)
		}
		k = &kayit{}
		s.cihazlar[bilgi.ID] = k
	}
	k.bilgi = bilgi
	if adres != "" {
		k.adres = adres
	}
	k.son = s.simdi()
}

// ─── Sunucu ─────────────────────────────────────────────────────────────────

func (s *Servis) kabulEt() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		select {
		case s.yer <- struct{}{}:
		default:
			_ = c.Close() // aynı anda çok bağlantı: yenisi kapatılır
			continue
		}
		s.mu.Lock()
		if s.kapandi {
			s.mu.Unlock()
			_ = c.Close()
			<-s.yer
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
				<-s.yer
			}()
			s.karsila(c)
		}()
	}
}

func (s *Servis) benim() Cihaz { return s.ayar.Cihaz }

func (s *Servis) karsila(c net.Conn) {
	_ = c.SetDeadline(time.Now().Add(elSuresi))
	k, err := esle.KanalKabul(c, Protokol)
	if err != nil {
		return
	}
	var kn kanit
	if k.Oku(&kn) != nil {
		return
	}
	bilgi, iyi := s.gecerliCihaz(kn.Cihaz)
	if !iyi || !bytes.Equal(kn.Anahtar, s.pub) || !ed25519.Verify(s.pub, imzaMetni("istemci", k.Bag()), kn.Imza) {
		_ = k.Yaz(kanitYaniti{Hata: hataKanit})
		return
	}
	if k.Yaz(kanitYaniti{Imza: ed25519.Sign(s.ayar.Anahtar, imzaMetni("sunucu", k.Bag())), Cihaz: s.benim()}) != nil {
		return
	}
	adres := ""
	if ta, ok := c.RemoteAddr().(*net.TCPAddr); ok && bilgi.Port > 0 {
		adres = net.JoinHostPort(ta.IP.String(), strconv.Itoa(bilgi.Port))
	}
	s.kaydet(bilgi, adres)

	var ist istek
	if k.Oku(&ist) != nil {
		return
	}
	switch ist.Tur {
	case "tanis":
		_ = k.Yaz(yanit{Tamam: true})
	case "ileti":
		s.iletiAl(k, bilgi, ist)
	case "dosya":
		s.dosyaAl(c, k, bilgi, ist)
	default:
		_ = k.Yaz(yanit{Hata: hataGecersiz})
	}
}

func (s *Servis) iletiAl(k *esle.Kanal, bilgi Cihaz, ist istek) {
	if !gecerliAlan(ist.Alan) || !reKanal.MatchString(ist.Kanal) || ist.Boyut <= 0 || ist.Boyut > azamiIleti {
		_ = k.Yaz(yanit{Hata: hataGecersiz})
		return
	}
	yuk, err := k.OkuHam()
	if err != nil {
		return
	}
	if int64(len(yuk)) != ist.Boyut {
		_ = k.Yaz(yanit{Hata: hataGecersiz})
		return
	}
	m := pluginapi.OwnDeviceMessage{Device: bilgi.ID, DeviceName: bilgi.Ad, Channel: ist.Kanal, At: s.simdi().UTC()}
	if !s.kutuyaEkle(ist.Alan, m, yuk) {
		_ = k.Yaz(yanit{Hata: hataDolu})
		return
	}
	_ = k.Yaz(yanit{Tamam: true})
}

// gelenBoyutu, gelen kutusu klasöründeki dosyaların toplamıdır. Eklentinin
// taşıdığı ya da sildiği dosyalar sayılmaz.
func (s *Servis) gelenBoyutu() int64 {
	girdiler, err := os.ReadDir(s.gelen)
	if err != nil {
		return 0
	}
	var top int64
	for _, g := range girdiler {
		if bilgi, err := g.Info(); err == nil && bilgi.Mode().IsRegular() {
			top += bilgi.Size()
		}
	}
	return top
}

func (s *Servis) yerAyir(n int64) bool {
	dolu := s.gelenBoyutu()
	s.mu.Lock()
	defer s.mu.Unlock()
	if dolu+s.rezerve+n > s.sinirG {
		return false
	}
	s.rezerve += n
	return true
}

func (s *Servis) yerBirak(n int64) {
	s.mu.Lock()
	s.rezerve -= n
	s.mu.Unlock()
}

func (s *Servis) dosyaAl(c net.Conn, k *esle.Kanal, bilgi Cihaz, ist istek) {
	if !gecerliAlan(ist.Alan) || !reKanal.MatchString(ist.Kanal) || ist.Boyut <= 0 || ist.Boyut > azamiDosya || len(ist.Ozet) != sha256.Size {
		_ = k.Yaz(yanit{Hata: hataGecersiz})
		return
	}
	if !s.yerAyir(ist.Boyut) {
		_ = k.Yaz(yanit{Hata: hataDolu})
		return
	}
	defer s.yerBirak(ist.Boyut)
	f, err := os.CreateTemp(s.gelen, "gelen-*")
	if err != nil {
		_ = k.Yaz(yanit{Hata: hataDolu})
		return
	}
	yol := f.Name()
	tamam := false
	defer func() {
		_ = f.Close()
		if !tamam {
			_ = os.Remove(yol)
		}
	}()
	if k.Yaz(yanit{Tamam: true}) != nil {
		return
	}
	h := sha256.New()
	for kalan := ist.Boyut; kalan > 0; {
		_ = c.SetDeadline(time.Now().Add(parcaSuresi))
		parca, err := k.OkuHam()
		if err != nil {
			return
		}
		if len(parca) == 0 || int64(len(parca)) > kalan {
			_ = k.Yaz(yanit{Hata: hataGecersiz})
			return
		}
		if _, err := f.Write(parca); err != nil {
			_ = k.Yaz(yanit{Hata: hataDolu})
			return
		}
		h.Write(parca)
		kalan -= int64(len(parca))
	}
	if !bytes.Equal(h.Sum(nil), ist.Ozet) {
		_ = k.Yaz(yanit{Hata: hataBozuk})
		return
	}
	if err := f.Close(); err != nil {
		_ = k.Yaz(yanit{Hata: hataDolu})
		return
	}
	m := pluginapi.OwnDeviceMessage{
		Device: bilgi.ID, DeviceName: bilgi.Ad, Channel: ist.Kanal,
		File: yol, FileName: dosyaAdiTemizle(ist.Ad), Size: ist.Boyut, At: s.simdi().UTC(),
	}
	if !s.kutuyaEkle(ist.Alan, m, nil) {
		_ = k.Yaz(yanit{Hata: hataDolu})
		return
	}
	tamam = true
	_ = k.Yaz(yanit{Tamam: true})
}

// kutuyaEkle, kaydı (ve iletinin yükünü) ad alanının kutusuna koyar. Kutu
// kutuBoyu'nu aşarsa en eskisi düşer; tüm kutulardaki yükler sinirB'yi
// aşarsa, hangi kutuda olursa olsun en eski kayıtlar düşer (dosyaları
// silinir). Yeni bir ad alanı için yer yoksa false döner.
func (s *Servis) kutuyaEkle(alan string, m pluginapi.OwnDeviceMessage, yuk []byte) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	kt := s.kutular[alan]
	if kt == nil {
		if len(s.kutular) >= azamiAlan {
			return false
		}
		kt = &kutu{}
		s.kutular[alan] = kt
	}
	kt.sonSeq++
	m.Seq = kt.sonSeq
	s.sira++
	kt.kayitlar = append(kt.kayitlar, kutuKaydi{m: m, yuk: yuk, sira: s.sira})
	s.bellek += len(yuk)
	if len(kt.kayitlar) > kutuBoyu {
		s.basiDusurLocked(kt)
	}
	for s.bellek > s.sinirB {
		var enEski *kutu
		for _, k := range s.kutular {
			if len(k.kayitlar) > 0 && (enEski == nil || k.kayitlar[0].sira < enEski.kayitlar[0].sira) {
				enEski = k
			}
		}
		if enEski == nil {
			break
		}
		s.basiDusurLocked(enEski)
	}
	return true
}

// basiDusurLocked, kutunun en eski kaydını düşürür; s.mu tutulurken çağrılır.
func (s *Servis) basiDusurLocked(kt *kutu) {
	dusen := kt.kayitlar[0]
	kt.kayitlar = slices.Delete(kt.kayitlar, 0, 1)
	s.bellek -= len(dusen.yuk)
	if dusen.m.File != "" {
		_ = os.Remove(dusen.m.File)
	}
}

// PollOwnDevice, ad alanına since'ten sonra gelen kayıtları ve yeni imleci
// döner.
func (s *Servis) PollOwnDevice(alan string, since uint64) ([]pluginapi.OwnDeviceMessage, uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	kt := s.kutular[alan]
	if kt == nil {
		return nil, since
	}
	var out []pluginapi.OwnDeviceMessage
	for _, k := range kt.kayitlar {
		if k.m.Seq > since {
			m := k.m
			if k.yuk != nil {
				m.Payload, m.PayloadB64 = string(k.yuk), base64.StdEncoding.EncodeToString(k.yuk)
			}
			out = append(out, m)
		}
	}
	return out, kt.sonSeq
}

// ─── Keşif ve cihaz listesi ─────────────────────────────────────────────────

// Goruldu, yerel keşifte aynı kimliğin bir ilanı "kc" portuyla
// görüldüğünde çağrılır (adres: ip:port). Adres son doğrulama aralığında
// kanıtlanmamışsa arka planda tanışma bağlantısı açılır; ilan tek başına
// hiçbir cihazı listeye sokmaz.
func (s *Servis) Goruldu(adres string) {
	host, port, err := net.SplitHostPort(adres)
	if err != nil || net.ParseIP(host).To4() == nil {
		return
	}
	if p, err := strconv.Atoi(port); err != nil || p <= 0 || p > 65535 {
		return
	}
	simdi := s.simdi()
	s.mu.Lock()
	if s.kapandi {
		s.mu.Unlock()
		return
	}
	for _, k := range s.cihazlar {
		if k.adres == adres && simdi.Sub(k.son) < dogrulamaAraligi {
			s.mu.Unlock()
			return
		}
	}
	if son, ok := s.denemeler[adres]; ok && simdi.Sub(son) < dogrulamaAraligi {
		s.mu.Unlock()
		return
	}
	if len(s.denemeler) >= 256 {
		for a, t := range s.denemeler {
			if simdi.Sub(t) > 5*time.Minute {
				delete(s.denemeler, a)
			}
		}
		if len(s.denemeler) >= 256 {
			s.mu.Unlock()
			return
		}
	}
	s.denemeler[adres] = simdi
	s.mu.Unlock()
	go func() {
		if err := s.tanis(s.ctx, adres); err != nil && !errors.Is(err, context.Canceled) && s.ctx.Err() == nil {
			log.Printf("kendi cihaz: %s doğrulanamadı: %v", adres, err)
		}
	}()
}

// tanis, adresteki cihaza bağlanıp kimliği karşılıklı kanıtlar (ve onu
// kaydeder).
func (s *Servis) tanis(ctx context.Context, adres string) error {
	c, k, _, err := s.baglan(ctx, adres)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := k.Yaz(istek{Tur: "tanis"}); err != nil {
		return err
	}
	var y yanit
	if err := k.Oku(&y); err != nil {
		return err
	}
	if !y.Tamam {
		return uzakHata(y.Hata)
	}
	return nil
}

// OwnDevices, bu cihazı ve kimliğini kanıtlamış öbür cihazları (ada göre
// sıralı) döner.
func (s *Servis) OwnDevices() (pluginapi.OwnDevice, []pluginapi.OwnDevice) {
	ben := s.benim()
	self := pluginapi.OwnDevice{ID: ben.ID, Name: ben.Ad, Platform: ben.Platform, Online: true}
	simdi := s.simdi()
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]pluginapi.OwnDevice, 0, len(s.cihazlar))
	for _, k := range s.cihazlar {
		out = append(out, pluginapi.OwnDevice{
			ID: k.bilgi.ID, Name: k.bilgi.Ad, Platform: k.bilgi.Platform,
			Online: k.adres != "" && simdi.Sub(k.son) < cevrimiciSure, LastSeen: k.son.UTC(),
		})
	}
	slices.SortFunc(out, func(a, b pluginapi.OwnDevice) int {
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return self, out
}

// hedefler, gönderimin gideceği çevrimiçi cihazlardır (cihaz boşsa hepsi).
func (s *Servis) hedefler(cihaz string) ([]kayit, error) {
	simdi := s.simdi()
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []kayit
	for id, k := range s.cihazlar {
		if (cihaz == "" || id == cihaz) && k.adres != "" && simdi.Sub(k.son) < cevrimiciSure {
			out = append(out, *k)
		}
	}
	if len(out) == 0 {
		return nil, pluginapi.ErrKendiCihazYok
	}
	return out, nil
}

// ─── İstemci ────────────────────────────────────────────────────────────────

// baglan, adrese bağlanır, kanalı kurar ve kimliği karşılıklı kanıtlar. Karşı
// taraf kanıtlayamazsa hiçbir istek gönderilmeden ErrKanit döner.
func (s *Servis) baglan(ctx context.Context, adres string) (net.Conn, *esle.Kanal, Cihaz, error) {
	d := net.Dialer{Timeout: elSuresi}
	c, err := d.DialContext(ctx, "tcp4", adres)
	if err != nil {
		return nil, nil, Cihaz{}, err
	}
	basarili := false
	dur := context.AfterFunc(ctx, func() { _ = c.SetDeadline(time.Unix(1, 0)) })
	defer func() {
		if !basarili {
			dur()
			_ = c.Close()
		}
	}()
	_ = c.SetDeadline(time.Now().Add(elSuresi))
	k, err := esle.KanalAc(c, Protokol)
	if err != nil {
		return nil, nil, Cihaz{}, err
	}
	if err := k.Yaz(kanit{Anahtar: s.pub, Imza: ed25519.Sign(s.ayar.Anahtar, imzaMetni("istemci", k.Bag())), Cihaz: s.benim()}); err != nil {
		return nil, nil, Cihaz{}, err
	}
	var y kanitYaniti
	if err := k.Oku(&y); err != nil {
		return nil, nil, Cihaz{}, err
	}
	bilgi, iyi := s.gecerliCihaz(y.Cihaz)
	if y.Hata != "" || !iyi || !ed25519.Verify(s.pub, imzaMetni("sunucu", k.Bag()), y.Imza) {
		return nil, nil, Cihaz{}, ErrKanit
	}
	s.kaydet(bilgi, adres)
	basarili = true
	return &kesilebilir{Conn: c, dur: dur}, k, bilgi, nil
}

// kesilebilir, bağlamın iptaline bağlı bağlantıyı kapanınca bağlamdan
// ayırır.
type kesilebilir struct {
	net.Conn
	dur func() bool
}

func (k *kesilebilir) Close() error {
	k.dur()
	return k.Conn.Close()
}

// hedefeBaglan, hedef cihaza bağlanır ve yanıt verenin o cihaz olduğunu
// denetler.
func (s *Servis) hedefeBaglan(ctx context.Context, h kayit) (net.Conn, *esle.Kanal, error) {
	c, k, bilgi, err := s.baglan(ctx, h.adres)
	if err != nil {
		return nil, nil, err
	}
	if bilgi.ID != h.bilgi.ID {
		_ = c.Close()
		return nil, nil, ErrBaskaCihaz
	}
	return c, k, nil
}

func hedefHatasi(h kayit, err error) error {
	return fmt.Errorf("%s: %w", h.bilgi.Ad, err)
}

// SendOwnDevice, iletiyi kendi cihaz(lar)daki aynı ad alanına gönderir;
// her hedef iletiyi kutusuna aldığında döner. Hedeflerden biri bile
// alamazsa hata döner.
func (s *Servis) SendOwnDevice(ctx context.Context, alan, cihaz, kanal string, yuk []byte) error {
	if !gecerliAlan(alan) || !reKanal.MatchString(kanal) || len(yuk) == 0 || len(yuk) > azamiIleti {
		return errors.New("kendi cihaz: geçersiz ad alanı, kanal ya da yük")
	}
	hedefler, err := s.hedefler(cihaz)
	if err != nil {
		return err
	}
	hatalar := make([]error, len(hedefler))
	var wg sync.WaitGroup
	for i, h := range hedefler {
		wg.Go(func() {
			if err := s.iletiGonder(ctx, h, alan, kanal, yuk); err != nil {
				hatalar[i] = hedefHatasi(h, err)
			}
		})
	}
	wg.Wait()
	return errors.Join(hatalar...)
}

func (s *Servis) iletiGonder(ctx context.Context, h kayit, alan, kanal string, yuk []byte) error {
	c, k, err := s.hedefeBaglan(ctx, h)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := k.Yaz(istek{Tur: "ileti", Alan: alan, Kanal: kanal, Boyut: int64(len(yuk))}); err != nil {
		return err
	}
	if err := k.YazHam(yuk); err != nil {
		return err
	}
	var y yanit
	if err := k.Oku(&y); err != nil {
		return err
	}
	if !y.Tamam {
		return uzakHata(y.Hata)
	}
	return nil
}

// SendOwnDeviceFile, r'deki boyut baytlık dosyayı kendi cihaz(lar)daki aynı
// ad alanına gönderir. İçerik önce giden/ altına yazılır (özeti
// başlıkta gider), sonra her hedefe sırayla aktarılır.
func (s *Servis) SendOwnDeviceFile(ctx context.Context, alan, cihaz, kanal, ad string, r io.Reader, boyut int64) error {
	if !gecerliAlan(alan) || !reKanal.MatchString(kanal) || boyut <= 0 || boyut > azamiDosya {
		return errors.New("kendi cihaz: geçersiz ad alanı, kanal ya da dosya boyutu")
	}
	hedefler, err := s.hedefler(cihaz)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(s.giden, "giden-*")
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
		_ = os.Remove(f.Name())
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, boyut+1))
	if err != nil {
		return err
	}
	if n != boyut {
		return fmt.Errorf("kendi cihaz: dosya %d bayt bildirildi, %d bayt geldi", boyut, n)
	}
	ozet := h.Sum(nil)
	ad = dosyaAdiTemizle(ad)
	var hatalar []error
	for _, hd := range hedefler {
		if err := s.dosyaGonder(ctx, hd, f, istek{Tur: "dosya", Alan: alan, Kanal: kanal, Boyut: boyut, Ad: ad, Ozet: ozet}); err != nil {
			hatalar = append(hatalar, hedefHatasi(hd, err))
		}
	}
	return errors.Join(hatalar...)
}

func (s *Servis) dosyaGonder(ctx context.Context, h kayit, f *os.File, ist istek) error {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	c, k, err := s.hedefeBaglan(ctx, h)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := k.Yaz(ist); err != nil {
		return err
	}
	var y yanit
	if err := k.Oku(&y); err != nil {
		return err
	}
	if !y.Tamam {
		return uzakHata(y.Hata)
	}
	buf := make([]byte, parcaBoyu)
	for kalan := ist.Boyut; kalan > 0; {
		n, err := io.ReadFull(f, buf[:min(int64(len(buf)), kalan)])
		if err != nil {
			return err
		}
		_ = c.SetDeadline(time.Now().Add(parcaSuresi))
		if err := k.YazHam(buf[:n]); err != nil {
			return err
		}
		kalan -= int64(n)
	}
	_ = c.SetDeadline(time.Now().Add(parcaSuresi))
	y = yanit{}
	if err := k.Oku(&y); err != nil {
		return err
	}
	if !y.Tamam {
		return uzakHata(y.Hata)
	}
	return nil
}

// VeriKlasorundeBaslat, AND veri klasörü dir için servisi açar: kalıcı
// cihaz kimliği dir/cihaz_kimligi dosyasında, gelen ve giden dosyalar
// dir/kendi-cihaz altında durur. ad, öbür cihazlarda görünen cihaz adıdır.
func VeriKlasorundeBaslat(anahtar ed25519.PrivateKey, dir, ad string) (*Servis, error) {
	id, err := KaliciKimlik(filepath.Join(dir, "cihaz_kimligi"))
	if err != nil {
		return nil, err
	}
	return Baslat(Ayar{Anahtar: anahtar, Cihaz: Cihaz{ID: id, Ad: ad, Platform: runtime.GOOS}, Dizin: filepath.Join(dir, "kendi-cihaz")})
}
