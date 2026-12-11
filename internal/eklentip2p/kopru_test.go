package eklentip2p

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/network"
)

func yeniTestKopru(t *testing.T, ctx context.Context) (*Kopru, *network.Node) {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity: %v", err)
	}
	node, err := network.New(id, nil, "/ip4/127.0.0.1/tcp/0")
	if err != nil {
		t.Fatalf("network.New: %v", err)
	}
	t.Cleanup(func() { _ = node.Close() })

	ps, err := network.NewPubSub(ctx, node.Host)
	if err != nil {
		t.Fatalf("network.NewPubSub: %v", err)
	}
	k := Yeni(ctx, node.Host, ps, id)
	t.Cleanup(k.Close)
	return k, node
}

func aboneyiBekle(t *testing.T, ctx context.Context, k *Kopru, ns, ch string, diger peer.ID) {
	t.Helper()
	tik := time.NewTicker(20 * time.Millisecond)
	defer tik.Stop()
	for {
		k.mu.Lock()
		var topicPeers []peer.ID
		if kutu := k.alanlar[ns]; kutu != nil {
			if ab := kutu.kanallar[ch]; ab != nil {
				topicPeers = ab.topic.ListPeers()
			}
		}
		k.mu.Unlock()
		if slices.Contains(topicPeers, diger) {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("%s/%s kanalında %s aboneliği görülmedi", ns, ch, diger)
		case <-tik.C:
		}
	}
}

func TestKopru_PubSubVeDogrudanYalitim(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	kA, nA := yeniTestKopru(t, ctx)
	kB, nB := yeniTestKopru(t, ctx)

	if err := nA.Host.Connect(ctx, peer.AddrInfo{ID: nB.Host.ID(), Addrs: nB.Host.Addrs()}); err != nil {
		t.Fatalf("Connect: %v", err)
	}

	const nsSatranc = "yayinci1/satranc"
	const nsBaska = "yayinci1/baska"

	if err := kA.JoinAppChannel(nsSatranc, "masa-1"); err != nil {
		t.Fatalf("JoinAppChannel A: %v", err)
	}
	if err := kB.JoinAppChannel(nsSatranc, "masa-1"); err != nil {
		t.Fatalf("JoinAppChannel B: %v", err)
	}
	if err := kB.JoinAppChannel(nsBaska, "masa-1"); err != nil {
		t.Fatalf("JoinAppChannel B diğer uygulama: %v", err)
	}

	aboneyiBekle(t, ctx, kA, nsSatranc, "masa-1", nB.Host.ID())
	aboneyiBekle(t, ctx, kB, nsSatranc, "masa-1", nA.Host.ID())

	// 1) Oda yayını: A -> B (satranç görür, başka uygulama görmez)
	if err := kA.PublishApp(ctx, nsSatranc, "masa-1", []byte(`{"hamle":"e2-e4"}`)); err != nil {
		t.Fatalf("PublishApp: %v", err)
	}

	// 2) Doğrudan ileti: A -> B
	if err := kA.SendAppDirect(ctx, nsSatranc, nB.Host.ID().String(), "ozel", []byte("selam-es")); err != nil {
		t.Fatalf("SendAppDirect: %v", err)
	}

	son := time.Now().Add(8 * time.Second)
	var gelen []string
	var cur uint64
	for time.Now().Before(son) {
		msgs, c := kB.PollAppMessages(nsSatranc, cur)
		cur = c
		for _, m := range msgs {
			gelen = append(gelen, m.Payload)
		}
		if len(gelen) >= 2 {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !slices.Contains(gelen, `{"hamle":"e2-e4"}`) || !slices.Contains(gelen, "selam-es") {
		t.Fatalf("B beklenen iletileri almadı: %v", gelen)
	}

	if msgsBaska, _ := kB.PollAppMessages(nsBaska, 0); len(msgsBaska) != 0 {
		t.Fatalf("başka uygulama başka ad alanının iletilerini görmemeli: %+v", msgsBaska)
	}
}

func TestKopru_SahteImzaReddedilir(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	k, _ := yeniTestKopru(t, ctx)
	raw, err := k.imzaliZarf("yayinci/app", "genel", false, []byte("gercek"))
	if err != nil {
		t.Fatal(err)
	}
	var z zarf
	if err := json.Unmarshal(raw, &z); err != nil {
		t.Fatal(err)
	}
	z.Sig[0] ^= 0xff // imzayı boz
	bozuk, _ := json.Marshal(z)

	k.iletiIsle(bozuk, "yayinci/app", "genel", false, "")
	if msgs, _ := k.PollAppMessages("yayinci/app", 0); len(msgs) != 0 {
		t.Fatalf("imzası bozuk ileti kabul edilmemeliydi: %+v", msgs)
	}
}

func TestKopru_KanonsalTekillestirmeBilinmeyenStreamVeBinaryPayloadB64(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	k, _ := yeniTestKopru(t, ctx)
	if err := k.JoinAppChannel("yayinci/app", "oda"); err != nil {
		t.Fatal(err)
	}

	// 1) Katılınmamış ad alanına gelen doğrudan ileti haritada boş kutu ayırmadan reddedilmeli.
	rawBilinmeyen, err := k.imzaliZarf("yayinci/bilinmeyen", "ozel", true, []byte("merhaba"))
	if err != nil {
		t.Fatal(err)
	}
	k.iletiIsle(rawBilinmeyen, "", "ozel", true, "")
	k.mu.Lock()
	_, varMi := k.alanlar["yayinci/bilinmeyen"]
	k.mu.Unlock()
	if varMi {
		t.Fatal("bilinmeyen ad alanı için bellekte alan kutusu oluşturulmamalıydı")
	}

	// 2) Farklı JSON biçimlendirmesiyle gelse bile aynı imzalı zarf kanonsal ID ile tekilleştirilmeli.
	hamBinary := []byte{0xff, 0x00, 0xfe, 0x01, 'A', 'B'}
	raw, err := k.imzaliZarf("yayinci/app", "oda", false, hamBinary)
	if err != nil {
		t.Fatal(err)
	}
	var z1 zarf
	_ = json.Unmarshal(raw, &z1)
	b1 := raw
	b2, _ := json.MarshalIndent(&z1, "", "  ")

	k.iletiIsle(b1, "yayinci/app", "oda", false, "")
	k.iletiIsle(b2, "yayinci/app", "oda", false, "")

	msgs, _ := k.PollAppMessages("yayinci/app", 0)
	if len(msgs) != 1 {
		t.Fatalf("kanonsal tekilleştirme 1 ileti bırakmalıydı, gelen: %d", len(msgs))
	}
	// 3) Binary payload PayloadB64 içinde kayıpsız gelmeli.
	cozulen, err := base64.StdEncoding.DecodeString(msgs[0].PayloadB64)
	if err != nil || !bytes.Equal(cozulen, hamBinary) {
		t.Fatalf("PayloadB64 ham baytları korumalıydı: got=%v err=%v", cozulen, err)
	}
}
