package chatlog

import (
	"context"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/lucian95511/and/internal/hizsiniri"
)

// TestEsitleme_EsBasinaSinir: hakkı biten eşin eşitleme isteği yanıtsız
// kapanır; öbür eşler etkilenmez.
func TestEsitleme_EsBasinaSinir(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	dugum := func() host.Host {
		h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = h.Close() })
		return h
	}
	sunan := dugum()
	s := yalnizDepo(t)
	s.esitlemeSinir = hizsiniri.YeniKova(2, time.Hour)
	s.RegisterSync(sunan)
	for range 2 {
		h, istemci := dugum(), yalnizDepo(t)
		if err := h.Connect(ctx, peer.AddrInfo{ID: sunan.ID(), Addrs: sunan.Addrs()}); err != nil {
			t.Fatal(err)
		}
		for i := range 2 {
			if err := istemci.SyncWithPeer(ctx, h, sunan.ID()); err != nil {
				t.Fatalf("%d. eşitleme pay içinde: %v", i+1, err)
			}
		}
		if err := istemci.SyncWithPeer(ctx, h, sunan.ID()); err == nil {
			t.Fatal("payı biten eşin isteği reddedilmeli")
		}
	}
}

func yalnizDepo(t *testing.T) *Store {
	t.Helper()
	s, _ := newTestStore(t)
	return s
}
