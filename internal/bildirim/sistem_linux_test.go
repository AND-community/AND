//go:build linux

package bildirim

import (
	"slices"
	"strings"
	"testing"
)

func TestLinuxBildirimArgumanlari(t *testing.T) {
	sec := SistemSecenekleri{UygulamaAdi: "AND"}
	b := Bildirim{
		Kaynak:       "ozel_chat",
		KaynakEtiket: "Özel Chat",
		Baslik:       "Yeni mesaj",
		Metin:        "Selam",
		Tur:          TurHata,
		Grup:         "dm-1",
	}
	args := linuxBildirimArgumanlari(sec, b, true)
	for _, want := range []string{
		"-a", "AND",
		"-u", "critical",
		"string:desktop-entry:and",
		"boolean:suppress-sound:true",
		"-i", "and",
		"--", "Özel Chat — Yeni mesaj", "Selam",
	} {
		if !slices.Contains(args, want) {
			t.Fatalf("eksik argüman %q in %v", want, args)
		}
	}
	var hasReplace bool
	for _, a := range args {
		if strings.HasPrefix(a, "string:x-canonical-private-synchronous:and-") {
			hasReplace = true
			break
		}
	}
	if !hasReplace {
		t.Fatalf("x-canonical-private-synchronous eksik: %v", args)
	}
}
