package giris

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func TestKokenNormalize(t *testing.T) {
	for _, v := range []struct {
		girdi       string
		gelistirici bool
		normal      string
		hata        bool
	}{
		{"https://Ornek.com:443/", false, "https://ornek.com", false},
		{"https://ornek.com", false, "https://ornek.com", false},
		{"https://ornek.com:8443", false, "https://ornek.com:8443", false},
		{"https://ornek.com/yol", false, "", true},
		{"http://ornek.com", false, "", true},
		{"http://localhost:3000", false, "", true},
		{"http://localhost:3000", true, "http://localhost:3000", false},
		{"http://127.0.0.1:8080/", true, "http://127.0.0.1:8080", false},
		{"http://ornek.com", true, "", true},
		{"ornek.com", false, "", true},
		{"https://", false, "", true},
		{"https://kul@ornek.com", false, "", true},
	} {
		n, err := KokenNormalize(v.girdi, v.gelistirici)
		if n != v.normal || (err != nil) != v.hata {
			t.Errorf("KokenNormalize(%q, %v) = %q, %v", v.girdi, v.gelistirici, n, err)
		}
	}
}

func TestAlanGecerli(t *testing.T) {
	for _, v := range []struct {
		koken, alan string
		hata        bool
	}{
		{"https://giris.ornek.com", "ornek.com", false},
		{"https://ornek.com", "ornek.com", false},
		{"https://ornek.com", "baska.com", true},
		{"https://kotuornek.com", "ornek.com", true},
		{"https://a.github.io", "github.io", true},
		{"https://a.github.io", "a.github.io", false},
		{"https://ornek.co.uk", "co.uk", true},
		{"https://ornek.com", "com", true},
		{"http://localhost:3000", "localhost", false},
		{"https://ornek.com", "", true},
	} {
		err := AlanGecerli(v.koken, v.alan)
		if (err != nil) != v.hata {
			t.Errorf("AlanGecerli(%q, %q) = %v", v.koken, v.alan, err)
		}
	}
}

// TestPeerAnahtari: Peer ID gidiş-dönüşü; Ed25519 olmayan (secp256k1, RSA) ya
// da bozuk Peer ID'ler reddedilir. libp2p'nin ürettiğiyle aynılık, bu modül
// libp2p'ye bağlı olmasın diye AND'ın kendi testinde (internal/webgiris) ve
// test vektörlerinde (peer_idler) denetlenir.
func TestPeerAnahtari(t *testing.T) {
	for range 20 {
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		got, err := PeerAnahtari(PeerID(pub))
		if err != nil || !got.Equal(pub) {
			t.Fatalf("PeerAnahtari(%s) = %x, %v", PeerID(pub), got, err)
		}
	}
	for _, s := range []string{"16Uiu2HAkwyJDW59EyUTKTFZAfSR3zYpPaWcSXLwQHRS25SdMixJi", "", "12D3KooW0OIl", "QmYyQSo1c1Ym7orWxLYvCrM2EmxFTANf8wXmmE7DWjhx5N"} {
		if _, err := PeerAnahtari(s); err == nil {
			t.Errorf("%q kabul edildi", s)
		}
	}
}
