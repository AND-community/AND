package webgiris

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"testing"
)

// DNS yeniden bağlama: kötü bir alan adı 127.0.0.1'e çözülse bile köprü
// yalnızca kendi adresiyle (127.0.0.1 / localhost / [::1]) çağrılır.
func TestKopru_HostDenetimi(t *testing.T) {
	s := yeniTestServisi(t, true)
	port := strconv.Itoa(s.Port())
	b, _ := json.Marshal(istekOlustur(t, "https://ornek.com", "ad"))
	gonder := func(host string) int {
		r, _ := http.NewRequestWithContext(context.Background(), "POST", "http://127.0.0.1:"+port+"/giris/v1", bytes.NewReader(b))
		r.Host = host
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://ornek.com")
		y, err := http.DefaultClient.Do(r)
		if err != nil {
			return -1
		}
		y.Body.Close()
		return y.StatusCode
	}
	for _, h := range []string{"kotu.com:" + port, "kotu.com", "127.0.0.1.nip.io:" + port, "127.0.0.1:1"} {
		if k := gonder(h); k != http.StatusMisdirectedRequest {
			t.Errorf("Host %q: %d, 421 bekleniyordu", h, k)
		}
	}
	olayYok(t, s)
	// Doğru adlar geçer (kullanıcı onayı beklenir; olay gelir).
	go gonder("localhost:" + port)
	o := s.olayBekle()
	if o.Onay == nil {
		t.Fatalf("localhost: %+v", o)
	}
	_ = s.Karar(o.Onay.ID, Secim{})
}

func TestAdresIzinli_OzelAraliklar(t *testing.T) {
	yasak := []string{
		"10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254", "0.0.0.0", "0.1.2.3",
		"100.64.0.1", "100.127.255.254", "192.0.0.8", "198.18.0.1", "198.19.255.255", "240.0.0.1", "255.255.255.255",
		"::", "fc00::1", "fd12::1", "fe80::1", "fec0::1", "ff02::1",
		"::ffff:10.0.0.1", "64:ff9b::a00:1", "64:ff9b:1::a00:1", "2002:a00:1::1",
	}
	for _, a := range yasak {
		if adresIzinli(net.ParseIP(a), false) {
			t.Errorf("%s izinli olmamalı", a)
		}
	}
	izinli := []string{"93.184.216.34", "1.1.1.1", "100.128.0.1", "198.20.0.1", "2606:4700::1111", "64:ff9b::5db8:d822", "2002:5db8:d822::1"}
	for _, a := range izinli {
		if !adresIzinli(net.ParseIP(a), false) {
			t.Errorf("%s izinli olmalı", a)
		}
	}
	if adresIzinli(net.ParseIP("127.0.0.1"), false) || !adresIzinli(net.ParseIP("127.0.0.1"), true) {
		t.Error("geri döngü yalnızca geliştirici kipinde")
	}
}
