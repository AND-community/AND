package dmmgr

// kalici.go — DM geçmişinin diskte şifreli saklanması, giden kutusu ve
// konuşma başına okundu bilgisi.
//
// Geçmiş, giden kutusu ve okundu bilgisi tek bir dosyada, kimliğin özel
// anahtarından HKDF ile türetilen bir anahtarla AES-256-GCM şifreli durur.
// Kimlik dosyası zaten parolayla korunduğu için geçmiş de ancak AND'a giriş
// yapılabildiğinde okunabilir. KaliciAc çağrılmazsa her şey yalnızca
// bellektedir (eski davranış).

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	mrand "math/rand/v2"
	"os"
	"strings"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/protokol"
)

const (
	// gidenOmru, giden kutusundaki bir mesajın alıcının bağlanmasını en fazla
	// ne kadar bekleyeceğidir; sonra "gönderilemedi" olarak işaretlenir.
	gidenOmru = 7 * 24 * time.Hour
	// maxGiden, giden kutusunda tür başına (insanlar arası / makine mesajı)
	// en fazla mesaj sayısıdır: DeltaX'in çevrimdışı üyelere sıraya aldığı
	// üye listesi yayınları kutuyu doldurup sohbet mesajlarını engellemesin.
	maxGiden = 200
	// ilkDenemeSuresi, sıraya almadan önce doğrudan göndermenin en fazla ne
	// kadar deneneceğidir.
	ilkDenemeSuresi = 10 * time.Second
	// gidenDenemeAraligi, giden kutusunda mesajı bekleyen alıcılara yeniden
	// ulaşmanın denenme aralığıdır.
	gidenDenemeAraligi = 2 * time.Minute
	// gidenTurBoyu, bir turda denenen en fazla alıcıdır.
	gidenTurBoyu = 8

	dosyaSurumu = 1
	// ekVeri, hem anahtar türetmede hem şifrelemede (AAD) kullanılır; dosya
	// biçimi değişirse sürüm artar.
	ekVeri = "AND dm geçmişi v1"
)

// bekleyenDM, giden kutusunda alıcının bağlanmasını bekleyen bir mesajdır.
type bekleyenDM struct {
	ID     string    `json:"id"`
	PeerID string    `json:"peer_id"`
	Ad     string    `json:"ad"` // gönderilirken kullanılacak kendi görünen adın
	Text   string    `json:"text"`
	At     time.Time `json:"at"`
}

type kayitDosyasi struct {
	Surum  int                  `json:"surum"`
	Gecmis []pluginapi.DMRecord `json:"gecmis"`
	Giden  []bekleyenDM         `json:"giden,omitempty"`
	Okundu map[string]time.Time `json:"okundu,omitempty"`
}

// GecmisAnahtari, kimliğin özel anahtarından DM geçmişinin şifreleme
// anahtarını türetir.
func GecmisAnahtari(priv ed25519.PrivateKey) ([]byte, error) {
	return hkdf.Key(sha256.New, priv.Seed(), nil, ekVeri, 32)
}

// KaliciAc, geçmişi, giden kutusunu ve okundu bilgisini yol'daki şifreli
// dosyaya bağlar: varsa yükler, bundan sonraki her değişiklikte yazar. Dosya
// bu anahtarla çözülemezse (başka bir kimliğin ya da bozuk dosya) üzerine
// yazılmaz, yanına ".okunamadi-<tarih>" uzantısıyla taşınır (önceden kenara
// alınmış bir kopya ezilmez); geçmiş boş başlar ve dönen hata bunu bildirir
// (kalıcılık yine de açıktır).
func (b *Broker) KaliciAc(yol string, anahtar []byte) error {
	if len(anahtar) != 32 {
		return errors.New("dmmgr: geçmiş anahtarı 32 bayt olmalı")
	}
	var kayit kayitDosyasi
	var yukleHatasi error
	veri, err := os.ReadFile(yol)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return fmt.Errorf("dmmgr: geçmiş okunamadı: %w", err)
	default:
		acik, err := coz(anahtar, veri)
		if err == nil {
			err = json.Unmarshal(acik, &kayit)
		}
		if err != nil {
			kenar, kerr := dosya.KenaraAl(yol, "okunamadi")
			if kerr != nil {
				// Kenara alınamayan dosyanın üzerine yazılmasın: kalıcılık kapalı kalır.
				return fmt.Errorf("dmmgr: önceki DM geçmişi çözülemedi (%v) ve kenara alınamadı: %w", err, kerr)
			}
			yukleHatasi = fmt.Errorf("dmmgr: önceki DM geçmişi çözülemedi, %s olarak kenara alındı: %w", kenar, err)
			kayit = kayitDosyasi{}
		}
	}

	b.mu.Lock()
	b.kalici, b.anahtar = yol, anahtar
	b.history = sinirla(append(kayit.Gecmis, b.history...))
	b.giden = append(kayit.Giden, b.giden...)
	if b.okundu == nil {
		b.okundu = map[string]time.Time{}
	}
	for p, t := range kayit.Okundu {
		if t.After(b.okundu[p]) {
			b.okundu[p] = t
		}
	}
	b.mu.Unlock()

	b.suresiDolanlariAyikla(time.Now())
	b.kaydet()
	return yukleHatasi
}

// dosyayaYaz, testlerin yazımları sayabilmesi için değişkendir.
var dosyayaYaz = dosya.AtomikYaz

// kaydet, durumu dosyaya yazar. kayitMu, anlık görüntünün alınmasını da
// kapsar: önce alınan eski bir görüntü sonra alınan yenisinin üzerine
// yazamaz. Bir yazım sürerken biriken çağrılar tek yazımda birleşir: bütün
// geçmiş her seferinde yeniden şifrelendiğinden art arda gelen mesajlar diski
// boğardı. kaydet döndüğünde çağıranın değişikliği yine de diske yazılmıştır.
func (b *Broker) kaydet() {
	b.mu.Lock()
	b.istenenKayit++
	benim := b.istenenKayit
	b.mu.Unlock()

	b.kayitMu.Lock()
	defer b.kayitMu.Unlock()
	if b.yazilanKayit >= benim {
		return
	}

	b.mu.Lock()
	if b.kalici == "" {
		b.mu.Unlock()
		return
	}
	kapsanan := b.istenenKayit
	kayit := kayitDosyasi{
		Surum:  dosyaSurumu,
		Gecmis: append([]pluginapi.DMRecord(nil), b.history...),
		Giden:  append([]bekleyenDM(nil), b.giden...),
		Okundu: maps.Clone(b.okundu),
	}
	yol, anahtar := b.kalici, b.anahtar
	b.mu.Unlock()

	acik, err := json.Marshal(kayit)
	if err != nil {
		log.Printf("dmmgr: geçmiş kodlanamadı: %v", err)
		return
	}
	kapali, err := sifrele(anahtar, acik)
	if err != nil {
		log.Printf("dmmgr: geçmiş şifrelenemedi: %v", err)
		return
	}
	if err := dosyayaYaz(yol, kapali, 0o600); err != nil {
		log.Printf("dmmgr: geçmiş yazılamadı: %v", err)
		return
	}
	b.yazilanKayit = kapsanan
}

func gcm(anahtar []byte) (cipher.AEAD, error) {
	blok, err := aes.NewCipher(anahtar)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(blok)
}

func sifrele(anahtar, acik []byte) ([]byte, error) {
	a, err := gcm(anahtar)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return a.Seal(nonce, nonce, acik, []byte(ekVeri)), nil
}

func coz(anahtar, kapali []byte) ([]byte, error) {
	a, err := gcm(anahtar)
	if err != nil {
		return nil, err
	}
	if len(kapali) < a.NonceSize() {
		return nil, errors.New("dosya çok kısa")
	}
	return a.Open(nil, kapali[:a.NonceSize()], kapali[a.NonceSize():], []byte(ekVeri))
}

func yeniID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// SendDMQueued, mesajı hemen göndermeyi dener; alıcıya ulaşılamazsa giden
// kutusuna alır (pluginapi.DMQueueBackend). Mesaj geçmişte Pending olarak
// görünür ve alıcı bağlandığında gönderilir.
func (b *Broker) SendDMQueued(ctx context.Context, peerIDStr, senderName, message string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	pid, err := peer.Decode(peerIDStr)
	if err != nil {
		return fmt.Errorf("geçersiz peer ID: %w", err)
	}
	if strings.TrimSpace(message) == "" {
		return nil
	}
	// Aynı alıcıya sırada bekleyen mesaj varsa yenisini öne geçirme;
	// doğrudan kuyruğun sonuna ekleyip hemen göndermeyi tetikle.
	b.mu.Lock()
	kuyruktaVar := b.bekleyenVarLocked(pid)
	b.mu.Unlock()
	// İlk deneme yarıda kalsa da alıcıya ulaşmış olabilir: kuyruktaki
	// yeniden deneme aynı kimliği taşır, alıcı mesajı bir kez gösterir.
	id := yeniID()
	if !kuyruktaVar {
		denemeCtx, cancel := context.WithTimeout(ctx, ilkDenemeSuresi)
		err = b.kimlikleGonder(denemeCtx, pid, id, senderName, message)
		cancel()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}

	b.mu.Lock()
	if b.gidenSayisiLocked(protokol.MakineIletisiMi(message)) >= maxGiden {
		b.mu.Unlock()
		return fmt.Errorf("giden kutusu dolu (%d mesaj); alıcılar bağlandıkça boşalır", maxGiden)
	}
	now := time.Now().UTC()
	b.giden = append(b.giden, bekleyenDM{ID: id, PeerID: pid.String(), Ad: senderName, Text: message, At: now})
	b.history = sinirla(append(b.history, pluginapi.DMRecord{
		ID: id, PeerID: pid.String(), Text: message, At: now, Outgoing: true, Pending: true,
	}))
	b.mu.Unlock()
	b.kaydet()
	if kuyruktaVar {
		b.baglandi(pid)
	}
	return nil
}

// baglandi, bir eş bağlandığında çağrılır: ona giden kutusunda mesaj varsa
// arka planda gönderilir. Aynı eşe aynı anda tek gönderim yapılır.
func (b *Broker) baglandi(pid peer.ID) {
	b.mu.Lock()
	if b.gonderiliyor[pid] || !b.bekleyenVarLocked(pid) {
		b.mu.Unlock()
		return
	}
	if b.gonderiliyor == nil {
		b.gonderiliyor = map[peer.ID]bool{}
	}
	baseCtx := b.gidenCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	if baseCtx.Err() != nil {
		b.mu.Unlock()
		return
	}
	b.gonderiliyor[pid] = true
	b.gidenWG.Add(1)
	b.mu.Unlock()

	go func() {
		defer b.gidenWG.Done()
		b.kuyruguGonder(baseCtx, pid)
	}()
}

// GidenKutusunuIsle, ctx bitene kadar aralıklarla giden kutusunda mesajı
// bekleyen alıcılara ulaşmayı dener. Eskiden bekleyen mesaj ancak alıcı
// kendiliğinden bağlanırsa gidiyordu; bu düğüm onu hiç aramıyordu.
func (b *Broker) GidenKutusunuIsle(ctx context.Context) {
	b.mu.Lock()
	b.gidenCtx = ctx
	b.mu.Unlock()
	defer b.gidenWG.Wait()

	// Açılışta zaten bağlı olan eşler için bekleyen kutuyu hemen bir kez dene.
	b.BekleyenleriDene(gidenTurBoyu)

	t := time.NewTicker(gidenDenemeAraligi)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			b.BekleyenleriDene(gidenTurBoyu)
		}
	}
}

// BekleyenleriDene, giden kutusunda mesajı bekleyen alıcılardan en fazla
// enFazla tanesine (rastgele seçilir) arka planda göndermeyi dener ve
// denenen alıcı sayısını döndürür. Alıcı bağlı değilse kayıtlı adreslerinden
// çevrilir (bkz. network.Node.AdresleriHatirla); ulaşılamazsa mesaj kutuda kalır.
func (b *Broker) BekleyenleriDene(enFazla int) int {
	b.suresiDolanlariAyikla(time.Now())
	b.mu.Lock()
	gorulen := map[string]bool{}
	var alicilar []peer.ID
	for _, d := range b.giden {
		if gorulen[d.PeerID] {
			continue
		}
		gorulen[d.PeerID] = true
		if pid, err := peer.Decode(d.PeerID); err == nil {
			alicilar = append(alicilar, pid)
		}
	}
	b.mu.Unlock()
	mrand.Shuffle(len(alicilar), func(i, j int) { alicilar[i], alicilar[j] = alicilar[j], alicilar[i] })
	alicilar = alicilar[:min(enFazla, len(alicilar))]
	for _, pid := range alicilar {
		b.baglandi(pid)
	}
	return len(alicilar)
}

// gidenSayisiLocked, giden kutusundaki makine mesajı olan (makine=true) ya
// da olmayan mesajların sayısıdır.
func (b *Broker) gidenSayisiLocked(makine bool) int {
	n := 0
	for _, d := range b.giden {
		if protokol.MakineIletisiMi(d.Text) == makine {
			n++
		}
	}
	return n
}

func (b *Broker) bekleyenVarLocked(pid peer.ID) bool {
	for _, d := range b.giden {
		if d.PeerID == pid.String() {
			return true
		}
	}
	return false
}

// kuyruguGonder, pid'e bekleyen mesajları sırayla gönderir; biri
// gönderilemezse kalanlar bir sonraki bağlantıya kalır. gonderiliyor[pid]
// kilidi bırakmadan önce atomik olarak temizlenir.
func (b *Broker) kuyruguGonder(baseCtx context.Context, pid peer.ID) {
	b.suresiDolanlariAyikla(time.Now())
	for {
		b.mu.Lock()
		if baseCtx.Err() != nil {
			delete(b.gonderiliyor, pid)
			b.mu.Unlock()
			return
		}
		var d *bekleyenDM
		for i := range b.giden {
			if b.giden[i].PeerID == pid.String() {
				kopya := b.giden[i]
				d = &kopya
				break
			}
		}
		if d == nil {
			delete(b.gonderiliyor, pid)
			b.mu.Unlock()
			return
		}
		b.mu.Unlock()

		ctx, cancel := context.WithTimeout(baseCtx, 30*time.Second)
		err := b.gonder(ctx, pid, dmPacket{ID: d.ID, From: d.Ad, Text: d.Text, At: d.At})
		cancel()
		if err != nil {
			b.mu.Lock()
			delete(b.gonderiliyor, pid)
			b.mu.Unlock()
			return
		}
		b.mu.Lock()
		b.gidenCikarLocked(d.ID)
		b.kayitGuncelleLocked(d.ID, func(r *pluginapi.DMRecord) { r.Pending = false })
		b.mu.Unlock()
		b.kaydet()
	}
}

// suresiDolanlariAyikla, gidenOmru'nu aşan bekleyen mesajları giden
// kutusundan çıkarır ve geçmişte "gönderilemedi" olarak işaretler.
func (b *Broker) suresiDolanlariAyikla(now time.Time) {
	b.mu.Lock()
	degisti := false
	kalan := b.giden[:0]
	for _, d := range b.giden {
		if now.Sub(d.At) > gidenOmru {
			b.kayitGuncelleLocked(d.ID, func(r *pluginapi.DMRecord) { r.Pending, r.Failed = false, true })
			degisti = true
			continue
		}
		kalan = append(kalan, d)
	}
	b.giden = kalan
	b.mu.Unlock()
	if degisti {
		b.kaydet()
	}
}

func (b *Broker) gidenCikarLocked(id string) {
	for i, d := range b.giden {
		if d.ID == id {
			b.giden = append(b.giden[:i], b.giden[i+1:]...)
			return
		}
	}
}

func (b *Broker) kayitGuncelleLocked(id string, f func(*pluginapi.DMRecord)) {
	for i := range b.history {
		if b.history[i].ID == id {
			f(&b.history[i])
			return
		}
	}
}

// MarkRead, peerID ile konuşmanın at'a kadar okunduğunu kaydeder
// (pluginapi.DMReadBackend). Daha eski bir zaman bilgiyi geri almaz.
func (b *Broker) MarkRead(peerID string, at time.Time) {
	b.mu.Lock()
	if b.okundu == nil {
		b.okundu = map[string]time.Time{}
	}
	if !at.After(b.okundu[peerID]) {
		b.mu.Unlock()
		return
	}
	b.okundu[peerID] = at.UTC()
	b.mu.Unlock()
	b.kaydet()
}

// ReadMarks, konuşma başına okundu zamanlarının bir kopyasıdır.
func (b *Broker) ReadMarks() map[string]time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return maps.Clone(b.okundu)
}

// OkunmamisSayisi, okundu işaretinden sonra gelen mesaj sayısıdır (ana
// menüdeki rozet). Eklentilerin makine mesajları sayılmaz: Özel Chat onları
// göstermediği için okundu da işaretlenemezler.
func (b *Broker) OkunmamisSayisi() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for _, r := range b.history {
		if !r.Outgoing && r.At.After(b.okundu[r.PeerID]) && !protokol.MakineIletisiMi(r.Text) {
			n++
		}
	}
	return n
}
