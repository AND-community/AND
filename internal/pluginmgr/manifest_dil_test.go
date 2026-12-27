package pluginmgr

import (
	"reflect"
	"strings"
	"testing"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginapi"
)

// Çeviriler de menüde görünür: ad ve açıklama gibi temizlenir; tanınmayan
// diller ve boş kalanlar atılır.
func TestSanitizeManifest_Ceviriler(t *testing.T) {
	m := pluginapi.Manifest{Name: "hava", Label: "Hava", Translations: map[string]pluginapi.ManifestMetni{
		"en":  {Label: "\x1b[2JWeather", Description: "Today\n's"},
		"xx":  {Label: "?"},
		"de":  {Label: "\x07"},
		"EN ": {Label: "büyük harf"},
	}}
	sanitizeManifest(&m)
	beklenen := map[string]pluginapi.ManifestMetni{"en": {Label: "[2JWeather", Description: "Today's"}}
	if !reflect.DeepEqual(m.Translations, beklenen) {
		t.Errorf("çeviriler = %+v", m.Translations)
	}
	bos := pluginapi.Manifest{Name: "hava", Translations: map[string]pluginapi.ManifestMetni{"xx": {Label: "?"}}}
	sanitizeManifest(&bos)
	if bos.Translations != nil {
		t.Errorf("geçerli çevirisi olmayan manifest = %+v", bos.Translations)
	}
}

// Uyumsuz eklentinin iletisi etkin dilde ve eklentinin o dildeki adıyladır.
func TestUyumlu_EtkinDilde(t *testing.T) {
	onceki := dil.Etkin()
	t.Cleanup(func() { dil.Ayarla(onceki) })
	dil.Ayarla("en")
	err := Uyumlu(Plugin{Manifest: pluginapi.Manifest{Name: "ozel_chat", Label: "Özel Chat", MinAPI: pluginapi.APIVersion + 1}})
	if err == nil || !strings.HasPrefix(err.Error(), "Private Chat needs a newer AND") {
		t.Errorf("ileti = %v", err)
	}
}
