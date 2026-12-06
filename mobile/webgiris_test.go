package mobile

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	agiris "github.com/AND-community/AND/giris"
)

// TestMain: testler köprünün gerçek portlarını (47391-47393) kullanmaz; bu
// bilgisayarda AND açık olabilir.
func TestMain(m *testing.M) {
	webGirisPortlari = []int{bosPort(), bosPort(), bosPort()}
	os.Exit(m.Run())
}

func bosPort() int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// kopruyeGonder, köprüye tarayıcı gibi bir giriş isteği yapar ve durum kodunu döner.
func kopruyeGonder(port int) (int, error) {
	ist, err := agiris.IstekUret("https://ornek.com", "", "Örnek", []string{"ad"}, nil, time.Now())
	if err != nil {
		return 0, err
	}
	govde, _ := json.Marshal(ist)
	r, _ := http.NewRequest("POST", "http://127.0.0.1:"+strconv.Itoa(port)+"/giris/v1", bytes.NewReader(govde))
	r.Header.Set("Origin", "https://ornek.com")
	r.Header.Set("Content-Type", "application/json")
	y, err := (&http.Client{Timeout: 3 * time.Second}).Do(r)
	if err != nil {
		return 0, err
	}
	y.Body.Close()
	return y.StatusCode, nil
}

// Telefondaki AND, AND ile Giriş köprüsünü kimlik açılmadan başlatır (tarayıcı
// "kilitli" yanıtı alır) ve Kapat'ta kapatır.
func TestWebGirisKoprusuKimlikAcilmadan(t *testing.T) {
	dugum, err := Baslat(t.TempDir(), testBildirimDinleyici{}, &testDurumDinleyici{})
	if err != nil {
		t.Fatalf("Baslat: %v", err)
	}
	defer dugum.Kapat()
	if dugum.webGiris == nil {
		t.Fatal("AND ile Giriş servisi kurulmadı")
	}
	port := dugum.webGiris.Port()
	if port == 0 {
		t.Fatal("köprü dinlemiyor")
	}
	if kod, err := kopruyeGonder(port); err != nil || kod != http.StatusServiceUnavailable {
		t.Fatalf("kilitliyken köprü = %d, %v; 503 beklenirdi", kod, err)
	}
	dugum.Kapat()
	for i := 0; ; i++ {
		if _, err := kopruyeGonder(port); err != nil {
			break
		}
		if i > 100 {
			t.Fatal("Kapat'tan sonra köprü hâlâ açık")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// GirisBaglantisi (Android'de and:// bağlantısı) nil düğümde, servis yokken ve
// kimlik açılmadan çağrılabilir: panik yok, bağlantı sıraya girer.
func TestGirisBaglantisiGuvenli(t *testing.T) {
	var yok *Dugum
	yok.GirisBaglantisi("and://giris?site=https%3A%2F%2Fornek.com&kod=K7Q4-M2XD")
	(&Dugum{}).GirisBaglantisi("and://giris?site=https%3A%2F%2Fornek.com&kod=K7Q4-M2XD")

	dugum, err := Baslat(t.TempDir(), testBildirimDinleyici{}, &testDurumDinleyici{})
	if err != nil {
		t.Fatalf("Baslat: %v", err)
	}
	defer dugum.Kapat()
	dugum.GirisBaglantisi("and://giris?site=https%3A%2F%2Fornek.com&kod=K7Q4-M2XD")
	dugum.GirisBaglantisi("")
}
