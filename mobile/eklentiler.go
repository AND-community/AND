package mobile

// eklentiler.go — telefonlarda alt süreç (exec) yasak olduğu için yerleşik
// Özel Chat eklentisinin aynı süreç içinde arayuz.Model olarak çalışan sürümü.

import (
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/protokol"
)

func mobilGomuluEklentiler() ([]pluginmgr.Plugin, map[string]func(*pluginapi.Client, string) arayuz.Model) {
	eklentiler := []pluginmgr.Plugin{
		{
			Manifest: pluginapi.Manifest{
				Name:        "ozel_chat",
				Label:       "Özel Chat",
				Version:     "1.0.0",
				Author:      "AND",
				Category:    pluginapi.KategoriIletisim,
				Permissions: []string{pluginapi.IzinDM, pluginapi.IzinBildirim},
				UI:          arayuz.Surum,
			},
			Enabled: true,
		},
	}
	fabrikalar := map[string]func(*pluginapi.Client, string) arayuz.Model{
		"ozel_chat": func(c *pluginapi.Client, _ string) arayuz.Model { return yeniMobilDMModel(c) },
	}
	return eklentiler, fabrikalar
}

// ── Gömülü Özel Chat (DM) ───────────────────────────────────────────────────

type mobilDMModel struct {
	c            *pluginapi.Client
	gecmis       []pluginapi.DMRecord
	okundu       map[string]time.Time
	esler        []pluginapi.PeerInfo
	secili       string
	gorunur      bool
	yeniAcik     bool
	diyalogDeger string
	diyalogHata  string
	hata         string
}

type dmYuklendiMsg struct {
	gecmis []pluginapi.DMRecord
	okundu map[string]time.Time
	esler  []pluginapi.PeerInfo
	err    error
}
type dmTikMsg struct{}
type dmGonderildiMsg struct {
	err error
}

func yeniMobilDMModel(c *pluginapi.Client) *mobilDMModel {
	return &mobilDMModel{c: c, okundu: map[string]time.Time{}}
}

func (m *mobilDMModel) Init() tea.Cmd {
	return m.yukle()
}

func dmTikCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg { return dmTikMsg{} })
}

func (m *mobilDMModel) gonderCmd(pid, metin string) tea.Cmd {
	c := m.c
	return func() tea.Msg {
		if c == nil {
			return dmGonderildiMsg{}
		}
		return dmGonderildiMsg{err: c.SendDMQueued(pid, metin)}
	}
}

func (m *mobilDMModel) yukle() tea.Cmd {
	c := m.c
	return func() tea.Msg {
		if c == nil {
			return dmYuklendiMsg{}
		}
		g, err := c.DMHistory()
		ok, _ := c.DMReadMarks()
		es, _ := c.Peers()
		return dmYuklendiMsg{gecmis: g, okundu: ok, esler: es, err: err}
	}
}

func (m *mobilDMModel) okunduIsaretle() {
	if !m.gorunur || m.secili == "" || m.c == nil {
		return
	}
	pid := m.secili
	var son time.Time
	for _, r := range m.gecmis {
		if r.PeerID == pid && !r.Outgoing && !protokol.MakineIletisiMi(r.Text) && r.At.After(son) {
			son = r.At
		}
	}
	dmGuncelle := !son.IsZero() && son.After(m.okundu[pid])
	if dmGuncelle {
		if m.okundu == nil {
			m.okundu = map[string]time.Time{}
		}
		m.okundu[pid] = son
	}
	go func(c *pluginapi.Client, pid string, at time.Time, dmGuncelle bool) {
		if dmGuncelle {
			_ = c.MarkDMRead(pid, at)
		}
		_ = c.MarkNotificationRead("", "dm:"+pid)
	}(m.c, pid, son, dmGuncelle)
}

func (m *mobilDMModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case arayuz.Gorunurluk:
		onceki := m.gorunur
		m.gorunur = v.Gorunur
		if m.gorunur {
			m.okunduIsaretle()
			if !onceki {
				return m, tea.Batch(m.yukle(), dmTikCmd())
			}
		}
	case dmTikMsg:
		if !m.gorunur {
			return m, nil
		}
		return m, tea.Batch(m.yukle(), dmTikCmd())
	case dmGonderildiMsg:
		if v.err != nil {
			m.hata = v.err.Error()
			return m, nil
		}
		m.hata = ""
		return m, m.yukle()
	case dmYuklendiMsg:
		if v.err == nil {
			m.gecmis = v.gecmis
			if v.okundu != nil {
				m.okundu = v.okundu
			}
			m.esler = v.esler
			m.okunduIsaretle()
		}
	case arayuz.Git:
		if pid, ok := strings.CutPrefix(v.Hedef, "peer:"); ok && pid != "" {
			m.secili = pid
			m.hata = ""
			m.okunduIsaretle()
		}
	case arayuz.Olay:
		switch {
		case v.Olay == arayuz.OlaySec && v.ID == "esler":
			m.secili = v.Deger
			m.hata = ""
			m.okunduIsaretle()
		case v.Olay == arayuz.OlayTikla && v.ID == "yeni":
			m.yeniAcik = true
			m.diyalogDeger = ""
			m.diyalogHata = ""
		case v.Olay == arayuz.OlayDiyalogKapat, v.Olay == arayuz.OlayTikla && v.ID == "vazgec":
			m.yeniAcik = false
			m.diyalogDeger = ""
			m.diyalogHata = ""
		case v.Olay == arayuz.OlayGeri:
			m.secili = ""
			m.hata = ""
		case v.Olay == arayuz.OlayGonder && v.ID == "yeniDMForm":
			pid := strings.TrimSpace(v.Degerler["peer"])
			if !pluginapi.GecerliPeerID(pid) {
				m.diyalogDeger = pid
				m.diyalogHata = dil.T("Geçersiz Peer ID")
				return m, nil
			}
			m.secili = pid
			m.yeniAcik = false
			m.diyalogDeger = ""
			m.diyalogHata = ""
			m.hata = ""
			m.okunduIsaretle()
		case v.Olay == arayuz.OlayGonder && v.ID == "dmForm" && m.secili != "":
			metin := strings.TrimSpace(v.Degerler["metin"])
			if m.c != nil && metin != "" {
				m.hata = ""
				return m, m.gonderCmd(m.secili, metin)
			}
		}
	}
	return m, nil
}

func (m *mobilDMModel) View() string { return "" }

func (m *mobilDMModel) Arayuz() arayuz.Ekran {
	e := arayuz.Ekran{
		Baslik: dil.T("Özel Chat"),
		Ikon:   "sohbet",
		Yol:    []arayuz.Kirinti{{Metin: dil.T("Özel Chat")}},
		Araclar: []arayuz.Oge{
			arayuz.Dugme("yeni", dil.T("Peer ID"), arayuz.Birincil, arayuz.IleIkon("arti")),
		},
	}

	type konusma struct {
		pid, ad, son string
		zaman        time.Time
		okunmamis    int
	}
	harita := map[string]*konusma{}
	for _, r := range m.gecmis {
		if protokol.MakineIletisiMi(r.Text) {
			continue
		}
		k, ok := harita[r.PeerID]
		if !ok {
			k = &konusma{pid: r.PeerID, ad: r.PeerID}
			harita[r.PeerID] = k
		}
		if r.Name != "" {
			k.ad = r.Name
		}
		if r.At.After(k.zaman) {
			k.zaman = r.At
			k.son = r.Text
		}
		if !r.Outgoing && r.At.After(m.okundu[r.PeerID]) {
			k.okunmamis++
		}
	}
	if m.secili != "" {
		if _, ok := harita[m.secili]; !ok {
			harita[m.secili] = &konusma{pid: m.secili, ad: m.secili}
		}
	}
	liste := make([]*konusma, 0, len(harita))
	for _, k := range harita {
		liste = append(liste, k)
	}
	slices.SortFunc(liste, func(a, b *konusma) int {
		return b.zaman.Compare(a.zaman)
	})

	ogeler := make([]arayuz.ListeOgesi, 0, len(liste))
	for _, k := range liste {
		o := arayuz.ListeOgesi{
			ID: k.pid, Baslik: k.ad, Alt: k.son, Ikon: "profil",
		}
		if k.okunmamis > 0 {
			o.Rozetler = []arayuz.Rozet{{Metin: strconv.Itoa(k.okunmamis), Renk: "vurgu"}}
		}
		ogeler = append(ogeler, o)
	}
	sol := arayuz.Yigin(arayuz.Liste("esler", ogeler, arayuz.IleSecili(m.secili), arayuz.Aranabilir))

	var sag []arayuz.Oge
	if m.hata != "" {
		sag = append(sag, arayuz.Kart(arayuz.Metin(m.hata, arayuz.IleStil("hata"))))
	}
	if m.secili != "" {
		var mesajlar []arayuz.Mesaj
		for i, r := range m.gecmis {
			if r.PeerID != m.secili || protokol.MakineIletisiMi(r.Text) {
				continue
			}
			durum := ""
			if r.Pending {
				durum = "bekliyor"
			} else if r.Failed {
				durum = "basarisiz"
			}
			mesajlar = append(mesajlar, arayuz.Mesaj{
				ID:     strconv.Itoa(i),
				Kimden: r.Name,
				Metin:  r.Text,
				Zaman:  r.At.Format(time.RFC3339),
				Giden:  r.Outgoing,
				Durum:  durum,
			})
		}
		sag = append(sag,
			arayuz.MesajAkisi("mesajlar", mesajlar...),
			arayuz.Form("dmForm",
				arayuz.Girdi("metin", "", "", arayuz.Odakli, arayuz.IleYerTutucu(dil.T("mesaj…"))),
				arayuz.Dugme("gonder", dil.T("gönder"), arayuz.Birincil, arayuz.Gonderir, arayuz.IleIkon("gonder")),
			),
		)
	} else {
		sag = append(sag, arayuz.Bos("sohbet", dil.T("Özel Chat"), ""))
	}

	e.Govde = new(arayuz.Bolunmus(sol, arayuz.Yigin(sag...)))
	if m.yeniAcik {
		var oneriler []arayuz.Oneri
		for _, es := range m.esler {
			if es.AND {
				oneriler = append(oneriler, arayuz.Oneri{Deger: es.PeerID, Etiket: es.PeerID})
			}
		}
		girdiOpt := []arayuz.Ayar{arayuz.Zorunlu, arayuz.Odakli}
		if len(oneriler) > 0 {
			girdiOpt = append(girdiOpt, arayuz.IleOneriler(oneriler...))
		}
		if m.diyalogHata != "" {
			girdiOpt = append(girdiOpt, arayuz.IleHata(m.diyalogHata))
		}
		e.Diyalog = &arayuz.Diyalog{
			ID:     "yeniDM",
			Baslik: dil.T("Peer ID"),
			Govde:  new(arayuz.Form("yeniDMForm", arayuz.Girdi("peer", dil.T("Peer ID"), m.diyalogDeger, girdiOpt...))),
			Dugmeler: []arayuz.Oge{
				arayuz.Dugme("vazgec", dil.T("vazgeç"), arayuz.Hayalet),
				arayuz.Dugme("baslat", dil.T("aç"), arayuz.Birincil, arayuz.Gonderir),
			},
		}
	}
	return e
}
