package mobile

// eklentiler.go — telefonlarda alt süreç (exec) yasak olduğu için yerleşik
// Forum, Özel Chat ve Kişisel Site eklentilerinin aynı süreç içinde
// arayuz.Model olarak çalışan sürümleri.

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
				Name:        "forum",
				Label:       "Forum",
				Version:     "1.0.0",
				Author:      "AND",
				Category:    pluginapi.KategoriIletisim,
				Permissions: []string{pluginapi.IzinForum, pluginapi.IzinBildirim},
				UI:          arayuz.Surum,
			},
			Enabled: true,
		},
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
		{
			Manifest: pluginapi.Manifest{
				Name:        "site",
				Label:       "Kişisel site",
				Version:     "1.0.0",
				Author:      "AND",
				Category:    pluginapi.KategoriIcerik,
				Permissions: []string{pluginapi.IzinSite},
				UI:          arayuz.Surum,
			},
			Enabled: true,
		},
	}
	fabrikalar := map[string]func(*pluginapi.Client, string) arayuz.Model{
		"forum":     func(c *pluginapi.Client, _ string) arayuz.Model { return yeniMobilForumModel(c) },
		"ozel_chat": func(c *pluginapi.Client, _ string) arayuz.Model { return yeniMobilDMModel(c) },
		"site":      func(c *pluginapi.Client, _ string) arayuz.Model { return yeniMobilSiteModel(c) },
	}
	return eklentiler, fabrikalar
}

// ── Gömülü Forum ────────────────────────────────────────────────────────────

type mobilForumModel struct {
	c         *pluginapi.Client
	benAnaht  string
	konular   []pluginapi.PostSummary
	kategori  string
	aktif     *pluginapi.PostDetail
	yeniAcik  bool
	hata      string
	mesgul    bool
	andSurumu int
}

type forumYuklendiMsg struct {
	konular  []pluginapi.PostSummary
	benAnaht string
	err      error
}
type konuYuklendiMsg struct {
	konu *pluginapi.PostDetail
	err  error
}
type forumTikMsg struct{}

func yeniMobilForumModel(c *pluginapi.Client) *mobilForumModel {
	return &mobilForumModel{c: c}
}

func (m *mobilForumModel) Init() tea.Cmd {
	return tea.Batch(m.konulariYukle(), tea.Tick(5*time.Second, func(time.Time) tea.Msg { return forumTikMsg{} }))
}

func (m *mobilForumModel) konulariYukle() tea.Cmd {
	c := m.c
	ben := m.benAnaht
	return func() tea.Msg {
		if c == nil {
			return forumYuklendiMsg{}
		}
		if ben == "" {
			if id, err := c.Identity(); err == nil {
				ben = id.PubKey
			}
		}
		k, err := c.ForumPosts()
		return forumYuklendiMsg{konular: k, benAnaht: ben, err: err}
	}
}

func (m *mobilForumModel) konuAc(id string) tea.Cmd {
	c := m.c
	return func() tea.Msg {
		if c == nil || id == "" {
			return konuYuklendiMsg{}
		}
		k, err := c.GetPost(id)
		return konuYuklendiMsg{konu: k, err: err}
	}
}

func (m *mobilForumModel) menuCmd() tea.Cmd {
	if m.andSurumu < 2 {
		return nil
	}
	say := map[string]int{}
	for _, k := range m.konular {
		say[k.Category]++
	}
	ogeler := []arayuz.MenuOgesi{{ID: "kat:", Etiket: dil.T("Tümü"), Sayi: len(m.konular)}}
	for _, kat := range protokol.Kategoriler {
		if say[kat] > 0 {
			ogeler = append(ogeler, arayuz.MenuOgesi{ID: "kat:" + kat, Etiket: dil.T(kat), Sayi: say[kat]})
		}
	}
	return arayuz.Menu(ogeler)
}

func (m *mobilForumModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case arayuz.Merhaba:
		m.andSurumu = v.Surum
		return m, m.menuCmd()
	case forumTikMsg:
		cmds := []tea.Cmd{m.konulariYukle(), tea.Tick(5*time.Second, func(time.Time) tea.Msg { return forumTikMsg{} })}
		if m.aktif != nil {
			cmds = append(cmds, m.konuAc(m.aktif.ID))
		}
		return m, tea.Batch(cmds...)
	case forumYuklendiMsg:
		m.mesgul = false
		if v.benAnaht != "" {
			m.benAnaht = v.benAnaht
		}
		if v.err == nil {
			m.konular = v.konular
			return m, m.menuCmd()
		}
	case konuYuklendiMsg:
		m.mesgul = false
		if v.err != nil {
			m.hata = v.err.Error()
		} else if v.konu != nil {
			m.aktif = v.konu
			m.hata = ""
			if m.c != nil {
				go func(c *pluginapi.Client, id string) {
					_ = c.MarkNotificationRead("", "forum-yanit:"+id)
				}(m.c, v.konu.ID)
			}
		}
	case arayuz.Git:
		if id, ok := strings.CutPrefix(v.Hedef, "konu:"); ok {
			m.mesgul = true
			return m, m.konuAc(id)
		}
		if kat, ok := strings.CutPrefix(v.Hedef, "kat:"); ok {
			m.kategori = kat
			m.aktif = nil
		}
	case arayuz.Olay:
		switch {
		case v.Olay == arayuz.OlaySec && v.ID == "konular":
			m.mesgul = true
			return m, m.konuAc(v.Deger)
		case v.Olay == arayuz.OlayDegisti && v.ID == "kategori":
			m.kategori = v.Deger
		case v.Olay == arayuz.OlayTikla && v.ID == "tum":
			m.kategori = ""
			m.aktif = nil
		case v.Olay == arayuz.OlayTikla && v.ID == "yeniKonu":
			m.yeniAcik = true
			m.hata = ""
		case v.Olay == arayuz.OlayTikla && v.ID == "konuSil" && m.aktif != nil:
			if m.c != nil {
				if err := m.c.DeleteOwnPost(m.aktif.ID); err != nil {
					m.hata = err.Error()
					return m, nil
				}
				m.aktif = nil
				m.hata = ""
				return m, m.konulariYukle()
			}
		case v.Olay == arayuz.OlayDiyalogKapat, v.Olay == arayuz.OlayTikla && v.ID == "vazgec":
			m.yeniAcik = false
		case v.Olay == arayuz.OlayGeri:
			m.aktif = nil
		case v.Olay == arayuz.OlayGonder && v.ID == "yeniKonuForm":
			kat := strings.TrimSpace(v.Degerler["kategori"])
			if kat == "" && len(protokol.Kategoriler) > 0 {
				kat = protokol.Kategoriler[0]
			}
			baslik := strings.TrimSpace(v.Degerler["baslik"])
			govde := strings.TrimSpace(v.Degerler["govde"])
			if m.c != nil && baslik != "" && govde != "" {
				if err := m.c.CreatePost(kat, baslik, govde); err != nil {
					m.hata = err.Error()
					return m, nil
				}
				m.yeniAcik = false
				m.hata = ""
				return m, m.konulariYukle()
			}
		case v.Olay == arayuz.OlayGonder && v.ID == "yanitForm" && m.aktif != nil:
			govde := strings.TrimSpace(v.Degerler["govde"])
			if m.c != nil && govde != "" {
				if err := m.c.CreateReply(m.aktif.ID, govde); err != nil {
					m.hata = err.Error()
					return m, nil
				}
				m.hata = ""
				return m, tea.Batch(m.konuAc(m.aktif.ID), m.konulariYukle())
			}
		}
	}
	return m, nil
}

func (m *mobilForumModel) View() string { return "" }

func (m *mobilForumModel) Arayuz() arayuz.Ekran {
	katSec := []arayuz.Secenek{{Deger: "", Etiket: dil.T("Tümü")}}
	for _, k := range protokol.Kategoriler {
		katSec = append(katSec, arayuz.Secenek{Deger: k, Etiket: dil.T(k)})
	}
	e := arayuz.Ekran{
		Baslik: dil.T("Forum"),
		Ikon:   "forum",
		Mesgul: m.mesgul,
		Yol:    []arayuz.Kirinti{{Metin: dil.T("Forum")}},
		Araclar: []arayuz.Oge{
			arayuz.Secim("kategori", "", m.kategori, katSec, arayuz.Aninda),
			arayuz.Dugme("yeniKonu", dil.T("Konu"), arayuz.Birincil, arayuz.IleIkon("arti")),
		},
	}
	if m.kategori != "" {
		e.Yol = []arayuz.Kirinti{{ID: "tum", Metin: dil.T("Forum")}, {Metin: dil.T(m.kategori)}}
	}

	var ogeler []arayuz.ListeOgesi
	for _, k := range m.konular {
		if m.kategori != "" && k.Category != m.kategori {
			continue
		}
		o := arayuz.ListeOgesi{
			ID:     k.ID,
			Baslik: k.Title,
			Alt:    dil.T(k.Category) + " · " + k.AuthorName,
		}
		if k.ReplyCount > 0 {
			o.Rozetler = []arayuz.Rozet{{Metin: strconv.Itoa(k.ReplyCount)}}
		}
		ogeler = append(ogeler, o)
	}
	secili := ""
	if m.aktif != nil {
		secili = m.aktif.ID
	}
	sol := arayuz.Yigin(arayuz.Liste("konular", ogeler, arayuz.IleSecili(secili), arayuz.Aranabilir))

	var sag []arayuz.Oge
	if m.hata != "" {
		sag = append(sag, arayuz.Kart(arayuz.Metin(m.hata, arayuz.IleStil("hata"))))
	}
	if m.aktif != nil {
		var araclar []arayuz.Oge
		kendi := m.benAnaht != "" && strings.EqualFold(m.aktif.AuthorKey, m.benAnaht)
		if kendi {
			araclar = append(araclar, arayuz.Dugme("konuSil", dil.T("Sil"), arayuz.Tehlikeli,
				arayuz.IleOnay(dil.T("Emin misin?"), m.aktif.Title, dil.T("Sil"))))
		}
		opt := []arayuz.Ayar{
			arayuz.IleBaslik(m.aktif.Title),
			arayuz.IleZaman(m.aktif.CreatedAt.Format(time.RFC3339)),
			arayuz.Muhurlu,
		}
		if kendi {
			opt = append(opt, arayuz.KendiGonderisi)
		}
		if len(araclar) > 0 {
			opt = append(opt, arayuz.IleAraclar(araclar...))
		}
		sag = append(sag, arayuz.Gonderi(m.aktif.ID, m.aktif.AuthorName, []arayuz.Oge{arayuz.Metin(m.aktif.Body)}, opt...))
		for _, r := range m.aktif.Replies {
			ropt := []arayuz.Ayar{
				arayuz.IleZaman(r.CreatedAt.Format(time.RFC3339)),
				arayuz.YanitGonderisi,
				arayuz.Muhurlu,
			}
			if m.benAnaht != "" && strings.EqualFold(r.AuthorKey, m.benAnaht) {
				ropt = append(ropt, arayuz.KendiGonderisi)
			}
			sag = append(sag, arayuz.Gonderi(r.ID, r.AuthorName, []arayuz.Oge{arayuz.Metin(r.Body)}, ropt...))
		}
		sag = append(sag, arayuz.Form("yanitForm",
			arayuz.MetinAlani("govde", dil.T("Yanıt"), "", arayuz.Zorunlu),
			arayuz.Dugme("yanitGonder", dil.T("gönder"), arayuz.Birincil, arayuz.Gonderir, arayuz.IleIkon("gonder")),
		))
	} else {
		sag = append(sag, arayuz.Bos("forum", dil.T("Forum"), ""))
	}

	e.Govde = new(arayuz.Bolunmus(sol, arayuz.Yigin(sag...)))
	if m.yeniAcik {
		secenekler := make([]arayuz.Secenek, 0, len(protokol.Kategoriler))
		for _, k := range protokol.Kategoriler {
			secenekler = append(secenekler, arayuz.Secenek{Deger: k, Etiket: dil.T(k)})
		}
		defKat := m.kategori
		if defKat == "" && len(protokol.Kategoriler) > 0 {
			defKat = protokol.Kategoriler[0]
		}
		e.Diyalog = &arayuz.Diyalog{
			ID:     "yeniKonu",
			Baslik: dil.T("Konu"),
			Govde: new(arayuz.Form("yeniKonuForm",
				arayuz.Secim("kategori", dil.T("Genel"), defKat, secenekler),
				arayuz.Girdi("baslik", dil.T("Başlık"), "", arayuz.Zorunlu, arayuz.Odakli),
				arayuz.MetinAlani("govde", dil.T("Konu"), "", arayuz.Zorunlu),
			)),
			Dugmeler: []arayuz.Oge{
				arayuz.Dugme("vazgec", dil.T("vazgeç"), arayuz.Hayalet),
				arayuz.Dugme("olustur", dil.T("gönder"), arayuz.Birincil, arayuz.Gonderir),
			},
		}
	}
	return e
}

// ── Gömülü Özel Chat (DM) ───────────────────────────────────────────────────

type mobilDMModel struct {
	c        *pluginapi.Client
	gecmis   []pluginapi.DMRecord
	okundu   map[string]time.Time
	esler    []pluginapi.PeerInfo
	secili   string
	gorunur  bool
	yeniAcik bool
	hata     string
}

type dmYuklendiMsg struct {
	gecmis []pluginapi.DMRecord
	okundu map[string]time.Time
	esler  []pluginapi.PeerInfo
	err    error
}
type dmTikMsg struct{}

func yeniMobilDMModel(c *pluginapi.Client) *mobilDMModel {
	return &mobilDMModel{c: c, okundu: map[string]time.Time{}}
}

func (m *mobilDMModel) Init() tea.Cmd {
	return tea.Batch(m.yukle(), tea.Tick(3*time.Second, func(time.Time) tea.Msg { return dmTikMsg{} }))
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
	var son time.Time
	for _, r := range m.gecmis {
		if r.PeerID == m.secili && !r.Outgoing && !protokol.MakineIletisiMi(r.Text) && r.At.After(son) {
			son = r.At
		}
	}
	if son.IsZero() || !son.After(m.okundu[m.secili]) {
		return
	}
	if m.okundu == nil {
		m.okundu = map[string]time.Time{}
	}
	m.okundu[m.secili] = son
	go func(c *pluginapi.Client, pid string, at time.Time) {
		_ = c.MarkDMRead(pid, at)
		_ = c.MarkNotificationRead("", "dm:"+pid)
	}(m.c, m.secili, son)
}

func (m *mobilDMModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case arayuz.Gorunurluk:
		m.gorunur = v.Gorunur
		m.okunduIsaretle()
	case dmTikMsg:
		return m, tea.Batch(m.yukle(), tea.Tick(3*time.Second, func(time.Time) tea.Msg { return dmTikMsg{} }))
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
			m.okunduIsaretle()
		}
	case arayuz.Olay:
		switch {
		case v.Olay == arayuz.OlaySec && v.ID == "esler":
			m.secili = v.Deger
			m.okunduIsaretle()
		case v.Olay == arayuz.OlayTikla && v.ID == "yeni":
			m.yeniAcik = true
			m.hata = ""
		case v.Olay == arayuz.OlayDiyalogKapat, v.Olay == arayuz.OlayTikla && v.ID == "vazgec":
			m.yeniAcik = false
		case v.Olay == arayuz.OlayGeri:
			m.secili = ""
		case v.Olay == arayuz.OlayGonder && v.ID == "yeniDMForm":
			pid := strings.TrimSpace(v.Degerler["peer"])
			if !pluginapi.GecerliPeerID(pid) {
				m.hata = "Peer ID"
				return m, nil
			}
			m.secili = pid
			m.yeniAcik = false
			m.hata = ""
			m.okunduIsaretle()
		case v.Olay == arayuz.OlayGonder && v.ID == "dmForm" && m.secili != "":
			metin := strings.TrimSpace(v.Degerler["metin"])
			if m.c != nil && metin != "" {
				if err := m.c.SendDMQueued(m.secili, metin); err != nil {
					m.hata = err.Error()
					return m, nil
				}
				m.hata = ""
				return m, m.yukle()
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
		e.Diyalog = &arayuz.Diyalog{
			ID:     "yeniDM",
			Baslik: dil.T("Peer ID"),
			Govde:  new(arayuz.Form("yeniDMForm", arayuz.Girdi("peer", dil.T("Peer ID"), "", girdiOpt...))),
			Dugmeler: []arayuz.Oge{
				arayuz.Dugme("vazgec", dil.T("vazgeç"), arayuz.Hayalet),
				arayuz.Dugme("baslat", dil.T("aç"), arayuz.Birincil, arayuz.Gonderir),
			},
		}
	}
	return e
}

// ── Gömülü Kişisel Site ─────────────────────────────────────────────────────

type mobilSiteModel struct {
	c        *pluginapi.Client
	sayfalar []pluginapi.SitePageInfo
	secili   string
	duzenle  bool
	hata     string
}

type siteYuklendiMsg struct {
	sayfalar []pluginapi.SitePageInfo
	err      error
}

func yeniMobilSiteModel(c *pluginapi.Client) *mobilSiteModel {
	return &mobilSiteModel{c: c}
}

func (m *mobilSiteModel) Init() tea.Cmd { return m.yukle() }

func (m *mobilSiteModel) yukle() tea.Cmd {
	c := m.c
	return func() tea.Msg {
		if c == nil {
			return siteYuklendiMsg{}
		}
		s, err := c.SitePages()
		return siteYuklendiMsg{sayfalar: s, err: err}
	}
}

func (m *mobilSiteModel) seciliSayfa() *pluginapi.SitePageInfo {
	for i := range m.sayfalar {
		if m.sayfalar[i].Slug == m.secili {
			return &m.sayfalar[i]
		}
	}
	return nil
}

func (m *mobilSiteModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case siteYuklendiMsg:
		if v.err == nil {
			m.sayfalar = v.sayfalar
		}
	case arayuz.Olay:
		switch {
		case v.Olay == arayuz.OlaySec && v.ID == "sayfalar":
			m.secili = v.Deger
			m.hata = ""
		case v.Olay == arayuz.OlayTikla && v.ID == "yeniSayfa":
			m.duzenle = true
			m.hata = ""
		case v.Olay == arayuz.OlayTikla && v.ID == "sayfaSil" && m.secili != "":
			if m.c != nil {
				if err := m.c.DeleteSitePage(m.secili); err != nil {
					m.hata = err.Error()
					return m, nil
				}
				m.secili = ""
				m.hata = ""
				return m, m.yukle()
			}
		case v.Olay == arayuz.OlayDiyalogKapat, v.Olay == arayuz.OlayTikla && v.ID == "vazgec":
			m.duzenle = false
		case v.Olay == arayuz.OlayGeri:
			m.secili = ""
		case v.Olay == arayuz.OlayGonder && v.ID == "sayfaForm":
			slug := strings.TrimSpace(v.Degerler["slug"])
			baslik := strings.TrimSpace(v.Degerler["baslik"])
			govde := strings.TrimSpace(v.Degerler["govde"])
			if m.c != nil && slug != "" && baslik != "" {
				if err := m.c.PublishSitePage(slug, baslik, govde); err != nil {
					m.hata = err.Error()
					return m, nil
				}
				m.secili = slug
				m.duzenle = false
				m.hata = ""
				return m, m.yukle()
			}
		}
	}
	return m, nil
}

func (m *mobilSiteModel) View() string { return "" }

func (m *mobilSiteModel) Arayuz() arayuz.Ekran {
	e := arayuz.Ekran{
		Baslik: dil.T("Kişisel site"),
		Ikon:   "belge",
		Yol:    []arayuz.Kirinti{{Metin: dil.T("Kişisel site")}},
		Araclar: []arayuz.Oge{
			arayuz.Dugme("yeniSayfa", dil.T("Başlık"), arayuz.Birincil, arayuz.IleIkon("arti")),
		},
	}
	ogeler := make([]arayuz.ListeOgesi, 0, len(m.sayfalar))
	for _, s := range m.sayfalar {
		ogeler = append(ogeler, arayuz.ListeOgesi{
			ID: s.Slug, Baslik: s.Title, Alt: "/" + s.Slug, Ikon: "belge",
		})
	}
	sol := arayuz.Yigin(arayuz.Liste("sayfalar", ogeler, arayuz.IleSecili(m.secili), arayuz.Aranabilir))

	var sag []arayuz.Oge
	if m.hata != "" {
		sag = append(sag, arayuz.Kart(arayuz.Metin(m.hata, arayuz.IleStil("hata"))))
	}
	if s := m.seciliSayfa(); s != nil {
		sag = append(sag,
			arayuz.Kart(
				arayuz.SatirOge(
					arayuz.Baslik(2, s.Title),
					arayuz.Dugme("sayfaSil", dil.T("Sil"), arayuz.Tehlikeli,
						arayuz.IleOnay(dil.T("Emin misin?"), s.Title, dil.T("Sil"))),
				),
				arayuz.Metin("/"+s.Slug, arayuz.IleStil("kod")),
				arayuz.Metin(s.Body),
			),
		)
	} else {
		sag = append(sag, arayuz.Bos("belge", dil.T("Kişisel site"), ""))
	}
	e.Govde = new(arayuz.Bolunmus(sol, arayuz.Yigin(sag...)))
	if m.duzenle {
		e.Diyalog = &arayuz.Diyalog{
			ID:     "yeniSayfa",
			Baslik: dil.T("Kişisel site"),
			Govde: new(arayuz.Form("sayfaForm",
				arayuz.Girdi("slug", "Slug", "home", arayuz.Zorunlu, arayuz.Odakli),
				arayuz.Girdi("baslik", dil.T("Başlık"), "", arayuz.Zorunlu),
				arayuz.MetinAlani("govde", dil.T("Konu"), "", arayuz.Zorunlu),
			)),
			Dugmeler: []arayuz.Oge{
				arayuz.Dugme("vazgec", dil.T("vazgeç"), arayuz.Hayalet),
				arayuz.Dugme("yayimla", dil.T("kaydet"), arayuz.Birincil, arayuz.Gonderir),
			},
		}
	}
	return e
}
