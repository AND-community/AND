package pluginapi

import (
	"crypto/sha256"
	"net/http"
	"sync"
	"time"
)

// yoklama.go — uzun yoklama uçlarının (dosya bildirimi, dosya onayı) eklenti
// başına kalıcı aboneliği.
//
// Eklenti bir yanıt alıp yeniden sorana kadar geçen sürede ve aynı anda
// birden çok ileti geldiğinde, her isteğin kendi aboneliğini açıp kapatması
// ilkinden sonrakileri siliyordu: DeltaX'e art arda gelen paketlerin
// yalnızca biri işleniyor, ötekiler gönderene "reddedildi" görünüyordu.

const (
	// yoklamaSuresi, bir yoklama isteğinin ileti beklediği en uzun süredir.
	yoklamaSuresi = 5 * time.Second
	// yoklamaBoslugu, eklentinin iki yoklaması arasında aboneliğin açık
	// tutulduğu en uzun süredir. Kullanıcıya bir onay sorarken yoklamayı
	// durduran eklentileri de kapsar (onay isteği 30 sn'de düşer).
	yoklamaBoslugu = 45 * time.Second
	// enCokYoklama, abonelik kalıcı olmadığında tek yanıtla gidebilecek en
	// fazla iletidir.
	enCokYoklama = 32
)

type anahtarKimligi = [sha256.Size]byte

type kaliciAbonelik[T any] struct {
	ch     chan T
	mesgul bool        // bir yoklama isteği o an bu kanalı okuyor
	bitti  bool        // anahtar geri alındı; istek bitince kapanır
	sure   *time.Timer // boştayken: yoklamaBoslugu sonunda kapatır
}

// yoklamalar, bir uç noktanın aboneliklerini API anahtarına göre tutar.
type yoklamalar[T any] struct {
	mu    sync.Mutex
	kayit map[anahtarKimligi]*kaliciAbonelik[T]
}

// al, y'nin aboneliğini verir; kalici, aboneliğin istekten sonra da açık
// kalacağıdır. Eklentiye ait olmayan (ör. VS Code) isteklerde ve aynı
// anahtarla süren başka bir yoklama varken abonelik yalnızca o isteğindir.
func (k *yoklamalar[T]) al(y yetki, ac func() chan T, kapat func(chan T)) (ch chan T, kalici bool, birak func()) {
	k.mu.Lock()
	defer k.mu.Unlock()
	a := k.kayit[y.kimlik]
	if y.eklenti == "" || (a != nil && (a.mesgul || a.bitti)) {
		ch = ac()
		return ch, false, func() { kapat(ch) }
	}
	if a == nil {
		a = &kaliciAbonelik[T]{ch: ac()}
		if k.kayit == nil {
			k.kayit = map[anahtarKimligi]*kaliciAbonelik[T]{}
		}
		k.kayit[y.kimlik] = a
	} else {
		a.sure.Stop()
	}
	a.mesgul = true
	return a.ch, true, func() {
		k.mu.Lock()
		defer k.mu.Unlock()
		a.mesgul = false
		if a.bitti {
			k.kapatKilitli(y.kimlik, a, kapat)
			return
		}
		var sure *time.Timer
		sure = time.AfterFunc(yoklamaBoslugu, func() {
			k.mu.Lock()
			defer k.mu.Unlock()
			// Süre dolarken yeni bir yoklama başlamış (ve belki bitmiş)
			// olabilir: o zaman geçerli zamanlayıcı bu değildir.
			if !a.mesgul && a.sure == sure {
				k.kapatKilitli(y.kimlik, a, kapat)
			}
		})
		a.sure = sure
	}
}

func (k *yoklamalar[T]) kapatKilitli(kimlik anahtarKimligi, a *kaliciAbonelik[T], kapat func(chan T)) {
	if k.kayit[kimlik] != a {
		return
	}
	delete(k.kayit, kimlik)
	kapat(a.ch)
}

// bitir, anahtarı geri alınan eklentinin aboneliğini kapatır; süren bir
// yoklama varsa abonelik o istek bitince kapanır.
func (k *yoklamalar[T]) bitir(kimlik anahtarKimligi, kapat func(chan T)) {
	k.mu.Lock()
	defer k.mu.Unlock()
	a := k.kayit[kimlik]
	if a == nil {
		return
	}
	if a.mesgul {
		a.bitti = true
		return
	}
	a.sure.Stop()
	k.kapatKilitli(kimlik, a, kapat)
}

// yokla, bir ileti gelene kadar en çok yoklamaSuresi bekler. gecerli, artık
// ilgisi kalmamış iletileri eler. Kalıcı abonelikte her yanıt tek ileti
// taşır (eklentiler dizinin ilkini işler), gerisi sonraki yoklamaya kalır;
// değilse bekleyen her şey aynı yanıtla gider.
func yokla[T any](r *http.Request, k *yoklamalar[T], ac func() chan T, kapat func(chan T), gecerli func(T) bool) []T {
	y, _ := r.Context().Value(yetkiAnahtari{}).(yetki)
	ch, kalici, birak := k.al(y, ac, kapat)
	defer birak()
	out := []T{}
	sure := time.NewTimer(yoklamaSuresi)
	defer sure.Stop()
	for len(out) == 0 {
		select {
		case v, ok := <-ch:
			if !ok {
				return out
			}
			if gecerli(v) {
				out = append(out, v)
			}
		case <-sure.C:
			return out
		case <-r.Context().Done():
			return out
		}
	}
	for !kalici && len(out) < enCokYoklama {
		select {
		case v, ok := <-ch:
			if !ok {
				return out
			}
			if gecerli(v) {
				out = append(out, v)
			}
		default:
			return out
		}
	}
	return out
}
