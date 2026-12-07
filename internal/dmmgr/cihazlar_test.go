package dmmgr

// cihazlar_test.go — aynı kimliğin birden çok cihazda açık olduğu durum.
// AND'de Peer ID kimlik anahtarından türer: aynı hesapla açık bilgisayar ve
// telefon ağda aynı eştir. Gönderenin o eşe her bağlantısı başka bir cihaza
// gidebilir; özel mesaj hepsine ulaşmalı, aynı cihaz onu bir kez kaydetmeli.

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	libp2pnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/pluginapi"
)

// kimlikliDugum, verilen kimlikle loopback'te dinleyen bir düğüm kurar.
func kimlikliDugum(t *testing.T, id *stdcrypto.Identity) *network.Node {
	t.Helper()
	node, err := network.New(id, nil, "/ip4/127.0.0.1/tcp/0")
	if err != nil {
		t.Fatalf("network.New: %v", err)
	}
	t.Cleanup(func() { _ = node.Close() })
	return node
}

func baglantiBekle(t *testing.T, n *network.Node, p peer.ID, adet int) {
	t.Helper()
	son := time.Now().Add(10 * time.Second)
	for len(n.Host.Network().ConnsToPeer(p)) < adet {
		if time.Now().After(son) {
			t.Fatalf("%s'ye %d bağlantı beklenirdi; %d var", p, adet, len(n.Host.Network().ConnsToPeer(p)))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func gelenSayisi(b *Broker, metin string) int {
	n := 0
	for _, r := range b.History() {
		if !r.Outgoing && r.Text == metin {
			n++
		}
	}
	return n
}

func gelenBekle(t *testing.T, b *Broker, metin, kim string) {
	t.Helper()
	son := time.Now().Add(10 * time.Second)
	for gelenSayisi(b, metin) == 0 {
		if time.Now().After(son) {
			t.Fatalf("%s mesajı almadı", kim)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// ikiBaglantiliCift, gönderenin alıcıya biri röle üzerinden (sınırlı), biri
// doğrudan iki bağlantısı olan bir çift kurar: delik açma sonrasında röle
// bağlantısı kapanana dek gerçekte de böyledir.
func ikiBaglantiliCift(t *testing.T) (gonderen, alici *network.Node) {
	t.Helper()
	role := testRolesi(t)
	alici = roleArkasindakiDugum(t, role)
	gonderen = newTestNode(t)
	roleUzerindenBagla(t, gonderen, alici, role)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Röle bağlantısı varken doğrudan çevirmeyi delik açmanın yaptığı gibi zorla.
	dogrudan := libp2pnet.WithForceDirectDial(ctx, "test")
	if err := gonderen.Host.Connect(dogrudan, peer.AddrInfo{ID: alici.Host.ID(), Addrs: alici.Host.Network().ListenAddresses()}); err != nil {
		t.Fatalf("doğrudan bağlantı: %v", err)
	}
	baglantiBekle(t, gonderen, alici.Host.ID(), 2)
	return gonderen, alici
}

// Aynı hesap bilgisayarda ve telefonda açıkken gönderenin iki bağlantısı
// iki ayrı cihaza gider; mesaj ikisine de ulaşmalı. Eskiden libp2p tek bir
// bağlantı seçtiği için mesaj yalnızca birine (çoğu zaman telefona) düşüyor,
// bilgisayar hiç görmüyordu.
func TestSendDM_AyniKimlikliHerCihazaUlasir(t *testing.T) {
	gonderen := newTestNode(t)
	kimlik, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	bilgisayar := kimlikliDugum(t, kimlik)
	telefon := kimlikliDugum(t, kimlik)
	hesap := bilgisayar.Host.ID()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := gonderen.Host.Connect(ctx, peer.AddrInfo{ID: hesap, Addrs: bilgisayar.Host.Addrs()}); err != nil {
		t.Fatalf("bilgisayara bağlanılamadı: %v", err)
	}
	if err := telefon.Host.Connect(ctx, peer.AddrInfo{ID: gonderen.Host.ID(), Addrs: gonderen.Host.Addrs()}); err != nil {
		t.Fatalf("telefon gönderene bağlanamadı: %v", err)
	}
	baglantiBekle(t, gonderen, hesap, 2)

	bGonderen := New(gonderen)
	bBilgisayar := New(bilgisayar)
	bTelefon := New(telefon)

	if err := bGonderen.SendDM(ctx, hesap.String(), "Ayşe", "iki cihaza da"); err != nil {
		t.Fatalf("SendDM: %v", err)
	}
	gelenBekle(t, bBilgisayar, "iki cihaza da", "bilgisayar")
	gelenBekle(t, bTelefon, "iki cihaza da", "telefon")
}

// Gönderenin aynı cihaza iki bağlantısı olabilir (bkz. ikiBaglantiliCift).
// Mesaj iki bağlantıdan da gider ama cihaz onu bir kez kaydeder ve
// eklentilere bir kez iletir.
func TestSendDM_AyniCihazaIkiBaglantidanBirKezKaydedilir(t *testing.T) {
	gonderen, alici := ikiBaglantiliCift(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	bGonderen := New(gonderen)
	bAlici := New(alici)
	ch := bAlici.Subscribe()
	defer bAlici.Unsubscribe(ch)

	if err := bGonderen.SendDM(ctx, alici.Host.ID().String(), "Ayşe", "bir kez"); err != nil {
		t.Fatalf("SendDM: %v", err)
	}
	gelenBekle(t, bAlici, "bir kez", "alıcı")
	time.Sleep(300 * time.Millisecond) // varsa ikinci kopyanın gelmesine fırsat ver
	if n := gelenSayisi(bAlici, "bir kez"); n != 1 {
		t.Fatalf("mesaj geçmişe %d kez yazıldı; 1 beklenirdi", n)
	}
	<-ch
	select {
	case m := <-ch:
		t.Fatalf("mesaj eklentilere ikinci kez iletildi: %+v", m)
	default:
	}
}

// Yeniden gönderilen (ör. giden kutusundan tekrar denenen) aynı paket,
// alıcıda ikinci bir mesaj olarak görünmez.
func TestSendDM_AyniPaketIkinciKezKaydedilmez(t *testing.T) {
	gonderen, alici := connectedPair(t)
	bGonderen := New(gonderen)
	bAlici := New(alici)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	at := time.Now().UTC()
	for range 2 {
		if err := bGonderen.gonder(ctx, alici.Host.ID(), dmPacket{ID: "a1b2c3d4e5f60718", From: "Ayşe", Text: "tekrar", At: at}); err != nil {
			t.Fatalf("gonder: %v", err)
		}
	}
	gelenBekle(t, bAlici, "tekrar", "alıcı")
	time.Sleep(300 * time.Millisecond)
	if n := gelenSayisi(bAlici, "tekrar"); n != 1 {
		t.Fatalf("aynı paket %d kez kaydedildi; 1 beklenirdi", n)
	}
	// Kimliksiz (eski sürümden gelen) paketler ayıklanmaz: her biri ayrı mesajdır.
	for range 2 {
		if err := bGonderen.gonder(ctx, alici.Host.ID(), dmPacket{From: "Ayşe", Text: "eski", At: at}); err != nil {
			t.Fatalf("gonder: %v", err)
		}
	}
	son := time.Now().Add(10 * time.Second)
	for gelenSayisi(bAlici, "eski") < 2 {
		if time.Now().After(son) {
			t.Fatalf("kimliksiz iki paketten %d tanesi kaydedildi", gelenSayisi(bAlici, "eski"))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Yalnızca eski protokolü (/and/dm/1.0.0) bilen bir alıcı yinelenenleri
// ayıklayamaz: ona iki bağlantı olsa da mesaj tek kez gönderilir.
func TestSendDM_EskiAliciyaTekKezGider(t *testing.T) {
	gonderen, alici := ikiBaglantiliCift(t)
	var gelen atomic.Int32
	alici.Host.SetStreamHandler(pluginapi.DMProtocol, func(s libp2pnet.Stream) {
		defer s.Close()
		var pkt dmPacket
		if json.NewDecoder(s).Decode(&pkt) == nil && pkt.Text != "" {
			gelen.Add(1)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := New(gonderen).SendDM(ctx, alici.Host.ID().String(), "Ayşe", "eski alıcı"); err != nil {
		t.Fatalf("SendDM: %v", err)
	}
	son := time.Now().Add(10 * time.Second)
	for gelen.Load() == 0 && time.Now().Before(son) {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond)
	if n := gelen.Load(); n != 1 {
		t.Fatalf("eski alıcı mesajı %d kez aldı; 1 beklenirdi", n)
	}
}

// Tek bağlantıda eski bir alıcıya gönderim eskisi gibi çalışır.
func TestSendDM_EskiAliciTekBaglanti(t *testing.T) {
	gonderen, alici := connectedPair(t)
	gelen := make(chan string, 1)
	alici.Host.SetStreamHandler(pluginapi.DMProtocol, func(s libp2pnet.Stream) {
		defer s.Close()
		var pkt dmPacket
		if json.NewDecoder(s).Decode(&pkt) == nil {
			gelen <- pkt.Text
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := New(gonderen).SendDM(ctx, alici.Host.ID().String(), "Ayşe", "merhaba"); err != nil {
		t.Fatalf("SendDM: %v", err)
	}
	select {
	case m := <-gelen:
		if m != "merhaba" {
			t.Fatalf("gelen %q", m)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("eski alıcı mesajı almadı")
	}
}
