package masaustu

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

// ceviren, ekranını etkin dilde çizen sıradan bir eklentidir: dil mesajını
// kendisi işlemez.
type ceviren struct{}

func (ceviren) Init() tea.Cmd                         { return nil }
func (c ceviren) Update(tea.Msg) (tea.Model, tea.Cmd) { return c, nil }
func (ceviren) View() string                          { return "" }
func (ceviren) Arayuz() arayuz.Ekran                  { return arayuz.Ekran{Baslik: dil.T("vazgeç")} }

// trBaslat, testi Türkçe başlatır; bitince önceki dile döner ve dil onayı
// beklemesini kısaltır.
func trBaslat(t *testing.T, bekleme time.Duration) {
	t.Helper()
	oncekiDil, oncekiSure := dil.Etkin(), dilOnaySuresi
	dil.Ayarla("tr")
	dilOnaySuresi = bekleme
	t.Cleanup(func() { dil.Ayarla(oncekiDil); dilOnaySuresi = oncekiSure })
}

func dilSecildi(t *testing.T, d *deneme, kod string) {
	t.Helper()
	if w := d.gonder("/api/dil", map[string]string{"kod": kod}); w.Code != http.StatusOK {
		t.Fatalf("dil = %d %s", w.Code, w.Body)
	}
}

// dilUyarisi, sure içinde yayınlanan "yeniden başlatılınca geçer" uyarısıdır
// (gelmezse boş).
func dilUyarisi(c chan olay, sure time.Duration) string {
	son := time.After(sure)
	for {
		select {
		case o := <-c:
			if o.tur == "eklenti-dil" {
				var s string
				_ = json.Unmarshal(o.veri, &s)
				return s
			}
		case <-son:
			return ""
		}
	}
}

// Kullanıcı dili değiştirince açık eklenti yeniden başlatılmadan yeni dile
// geçer; onaylayan eklenti için uyarı çıkmaz.
func TestDil_AcikEklentiyeGecer(t *testing.T) {
	trBaslat(t, time.Second)
	d := yeniDeneme(t)
	c := d.u.yayin.abone()
	defer d.u.yayin.birak(c)
	o := arayuzBaslat(t, d, "ceviren", nil)
	ekranBekle(t, d, o.id, baslikOlsun("vazgeç"))
	dilSecildi(t, d, "en")
	ekranBekle(t, d, o.id, baslikOlsun("cancel"))
	if u := dilUyarisi(c, 2*time.Second); u != "" {
		t.Errorf("yeni dile geçen eklenti için uyarı: %q", u)
	}
	dilSecildi(t, d, "de")
	ekranBekle(t, d, o.id, baslikOlsun("abbrechen"))
}

// AND'la aynı süreçte çalışan (mobil) eklenti de ekranını yeniler.
func TestDil_SurecIciEklentiyeGecer(t *testing.T) {
	trBaslat(t, time.Second)
	d := yeniDeneme(t)
	o, err := d.u.arayuz.icBaslat("ic", "İç", ceviren{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.u.arayuz.hepsiniDurdur)
	ekranBekle(t, d, o.id, baslikOlsun("vazgeç"))
	dilSecildi(t, d, "en")
	ekranBekle(t, d, o.id, baslikOlsun("cancel"))
}

// Dil mesajını tanımayan (eski) eklenti için kullanıcıya, eklentinin yeniden
// başlatılınca yeni dile geçeceği yeni dilde ve görünen adıyla söylenir.
// Eklentinin açıldığı dile dönülürse söylenecek bir şey kalmaz.
func TestDil_OnaylamayanEklentiSoylenir(t *testing.T) {
	trBaslat(t, 300*time.Millisecond)
	d, _ := cekirdekli(t, pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "deneme", Label: "Eski Eklenti"}, Enabled: true})
	c := d.u.yayin.abone()
	defer d.u.yayin.birak(c)
	o := arayuzBaslat(t, d, "gelecek", nil)
	ekranBekle(t, d, o.id, baslikOlsun("sonra"))
	dilSecildi(t, d, "en")
	if u := dilUyarisi(c, 5*time.Second); !strings.Contains(u, "Eski Eklenti") || strings.Contains(u, "yeniden") {
		t.Fatalf("uyarı = %q", u)
	}
	dilSecildi(t, d, "tr")
	if u := dilUyarisi(c, time.Second); u != "" {
		t.Errorf("eklentinin kendi diline dönülünce uyarı: %q", u)
	}
	// Aynı dil yeniden seçilirse bir şey değişmez.
	dilSecildi(t, d, "tr")
	if u := dilUyarisi(c, time.Second); u != "" {
		t.Errorf("aynı dilde uyarı: %q", u)
	}
}

// Kapanmış eklenti için uyarı çıkmaz.
func TestDil_KapanmisEklentiSoylenmez(t *testing.T) {
	trBaslat(t, 200*time.Millisecond)
	d := yeniDeneme(t)
	c := d.u.yayin.abone()
	defer d.u.yayin.birak(c)
	o := arayuzBaslat(t, d, "coker", nil)
	ekranBekle(t, d, o.id, func(g map[string]any) bool { return g["bitti"] == true })
	dilSecildi(t, d, "en")
	if u := dilUyarisi(c, time.Second); u != "" {
		t.Errorf("kapanmış eklenti için uyarı: %q", u)
	}
}

// Terminaldeki eklentiye dil değişikliği iletilemez; o da söylenir.
func TestDil_TerminalEklentisiSoylenir(t *testing.T) {
	trBaslat(t, 200*time.Millisecond)
	d, _ := cekirdekli(t, pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "uc", Label: "Uçbirim"}, Enabled: true})
	c := d.u.yayin.abone()
	defer d.u.yayin.birak(c)
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), sahteEklentiDegiskeni+"=1")
	if _, err := d.u.term.baslat("uc", "Uçbirim", cmd, 80, 25, nil); err != nil {
		t.Skipf("sözde terminal yok: %v", err)
	}
	t.Cleanup(d.u.term.hepsiniDurdur)
	dilSecildi(t, d, "en")
	if u := dilUyarisi(c, 5*time.Second); !strings.Contains(u, "Uçbirim") {
		t.Fatalf("uyarı = %q", u)
	}
}

// Eklentinin web sayfası dili AND.lang ile okur, AND.onLang ile izler:
// dinleyici dil bilinince ve her değişince bir kez çağrılır, yalnızca renkler
// değişince çağrılmaz.
func TestDil_WebSayfasiKoprusu(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node yok: köprü betiği çalıştırılamıyor")
	}
	betik := `
const dinleyiciler = [];
globalThis.window = globalThis;
globalThis.parent = { postMessage() {} };
globalThis.addEventListener = (tur, f) => dinleyiciler.push(f);
globalThis.document = { documentElement: { style: { setProperty() {} } } };
` + eklentiWebSDKJS + `
const gonder = (dil, renk) => dinleyiciler.forEach((f) => f({ source: window.parent, data: { andBridge: 1, tur: "tema", dil, degiskenler: { "--vurgu": renk } } }));
const gelen = [];
const birak = AND.onLang((d) => gelen.push("a:" + d));
gonder("en", "#111");
gonder("en", "#222");
gonder("de", "#222");
AND.onLang((d) => gelen.push("b:" + d));
birak();
gonder("fr", "#222");
console.log(JSON.stringify({ gelen, dil: AND.lang() }));
`
	cikti, err := exec.Command(node, "-e", betik).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, cikti)
	}
	if s := strings.TrimSpace(string(cikti)); s != `{"gelen":["a:en","a:de","b:de","b:fr"],"dil":"fr"}` {
		t.Fatalf("köprü = %s", s)
	}
}

// Dışarıdan kurulan eklentinin plugin.json'daki kendi çevirileri menüde ve
// Ayarlar'daki listede kullanılır.
func TestDil_EklentininKendiAdCevirisi(t *testing.T) {
	trBaslat(t, time.Second)
	d, _ := cekirdekli(t, pluginmgr.Plugin{Enabled: true, Manifest: pluginapi.Manifest{
		Name: "hava", Label: "Hava Durumu", Description: "Bugünün havası",
		Translations: map[string]pluginapi.ManifestMetni{"en": {Label: "Weather", Description: "Today's weather"}},
	}})
	denetle := func(ad, aciklama string) {
		t.Helper()
		if m := jsonCoz(t, d.al("/api/oturum"))["menu"].([]any)[0].(map[string]any); m["etiket"] != ad {
			t.Errorf("menü = %v, beklenen %q", m["etiket"], ad)
		}
		e := jsonCoz(t, d.al("/api/eklentiler"))["eklentiler"].([]any)[0].(map[string]any)
		if e["etiket"] != ad || e["aciklama"] != aciklama {
			t.Errorf("liste = %v / %v, beklenen %q / %q", e["etiket"], e["aciklama"], ad, aciklama)
		}
	}
	denetle("Hava Durumu", "Bugünün havası")
	dilSecildi(t, d, "en")
	denetle("Weather", "Today's weather")
}
