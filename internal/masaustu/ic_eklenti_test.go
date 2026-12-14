package masaustu

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

type sahteIcModel struct {
	sayac int
	hedef string
}

func (m sahteIcModel) Init() tea.Cmd { return nil }

func (m sahteIcModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case arayuz.Olay:
		if v.Olay == arayuz.OlayTikla && v.ID == "artir" {
			m.sayac++
		}
	case arayuz.Git:
		m.hedef = v.Hedef
	}
	return m, nil
}

func (m sahteIcModel) View() string { return "" }

func (m sahteIcModel) Arayuz() arayuz.Ekran {
	baslik := "Gömülü Test"
	if m.hedef != "" {
		baslik = "Hedef: " + m.hedef
	}
	return arayuz.Ekran{
		Baslik: baslik,
		Govde: new(arayuz.Yigin(
			arayuz.Metin("deger"),
			arayuz.Dugme("artir", "Artır", arayuz.Birincil),
		)),
	}
}

func TestGomuluEklentiAyniSurecteCalisir(t *testing.T) {
	d := yeniDeneme(t)
	defer d.u.arayuz.hepsiniDurdur()

	pl := pluginmgr.Plugin{
		Manifest: pluginapi.Manifest{
			Name:     "mobil_test",
			Label:    "Mobil Test",
			Category: pluginapi.KategoriArac,
			UI:       arayuz.Surum,
		},
		Enabled: true,
	}
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{
		Eklentiler: []pluginmgr.Plugin{pl},
		APIAdresi:  "127.0.0.1:1",
		GomuluEklentiler: map[string]func(*pluginapi.Client, string) arayuz.Model{
			"mobil_test": func(_ *pluginapi.Client, _ string) arayuz.Model {
				return sahteIcModel{}
			},
		},
	}))

	// Alt süreç açmadan gömülü eklentiyi başlat.
	r := d.gonder("/api/eklenti/ac", map[string]any{"ad": "mobil_test", "gomulu": true})
	if r.Code != http.StatusOK {
		t.Fatalf("eklenti aç: %d %s", r.Code, r.Body.String())
	}
	var acYanit struct {
		Acildi bool   `json:"acildi"`
		Oturum string `json:"oturum"`
		Tur    string `json:"tur"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &acYanit); err != nil {
		t.Fatal(err)
	}
	if !acYanit.Acildi || acYanit.Tur != oturumArayuz || acYanit.Oturum == "" {
		t.Fatalf("beklenmeyen oturum: %+v", acYanit)
	}

	// İlk ekran gelene kadar bekle.
	son := time.Now().Add(3 * time.Second)
	var ekran struct {
		Ekran *arayuz.Ekran `json:"ekran"`
	}
	for time.Now().Before(son) {
		er := d.al("/api/arayuz/ekran?id=" + acYanit.Oturum)
		if er.Code == http.StatusOK && json.Unmarshal(er.Body.Bytes(), &ekran) == nil && ekran.Ekran != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if ekran.Ekran == nil || ekran.Ekran.Baslik != "Gömülü Test" {
		t.Fatalf("ilk ekran gelmedi: %+v", ekran.Ekran)
	}

	// arayuz.Git gönderip başlığın güncellendiğini doğrula.
	gr := d.gonder("/api/arayuz/git", map[string]any{"id": acYanit.Oturum, "hedef": "konu:42"})
	if gr.Code != http.StatusOK {
		t.Fatalf("git: %d %s", gr.Code, gr.Body.String())
	}
	son = time.Now().Add(3 * time.Second)
	for time.Now().Before(son) {
		er := d.al("/api/arayuz/ekran?id=" + acYanit.Oturum)
		if er.Code == http.StatusOK && json.Unmarshal(er.Body.Bytes(), &ekran) == nil && ekran.Ekran != nil && ekran.Ekran.Baslik == "Hedef: konu:42" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("git hedefi yansımadı: %+v", ekran.Ekran)
}

// sayfaliIcModel, zengin sayfasını kendisi çıkaran süreç-içi eklentidir
// (mobilde DeltaX gibi): exe'si olmadığından sayfayı WebUIDizini ile söyler;
// sayfa "yaz" olayıyla oluşur ve ekran değişir (AND aynı ekranı yeniden
// almaz; geç bağlama yeni ekranla olur).
type sayfaliIcModel struct {
	dizin   string
	yazildi bool
}

func (m sayfaliIcModel) Init() tea.Cmd { return nil }

func (m sayfaliIcModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if o, ok := msg.(arayuz.Olay); ok && o.ID == "yaz" {
		_ = os.MkdirAll(m.dizin, 0o700)
		_ = os.WriteFile(filepath.Join(m.dizin, "index.html"), []byte("<!doctype html><p>sayfa</p>"), 0o600)
		m.yazildi = true
	}
	return m, nil
}

func (m sayfaliIcModel) View() string { return "" }

func (m sayfaliIcModel) Arayuz() arayuz.Ekran {
	baslik := "Sayfalı"
	if m.yazildi {
		baslik = "Sayfa hazır"
	}
	return arayuz.Ekran{Baslik: baslik, Govde: new(arayuz.Yigin(arayuz.Dugme("yaz", "Yaz", arayuz.Birincil)))}
}

func (m sayfaliIcModel) WebUIDizini() (string, string, bool) {
	if _, err := os.Stat(filepath.Join(m.dizin, "index.html")); err != nil {
		return "", "", false
	}
	return m.dizin, "index.html", true
}

// Süreç-içi eklentinin kendi çıkardığı zengin sayfa, dosyaları oluşunca
// bağlanır ve korumalı adresinden sunulur.
func TestGomuluEklentininSayfasiBaglanir(t *testing.T) {
	d := yeniDeneme(t)
	defer d.u.arayuz.hepsiniDurdur()

	dizin := filepath.Join(t.TempDir(), "assets", "ui")
	pl := pluginmgr.Plugin{
		Manifest: pluginapi.Manifest{Name: "sayfali", Label: "Sayfalı", Category: pluginapi.KategoriArac, UI: arayuz.Surum},
		Enabled:  true,
	}
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{
		Eklentiler: []pluginmgr.Plugin{pl},
		APIAdresi:  "127.0.0.1:1",
		GomuluEklentiler: map[string]func(*pluginapi.Client, string) arayuz.Model{
			"sayfali": func(_ *pluginapi.Client, _ string) arayuz.Model { return sayfaliIcModel{dizin: dizin} },
		},
	}))
	r := d.gonder("/api/eklenti/ac", map[string]any{"ad": "sayfali", "gomulu": true})
	var ac struct {
		Oturum string `json:"oturum"`
	}
	if r.Code != http.StatusOK || json.Unmarshal(r.Body.Bytes(), &ac) != nil || ac.Oturum == "" {
		t.Fatalf("eklenti aç: %d %s", r.Code, r.Body.String())
	}
	var g struct {
		Ekran *arayuz.Ekran `json:"ekran"`
		WebUI string        `json:"webUI"`
	}
	ekranBekle := func(kosul func() bool) bool {
		son := time.Now().Add(3 * time.Second)
		for time.Now().Before(son) {
			g.Ekran, g.WebUI = nil, ""
			er := d.al("/api/arayuz/ekran?id=" + ac.Oturum)
			if er.Code == http.StatusOK && json.Unmarshal(er.Body.Bytes(), &g) == nil && kosul() {
				return true
			}
			time.Sleep(20 * time.Millisecond)
		}
		return false
	}
	if !ekranBekle(func() bool { return g.Ekran != nil }) {
		t.Fatal("ilk ekran gelmedi")
	}
	if g.WebUI != "" {
		t.Fatalf("sayfa dosyaları yokken bağlanmamalıydı: %q", g.WebUI)
	}
	time.Sleep(yayinAraligi + 10*time.Millisecond)
	if w := d.gonder("/api/arayuz/olay", map[string]any{"id": ac.Oturum, "olay": arayuz.OlayTikla, "oid": "yaz"}); w.Code != http.StatusOK {
		t.Fatalf("olay: %d %s", w.Code, w.Body.String())
	}
	if !ekranBekle(func() bool { return g.WebUI != "" }) {
		t.Fatal("sayfa oluşunca bağlanmalıydı")
	}
	if !strings.HasPrefix(g.WebUI, "/eklenti-ui/") || !strings.HasSuffix(g.WebUI, "/index.html") {
		t.Fatalf("webUI adresi: %q", g.WebUI)
	}
	if w := d.istek(httptest.NewRequest("GET", g.WebUI, nil)); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "sayfa") {
		t.Fatalf("sayfa sunulmadı: %d", w.Code)
	}
}
