package esle

import (
	"bytes"
	"errors"
	"net"
	"testing"
	"time"
)

// kanalCifti, aynı bağlantının iki ucunda verilen protokol adlarıyla kanal
// kurar.
func kanalCifti(t *testing.T, istemciP, sunucuP string) (*Kanal, *Kanal, error, error) {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	_ = a.SetDeadline(time.Now().Add(5 * time.Second))
	_ = b.SetDeadline(time.Now().Add(5 * time.Second))
	type sonuc struct {
		k   *Kanal
		err error
	}
	ch := make(chan sonuc, 1)
	go func() {
		k, err := KanalKabul(b, sunucuP)
		if err != nil {
			b.Close() // istemci yanıt beklerken takılmasın
		}
		ch <- sonuc{k, err}
	}()
	ik, ierr := KanalAc(a, istemciP)
	if ierr != nil {
		a.Close()
	}
	s := <-ch
	return ik, s.k, ierr, s.err
}

func TestKanal_DisaAcik(t *testing.T) {
	ik, sk, ierr, serr := kanalCifti(t, "and-deneme-v1", "and-deneme-v1")
	if ierr != nil || serr != nil {
		t.Fatalf("el sıkışma: istemci %v, sunucu %v", ierr, serr)
	}
	if !bytes.Equal(ik.Bag(), sk.Bag()) || len(ik.Bag()) != 32 {
		t.Fatal("iki uçta bağlam değeri aynı ve 32 bayt olmalı")
	}
	go func() {
		_ = ik.Yaz(map[string]string{"a": "b"})
		_ = ik.YazHam(bytes.Repeat([]byte{7}, AzamiHamVeri))
	}()
	var m map[string]string
	if err := sk.Oku(&m); err != nil || m["a"] != "b" {
		t.Fatalf("Oku: %v %v", m, err)
	}
	ham, err := sk.OkuHam()
	if err != nil || len(ham) != AzamiHamVeri || ham[0] != 7 {
		t.Fatalf("OkuHam: %d bayt, %v", len(ham), err)
	}
	if err := ik.YazHam(make([]byte, AzamiHamVeri+1)); !errors.Is(err, ErrProtokol) {
		t.Fatalf("sınırı aşan ham çerçeve reddedilmeli: %v", err)
	}
}

// Protokol adı el sıkışmaya ve anahtarlara bağlıdır: başka adla kurulan bir
// uçla kanal açılmaz; and-esle-v1 adıyla da Bilgisayardan bağla'nınkiyle
// aynı kanal kurulur.
func TestKanal_ProtokolAdiBagli(t *testing.T) {
	if _, _, ierr, serr := kanalCifti(t, "and-deneme-v1", "and-baska-v1"); ierr == nil || serr == nil {
		t.Fatalf("farklı protokol adlarıyla kanal kurulmamalı: istemci %v, sunucu %v", ierr, serr)
	}
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	_ = a.SetDeadline(time.Now().Add(5 * time.Second))
	_ = b.SetDeadline(time.Now().Add(5 * time.Second))
	bitti := make(chan error, 1)
	go func() {
		m, err := merhabaOku(b)
		if err == nil {
			_, _, err = sunucuEl(b, m)
		}
		bitti <- err
	}()
	if _, err := KanalAc(a, Protokol); err != nil {
		t.Fatalf("and-esle-v1 adıyla dışa açık istemci: %v", err)
	}
	if err := <-bitti; err != nil {
		t.Fatalf("and-esle-v1 sunucusu: %v", err)
	}
	if _, err := KanalAc(a, ""); err == nil {
		t.Fatal("boş protokol adı reddedilmeli")
	}
}
