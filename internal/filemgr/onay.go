package filemgr

// onay.go — gelen dosyanın kullanıcıya sorulması ve aynı aktarımı aynı anda
// yalnızca bir akışın yürütmesi.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/lucian95511/and/pluginapi"
)

const (
	// onaySuresi, yanıtlanmayan bir onay isteğinin reddedilmiş sayıldığı süredir.
	onaySuresi = 30 * time.Second
	// redHatirlama boyunca aynı eşin reddedilen aktarımı yeniden sorulmaz.
	// v1.3.9'a kadarki gönderenler reddedilen dosyayı hemen bir kez daha
	// dener; aynı cihaza iki bağlantısı olan bir gönderen de öyle.
	redHatirlama = 5 * time.Second
	// dinleyiciArasi, uzun yoklama yapan bir eklentinin iki isteği arasındaki
	// boşlukta gelen aktarımın dinleyiciyi bekleyeceği en uzun süredir.
	dinleyiciArasi = 2 * time.Second
	// Aynı anda bekleyebilen onay istekleri: bir eş kullanıcıyı istek
	// yağmuruna tutamaz, bütün eşler birlikte belleği dolduramaz.
	enCokEsOnayi  = 16
	enCokOnay     = 64
	onayKanalBoyu = 16
	// devralmaSuresi, yerini yeni akışa bırakan aktarımın kapanması için
	// tanınan süredir.
	devralmaSuresi = 10 * time.Second
)

// bekleyenOnay, kullanıcının yanıtını bekleyen bir aktarımdır.
type bekleyenOnay struct {
	gonderen peer.ID
	yanit    chan bool
}

// aktifAktarim, parça dosyasına o an yazan akıştır.
type aktifAktarim struct {
	durdur func()
	bitti  chan struct{}
}

// onayIste, aktarımı kullanıcıya sorar ve yanıtı bekler. Onayı gösterecek
// hiçbir eklenti dinlemiyorsa dosya ASLA sessizce kabul edilmez.
//
// Eklentiye verilen kimlik burada rastgele üretilir. Eskiden gönderenin
// seçtiği aktarım kimliğiydi: aynı kimlikle iki aktarım başlatan bir eş,
// birincisi için verilen onayı ikincisine kullandırabiliyordu.
func (b *Broker) onayIste(gonderen peer.ID, tid, ad string, boyut int64) bool {
	red := string(gonderen) + "|" + tid
	b.mu.Lock()
	yakinda := time.Since(b.redler[red]) < redHatirlama
	b.mu.Unlock()
	if yakinda || !b.dinleyiciBekle() {
		return false
	}

	ham := make([]byte, 16)
	_, _ = rand.Read(ham) // hata dönmez (bkz. crypto/rand)
	id := hex.EncodeToString(ham)
	yanit := make(chan bool, 1)
	istek := pluginapi.FileConsentReq{TransferID: id, SenderID: gonderen.String(), Filename: ad, Size: boyut}

	b.mu.Lock()
	esten := 0
	for _, o := range b.consentPend {
		if o.gonderen == gonderen {
			esten++
		}
	}
	if esten >= enCokEsOnayi || len(b.consentPend) >= enCokOnay || !b.onayiDagitKilitli(istek) {
		b.mu.Unlock()
		return false
	}
	b.consentPend[id] = &bekleyenOnay{gonderen: gonderen, yanit: yanit}
	b.mu.Unlock()

	kabul := false
	sure := time.NewTimer(onaySuresi)
	defer sure.Stop()
	select {
	case kabul = <-yanit:
	case <-sure.C:
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.consentPend, id)
	if !kabul {
		simdi := time.Now()
		for k, z := range b.redler {
			if simdi.Sub(z) >= redHatirlama {
				delete(b.redler, k)
			}
		}
		b.redler[red] = simdi
	}
	return kabul
}

// dinleyiciBekle, onayı gösterecek bir eklentinin olup olmadığıdır. Az önce
// dinleyen biri vardıysa iki yoklaması arasındaki boşluk olabilir: kısa
// süre beklenir.
func (b *Broker) dinleyiciBekle() bool {
	durum := func() (varMi, yakinda bool) {
		b.mu.Lock()
		defer b.mu.Unlock()
		return len(b.consentSubs) > 0, !b.lastConsentSub.IsZero() && time.Since(b.lastConsentSub) < 15*time.Second
	}
	varMi, yakinda := durum()
	for son := time.Now().Add(dinleyiciArasi); !varMi && yakinda && time.Now().Before(son); {
		time.Sleep(25 * time.Millisecond)
		varMi, _ = durum()
	}
	return varMi
}

// onayiDagitKilitli, isteği dinleyicilere verir; onay verebilecek hiçbir
// dinleyiciye ulaşmadıysa false döner. b.mu tutulurken çağrılır.
func (b *Broker) onayiDagitKilitli(istek pluginapi.FileConsentReq) bool {
	ulasti := false
	for _, ch := range b.consentSubs {
		select {
		case ch <- istek:
			ulasti = true
		default:
		}
	}
	if !ulasti {
		return false
	}
	for _, ch := range b.consentObservers {
		select {
		case ch <- istek:
		default:
		}
	}
	return true
}

// RespondConsent, kullanıcının yanıtını bekleyen aktarıma iletir; istek
// artık beklemiyorsa bir şey yapmaz.
func (b *Broker) RespondConsent(transferID string, accept bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if o, ok := b.consentPend[transferID]; ok {
		delete(b.consentPend, transferID)
		o.yanit <- accept // tamponlu ve yalnızca bir kez yazılır
	}
}

// ConsentPending, onay isteğinin hâlâ yanıt beklediğidir. Eklenti API'si
// süresi dolmuş ya da başka bir eklentinin yanıtladığı isteği göstermez.
func (b *Broker) ConsentPending(transferID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.consentPend[transferID]
	return ok
}

// yerelKimlik, aktarımın bu düğümdeki adıdır (devam kaydı ve parça dosyası).
// Gönderenin Peer ID'sini de içerir: aktarım kimliğini gönderen seçtiğinden,
// bir eş bir başkasının yarım aktarımına denk gelen bir kimlik seçemesin.
func yerelKimlik(gonderen peer.ID, tid string) string {
	h := sha256.Sum256([]byte(string(gonderen) + "|" + tid))
	return hex.EncodeToString(h[:16])
}

// aktarimiDevral, kimlikli aktarımın tek yürütücüsü olur. Aynı aktarımı
// yürüten eski bir akış varsa kapatılır ve bitmesi beklenir: gönderen,
// alıcının henüz fark etmediği bir kopmadan sonra yeniden bağlanmıştır.
// Eski akış süresinde bitmezse ok false'tur.
func (b *Broker) aktarimiDevral(kimlik string, durdur func()) (birak func(), ok bool) {
	ben := &aktifAktarim{durdur: durdur, bitti: make(chan struct{})}
	sure := time.NewTimer(devralmaSuresi)
	defer sure.Stop()
	for {
		b.mu.Lock()
		onceki := b.aktif[kimlik]
		if onceki == nil {
			b.aktif[kimlik] = ben
			b.mu.Unlock()
			return func() {
				b.mu.Lock()
				delete(b.aktif, kimlik)
				b.mu.Unlock()
				close(ben.bitti)
			}, true
		}
		b.mu.Unlock()
		onceki.durdur()
		select {
		case <-onceki.bitti:
		case <-sure.C:
			return nil, false
		}
	}
}
