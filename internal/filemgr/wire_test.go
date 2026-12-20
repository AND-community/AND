package filemgr

// wire_test.go — filemgr_test.go'daki (frame kodlama/durum kalıcılığı) YANINDA,
// gerçek wire protokolünü (SendFile → libp2p stream → handleStream) iki gerçek
// (loopback) libp2p düğümü arasında uçtan uca test eder. Özellikle P1.5
// düzeltmesinin (hiç onay-eklentisi dinlemiyorsa transfer sessizce kabul
// edilmek yerine reddedilir) doğrudan bir regresyon testi yoktu — bu dosya
// o boşluğu kapatır.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/pluginapi"

	"github.com/libp2p/go-libp2p/core/peer"
)

func newTestNode(t *testing.T) *network.Node {
	t.Helper()
	id, err := crypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity: %v", err)
	}
	node, err := network.New(id, nil, "/ip4/127.0.0.1/tcp/0")
	if err != nil {
		t.Fatalf("network.New: %v", err)
	}
	t.Cleanup(func() { _ = node.Close() })
	return node
}

func connectedPair(t *testing.T) (*network.Node, *network.Node) {
	t.Helper()
	nodeA := newTestNode(t)
	nodeB := newTestNode(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	addrInfoB := peer.AddrInfo{ID: nodeB.Host.ID(), Addrs: nodeB.Host.Addrs()}
	if err := nodeA.Host.Connect(ctx, addrInfoB); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	return nodeA, nodeB
}

// TestHandleStream_NoConsentSubscriberRejectsTransfer, P1.5'in ("dinleyen
// eklenti yoksa dosya sessizce kabul edilmesin") doğrudan regresyon testi:
// alıcı tarafta hiç kimse SubscribeConsent() çağırmamışken gönderilen bir
// dosyanın ne diske yazıldığını, ne de bir .part/.state artığı bıraktığını
// doğrular.
func TestHandleStream_NoConsentSubscriberRejectsTransfer(t *testing.T) {
	nodeA, nodeB := connectedPair(t)

	srcDir := t.TempDir()
	srcPath := filepath.Join(srcDir, "gizli.txt")
	if err := os.WriteFile(srcPath, []byte("bu dosya asla diske yazilmamali"), 0o600); err != nil {
		t.Fatalf("kaynak dosya yazılamadı: %v", err)
	}

	saveDir := t.TempDir()
	brokerA := New(nodeA, t.TempDir())
	brokerB := New(nodeB, saveDir) // brokerB.consentSubs kasıtlı olarak boş bırakıldı

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := brokerA.SendFile(ctx, nodeB.Host.ID().String(), "alice", srcPath)
	if err == nil {
		t.Fatal("hiç onay dinleyicisi yokken SendFile başarılı olmamalıydı")
	}

	entries, err := os.ReadDir(saveDir)
	if err != nil {
		t.Fatalf("saveDir okunamadı: %v", err)
	}
	if len(entries) != 0 {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		t.Fatalf("saveDir boş olmalıydı, ama şunlar bulundu: %v", names)
	}

	brokerB.mu.Lock()
	pending := len(brokerB.consentPend)
	brokerB.mu.Unlock()
	if pending != 0 {
		t.Fatalf("reddedilen transfer bir consentPend girdisi bırakmış: %d", pending)
	}
}

// TestHandleStream_ConsentAcceptedDeliversFile, kontrol grubu: en az bir onay
// dinleyicisi VAR ve kabul ediyorsa transfer normal şekilde tamamlanmalı —
// üstteki reddetme testinin, aslında hiçbir zaman çalışmayan bozuk bir
// protokolü test etmediğini kanıtlar.
func TestHandleStream_ConsentAcceptedDeliversFile(t *testing.T) {
	nodeA, nodeB := connectedPair(t)

	srcDir := t.TempDir()
	srcPath := filepath.Join(srcDir, "merhaba.txt")
	content := []byte("bu dosya kabul edilince yazilmali")
	if err := os.WriteFile(srcPath, content, 0o600); err != nil {
		t.Fatalf("kaynak dosya yazılamadı: %v", err)
	}

	saveDir := t.TempDir()
	brokerA := New(nodeA, t.TempDir())
	brokerB := New(nodeB, saveDir)

	consentCh := brokerB.SubscribeConsent()
	defer brokerB.UnsubscribeConsent(consentCh)
	fileCh := brokerB.Subscribe()
	defer brokerB.Unsubscribe(fileCh)

	go func() {
		select {
		case req := <-consentCh:
			brokerB.RespondConsent(req.TransferID, true)
		case <-time.After(5 * time.Second):
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := brokerA.SendFile(ctx, nodeB.Host.ID().String(), "alice", srcPath); err != nil {
		t.Fatalf("SendFile: %v", err)
	}

	select {
	case msg := <-fileCh:
		got, err := os.ReadFile(msg.SavePath)
		if err != nil {
			t.Fatalf("teslim edilen dosya okunamadı: %v", err)
		}
		if string(got) != string(content) {
			t.Fatalf("içerik uyuşmuyor: got %q, want %q", got, content)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("dosya mesajı zaman aşımına uğradı")
	}
}

// ─── Ban entegrasyonu ────────────────────────────────────────────────────────

// TestHandleStream_BannedSenderRejectedWithoutConsentPrompt, banlı bir
// peer'ın dosya transferinin bağlantı gater'ından (yalnızca YENİ
// bağlantıları engeller) bağımsız olarak, alıcı tarafta da (handleStream)
// reddedildiğini doğrular — üstelik kullanıcıya hiç onay isteği
// gösterilmeden (bkz. Broker.SetModerator'ın doc yorumu). Kontrol grubu
// TestHandleStream_ConsentAcceptedDeliversFile'daki gibi bir onay
// dinleyicisi VAR ve kabul etmeye hazır — bu yüzden reddin "dinleyen yok"
// değil, gerçekten ban'dan kaynaklandığı kanıtlanmış olur.
func TestHandleStream_BannedSenderRejectedWithoutConsentPrompt(t *testing.T) {
	nodeA, nodeB := connectedPair(t)

	srcDir := t.TempDir()
	srcPath := filepath.Join(srcDir, "spam.txt")
	if err := os.WriteFile(srcPath, []byte("banli gonderenden dosya"), 0o600); err != nil {
		t.Fatalf("kaynak dosya yazılamadı: %v", err)
	}

	saveDir := t.TempDir()
	brokerA := New(nodeA, t.TempDir())
	brokerB := New(nodeB, saveDir)

	founderPub, founderPriv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey (founder): %v", err)
	}
	old := moderation.FounderPubKeyHex
	moderation.FounderPubKeyHex = hex.EncodeToString(founderPub)
	t.Cleanup(func() { moderation.FounderPubKeyHex = old })

	mod, err := moderation.New(t.TempDir(), peer.ID(""))
	if err != nil {
		t.Fatalf("moderation.New: %v", err)
	}
	ps, err := network.NewPubSub(context.Background(), nodeB.Host)
	if err != nil {
		t.Fatalf("NewPubSub: %v", err)
	}
	modTopic, err := network.JoinTopic(ps, nodeB.Host, "test/filemgr-ban")
	if err != nil {
		t.Fatalf("JoinTopic: %v", err)
	}
	t.Cleanup(modTopic.Close)
	ban := moderation.SignFounderBan(founderPriv, nodeA.Host.ID().String(), "spam", time.Time{}, true)
	if err := mod.IssueBan(context.Background(), modTopic, ban); err != nil {
		t.Fatalf("IssueBan: %v", err)
	}
	brokerB.SetModerator(mod)

	consentCh := brokerB.SubscribeConsent()
	defer brokerB.UnsubscribeConsent(consentCh)
	fileCh := brokerB.Subscribe()
	defer brokerB.Unsubscribe(fileCh)

	go func() {
		select {
		case req := <-consentCh:
			// Reddin ban'dan geldiğini kanıtlamak için buraya HİÇ
			// ulaşılmamalı; ulaşılırsa kabul et — yine de dosya
			// teslim edilmemeliyse test aşağıda başarısız olur.
			brokerB.RespondConsent(req.TransferID, true)
		case <-time.After(3 * time.Second):
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := brokerA.SendFile(ctx, nodeB.Host.ID().String(), "alice", srcPath); err == nil {
		t.Fatal("banlı bir peer'dan gönderilen dosya kabul edilmemeliydi")
	}

	select {
	case req := <-consentCh:
		t.Fatalf("banlı bir peer için hiç onay isteği gösterilmemeliydi: %+v", req)
	default:
	}

	entries, err := os.ReadDir(saveDir)
	if err != nil {
		t.Fatalf("saveDir okunamadı: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("saveDir boş olmalıydı, ama dosya(lar) bulundu: %v", entries)
	}
}

// TestHandleStream_MultiChunkTransferPassesValidation: parça düzeni ve sınır
// doğrulaması (guvenlik.go) birden çok parçalı meşru bir aktarımı bozmamalı.
func TestHandleStream_MultiChunkTransferPassesValidation(t *testing.T) {
	nodeA, nodeB := connectedPair(t)

	srcPath := filepath.Join(t.TempDir(), "buyuk.bin")
	content := make([]byte, 2*chunkBytes+12345) // 3 parça, sonuncusu kısmi
	for i := range content {
		content[i] = byte(i * 31)
	}
	if err := os.WriteFile(srcPath, content, 0o600); err != nil {
		t.Fatal(err)
	}

	brokerA := New(nodeA, t.TempDir())
	brokerB := New(nodeB, t.TempDir())
	consentCh := brokerB.SubscribeConsent()
	defer brokerB.UnsubscribeConsent(consentCh)
	fileCh := brokerB.Subscribe()
	defer brokerB.Unsubscribe(fileCh)
	go func() {
		select {
		case req := <-consentCh:
			brokerB.RespondConsent(req.TransferID, true)
		case <-time.After(5 * time.Second):
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := brokerA.SendFile(ctx, nodeB.Host.ID().String(), "alice", srcPath); err != nil {
		t.Fatalf("SendFile: %v", err)
	}
	select {
	case msg := <-fileCh:
		got, err := os.ReadFile(msg.SavePath)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(content) || string(got) != string(content) {
			t.Fatalf("içerik uyuşmuyor: %d bayt geldi, %d bekleniyordu", len(got), len(content))
		}
	case <-time.After(20 * time.Second):
		t.Fatal("dosya mesajı zaman aşımına uğradı")
	}
}

func TestBroker_PendingFilesDrainedOnResubscribe(t *testing.T) {
	node := newTestNode(t)
	broker := New(node, t.TempDir())
	// İlk abonelik boşluğunu simüle et (long-poll aralığı).
	s0 := broker.Subscribe()
	broker.Unsubscribe(s0)

	want := pluginapi.FileMsg{From: "alice", Filename: "projeag-g1-p1-1.pack", SavePath: "/tmp/projeag-g1-p1-1.pack"}
	broker.deliver(want)

	ch := broker.Subscribe()
	defer broker.Unsubscribe(ch)

	select {
	case got := <-ch:
		if got.Filename != want.Filename || got.From != want.From {
			t.Fatalf("tampondan gelen mesaj = %+v, beklenen %+v", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("abone boşluğunda biriken dosya teslim edilmedi")
	}
}

func TestHandleStream_ConsentGraceWindowAcceptsRecentSubscriber(t *testing.T) {
	nodeA, nodeB := connectedPair(t)

	srcPath := filepath.Join(t.TempDir(), "gecici.txt")
	if err := os.WriteFile(srcPath, []byte("uzun-poll-boslugu"), 0o600); err != nil {
		t.Fatal(err)
	}

	brokerA := New(nodeA, t.TempDir())
	brokerB := New(nodeB, t.TempDir())

	// Önce bir abone açıp hemen kapatarak son onay abonesi zaman damgasını bırak.
	c0 := brokerB.SubscribeConsent()
	brokerB.UnsubscribeConsent(c0)
	fileCh := brokerB.Subscribe()
	defer brokerB.Unsubscribe(fileCh)

	go func() {
		time.Sleep(150 * time.Millisecond)
		c1 := brokerB.SubscribeConsent()
		defer brokerB.UnsubscribeConsent(c1)
		select {
		case req := <-c1:
			brokerB.RespondConsent(req.TransferID, true)
		case <-time.After(5 * time.Second):
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := brokerA.SendFile(ctx, nodeB.Host.ID().String(), "alice", srcPath); err != nil {
		t.Fatalf("SendFile 150ms onay boşluğunda başarısız oldu: %v", err)
	}
	select {
	case msg := <-fileCh:
		got, err := os.ReadFile(msg.SavePath)
		if err != nil || string(got) != "uzun-poll-boslugu" {
			t.Fatalf("alınan içerik = %q, err = %v", got, err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("dosya bildirimi gelmedi")
	}
}

func TestSendFile_PipelinedMultiChunk(t *testing.T) {
	nodeA, nodeB := connectedPair(t)

	// ~3.2 MB (7 chunks of 512 KB) deterministic non-repeating content.
	const totalLen = 6*chunkBytes + 123456
	data := make([]byte, totalLen)
	for i := range data {
		data[i] = byte((i*31 + (i >> 8)*17) & 0xff)
	}

	srcPath := filepath.Join(t.TempDir(), "coklu.bin")
	if err := os.WriteFile(srcPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	saveDir := t.TempDir()
	brokerA := New(nodeA, t.TempDir())
	brokerB := New(nodeB, saveDir)

	consentCh := brokerB.SubscribeConsent()
	defer brokerB.UnsubscribeConsent(consentCh)
	fileCh := brokerB.Subscribe()
	defer brokerB.Unsubscribe(fileCh)

	go func() {
		select {
		case req := <-consentCh:
			brokerB.RespondConsent(req.TransferID, true)
		case <-time.After(5 * time.Second):
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := brokerA.SendFile(ctx, nodeB.Host.ID().String(), "alice", srcPath); err != nil {
		t.Fatalf("SendFile pipelined transfer failed: %v", err)
	}

	select {
	case msg := <-fileCh:
		got, err := os.ReadFile(msg.SavePath)
		if err != nil {
			t.Fatalf("alınan dosya okunamadı: %v", err)
		}
		if !bytes.Equal(got, data) {
			t.Fatalf("alınan veri eşleşmiyor: len=%d (beklenen %d)", len(got), len(data))
		}
	case <-time.After(10 * time.Second):
		t.Fatal("dosya bildirimi gelmedi")
	}

	entries, err := os.ReadDir(saveDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if ext == ".part" || ext == ".state" {
			t.Fatalf("tamamlanan aktarımdan sonra artık dosya kaldı: %s", e.Name())
		}
	}
}
