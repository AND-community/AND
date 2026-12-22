package pluginapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

// yayinDosya, aboneleri gerçek aktarım yöneticisi gibi yöneten bir dosya
// arka ucudur: abone yokken gelen istek kimseye ulaşmaz.
type yayinDosya struct {
	mockFile
	mu       sync.Mutex
	onaylar  []chan FileConsentReq
	dosyalar []chan FileMsg
	bitenler map[string]bool // artık yanıt beklemeyen onaylar
}

func (y *yayinDosya) SubscribeConsent() chan FileConsentReq {
	y.mu.Lock()
	defer y.mu.Unlock()
	ch := make(chan FileConsentReq, 16)
	y.onaylar = append(y.onaylar, ch)
	return ch
}

func (y *yayinDosya) UnsubscribeConsent(ch chan FileConsentReq) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.onaylar = slices.DeleteFunc(y.onaylar, func(c chan FileConsentReq) bool { return c == ch })
}

func (y *yayinDosya) Subscribe() chan FileMsg {
	y.mu.Lock()
	defer y.mu.Unlock()
	ch := make(chan FileMsg, 16)
	y.dosyalar = append(y.dosyalar, ch)
	return ch
}

func (y *yayinDosya) Unsubscribe(ch chan FileMsg) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.dosyalar = slices.DeleteFunc(y.dosyalar, func(c chan FileMsg) bool { return c == ch })
}

func (y *yayinDosya) ConsentPending(id string) bool {
	y.mu.Lock()
	defer y.mu.Unlock()
	return !y.bitenler[id]
}

func (y *yayinDosya) yayinla(idler ...string) {
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, id := range idler {
		for _, ch := range y.onaylar {
			ch <- FileConsentReq{TransferID: id}
		}
		for _, ch := range y.dosyalar {
			ch <- FileMsg{Filename: id}
		}
	}
}

func (y *yayinDosya) abone() (onay, dosya int) {
	y.mu.Lock()
	defer y.mu.Unlock()
	return len(y.onaylar), len(y.dosyalar)
}

func (y *yayinDosya) aboneBekle(t *testing.T, onay, dosya int) {
	t.Helper()
	for son := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		o, d := y.abone()
		if o == onay && d == dosya {
			return
		}
		if time.Now().After(son) {
			t.Fatalf("abone sayısı onay=%d dosya=%d; beklenen %d, %d", o, d, onay, dosya)
		}
	}
}

// uctanYokla, uç noktayı bir kez çağırıp gelen adları (onay kimliği ya da dosya
// adı) döndürür.
func uctanYokla(t *testing.T, base, anahtar, yol string) []string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+yol, nil)
	req.Header.Set("X-And-Token", anahtar)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Error(err)
		return nil
	}
	defer resp.Body.Close()
	var v []struct {
		TransferID string `json:"transfer_id"`
		Filename   string `json:"filename"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Error(err)
	}
	var out []string
	for _, x := range v {
		out = append(out, x.TransferID+x.Filename)
	}
	return out
}

func yoklamaSunucusu(t *testing.T) (*yayinDosya, *Server, string) {
	t.Helper()
	y := &yayinDosya{bitenler: map[string]bool{}}
	srv := NewServer(nil, nil, nil, nil, y, nil, nil, "", nil)
	adres, _, err := srv.Start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return y, srv, "http://" + adres
}

// Aynı anda gelen istekler ve iki yoklama arasında gelenler kaybolmaz.
// Eskiden her yoklama kendi aboneliğini açıp kapatıyor, ilkinden sonrakiler
// abonelikle birlikte siliniyordu.
func TestYoklama_AyniAndaGelenlerKaybolmaz(t *testing.T) {
	y, srv, base := yoklamaSunucusu(t)
	anahtar, geriAl, err := srv.EklentiAnahtari("deneme", []string{IzinDosya})
	if err != nil {
		t.Fatal(err)
	}
	defer geriAl()
	for i, yol := range []string{"/api/v1/file/consent-poll", "/api/v1/file/poll"} {
		ilk := make(chan []string, 1)
		go func() { ilk <- uctanYokla(t, base, anahtar, yol) }()
		if i == 0 {
			y.aboneBekle(t, 1, 0)
		} else {
			y.aboneBekle(t, 1, 1)
		}
		y.yayinla("a", "b")
		gelen := <-ilk
		y.yayinla("c") // yoklamalar arasındaki boşluk
		for len(gelen) < 3 {
			yeni := uctanYokla(t, base, anahtar, yol)
			if len(yeni) == 0 {
				break
			}
			gelen = append(gelen, yeni...)
		}
		if i == 1 {
			gelen = gelen[:min(3, len(gelen))]
		}
		if !slices.Equal(gelen, []string{"a", "b", "c"}) {
			t.Fatalf("%s: gelenler %v, beklenen [a b c]", yol, gelen)
		}
	}
}

// Eklenti kapanınca (anahtarı geri alınınca) aboneliği de hemen biter: AND
// onayı gösterecek biri varmış gibi beklemez.
func TestYoklama_AnahtarGeriAlininca(t *testing.T) {
	y, srv, base := yoklamaSunucusu(t)
	anahtar, geriAl, err := srv.EklentiAnahtari("deneme", []string{IzinDosya})
	if err != nil {
		t.Fatal(err)
	}
	bitti := make(chan struct{})
	go func() { uctanYokla(t, base, anahtar, "/api/v1/file/consent-poll"); close(bitti) }()
	y.aboneBekle(t, 1, 0)
	y.yayinla("a")
	<-bitti
	y.aboneBekle(t, 1, 0)
	geriAl()
	y.aboneBekle(t, 0, 0)
}

// Süresi dolmuş ya da başka bir eklentinin yanıtladığı onay gösterilmez.
func TestYoklama_YanitlanmisOnayGelmez(t *testing.T) {
	y, srv, base := yoklamaSunucusu(t)
	anahtar, geriAl, err := srv.EklentiAnahtari("deneme", []string{IzinDosya})
	if err != nil {
		t.Fatal(err)
	}
	defer geriAl()
	y.bitenler["eski"] = true
	ilk := make(chan []string, 1)
	go func() { ilk <- uctanYokla(t, base, anahtar, "/api/v1/file/consent-poll") }()
	y.aboneBekle(t, 1, 0)
	y.yayinla("eski", "yeni")
	if got := <-ilk; !slices.Equal(got, []string{"yeni"}) {
		t.Fatalf("gelen onaylar %v", got)
	}
}

// Tam yetkili (eklenti olmayan) istemcinin aboneliği istekle birlikte biter.
func TestYoklama_TamYetkiliAboneligiKapanir(t *testing.T) {
	y, srv, base := yoklamaSunucusu(t)
	ilk := make(chan []string, 1)
	go func() { ilk <- uctanYokla(t, base, srv.token, "/api/v1/file/poll") }()
	y.aboneBekle(t, 0, 1)
	var idler []string
	for i := range 5 {
		idler = append(idler, strconv.Itoa(i))
	}
	y.yayinla(idler...)
	got := <-ilk
	if len(got) == 0 || got[0] != "0" {
		t.Fatalf("gelenler %v", got)
	}
	y.aboneBekle(t, 0, 0)
}
