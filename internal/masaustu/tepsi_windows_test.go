//go:build windows

package masaustu

import (
	"testing"
	"unicode/utf16"
	"unsafe"
)

func TestNotifyIconDataW_BoyutVeHizalama(t *testing.T) {
	var nid notifyIconDataW
	boyut := unsafe.Sizeof(nid)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		if boyut != 976 {
			t.Fatalf("64-bit NOTIFYICONDATAW boyutu 976 olmalı, gelen: %d", boyut)
		}
	} else if boyut != 956 {
		t.Fatalf("32-bit NOTIFYICONDATAW boyutu 956 olmalı, gelen: %d", boyut)
	}
}

func TestUTF16Kopyala(t *testing.T) {
	var kucuk [5]uint16
	utf16Kopyala(kucuk[:], "AND arka plan")
	if kucuk[4] != 0 {
		t.Fatalf("son karakter NUL olmalı: %v", kucuk)
	}
	if got := string(utf16.Decode(kucuk[:4])); got != "AND " {
		t.Fatalf("kırpılan metin = %q, beklenen %q", got, "AND ")
	}
}

func TestWinPencere_ArkaPlanDurumu(t *testing.T) {
	p := &winPencere{c: make(chan struct{})}
	if p.arkaPlan.Load() || p.zorlaKapat.Load() {
		t.Fatal("başlangıçta arkaPlan ve zorlaKapat false olmalı")
	}
	p.arkaPlandaTut(true)
	if !p.arkaPlan.Load() {
		t.Fatal("arkaPlandaTut(true) etkinleştirmedi")
	}
	p.kapat()
	if !p.zorlaKapat.Load() {
		t.Fatal("kapat() zorlaKapat bayrağını ayarlamalı")
	}
}
