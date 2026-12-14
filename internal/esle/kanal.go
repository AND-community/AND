package esle

// kanal.go — el sıkışma ve şifreli kanal.
//
// El sıkışma (istemci: yeni cihaz, sunucu: hesabı veren cihaz):
//
//	istemci → sunucu  {p, taahhut: SHA-256(p | "taahhut" | istemciPub | Na)}
//	sunucu → istemci  {p, pub: sunucuPub, nonce: Nb}       (ya da {p, hata})
//	istemci → sunucu  {p, pub: istemciPub, nonce: Na}      (taahhüt denetlenir)
//
// İki taraf X25519 ortak sırrından HKDF-SHA256 ile her yön için ayrı bir
// AES-256-GCM anahtarı ve iki ekranda gösterilen 6 haneli kodu türetir; tuz,
// iki açık anahtarla iki rastgele sayının özetidir. Taahhüt, ortadaki bir
// saldırganın kendi anahtarını iki taraftaki kodlar tutana dek deneyerek
// seçmesini önler: istemcinin anahtarı ve Na, sunucunun anahtarı ve Nb
// görülmeden sabitlenir; sunucununki de istemcininkinden önce gönderilir.
// Bu yüzden kodların tutması, ortada biri varken milyonda birdir.
//
// Aynı ortak sırdan 32 baytlık bir bağlam değeri de türetilir (kanal.bag):
// kanala özgüdür ve iki uçta aynıdır. and-kimlik-v1 (bkz. kimlik.go) iki
// tarafın kimlik anahtarıyla bu değeri imzalatır; ortadaki biri bir kanalda
// aldığı imzayı başka bir kanala taşıyamaz.
//
// Çerçeve: 4 baytlık uzunluk (büyük sonlu) + veri; el sıkışma JSON'u en çok
// 1 KiB, şifreli çerçeveler en çok 64 KiB.

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
)

const (
	azamiCerceve = 64 << 10
	azamiMerhaba = 1 << 10
	nonceBoyu    = 16
)

func cerceveYaz(w io.Writer, veri []byte) error {
	if len(veri) > azamiCerceve {
		return fmt.Errorf("%w: çerçeve çok büyük", ErrProtokol)
	}
	b := make([]byte, 4, 4+len(veri))
	binary.BigEndian.PutUint32(b, uint32(len(veri)))
	_, err := w.Write(append(b, veri...))
	return err
}

func cerceveOku(r io.Reader, azami int) ([]byte, error) {
	var u [4]byte
	if _, err := io.ReadFull(r, u[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(u[:])
	if n > uint32(azami) {
		return nil, fmt.Errorf("%w: %d baytlık çerçeve sınırı aşıyor", ErrProtokol, n)
	}
	veri := make([]byte, n)
	if _, err := io.ReadFull(r, veri); err != nil {
		return nil, err
	}
	return veri, nil
}

// merhaba, el sıkışmanın şifresiz mesajlarıdır.
type merhaba struct {
	P       string `json:"p"`
	Taahhut []byte `json:"taahhut,omitempty"`
	Pub     []byte `json:"pub,omitempty"`
	Nonce   []byte `json:"nonce,omitempty"`
	Hata    string `json:"hata,omitempty"`
}

func merhabaYaz(c net.Conn, m merhaba) error {
	veri, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return cerceveYaz(c, veri)
}

func merhabaOku(c net.Conn) (merhaba, error) { return merhabaOkuP(c, Protokol) }

// merhabaOkuP, p protokolünün el sıkışma mesajını okur; başka bir protokolün
// mesajı reddedilir.
func merhabaOkuP(c net.Conn, p string) (merhaba, error) {
	var m merhaba
	veri, err := cerceveOku(c, azamiMerhaba)
	if err != nil {
		return m, err
	}
	if json.Unmarshal(veri, &m) != nil || m.P != p {
		return m, fmt.Errorf("%w: tanınmayan el sıkışma", ErrProtokol)
	}
	return m, nil
}

func taahhut(p string, pub, nonce []byte) []byte {
	h := sha256.New()
	h.Write([]byte(p + " taahhut"))
	h.Write(pub)
	h.Write(nonce)
	return h.Sum(nil)
}

func rastgele(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

// turet, ortak sırdan iki yönün anahtarlarını, kanalın bağlam değerini ve
// kodu türetir. Tüm türetmeler p protokol adına bağlıdır: aynı ortak sır
// başka bir protokolde başka anahtarlar verir.
func turet(p string, paylasilan, istemciPub, sunucuPub, na, nb []byte) (istemciAnahtar, sunucuAnahtar, bag []byte, kod string, err error) {
	h := sha256.New()
	for _, parca := range [][]byte{[]byte(p), istemciPub, sunucuPub, na, nb} {
		h.Write(parca)
	}
	tuz := h.Sum(nil)
	if istemciAnahtar, err = hkdf.Key(sha256.New, paylasilan, tuz, p+" istemci", 32); err != nil {
		return
	}
	if sunucuAnahtar, err = hkdf.Key(sha256.New, paylasilan, tuz, p+" sunucu", 32); err != nil {
		return
	}
	if bag, err = hkdf.Key(sha256.New, paylasilan, tuz, p+" bag", 32); err != nil {
		return
	}
	kb, err := hkdf.Key(sha256.New, paylasilan, tuz, p+" kod", 8)
	if err != nil {
		return
	}
	kod = fmt.Sprintf("%06d", binary.BigEndian.Uint64(kb)%1_000_000)
	return
}

// kanal, el sıkışmadan sonraki şifreli mesajlaşmadır. Her yönün kendi
// anahtarı ve sayacı vardır; nonce sayaçtan gelir, hiç tekrarlanmaz.
type kanal struct {
	c              net.Conn
	gonder, al     cipher.AEAD
	gSayac, aSayac uint64
	bag            []byte // kanala özgü bağlam değeri (bkz. turet)
}

func yeniKanal(c net.Conn, gonderAnahtar, alAnahtar, bag []byte) (*kanal, error) {
	g, err := aead(gonderAnahtar)
	if err != nil {
		return nil, err
	}
	a, err := aead(alAnahtar)
	if err != nil {
		return nil, err
	}
	return &kanal{c: c, gonder: g, al: a, bag: bag}, nil
}

func aead(anahtar []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(anahtar)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

func sayacNonce(n uint64) []byte {
	b := make([]byte, 12)
	binary.BigEndian.PutUint64(b[4:], n)
	return b
}

func (k *kanal) yaz(v any) error {
	veri, err := json.Marshal(v)
	if err != nil {
		return err
	}
	k.gSayac++
	return cerceveYaz(k.c, k.gonder.Seal(nil, sayacNonce(k.gSayac), veri, nil))
}

func (k *kanal) oku(v any) error {
	acik, err := k.okuHam()
	if err != nil {
		return err
	}
	return json.Unmarshal(acik, v)
}

// yazHam, veriyi JSON'a çevirmeden tek bir şifreli çerçevede gönderir; veri
// en çok AzamiHamVeri bayttır.
func (k *kanal) yazHam(veri []byte) error {
	if len(veri) > AzamiHamVeri {
		return fmt.Errorf("%w: çerçeve çok büyük", ErrProtokol)
	}
	k.gSayac++
	return cerceveYaz(k.c, k.gonder.Seal(nil, sayacNonce(k.gSayac), veri, nil))
}

// okuHam, sıradaki şifreli çerçeveyi çözer. Sayaç her çerçevede ilerler:
// çerçevelerin sırası değişir, biri atlanır ya da tekrarlanırsa çözülemez.
func (k *kanal) okuHam() ([]byte, error) {
	veri, err := cerceveOku(k.c, azamiCerceve)
	if err != nil {
		return nil, err
	}
	k.aSayac++
	acik, err := k.al.Open(nil, sayacNonce(k.aSayac), veri, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: çerçeve çözülemedi", ErrProtokol)
	}
	return acik, nil
}

// istemciEl, yeni cihaz tarafının and-esle-v1 el sıkışmasıdır.
func istemciEl(c net.Conn) (*kanal, string, error) { return istemciElP(c, Protokol) }

// istemciElP, istemci tarafının p protokol adıyla el sıkışmasıdır.
func istemciElP(c net.Conn, p string) (*kanal, string, error) {
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, "", err
	}
	pub, na := priv.PublicKey().Bytes(), rastgele(nonceBoyu)
	if err := merhabaYaz(c, merhaba{P: p, Taahhut: taahhut(p, pub, na)}); err != nil {
		return nil, "", err
	}
	m, err := merhabaOkuP(c, p)
	if err != nil {
		return nil, "", err
	}
	switch m.Hata {
	case "":
	case hataMesgul:
		return nil, "", ErrMesgul
	case hataSinir:
		return nil, "", ErrSinir
	default:
		return nil, "", ErrKapali
	}
	if len(m.Nonce) != nonceBoyu {
		return nil, "", fmt.Errorf("%w: eksik rastgele sayı", ErrProtokol)
	}
	karsi, err := ecdh.X25519().NewPublicKey(m.Pub)
	if err != nil {
		return nil, "", fmt.Errorf("%w: geçersiz anahtar", ErrProtokol)
	}
	if err := merhabaYaz(c, merhaba{P: p, Pub: pub, Nonce: na}); err != nil {
		return nil, "", err
	}
	ortak, err := priv.ECDH(karsi)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrProtokol, err)
	}
	ia, sa, bag, kod, err := turet(p, ortak, pub, m.Pub, na, m.Nonce)
	if err != nil {
		return nil, "", err
	}
	k, err := yeniKanal(c, ia, sa, bag)
	return k, kod, err
}

// sunucuEl, hesabı veren tarafın and-esle-v1 el sıkışmasıdır; ilk mesaj
// (taahhüt) çağıran tarafından okunmuştur.
func sunucuEl(c net.Conn, ilk merhaba) (*kanal, string, error) { return sunucuElP(c, ilk, Protokol) }

// sunucuElP, sunucu tarafının p protokol adıyla el sıkışmasıdır.
func sunucuElP(c net.Conn, ilk merhaba, p string) (*kanal, string, error) {
	if len(ilk.Taahhut) != sha256.Size {
		return nil, "", fmt.Errorf("%w: taahhüt yok", ErrProtokol)
	}
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, "", err
	}
	pub, nb := priv.PublicKey().Bytes(), rastgele(nonceBoyu)
	if err := merhabaYaz(c, merhaba{P: p, Pub: pub, Nonce: nb}); err != nil {
		return nil, "", err
	}
	acilim, err := merhabaOkuP(c, p)
	if err != nil {
		return nil, "", err
	}
	if len(acilim.Nonce) != nonceBoyu || !bytes.Equal(taahhut(p, acilim.Pub, acilim.Nonce), ilk.Taahhut) {
		return nil, "", fmt.Errorf("%w: anahtar taahhütle tutmuyor", ErrProtokol)
	}
	karsi, err := ecdh.X25519().NewPublicKey(acilim.Pub)
	if err != nil {
		return nil, "", fmt.Errorf("%w: geçersiz anahtar", ErrProtokol)
	}
	ortak, err := priv.ECDH(karsi)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrProtokol, err)
	}
	ia, sa, bag, kod, err := turet(p, ortak, acilim.Pub, pub, acilim.Nonce, nb)
	if err != nil {
		return nil, "", err
	}
	k, err := yeniKanal(c, sa, ia, bag)
	return k, kod, err
}
