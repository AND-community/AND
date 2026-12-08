package forum

// role_senkron_test.go — iki düğüm birbirine yalnızca bir röle üzerinden
// (süresi ve veri miktarı sınırlı bir bağlantıyla) ulaşabildiğinde forum
// senkronu. Kullanıcının sanal makinesi (VirtualBox NAT) ile bilgisayarı
// arasında görüldü: bilgisayar sanal makineye röle üzerinden bağlanıyor,
// sanal makine ise bilgisayardan hiç eşitleme yapamıyordu.

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	libp2pnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/network"
)

// senkronRolesi, loopback'te varsayılan (sınırlı) röle hizmeti sunan bir düğüm.
func senkronRolesi(t *testing.T) host.Host {
	t.Helper()
	h, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"),
		libp2p.DisableRelay(),
		libp2p.EnableRelayService(),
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

// roleArkasindakiForum, NAT arkasındaymış gibi davranan, röleden yer ayırtmış
// bir düğüm ve onun forumu (sanal makine).
func roleArkasindakiForum(t *testing.T, role host.Host) (*network.Node, *Forum) {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	roleBilgisi := peer.AddrInfo{ID: role.ID(), Addrs: role.Network().ListenAddresses()}
	n, err := network.Yeni(id, network.Secenekler{
		DinlemeAdresleri: []string{"/ip4/127.0.0.1/tcp/0"},
		Libp2p: []libp2p.Option{
			libp2p.ForceReachabilityPrivate(),
			libp2p.EnableAutoRelayWithStaticRelays([]peer.AddrInfo{roleBilgisi}),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	bitis := time.Now().Add(15 * time.Second)
	for !slices.ContainsFunc(n.Host.Addrs(), func(a ma.Multiaddr) bool { return strings.Contains(a.String(), "p2p-circuit") }) {
		if time.Now().After(bitis) {
			t.Fatal("röleden yer ayırtılamadı")
		}
		time.Sleep(20 * time.Millisecond)
	}
	return n, forumKur(t, id, n)
}

// acikForum, doğrudan erişilebilen bir düğüm ve onun forumu (bilgisayar).
func acikForum(t *testing.T) (*network.Node, *Forum) {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	n, err := network.New(id, nil, "/ip4/127.0.0.1/tcp/0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	return n, forumKur(t, id, n)
}

func forumKur(t *testing.T, id *stdcrypto.Identity, n *network.Node) *Forum {
	t.Helper()
	f, err := New(id, nil, filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	f.RegisterSync(n.Host)
	return f
}

// roleIleBagla, a'yı b'ye yalnızca röle üzerinden bağlar.
func roleIleBagla(t *testing.T, a, b *network.Node, role host.Host) {
	t.Helper()
	ctx, iptal := context.WithTimeout(context.Background(), 10*time.Second)
	defer iptal()
	roleYerel := role.Network().ListenAddresses()[0]
	if err := a.Host.Connect(ctx, peer.AddrInfo{ID: role.ID(), Addrs: []ma.Multiaddr{roleYerel}}); err != nil {
		t.Fatal(err)
	}
	devre := roleYerel.Encapsulate(ma.StringCast("/p2p/" + role.ID().String() + "/p2p-circuit"))
	if err := a.Host.Connect(ctx, peer.AddrInfo{ID: b.Host.ID(), Addrs: []ma.Multiaddr{devre}}); err != nil {
		t.Fatalf("röle üzerinden bağlanılamadı: %v", err)
	}
	if c := a.Host.Network().Connectedness(b.Host.ID()); c != libp2pnet.Limited {
		t.Fatalf("bağlantı türü %v; röle üzerinden sınırlı olmalı", c)
	}
}

// Bilgisayar sanal makineye röle üzerinden bağlanır. Her iki yöndeki
// eşitleme de çalışmalı: sanal makine bilgisayarın yeni konusunu, bilgisayar
// sanal makinenin konusunu almalı.
func TestSenkron_RoleUzerindenIkiYon(t *testing.T) {
	role := senkronRolesi(t)
	vmDugum, vmForum := roleArkasindakiForum(t, role)
	pcDugum, pcForum := acikForum(t)
	roleIleBagla(t, pcDugum, vmDugum, role)

	ctx, iptal := context.WithTimeout(context.Background(), 30*time.Second)
	defer iptal()
	pcKonu, err := pcForum.CreatePost(ctx, "Rust", "aab", "aaa")
	if err != nil {
		t.Fatal(err)
	}
	vmKonu, err := vmForum.CreatePost(ctx, "Go", "vm konusu", "metin")
	if err != nil {
		t.Fatal(err)
	}

	if err := pcForum.SyncWithPeer(ctx, pcDugum.Host, vmDugum.Host.ID()); err != nil {
		t.Errorf("bilgisayar → sanal makine eşitlemesi: %v", err)
	} else if pcForum.PostByID(vmKonu.ID) == nil {
		t.Error("bilgisayar sanal makinenin konusunu almadı")
	}
	if err := vmForum.SyncWithPeer(ctx, vmDugum.Host, pcDugum.Host.ID()); err != nil {
		t.Errorf("sanal makine → bilgisayar eşitlemesi: %v", err)
	} else if vmForum.PostByID(pcKonu.ID) == nil {
		t.Error("sanal makine bilgisayarın konusunu almadı")
	}
}
