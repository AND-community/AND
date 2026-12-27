package hizsiniri

import (
	"sync"
	"time"
)

// Kova, anahtar (ör. eş kimliği) başına jeton kovasıdır: her anahtar arka
// arkaya en çok patlama kadar istek yapabilir, sonra her dolum süresinde bir
// istek hakkı kazanır. Ağdan gelen akışları tek bir eşin tüketmesine karşı
// kullanılır. Eşzamanlı kullanılabilir; nil Kova sınırsızdır.
type Kova struct {
	patlama int
	dolum   time.Duration

	mu       sync.Mutex
	kayitlar map[string]time.Time // kovanın tamamen dolacağı an
	temizlik int                  // kayitlar bu sayıya ulaşınca dolmuş kovalar atılır
}

// YeniKova, patlama kadar isteğe izin veren ve her dolum süresinde bir hak
// kazandıran bir sınır kurar.
func YeniKova(patlama int, dolum time.Duration) *Kova {
	return &Kova{patlama: patlama, dolum: dolum, kayitlar: map[string]time.Time{}}
}

// EsitlemeSiniri, geçmiş eşitleme uçlarının eş başına sınırıdır. Yanıtlar
// megabaytlarca olabildiğinden sınırsız istek düğümün bağlantısını ve belleğini
// tüketirdi. Dürüst bir AND aynı eşle dakikada en çok bir iki kez eşitlenir
// (bkz. peersync); sık kopup bağlanan ve birkaç cihazı olan biri de takılmaz.
func EsitlemeSiniri() *Kova { return YeniKova(10, 6*time.Second) }

// Izin, anahtarın şimdi bir istek daha yapıp yapamayacağını söyler ve
// yapabiliyorsa hakkını düşer.
func (k *Kova) Izin(anahtar string) bool {
	if k == nil {
		return true
	}
	return k.izin(anahtar, time.Now())
}

func (k *Kova) izin(anahtar string, simdi time.Time) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	dolacak, var_ := k.kayitlar[anahtar]
	if dolacak.Before(simdi) {
		dolacak = simdi
	}
	dolacak = dolacak.Add(k.dolum)
	if dolacak.Sub(simdi) > time.Duration(k.patlama)*k.dolum {
		return false
	}
	if !var_ && len(k.kayitlar) >= max(k.temizlik, 1024) {
		for a, t := range k.kayitlar {
			if !t.After(simdi) {
				delete(k.kayitlar, a)
			}
		}
		k.temizlik = 2 * len(k.kayitlar)
	}
	k.kayitlar[anahtar] = dolacak
	return true
}
