//go:build windows

package uygulama

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestUzantiKaydetVeSil(t *testing.T) {
	eskiUz := uzantiRegKok
	eskiProg := progIDRegKok
	ozelKok := `Software\AND-Test-Uzanti-` + t.Name()
	uzantiRegKok = ozelKok + `\.and`
	progIDRegKok = ozelKok + `\AND.Eklenti`
	t.Cleanup(func() {
		_ = UzantiSil()
		_ = registry.DeleteKey(registry.CURRENT_USER, ozelKok)
		uzantiRegKok = eskiUz
		progIDRegKok = eskiProg
	})

	exe := `C:\Programs\AND\and.exe`
	if err := UzantiKaydet(exe); err != nil {
		t.Fatalf("UzantiKaydet: %v", err)
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, progIDRegKok+`\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatalf("komut anahtarı açılamadı: %v", err)
	}
	komut, _, err := k.GetStringValue("")
	k.Close()
	if err != nil || komut != `"`+exe+`" --eklenti-ac "%1"` {
		t.Fatalf("komut = %q, err=%v", komut, err)
	}
	k2, err := registry.OpenKey(registry.CURRENT_USER, uzantiRegKok+`\OpenWithProgids`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatalf("OpenWithProgids açılamadı: %v", err)
	}
	_, _, verr := k2.GetStringValue("AND.Eklenti")
	k2.Close()
	if verr != nil {
		t.Fatalf("OpenWithProgids AND.Eklenti eksik: %v", verr)
	}

	if err := UzantiSil(); err != nil {
		t.Fatalf("UzantiSil: %v", err)
	}
	if _, err := registry.OpenKey(registry.CURRENT_USER, uzantiRegKok, registry.QUERY_VALUE); err == nil {
		t.Fatal(".and kaydı silinmeliydi")
	}
}
