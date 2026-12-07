package esle

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func testAnahtari(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv
}

// testYanitlayicisi, yalnızca 127.0.0.1'i dinleyen bir kimlik yanıtlayıcısı
// açar; udpPort > 0 ise keşif o portta, değilse keşif kapalı.
func testYanitlayicisi(t *testing.T, anahtar ed25519.PrivateKey, udpPort int, paket func() (Paket, error)) *KimlikYanitlayici {
	t.Helper()
	if udpPort == 0 {
		udpPort = -1
	}
	if paket == nil {
		paket = func() (Paket, error) { return testPaketi, nil }
	}
	y, err := KimlikYanitlayiciBaslat(KimlikAyar{Anahtar: anahtar, CihazAdi: "MASAUSTU", Paket: paket, Dinle: "127.0.0.1", UDPPort: udpPort})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(y.Kapat)
	return y
}

func bosUDPPortu(t *testing.T) int {
	t.Helper()
	ln, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.LocalAddr().(*net.UDPAddr).Port
}

// yerelKesif, keşfi yalnızca 127.0.0.1'e yönlendirir.
func yerelKesif(t *testing.T) {
	t.Helper()
	eskiY, eskiD := varsayilanYayinlar, araDinle
	varsayilanYayinlar, araDinle = false, "127.0.0.1:0"
	t.Cleanup(func() { varsayilanYayinlar, araDinle = eskiY, eskiD })
}

// TestKimlikAl: kurtarma kodundan üretilen aynı anahtarla aranan cihaz
// keşifte bulunur, iki taraf aynı kimliği kanıtlar, paket onaysız gelir.
func TestKimlikAl(t *testing.T) {
	yerelKesif(t)
	anahtar := testAnahtari(t)
	udp := bosUDPPortu(t)
	testYanitlayicisi(t, anahtar, udp, nil)

	p, err := KimlikAl(context.Background(), anahtar, KimlikArama{Ek: []string{"127.0.0.1"}, Port: udp, Sure: 500 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(p.Kimlik, testPaketi.Kimlik) || p.Ad != "Umut" || p.Gonderen != "MASAUSTU" {
		t.Fatalf("paket = %+v", p)
	}
}

// TestKimlikAl_BaskaKimlik: başka bir kimliği arayana keşifte yanıt
// verilmez; bilgi sızmaz, paket hazırlanmaz.
func TestKimlikAl_BaskaKimlik(t *testing.T) {
	yerelKesif(t)
	udp := bosUDPPortu(t)
	var cagri atomic.Int32
	testYanitlayicisi(t, testAnahtari(t), udp, func() (Paket, error) { cagri.Add(1); return testPaketi, nil })

	_, err := KimlikAl(context.Background(), testAnahtari(t), KimlikArama{Ek: []string{"127.0.0.1"}, Port: udp, Sure: 400 * time.Millisecond})
	if !errors.Is(err, ErrKimlikYok) {
		t.Fatalf("başka kimlik = %v, beklenen ErrKimlikYok", err)
	}
	if cagri.Load() != 0 {
		t.Fatal("paket hazırlanmamalı")
	}
}

// TestKimlikIste_KanitsizIstemci: adresi bilen ama kimliğin anahtarı
// olmayan biri doğrudan bağlansa da paket alamaz.
func TestKimlikIste_KanitsizIstemci(t *testing.T) {
	var cagri atomic.Int32
	y := testYanitlayicisi(t, testAnahtari(t), 0, func() (Paket, error) { cagri.Add(1); return testPaketi, nil })
	adres := "127.0.0.1:" + strconv.Itoa(y.Port())
	if _, err := kimlikIste(context.Background(), adres, testAnahtari(t)); !errors.Is(err, ErrKimlikKaniti) {
		t.Fatalf("kanıtsız istemci = %v, beklenen ErrKimlikKaniti", err)
	}
	if cagri.Load() != 0 {
		t.Fatal("kanıtsız istemciye paket hazırlanmamalı")
	}
}

// TestKimlikIste_SahteYanitlayici: kimliğin anahtarı olmayan bir sunucu
// (ör. ağdaki saldırgan) istemcinin kanıtını kabul etse bile kendi imzasını
// üretemez; istemci gelen paketi kullanmaz.
func TestKimlikIste_SahteYanitlayici(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	sahte := testAnahtari(t)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		ilk, err := merhabaOku(c)
		if err != nil {
			return
		}
		k, _, err := sunucuEl(c, ilk)
		if err != nil {
			return
		}
		var kanit kimlikKaniti
		if k.oku(&kanit) != nil {
			return
		}
		p := Paket{Kimlik: []byte("sahte"), Ad: "Saldirgan"}
		_ = k.yaz(kimlikYaniti{Paket: &p, Imza: ed25519.Sign(sahte, kimlikImzaMetni("sunucu", k.bag))})
	}()
	if _, err := kimlikIste(context.Background(), ln.Addr().String(), testAnahtari(t)); !errors.Is(err, ErrKimlikKaniti) {
		t.Fatalf("sahte yanıtlayıcı = %v, beklenen ErrKimlikKaniti", err)
	}
}

// TestKimlikYanitlayici_Kapat: kapatılan yanıtlayıcıya bağlanılamaz.
func TestKimlikYanitlayici_Kapat(t *testing.T) {
	anahtar := testAnahtari(t)
	y := testYanitlayicisi(t, anahtar, 0, nil)
	adres := "127.0.0.1:" + strconv.Itoa(y.Port())
	y.Kapat()
	if _, err := kimlikIste(context.Background(), adres, anahtar); err == nil {
		t.Fatal("kapatılan yanıtlayıcıdan paket gelmemeli")
	}
}
