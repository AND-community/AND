package pluginapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

type sahteP2PBackend struct {
	katilanlar [][2]string
	yayinlar   [][3]string
	gonderiler [][4]string
	mesajlar   map[string][]AppP2PMessage
}

func (s *sahteP2PBackend) JoinAppChannel(ns, ch string) error {
	s.katilanlar = append(s.katilanlar, [2]string{ns, ch})
	return nil
}

func (s *sahteP2PBackend) LeaveAppChannel(ns, ch string) error { return nil }

func (s *sahteP2PBackend) PublishApp(_ context.Context, ns, ch string, payload []byte) error {
	s.yayinlar = append(s.yayinlar, [3]string{ns, ch, string(payload)})
	return nil
}

func (s *sahteP2PBackend) SendAppDirect(_ context.Context, ns, pid, ch string, payload []byte) error {
	s.gonderiler = append(s.gonderiler, [4]string{ns, pid, ch, string(payload)})
	return nil
}

func (s *sahteP2PBackend) PollAppMessages(ns string, since uint64) ([]AppP2PMessage, uint64) {
	var out []AppP2PMessage
	maxSeq := since
	for _, m := range s.mesajlar[ns] {
		if m.Seq > since {
			out = append(out, m)
			if m.Seq > maxSeq {
				maxSeq = m.Seq
			}
		}
	}
	return out, maxSeq
}

func (s *sahteP2PBackend) AppChannels(ns string) []string {
	return []string{"oda-1"}
}

func TestAppP2P_IzinVeAdAlaniYalitimi(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)
	arka := &sahteP2PBackend{
		mesajlar: map[string][]AppP2PMessage{
			"yayinciA/satranc": {{Seq: 1, ID: "m1", Channel: "masa-1", Payload: `{"hamle":"e2e4"}`, SentAt: time.Now()}},
		},
	}
	srv.EklentiP2PAyarla(arka)

	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// İzin olmadan 403
	izinsizTok, g1, _ := srv.EklentiAnahtari("satranc", nil)
	defer g1()
	cIzinsiz := NewClient(addr, izinsizTok)
	var bos any
	if err := cIzinsiz.postJSON("/api/v1/p2p/join", P2PChannelReq{Channel: "masa-1"}, &bos); durumKodu(err) != http.StatusForbidden {
		t.Fatalf("p2p izni olmadan 403 beklenirdi, gelen: %v", err)
	}

	// İzinli eklenti kendi yayıncı/uygulama alanında çalışır
	tok, g2, _ := srv.EklentiAnahtari("satranc", []string{IzinP2PKanal})
	defer g2()
	srv.EklentiKapsamiAyarla("satranc", "yayinciA", nil)
	c := NewClient(addr, tok)

	if err := c.postJSON("/api/v1/p2p/join", P2PChannelReq{Channel: "masa-1"}, &bos); err != nil {
		t.Fatalf("p2p/join: %v", err)
	}
	if err := c.postJSON("/api/v1/p2p/publish", P2PPublishReq{Channel: "masa-1", Payload: `{"hamle":"d2d4"}`}, &bos); err != nil {
		t.Fatalf("p2p/publish: %v", err)
	}
	if err := c.postJSON("/api/v1/p2p/send", P2PSendReq{PeerID: "12D3KooWTest", Channel: "masa-1", Payload: "ozel"}, &bos); err != nil {
		t.Fatalf("p2p/send: %v", err)
	}
	if len(arka.yayinlar) != 1 || arka.yayinlar[0][0] != "yayinciA/satranc" || arka.yayinlar[0][1] != "masa-1" {
		t.Fatalf("yayın alanı yanlış: %+v", arka.yayinlar)
	}

	var poll P2PPollResp
	if err := c.get("/api/v1/p2p/poll?since=0", &poll); err != nil {
		t.Fatalf("p2p/poll: %v", err)
	}
	if len(poll.Messages) != 1 || poll.Cursor != 1 || poll.Messages[0].Payload != `{"hamle":"e2e4"}` {
		t.Fatalf("poll yanıtı beklenmedik: %+v", poll)
	}

	// Geçersiz kanal adı ve boyutu aşan yük reddedilir
	if err := c.postJSON("/api/v1/p2p/join", P2PChannelReq{Channel: "bozuk/kanal"}, &bos); durumKodu(err) != http.StatusBadRequest {
		t.Fatalf("geçersiz kanal adı 400 dönmeli, gelen: %v", err)
	}
	if err := c.postJSON("/api/v1/p2p/publish", P2PPublishReq{Channel: "masa-1", Payload: strings.Repeat("x", enBuyukP2PYuk+1)}, &bos); durumKodu(err) != http.StatusBadRequest {
		t.Fatalf("boyutu aşan yük 400 dönmeli, gelen: %v", err)
	}
}

// TestAppP2P_IstemciYontemleri: Go istemcisinin P2P yöntemleri uç noktalarla
// konuşur; ikili yük bozulmadan gider ve geri okunur.
func TestAppP2P_IstemciYontemleri(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)
	ikili := []byte{0x1f, 0x8b, 0x00, 0xff, 'a'}
	arka := &sahteP2PBackend{
		mesajlar: map[string][]AppP2PMessage{
			"yerel/DeltaX": {{Seq: 7, ID: "m7", Channel: "katalog", PayloadB64: "H4sA/2E=", SentAt: time.Now()}},
		},
	}
	srv.EklentiP2PAyarla(arka)
	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tok, g, _ := srv.EklentiAnahtari("DeltaX", []string{IzinP2PKanal})
	defer g()
	c := NewClient(addr, tok)

	if err := c.P2PJoin("katalog"); err != nil {
		t.Fatalf("P2PJoin: %v", err)
	}
	if err := c.P2PPublish("katalog", ikili); err != nil {
		t.Fatalf("P2PPublish: %v", err)
	}
	if err := c.P2PSend("12D3KooWTest", "katalog", ikili); err != nil {
		t.Fatalf("P2PSend: %v", err)
	}
	if len(arka.yayinlar) != 1 || arka.yayinlar[0][2] != string(ikili) || len(arka.gonderiler) != 1 || arka.gonderiler[0][3] != string(ikili) {
		t.Fatalf("ikili yük bozuldu: %q %q", arka.yayinlar, arka.gonderiler)
	}
	msgs, imlec, err := c.P2PPoll(0)
	if err != nil || imlec != 7 || len(msgs) != 1 || string(msgs[0].Veri()) != string(ikili) {
		t.Fatalf("P2PPoll: %+v %d %v", msgs, imlec, err)
	}
	if err := c.P2PLeave("katalog"); err != nil {
		t.Fatalf("P2PLeave: %v", err)
	}
	if (AppP2PMessage{Payload: "düz"}).Veri() == nil || string((AppP2PMessage{Payload: "düz"}).Veri()) != "düz" {
		t.Fatal("Veri, PayloadB64 yokken Payload'ı dönmeli")
	}

	izinsiz, g2, _ := srv.EklentiAnahtari("DeltaX", nil)
	defer g2()
	if err := NewClient(addr, izinsiz).P2PJoin("katalog"); !IsForbidden(err) {
		t.Fatalf("izinsiz P2PJoin 403 dönmeli: %v", err)
	}
}
