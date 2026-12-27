package main

import (
	"strings"
	"testing"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

func ceviriliManifest() pluginapi.Manifest {
	return pluginapi.Manifest{Name: "hava", Label: "Hava Durumu", Description: "Bugünün havası",
		Translations: map[string]pluginapi.ManifestMetni{"en": {Label: "Weather", Description: "Today's weather"}}}
}

// Paket özeti ve bildirimlerin kaynağı eklentinin kendi çevirisini kullanır.
func TestEklentiAdi_KendiCevirisi(t *testing.T) {
	eklentiTestOrtami(t)
	a := &bildirimAdapter{eklentiler: []pluginmgr.Plugin{{Manifest: ceviriliManifest()}}}
	for kod, beklenen := range map[string][2]string{"tr": {"Hava Durumu", "Bugünün havası"}, "en": {"Weather", "Today's weather"}} {
		dil.Ayarla(kod)
		var b strings.Builder
		paketOzeti(&b, &pluginmgr.Paket{Manifest: ceviriliManifest()})
		icermeli(t, b.String(), beklenen[0], beklenen[1])
		if e := a.kaynakEtiketi("hava"); e != beklenen[0] {
			t.Errorf("%s: bildirim kaynağı = %q", kod, e)
		}
	}
	if e := a.kaynakEtiketi("yok"); e != "yok" {
		t.Errorf("bilinmeyen kaynak = %q", e)
	}
}

// Paket özetinin başlıkları da çevrilir.
func TestPaketOzeti_BasliklarCevrilir(t *testing.T) {
	eklentiTestOrtami(t)
	dil.Ayarla("en")
	var b strings.Builder
	paketOzeti(&b, &pluginmgr.Paket{Manifest: ceviriliManifest(), ArsivOzeti: "ab"})
	icermeli(t, b.String(), "Plugin: ", "Package: ", "Permissions: ")
	for _, k := range []string{"Eklenti:", "Paket:", "İzinler:"} {
		if strings.Contains(b.String(), k) {
			t.Errorf("çevrilmemiş başlık %q:\n%s", k, b.String())
		}
	}
}
