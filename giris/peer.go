package giris

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"math/big"
	"strings"
)

// ed25519PeerOneki, Ed25519 anahtarlı bir libp2p Peer ID'sinin baytlarının
// başıdır: "identity" multihash (kod 0x00, uzunluk 36) içinde protobuf
// PublicKey{Type (1): Ed25519 = 1, Data (2): 32 bayt}.
var ed25519PeerOneki = []byte{0x00, 0x24, 0x08, 0x01, 0x12, 0x20}

const base58Alfabesi = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

var errPeerID = errors.New("Peer ID bir Ed25519 AND kimliği değil")

// PeerID, Ed25519 açık anahtarının libp2p Peer ID'sidir ("12D3KooW…").
func PeerID(pub ed25519.PublicKey) string {
	return base58Yaz(append(append([]byte(nil), ed25519PeerOneki...), pub...))
}

// PeerAnahtari, bir AND kimliğinin Peer ID'sinden Ed25519 açık anahtarını
// çıkarır. AND kimlikleri Ed25519'dur; başka anahtar türlerinin Peer ID'leri
// reddedilir.
func PeerAnahtari(peerID string) (ed25519.PublicKey, error) {
	b, ok := base58Coz(peerID)
	if !ok || len(b) != len(ed25519PeerOneki)+ed25519.PublicKeySize || !bytes.HasPrefix(b, ed25519PeerOneki) {
		return nil, errPeerID
	}
	return ed25519.PublicKey(b[len(ed25519PeerOneki):]), nil
}

func base58Yaz(b []byte) string {
	n := new(big.Int).SetBytes(b)
	taban, kalan := big.NewInt(58), new(big.Int)
	var out []byte
	for n.Sign() > 0 {
		n.DivMod(n, taban, kalan)
		out = append(out, base58Alfabesi[kalan.Int64()])
	}
	for _, c := range b {
		if c != 0 {
			break
		}
		out = append(out, '1')
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

func base58Coz(s string) ([]byte, bool) {
	if s == "" || len(s) > 128 {
		return nil, false
	}
	n, taban := new(big.Int), big.NewInt(58)
	for _, c := range s {
		i := strings.IndexRune(base58Alfabesi, c)
		if i < 0 {
			return nil, false
		}
		n.Mul(n, taban).Add(n, big.NewInt(int64(i)))
	}
	sifirlar := len(s) - len(strings.TrimLeft(s, "1"))
	return append(make([]byte, sifirlar), n.Bytes()...), true
}
