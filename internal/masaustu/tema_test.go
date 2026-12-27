package masaustu

import (
	"fmt"
	"io/fs"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/lucian95511/and/ui"
)

// arayuzCSS, uygulama.css'in masaüstü ve telefon tema değişkenlerini döner
// (telefon bloğu masaüstününkileri ezer).
func arayuzCSS(t *testing.T) (masaustu, telefon map[string]string) {
	t.Helper()
	b, err := webDosyalari.ReadFile("web/uygulama.css")
	if err != nil {
		t.Fatal(err)
	}
	css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(b), "")
	bloklar := regexp.MustCompile(`:root \{([^}]*)\}`).FindAllStringSubmatch(css, -1)
	if len(bloklar) != 2 {
		t.Fatalf("uygulama.css'te %d :root bloğu var, 2 bekleniyordu (masaüstü ve telefon)", len(bloklar))
	}
	coz := func(blok string, temel map[string]string) map[string]string {
		out := map[string]string{}
		for k, v := range temel {
			out[k] = v
		}
		for _, m := range regexp.MustCompile(`(--[\w-]+):\s*([^;]+);`).FindAllStringSubmatch(blok, -1) {
			out[m[1]] = strings.TrimSpace(m[2])
		}
		return out
	}
	masaustu = coz(bloklar[0][1], nil)
	return masaustu, coz(bloklar[1][1], masaustu)
}

var karisimRe = regexp.MustCompile(`^color-mix\(in oklab, var\((--[\w-]+)\) ([\d.]+)%, (#[0-9a-f]{3,6})\)$`)

// cssRengi, "color-mix(in oklab, var(--ton) %9,5, #08080b)" ya da "#rrggbb"
// biçimindeki bir değişkenin verilen temadaki rengidir.
func cssRengi(t *testing.T, degisken map[string]string, ad string, r temaRenk) oklab {
	t.Helper()
	deger := degisken[ad]
	if strings.HasPrefix(deger, "#") {
		return hexOklab(deger)
	}
	m := karisimRe.FindStringSubmatch(deger)
	if m == nil {
		t.Fatalf("%s çözülemedi: %q", ad, deger)
	}
	pay, _ := strconv.ParseFloat(m[2], 64)
	renk := map[string]oklab{"--ton": temaTonu(r.Vurgu, r.SecimZemin), "--vurgu": hexOklab(r.Vurgu)}
	c, ok := renk[m[1]]
	if !ok {
		t.Fatalf("%s beklenmeyen bir değişkene dayanıyor: %q", ad, deger)
	}
	taban := m[3]
	if len(taban) == 4 { // #fff
		taban = "#" + strings.Repeat(taban[1:2], 2) + strings.Repeat(taban[2:3], 2) + strings.Repeat(taban[3:4], 2)
	}
	return c.karistir(pay/100, hexOklab(taban))
}

func kontrast(a, b [3]uint8) float64 {
	parlaklik := func(c [3]uint8) float64 {
		return 0.2126*dogrusal(uint64(c[0])) + 0.7152*dogrusal(uint64(c[1])) + 0.0722*dogrusal(uint64(c[2]))
	}
	x, y := parlaklik(a), parlaklik(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// denenecekTemalar, hazır temalar ve kullanıcının seçebileceği uç renklerdir.
func denenecekTemalar(t *testing.T) []temaRenk {
	t.Helper()
	var out []temaRenk
	for _, tm := range ui.Presets {
		out = append(out, temaRenkleri(tm))
	}
	for _, renk := range []string{"#ffffff", "#000000", "#ffff00", "#00ff00", "#ff0000", "#0000ff", "#ff00ff", "#808080"} {
		o, err := ui.OzelTema(renk)
		if err != nil {
			t.Fatal(err)
		}
		r := temaRenkleri(o)
		r.Ad = "özel " + renk
		out = append(out, r)
	}
	return out
}

// TestTema_YaziKontrasti: ikincil ve soluk yazılar, vurgulu bağlantılar her
// temada (özel renkler dahil) ve her yüzeyde okunur: en az 4,5:1. Yüzeyler de
// her temada aynı koyuluktadır; açık bir vurgu arayüzü ağartmaz.
func TestTema_YaziKontrasti(t *testing.T) {
	masaustu, telefon := arayuzCSS(t)
	yuzeyler := []string{"--zemin", "--yuzey-1", "--yuzey-2", "--yuzey-3", "--kod-zemin"}
	for duzen, degisken := range map[string]map[string]string{"masaüstü": masaustu, "telefon": telefon} {
		koyuluk := map[string]float64{}
		for _, r := range denenecekTemalar(t) {
			for _, y := range yuzeyler {
				zemin := cssRengi(t, degisken, y, r)
				if ilk, ok := koyuluk[y]; !ok {
					koyuluk[y] = zemin.L
				} else if math.Abs(ilk-zemin.L) > 0.001 {
					t.Errorf("%s, %s: %s açıklığı %.3f, öteki temalarda %.3f", duzen, r.Ad, y, zemin.L, ilk)
				}
				if zemin.L > 0.28 {
					t.Errorf("%s, %s: %s koyu değil (açıklık %.3f)", duzen, r.Ad, y, zemin.L)
				}
				for _, yazi := range []string{"--yazi", "--yazi-2", "--yazi-3", "--vurgu-acik"} {
					if k := kontrast(cssRengi(t, degisken, yazi, r).rgb(), zemin.rgb()); k < 4.5 {
						t.Errorf("%s, %s: %s üzerinde %s kontrastı %.2f, en az 4,5 olmalı", duzen, r.Ad, y, yazi, k)
					}
				}
			}
		}
	}
}

// TestTema_PencereRengi: pencerenin başlık çubuğu kenar çubuğuyla (--yuzey-1)
// aynı renktedir; CSS'in açılıştaki tonu da varsayılan temanınkidir (sayfa
// tema gelmeden önce başka bir renkte görünmesin).
func TestTema_PencereRengi(t *testing.T) {
	degisken, _ := arayuzCSS(t)
	for _, tm := range ui.Presets {
		r := temaRenkleri(tm)
		css, z := cssRengi(t, degisken, "--yuzey-1", r).rgb(), zeminRengi(tm)
		if css != z {
			t.Errorf("%s: --yuzey-1 %v, pencere %v", r.Ad, css, z)
		}
		if beklenen := fmt.Sprintf("#%02x%02x%02x", z[0], z[1], z[2]); r.Zemin != beklenen {
			t.Errorf("%s: zemin = %s, beklenen %s", r.Ad, r.Zemin, beklenen)
		}
	}
	varsayilan := temaRenkleri(ui.DefaultTheme())
	if degisken["--ton"] != varsayilan.Ton {
		t.Errorf("uygulama.css --ton = %q, varsayılan temanınki %q", degisken["--ton"], varsayilan.Ton)
	}
	html, err := webDosyalari.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), `<meta name="theme-color" content="`+varsayilan.Zemin+`">`) {
		t.Errorf("index.html theme-color varsayılan temanın zemini (%s) değil", varsayilan.Zemin)
	}
}

func TestOklab(t *testing.T) {
	for _, hex := range []string{"#000000", "#ffffff", "#5f5fff", "#ff8800", "#0e0f1d", "#87d787"} {
		c := hexOklab(hex).rgb()
		if got := fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2]); got != hex {
			t.Errorf("%s OKLab'dan %s olarak döndü", hex, got)
		}
	}
	if c := hexOklab("#ffffff"); math.Abs(c.L-1) > 1e-4 || math.Hypot(c.a, c.b) > 1e-4 {
		t.Errorf("beyaz = %+v", c)
	}
	if hexOklab("bozuk") != (oklab{}) {
		t.Error("bozuk renk siyah sayılmalı")
	}
}

// renkliSahtePencere, başlık çubuğu rengini kaydeden bir penceredir.
type renkliSahtePencere struct {
	sahteArkaPlanPencere
	zeminler [][3]uint8
}

func (p *renkliSahtePencere) zeminDegistir(z [3]uint8) { p.zeminler = append(p.zeminler, z) }

// Tema seçilince açık pencerenin başlık çubuğu da yeni temaya geçer.
func TestTema_BaslikCubuguUyar(t *testing.T) {
	d := yeniDeneme(t)
	p := &renkliSahtePencere{}
	d.u.pen = p
	if w := d.gonder("/api/tema", map[string]string{"ad": "Kehribar"}); w.Code != http.StatusOK {
		t.Fatalf("tema = %d %s", w.Code, w.Body.String())
	}
	if w := d.gonder("/api/tema/ozel", map[string]string{"renk": "#00ff00"}); w.Code != http.StatusOK {
		t.Fatalf("özel tema = %d %s", w.Code, w.Body.String())
	}
	kehribar, _ := ui.Preset("Kehribar")
	yesil, _ := ui.OzelTema("#00ff00")
	if len(p.zeminler) != 2 || p.zeminler[0] != zeminRengi(kehribar) || p.zeminler[1] != zeminRengi(yesil) {
		t.Fatalf("başlık çubuğu renkleri = %v", p.zeminler)
	}
}

// TestArayuzHareketleri: bütün hareketler hareket.js'ten geçer (azaltılmış
// hareket tercihi orada denetlenir) ve hiçbir öğe satır içi style özniteliği
// almaz: CSP onu engeller, biçim sessizce uygulanmaz.
func TestArayuzHareketleri(t *testing.T) {
	html, err := webDosyalari.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if h, u := strings.Index(string(html), `src="hareket.js"`), strings.Index(string(html), `src="uygulama.js"`); h < 0 || u < h {
		t.Error("index.html hareket.js'i uygulama.js'ten önce yüklemeli")
	}
	dosyalar, err := fs.Glob(webDosyalari, "web/*.js")
	if err != nil {
		t.Fatal(err)
	}
	// Intl.NumberFormat'ın { style: "percent" } ayarı CSS değildir.
	intl := regexp.MustCompile(`Intl\.\w+\([^)]*\)`)
	satirIci := regexp.MustCompile(`[{,]\s*style:|setAttribute\(\s*["']style["']`)
	for _, ad := range dosyalar {
		js, err := webDosyalari.ReadFile(ad)
		if err != nil {
			t.Fatal(err)
		}
		if m := satirIci.Find(intl.ReplaceAll(js, nil)); m != nil {
			t.Errorf("%s satır içi style özniteliği kuruyor (%q); el.style kullan", ad, m)
		}
		if ad != "web/hareket.js" && (strings.Contains(string(js), ".animate(") || strings.Contains(string(js), "startViewTransition")) {
			t.Errorf("%s hareketi doğrudan oynatıyor; hareket.js'i kullan", ad)
		}
	}
}
