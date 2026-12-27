package hizsiniri

import (
	"fmt"
	"testing"
	"time"
)

func TestKova_PatlamaVeDolum(t *testing.T) {
	k := YeniKova(3, 2*time.Second)
	for i := range 3 {
		if !k.izin("es", simdi) {
			t.Fatalf("%d. istek patlama payı içinde", i+1)
		}
	}
	if k.izin("es", simdi) || k.izin("es", simdi.Add(time.Second)) {
		t.Fatal("pay bitince reddedilmeli")
	}
	if !k.izin("baska", simdi) {
		t.Fatal("başka eşin payı ayrı olmalı")
	}
	if !k.izin("es", simdi.Add(2*time.Second)) {
		t.Fatal("dolum süresi geçince bir istek daha kabul edilmeli")
	}
	if k.izin("es", simdi.Add(2*time.Second)) {
		t.Fatal("dolum süresinde yalnızca bir istek kazanılmalı")
	}
	for i := range 3 {
		if !k.izin("es", simdi.Add(time.Hour)) {
			t.Fatalf("uzun aradan sonra patlama payı tam dolmalı: %d", i)
		}
	}
	if k.izin("es", simdi.Add(time.Hour)) {
		t.Fatal("pay patlama sınırını aşmamalı")
	}
}

// TestKova_BellekSiniri: payı yeniden dolmuş eşlerin kaydı tutulmaz.
func TestKova_BellekSiniri(t *testing.T) {
	k := YeniKova(3, time.Second)
	for i := range 20000 {
		k.izin(fmt.Sprint("es", i), simdi.Add(time.Duration(i)*time.Second))
	}
	if n := len(k.kayitlar); n > 2048 {
		t.Fatalf("dolu kovalar unutulmalı, %d kayıt var", n)
	}
}

// TestKova_NilSinirsiz: kurulmamış bir sınır her isteğe izin verir.
func TestKova_NilSinirsiz(t *testing.T) {
	var k *Kova
	if !k.Izin("es") {
		t.Fatal("nil kova izin vermeli")
	}
}
