package giris

import (
	"crypto/rand"
	"strings"
)

// crockford, eşleşme kodunun alfabesidir (Crockford base32: I, L, O, U yok).
const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// KodUret, 40 bitlik rastgele bir eşleşme kodudur, "XXXX-XXXX" biçiminde.
// Sayfada ve AND'ın onay penceresinde aynı kod görünür; kullanıcı başka bir
// cihazdan giriş yaparken bunu AND'a yazar.
func KodUret() string {
	var b [5]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // crypto/rand yalnızca işletim sistemi bozuksa hata verir
	}
	v := uint64(b[0])<<32 | uint64(b[1])<<24 | uint64(b[2])<<16 | uint64(b[3])<<8 | uint64(b[4])
	var k [9]byte
	for i := 8; i >= 0; i-- {
		if i == 4 {
			k[i] = '-'
			continue
		}
		k[i] = crockford[v&31]
		v >>= 5
	}
	return string(k[:])
}

// KodNormalize, kullanıcının yazdığı kodu karşılaştırılabilir biçime getirir:
// büyük harf, tire ve boşluk yok, O→0, I/L→1. Sonuç 8 geçerli karakter
// değilse false döner.
func KodNormalize(s string) (string, bool) {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		switch r {
		case '-', ' ':
			continue
		case 'O':
			r = '0'
		case 'I', 'L':
			r = '1'
		}
		if r > 127 || !strings.ContainsRune(crockford, r) {
			return "", false
		}
		b.WriteRune(r)
	}
	if b.Len() != 8 {
		return "", false
	}
	return b.String(), true
}
