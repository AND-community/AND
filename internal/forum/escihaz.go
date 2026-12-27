package forum

// escihaz.go — aynı AND kimliğini (aynı Ed25519 anahtarı ve Peer ID) kullanan
// kullanıcının kendi cihazları (ör. PC + telefon) arasında yerel ağ üzerinden
// karşılıklı doğrulanmış çift yönlü forum senkronu.
//
// libp2p aynı Peer ID'ye sahip iki düğümün doğrudan bağlanmasına izin vermez
// (ErrDialToSelf). Bu dosya yalnızca aynı özel anahtara sahip eş cihazları
// Ed25519 meydan-okuma (challenge-response) ile karşılıklı doğruladıktan sonra
// konu, yanıt ve silme kayıtlarını çift yönlü eşitler.

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/lucian95511/and/internal/guvenli"
)

const (
	esCihazAlani         = "and-escihaz-v1"
	esCihazZamanAsimi    = 15 * time.Second
	esCihazIlanAraligi   = 15 * time.Second
	esCihazDegisimAralik = 500 * time.Millisecond
	esCihazUnutmaSuresi  = 3 * time.Minute

	// Aynı anda işlenen gelen bağlantı tavanları.
	esCihazAdresBasina = 4
	esCihazToplam      = 32
)

type esCihazKaydi struct {
	adres      string
	sonGoruldu time.Time
	sonSenkron time.Time
	suruyor    bool
}

// EsCihazSenkron, aynı kimlikli yerel ağ cihazları arasında çift yönlü forum
// senkronunu yöneten TCP sunucu ve istemcisidir.
type EsCihazSenkron struct {
	forum *Forum
	ln    net.Listener
	port  int
	kapat sync.Once

	mu         sync.Mutex
	cihazlar   map[string]*esCihazKaydi
	acik       map[string]int // adres başına işlenen gelen bağlantı
	acikToplam int
}

// EsCihazSenkronBaslat, rastgele bir TCP portunda aynı-kimlik forum senkron
// dinleyicisini başlatır.
func (f *Forum) EsCihazSenkronBaslat(ctx context.Context) (*EsCihazSenkron, error) {
	if f == nil || f.identity == nil {
		return nil, errors.New("escihaz: forum veya kimlik eksik")
	}
	ln, err := net.Listen("tcp4", ":0")
	if err != nil {
		return nil, fmt.Errorf("escihaz: dinleyici açılamadı: %w", err)
	}
	tcpAddr, _ := ln.Addr().(*net.TCPAddr)
	e := &EsCihazSenkron{
		forum:    f,
		ln:       ln,
		port:     tcpAddr.Port,
		cihazlar: make(map[string]*esCihazKaydi),
		acik:     make(map[string]int),
	}
	go e.kabulDongusu(ctx)
	go func() {
		<-ctx.Done()
		e.Close()
	}()
	return e, nil
}

// Port, dinleyicinin yerel TCP portudur.
func (e *EsCihazSenkron) Port() int {
	if e == nil {
		return 0
	}
	return e.port
}

// Close, dinleyiciyi kapatır.
func (e *EsCihazSenkron) Close() {
	if e == nil {
		return
	}
	e.kapat.Do(func() {
		_ = e.ln.Close()
	})
}

// EsCihazGor, yerel ağda aynı kimlikle çalışan bir eş cihaz görüldüğünde
// çağrılır; gerekirse hemen çift yönlü senkron başlatır.
func (e *EsCihazSenkron) EsCihazGor(ctx context.Context, adres, cihazID string) {
	if e == nil || adres == "" || cihazID == "" {
		return
	}
	simdi := time.Now()
	e.mu.Lock()
	k, ok := e.cihazlar[cihazID]
	if !ok {
		k = &esCihazKaydi{}
		e.cihazlar[cihazID] = k
	}
	k.adres = adres
	k.sonGoruldu = simdi
	baslat := !k.suruyor && (k.sonSenkron.IsZero() || simdi.Sub(k.sonSenkron) >= esCihazIlanAraligi)
	if baslat {
		k.suruyor = true
	}
	// Eski/uzaklaşmış cihaz kayıtlarını temizle.
	for id, kayit := range e.cihazlar {
		if !kayit.suruyor && simdi.Sub(kayit.sonGoruldu) > esCihazUnutmaSuresi {
			delete(e.cihazlar, id)
		}
	}
	e.mu.Unlock()

	if baslat {
		go e.cihazlaSenkronla(ctx, cihazID, adres)
	}
}

// DegisiklikleriEsle, yerelde yeni konu/yanıt/silme olduğunda bilinen tüm
// aktif eş cihazlarla anında senkron başlatır.
func (e *EsCihazSenkron) DegisiklikleriEsle(ctx context.Context) {
	if e == nil {
		return
	}
	simdi := time.Now()
	type hedef struct{ id, adres string }
	var hedefler []hedef

	e.mu.Lock()
	for id, k := range e.cihazlar {
		if simdi.Sub(k.sonGoruldu) > esCihazUnutmaSuresi {
			continue
		}
		if k.suruyor || (!k.sonSenkron.IsZero() && simdi.Sub(k.sonSenkron) < esCihazDegisimAralik) {
			continue
		}
		k.suruyor = true
		hedefler = append(hedefler, hedef{id: id, adres: k.adres})
	}
	e.mu.Unlock()

	for _, h := range hedefler {
		go e.cihazlaSenkronla(ctx, h.id, h.adres)
	}
}

func (e *EsCihazSenkron) cihazlaSenkronla(ctx context.Context, cihazID, adres string) {
	defer func() {
		e.mu.Lock()
		if k := e.cihazlar[cihazID]; k != nil {
			k.suruyor = false
			k.sonSenkron = time.Now()
		}
		e.mu.Unlock()
	}()
	_ = e.Senkronla(ctx, adres)
}

// kabulDongusu, gelen bağlantıları işler. Kapı yerel ağdaki herkese açık
// olduğundan aynı anda bir adresten en çok esCihazAdresBasina, toplamda
// esCihazToplam bağlantı işlenir; fazlası hemen kapatılır.
func (e *EsCihazSenkron) kabulDongusu(ctx context.Context) {
	for {
		conn, err := e.ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return
			}
			// Geçici hata (ör. açık dosya sınırı) eşitlemeyi kalıcı durdurmasın.
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			continue
		}
		adres, _, _ := net.SplitHostPort(conn.RemoteAddr().String())
		if !e.baglantiAl(adres) {
			_ = conn.Close()
			continue
		}
		go func() {
			defer e.baglantiBirak(adres)
			e.gelenIsle(conn)
		}()
	}
}

func (e *EsCihazSenkron) baglantiAl(adres string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.acikToplam >= esCihazToplam || e.acik[adres] >= esCihazAdresBasina {
		return false
	}
	e.acik[adres]++
	e.acikToplam++
	return true
}

func (e *EsCihazSenkron) baglantiBirak(adres string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.acikToplam--
	if e.acik[adres]--; e.acik[adres] == 0 {
		delete(e.acik, adres)
	}
}

func (e *EsCihazSenkron) gelenIsle(conn net.Conn) {
	defer conn.Close()
	defer guvenli.Kurtar("eş cihaz forum senkronu", nil)

	_ = conn.SetDeadline(time.Now().Add(esCihazZamanAsimi))
	if err := e.sunucuElSikis(conn); err != nil {
		return
	}

	// 1. İstemcinin isteğini al, eksik verilerini gönder.
	var reqA syncRequest
	if err := cerceveOku(conn, &reqA, maxSyncRequestBytes); err != nil {
		return
	}
	if len(reqA.PostIDs) > maxSyncPosts*4 || len(reqA.ReplyIDs) > maxSyncPosts*40 {
		return
	}
	respB := e.forum.senkronYanitiHazirla(reqA, maxSyncPosts)
	if err := cerceveYaz(conn, respB); err != nil {
		return
	}

	// 2. Kendi isteğimizi gönder, istemciden bizde eksik olanları al.
	reqB := e.forum.senkronIstegiHazirla()
	if err := cerceveYaz(conn, reqB); err != nil {
		return
	}
	var respA syncResponse
	if err := cerceveOku(conn, &respA, maxSyncResponseBytes); err != nil {
		return
	}
	e.forum.senkronYanitiUygula(respA)
	// İstemci bağlantıyı kapatmadan önce sunucunun yanıtı işlediğini bilsin.
	_, _ = conn.Write([]byte{1})
}

// Senkronla, adres (ip:port) üzerindeki aynı-kimlikli eş cihaza bağlanır,
// karşılıklı Ed25519 kimlik doğrulaması yapar ve iki yönlü forum senkronunu
// tamamlar.
func (e *EsCihazSenkron) Senkronla(ctx context.Context, adres string) error {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp4", adres)
	if err != nil {
		return err
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(esCihazZamanAsimi))
	if err := e.istemciElSikis(conn); err != nil {
		return err
	}

	// 1. Kendi isteğimizi gönder, sunucudaki eksikleri al.
	reqA := e.forum.senkronIstegiHazirla()
	if err := cerceveYaz(conn, reqA); err != nil {
		return err
	}
	var respB syncResponse
	if err := cerceveOku(conn, &respB, maxSyncResponseBytes); err != nil {
		return err
	}
	e.forum.senkronYanitiUygula(respB)

	// 2. Sunucunun isteğini al, onda eksik olanları gönder.
	var reqB syncRequest
	if err := cerceveOku(conn, &reqB, maxSyncRequestBytes); err != nil {
		return err
	}
	if len(reqB.PostIDs) > maxSyncPosts*4 || len(reqB.ReplyIDs) > maxSyncPosts*40 {
		return errors.New("escihaz: istek sınırı aşıldı")
	}
	respA := e.forum.senkronYanitiHazirla(reqB, maxSyncPosts)
	if err := cerceveYaz(conn, respA); err != nil {
		return err
	}
	var onay [1]byte
	_, err = io.ReadFull(conn, onay[:])
	return err
}

func esCihazImzaVerisi(birinci, ikinci []byte) []byte {
	out := make([]byte, 0, len(esCihazAlani)+len(birinci)+len(ikinci))
	out = append(out, esCihazAlani...)
	out = append(out, birinci...)
	out = append(out, ikinci...)
	return out
}

func (e *EsCihazSenkron) istemciElSikis(conn net.Conn) error {
	var nonceA [32]byte
	if _, err := io.ReadFull(rand.Reader, nonceA[:]); err != nil {
		return err
	}
	if _, err := conn.Write(nonceA[:]); err != nil {
		return err
	}
	var yanit [32 + ed25519.SignatureSize]byte
	if _, err := io.ReadFull(conn, yanit[:]); err != nil {
		return err
	}
	nonceB := yanit[:32]
	sigB := yanit[32:]
	if !ed25519.Verify(e.forum.identity.PublicKey(), esCihazImzaVerisi(nonceA[:], nonceB), sigB) {
		return errors.New("escihaz: sunucu kimliği doğrulanamadı")
	}
	sigA := ed25519.Sign(e.forum.identity.PrivateKey(), esCihazImzaVerisi(nonceB, nonceA[:]))
	_, err := conn.Write(sigA)
	return err
}

func (e *EsCihazSenkron) sunucuElSikis(conn net.Conn) error {
	var nonceA [32]byte
	if _, err := io.ReadFull(conn, nonceA[:]); err != nil {
		return err
	}
	var nonceB [32]byte
	if _, err := io.ReadFull(rand.Reader, nonceB[:]); err != nil {
		return err
	}
	sigB := ed25519.Sign(e.forum.identity.PrivateKey(), esCihazImzaVerisi(nonceA[:], nonceB[:]))
	var yanit [32 + ed25519.SignatureSize]byte
	copy(yanit[:32], nonceB[:])
	copy(yanit[32:], sigB)
	if _, err := conn.Write(yanit[:]); err != nil {
		return err
	}
	var sigA [ed25519.SignatureSize]byte
	if _, err := io.ReadFull(conn, sigA[:]); err != nil {
		return err
	}
	if !ed25519.Verify(e.forum.identity.PublicKey(), esCihazImzaVerisi(nonceB[:], nonceA[:]), sigA[:]) {
		return errors.New("escihaz: istemci kimliği doğrulanamadı")
	}
	return nil
}

func cerceveYaz(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(b)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

func cerceveOku(r io.Reader, dst any, enCok int) error {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return err
	}
	n := int(binary.BigEndian.Uint32(hdr[:]))
	if n <= 0 || n > enCok {
		return fmt.Errorf("escihaz: geçersiz çerçeve boyutu (%d)", n)
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return err
	}
	return json.Unmarshal(buf, dst)
}
