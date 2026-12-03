package giris

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// Alan ayırıcılar. AND'ın kendi imzaladığı hiçbir şey (forum, sohbet,
// "AND-EKLENTI-IMZA/1" eklenti imzaları, libp2p) bunlarla başlamaz; bu
// yüzden ne bir giriş kanıtı başka bir şeyin yerine geçer ne de tersi.
const (
	siteAnahtariOneki = "AND-GIRIS/site-anahtari/1"
	kanitOneki        = "AND-GIRIS-KIMLIK/1"
)

// SiteAnahtari, AND kimliğinin alan için türettiği Ed25519 anahtarıdır:
// tohum = HMAC-SHA256(kimlik tohumu, "AND-GIRIS/site-anahtari/1" 0x00 alan).
// Aynı kimlik ve alan için her zaman aynıdır (kurtarma koduyla geri yüklenen
// kimlik bütün site kimliklerini geri getirir); farklı alanların anahtarları
// birbirinden ya da kimlikten çıkarılamaz. Yalnızca giriş belgesi imzalar.
func SiteAnahtari(kimlik ed25519.PrivateKey, alan string) ed25519.PrivateKey {
	m := hmac.New(sha256.New, kimlik.Seed())
	m.Write([]byte(siteAnahtariOneki))
	m.Write([]byte{0})
	m.Write([]byte(alan))
	return ed25519.NewKeyFromSeed(m.Sum(nil))
}

// siteKimligi, siteye özel anahtarın kullanıcı kimliğidir (sub).
func siteKimligi(anahtar ed25519.PrivateKey) string {
	return base64.RawURLEncoding.EncodeToString(anahtar.Public().(ed25519.PublicKey))
}

func kanitVerisi(alan, sub string) []byte {
	v := make([]byte, 0, len(kanitOneki)+len(alan)+len(sub)+2)
	v = append(v, kanitOneki...)
	v = append(v, 0)
	v = append(v, alan...)
	v = append(v, 0)
	return append(v, sub...)
}

// KanitUret, "bu AND kimliği, bu alandaki bu site kimliğinin sahibidir"
// kanıtıdır: AND kimliğinin anahtarıyla
// "AND-GIRIS-KIMLIK/1" 0x00 alan 0x00 sub üzerine imza (base64url).
func KanitUret(kimlik ed25519.PrivateKey, alan, sub string) string {
	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(kimlik, kanitVerisi(alan, sub)))
}

// KanitDogrula, KanitUret'in kanıtını Peer ID'den çıkan açık anahtarla doğrular.
func KanitDogrula(peerID, alan, sub, kanit string) error {
	pub, err := PeerAnahtari(peerID)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrKanit, err)
	}
	imza, err := base64.RawURLEncoding.DecodeString(kanit)
	if err != nil || len(imza) != ed25519.SignatureSize || !ed25519.Verify(pub, kanitVerisi(alan, sub), imza) {
		return fmt.Errorf("%w: kanıt AND kimliğiyle doğrulanmadı", ErrKanit)
	}
	return nil
}
