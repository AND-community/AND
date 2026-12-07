package updater

import (
	"runtime"
	"strings"
	"testing"
)

// TestDerlemeKodu: CI'ın -ldflags ile gömdüğü commit "Hakkında"da kısa
// hâliyle görünür; aynı sürüm numaralı iki APK'dan hangisinin kurulu olduğu
// böylece anlaşılır.
func TestDerlemeKodu(t *testing.T) {
	eski := Derleme
	t.Cleanup(func() { Derleme = eski })

	Derleme = "f3edd96775a94fcf98e5199aacde0811151d592f"
	if got := DerlemeKodu(); got != "f3edd96" {
		t.Fatalf("DerlemeKodu = %q, f3edd96 bekleniyordu", got)
	}
	satir := DerlemeSatiri()
	if !strings.Contains(satir, runtime.Version()) || !strings.HasSuffix(satir, " · f3edd96") {
		t.Fatalf("DerlemeSatiri = %q", satir)
	}

	Derleme = ""
	// Gömülü kod yoksa satır Go sürümü ve platformla başlar (test ikilisinde
	// vcs bilgisi bulunmadığından genellikle yalnızca bunlardan oluşur).
	if satir := DerlemeSatiri(); !strings.HasPrefix(satir, runtime.Version()+" · "+runtime.GOOS+"/"+runtime.GOARCH) {
		t.Fatalf("DerlemeSatiri (kodsuz) = %q", satir)
	}
}
