//go:build windows

package webgiris

import (
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

// TestSema_Windows: şema HKCU\Software\Classes altına yazılır ve silinir.
// Test, gerçek "and" anahtarına dokunmamak için geçici bir şema adı kullanır.
func TestSema_Windows(t *testing.T) {
	eski := semaAdi
	semaAdi = "and-test-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	defer func() { semaAdi = eski }()
	exe := `C:\Program Files\AND\and.exe`
	if err := SemaKaydet(exe); err != nil {
		t.Fatal(err)
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\`+semaAdi+`\shell\open\command`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	komut, _, _ := k.GetStringValue("")
	k.Close()
	if komut != `"`+exe+`" --giris "%1"` {
		t.Errorf("komut %q", komut)
	}
	k, _ = registry.OpenKey(registry.CURRENT_USER, `Software\Classes\`+semaAdi, registry.QUERY_VALUE)
	if _, _, err := k.GetStringValue("URL Protocol"); err != nil {
		t.Errorf("URL Protocol yok: %v", err)
	}
	k.Close()
	if err := SemaSil(); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.OpenKey(registry.CURRENT_USER, `Software\Classes\`+semaAdi, registry.QUERY_VALUE); err == nil {
		t.Error("şema silinmedi")
	}
}
