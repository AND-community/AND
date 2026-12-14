//go:build deltax

package mobile

import (
	"testing"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/arayuz/arayuztest"
)

// "deltax" etiketiyle DeltaX mobil katalogdadır; AND'ın API'si yokken de
// çökmez, nedenini gösterir.
func TestMobilDeltaXKatalogda(t *testing.T) {
	_, katalog, fabrikalar := mobilGomuluEklentiler(t.TempDir())
	f := fabrikalar["DeltaX"]
	if f == nil {
		t.Fatalf("DeltaX mobil katalogda yok: %d eklenti", len(katalog))
	}
	s := arayuztest.Yeni(f(nil, t.TempDir()))
	s.Gonder(arayuz.Merhaba{Surum: arayuz.Surum, Dil: "tr"})
	e := s.Ekran()
	if e.Govde == nil {
		t.Fatal("DeltaX ekranı boş")
	}
	arayuztest.Denetle(t, e)
}
