package masaustu

// tema.go — AND temalarının (ui.Presets; terminalin 256 renk kodlarıyla
// tanımlı) masaüstü arayüzündeki karşılıkları. Tema terminal arayüzüyle aynı
// dosyada (theme.json) saklanır: birinde seçilen tema ötekinde de geçerlidir.

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/tui"
	"github.com/lucian95511/and/ui"
)

// xtermTemel, 256 renk paletinin ilk 16 rengidir (xterm varsayılanları).
var xtermTemel = [16]string{
	"#000000", "#800000", "#008000", "#808000", "#000080", "#800080", "#008080", "#c0c0c0",
	"#808080", "#ff0000", "#00ff00", "#ffff00", "#0000ff", "#ff00ff", "#00ffff", "#ffffff",
}

// xtermHex, bir terminal renk kodunu ("63", ya da zaten "#5f5fff") CSS
// rengine çevirir; tanınmayan kod için yedek döner.
func xtermHex(kod, yedek string) string {
	kod = strings.TrimSpace(kod)
	if len(kod) == 7 && kod[0] == '#' {
		if _, err := strconv.ParseUint(kod[1:], 16, 32); err == nil {
			return strings.ToLower(kod)
		}
	}
	n, err := strconv.Atoi(kod)
	if err != nil || n < 0 || n > 255 {
		return yedek
	}
	switch {
	case n < 16:
		return xtermTemel[n]
	case n < 232:
		n -= 16
		seviye := [6]int{0, 95, 135, 175, 215, 255}
		return fmt.Sprintf("#%02x%02x%02x", seviye[n/36], seviye[(n/6)%6], seviye[n%6])
	default:
		g := 8 + (n-232)*10
		return fmt.Sprintf("#%02x%02x%02x", g, g, g)
	}
}

type temaRenk struct {
	Ad         string `json:"ad"`
	Etiket     string `json:"etiket"`
	Vurgu      string `json:"vurgu"`
	SecimZemin string `json:"secimZemin"`
	SecimYazi  string `json:"secimYazi"`
	Soluk      string `json:"soluk"`
	Isim       string `json:"isim"`
	Rozet      string `json:"rozet"`
	// VurguYazi, vurgu renginin üzerindeki (birincil düğme) yazının rengidir:
	// açık vurgularda (Orman, Okyanus, Mono…) beyaz okunmaz, koyu kullanılır.
	VurguYazi string `json:"vurguYazi"`
	// Ton, koyu yüzeylere karışan renktir (CSS --ton; bkz. temaTonu).
	Ton string `json:"ton"`
	// Zemin, pencerenin başlık çubuğu rengidir (tarayıcıda theme-color).
	Zemin string `json:"zemin"`
}

// oklab, bir rengin OKLab uzayındaki karşılığıdır: açıklık (L) ve iki renk
// ekseni. Arayüzün CSS'i de renkleri bu uzayda karıştırır (color-mix in
// oklab); burada hesaplanan pencere rengi bu yüzden sayfanınkiyle aynıdır.
type oklab struct{ L, a, b float64 }

// dogrusal, bir sRGB kanalının (0-255) doğrusal ışık değeridir.
func dogrusal(k uint64) float64 {
	x := float64(k) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}

// hexOklab, "#rrggbb" biçimindeki rengi OKLab'a çevirir; tanınmayan renk
// siyah sayılır.
func hexOklab(hex string) oklab {
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil || len(hex) != 7 {
		return oklab{}
	}
	r, g, b := dogrusal(n>>16&0xff), dogrusal(n>>8&0xff), dogrusal(n&0xff)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return oklab{
		L: 0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		a: 1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		b: 0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

// karistir, rengin pay kadarını (0-1) ötekiyle karıştırır.
func (c oklab) karistir(pay float64, o oklab) oklab {
	return oklab{c.L*pay + o.L*(1-pay), c.a*pay + o.a*(1-pay), c.b*pay + o.b*(1-pay)}
}

// rgb, rengi ekranın gösterdiği sRGB baytlarına çevirir (gamut dışı kanal
// en yakın değere kırpılır).
func (c oklab) rgb() [3]uint8 {
	l := math.Pow(c.L+0.3963377774*c.a+0.2158037573*c.b, 3)
	m := math.Pow(c.L-0.1055613458*c.a-0.0638541728*c.b, 3)
	s := math.Pow(c.L-0.0894841775*c.a-1.2914855480*c.b, 3)
	kanal := func(x float64) uint8 {
		if x <= 0.0031308 {
			x *= 12.92
		} else {
			x = 1.055*math.Pow(x, 1/2.4) - 0.055
		}
		return uint8(math.Round(255 * min(max(x, 0), 1)))
	}
	return [3]uint8{
		kanal(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		kanal(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		kanal(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
	}
}

const (
	tonAcikligi  = 0.53 // her temada aynı: sarı ya da beyaz vurgu yüzeyi ağartmaz
	tonDoygunluk = 0.18 // en çok: Klasik gibi canlı temalarda zemin siyaha yakın kalır
)

// temaTonu, arayüzün koyu yüzeylerine karışan renktir: temanın iki renginin
// (vurgunun 3/5'i, seçim zemininin 2/5'i) karışımı, hep aynı açıklıkta.
// Böylece bütün temalar aynı koyulukta kalır ama her biri kendi rengini taşır.
func temaTonu(vurgu, secimZemin string) oklab {
	c := hexOklab(vurgu).karistir(0.6, hexOklab(secimZemin))
	oran := 1.0
	if doygunluk := math.Hypot(c.a, c.b); doygunluk > tonDoygunluk {
		oran = tonDoygunluk / doygunluk
	}
	return oklab{tonAcikligi, c.a * oran, c.b * oran}
}

// css, rengin CSS yazımıdır.
func (c oklab) css() string {
	return fmt.Sprintf("oklab(%.3f %.4f %.4f)", c.L, c.a, c.b)
}

// uzerindekiYazi, bir zeminin üzerinde okunur yazı rengidir: beyaz en az
// 4.5:1 kontrast veriyorsa beyaz, yoksa siyaha yakın.
func uzerindekiYazi(zemin string) string {
	n, err := strconv.ParseUint(strings.TrimPrefix(zemin, "#"), 16, 32)
	if err != nil || len(zemin) != 7 {
		return "#ffffff"
	}
	l := 0.2126*dogrusal(n>>16&0xff) + 0.7152*dogrusal(n>>8&0xff) + 0.0722*dogrusal(n&0xff)
	if 1.05/(l+0.05) >= 4.5 {
		return "#ffffff"
	}
	return "#0b0b0e"
}

func temaRenkleri(t ui.Theme) temaRenk {
	v := ui.DefaultTheme()
	r := temaRenk{
		Ad:         t.ThemeName,
		Etiket:     dil.T(t.ThemeName),
		Vurgu:      xtermHex(t.Accent, xtermHex(v.Accent, "#5f5fff")),
		SecimZemin: xtermHex(t.SelBG, xtermHex(v.SelBG, "#5f00ff")),
		SecimYazi:  xtermHex(t.SelFG, "#eeeeee"),
		Soluk:      xtermHex(t.Muted, "#8a8a8a"),
		Isim:       xtermHex(t.Name, xtermHex(v.Name, "#5fffd7")),
		Rozet:      xtermHex(t.Badge, xtermHex(v.Badge, "#0087ff")),
	}
	r.VurguYazi = uzerindekiYazi(r.Vurgu)
	r.Ton = temaTonu(r.Vurgu, r.SecimZemin).css()
	z := zeminRengi(t)
	r.Zemin = fmt.Sprintf("#%02x%02x%02x", z[0], z[1], z[2])
	return r
}

// yuzeyTemeli ve yuzeyPayi, uygulama.css'teki --yuzey-1'in karışımıdır:
// color-mix(in oklab, var(--ton) %9,5, #08080b). TestTema_PencereRengi ikisinin
// ayrışmasını yakalar.
const (
	yuzeyTemeli = "#08080b"
	yuzeyPayi   = 0.095
)

// zeminRengi, pencerenin sayfa yüklenmeden önceki ve Windows 11 başlık
// çubuğunun zeminidir: kenar çubuğuyla (--yuzey-1) aynı renk.
func zeminRengi(t ui.Theme) [3]uint8 {
	v := ui.DefaultTheme()
	ton := temaTonu(xtermHex(t.Accent, xtermHex(v.Accent, "#5f5fff")), xtermHex(t.SelBG, xtermHex(v.SelBG, "#5f00ff")))
	return ton.karistir(yuzeyPayi, hexOklab(yuzeyTemeli)).rgb()
}

// temaYayinla, seçilen temayı açık arayüze bildirir; destekleyen pencerede
// (Windows 11) başlık çubuğunu da aynı renge geçirir.
func (u *Uygulama) temaYayinla(t ui.Theme) temaRenk {
	renk := temaRenkleri(t)
	u.yayin.gonder("tema", renk)
	if p, ok := u.pen.(renkliPencere); ok {
		p.zeminDegistir(zeminRengi(t))
	}
	return renk
}

func (u *Uygulama) temalar(w http.ResponseWriter, _ *http.Request) {
	etkin := tui.TemaOku(u.dir)
	liste := make([]temaRenk, len(ui.Presets))
	for i, t := range ui.Presets {
		liste[i] = temaRenkleri(t)
	}
	jsonYaz(w, map[string]any{"temalar": liste, "etkin": temaRenkleri(etkin), "ozelAd": ui.OzelTemaAdi})
}

// temaOzelOnizle, bir vurgu renginden türetilecek temayı kaydetmeden döner
// (renk seçilirken önizleme için).
func (u *Uygulama) temaOzelOnizle(w http.ResponseWriter, r *http.Request) {
	t, err := ui.OzelTema(r.URL.Query().Get("renk"))
	if err != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	jsonYaz(w, temaRenkleri(t))
}

// temaOzel, kullanıcının seçtiği vurgu renginden türetilen temayı uygular
// ve kaydeder (terminal arayüzü de aynı temayı kullanır).
func (u *Uygulama) temaOzel(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Renk string `json:"renk"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	t, err := ui.OzelTema(istek.Renk)
	if err != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	tui.SaveTheme(u.dir, t)
	jsonYaz(w, u.temaYayinla(t))
}

func (u *Uygulama) temaSec(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Ad string `json:"ad"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	t, ok := ui.Preset(istek.Ad)
	if !ok {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	tui.SaveTheme(u.dir, t)
	jsonYaz(w, u.temaYayinla(t))
}
