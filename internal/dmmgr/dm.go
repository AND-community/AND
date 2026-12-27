package dmmgr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	libp2pnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"

	"github.com/lucian95511/and/internal/guvenli"
	"github.com/lucian95511/and/internal/hizsiniri"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/protokol"
)

const maxDMReadBytes = 16 * 1024

// dmCokluCihaz, yinelenenleri ayıklayan DM protokolüdür (bkz.
// protokol.DMCokluCihazProtokolu).
const dmCokluCihaz = protocol.ID(protokol.DMCokluCihazProtokolu)

type dmPacket struct {
	// ID, gönderenin bu mesaja verdiği kimliktir; yeniden gönderilen ya da
	// birden çok bağlantıdan gelen aynı mesaj alıcıda bir kez görünür. Eski
	// sürümler göndermez (boş).
	ID   string    `json:"id,omitempty"`
	From string    `json:"from"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

const (
	// maxPaketKimligi, dikkate alınan en uzun paket kimliğidir; daha uzunu
	// kimliksiz sayılır.
	maxPaketKimligi = 64
	// gorulenSiniri, yinelenen ayıklaması için akılda tutulan en fazla paket
	// kimliğidir; dolunca en eskisi unutulur.
	gorulenSiniri = 2048
)

type Broker struct {
	node *network.Node
	mu   sync.Mutex
	subs []chan pluginapi.DMMsg
	mod  atomic.Pointer[moderation.Moderator]

	// history, son özel mesajlardır (gelen ve giden; sınırlar için bkz.
	// sinirla). Deliver yalnızca o anda dinleyen eklentilere iletir; geçmiş
	// olmadan Özel Chat ya da DeltaX kapalıyken gelen her DM sessizce
	// kaybolurdu. KaliciAc çağrıldıysa şifreli olarak diske de yazılır (bkz.
	// kalici.go).
	history []pluginapi.DMRecord

	// Kalıcılık, giden kutusu ve okundu bilgisi (bkz. kalici.go).
	kalici       string
	anahtar      []byte
	kayitMu      sync.Mutex
	istenenKayit uint64 // kaydet çağrılarının sayısı (mu altında)
	yazilanKayit uint64 // diske yazılmış son istek (kayitMu altında)
	giden        []bekleyenDM
	okundu       map[string]time.Time
	gonderiliyor map[peer.ID]bool
	gidenCtx     context.Context
	gidenWG      sync.WaitGroup

	// gorulen ve gorulenSira, son alınan paketlerin (gönderen|kimlik)
	// anahtarlarıdır (bkz. yineleneniAyikla).
	gorulen     map[string]struct{}
	gorulenSira []string

	// gelenSinir, bir eşin gönderebileceği mesajların hız sınırıdır.
	gelenSinir *hizsiniri.Kova
}

// historyLimit, geçmişte tutulan en fazla insanlar arası mesaj sayısıdır.
const historyLimit = 500

// makineGecmisLimiti, geçmişte tutulan en fazla makine mesajı (bkz.
// protokol.MakineIletisiMi) sayısıdır.
const makineGecmisLimiti = 300

// yabanciPayi, kullanıcının hiç yazmadığı eşlerin geçmiş dolunca tür başına
// (insan/makine) en çok ne kadar yer tutabileceğidir.
const yabanciPayi = 100

// Bir eşten kabul edilen mesajların hız sınırı. Patlama, gönderenin dolu bir
// giden kutusunu (tür başına maxGiden) birden boşaltmasına yeter; dolum,
// gönderen AND'ın kendi eklentilerine uyguladığı sınırla (dakikada 120)
// aynıdır. Dürüst bir AND bu sınıra takılmaz.
const (
	gelenPatlama = 600
	gelenDolum   = 500 * time.Millisecond
)

// maxHistoryNameRunes, geçmişe yazılan (gönderenin beyan ettiği) adın en
// fazla uzunluğudur.
const maxHistoryNameRunes = 64

// record, m'yi geçmişe ekler (kimliği yoksa verir); sınır aşılırsa en eskisi
// düşer. Kalıcılık açıksa durum diske yazılır.
func (b *Broker) record(m pluginapi.DMRecord) {
	if m.ID == "" {
		m.ID = yeniID()
	}
	b.mu.Lock()
	b.history = sinirla(append(b.history, m))
	b.mu.Unlock()
	b.kaydet()
}

// sinirla, geçmişi türüne göre sınırlar: insanlar arası mesajlardan en fazla
// historyLimit, makine mesajlarından en fazla makineGecmisLimiti kalır. Ayrı
// sınırlar, DeltaX'in sık üye listesi yayınlarının sohbet mesajlarını
// geçmişten itmesini (ve çok sohbetin, DeltaX kapalıyken gelen grup
// mesajlarını silmesini) önler.
//
// Fazlalık en eski kayıttan değil, en çok kaydı olan konuşmanın en
// eskisinden düşer. Önce kullanıcının hiç yazmadığı eşler (yabanciPayi'nı
// aşıyorlarsa) kısılır: herkes herkese yazabildiğinden, tanınmayan biri art
// arda mesaj atarak gerçek konuşmaları silememelidir. h yerinde değiştirilir.
func sinirla(h []pluginapi.DMRecord) []pluginapi.DMRecord {
	h = turuSinirla(h, false, historyLimit)
	return turuSinirla(h, true, makineGecmisLimiti)
}

// turuSinirla, sinirla'yı tek bir tür (makine mesajları ya da insanlar arası)
// için uygular.
func turuSinirla(h []pluginapi.DMRecord, makine bool, sinir int) []pluginapi.DMRecord {
	tur := make([]bool, len(h)) // bu türden olan kayıtlar
	toplam := 0
	for i, r := range h {
		if tur[i] = protokol.MakineIletisiMi(r.Text) == makine; tur[i] {
			toplam++
		}
	}
	if toplam <= sinir {
		return h
	}

	yazilan := map[string]bool{} // kullanıcının mesaj gönderdiği eşler
	for _, r := range h {
		if r.Outgoing {
			yazilan[r.PeerID] = true
		}
	}
	sayi := map[string]int{}
	yabanci := 0
	for i, r := range h {
		if tur[i] {
			sayi[r.PeerID]++
			if !yazilan[r.PeerID] {
				yabanci++
			}
		}
	}
	dusecek := map[string]int{} // konuşma başına, en eskiden düşecek kayıt
	for ; toplam > sinir; toplam-- {
		yalnizYabanci := yabanci > yabanciPayi
		// Eşitlikte en eski kaydı olan konuşma seçilir (h zaman sıralıdır).
		hedef := ""
		for i, r := range h {
			if tur[i] && (!yalnizYabanci || !yazilan[r.PeerID]) && (hedef == "" || sayi[r.PeerID] > sayi[hedef]) {
				hedef = r.PeerID
			}
		}
		sayi[hedef]--
		dusecek[hedef]++
		if !yazilan[hedef] {
			yabanci--
		}
	}
	kalan := h[:0]
	for i, r := range h {
		if tur[i] && dusecek[r.PeerID] > 0 {
			dusecek[r.PeerID]--
			continue
		}
		kalan = append(kalan, r)
	}
	return kalan
}

// History, bu oturumdaki özel mesajların bir kopyasını (en eskiden en
// yeniye) döner — pluginapi.DMHistoryBackend.
func (b *Broker) History() []pluginapi.DMRecord {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]pluginapi.DMRecord(nil), b.history...)
}

func New(node *network.Node) *Broker {
	b := &Broker{node: node, gelenSinir: hizsiniri.YeniKova(gelenPatlama, gelenDolum)}
	node.Host.SetStreamHandler(pluginapi.DMProtocol, b.handleStream)
	node.Host.SetStreamHandler(dmCokluCihaz, b.handleStream)
	// Bir eş bağlandığında giden kutusunda ona bekleyen mesajlar gönderilir.
	// ConnectedF ağ katmanının goroutine'inde çağrılır; baglandi bloklamaz.
	node.Host.Network().Notify(&libp2pnet.NotifyBundle{
		ConnectedF: func(_ libp2pnet.Network, c libp2pnet.Conn) { b.baglandi(c.RemotePeer()) },
	})
	return b
}

// SetModerator bağlar (veya nil ile çözer) bir *moderation.Moderator'ı bu
// Broker'a — bağlıysa handleStream, banlı bir peer'dan gelen DM'leri
// bağlantı gater'ından (InterceptSecured) bağımsız olarak da reddeder:
// gater yalnızca YENİ bağlantıları engeller, ban'dan ÖNCE zaten kurulmuş
// bir bağlantı ban sonrasında da açık kalabilir. Ayarlanmazsa (nil kalırsa)
// davranış tamamen eskisiyle aynıdır.
func (b *Broker) SetModerator(mod *moderation.Moderator) {
	b.mod.Store(mod)
}

func (b *Broker) authorBanned(pid peer.ID) bool {
	mod := b.mod.Load()
	return mod != nil && mod.IsBanned(pid)
}

func (b *Broker) Subscribe() chan pluginapi.DMMsg {
	ch := make(chan pluginapi.DMMsg, 32)
	b.mu.Lock()
	b.subs = append(b.subs, ch)
	b.mu.Unlock()
	return ch
}

func (b *Broker) Unsubscribe(ch chan pluginapi.DMMsg) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i, c := range b.subs {
		if c == ch {
			b.subs = append(b.subs[:i], b.subs[i+1:]...)
			close(ch)
			return
		}
	}
}

func (b *Broker) Deliver(msg pluginapi.DMMsg) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subs {
		select {
		case ch <- msg:
		default:
		}
	}
}

func (b *Broker) SendDM(ctx context.Context, peerIDStr, senderName, message string) error {
	pid, err := peer.Decode(peerIDStr)
	if err != nil {
		return fmt.Errorf("geçersiz peer ID: %w", err)
	}
	return b.kimlikleGonder(ctx, pid, yeniID(), senderName, message)
}

// kimlikleGonder, mesajı id paket kimliğiyle gönderir ve gönderildiyse
// geçmişe yazar. Aynı mesajın yeniden denemeleri aynı kimliği taşır ki
// alıcı onu bir kez göstersin.
func (b *Broker) kimlikleGonder(ctx context.Context, pid peer.ID, id, senderName, message string) error {
	pkt := dmPacket{ID: id, From: senderName, Text: message, At: time.Now().UTC()}
	if err := b.gonder(ctx, pid, pkt); err != nil {
		return err
	}
	if message != "" { // alıcı boş metni zaten yok sayar
		b.record(pluginapi.DMRecord{ID: pkt.ID, PeerID: pid.String(), Text: message, At: pkt.At, Outgoing: true})
	}
	return nil
}

// gonder, tek bir DM paketini pid'e iletir.
//
// Aynı hesap birden çok cihazda açık olabilir: Peer ID kimlik anahtarından
// türer, bilgisayar ve telefon ağda aynı eştir. libp2p bir akışı o eşe
// bağlantılardan yalnızca birinden açar; eskiden mesaj o bağlantının
// gittiği cihaza (çoğu zaman telefona) düşüyor, öteki cihaz hiç görmüyordu.
// Bu yüzden paket, yinelenenleri ayıklayan protokolü konuşan her
// bağlantıdan gönderilir (aynı cihaza giden ikinci kopyayı cihaz atar).
// Yalnızca eski protokolü bilen bağlantılardan en fazla birine gider: eski
// bir alıcı yinelenen mesajı iki kez gösterirdi.
func (b *Broker) gonder(ctx context.Context, pid peer.ID, pkt dmPacket) error {
	// İki düğüm birbirine yalnızca bir röle üzerinden ulaşabiliyorsa (delik
	// açma başarısız: ör. simetrik NAT) aralarındaki bağlantı "sınırlı"dır
	// (kısa süreli, az veri). libp2p böyle bir bağlantıda akış açmayı ancak
	// açıkça istenirse kabul eder; istenmezse doğrudan bağlantı bekleyip
	// zaman aşımına uğrar. Özel mesaj küçüktür ve iki uç arasında şifrelidir
	// (röle içeriği göremez): sınırlı bağlantıdan da gönderilir.
	ctx = libp2pnet.WithAllowLimitedConn(ctx, "and-dm")
	// Alıcı bağlı değilse ve adresi unutulduysa, daha önce bağlanılmış bir AND
	// düğümü olarak kayıtlı adresleri denenir.
	b.node.AdresleriHatirla(pid)
	var sonHata error
	// İkinci tur: elimizdeki bağlantılar bu arada kapandıysa (ör. rölenin
	// süresi doldu) bir kez yeniden çevrilir.
	for range 2 {
		baglantilar := b.node.AcikBaglantilar(pid, true)
		if len(baglantilar) == 0 {
			if _, err := b.node.Host.Network().DialPeer(ctx, pid); err != nil {
				return fmt.Errorf("peer'a bağlanılamadı: %w", err)
			}
			baglantilar = b.node.AcikBaglantilar(pid, true)
		}
		ulasti, err := baglantilardanGonder(ctx, baglantilar, pkt)
		if ulasti {
			return nil
		}
		sonHata = err
		if ctx.Err() != nil || len(b.node.AcikBaglantilar(pid, true)) > 0 {
			break
		}
	}
	if sonHata == nil {
		sonHata = errors.New("açık bağlantı yok")
	}
	return fmt.Errorf("peer'a bağlanılamadı: %w", sonHata)
}

// baglantilardanGonder, pkt'yi önce yinelenenleri ayıklayan protokolle her
// bağlantıdan (aynı anda), sonra yalnızca eski protokolü bilen
// bağlantılardan en fazla birine gönderir. En az bir cihaza ulaştıysa true
// döner; ulaşmadıysa ilk hatayı da döndürür.
func baglantilardanGonder(ctx context.Context, baglantilar []libp2pnet.Conn, pkt dmPacket) (bool, error) {
	hatalar := make([]error, len(baglantilar))
	var wg sync.WaitGroup
	for i, c := range baglantilar {
		wg.Go(func() { hatalar[i] = baglantiyaGonder(ctx, c, dmCokluCihaz, pkt) })
	}
	wg.Wait()

	ulasti := false
	var ilkHata error
	var eskiler []libp2pnet.Conn
	for i, err := range hatalar {
		switch {
		case err == nil:
			ulasti = true
		case network.ProtokolDesteklenmiyor(err):
			eskiler = append(eskiler, baglantilar[i])
		case ilkHata == nil:
			ilkHata = err
		}
	}
	for _, c := range eskiler {
		err := baglantiyaGonder(ctx, c, protocol.ID(pluginapi.DMProtocol), pkt)
		if err == nil {
			ulasti = true
			break
		}
		if ilkHata == nil {
			ilkHata = err
		}
	}
	return ulasti, ilkHata
}

// baglantiyaGonder, c üzerinde proto ile bir akış açıp pkt'yi yazar. Uç
// proto'yu bilmiyorsa network.ProtokolDesteklenmiyor true olan bir hata döner.
func baglantiyaGonder(ctx context.Context, c libp2pnet.Conn, proto protocol.ID, pkt dmPacket) error {
	s, err := network.BaglantidanAkisAc(ctx, c, proto)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(s).Encode(pkt); err != nil {
		_ = s.Reset()
		return err
	}
	_ = s.Close()
	return nil
}

// yineleneniAyikla, from'dan id kimlikli bir paketin daha önce alınıp
// alınmadığını söyler ve alınmadıysa onu hatırlar. Kimliksiz paketler
// (eski sürümler) ayıklanmaz.
func (b *Broker) yineleneniAyikla(from, id string) bool {
	if id == "" || len(id) > maxPaketKimligi {
		return false
	}
	anahtar := from + "|" + id
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.gorulen[anahtar]; ok {
		return true
	}
	if b.gorulen == nil {
		b.gorulen = make(map[string]struct{})
	}
	if len(b.gorulenSira) >= gorulenSiniri {
		delete(b.gorulen, b.gorulenSira[0])
		b.gorulenSira = b.gorulenSira[1:]
	}
	b.gorulen[anahtar] = struct{}{}
	b.gorulenSira = append(b.gorulenSira, anahtar)
	return false
}

func (b *Broker) handleStream(s libp2pnet.Stream) {
	defer s.Close()
	// Eşin gönderdiği veri işleyicide bir hatayı tetiklerse yalnızca bu akış
	// kapanır; düğüm çökmez (bkz. guvenli).
	defer guvenli.Kurtar("dm akışı", func() { _ = s.Reset() })

	if b.authorBanned(s.Conn().RemotePeer()) {
		return
	}

	s.SetDeadline(time.Now().Add(30 * time.Second)) //nolint:errcheck

	var pkt dmPacket
	if err := json.NewDecoder(io.LimitReader(s, maxDMReadBytes)).Decode(&pkt); err != nil {
		return
	}
	if pkt.Text == "" {
		return
	}
	verifiedPeerID := s.Conn().RemotePeer().String()
	// Aynı mesaj birden çok bağlantıdan ya da yeniden denemeyle gelebilir.
	if b.yineleneniAyikla(verifiedPeerID, pkt.ID) {
		return
	}
	if !b.gelenSinir.Izin(verifiedPeerID) {
		_ = s.Reset()
		return
	}
	from := combineIdentity(pkt.From, verifiedPeerID)
	name := strings.TrimSpace(pkt.From)
	if r := []rune(name); len(r) > maxHistoryNameRunes {
		name = string(r[:maxHistoryNameRunes])
	}
	// Zaman, gönderenin beyan ettiği değil bu düğümün saatidir — geçmişin
	// sırasını ve okundu işaretini bir eş bozamasın.
	simdi := time.Now().UTC()
	b.record(pluginapi.DMRecord{PeerID: verifiedPeerID, Name: name, Text: pkt.Text, At: simdi})
	b.Deliver(pluginapi.DMMsg{
		From:           from,
		VerifiedPeerID: verifiedPeerID,
		Text:           pkt.Text,
		ReceivedAt:     simdi,
	})
}

// combineIdentity, DM göndericisinin öz-bildirdiği adını (pkt.From —
// doğrulanmamış, gönderenin kendi beyanı) her zaman libp2p tarafından
// doğrulanmış gerçek Peer ID'siyle birlikte döndürür. Yalnızca öz-bildirilen
// ada güvenmek, bir eşin başka bir kullanıcının görünen adını taklit
// etmesine izin verir; Peer ID'yi daima yanında tutmak, alıcının taklidi
// fark edebilmesini sağlar. claimedName boşsa ya da zaten verifiedPeerID'nin
// kendisiyse yalnızca doğrulanmış ID döner.
func combineIdentity(claimedName, verifiedPeerID string) string {
	claimedName = strings.TrimSpace(claimedName)
	if claimedName == "" || claimedName == verifiedPeerID {
		return verifiedPeerID
	}
	short := verifiedPeerID
	if len(short) > 12 {
		short = short[:12]
	}
	return fmt.Sprintf("%s (%s…)", claimedName, short)
}
