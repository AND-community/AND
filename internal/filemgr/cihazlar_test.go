package filemgr

// cihazlar_test.go — aynı hesap (aynı Peer ID) birden çok cihazda açıkken
// dosya aktarımı. Gönderenin o eşe her bağlantısı başka bir cihaza gidebilir;
// dosya, onu kabul eden cihaza ulaşmalı.

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/network"
)

func kimlikliDugum(t *testing.T, id *stdcrypto.Identity) *network.Node {
	t.Helper()
	node, err := network.New(id, nil, "/ip4/127.0.0.1/tcp/0")
	if err != nil {
		t.Fatalf("network.New: %v", err)
	}
	t.Cleanup(func() { _ = node.Close() })
	return node
}

// Cihazlardan yalnızca birinde dosyayı kabul eden bir eklenti (ör. DeltaX)
// açık; öteki aktarımı reddeder. Gönderen kabul edene geçmeli. Eskiden
// libp2p'nin seçtiği tek bağlantı reddeden cihaza gidince aktarım
// "RESUME okunamadı" hatasıyla bitiyordu. İki yön de denenir: bağlantı sırası
// ne olursa olsun reddeden cihaz bir kez önde olur.
func TestSendFile_AyniHesaptaKabulEdenCihazaGider(t *testing.T) {
	for _, kabulEden := range []string{"bilgisayar", "telefon"} {
		t.Run(kabulEden, func(t *testing.T) { kabulEdenCihazaGider(t, kabulEden) })
	}
}

func kabulEdenCihazaGider(t *testing.T, kabulEden string) {
	gonderen := newTestNode(t)
	kimlik, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	cihazlar := map[string]*network.Node{
		"bilgisayar": kimlikliDugum(t, kimlik),
		"telefon":    kimlikliDugum(t, kimlik),
	}
	hesap := cihazlar["bilgisayar"].Host.ID()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := gonderen.Host.Connect(ctx, peer.AddrInfo{ID: hesap, Addrs: cihazlar["bilgisayar"].Host.Addrs()}); err != nil {
		t.Fatalf("bilgisayara bağlanılamadı: %v", err)
	}
	if err := cihazlar["telefon"].Host.Connect(ctx, peer.AddrInfo{ID: gonderen.Host.ID(), Addrs: gonderen.Host.Addrs()}); err != nil {
		t.Fatalf("telefon gönderene bağlanamadı: %v", err)
	}
	son := time.Now().Add(10 * time.Second)
	for len(gonderen.Host.Network().ConnsToPeer(hesap)) < 2 {
		if time.Now().After(son) {
			t.Fatal("gönderenin hesaba iki bağlantısı olmalı")
		}
		time.Sleep(20 * time.Millisecond)
	}

	kaynak := filepath.Join(t.TempDir(), "paket.bin")
	icerik := []byte("deltax paketi")
	if err := os.WriteFile(kaynak, icerik, 0o600); err != nil {
		t.Fatal(err)
	}
	bGonderen := New(gonderen, t.TempDir())
	dizinler := map[string]string{}
	var kabul *Broker
	for ad, n := range cihazlar {
		dizinler[ad] = t.TempDir()
		b := New(n, dizinler[ad]) // onay dinleyicisi olmayan cihaz reddeder
		if ad == kabulEden {
			kabul = b
		}
	}
	onay := kabul.SubscribeConsent()
	defer kabul.UnsubscribeConsent(onay)
	gelen := kabul.Subscribe()
	defer kabul.Unsubscribe(gelen)
	go func() {
		for req := range onay {
			kabul.RespondConsent(req.TransferID, true)
		}
	}()

	if err := bGonderen.SendFile(ctx, hesap.String(), "ayse", kaynak); err != nil {
		t.Fatalf("SendFile: %v", err)
	}
	select {
	case m := <-gelen:
		got, err := os.ReadFile(m.SavePath)
		if err != nil || string(got) != string(icerik) {
			t.Fatalf("%s cihazına gelen dosya: %q, %v", kabulEden, got, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("dosya %s cihazına ulaşmadı", kabulEden)
	}
	for ad, dizin := range dizinler {
		if ad == kabulEden {
			continue
		}
		if kalan, _ := os.ReadDir(dizin); len(kalan) != 0 {
			t.Fatalf("reddeden %s cihazına bir şey yazılmamalıydı: %d girdi", ad, len(kalan))
		}
	}
}
