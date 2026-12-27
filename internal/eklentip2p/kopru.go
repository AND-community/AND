// Package eklentip2p, .and ve harici eklentilerin kendi ad alanlarında izole
// eşler arası oda yayını (GossipSub) ve doğrudan eş mesajlaşması yapmasını
// sağlar. Tüm iletiler göndericinin Ed25519 kimliğiyle imzalanır ve diğer
// uygulamaların iletileriyle kesinlikle karışmaz.
package eklentip2p

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p-pubsub"
	libp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/guvenli"
	"github.com/lucian95511/and/internal/hizsiniri"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/protokol"
)

const (
	imzaAyirici          = "and-app-p2p-v1\x00"
	alanBasiEnFazlaKanal = 8
	alanBasiTampon       = 500
	alanBasiGorulenSinir = 4096
	enBuyukZarfBayt      = 72 * 1024
	enBuyukYukBayt       = 48 * 1024
	saatSapmasi          = 5 * time.Minute

	// Bir göndericinin bir ad alanındaki hız sınırı. AND bir eklentinin
	// dakikada en çok 30 ileti yayımlamasına izin verir (bkz. pluginapi
	// p2pLimiter); birkaç cihazı olan biri de bu sınıra takılmaz.
	gonderenPatlama = 60
	gonderenDolum   = time.Second
)

type zarf struct {
	Namespace  string `json:"ns"`
	Channel    string `json:"ch"`
	Direct     bool   `json:"direct,omitempty"`
	FromKey    string `json:"from_key"`
	FromName   string `json:"from_name,omitempty"`
	Payload    []byte `json:"payload"`
	SentAtUnix int64  `json:"sent_at"`
	Sig        []byte `json:"sig"`
}

type abonelik struct {
	topic  *pubsub.Topic
	sub    *pubsub.Subscription
	cancel context.CancelFunc
}

type alanKutusu struct {
	kanallar map[string]*abonelik
	mesajlar []pluginapi.AppP2PMessage
	// gorulen ve gorulenSira, son alanBasiGorulenSinir iletinin kimlikleridir.
	gorulen     map[string]struct{}
	gorulenSira []string
	sonSeq      uint64
}

// Kopru, eklentilerin P2P kanal ve doğrudan ileti köprüsüdür.
type Kopru struct {
	ctx    context.Context
	cancel context.CancelFunc
	h      host.Host
	ps     *pubsub.PubSub
	id     *stdcrypto.Identity
	sinir  *hizsiniri.Kova // ad alanı + gönderen başına

	mu      sync.Mutex
	alanlar map[string]*alanKutusu
}

// Yeni, verilen libp2p host + pubsub + kimlik üzerinde eklenti P2P köprüsünü
// başlatır ve doğrudan ileti akışlarını dinlemeye başlar.
func Yeni(parent context.Context, h host.Host, ps *pubsub.PubSub, id *stdcrypto.Identity) *Kopru {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	k := &Kopru{
		ctx:     ctx,
		cancel:  cancel,
		h:       h,
		ps:      ps,
		id:      id,
		sinir:   hizsiniri.YeniKova(gonderenPatlama, gonderenDolum),
		alanlar: map[string]*alanKutusu{},
	}
	if h != nil {
		h.SetStreamHandler(protocol.ID(protokol.EklentiP2PProtokolu), k.akisiIsle)
	}
	return k
}

// Close, açık tüm uygulama aboneliklerini ve doğrudan akış işleyicisini kapatır.
func (k *Kopru) Close() {
	if k == nil {
		return
	}
	k.cancel()
	if k.h != nil {
		k.h.RemoveStreamHandler(protocol.ID(protokol.EklentiP2PProtokolu))
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, kutu := range k.alanlar {
		for _, ab := range kutu.kanallar {
			ab.kapat()
		}
		kutu.kanallar = map[string]*abonelik{}
	}
}

func (a *abonelik) kapat() {
	if a.cancel != nil {
		a.cancel()
	}
	if a.sub != nil {
		a.sub.Cancel()
	}
	if a.topic != nil {
		_ = a.topic.Close()
	}
}

func konuAdi(namespace, channel string) string {
	oz := sha256.Sum256([]byte(namespace + "\x00" + channel))
	return "and-app/1/" + hex.EncodeToString(oz[:12])
}

func imzaMesaji(z zarf) []byte {
	h := sha256.New()
	h.Write([]byte(imzaAyirici))
	yaz := func(b []byte) {
		var l [4]byte
		binary.BigEndian.PutUint32(l[:], uint32(len(b)))
		h.Write(l[:])
		h.Write(b)
	}
	yaz([]byte(z.Namespace))
	yaz([]byte(z.Channel))
	if z.Direct {
		yaz([]byte{1})
	} else {
		yaz([]byte{0})
	}
	yaz([]byte(z.FromKey))
	yaz([]byte(z.FromName))
	yaz(z.Payload)
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(z.SentAtUnix))
	h.Write(ts[:])
	return h.Sum(nil)
}

func (k *Kopru) imzaliZarf(namespace, channel string, direct bool, payload []byte) ([]byte, error) {
	if k.id == nil {
		return nil, errors.New("eklentip2p: kimlik hazır değil")
	}
	if len(payload) == 0 || len(payload) > enBuyukYukBayt {
		return nil, errors.New("eklentip2p: geçersiz yük boyutu")
	}
	z := zarf{
		Namespace:  namespace,
		Channel:    channel,
		Direct:     direct,
		FromKey:    hex.EncodeToString(k.id.PublicKey()),
		FromName:   k.id.Name(),
		Payload:    payload,
		SentAtUnix: time.Now().Unix(),
	}
	z.Sig = ed25519.Sign(k.id.PrivateKey(), imzaMesaji(z))
	b, err := json.Marshal(z)
	if err != nil {
		return nil, err
	}
	if len(b) > enBuyukZarfBayt {
		return nil, errors.New("eklentip2p: zarf boyut sınırını aşıyor")
	}
	return b, nil
}

func (k *Kopru) kutuAlLocked(namespace string) *alanKutusu {
	kutu := k.alanlar[namespace]
	if kutu == nil {
		kutu = &alanKutusu{
			kanallar: map[string]*abonelik{},
			gorulen:  map[string]struct{}{},
		}
		k.alanlar[namespace] = kutu
	}
	return kutu
}

// AlanKapat, verilen uygulama ad alanının tüm P2P kanal aboneliklerini ve
// bellek tamponunu kapatır.
func (k *Kopru) AlanKapat(namespace string) {
	if k == nil || strings.TrimSpace(namespace) == "" {
		return
	}
	k.mu.Lock()
	kutu := k.alanlar[namespace]
	var kapanacak []*abonelik
	if kutu != nil {
		for _, ab := range kutu.kanallar {
			kapanacak = append(kapanacak, ab)
		}
		delete(k.alanlar, namespace)
	}
	k.mu.Unlock()
	for _, ab := range kapanacak {
		ab.kapat()
	}
}

func (k *Kopru) JoinAppChannel(namespace, channel string) error {
	if namespace == "" || len(namespace) > 128 || channel == "" || len(channel) > 64 {
		return errors.New("eklentip2p: geçersiz ad alanı veya kanal")
	}
	if k.ps == nil || k.h == nil {
		return errors.New("eklentip2p: pubsub hazır değil")
	}

	k.mu.Lock()
	kutu := k.kutuAlLocked(namespace)
	if _, varMi := kutu.kanallar[channel]; varMi {
		k.mu.Unlock()
		return nil
	}
	if len(kutu.kanallar) >= alanBasiEnFazlaKanal {
		k.mu.Unlock()
		return fmt.Errorf("eklentip2p: uygulama en fazla %d kanala abone olabilir", alanBasiEnFazlaKanal)
	}
	k.mu.Unlock()

	topicName := konuAdi(namespace, channel)
	t, err := k.ps.Join(topicName)
	if err != nil {
		return err
	}
	sub, err := t.Subscribe()
	if err != nil {
		_ = t.Close()
		return err
	}

	subCtx, subCancel := context.WithCancel(k.ctx)
	ab := &abonelik{topic: t, sub: sub, cancel: subCancel}

	k.mu.Lock()
	kutu = k.kutuAlLocked(namespace)
	if _, varMi := kutu.kanallar[channel]; varMi {
		k.mu.Unlock()
		ab.kapat()
		return nil
	}
	if len(kutu.kanallar) >= alanBasiEnFazlaKanal {
		k.mu.Unlock()
		ab.kapat()
		return fmt.Errorf("eklentip2p: uygulama en fazla %d kanala abone olabilir", alanBasiEnFazlaKanal)
	}
	kutu.kanallar[channel] = ab
	k.mu.Unlock()

	go k.dinlePubSub(subCtx, namespace, channel, ab)
	return nil
}

func (k *Kopru) LeaveAppChannel(namespace, channel string) error {
	k.mu.Lock()
	kutu := k.alanlar[namespace]
	var ab *abonelik
	if kutu != nil {
		ab = kutu.kanallar[channel]
		delete(kutu.kanallar, channel)
		if len(kutu.kanallar) == 0 && len(kutu.mesajlar) == 0 {
			delete(k.alanlar, namespace)
		}
	}
	k.mu.Unlock()
	if ab != nil {
		ab.kapat()
	}
	return nil
}

func (k *Kopru) AppChannels(namespace string) []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	kutu := k.alanlar[namespace]
	if kutu == nil {
		return nil
	}
	out := make([]string, 0, len(kutu.kanallar))
	for ch := range kutu.kanallar {
		out = append(out, ch)
	}
	sort.Strings(out)
	return out
}

func (k *Kopru) PublishApp(ctx context.Context, namespace, channel string, payload []byte) error {
	if err := k.JoinAppChannel(namespace, channel); err != nil {
		return err
	}
	k.mu.Lock()
	var t *pubsub.Topic
	if kutu := k.alanlar[namespace]; kutu != nil {
		if ab := kutu.kanallar[channel]; ab != nil {
			t = ab.topic
		}
	}
	k.mu.Unlock()
	if t == nil {
		return errors.New("eklentip2p: kanal kapalı")
	}
	raw, err := k.imzaliZarf(namespace, channel, false, payload)
	if err != nil {
		return err
	}
	return t.Publish(ctx, raw)
}

func (k *Kopru) SendAppDirect(ctx context.Context, namespace, peerID, channel string, payload []byte) error {
	if k.h == nil {
		return errors.New("eklentip2p: ağ düğümü hazır değil")
	}
	pid, err := peer.Decode(peerID)
	if err != nil {
		return fmt.Errorf("eklentip2p: geçersiz peer_id: %w", err)
	}
	raw, err := k.imzaliZarf(namespace, channel, true, payload)
	if err != nil {
		return err
	}
	s, err := k.h.NewStream(network.WithAllowLimitedConn(ctx, "eklentip2p"), pid, protocol.ID(protokol.EklentiP2PProtokolu))
	if err != nil {
		return err
	}
	defer s.Close()
	_ = s.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if _, err := s.Write(raw); err != nil {
		return err
	}
	return s.CloseWrite()
}

func (k *Kopru) dinlePubSub(ctx context.Context, expectedNS, expectedCh string, ab *abonelik) {
	for {
		msg, err := ab.sub.Next(ctx)
		if err != nil {
			return
		}
		if k.h != nil && msg.ReceivedFrom == k.h.ID() {
			continue
		}
		guvenli.Isle("eklenti P2P iletisi", func() { k.iletiIsle(msg.Data, expectedNS, expectedCh, false, "") })
	}
}

func (k *Kopru) akisiIsle(s network.Stream) {
	defer s.Close()
	defer guvenli.Kurtar("eklenti P2P akışı", func() { _ = s.Reset() })
	_ = s.SetReadDeadline(time.Now().Add(10 * time.Second))
	raw, err := io.ReadAll(io.LimitReader(s, enBuyukZarfBayt+1))
	if err != nil || len(raw) == 0 || len(raw) > enBuyukZarfBayt {
		return
	}
	k.iletiIsle(raw, "", "", true, s.Conn().RemotePeer())
}

func (k *Kopru) iletiIsle(raw []byte, expectedNS, expectedCh string, dogrudan bool, beklenenPeer peer.ID) {
	if len(raw) == 0 || len(raw) > enBuyukZarfBayt {
		return
	}
	var z zarf
	if err := json.Unmarshal(raw, &z); err != nil {
		return
	}
	if z.Namespace == "" || len(z.Namespace) > 128 || z.Channel == "" || len(z.Channel) > 64 || z.Direct != dogrudan {
		return
	}
	if expectedNS != "" && z.Namespace != expectedNS {
		return
	}
	if expectedCh != "" && z.Channel != expectedCh {
		return
	}
	if len(z.Payload) == 0 || len(z.Payload) > enBuyukYukBayt || len(z.Sig) != ed25519.SignatureSize {
		return
	}
	fark := time.Since(time.Unix(z.SentAtUnix, 0))
	if fark < -saatSapmasi || fark > saatSapmasi {
		return
	}
	pubBayt, err := hex.DecodeString(z.FromKey)
	if err != nil || len(pubBayt) != ed25519.PublicKeySize {
		return
	}
	if beklenenPeer != "" {
		lpPub, err := libp2pcrypto.UnmarshalEd25519PublicKey(pubBayt)
		if err != nil {
			return
		}
		derivedPeer, err := peer.IDFromPublicKey(lpPub)
		if err != nil || derivedPeer != beklenenPeer {
			return
		}
	}
	kanonik := imzaMesaji(z)
	if !ed25519.Verify(ed25519.PublicKey(pubBayt), kanonik, z.Sig) {
		return
	}

	// Kimlik doğrulamasından sonra gönderen adını kontrol karakterlerinden arındır.
	gonderenAd := strings.TrimSpace(pluginui.Safe(z.FromName))
	if r := []rune(gonderenAd); len(r) > 64 {
		gonderenAd = string(r[:64])
	}

	idSum := sha256.Sum256(kanonik)
	msgID := hex.EncodeToString(idSum[:16])

	k.mu.Lock()
	defer k.mu.Unlock()
	// Doğrudan akışta yalnızca yerel olarak etkin/bilinen ad alanları kabul edilir
	// (kimliksiz bellek tüketimi DoS koruması).
	var kutu *alanKutusu
	if expectedNS == "" {
		kutu = k.alanlar[z.Namespace]
		if kutu == nil {
			return
		}
	} else {
		kutu = k.kutuAlLocked(z.Namespace)
	}
	if _, varMi := kutu.gorulen[msgID]; varMi {
		return
	}
	if !k.sinir.Izin(z.Namespace + "\x00" + strings.ToLower(z.FromKey)) {
		return
	}
	if len(kutu.gorulenSira) >= alanBasiGorulenSinir {
		delete(kutu.gorulen, kutu.gorulenSira[0])
		kutu.gorulenSira = kutu.gorulenSira[1:]
	}
	kutu.gorulen[msgID] = struct{}{}
	kutu.gorulenSira = append(kutu.gorulenSira, msgID)
	kutu.sonSeq++
	kutu.mesajlar = append(kutu.mesajlar, pluginapi.AppP2PMessage{
		Seq:        kutu.sonSeq,
		ID:         msgID,
		Channel:    z.Channel,
		Direct:     z.Direct,
		FromKey:    z.FromKey,
		FromName:   gonderenAd,
		Payload:    string(z.Payload),
		PayloadB64: base64.StdEncoding.EncodeToString(z.Payload),
		SentAt:     time.Unix(z.SentAtUnix, 0).UTC(),
	})
	if len(kutu.mesajlar) > alanBasiTampon {
		copy(kutu.mesajlar, kutu.mesajlar[1:])
		kutu.mesajlar = kutu.mesajlar[:alanBasiTampon]
	}
}

func (k *Kopru) PollAppMessages(namespace string, since uint64) ([]pluginapi.AppP2PMessage, uint64) {
	k.mu.Lock()
	defer k.mu.Unlock()
	kutu := k.alanlar[namespace]
	if kutu == nil {
		return nil, since
	}
	var out []pluginapi.AppP2PMessage
	for _, m := range kutu.mesajlar {
		if m.Seq > since {
			out = append(out, m)
		}
	}
	return out, kutu.sonSeq
}
