package esle

// disa.go — esle'nin şifreli kanalını başka protokollere açar.
//
// Bilgisayardan bağla'nın el sıkışması (X25519, taahhüt, HKDF-SHA256, yön
// başına AES-256-GCM, sayaç nonce; bkz. kanal.go) kimlik doğrulamaz: kimliği
// kanıtlamak, kanalın bağlam değerini (Bag) kendi anahtarıyla imzalayan üst
// protokolün işidir (ör. and-kimlik-v1, and-cihaz-v1). Protokol adı el
// sıkışma mesajlarına ve tüm anahtar türetmelerine girer: aynı bağlantı
// başka bir protokolün adıyla kurulamaz, iki protokolün anahtarları ve bağlam
// değerleri birbirinden ayrıdır.

import (
	"errors"
	"net"
)

// AzamiHamVeri, bir şifreli çerçevenin taşıyabileceği en çok veridir
// (çerçeve sınırı eksi GCM etiketi).
const AzamiHamVeri = azamiCerceve - 16

// Kanal, el sıkışmadan sonraki şifreli ve sıralı mesajlaşmadır. Eşzamanlı
// kullanım için değildir: bir bağlantıda bir okuyan ve bir yazan olur.
type Kanal struct{ k *kanal }

func protokolDenetle(p string) error {
	if p == "" || len(p) > 64 {
		return errors.New("esle: geçersiz protokol adı")
	}
	return nil
}

// KanalAc, c üzerinde istemci tarafının el sıkışmasını p protokol adıyla
// yapar. Süre sınırını çağıran koyar (c.SetDeadline).
func KanalAc(c net.Conn, p string) (*Kanal, error) {
	if err := protokolDenetle(p); err != nil {
		return nil, err
	}
	k, _, err := istemciElP(c, p)
	if err != nil {
		return nil, err
	}
	return &Kanal{k: k}, nil
}

// KanalKabul, c üzerinde sunucu tarafının el sıkışmasını p protokol adıyla
// yapar (istemcinin ilk mesajını da okur). Süre sınırını çağıran koyar.
func KanalKabul(c net.Conn, p string) (*Kanal, error) {
	if err := protokolDenetle(p); err != nil {
		return nil, err
	}
	ilk, err := merhabaOkuP(c, p)
	if err != nil {
		return nil, err
	}
	k, _, err := sunucuElP(c, ilk, p)
	if err != nil {
		return nil, err
	}
	return &Kanal{k: k}, nil
}

// Yaz, v'yi JSON olarak tek bir şifreli çerçevede gönderir.
func (k *Kanal) Yaz(v any) error { return k.k.yaz(v) }

// Oku, sıradaki şifreli çerçeveyi çözüp JSON olarak v'ye okur.
func (k *Kanal) Oku(v any) error { return k.k.oku(v) }

// YazHam, veriyi (en çok AzamiHamVeri bayt) olduğu gibi tek bir şifreli
// çerçevede gönderir.
func (k *Kanal) YazHam(veri []byte) error { return k.k.yazHam(veri) }

// OkuHam, sıradaki şifreli çerçevenin verisini döndürür.
func (k *Kanal) OkuHam() ([]byte, error) { return k.k.okuHam() }

// Bag, kanala özgü ve iki uçta aynı olan 32 baytlık bağlam değeridir. Üst
// protokol kimlik kanıtını bunun üzerine imzalar.
func (k *Kanal) Bag() []byte { return append([]byte(nil), k.k.bag...) }
