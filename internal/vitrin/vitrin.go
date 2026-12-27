// Package vitrin, merkeziyetsiz ve sunucusuz topluluk uygulama vitrinini
// yönetir. Geliştiriciler .and eklentilerinin HTTPS indirme bağlantısı,
// SHA-256 özeti ve Ed25519 imzalı üstverilerini GossipSub üzerinden yayınlar;
// eşler yeni katılan düğümlerle kayıtları doğrudan senkronize eder ve yerel
// SQLite veritabanında kalıcı tutar.
package vitrin

import (
	"cmp"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	lpnetwork "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"

	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/guvenli"
	"github.com/lucian95511/and/internal/hizsiniri"
	"github.com/lucian95511/and/internal/moderation"
	inetwork "github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/storage"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/protokol"
)

const (
	imzaAyirici      = "and-vitrin-v1\x00"
	maxKayit         = 2000
	maxYayinciKayit  = 30
	maxYeniSaat      = 100
	minYayinAraligi  = 5 * time.Second
	saatSapmasi      = 2 * time.Minute
	senkronSinir     = 500
	enFazlaAkisBayt  = 2 << 20
	enFazlaURLBayt   = 512
	enFazlaEtiket    = 64
	enFazlaAciklama  = 400
	enFazlaSurum     = 32
	enFazlaYazar     = 64
	enFazlaIzinSayi  = 24
	enFazlaKategori  = 64
	senkronZamanAsim = 10 * time.Second
	sonGormeTutma    = time.Hour
)

// Kayit, vitrinde yayımlanan tek bir .and uygulamasının imzalı üstverisidir.
type Kayit struct {
	Ad          string    `json:"ad"`
	Etiket      string    `json:"etiket"`
	Aciklama    string    `json:"aciklama"`
	Surum       string    `json:"surum"`
	Yazar       string    `json:"yazar,omitempty"`
	Kategori    string    `json:"kategori,omitempty"`
	Izinler     []string  `json:"izinler,omitempty"`
	WebUI       bool      `json:"web_ui,omitempty"`
	IndirmeURL  string    `json:"indirme_url"`
	SHA256      string    `json:"sha256"`
	Yayinci     string    `json:"yayinci"`
	Guncellendi time.Time `json:"guncellendi"`
	Kaldirildi  bool      `json:"kaldirildi,omitempty"`
	Imza        string    `json:"imza"`
}

// Anahtar, yayıncı + eklenti adı çiftinin benzersiz anahtarıdır.
func (k Kayit) Anahtar() string {
	return k.Yayinci + "/" + k.Ad
}

// Girdi, yerel kullanıcının vitrine yeni bir uygulama yayınlarken verdiği alanlardır.
type Girdi struct {
	Ad         string
	Etiket     string
	Aciklama   string
	Surum      string
	Yazar      string
	Kategori   string
	Izinler    []string
	WebUI      bool
	IndirmeURL string
	SHA256     string
}

func metinKes(s string, maxRune int) string {
	s = strings.TrimSpace(pluginui.Safe(s))
	if r := []rune(s); len(r) > maxRune {
		return strings.TrimSpace(string(r[:maxRune]))
	}
	return s
}

func gecerliSHA256(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) != 64 {
		return "", false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return "", false
		}
	}
	return s, true
}

var denemeYerelURLIzinli atomic.Bool

// DenemeYerelURLIzinli, yalnızca birim testlerinde 127.0.0.1/özel portlu HTTPS
// vitrin test sunucularına geçici izin vermek için kullanılır.
func DenemeYerelURLIzinli() func() {
	onceki := denemeYerelURLIzinli.Swap(true)
	return func() { denemeYerelURLIzinli.Store(onceki) }
}

func vitrinURLGecerli(ham string) (string, error) {
	ham = strings.TrimSpace(ham)
	if len(ham) > enFazlaURLBayt {
		return "", errors.New(dil.T("indirme adresi çok uzun"))
	}
	u, err := url.Parse(ham)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" || u.User != nil {
		return "", errors.New(dil.T("vitrin paketi için geçerli bir https:// adresi gerekir"))
	}
	if denemeYerelURLIzinli.Load() {
		return u.String(), nil
	}
	h := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if h == "" || h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") {
		return "", errors.New(dil.T("vitrin paketi için geçerli bir https:// adresi gerekir"))
	}
	if ip := net.ParseIP(h); ip != nil && pluginapi.OzelIPMi(ip) {
		return "", errors.New(dil.T("vitrin paketi için geçerli bir https:// adresi gerekir"))
	}
	if p := u.Port(); p != "" && p != "443" {
		return "", errors.New(dil.T("vitrin paketi için geçerli bir https:// adresi gerekir"))
	}
	return u.String(), nil
}

func alaniYaz(buf *[]byte, s string) {
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(s)))
	*buf = append(*buf, lenBuf[:]...)
	*buf = append(*buf, s...)
}

func vitrinImzaVerisi(k Kayit) []byte {
	var b []byte
	b = append(b, imzaAyirici...)
	alaniYaz(&b, k.Yayinci)
	alaniYaz(&b, k.Ad)
	alaniYaz(&b, k.Etiket)
	alaniYaz(&b, k.Aciklama)
	alaniYaz(&b, k.Surum)
	alaniYaz(&b, k.Yazar)
	alaniYaz(&b, k.Kategori)
	alaniYaz(&b, strings.Join(k.Izinler, ","))
	if k.WebUI {
		b = append(b, 1)
	} else {
		b = append(b, 0)
	}
	alaniYaz(&b, k.IndirmeURL)
	alaniYaz(&b, k.SHA256)
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(k.Guncellendi.UTC().UnixNano()))
	b = append(b, ts[:]...)
	if k.Kaldirildi {
		b = append(b, 1)
	} else {
		b = append(b, 0)
	}
	return b
}

func (k *Kayit) temelHazirla(filtrele bool) error {
	k.Ad = strings.TrimSpace(pluginui.Safe(k.Ad))
	if !pluginmgr.GecerliAd(k.Ad) {
		return errors.New(dil.T("geçersiz eklenti adı"))
	}
	k.Yayinci = strings.ToLower(strings.TrimSpace(k.Yayinci))
	k.Etiket = metinKes(k.Etiket, enFazlaEtiket)
	k.Aciklama = metinKes(k.Aciklama, enFazlaAciklama)
	k.Surum = metinKes(k.Surum, enFazlaSurum)
	k.Yazar = metinKes(k.Yazar, enFazlaYazar)
	k.Kategori = strings.TrimSpace(pluginui.Safe(k.Kategori))
	if len(k.Izinler) > enFazlaIzinSayi {
		k.Izinler = k.Izinler[:enFazlaIzinSayi]
	}
	if filtrele {
		if k.Kategori != "" {
			kat, _ := pluginapi.EklentiKategorisiBul(k.Kategori)
			k.Kategori = kat.Ad
		}
		k.Izinler = pluginapi.BilinenIzinler(k.Izinler)
	} else {
		temizIzin := make([]string, 0, len(k.Izinler))
		for _, iz := range k.Izinler {
			if s := metinKes(iz, 32); s != "" {
				temizIzin = append(temizIzin, s)
			}
		}
		k.Izinler = temizIzin
	}
	k.IndirmeURL = strings.TrimSpace(k.IndirmeURL)
	k.SHA256 = strings.ToLower(strings.TrimSpace(k.SHA256))
	// Kaldırma kaydında adres ve özet kullanılmaz ama kayıtla birlikte
	// saklanıp yayılır: onların da boyu sınırlıdır.
	if len(k.Kategori) > enFazlaKategori || len(k.IndirmeURL) > enFazlaURLBayt || len(k.SHA256) > sha256.Size*2 {
		return errors.New("vitrin: çok uzun alan")
	}
	if k.Kaldirildi {
		return nil
	}
	if k.Etiket == "" || k.Surum == "" {
		return errors.New(dil.T("eklenti etiketi ve sürümü zorunludur"))
	}
	temizURL, err := vitrinURLGecerli(k.IndirmeURL)
	if err != nil {
		return err
	}
	k.IndirmeURL = temizURL
	ozet, ok := gecerliSHA256(k.SHA256)
	if !ok {
		return errors.New(dil.T("SHA-256 özeti 64 onaltılık karakter olmalı"))
	}
	k.SHA256 = ozet
	return nil
}

// Dogrula, k kaydının alanlarını temizler ve Ed25519 imzasını doğrular.
// Bilinmeyen (daha yeni bir sürümün) izin ve kategorileri kayıtta kalır: imza
// onları da kapsar, ayıklanmış bir kayıt öbür eşlerde ve yeniden başlatınca
// doğrulanamazdı. Kullanıcıya gösterilirken ayıklanırlar (bkz. gosterilecek).
func Dogrula(k *Kayit, simdi time.Time) error {
	if k == nil {
		return errors.New("vitrin: boş kayıt")
	}
	pub, err := hex.DecodeString(strings.ToLower(strings.TrimSpace(k.Yayinci)))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("vitrin: geçersiz yayıncı anahtarı")
	}
	if k.Guncellendi.IsZero() || k.Guncellendi.After(simdi.Add(saatSapmasi)) {
		return errors.New("vitrin: geçersiz zaman damgası")
	}
	k.Guncellendi = k.Guncellendi.UTC()
	if err := k.temelHazirla(false); err != nil {
		return err
	}

	sig, err := hex.DecodeString(strings.TrimSpace(k.Imza))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return errors.New("vitrin: geçersiz imza biçimi")
	}
	if !ed25519.Verify(pub, vitrinImzaVerisi(*k), sig) {
		return errors.New("vitrin: imza doğrulanamadı")
	}
	return nil
}

// gosterilecek, kaydın bu sürümün tanımadığı izin ve kategorilerden
// arındırılmış bir kopyasıdır.
func (k Kayit) gosterilecek() Kayit {
	if k.Kategori != "" {
		kat, _ := pluginapi.EklentiKategorisiBul(k.Kategori)
		k.Kategori = kat.Ad
	}
	k.Izinler = pluginapi.BilinenIzinler(k.Izinler)
	return k
}

// Magaza, merkeziyetsiz uygulama vitrini kayıtlarını tutar, yayınlar ve eşitler.
type Magaza struct {
	mu           sync.RWMutex
	kayitlar     map[string]*Kayit
	sonGorme     map[string]time.Time
	yayinciSon   map[string]time.Time
	yeniSaatleri []time.Time
	id           *stdcrypto.Identity
	topic        *inetwork.Topic
	host         host.Host
	db           *storage.DB
	mod          *moderation.Moderator
	degisti      chan struct{}
	senkronSem   chan struct{}

	esitlemeSinir *hizsiniri.Kova // eşitleme isteklerinin eş başına sınırı
}

// Yeni, db içindeki kayıtları yükleyerek bir Vitrin mağazası oluşturur ve
// varsa libp2p host üzerine eşitleme işleyicisini kaydeder.
func Yeni(id *stdcrypto.Identity, topic *inetwork.Topic, h host.Host, db *storage.DB, mod *moderation.Moderator) (*Magaza, error) {
	m := &Magaza{
		kayitlar:   map[string]*Kayit{},
		sonGorme:   map[string]time.Time{},
		yayinciSon: map[string]time.Time{},
		id:         id,
		topic:      topic,
		host:       h,
		db:         db,
		mod:        mod,
		degisti:    make(chan struct{}, 1),
		senkronSem: make(chan struct{}, 4),

		esitlemeSinir: hizsiniri.EsitlemeSiniri(),
	}
	if db != nil {
		raws, err := db.AllVitrin()
		if err != nil {
			return nil, fmt.Errorf("vitrin: load: %w", err)
		}
		simdi := time.Now()
		for _, js := range raws {
			if len(m.kayitlar) >= maxKayit {
				break
			}
			var k Kayit
			if json.Unmarshal([]byte(js), &k) != nil {
				continue
			}
			if Dogrula(&k, simdi) != nil {
				continue
			}
			if m.mod != nil && m.mod.IsAuthorBanned(k.Yayinci) {
				continue
			}
			m.yerlestirBellek(&k)
		}
	}
	if h != nil {
		h.SetStreamHandler(protocol.ID(protokol.VitrinSenkronProtokolu), m.senkronIsle)
	}
	return m, nil
}

// Degisti, vitrin listesi güncellendiğinde sinyal veren kanalı döner.
func (m *Magaza) Degisti() <-chan struct{} {
	if m == nil {
		return nil
	}
	return m.degisti
}

func (m *Magaza) uyar() {
	select {
	case m.degisti <- struct{}{}:
	default:
	}
}

func (m *Magaza) yerlestirBellek(k *Kayit) bool {
	anahtar := k.Anahtar()
	if eski, ok := m.kayitlar[anahtar]; ok && !k.Guncellendi.After(eski.Guncellendi) {
		return false
	}
	kopya := *k
	kopya.Izinler = slices.Clone(k.Izinler)
	m.kayitlar[anahtar] = &kopya
	return true
}

func (m *Magaza) yayinciSayisiLocked(yayinci string) (aktif, toplam int) {
	for _, k := range m.kayitlar {
		if k.Yayinci == yayinci {
			toplam++
			if !k.Kaldirildi {
				aktif++
			}
		}
	}
	return aktif, toplam
}

func (m *Magaza) saatTemizleLocked(simdi time.Time) {
	sinir := simdi.Add(-time.Hour)
	temiz := m.yeniSaatleri[:0]
	for _, ts := range m.yeniSaatleri {
		if ts.After(sinir) {
			temiz = append(temiz, ts)
		}
	}
	m.yeniSaatleri = temiz
	if len(m.sonGorme) > maxKayit {
		sil := simdi.Add(-sonGormeTutma)
		for key, ts := range m.sonGorme {
			if ts.Before(sil) {
				delete(m.sonGorme, key)
			}
		}
	}
	if len(m.yayinciSon) > maxKayit {
		sil := simdi.Add(-sonGormeTutma)
		for key, ts := range m.yayinciSon {
			if ts.Before(sil) {
				delete(m.yayinciSon, key)
			}
		}
	}
}

// kabulEt, k doğrulanır ve sınırlara uyarsa onu saklar. agdan, kaydın canlı
// yayından geldiğini (yerel kullanıcının yayımlamadığını) söyler.
func (m *Magaza) kabulEt(k *Kayit, agdan bool) bool {
	return m.kaydiAl(k, agdan, agdan)
}

// kaydiAl, kabulEt'in ayrıntılı halidir. araliklar, canlı yayının en az bekleme
// sürelerini uygular; eşitlemede bir yayıncının bütün kayıtları art arda
// geldiğinden orada aranmaz (sayı sınırları yine geçerlidir).
func (m *Magaza) kaydiAl(k *Kayit, agdan, araliklar bool) bool {
	if m.mod != nil && m.mod.IsAuthorBanned(k.Yayinci) {
		return false
	}
	if err := Dogrula(k, time.Now()); err != nil {
		return false
	}
	if m.mod != nil && m.mod.IsAuthorBanned(k.Yayinci) {
		return false
	}
	anahtar := k.Anahtar()
	simdi := time.Now()
	m.mu.Lock()
	eski, biliniyor := m.kayitlar[anahtar]
	if biliniyor && !k.Guncellendi.After(eski.Guncellendi) {
		m.mu.Unlock()
		return false
	}
	if agdan {
		m.saatTemizleLocked(simdi)
		if son, ok := m.sonGorme[anahtar]; araliklar && ok && simdi.Sub(son) < minYayinAraligi {
			m.mu.Unlock()
			return false
		}
		if sonY, ok := m.yayinciSon[k.Yayinci]; araliklar && ok && simdi.Sub(sonY) < time.Second {
			m.mu.Unlock()
			return false
		}
		if !biliniyor {
			_, yayToplam := m.yayinciSayisiLocked(k.Yayinci)
			if yayToplam >= maxYayinciKayit {
				m.mu.Unlock()
				return false
			}
			if yayToplam == 0 && len(m.yeniSaatleri) >= maxYeniSaat {
				m.mu.Unlock()
				return false
			}
			if len(m.kayitlar) >= maxKayit {
				m.mu.Unlock()
				return false
			}
			if yayToplam == 0 {
				m.yeniSaatleri = append(m.yeniSaatleri, simdi)
			}
		}
		m.sonGorme[anahtar] = simdi
		m.yayinciSon[k.Yayinci] = simdi
	}
	m.yerlestirBellek(k)
	m.mu.Unlock()

	if m.db != nil {
		if raw, err := json.Marshal(k); err == nil {
			_ = m.db.UpsertVitrin(anahtar, k.Yayinci, k.Ad, k.Guncellendi, string(raw))
		}
	}
	m.uyar()
	return true
}

// KendiKayitlariniYayinla, yerel kullanıcının vitrin kayıtlarını ağa
// yeniden duyurur (çevrimdışıyken yayımlanmış kayıtların eşlere ulaşması için).
func (m *Magaza) KendiKayitlariniYayinla(ctx context.Context) {
	if m == nil || m.id == nil || m.topic == nil {
		return
	}
	ben := strings.ToLower(hex.EncodeToString(m.id.PublicKey()))
	for _, k := range m.tumKayitlar() {
		if ctx.Err() != nil {
			return
		}
		if k.Yayinci != ben {
			continue
		}
		if raw, err := json.Marshal(k); err == nil {
			_ = m.topic.Publish(ctx, raw)
		}
	}
}

// Calistir, GossipSub topic mesajlarını dinler ve bağlı eşlerle periyodik
// olarak vitrin eşitler.
func (m *Magaza) Calistir(ctx context.Context) {
	if m == nil {
		return
	}
	var ch <-chan []byte
	if m.topic != nil {
		ch = m.topic.Messages(ctx)
	}
	tik := time.NewTicker(3 * time.Minute)
	defer tik.Stop()
	ilk := time.NewTimer(6 * time.Second)
	defer ilk.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-ch:
			if !ok {
				ch = nil
				continue
			}
			guvenli.Isle("vitrin iletisi", func() {
				var k Kayit
				if json.Unmarshal(data, &k) == nil {
					m.kabulEt(&k, true)
				}
			})
		case <-ilk.C:
			go m.KendiKayitlariniYayinla(ctx)
			go m.eslerleSenkronla(ctx)
		case <-tik.C:
			go m.eslerleSenkronla(ctx)
		}
	}
}

func (m *Magaza) eslerleSenkronla(ctx context.Context) {
	if m.host == nil || ctx.Err() != nil {
		return
	}
	hedefProto := protocol.ID(protokol.VitrinSenkronProtokolu)
	esler := m.host.Network().Peers()
	uygunlar := make([]peer.ID, 0, len(esler))
	for _, p := range esler {
		if p == m.host.ID() {
			continue
		}
		protolar, err := m.host.Peerstore().GetProtocols(p)
		if err == nil && len(protolar) > 0 && !slices.Contains(protolar, hedefProto) {
			continue
		}
		uygunlar = append(uygunlar, p)
	}
	if len(uygunlar) > 1 {
		rand.Shuffle(len(uygunlar), func(i, j int) {
			uygunlar[i], uygunlar[j] = uygunlar[j], uygunlar[i]
		})
	}
	enCok := min(len(uygunlar), 3)
	for i := 0; i < enCok; i++ {
		sctx, iptal := context.WithTimeout(ctx, senkronZamanAsim)
		_ = m.EsleSenkronla(sctx, uygunlar[i])
		iptal()
	}
}

// senkronIsle, gelen eşitleme isteğine en yeni kayıtların listesini yazar.
func (m *Magaza) senkronIsle(s lpnetwork.Stream) {
	defer s.Close()
	defer guvenli.Kurtar("vitrin senkron akışı", func() { _ = s.Reset() })
	if !m.esitlemeSinir.Izin(s.Conn().RemotePeer().String()) {
		_ = s.Reset()
		return
	}
	select {
	case m.senkronSem <- struct{}{}:
		defer func() { <-m.senkronSem }()
	default:
		return
	}
	_ = s.SetWriteDeadline(time.Now().Add(senkronZamanAsim))
	_, _ = s.Write(senkronYaniti(m.tumKayitlar()))
}

// senkronYaniti, kayıtların (en yeniden eskiye) alıcının okuyacağı boyuta ve
// sayıya sığanlarını JSON dizisi olarak yazar. Sınırı aşan bir yanıtı alıcı hiç
// çözemezdi.
func senkronYaniti(kayitlar []Kayit) []byte {
	out := []byte{'['}
	n := 0
	for _, k := range kayitlar {
		raw, err := json.Marshal(k)
		if err != nil {
			continue
		}
		if n == senkronSinir || len(out)+len(raw)+2 > enFazlaAkisBayt {
			break
		}
		if n > 0 {
			out = append(out, ',')
		}
		out = append(out, raw...)
		n++
	}
	return append(out, ']')
}

// EsleSenkronla, p eşinden vitrin kayıtlarını çeker, doğrular ve birleştirir.
func (m *Magaza) EsleSenkronla(ctx context.Context, p peer.ID) error {
	if m.host == nil || p == "" {
		return nil
	}
	s, err := m.host.NewStream(ctx, p, protocol.ID(protokol.VitrinSenkronProtokolu))
	if err != nil {
		return err
	}
	defer s.Close()
	_ = s.SetReadDeadline(time.Now().Add(senkronZamanAsim))
	raw, err := io.ReadAll(io.LimitReader(s, enFazlaAkisBayt))
	if err != nil {
		return err
	}
	var gelen []Kayit
	if err := json.Unmarshal(raw, &gelen); err != nil {
		return err
	}
	if len(gelen) > senkronSinir {
		gelen = gelen[:senkronSinir]
	}
	for i := range gelen {
		k := gelen[i]
		m.kaydiAl(&k, true, false)
	}
	return nil
}

func (m *Magaza) sonrakiZaman(anahtar string) time.Time {
	simdi := time.Now().UTC()
	m.mu.RLock()
	eski := m.kayitlar[anahtar]
	m.mu.RUnlock()
	if eski != nil && !simdi.After(eski.Guncellendi) {
		return eski.Guncellendi.Add(time.Nanosecond)
	}
	return simdi
}

// Yayinla, verilen uygulama bilgisini yerel kimlikle imzalar, veritabanına
// kaydeder ve GossipSub ağına duyurur.
func (m *Magaza) Yayinla(ctx context.Context, g Girdi) (Kayit, error) {
	if m == nil || m.id == nil {
		return Kayit{}, errors.New("vitrin: kimlik hazır değil")
	}
	yayinci := strings.ToLower(hex.EncodeToString(m.id.PublicKey()))
	k := Kayit{
		Ad:         g.Ad,
		Etiket:     g.Etiket,
		Aciklama:   g.Aciklama,
		Surum:      g.Surum,
		Yazar:      g.Yazar,
		Kategori:   g.Kategori,
		Izinler:    slices.Clone(g.Izinler),
		WebUI:      g.WebUI,
		IndirmeURL: g.IndirmeURL,
		SHA256:     g.SHA256,
		Yayinci:    yayinci,
	}
	if err := k.temelHazirla(true); err != nil {
		return Kayit{}, err
	}
	k.Guncellendi = m.sonrakiZaman(k.Anahtar())
	k.Imza = hex.EncodeToString(ed25519.Sign(m.id.PrivateKey(), vitrinImzaVerisi(k)))
	if err := Dogrula(&k, time.Now()); err != nil {
		return Kayit{}, err
	}
	if err := ctx.Err(); err != nil {
		return Kayit{}, err
	}
	m.kabulEt(&k, false)
	if m.db != nil {
		_ = m.db.Kalicilastir()
	}
	if m.topic != nil {
		if raw, err := json.Marshal(k); err == nil {
			_ = m.topic.Publish(ctx, raw)
		}
	}
	return k, nil
}

// Kaldir, yerel kimliğin yayımladığı bir uygulamayı imzalı tombstone ile vitrinden kaldırır.
func (m *Magaza) Kaldir(ctx context.Context, ad string) (Kayit, error) {
	if m == nil || m.id == nil {
		return Kayit{}, errors.New("vitrin: kimlik hazır değil")
	}
	yayinci := strings.ToLower(hex.EncodeToString(m.id.PublicKey()))
	k := Kayit{
		Ad:         ad,
		Yayinci:    yayinci,
		Kaldirildi: true,
	}
	if err := k.temelHazirla(true); err != nil {
		return Kayit{}, err
	}
	k.Guncellendi = m.sonrakiZaman(k.Anahtar())
	k.Imza = hex.EncodeToString(ed25519.Sign(m.id.PrivateKey(), vitrinImzaVerisi(k)))
	if err := Dogrula(&k, time.Now()); err != nil {
		return Kayit{}, err
	}
	if err := ctx.Err(); err != nil {
		return Kayit{}, err
	}
	m.kabulEt(&k, false)
	if m.db != nil {
		_ = m.db.Kalicilastir()
	}
	if m.topic != nil {
		if raw, err := json.Marshal(k); err == nil {
			_ = m.topic.Publish(ctx, raw)
		}
	}
	return k, nil
}

func (m *Magaza) tumKayitlar() []Kayit {
	m.mu.RLock()
	out := make([]Kayit, 0, len(m.kayitlar))
	for _, k := range m.kayitlar {
		if m.mod != nil && m.mod.IsAuthorBanned(k.Yayinci) {
			continue
		}
		cp := *k
		cp.Izinler = slices.Clone(k.Izinler)
		out = append(out, cp)
	}
	m.mu.RUnlock()
	slices.SortStableFunc(out, func(a, b Kayit) int {
		if a.Guncellendi.After(b.Guncellendi) {
			return -1
		}
		if b.Guncellendi.After(a.Guncellendi) {
			return 1
		}
		return cmp.Or(strings.Compare(a.Ad, b.Ad), strings.Compare(a.Yayinci, b.Yayinci))
	})
	return out
}

// Listele, kaldırılmamış vitrin kayıtlarını en yeniden eskiye sıralı döndürür.
func (m *Magaza) Listele(arama string) []Kayit {
	if m == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(arama))
	var out []Kayit
	for _, k := range m.tumKayitlar() {
		if k.Kaldirildi {
			continue
		}
		if q != "" {
			alanlar := strings.ToLower(k.Ad + " " + k.Etiket + " " + k.Aciklama + " " + k.Yazar)
			if !strings.Contains(alanlar, q) {
				continue
			}
		}
		out = append(out, k.gosterilecek())
	}
	return out
}

// Bul, verilen yayıncı ve eklenti adına ait aktif (kaldırılmamış) kaydı döner.
func (m *Magaza) Bul(yayinci, ad string) (Kayit, bool) {
	if m == nil {
		return Kayit{}, false
	}
	yay := strings.ToLower(strings.TrimSpace(yayinci))
	if m.mod != nil && m.mod.IsAuthorBanned(yay) {
		return Kayit{}, false
	}
	anahtar := yay + "/" + strings.TrimSpace(ad)
	m.mu.RLock()
	k, ok := m.kayitlar[anahtar]
	if !ok || k.Kaldirildi {
		m.mu.RUnlock()
		return Kayit{}, false
	}
	cp := *k
	cp.Izinler = slices.Clone(k.Izinler)
	m.mu.RUnlock()
	return cp.gosterilecek(), true
}
