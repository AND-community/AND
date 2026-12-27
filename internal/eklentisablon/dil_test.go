package eklentisablon

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/wasmeklenti"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginapi/pluginapitest"
)

// dilDegisimi, AND'ın Türkçe açtığı bir eklentiye dili değiştirdiğini
// bildirmesidir.
const dilDegisimi = `{"tur":"merhaba","surum":5,"dil":"tr"}` + "\n" + `{"tur":"dil","dil":"de"}` + "\n"

// dilDegistigini, eklentinin dilDegisimi'ne yanıtını denetler: önce Türkçe,
// sonra Almanca ekran, ardından onay.
func dilDegistigini(t *testing.T, cikti []byte) {
	t.Helper()
	var araclar []string
	onay := false
	for s := range bytes.SplitSeq(bytes.TrimSpace(cikti), []byte("\n")) {
		var m arayuz.EklentiMesaji
		if err := json.Unmarshal(s, &m); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		switch m.Tur {
		case "ekran":
			araclar = append(araclar, m.Ekran.Araclar[0].Metin)
		case arayuz.TurDil:
			onay = m.Dil == "de" && len(araclar) == 2
		}
	}
	if !slices.Equal(araclar, []string{"Yenile", "Aktualisieren"}) || !onay {
		t.Fatalf("düğme metinleri = %q, onay = %v\n%s", araclar, onay, cikti)
	}
}

// Yeni eklentinin plugin.json'ı açıklamasını her dilde taşır: AND onu
// kullanıcının dilinde gösterir.
func TestOlustur_ManifestCevirileri(t *testing.T) {
	hedef := filepath.Join(t.TempDir(), "hava")
	if _, err := Olustur(hedef, Secenekler{Ad: "hava"}); err != nil {
		t.Fatal(err)
	}
	veri, _ := os.ReadFile(filepath.Join(hedef, "plugin.json"))
	var m pluginapi.Manifest
	if err := json.Unmarshal(veri, &m); err != nil {
		t.Fatal(err)
	}
	onceki := dil.Etkin()
	t.Cleanup(func() { dil.Ayarla(onceki) })
	gorulen := map[string]bool{}
	for _, d := range dil.Diller {
		dil.Ayarla(d.Kod)
		gorulen[m.GorunenAciklama()] = true
		if d.Kod != onceki && m.Translations[d.Kod].Description == "" {
			t.Errorf("%s açıklaması yok: %+v", d.Kod, m.Translations)
		}
	}
	if len(gorulen) != len(dil.Diller) {
		t.Errorf("açıklama her dilde ayrı olmalı: %v", gorulen)
	}
}

// Taşınabilir Go iskeleti: metinleri her dilde eksiksizdir ve AND'ın dili
// açıkken değişince ekranı yeni dile geçer.
func TestIskeletWasm_Dil(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: wasm eklenti iskeleti derlenmiyor")
	}
	goAraci, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go aracı yok")
	}
	hedef := filepath.Join(t.TempDir(), "hava_wasm")
	if _, err := Olustur(hedef, Secenekler{Ad: "hava_wasm", ANDKaynak: andKoku(t), Wasm: true}); err != nil {
		t.Fatal(err)
	}
	if sum, err := os.ReadFile(filepath.Join(andKoku(t), "go.sum")); err == nil {
		_ = os.WriteFile(filepath.Join(hedef, "go.sum"), sum, 0o644)
	}
	calistir := func(ortam []string, args ...string) {
		t.Helper()
		cmd := exec.Command(goAraci, args...)
		cmd.Dir = hedef
		cmd.Env = append(append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOSUMDB=off", "GOWORK=off", "DIL_ISKELET="), ortam...)
		if cikti, err := cmd.CombinedOutput(); err != nil {
			if bytes.Contains(cikti, []byte("GOPROXY=off")) {
				t.Skipf("go %s: modül önbelleği eksik, ağa çıkılmıyor:\n%s", strings.Join(args, " "), cikti)
			}
			t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, cikti)
		}
	}
	calistir(nil, "test", "-count=1", "./...")
	calistir([]string{"GOOS=wasip1", "GOARCH=wasm"}, "build", "-o", "plugin.wasm", ".")

	and, err := pluginapitest.Yeni().Ornek().Baslat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer and.Kapat()
	ctx, iptal := context.WithTimeout(context.Background(), time.Minute)
	defer iptal()
	var cikti bytes.Buffer
	if err := wasmeklenti.Calistir(ctx, wasmeklenti.OturumAyar{
		Ad: "hava_wasm", WasmYolu: filepath.Join(hedef, "plugin.wasm"), VeriDizini: t.TempDir(),
		APIAdresi: and.Adres, APIAnahtari: and.Anahtar, Dil: "tr", Girdi: strings.NewReader(dilDegisimi), Cikti: &cikti,
	}); err != nil {
		t.Fatal(err)
	}
	dilDegistigini(t, cikti.Bytes())
}

// Rust iskeleti de açıkken yeni dile geçer (bu bilgisayarın hedefine
// derlenir; AND API'si o derlemede boştur).
func TestIskeletRust_Dil(t *testing.T) {
	if testing.Short() {
		t.Skip("-short: rust iskeleti derlenmiyor")
	}
	rustc, err := exec.LookPath("rustc")
	if err != nil {
		t.Skip("rustc yok")
	}
	hedef := filepath.Join(t.TempDir(), "hava_rust")
	if _, err := Olustur(hedef, Secenekler{Ad: "hava_rust", Dil: "rust"}); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(hedef, "hava")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	if cikti, err := exec.Command(rustc, "--edition", "2021", "-D", "warnings", "-o", program, filepath.Join(hedef, "src", "main.rs")).CombinedOutput(); err != nil {
		t.Fatalf("rustc: %v\n%s", err, cikti)
	}
	cmd := exec.Command(program)
	cmd.Stdin = strings.NewReader(dilDegisimi)
	cikti, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	dilDegistigini(t, cikti)
}

var htmlBetigi = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// Web arayüzü iskeletinin metin tablosu her dilde eksiksizdir; sayfa AND'ın
// dilini izler, AND.onLang'ı olmayan eski AND'da temayla gelen dili kullanır.
func TestIskeletWebUI_Dil(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node yok")
	}
	hedef := filepath.Join(t.TempDir(), "hava_web")
	if _, err := Olustur(hedef, Secenekler{Ad: "hava_web", Dil: "rust", WebUI: true}); err != nil {
		t.Fatal(err)
	}
	sayfa, _ := os.ReadFile(filepath.Join(hedef, "assets", "ui", "index.html"))
	b := htmlBetigi.FindSubmatch(sayfa)
	if b == nil {
		t.Fatal("sayfada betik yok")
	}
	anahtarlar := []string{}
	for _, m := range regexp.MustCompile(`data-metin="(\w+)"`).FindAllSubmatch(sayfa, -1) {
		anahtarlar = append(anahtarlar, string(m[1]))
	}
	if len(anahtarlar) < 3 {
		t.Fatalf("sayfada çevrilen öğe az: %v", anahtarlar)
	}
	ogeler, _ := json.Marshal(anahtarlar)
	for _, eski := range []string{"false", "true"} {
		betik := `
const ogeler = ` + string(ogeler) + `.map((m) => ({ dataset: { metin: m }, textContent: "", addEventListener() {}, removeAttribute() {} }));
globalThis.document = { documentElement: {}, querySelectorAll: () => ogeler, getElementById: (id) => ogeler[0] };
let bildir;
globalThis.window = globalThis;
globalThis.AND = { onMessage() {}, send() {}, onTheme(f) { bildir = (d) => f({ dil: d }); } };
if (!` + eski + `) { AND.onTheme = () => {}; AND.onLang = (f) => { bildir = f; }; }
` + string(b[1]) + `
const gorulen = {};
for (const d of ["tr", "en", "de", "es", "fr", "ru"]) { bildir(d); gorulen[document.documentElement.lang] = ogeler.map((o) => o.textContent); }
console.log(JSON.stringify({ gorulen, sayilar: Object.values(METINLER).map((m) => Object.keys(m).sort().join()) }));
`
		cikti, err := exec.Command(node, "-e", betik).CombinedOutput()
		if err != nil {
			t.Fatalf("node: %v\n%s", err, cikti)
		}
		var s struct {
			Gorulen map[string][]string
			Sayilar []string
		}
		if err := json.Unmarshal(cikti, &s); err != nil {
			t.Fatalf("%v\n%s", err, cikti)
		}
		if len(s.Gorulen) != len(dil.Diller) || len(s.Sayilar) != len(dil.Diller) || len(slices.Compact(s.Sayilar)) != 1 {
			t.Fatalf("diller eksik ya da anahtarları farklı: %+v", s)
		}
		for kod, metinler := range s.Gorulen {
			for i, m := range metinler {
				if m == "" || kod != "tr" && m == s.Gorulen["tr"][i] {
					t.Errorf("eski=%s %s: %q çevrilmemiş: %q", eski, kod, anahtarlar[i], m)
				}
			}
		}
	}
}

// TypeScript ve C iskeletleri de dil satırını işler ve onaylar. Derleyicileri
// (asc, wasi-sdk) burada olmadığından yalnızca kaynakları denetlenir.
func TestIskeletTSveC_DilSatiri(t *testing.T) {
	for d, dosya := range map[string]string{"ts": "assembly/index.ts", "c": "main.c"} {
		hedef := filepath.Join(t.TempDir(), "hava_"+d)
		if _, err := Olustur(hedef, Secenekler{Ad: "hava_" + d, Dil: d}); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(hedef, filepath.FromSlash(dosya)))
		kaynak := strings.ReplaceAll(string(b), `\"`, `"`)
		for _, aranan := range []string{`"tur":"dil"`, "Aktualisieren", "Actualizar", "Actualiser", "Обновить", "Refresh"} {
			if !strings.Contains(kaynak, aranan) {
				t.Errorf("%s: %s içinde %q yok", d, dosya, aranan)
			}
		}
	}
}
