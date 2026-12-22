package filemgr

// saglamlik_test.go — dosya aktarımının güvenilmeyen bir eşe, kopan
// bağlantılara ve yarım kalan aktarımlara karşı davranışı. Çoğu test karşı
// tarafı ham akışla oynar: protokol baytları gerçek, SendFile'ın kurduğu
// kolaylıklar yok.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/control"
	"github.com/libp2p/go-libp2p/core/host"
	libp2pnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"

	"github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/pluginapi"
)

// hamAktarim, a'dan b'ye bir dosya akışı açıp yalnızca INIT yazar.
func hamAktarim(t *testing.T, a, b *network.Node, tid, ad string, boyut int64, parca uint32) libp2pnet.Stream {
	t.Helper()
	ctx, iptal := context.WithTimeout(context.Background(), 10*time.Second)
	defer iptal()
	s, err := a.Host.NewStream(ctx, b.Host.ID(), pluginapi.FileProtocol)
	if err != nil {
		t.Fatalf("akış açılamadı: %v", err)
	}
	t.Cleanup(func() { _ = s.Reset() })
	_ = s.SetDeadline(time.Now().Add(20 * time.Second))
	if err := writeINIT(s, tid, ad, boyut, chunkBytes, parca, time.Now().UTC()); err != nil {
		t.Fatalf("INIT yazılamadı: %v", err)
	}
	return s
}

func onayBekle(t *testing.T, ch chan pluginapi.FileConsentReq) pluginapi.FileConsentReq {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(10 * time.Second):
		t.Fatal("onay isteği gelmedi")
		return pluginapi.FileConsentReq{}
	}
}

func desenliVeri(n int, tohum byte) []byte {
	d := make([]byte, n)
	for i := range d {
		d[i] = byte(i*31+(i>>8)*17) ^ tohum
	}
	return d
}

func dosyaYaz(t *testing.T, yol string, veri []byte) {
	t.Helper()
	if err := os.WriteFile(yol, veri, 0o600); err != nil {
		t.Fatal(err)
	}
}

// Aktarım kimliğini gönderen seçer. Kötü niyetli bir eş aynı kimlikle iki
// aktarım başlatıp kullanıcının "foto.jpg" onayını "zararli.exe"ye
// kullandıramamalı.
func TestOnay_AyniKimlikliAktarimaGecmez(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	b := New(nodeB, t.TempDir())
	onaylar := b.SubscribeConsent()
	defer b.UnsubscribeConsent(onaylar)

	tid := makeTransferID("x", "y", 1, time.Time{})
	masum := hamAktarim(t, nodeA, nodeB, tid, "foto.jpg", 10, 1)
	r1 := onayBekle(t, onaylar)
	zararli := hamAktarim(t, nodeA, nodeB, tid, "zararli.exe", 20, 1)
	r2 := onayBekle(t, onaylar)
	if r1.Filename != "foto.jpg" || r2.Filename != "zararli.exe" {
		t.Fatalf("beklenmeyen istek sırası: %+v, %+v", r1, r2)
	}

	b.RespondConsent(r1.TransferID, true)
	_ = masum.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := readRESUME(masum); err != nil {
		t.Errorf("onaylanan aktarım başlamadı: %v", err)
	}
	_ = zararli.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := readRESUME(zararli); err == nil {
		t.Error("onaylanmayan aktarım başka bir dosyanın onayıyla başladı")
	}
}

// Reddedilen dosya aynı gönderim içinde ikinci kez sorulmamalı.
func TestOnay_ReddedilenDosyaYenidenSorulmaz(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	a, b := New(nodeA, t.TempDir()), New(nodeB, t.TempDir())
	onaylar := b.SubscribeConsent()
	defer b.UnsubscribeConsent(onaylar)
	sayi := make(chan int, 1)
	bitti := make(chan struct{})
	go func() {
		n := 0
		for {
			select {
			case r := <-onaylar:
				n++
				b.RespondConsent(r.TransferID, false)
			case <-bitti:
				sayi <- n
				return
			}
		}
	}()

	kaynak := filepath.Join(t.TempDir(), "a.txt")
	dosyaYaz(t, kaynak, []byte("merhaba"))
	ctx, iptal := context.WithTimeout(context.Background(), 20*time.Second)
	defer iptal()
	if err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak); err == nil {
		t.Error("reddedilen gönderim hata döndürmeli")
	}
	close(bitti)
	if n := <-sayi; n != 1 {
		t.Fatalf("kullanıcıya %d kez soruldu, beklenen 1", n)
	}
}

// v1.3.9 ve öncesi gönderenler reddedilen dosyayı hemen bir kez daha dener;
// alıcı onu kullanıcıya yeniden sormadan reddeder.
func TestOnay_EskiGonderenRedSonrasiHemenSoramaz(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	b := New(nodeB, t.TempDir())
	onaylar := b.SubscribeConsent()
	defer b.UnsubscribeConsent(onaylar)

	tid := makeTransferID("x", "a.txt", 10, time.Time{})
	s1 := hamAktarim(t, nodeA, nodeB, tid, "a.txt", 10, 1)
	b.RespondConsent(onayBekle(t, onaylar).TransferID, false)
	if _, err := readRESUME(s1); err == nil {
		t.Fatal("reddedilen aktarım başladı")
	}
	s2 := hamAktarim(t, nodeA, nodeB, tid, "a.txt", 10, 1)
	_ = s2.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := readRESUME(s2); !errors.Is(err, io.EOF) {
		t.Errorf("yinelenen istek hemen reddedilmeli, dönen: %v", err)
	}
	select {
	case r := <-onaylar:
		t.Fatalf("kullanıcıya yeniden soruldu: %+v", r)
	default:
	}
}

// Alınan dosyalar da kayıt dizinine gelir ve adlarını gönderen seçer.
// "<kimlik>.state" adıyla gönderilen bir dosya, devam kaydı sanılıp
// aktarımın başka bir yola yazmasına (ya da oradaki dosyayı silmesine) yol
// açmamalı.
func TestDevamKaydi_DisaridanYolGosteremez(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	dizin := t.TempDir()
	b := New(nodeB, dizin)
	onaylar := b.SubscribeConsent()
	defer b.UnsubscribeConsent(onaylar)

	kurban := filepath.Join(t.TempDir(), "onemli.txt")
	asil := desenliVeri(chunkBytes, 7)
	dosyaYaz(t, kurban, asil)

	const boyut = int64(chunkBytes) + 5
	tid := makeTransferID("x", "belge.bin", boyut, time.Time{})
	sahte, _ := json.Marshal(map[string]any{
		"transfer_id": tid, "filename": "belge.bin", "total_size": boyut, "chunk_size": chunkBytes,
		"total_chunks": 2, "next_chunk": 1, "part_path": kurban, "sender_name": nodeA.Host.ID().String(),
	})
	dosyaYaz(t, filepath.Join(dizin, tid+".state"), sahte)

	s := hamAktarim(t, nodeA, nodeB, tid, "belge.bin", boyut, 2)
	b.RespondConsent(onayBekle(t, onaylar).TransferID, true)
	siradaki, err := readRESUME(s)
	if err != nil {
		t.Fatal(err)
	}
	if siradaki != 0 {
		t.Errorf("sahte devam kaydı kabul edildi (sıradaki parça %d)", siradaki)
	}
	veri := desenliVeri(int(boyut), 99)
	for i := siradaki; i < 2; i++ {
		son := min(int(i+1)*chunkBytes, len(veri))
		if err := writeCHUNK(s, i, veri[int(i)*chunkBytes:son]); err != nil {
			t.Fatal(err)
		}
		if _, err := readACK(s); err != nil {
			t.Fatal(err)
		}
	}
	_ = writeDONE(s)
	_ = s.CloseWrite()
	_, _ = io.ReadAll(s)
	got, err := os.ReadFile(kurban)
	if err != nil {
		t.Fatalf("aktarım dizin dışındaki dosyayı taşıdı ya da sildi: %v", err)
	}
	if !bytes.Equal(got, asil) {
		t.Fatal("aktarım dizin dışındaki dosyanın üzerine yazdı")
	}
}

// yarimBirak, dosyayı göndermeye başlar ve alıcıda en az bir parça
// birikince bağlantıyı koparır; sonra yeniden bağlanır.
func yarimBirak(t *testing.T, a *Broker, nodeA, nodeB *network.Node, kaynak string) {
	t.Helper()
	a.rateKBPS = 2048 // parça başına ~250 ms: koparmaya zaman kalsın
	ctx, iptal := context.WithTimeout(context.Background(), 30*time.Second)
	defer iptal()
	sonuc := make(chan error, 1)
	go func() { sonuc <- a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak) }()
	time.Sleep(900 * time.Millisecond)
	_ = nodeA.Host.Network().ClosePeer(nodeB.Host.ID())
	if err := <-sonuc; err == nil {
		t.Fatal("bağlantı koptuğu halde gönderim başarılı sayıldı")
	}
	a.rateKBPS = 0
	time.Sleep(300 * time.Millisecond) // alıcı ilerlemeyi yazsın
	if err := nodeA.Host.Connect(ctx, peer.AddrInfo{ID: nodeB.Host.ID(), Addrs: nodeB.Host.Addrs()}); err != nil {
		t.Fatal(err)
	}
}

func otomatikOnay(t *testing.T, b *Broker) chan pluginapi.FileMsg {
	t.Helper()
	onaylar := b.SubscribeConsent()
	gelen := b.Subscribe()
	go func() {
		for r := range onaylar {
			b.RespondConsent(r.TransferID, true)
		}
	}()
	t.Cleanup(func() { b.UnsubscribeConsent(onaylar); b.Unsubscribe(gelen) })
	return gelen
}

func gelenDosya(t *testing.T, gelen chan pluginapi.FileMsg) []byte {
	t.Helper()
	select {
	case m := <-gelen:
		veri, err := os.ReadFile(m.SavePath)
		if err != nil {
			t.Fatal(err)
		}
		return veri
	case <-time.After(15 * time.Second):
		t.Fatal("dosya ulaşmadı")
		return nil
	}
}

// Yarım kalan aktarımdan sonra gönderen dosyayı (boyutu aynı kalarak)
// değiştirirse alıcı eski ve yeni içeriğin karışımını almamalı.
func TestSendFile_DegisenDosyaEskisiyleKarismaz(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	a, b := New(nodeA, t.TempDir()), New(nodeB, t.TempDir())
	gelen := otomatikOnay(t, b)
	kaynak := filepath.Join(t.TempDir(), "rapor.bin")
	dosyaYaz(t, kaynak, desenliVeri(8*chunkBytes, 0))
	yarimBirak(t, a, nodeA, nodeB, kaynak)

	yeni := desenliVeri(8*chunkBytes, 0xAA)
	dosyaYaz(t, kaynak, yeni)
	ctx, iptal := context.WithTimeout(context.Background(), 30*time.Second)
	defer iptal()
	if err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gelenDosya(t, gelen), yeni) {
		t.Fatal("alınan dosya eski ve yeni içeriğin karışımı")
	}
}

// Değişmeyen dosya kaldığı yerden sürer ve bozulmadan tamamlanır.
func TestSendFile_KopanAktarimSurer(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	a, b := New(nodeA, t.TempDir()), New(nodeB, t.TempDir())
	gelen := otomatikOnay(t, b)
	kaynak := filepath.Join(t.TempDir(), "rapor.bin")
	veri := desenliVeri(8*chunkBytes+77, 3)
	dosyaYaz(t, kaynak, veri)
	yarimBirak(t, a, nodeA, nodeB, kaynak)

	ctx, iptal := context.WithTimeout(context.Background(), 30*time.Second)
	defer iptal()
	if err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gelenDosya(t, gelen), veri) {
		t.Fatal("sürdürülen aktarım dosyayı bozdu")
	}
}

// Gönderen, alıcının "bitti"den sonra dosyayı kaydedemediğini öğrenmeli;
// yoksa kullanıcı ulaşmamış bir dosyayı gönderilmiş sanır.
func TestSendFile_AliciKaydedemezseHata(t *testing.T) {
	for ad, kapat := range map[string]func(libp2pnet.Stream){
		"kaydedemedi": func(s libp2pnet.Stream) { _ = s.Reset() },
		"kaydetti":    func(s libp2pnet.Stream) { _ = s.Close() },
	} {
		t.Run(ad, func(t *testing.T) {
			nodeA, nodeB := connectedPair(t)
			nodeB.Host.SetStreamHandler(pluginapi.FileProtocol, func(s libp2pnet.Stream) {
				if _, _, _, _, _, _, err := readINIT(s); err != nil {
					_ = s.Reset()
					return
				}
				_ = writeRESUME(s, 0)
				for {
					tip, err := readByte(s)
					if err != nil || tip == msgDONE {
						kapat(s)
						return
					}
					idx, _, _ := readCHUNKBody(s)
					_ = writeACK(s, idx)
				}
			})
			kaynak := filepath.Join(t.TempDir(), "a.bin")
			dosyaYaz(t, kaynak, desenliVeri(2*chunkBytes, 1))
			ctx, iptal := context.WithTimeout(context.Background(), 20*time.Second)
			defer iptal()
			err := New(nodeA, t.TempDir()).SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak)
			if (err != nil) != (ad == "kaydedemedi") {
				t.Fatalf("SendFile hatası = %v", err)
			}
		})
	}
}

// Alıcı eksik bir dosya için "bitti" alırsa akışı sıfırlar: temiz kapanış
// "dosya kaydedildi" demektir.
func TestHandleStream_EksikDosyadaAkisSifirlanir(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	b := New(nodeB, t.TempDir())
	otomatikOnay(t, b)
	s := hamAktarim(t, nodeA, nodeB, makeTransferID("x", "a", 2, time.Time{}), "a.bin", 2*chunkBytes, 2)
	if _, err := readRESUME(s); err != nil {
		t.Fatal(err)
	}
	if err := writeCHUNK(s, 0, make([]byte, chunkBytes)); err != nil {
		t.Fatal(err)
	}
	if _, err := readACK(s); err != nil {
		t.Fatal(err)
	}
	_ = writeDONE(s)
	_ = s.CloseWrite()
	if _, err := readByte(s); err == nil || errors.Is(err, io.EOF) {
		t.Fatalf("eksik dosyada akış sıfırlanmalı, dönen: %v", err)
	}
}

// Çağıran vazgeçince gönderim hemen durur.
func TestSendFile_IptalEdilinceDurur(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	a, b := New(nodeA, t.TempDir()), New(nodeB, t.TempDir())
	otomatikOnay(t, b)
	kaynak := filepath.Join(t.TempDir(), "a.bin")
	dosyaYaz(t, kaynak, desenliVeri(16*chunkBytes, 1))
	a.rateKBPS = 512 // tamamı ~16 sn sürerdi
	ctx, iptal := context.WithCancel(context.Background())
	time.AfterFunc(700*time.Millisecond, iptal)
	basla := time.Now()
	err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("hata = %v, beklenen context.Canceled", err)
	}
	if g := time.Since(basla); g > 5*time.Second {
		t.Fatalf("iptal %v sonra etkili oldu", g)
	}
}

// Kopan bağlantıyı alıcı henüz fark etmemişken gönderen yeniden bağlanırsa
// yeni akış aktarımı devralır; iki akış aynı parça dosyasına yazmaz.
func TestAyniAktarim_YeniAkisDevralir(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	b := New(nodeB, t.TempDir())
	otomatikOnay(t, b)
	const boyut = 3 * chunkBytes
	tid := makeTransferID("x", "a.bin", boyut, time.Time{})
	s1 := hamAktarim(t, nodeA, nodeB, tid, "a.bin", boyut, 3)
	if _, err := readRESUME(s1); err != nil {
		t.Fatal(err)
	}
	if err := writeCHUNK(s1, 0, make([]byte, chunkBytes)); err != nil {
		t.Fatal(err)
	}
	if _, err := readACK(s1); err != nil {
		t.Fatal(err)
	}

	s2 := hamAktarim(t, nodeA, nodeB, tid, "a.bin", boyut, 3)
	siradaki, err := readRESUME(s2)
	if err != nil {
		t.Fatal(err)
	}
	if siradaki != 1 {
		t.Errorf("devralan akış %d. parçadan başladı, beklenen 1", siradaki)
	}
	_ = s1.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := readByte(s1); err == nil || os.IsTimeout(err) {
		t.Errorf("eski akış kapatılmalıydı: %v", err)
	}
}

// Kayıt dizininde yarım aktarım izi, alınan dosyaların yanında durmaz.
func TestYarimAktarim_AyriDizinde(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	dizin := t.TempDir()
	b := New(nodeB, dizin)
	otomatikOnay(t, b)
	s := hamAktarim(t, nodeA, nodeB, makeTransferID("x", "a", 3, time.Time{}), "a.bin", 2*chunkBytes, 2)
	if _, err := readRESUME(s); err != nil {
		t.Fatal(err)
	}
	girdiler, err := os.ReadDir(dizin)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range girdiler {
		if !g.IsDir() {
			t.Errorf("kayıt dizininde yarım dosya: %s", g.Name())
		}
	}
}

// ─── Röle ────────────────────────────────────────────────────────────────────

func testRolesi(t *testing.T) host.Host {
	t.Helper()
	h, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"),
		libp2p.DisableRelay(),
		libp2p.EnableRelayService(), // varsayılan sınır: yön başına 128 KiB
		libp2p.ForceReachabilityPublic(),
		libp2p.AddrsFactory(func(adr []ma.Multiaddr) []ma.Multiaddr {
			out := make([]ma.Multiaddr, 0, len(adr))
			for _, a := range adr {
				if s := a.String(); strings.HasPrefix(s, "/ip4/127.0.0.1/") {
					a = ma.StringCast("/dns/libp2p.internal" + strings.TrimPrefix(s, "/ip4/127.0.0.1"))
				}
				out = append(out, a)
			}
			return out
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// yalnizRole, röle dışındaki bağlantıları engelleyen bir süzgeçtir (iki
// tarafı da delik açılamayan NAT'ın arkasındaki düğümler).
type yalnizRole struct{ role peer.ID }

func (yalnizRole) InterceptPeerDial(peer.ID) bool { return true }
func (y yalnizRole) InterceptAddrDial(p peer.ID, a ma.Multiaddr) bool {
	return p == y.role || strings.Contains(a.String(), "p2p-circuit")
}
func (yalnizRole) InterceptAccept(libp2pnet.ConnMultiaddrs) bool { return true }
func (y yalnizRole) InterceptSecured(_ libp2pnet.Direction, p peer.ID, c libp2pnet.ConnMultiaddrs) bool {
	return p == y.role || strings.Contains(c.RemoteMultiaddr().String(), "p2p-circuit")
}
func (yalnizRole) InterceptUpgraded(libp2pnet.Conn) (bool, control.DisconnectReason) { return true, 0 }

// roleliCift, birbirine yalnızca röle üzerinden bağlı iki düğüm kurar.
// dogrudanAcik değilse a, b'ye doğrudan bağlanamaz.
func roleliCift(t *testing.T, dogrudanAcik bool) (a, b *network.Node) {
	t.Helper()
	role := testRolesi(t)
	id, err := crypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	b, err = network.Yeni(id, network.Secenekler{
		DinlemeAdresleri: []string{"/ip4/127.0.0.1/tcp/0"},
		Libp2p: []libp2p.Option{
			libp2p.ForceReachabilityPrivate(),
			libp2p.EnableAutoRelayWithStaticRelays([]peer.AddrInfo{{ID: role.ID(), Addrs: role.Network().ListenAddresses()}}),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })
	son := time.Now().Add(15 * time.Second)
	for !slices.ContainsFunc(b.Host.Addrs(), func(m ma.Multiaddr) bool { return strings.Contains(m.String(), "p2p-circuit") }) {
		if time.Now().After(son) {
			t.Fatal("röleden yer ayırtılamadı")
		}
		time.Sleep(20 * time.Millisecond)
	}
	aKimlik, err := crypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	ayar := network.Secenekler{DinlemeAdresleri: []string{"/ip4/127.0.0.1/tcp/0"}}
	if !dogrudanAcik {
		ayar.Gater = yalnizRole{role.ID()}
	}
	if a, err = network.Yeni(aKimlik, ayar); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Close() })
	ctx, iptal := context.WithTimeout(context.Background(), 10*time.Second)
	defer iptal()
	yerel := role.Network().ListenAddresses()[0]
	if err := a.Host.Connect(ctx, peer.AddrInfo{ID: role.ID(), Addrs: []ma.Multiaddr{yerel}}); err != nil {
		t.Fatal(err)
	}
	devre := yerel.Encapsulate(ma.StringCast("/p2p/" + role.ID().String() + "/p2p-circuit"))
	if err := a.Host.Connect(ctx, peer.AddrInfo{ID: b.Host.ID(), Addrs: []ma.Multiaddr{devre}}); err != nil {
		t.Fatal(err)
	}
	if c := a.Host.Network().Connectedness(b.Host.ID()); c != libp2pnet.Limited {
		t.Fatalf("bağlantı türü %v; sınırlı olmalı", c)
	}
	return a, b
}

// Röleler bir bağlantıdan en fazla belli miktarda veri geçirir. Küçük dosya
// geçer; sığmayacak dosya için kullanıcı boşuna onaya çağrılmaz ve (özel
// mesajların da kullandığı) bağlantı tüketilmez.
func TestSendFile_RoleSiniri(t *testing.T) {
	nodeA, nodeB := roleliCift(t, false)
	a, b := New(nodeA, t.TempDir()), New(nodeB, t.TempDir())
	onaylar := b.SubscribeConsent()
	ctx, iptal := context.WithTimeout(context.Background(), 20*time.Second)
	defer iptal()

	buyuk := filepath.Join(t.TempDir(), "buyuk.bin")
	dosyaYaz(t, buyuk, desenliVeri(1<<20, 1))
	if err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", buyuk); !errors.Is(err, ErrRoleSiniri) {
		t.Fatalf("hata = %v, beklenen ErrRoleSiniri", err)
	}
	if len(onaylar) != 0 {
		t.Fatalf("sığmayacak dosya için onay istendi: %+v", <-onaylar)
	}
	b.UnsubscribeConsent(onaylar)

	gelen := otomatikOnay(t, b)
	kucuk := filepath.Join(t.TempDir(), "kucuk.bin")
	veri := desenliVeri(20<<10, 2)
	dosyaYaz(t, kucuk, veri)
	if err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kucuk); err != nil {
		t.Fatalf("küçük dosya röleden geçmeli: %v", err)
	}
	if !bytes.Equal(gelenDosya(t, gelen), veri) {
		t.Fatal("röleden gelen dosya bozuk")
	}
}

// Yalnızca röle bağlantısı açıkken doğrudan bir yol da varsa büyük dosya
// için o yol açılır.
func TestSendFile_RoleyeSigmayanDogrudanGider(t *testing.T) {
	nodeA, nodeB := roleliCift(t, true)
	a, b := New(nodeA, t.TempDir()), New(nodeB, t.TempDir())
	nodeA.Host.Peerstore().AddAddrs(nodeB.Host.ID(), nodeB.Host.Network().ListenAddresses(), time.Minute)
	gelen := otomatikOnay(t, b)
	kaynak := filepath.Join(t.TempDir(), "buyuk.bin")
	veri := desenliVeri(1<<20, 1)
	dosyaYaz(t, kaynak, veri)
	ctx, iptal := context.WithTimeout(context.Background(), 20*time.Second)
	defer iptal()
	if err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gelenDosya(t, gelen), veri) {
		t.Fatal("gelen dosya bozuk")
	}
}

// ─── Yarım aktarımlar ────────────────────────────────────────────────────────

// Bütün parçalar gelmiş ama "bitti" ulaşmadan bağlantı kopmuşsa sonraki
// gönderim dosyayı tamamlar. Eskiden gönderen hemen başarılı sayıyor, dosya
// alıcıda hiç tamamlanmıyordu.
func TestSendFile_YalnizcaBittiEksikse(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	a, b := New(nodeA, t.TempDir()), New(nodeB, t.TempDir())
	gelen := otomatikOnay(t, b)
	kaynak := filepath.Join(t.TempDir(), "a.bin")
	veri := desenliVeri(2*chunkBytes+9, 5)
	dosyaYaz(t, kaynak, veri)
	bilgi, err := os.Stat(kaynak)
	if err != nil {
		t.Fatal(err)
	}
	tid := makeTransferID("ayse", "a.bin", bilgi.Size(), bilgi.ModTime())
	s := hamAktarim(t, nodeA, nodeB, tid, "a.bin", bilgi.Size(), 3)
	if _, err := readRESUME(s); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		if err := writeCHUNK(s, uint32(i), veri[i*chunkBytes:min((i+1)*chunkBytes, len(veri))]); err != nil {
			t.Fatal(err)
		}
		if _, err := readACK(s); err != nil {
			t.Fatal(err)
		}
	}
	_ = s.Reset()

	// Eski gönderenler istenecek parça yoksa "bitti" demez: alıcı son
	// parçayı yeniden istemeli.
	s = hamAktarim(t, nodeA, nodeB, tid, "a.bin", bilgi.Size(), 3)
	if siradaki, err := readRESUME(s); err != nil || siradaki != 2 {
		t.Fatalf("devam noktası = %d, %v; beklenen 2", siradaki, err)
	}
	_ = s.Reset()

	ctx, iptal := context.WithTimeout(context.Background(), 20*time.Second)
	defer iptal()
	if err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gelenDosya(t, gelen), veri) {
		t.Fatal("dosya bozuk")
	}
}

// Okunurken değişen dosya tamamlanmış sayılmaz.
func TestSendFile_GonderilirkenDegisenDosya(t *testing.T) {
	nodeA, nodeB := connectedPair(t)
	a, b := New(nodeA, t.TempDir()), New(nodeB, t.TempDir())
	gelen := otomatikOnay(t, b)
	kaynak := filepath.Join(t.TempDir(), "a.bin")
	dosyaYaz(t, kaynak, desenliVeri(4*chunkBytes, 5))
	a.rateKBPS = 2048
	time.AfterFunc(400*time.Millisecond, func() {
		_ = os.Chtimes(kaynak, time.Now(), time.Now().Add(time.Hour))
	})
	ctx, iptal := context.WithTimeout(context.Background(), 20*time.Second)
	defer iptal()
	if err := a.SendFile(ctx, nodeB.Host.ID().String(), "ayse", kaynak); !errors.Is(err, ErrDosyaDegisti) {
		t.Fatalf("hata = %v, beklenen ErrDosyaDegisti", err)
	}
	time.Sleep(200 * time.Millisecond)
	if len(gelen) != 0 {
		t.Fatal("değişen dosya alıcıda tamamlandı")
	}
}

// Aynı anda biten aynı adlı aktarımlar birbirinin üzerine yazmaz.
func TestUniquePath_EszamanliAdlarAyri(t *testing.T) {
	b := &Broker{saveDir: t.TempDir()}
	const n = 32
	yollar := make(chan string, n)
	for range n {
		go func() {
			yol, err := b.uniquePath("foto.jpg")
			if err != nil {
				t.Error(err)
			}
			yollar <- yol
		}()
	}
	gorulen := map[string]bool{}
	for range n {
		yol := <-yollar
		if gorulen[yol] {
			t.Fatalf("aynı ad iki aktarıma verildi: %s", yol)
		}
		gorulen[yol] = true
	}
}

func TestEskiYarimlarSilinir(t *testing.T) {
	b := &Broker{saveDir: t.TempDir()}
	if err := os.MkdirAll(b.yarimDizini(), 0o700); err != nil {
		t.Fatal(err)
	}
	eskiZaman := time.Now().Add(-yarimOmru - time.Hour)
	const x, y, z = "0123456789abcdef0123456789abcdef", "1123456789abcdef0123456789abcdef", "2123456789abcdef0123456789abcdef"
	kayit := func(kimlik string) []byte {
		raw, _ := json.Marshal(recvState{TransferID: kimlik})
		return raw
	}
	for _, d := range []struct {
		yol     string
		veri    []byte
		eski    bool
		kalmali bool
	}{
		{b.partPath(x), []byte("p"), true, false},
		{b.statePath(x), kayit(x), true, false},
		{b.partPath(y), []byte("p"), false, true},
		{b.statePath(y), kayit(y), false, true},
		// v1.3.9'a kadarki yerleşim: yalnızca gerçek devam kaydı silinir.
		{filepath.Join(b.saveDir, x+".state"), kayit(x), true, false},
		{filepath.Join(b.saveDir, x+".part"), []byte("p"), true, false},
		{filepath.Join(b.saveDir, z+".state"), []byte("kullanıcının dosyası"), true, true},
		{filepath.Join(b.saveDir, z+".part"), []byte("kullanıcının dosyası"), true, true},
		{filepath.Join(b.saveDir, "tatil.jpg"), []byte("j"), true, true},
	} {
		dosyaYaz(t, d.yol, d.veri)
		if d.eski {
			if err := os.Chtimes(d.yol, eskiZaman, eskiZaman); err != nil {
				t.Fatal(err)
			}
		}
		defer func() {
			if _, err := os.Stat(d.yol); (err == nil) != d.kalmali {
				t.Errorf("%s: kaldı mı = %v, beklenen %v", filepath.Base(d.yol), err == nil, d.kalmali)
			}
		}()
	}
	b.eskiYarimlariSil(time.Now())
}

// Bir eş kullanıcıyı istek yağmuruna tutamaz.
func TestOnay_EsBasinaSinir(t *testing.T) {
	b := &Broker{consentPend: map[string]*bekleyenOnay{}, redler: map[string]time.Time{}}
	ch := make(chan pluginapi.FileConsentReq, 10*enCokEsOnayi)
	b.consentSubs = append(b.consentSubs, ch)
	bitti := make(chan bool, 10*enCokEsOnayi)
	for i := range enCokEsOnayi + 5 {
		go func() { bitti <- b.onayIste("kotu", fmt.Sprint(i), "a", 1) }()
	}
	for range 5 {
		select {
		case kabul := <-bitti:
			if kabul {
				t.Fatal("sınırı aşan istek kabul edildi")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("sınırı aşan istek hemen reddedilmeli")
		}
	}
	if len(ch) != enCokEsOnayi {
		t.Fatalf("kullanıcıya %d istek ulaştı, sınır %d", len(ch), enCokEsOnayi)
	}
	// Başka bir eşin isteği bundan etkilenmez.
	go func() { bitti <- b.onayIste("iyi", "1", "b", 1) }()
	son := time.After(5 * time.Second)
	for {
		select {
		case r := <-ch:
			b.RespondConsent(r.TransferID, r.Filename == "b")
		case kabul := <-bitti:
			if kabul {
				return
			}
		case <-son:
			t.Fatal("öteki eşin isteği ulaşmadı")
		}
	}
}
