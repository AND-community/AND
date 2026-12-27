// Package eklentisablon, "and eklenti yeni <ad>" komutunun kurduğu eklenti
// iskeletidir: AND deposunun dışında, kendi Go modülünde derlenen, AND'ın
// herkese açık SDK'sını (pluginapi, ui, dil) kullanan, sahte AND'la (bkz.
// pluginapitest) test edilen ve "go run . --deneme" ile AND olmadan
// denenebilen çalışır bir eklenti.
package eklentisablon

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"html"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

// GoSurumu, iskeletin go.mod'undaki go satırıdır; AND'ın go.mod'undakiyle
// aynı olmalı (bkz. TestGoSurumuANDIleAyni): eklenti AND'ı içe aktardığı için
// daha düşük olamaz.
const GoSurumu = "1.26.4"

// ANDModulu, AND'ın Go modül yoludur.
const ANDModulu = "github.com/lucian95511/and"

//go:embed sablon sablon_wasm sablon_rust sablon_ts sablon_c sablon_webui
var sablonlar embed.FS

// dosyalar, iskeletin dosyalarıdır: şablon adı → oluşturulacak dosya.
var dosyalar = []struct{ sablon, hedef string }{
	{"go.mod.tmpl", "go.mod"},
	{"main.go.tmpl", "main.go"},
	{"model.go.tmpl", "model.go"},
	{"model_test.go.tmpl", "model_test.go"},
	{"ceviri.go.tmpl", "ceviri.go"},
	{"ceviri.json.tmpl", "ceviri.json"},
	{"ceviri_test.go.tmpl", "ceviri_test.go"},
	{"README.md.tmpl", "README.md"},
	{"README.tr.md.tmpl", "README.tr.md"},
	{"gitignore.tmpl", ".gitignore"},
}

var wasmDosyalar = []struct{ sablon, hedef string }{
	{"go.mod.tmpl", "go.mod"},
	{"main.go.tmpl", "main.go"},
	{"../sablon/ceviri.go.tmpl", "ceviri.go"},
	{"ceviri.json.tmpl", "ceviri.json"},
	{"../sablon/ceviri_test.go.tmpl", "ceviri_test.go"},
	{"README.md.tmpl", "README.md"},
	{"README.tr.md.tmpl", "README.tr.md"},
	{"gitignore.tmpl", ".gitignore"},
}

var rustDosyalar = []struct{ sablon, hedef string }{
	{"Cargo.toml.tmpl", "Cargo.toml"},
	{"src/main.rs.tmpl", "src/main.rs"},
	{"README.md.tmpl", "README.md"},
}

var tsDosyalar = []struct{ sablon, hedef string }{
	{"package.json.tmpl", "package.json"},
	{"assembly/index.ts.tmpl", "assembly/index.ts"},
	{"README.md.tmpl", "README.md"},
}

var cDosyalar = []struct{ sablon, hedef string }{
	{"main.c.tmpl", "main.c"},
	{"Makefile.tmpl", "Makefile"},
	{"README.md.tmpl", "README.md"},
}

// Secenekler, oluşturulacak eklentinin bilgileridir.
type Secenekler struct {
	// Ad, manifest'teki name ve programın adıdır (and-plugin-<Ad>).
	Ad string
	// Etiket, menüde görünen addır; boşsa Ad'dan türetilir.
	Etiket string
	// Modul, Go modül yoludur; boşsa example.com/<ad>.
	Modul string
	// Yazar, manifest'teki author.
	Yazar string
	// ANDKaynak, AND'ın yerel bir kopyasının klasörüdür; verilirse go.mod
	// AND'ı ondan alır (replace). Boşsa "go mod tidy" yayımlanmış AND'ı indirir.
	ANDKaynak string
	// Wasm, tüm platformlarda (Windows, Linux, macOS, Android) çalışan
	// taşınabilir .and WebAssembly eklenti iskeleti oluşturur.
	Wasm bool
	// Dil, eklenti programlama dilidir: "go" (varsayılan), "rust", "ts", "c".
	// Go dışındaki diller doğrudan taşınabilir .and (WASI) paketi hedefler.
	Dil string
	// WebUI, pakette izole assets/ui/index.html başlangıç arayüzü oluşturur.
	WebUI bool
}

var modulDeseni = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._~/-]*[A-Za-z0-9]$|^[A-Za-z0-9]$`)

// Olustur, hedef klasörde yeni bir eklenti iskeleti oluşturur ve yazdığı
// dosyaların hedefe göre yollarını döndürür. Hedef varsa boş olmalıdır.
func Olustur(hedef string, s Secenekler) ([]string, error) {
	if !pluginmgr.GecerliAd(s.Ad) {
		return nil, errors.New(dil.F("geçersiz eklenti adı %q: harf ya da rakamla başlamalı; yalnızca harf, rakam, _ ve - içermeli; en fazla 48 karakter", s.Ad))
	}
	if s.Etiket == "" {
		s.Etiket = EtiketTuret(s.Ad)
	}
	if s.Modul == "" {
		s.Modul = "example.com/" + strings.ToLower(s.Ad)
	}
	if !modulDeseni.MatchString(s.Modul) || strings.Contains(s.Modul, "//") || strings.Contains(s.Modul, "..") {
		return nil, errors.New(dil.F("geçersiz Go modül yolu: %q", s.Modul))
	}
	if s.ANDKaynak != "" {
		mutlak, err := ANDKaynagiDenetle(s.ANDKaynak)
		if err != nil {
			return nil, err
		}
		s.ANDKaynak = filepath.ToSlash(mutlak)
	}

	dilKodu := strings.ToLower(strings.TrimSpace(s.Dil))
	if dilKodu == "" {
		dilKodu = "go"
	}
	switch dilKodu {
	case "go", "rust", "ts", "c":
	default:
		return nil, errors.New(dil.F("desteklenmeyen eklenti dili %q (go, rust, ts, c)", s.Dil))
	}
	if dilKodu != "go" {
		s.Wasm = true
	}
	s.Dil = dilKodu

	if girdiler, err := os.ReadDir(hedef); err == nil && len(girdiler) > 0 {
		return nil, errors.New(dil.F("%s boş değil; yeni eklenti boş ya da olmayan bir klasöre oluşturulur", hedef))
	}
	if err := os.MkdirAll(hedef, 0o755); err != nil {
		return nil, err
	}

	veri := struct {
		Secenekler
		GoSurumu string
	}{s, GoSurumu}

	kokKlasor := "sablon"
	secilenDosyalar := dosyalar
	switch {
	case s.Dil == "rust":
		kokKlasor = "sablon_rust"
		secilenDosyalar = rustDosyalar
	case s.Dil == "ts":
		kokKlasor = "sablon_ts"
		secilenDosyalar = tsDosyalar
	case s.Dil == "c":
		kokKlasor = "sablon_c"
		secilenDosyalar = cDosyalar
	case s.Wasm:
		kokKlasor = "sablon_wasm"
		secilenDosyalar = wasmDosyalar
	}

	yazilan := []string{}
	for _, d := range secilenDosyalar {
		icerik, err := isleKlasor(kokKlasor, d.sablon, veri)
		if err != nil {
			return yazilan, err
		}
		tam := filepath.Join(hedef, filepath.FromSlash(d.hedef))
		if err := os.MkdirAll(filepath.Dir(tam), 0o755); err != nil {
			return yazilan, err
		}
		if err := os.WriteFile(tam, icerik, 0o644); err != nil {
			return yazilan, err
		}
		yazilan = append(yazilan, d.hedef)
	}

	uiSurum := 0
	if s.Wasm {
		uiSurum = 1
	}
	webUIYol := ""
	if s.WebUI {
		uiSurum = 3
		webUIYol = "index.html"
		icerik, err := isleKlasor("sablon_webui", "index.html.tmpl", veri)
		if err != nil {
			return yazilan, err
		}
		uiTam := filepath.Join(hedef, "assets", "ui", "index.html")
		if err := os.MkdirAll(filepath.Dir(uiTam), 0o755); err != nil {
			return yazilan, err
		}
		if err := os.WriteFile(uiTam, icerik, 0o644); err != nil {
			return yazilan, err
		}
		yazilan = append(yazilan, "assets/ui/index.html")
	}
	manifest, err := json.MarshalIndent(struct {
		pluginapi.Manifest
		// Permissions boşken de yazılsın: yazar nereye ekleyeceğini görsün.
		Permissions []string `json:"permissions"`
	}{
		Manifest: pluginapi.Manifest{
			Name: s.Ad, Label: s.Etiket, Version: "0.1.0", Author: s.Yazar, MinAPI: pluginapi.APIVersion,
			UI:           uiSurum,
			WebUI:        webUIYol,
			Category:     pluginapi.KategoriArac,
			Description:  dil.T(aciklama),
			Translations: aciklamaCevirileri(),
		},
		Permissions: []string{},
	}, "", "  ")
	if err != nil {
		return yazilan, err
	}
	if err := os.WriteFile(filepath.Join(hedef, pluginmgr.ManifestDosyasi), append(manifest, '\n'), 0o644); err != nil {
		return yazilan, err
	}
	return append(yazilan, pluginmgr.ManifestDosyasi), nil
}

// aciklama, iskeletin plugin.json'ındaki açıklamadır.
var aciklama = dil.K("Kimliğini, bağlı AND düğümlerini ve genel sohbeti gösteren bir AND eklentisi.")

// aciklamaCevirileri, açıklamanın etkin dil dışındaki dillerdeki
// karşılıklarıdır (plugin.json'daki translations).
func aciklamaCevirileri() map[string]pluginapi.ManifestMetni {
	katalog, err := dil.Gomulu()
	if err != nil {
		return nil
	}
	out := map[string]pluginapi.ManifestMetni{dil.Kaynak: {Description: aciklama}}
	for kod, metin := range katalog[aciklama] {
		out[kod] = pluginapi.ManifestMetni{Description: metin}
	}
	delete(out, dil.Etkin())
	return out
}

// isle, bir şablonu doldurur; Go dosyaları gofmt'tan geçer.
func isle(ad string, veri any) ([]byte, error) {
	return isleKlasor("sablon", ad, veri)
}

func isleKlasor(kok, ad string, veri any) ([]byte, error) {
	ham, err := sablonlar.ReadFile(path.Join(kok, ad))
	if err != nil {
		return nil, err
	}
	// Depo Windows'ta core.autocrlf=true ile çekildiyse gömülen şablonlar CRLF
	// olur (.gitattributes bunu önler ama ZIP indirmeleri ve eski kopyalar için
	// güvenmeyiz). İskelet her platformda LF yazar.
	ham = bytes.ReplaceAll(ham, []byte("\r\n"), []byte("\n"))
	t, err := template.New(ad).Funcs(template.FuncMap{
		"html": html.EscapeString,
		"jsonStr": func(s string) string {
			b, _ := json.Marshal(s)
			return string(b)
		},
	}).Delims("[[", "]]").Option("missingkey=error").Parse(string(ham))
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, veri); err != nil {
		return nil, err
	}
	if strings.HasSuffix(ad, ".go.tmpl") {
		bicimli, err := format.Source(b.Bytes())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ad, err)
		}
		return bicimli, nil
	}
	return b.Bytes(), nil
}

// EtiketTuret, eklenti adından menüde görünecek bir ad türetir:
// "hava_durumu" → "Hava durumu".
func EtiketTuret(ad string) string {
	ad = strings.NewReplacer("_", " ", "-", " ").Replace(ad)
	r, n := utf8.DecodeRuneInString(ad)
	if r == utf8.RuneError {
		return ad
	}
	return string(unicode.ToUpper(r)) + ad[n:]
}

// ANDKaynagiDenetle, klasörün AND'ın kaynak kodu (go.mod'u AND'ın modülü)
// olduğunu denetler ve mutlak yolunu döndürür.
func ANDKaynagiDenetle(klasor string) (string, error) {
	mutlak, err := filepath.Abs(klasor)
	if err != nil {
		return "", err
	}
	veri, err := os.ReadFile(filepath.Join(mutlak, "go.mod"))
	if err != nil || !bytes.Contains(veri, []byte("module "+ANDModulu+"\n")) && !bytes.Contains(veri, []byte("module "+ANDModulu+"\r\n")) {
		return "", errors.New(dil.F("%s AND'ın kaynak kodu değil (go.mod'da module %s yok)", klasor, ANDModulu))
	}
	return mutlak, nil
}
