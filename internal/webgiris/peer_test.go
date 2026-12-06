package webgiris

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"github.com/AND-community/AND/giris"
	lp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
)

// TestPeerIDLibp2pIleAyni: giris.PeerID, AND kimliğinin libp2p Peer ID'siyle
// aynıdır ve geri çözülür; libp2p'nin secp256k1 Peer ID'leri reddedilir.
// giris modülü sitelerin kütüphanesidir ve libp2p'ye bağlı değildir; bu
// karşılaştırma bu yüzden AND'ın tarafında yapılır.
func TestPeerIDLibp2pIleAyni(t *testing.T) {
	for range 20 {
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		lpub, err := lp2pcrypto.UnmarshalEd25519PublicKey(pub)
		if err != nil {
			t.Fatal(err)
		}
		pid, _ := peer.IDFromPublicKey(lpub)
		if giris.PeerID(pub) != pid.String() {
			t.Fatalf("PeerID %s, libp2p %s", giris.PeerID(pub), pid)
		}
		got, err := giris.PeerAnahtari(pid.String())
		if err != nil || !got.Equal(pub) {
			t.Fatalf("PeerAnahtari(%s) = %x, %v", pid, got, err)
		}
	}
	_, secp, _ := lp2pcrypto.GenerateSecp256k1Key(rand.Reader)
	secpID, _ := peer.IDFromPublicKey(secp)
	if _, err := giris.PeerAnahtari(secpID.String()); err == nil {
		t.Errorf("secp256k1 Peer ID'si %s kabul edildi", secpID)
	}
}
