package network

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
)

func TestYerelKesif_IlanYonlendirme(t *testing.T) {
	idA, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("kimlik A: %v", err)
	}
	idB, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("kimlik B: %v", err)
	}
	nA, err := New(idA, nil, "/ip4/127.0.0.1/tcp/0")
	if err != nil {
		t.Fatalf("node A: %v", err)
	}
	defer nA.Close()
	nB, err := New(idB, nil, "/ip4/127.0.0.1/tcp/0")
	if err != nil {
		t.Fatalf("node B: %v", err)
	}
	defer nB.Close()

	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("udp: %v", err)
	}
	defer pc.Close()

	var bulunanPeer peer.AddrInfo
	var esAdres, esCihaz, kendiAdres string
	y := &YerelKesif{
		host:    nA.Host,
		cihaz:   "cihaz-a",
		conn:    pc,
		gorulen: make(map[string]time.Time),
		onPeer: func(pi peer.AddrInfo) {
			bulunanPeer = pi
		},
		onEsCihaz: func(adres, cihazID string) {
			esAdres, esCihaz = adres, cihazID
		},
		onKendi: func(adres string) { kendiAdres = adres },
	}

	kaynak := &net.UDPAddr{IP: net.ParseIP("192.168.1.42"), Port: YerelKesifPortu}

	// 1. Kendi ilanı yok sayılmalı.
	y.ilanIsle(kaynak.IP.To4(), kaynak, yerelIlan{
		V: 1, Peer: nA.Host.ID().String(), Cihaz: "cihaz-a", P2P: 4001, Es: 5001,
	})
	if bulunanPeer.ID != "" || esAdres != "" {
		t.Fatalf("kendi ilanı yok sayılmalıydı: peer=%v es=%q", bulunanPeer, esAdres)
	}

	// 2. Farklı Peer ID → onPeer çağrılmalı.
	y.ilanIsle(kaynak.IP.To4(), kaynak, yerelIlan{
		V: 1, Peer: nB.Host.ID().String(), Cihaz: "cihaz-b", P2P: 4002, Es: 5002,
	})
	if bulunanPeer.ID != nB.Host.ID() {
		t.Fatalf("beklenen peer %s, gelen %s", nB.Host.ID(), bulunanPeer.ID)
	}
	if len(bulunanPeer.Addrs) != 1 || bulunanPeer.Addrs[0].String() != "/ip4/192.168.1.42/tcp/4002" {
		t.Fatalf("beklenmeyen peer adresi: %v", bulunanPeer.Addrs)
	}

	// 3. Aynı Peer ID + farklı cihaz → onEsCihaz çağrılmalı.
	y.ilanIsle(kaynak.IP.To4(), kaynak, yerelIlan{
		V: 1, Peer: nA.Host.ID().String(), Cihaz: "cihaz-tel", P2P: 4003, Es: 5003,
	})
	if esAdres != "192.168.1.42:5003" || esCihaz != "cihaz-tel" {
		t.Fatalf("beklenen eş cihaz 192.168.1.42:5003/cihaz-tel, gelen %q/%q", esAdres, esCihaz)
	}
	if kendiAdres != "" {
		t.Fatalf("kc'siz (eski sürüm) ilan kendi cihaz kanalına gitmemeli: %q", kendiAdres)
	}

	// 4. Aynı Peer ID + kc → kendi cihaz kanalına adres; başka Peer ID'nin kc'si yok sayılır.
	y.ilanIsle(kaynak.IP.To4(), kaynak, yerelIlan{
		V: 1, Peer: nB.Host.ID().String(), Cihaz: "cihaz-b2", P2P: 4002, KC: 6001,
	})
	if kendiAdres != "" {
		t.Fatalf("başka kimliğin kc'si yok sayılmalı: %q", kendiAdres)
	}
	y.ilanIsle(kaynak.IP.To4(), kaynak, yerelIlan{
		V: 1, Peer: nA.Host.ID().String(), Cihaz: "cihaz-tel2", KC: 6002,
	})
	if kendiAdres != "192.168.1.42:6002" {
		t.Fatalf("beklenen kendi cihaz adresi 192.168.1.42:6002, gelen %q", kendiAdres)
	}
}

// Yeni ilan alanı eski sürümlerin okuyabileceği biçimdedir: kc yalnızca
// doluyken yazılır, bilinmeyen alan olarak yok sayılır.
func TestYerelIlan_KCGeriyeUyumlu(t *testing.T) {
	eski, _ := json.Marshal(yerelIlan{V: 1, Peer: "p", Cihaz: "c", Es: 5})
	if strings.Contains(string(eski), "kc") {
		t.Fatalf("kc boşken yazılmamalı: %s", eski)
	}
	yeni, _ := json.Marshal(yerelIlan{V: 1, Peer: "p", Cihaz: "c", Es: 5, KC: 7})
	var eskiOkur struct {
		V     int    `json:"v"`
		Peer  string `json:"peer"`
		Cihaz string `json:"cihaz"`
		Es    int    `json:"es"`
	}
	if err := json.Unmarshal(yeni, &eskiOkur); err != nil || eskiOkur.Es != 5 || eskiOkur.V != 1 {
		t.Fatalf("eski okuyucu yeni ilanı okuyabilmeli: %+v %v", eskiOkur, err)
	}
}
