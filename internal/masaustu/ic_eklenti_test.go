package masaustu

import (
	"encoding/json"
	"net/http"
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
