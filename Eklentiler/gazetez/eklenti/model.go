package eklenti

// model.go — Gazetez eklentisinin ortak Bubble Tea durumu: masaüstü
// (arayuz.go) ve terminal (view.go) aynı veri akışını ve olayları paylaşır.

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
)

const (
	sekmeGazete    = "gazete"
	sekmeMektuplar = "mektuplar"
	sekmeArsiv     = "arsiv"
)

const (
	siralaTarih  = "tarih"
	siralaBegeni = "begeni"
)

type baskiGeldiMsg struct {
	yazimGunu int
	baski     Baski
	err       error
}

type arsivGeldiMsg struct {
	liste []BaskiOzeti
	err   error
}

type saatTikMsg time.Time

func saatTikle() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return saatTikMsg(t) })
}

type model struct {
	kaynak kaynak
	simdi  func() time.Time

	andSurumu int // arayuz.Merhaba.Surum (1 ya da 2)
	gorunur   bool

	// Durum
	sekme       string
	yazimGunu   int    // görüntülenen baskının yazım günü (varsayılan: bugün - 1)
	bolum       string // "" = tüm bölümler
	seciliHaber string // seçili haber ID'si
	arsivSirala string // siralaTarih | siralaBegeni

	baski          Baski
	baskiYuklendi  bool
	baskiYukleniyr bool
	arsiv          []BaskiOzeti
	arsivYuklendi  bool
	arsivYukleniyr bool
	hata           error // son yükleme hatası (bkz. hataMetni)

	// Terminal görünümü durumu
	w, h        int
	imlec       int
	okumaModu   bool
	okumaKaydir int
}

func yeniModel(k kaynak) model {
	return yeniModelZamanla(k, time.Now)
}

func yeniModelZamanla(k kaynak, simdi func() time.Time) model {
	bugun := gunNo(simdi())
	return model{
		kaynak:         k,
		simdi:          simdi,
		sekme:          sekmeGazete,
		yazimGunu:      bugun - 1,
		arsivSirala:    siralaTarih,
		baskiYukleniyr: true,
		arsivYukleniyr: true,
	}
}

func (m model) bugunGunu() int { return gunNo(m.simdi()) }

// enSonYazimGunu, yayımlanmış en güncel sayının yazım günüdür (bugün - 1).
func (m model) enSonYazimGunu() int { return m.bugunGunu() - 1 }

// ilkYazimGunu, Sayı 1'in yazım günüdür.
func (m model) ilkYazimGunu() int { return ilkSayiYayinGunu - 1 }

func (m model) baskiYukleCmd(yazimGunu int) tea.Cmd {
	k := m.kaynak
	bugun := m.bugunGunu()
	return func() tea.Msg {
		ctx, iptal := context.WithTimeout(context.Background(), 14*time.Second)
		defer iptal()
		b, err := k.BaskiGetir(ctx, yazimGunu, bugun)
		return baskiGeldiMsg{yazimGunu: yazimGunu, baski: b, err: err}
	}
}

func (m model) arsivYukleCmd() tea.Cmd {
	k := m.kaynak
	bugun := m.bugunGunu()
	return func() tea.Msg {
		ctx, iptal := context.WithTimeout(context.Background(), 14*time.Second)
		defer iptal()
		l, err := k.ArsivGetir(ctx, bugun)
		return arsivGeldiMsg{liste: l, err: err}
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		m.baskiYukleCmd(m.yazimGunu),
		m.arsivYukleCmd(),
		saatTikle(),
	)
}

// gorunenHaberler, etkin bölüm süzgecine uyan haberlerdir.
func (m model) gorunenHaberler() []Haber {
	if m.bolum == "" {
		return m.baski.Haberler
	}
	var out []Haber
	for _, h := range m.baski.Haberler {
		if h.Bolum == m.bolum {
			out = append(out, h)
		}
	}
	return out
}

// aktifHaber, sağ bölmede gösterilecek seçili haberdir.
func (m model) aktifHaber() (Haber, bool) {
	liste := m.gorunenHaberler()
	if len(liste) == 0 {
		return Haber{}, false
	}
	for _, h := range liste {
		if h.ID == m.seciliHaber {
			return h, true
		}
	}
	return liste[0], true
}

// haberMektuplari, belirli bir habere yazılmış okur mektuplarıdır.
func (m model) haberMektuplari(haberID string) []Mektup {
	var out []Mektup
	for _, mk := range m.baski.Mektuplar {
		if mk.HaberID == haberID {
			out = append(out, mk)
		}
	}
	return out
}

// siraliArsiv, etkin sıralamaya (tarih ya da beğeni) göre arşiv listesidir.
func (m model) siraliArsiv() []BaskiOzeti {
	out := slices.Clone(m.arsiv)
	if m.arsivSirala == siralaBegeni {
		slices.SortFunc(out, func(a, b BaskiOzeti) int {
			if a.Begeni != b.Begeni {
				return b.Begeni - a.Begeni
			}
			return b.YazimGunu - a.YazimGunu
		})
	} else {
		slices.SortFunc(out, func(a, b BaskiOzeti) int {
			return b.YazimGunu - a.YazimGunu
		})
	}
	return out
}

// hataMetni, son yükleme hatasının etkin dildeki metnidir.
func (m model) hataMetni() string {
	return dil.F("Gazetez'e ulaşılamadı: %s", m.hata.Error())
}

func (m model) menuCmd() tea.Cmd {
	if m.andSurumu < 2 {
		return nil
	}
	return arayuz.Menu([]arayuz.MenuOgesi{
		{ID: "sekme:" + sekmeGazete, Etiket: dil.T("Bugünün Gazetesi"), Ikon: "belge", Sayi: len(m.baski.Haberler)},
		{ID: "sekme:" + sekmeMektuplar, Etiket: dil.T("Okur Mektupları"), Ikon: "sohbet", Sayi: len(m.baski.Mektuplar)},
		{ID: "sekme:" + sekmeArsiv, Etiket: dil.T("Arşiv"), Ikon: "kure", Sayi: len(m.arsiv)},
	})
}

func (m *model) baskiyaGit(yazimGunu int) tea.Cmd {
	if yazimGunu < m.ilkYazimGunu() {
		yazimGunu = m.ilkYazimGunu()
	}
	if yazimGunu > m.enSonYazimGunu() {
		yazimGunu = m.enSonYazimGunu()
	}
	m.yazimGunu = yazimGunu
	m.sekme = sekmeGazete
	m.bolum = ""
	m.seciliHaber = ""
	m.imlec = 0
	m.okumaModu = false
	m.okumaKaydir = 0
	m.baskiYukleniyr = true
	m.hata = nil
	return m.baskiYukleCmd(yazimGunu)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil

	case saatTikMsg:
		return m, saatTikle()

	case baskiGeldiMsg:
		if msg.yazimGunu != m.yazimGunu {
			return m, nil // eski istek
		}
		m.baskiYukleniyr = false
		if msg.err != nil {
			m.hata = msg.err
			return m, nil
		}
		m.baski = msg.baski
		m.baskiYuklendi = true
		m.hata = nil
		liste := m.gorunenHaberler()
		if len(liste) > 0 {
			bulundu := false
			for _, h := range liste {
				if h.ID == m.seciliHaber {
					bulundu = true
					break
				}
			}
			if !bulundu {
				m.seciliHaber = liste[0].ID
			}
		} else {
			m.seciliHaber = ""
		}
		return m, m.menuCmd()

	case arsivGeldiMsg:
		m.arsivYukleniyr = false
		if msg.err == nil {
			m.arsiv = msg.liste
			m.arsivYuklendi = true
		}
		return m, m.menuCmd()

	case arayuz.Merhaba:
		m.andSurumu = msg.Surum
		return m, m.menuCmd()

	case arayuz.DilDegisti:
		return m, m.menuCmd() // ekran kendiliğinden yeni dilde çizilir; menü yeniden gönderilmeli

	case arayuz.Gorunurluk:
		m.gorunur = msg.Gorunur
		return m, nil

	case arayuz.Git:
		if sekme, ok := strings.CutPrefix(msg.Hedef, "sekme:"); ok {
			switch sekme {
			case sekmeGazete, sekmeMektuplar, sekmeArsiv:
				m.sekme = sekme
				m.imlec = 0
				m.okumaModu = false
			}
		}
		return m, nil

	case arayuz.Olay:
		return m.arayuzOlayiIsle(msg)

	case tea.KeyMsg:
		return m.tusIsle(msg)
	}
	return m, nil
}

func (m model) arayuzOlayiIsle(o arayuz.Olay) (tea.Model, tea.Cmd) {
	switch {
	case o.Olay == arayuz.OlaySekme && o.ID == "sekmeler":
		if o.Deger == sekmeGazete || o.Deger == sekmeMektuplar || o.Deger == sekmeArsiv {
			m.sekme = o.Deger
		}
		return m, nil

	case o.Olay == arayuz.OlayDegisti && o.ID == "bolum":
		m.bolum = o.Deger
		liste := m.gorunenHaberler()
		if len(liste) > 0 {
			m.seciliHaber = liste[0].ID
		} else {
			m.seciliHaber = ""
		}
		return m, nil

	case o.Olay == arayuz.OlayDegisti && o.ID == "arsivSirala":
		if o.Deger == siralaBegeni || o.Deger == siralaTarih {
			m.arsivSirala = o.Deger
		}
		return m, nil

	case (o.Olay == arayuz.OlaySec || o.Olay == arayuz.OlayAc) && o.ID == "haberler":
		m.seciliHaber = o.Deger
		return m, nil

	case (o.Olay == arayuz.OlaySec || o.Olay == arayuz.OlayAc) && o.ID == "arsivTablo":
		if g, err := strconv.Atoi(o.Deger); err == nil && g > 0 {
			cmd := m.baskiyaGit(g)
			return m, cmd
		}
		return m, nil

	case o.Olay == arayuz.OlayTikla && o.ID == "arsivAc":
		if g, err := strconv.Atoi(o.Deger); err == nil && g > 0 {
			cmd := m.baskiyaGit(g)
			return m, cmd
		}
		return m, nil

	case o.Olay == arayuz.OlayTikla && o.ID == "onceki":
		cmd := m.baskiyaGit(m.yazimGunu - 1)
		return m, cmd

	case o.Olay == arayuz.OlayTikla && o.ID == "sonraki":
		cmd := m.baskiyaGit(m.yazimGunu + 1)
		return m, cmd

	case o.Olay == arayuz.OlayTikla && (o.ID == "bugun" || o.ID == "kok"):
		cmd := m.baskiyaGit(m.enSonYazimGunu())
		return m, cmd

	case o.Olay == arayuz.OlayTikla && o.ID == "yenile":
		m.baskiYukleniyr = true
		m.arsivYukleniyr = true
		m.hata = nil
		return m, tea.Batch(m.baskiYukleCmd(m.yazimGunu), m.arsivYukleCmd())

	case o.Olay == arayuz.OlayGeri:
		if m.sekme != sekmeGazete {
			m.sekme = sekmeGazete
		} else if m.bolum != "" {
			m.bolum = ""
		}
		return m, nil
	}
	return m, nil
}

func (m model) tusIsle(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc":
		if m.okumaModu {
			m.okumaModu = false
			m.okumaKaydir = 0
			return m, nil
		}
		return m, tea.Quit
	case "tab":
		m.okumaModu = false
		m.okumaKaydir = 0
		m.imlec = 0
		switch m.sekme {
		case sekmeGazete:
			m.sekme = sekmeMektuplar
		case sekmeMektuplar:
			m.sekme = sekmeArsiv
		default:
			m.sekme = sekmeGazete
		}
		return m, nil
	case "r":
		m.baskiYukleniyr = true
		m.arsivYukleniyr = true
		m.hata = nil
		return m, tea.Batch(m.baskiYukleCmd(m.yazimGunu), m.arsivYukleCmd())
	case "[", "left":
		if !m.okumaModu && m.yazimGunu > m.ilkYazimGunu() {
			cmd := m.baskiyaGit(m.yazimGunu - 1)
			return m, cmd
		}
	case "]", "right":
		if !m.okumaModu && m.yazimGunu < m.enSonYazimGunu() {
			cmd := m.baskiyaGit(m.yazimGunu + 1)
			return m, cmd
		}
	case "t":
		if !m.okumaModu {
			cmd := m.baskiyaGit(m.enSonYazimGunu())
			return m, cmd
		}
	case "up", "k":
		if m.okumaModu {
			if m.okumaKaydir > 0 {
				m.okumaKaydir--
			}
		} else if m.imlec > 0 {
			m.imlec--
			m.imlectenSec()
		}
		return m, nil
	case "down", "j":
		if m.okumaModu {
			m.okumaKaydir++
		} else {
			n := m.listeUzunlugu()
			if m.imlec < n-1 {
				m.imlec++
				m.imlectenSec()
			}
		}
		return m, nil
	case "enter":
		switch m.sekme {
		case sekmeGazete:
			liste := m.gorunenHaberler()
			if m.imlec >= 0 && m.imlec < len(liste) {
				m.seciliHaber = liste[m.imlec].ID
				m.okumaModu = true
				m.okumaKaydir = 0
			}
		case sekmeArsiv:
			liste := m.siraliArsiv()
			if m.imlec >= 0 && m.imlec < len(liste) {
				cmd := m.baskiyaGit(liste[m.imlec].YazimGunu)
				return m, cmd
			}
		}
		return m, nil
	}
	return m, nil
}

func (m model) listeUzunlugu() int {
	switch m.sekme {
	case sekmeGazete:
		return len(m.gorunenHaberler())
	case sekmeMektuplar:
		return len(m.baski.Mektuplar)
	case sekmeArsiv:
		return len(m.arsiv)
	}
	return 0
}

func (m *model) imlectenSec() {
	if m.sekme == sekmeGazete {
		liste := m.gorunenHaberler()
		if m.imlec >= 0 && m.imlec < len(liste) {
			m.seciliHaber = liste[m.imlec].ID
		}
	}
}
