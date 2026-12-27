package pluginapi

import (
	"encoding/json"
	"testing"

	"github.com/lucian95511/and/dil"
)

// Eklenti adını ve açıklamasını plugin.json'da kendisi çevirebilir. Etkin
// dilde çevirisi yoksa AND'ın kataloğu (resmi eklentiler), o da yoksa
// yazıldığı metin geçerlidir.
func TestManifest_GorunenMetinler(t *testing.T) {
	onceki := dil.Etkin()
	t.Cleanup(func() { dil.Ayarla(onceki) })

	var hava Manifest
	if err := json.Unmarshal([]byte(`{"name":"hava","label":"Hava Durumu","description":"Bugünün havası",
		"translations":{"en":{"label":"Weather","description":"Today's weather"},"de":{"label":"Wetter"}}}`), &hava); err != nil {
		t.Fatal(err)
	}
	ingilizce := Manifest{Name: "clock", Label: "Clock", Translations: map[string]ManifestMetni{"tr": {Label: "Saat"}}}
	resmi := Manifest{Name: "ozel_chat", Label: "Özel Chat"}
	adsiz := Manifest{Name: "gizli"}

	for _, d := range []struct {
		dil, ad, aciklama, saat, resmi string
	}{
		{"tr", "Hava Durumu", "Bugünün havası", "Saat", "Özel Chat"},
		{"en", "Weather", "Today's weather", "Clock", "Private Chat"},
		{"de", "Wetter", "Bugünün havası", "Clock", "Privatchat"},
		{"fr", "Hava Durumu", "Bugünün havası", "Clock", "Chat privé"},
	} {
		dil.Ayarla(d.dil)
		if g := hava.GorunenAd(); g != d.ad {
			t.Errorf("%s: ad = %q, beklenen %q", d.dil, g, d.ad)
		}
		if g := hava.GorunenAciklama(); g != d.aciklama {
			t.Errorf("%s: açıklama = %q, beklenen %q", d.dil, g, d.aciklama)
		}
		if g := ingilizce.GorunenAd(); g != d.saat {
			t.Errorf("%s: İngilizce yazılmış eklenti = %q, beklenen %q", d.dil, g, d.saat)
		}
		if g := resmi.GorunenAd(); g != d.resmi {
			t.Errorf("%s: resmi eklenti = %q, beklenen %q", d.dil, g, d.resmi)
		}
		if g := adsiz.GorunenAd(); g != "gizli" {
			t.Errorf("%s: etiketsiz eklenti = %q", d.dil, g)
		}
		if g := adsiz.GorunenAciklama(); g != "" {
			t.Errorf("%s: açıklamasız eklenti = %q", d.dil, g)
		}
	}
}

// Çevirisi olmayan manifest'in JSON'u eskisiyle aynıdır.
func TestManifest_CevirisizAlanYazilmaz(t *testing.T) {
	b, err := json.Marshal(Manifest{Name: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if s := string(b); s != `{"name":"x","label":"","version":"","description":"","author":""}` {
		t.Errorf("manifest = %s", s)
	}
}
