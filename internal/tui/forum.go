package tui

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bbcode"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/internal/profile"
	"github.com/lucian95511/and/internal/site"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/ui"
)

type forumEkran int

const (
	fEkKategoriler forumEkran = iota
	fEkKonular
	fEkKonu
	fEkYanit
	fEkProfil
	fEkYeniKonu
)

type forumKonuGeldiMsg struct{ konu *forum.Post }
type forumYanitGeldiMsg struct{ yanit *forum.Reply }
type forumYanitGonderildiMsg struct{ konuID string }
type forumKonuAcildiMsg struct{ konu *forum.Post }
type forumHataMsg string
type forumBildirimTemizleMsg struct{}
type forumSilMsg struct{ err error }

// forumKonuSilindiMsg: konu bu düğümden kaldırıldı (başka cihazda silindi,
// yazarı ya da bir moderatör sildi, süresi doldu ya da burada silindi).
type forumKonuSilindiMsg struct{ id string }

type forumModel struct {
	ctx          context.Context
	identity     *stdcrypto.Identity
	dataDir      string
	forum        *forum.Forum
	profileStore *profile.Store
	siteStore    *site.Store

	// mod/modTopic: banlama için moderasyon sistemine erişim, nil olabilir.
	mod      *moderation.Moderator
	modTopic *network.Topic

	profilOnceki forumEkran // fEkProfil'e girmeden önceki ekran — esc ile oraya döner
	profilAd     string
	profilKey    string
	// profilAc her çağrıldığında bir kez hesaplanır (bkz. resolveBanAuthority).
	profilCanBan   bool
	banIsFounder   bool
	banCert        *moderation.ModeratorCert
	profilIsBanned bool
	// banConfirming/banDurationIdx/banReasonInput: fEkProfil içinde "b" ile
	// açılan süre+sebep onay alt-durumu; unbanConfirming "u" ile açılan
	// daha basit e/h onayı.
	banConfirming   bool
	banDurationIdx  int
	banReasonInput  textinput.Model
	unbanConfirming bool

	ekran     forumEkran
	genislik  int
	yukseklik int

	katIdx       int
	katScrollOff int

	kategori      string
	konular       []*forum.Post
	konuIdx       int
	konuScrollOff int

	aktifKonu *forum.Post
	yanitlar  []*forum.Reply
	konuVP    viewport.Model

	silOnay bool

	yanitAlan textarea.Model
	// taslaklar, konu başına gönderilmemiş yanıtlardır (bkz. taslak.go);
	// taslakKonu, yanıt kutusundaki metnin ait olduğu konudur.
	taslaklar  *yanitTaslaklari
	taslakKonu string

	konuBaslik textinput.Model
	konuIcerik textarea.Model
	konuOdak   int // 0: başlık, 1: içerik

	errMsg  string
	okMsg   string
	gonderi bool
}

const (
	fMaxBaslik = 100
	fMaxYanit  = 4096
)

func newForumModel(ctx context.Context, f *forum.Forum, identity *stdcrypto.Identity, profileStore *profile.Store, siteStore *site.Store, dataDir string, mod *moderation.Moderator, modTopic *network.Topic) forumModel {
	ya := textarea.New()
	ya.Placeholder = dil.T("yanıtını buraya yaz…")
	ya.SetHeight(6)
	ya.CharLimit = fMaxYanit
	ya.ShowLineNumbers = false
	ui.StyleTextarea(&ya)

	kb := textinput.New()
	kb.Placeholder = dil.T("Konunun başlığı")
	kb.CharLimit = fMaxBaslik
	styleInput(&kb)

	ki := textarea.New()
	ki.Placeholder = dil.T("Ne paylaşmak istiyorsun?")
	ki.SetHeight(8)
	ki.CharLimit = forum.MaxBodyBytes
	ki.ShowLineNumbers = false
	ui.StyleTextarea(&ki)

	banIn := textinput.New()
	banIn.Placeholder = dil.T("sebep…")
	banIn.CharLimit = 256
	styleInput(&banIn)

	return forumModel{
		ctx:            ctx,
		identity:       identity,
		dataDir:        dataDir,
		forum:          f,
		profileStore:   profileStore,
		siteStore:      siteStore,
		mod:            mod,
		modTopic:       modTopic,
		ekran:          fEkKategoriler,
		yanitAlan:      ya,
		konuBaslik:     kb,
		konuIcerik:     ki,
		taslaklar:      yanitTaslaklariniYukle(dataDir),
		banReasonInput: banIn,
		konuVP:         viewport.New(0, 0),
	}
}

func (m forumModel) openAtPost(postID string) forumModel {
	if m.forum == nil {
		return m
	}
	p := m.forum.PostByID(postID)
	if p == nil {
		return m
	}
	for i, cat := range forum.Categories {
		if cat == p.Category {
			m.katIdx = i
			break
		}
	}
	m.kategori = p.Category
	m.konular = m.forum.PostsByCategory(p.Category)
	m.konuScrollOff = 0
	for i, k := range m.konular {
		if k.ID == postID {
			m.konuIdx = i
			gorubilir := m.gorubilirKonuSayisi()
			if m.konuIdx >= gorubilir {
				m.konuScrollOff = m.konuIdx - gorubilir/2
			}
			break
		}
	}
	m.aktifKonu = p
	m.yanitlar = m.forum.Replies(postID)
	m.forumKonuVPGuncelle()
	m.ekran = fEkKonu
	return m
}

func (m forumModel) Init() tea.Cmd {
	if m.forum == nil {
		return textinput.Blink
	}
	return tea.Batch(
		forumDinleKonu(m.forum.NewPosts()),
		forumDinleYanit(m.forum.NewReplies()),
		forumDinleSilinen(m.forum.DeletedPosts()),
		textinput.Blink,
	)
}

func forumDinleSilinen(ch <-chan string) tea.Cmd {
	return func() tea.Msg {
		id, ok := <-ch
		if !ok {
			return nil
		}
		return forumKonuSilindiMsg{id: id}
	}
}

// konulariYenile, açık kategorinin konu listesini forumdan yeniden okur.
// Seçim listenin sonunu aşmaz: son konu silinince enter dizinin dışına
// çıkmasın.
func (m forumModel) konulariYenile() forumModel {
	if m.forum == nil || m.kategori == "" {
		return m
	}
	m.konular = m.forum.PostsByCategory(m.kategori)
	if m.konuIdx >= len(m.konular) {
		m.konuIdx = len(m.konular) - 1
	}
	if m.konuIdx < 0 {
		m.konuIdx = 0
	}
	if m.konuScrollOff > m.konuIdx {
		m.konuScrollOff = m.konuIdx
	}
	return m
}

func forumDinleKonu(ch <-chan *forum.Post) tea.Cmd {
	return func() tea.Msg {
		k, ok := <-ch
		if !ok {
			return nil
		}
		return forumKonuGeldiMsg{konu: k}
	}
}

func forumDinleYanit(ch <-chan *forum.Reply) tea.Cmd {
	return func() tea.Msg {
		y, ok := <-ch
		if !ok {
			return nil
		}
		return forumYanitGeldiMsg{yanit: y}
	}
}

func forumBildirimTemizle() tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg {
		return forumBildirimTemizleMsg{}
	})
}

func (m forumModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.genislik, m.yukseklik = msg.Width, msg.Height
		vw := icGenislik(msg.Width)
		// Çerçeve (4) + başlık (3) + konu başlığı ve meta (3) + "devamı var",
		// ayraç, bildirim ve iki satıra kadar kısayol (6).
		vh := msg.Height - 16
		if vh < 4 {
			vh = 4
		}
		m.konuVP.Width = vw
		m.konuVP.Height = vh
		m.yanitAlan.SetWidth(ui.Measure(vw))
		m.konuBaslik.Width = ui.Measure(vw) - 4
		m.konuIcerik.SetWidth(ui.Measure(vw))
		m.banReasonInput.Width = vw - 4
		// konuVP, konu gövdesi ile profil metni arasında paylaşılıyor (bkz.
		// profilAc) — hangi ekran aktifse yalnızca onun içeriği yeniden
		// oluşturulmalı, aksi halde profil ekranındayken konuVP'nin içeriği
		// sessizce konu gövdesiyle değişebilir (başlık hâlâ "Profil: ..."
		// derken).
		switch m.ekran {
		case fEkKonu:
			m.forumKonuVPGuncelle()
		case fEkProfil:
			m.konuVP.SetContent(profilMetni(m.konuVP.Width, m.profileStore, m.forum, nil, m.siteStore, m.mod, m.profilKey))
		}
		return m, nil

	case forumBildirimTemizleMsg:
		m.okMsg = ""
		m.errMsg = ""
		return m, nil

	case forumKonuGeldiMsg:
		if m.ekran == fEkKonular && m.kategori == msg.konu.Category {
			m.konular = m.forum.PostsByCategory(m.kategori)
		}
		return m, forumDinleKonu(m.forum.NewPosts())

	case forumYanitGeldiMsg:
		if m.ekran == fEkKonu && m.aktifKonu != nil && m.aktifKonu.ID == msg.yanit.PostID {
			m.yanitlar = m.forum.Replies(m.aktifKonu.ID)
			m.forumKonuVPGuncelle()
			m.okMsg = dil.T("Yeni yanıt geldi")
			return m, tea.Batch(forumDinleYanit(m.forum.NewReplies()), forumBildirimTemizle())
		}
		return m, forumDinleYanit(m.forum.NewReplies())

	case forumYanitGonderildiMsg:
		m.gonderi = false
		// Taslak yalnızca yanıt gerçekten gönderildiğinde silinir.
		m.taslaklar.koy(msg.konuID, "")
		m.taslaklar.kaydet()
		if m.taslakKonu == msg.konuID {
			m.yanitAlan.SetValue("")
		}
		if m.aktifKonu != nil {
			m.yanitlar = m.forum.Replies(m.aktifKonu.ID)
			m.forumKonuVPGuncelle()
			m.konuVP.GotoBottom()
			m.okMsg = dil.T("Yanıt gönderildi")
			m.ekran = fEkKonu
		}
		return m, forumBildirimTemizle()

	case forumKonuAcildiMsg:
		m.gonderi = false
		m.konuBaslik.SetValue("")
		m.konuIcerik.SetValue("")
		m.konular = m.forum.PostsByCategory(m.kategori)
		if msg.konu != nil {
			m.aktifKonu = msg.konu
			m.yanitlar = m.forum.Replies(msg.konu.ID)
			m.forumKonuVPGuncelle()
			m.ekran = fEkKonu
		} else {
			m.ekran = fEkKonular
		}
		m.okMsg = dil.T("Konun açıldı.")
		return m, forumBildirimTemizle()

	case forumHataMsg:
		m.gonderi = false
		m.errMsg = string(msg)
		if m.ekran == fEkYanit {
			// Gönderilemeyen yanıt kutuda kalır ve düzenlenebilir.
			return m, tea.Batch(m.yanitAlan.Focus(), forumBildirimTemizle())
		}
		if m.ekran == fEkYeniKonu {
			if m.konuOdak == 0 {
				return m, tea.Batch(m.konuBaslik.Focus(), forumBildirimTemizle())
			}
			return m, tea.Batch(m.konuIcerik.Focus(), forumBildirimTemizle())
		}
		return m, forumBildirimTemizle()

	case forumSilMsg:
		m.silOnay = false
		if msg.err != nil {
			m.errMsg = dil.T("Silme hatası: ") + msg.err.Error()
			return m, forumBildirimTemizle()
		}
		m.aktifKonu = nil
		m = m.konulariYenile()
		m.ekran = fEkKonular
		m.okMsg = dil.T("Konu silindi")
		return m, forumBildirimTemizle()

	case forumKonuSilindiMsg:
		dinle := forumDinleSilinen(m.forum.DeletedPosts())
		m = m.konulariYenile()
		if m.aktifKonu == nil || m.aktifKonu.ID != msg.id {
			return m, dinle
		}
		// Açık konu başka bir cihazda (ya da yazarınca, moderatörce) silindi:
		// silinmiş konuda kalınmaz.
		m.aktifKonu = nil
		m.silOnay = false
		switch m.ekran {
		case fEkKonu, fEkYanit:
			if m.ekran == fEkYanit {
				m.taslaklar.kaydet()
				m.yanitAlan.Blur()
			}
			m.ekran = fEkKonular
			m.okMsg = dil.T("Konu silindi")
			return m, tea.Batch(dinle, forumBildirimTemizle())
		case fEkProfil:
			if m.profilOnceki == fEkKonu || m.profilOnceki == fEkYanit {
				m.profilOnceki = fEkKonular
			}
		}
		return m, dinle

	case tea.KeyMsg:
		if msg.String() != "" {
			m.errMsg = ""
		}
		return m.forumTusIsle(msg)
	}
	return m, nil
}

func (m forumModel) forumTusIsle(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.ekran {
	case fEkKategoriler:
		return m.forumTusKategoriler(msg)
	case fEkKonular:
		return m.forumTusKonular(msg)
	case fEkKonu:
		return m.forumTusKonu(msg)
	case fEkYanit:
		return m.forumTusYanit(msg)
	case fEkProfil:
		return m.forumTusProfil(msg)
	case fEkYeniKonu:
		return m.forumTusYeniKonu(msg)
	}
	return m, nil
}

func (m forumModel) forumTusKategoriler(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		return m, func() tea.Msg { return backMsg{} }
	case "up", "k":
		if m.katIdx > 0 {
			m.katIdx--
			if m.katIdx < m.katScrollOff {
				m.katScrollOff = m.katIdx
			}
		}
	case "down", "j":
		if m.katIdx < len(forum.Categories)-1 {
			m.katIdx++
			gorubilir := m.gorubilirKatSayisi()
			if m.katIdx >= m.katScrollOff+gorubilir {
				m.katScrollOff = m.katIdx - gorubilir + 1
			}
		}
	case "enter":
		if m.forum != nil {
			m.kategori = forum.Categories[m.katIdx]
			m.konular = m.forum.PostsByCategory(m.kategori)
			m.konuIdx = 0
			m.konuScrollOff = 0
			m.okMsg = ""
			m.ekran = fEkKonular
		}
	}
	return m, nil
}

func (m forumModel) gorubilirKonuSayisi() int {
	if m.yukseklik < 14 {
		return 3
	}
	n := (m.yukseklik - 11) / 3 // çerçeve, başlık, ayraç ve kısayollar
	if n < 2 {
		return 2
	}
	return n
}

func (m forumModel) gorubilirKatSayisi() int {
	if m.yukseklik < 14 {
		return 8
	}
	n := m.yukseklik - 12 // çerçeve, başlık, ↑/↓ satırları, ayraç ve kısayollar
	if n < 4 {
		return 4
	}
	return n
}

func (m forumModel) konuAcEtkin() bool {
	return true
}

func (m forumModel) forumTusKonular(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.ekran = fEkKategoriler
	case "up", "k":
		if m.konuIdx > 0 {
			m.konuIdx--
			if m.konuIdx < m.konuScrollOff {
				m.konuScrollOff = m.konuIdx
			}
		}
	case "down", "j":
		if len(m.konular) > 0 && m.konuIdx < len(m.konular)-1 {
			m.konuIdx++
			gorubilir := m.gorubilirKonuSayisi()
			if m.konuIdx >= m.konuScrollOff+gorubilir {
				m.konuScrollOff = m.konuIdx - gorubilir + 1
			}
		}
	case "enter":
		if len(m.konular) > 0 {
			m.aktifKonu = m.konular[m.konuIdx]
			m.yanitlar = m.forum.Replies(m.aktifKonu.ID)
			m.forumKonuVPGuncelle()
			m.okMsg = ""
			m.ekran = fEkKonu
		}
	case "r":
		if m.forum != nil {
			m.konular = m.forum.PostsByCategory(m.kategori)
			if m.konuIdx >= len(m.konular) && m.konuIdx > 0 {
				m.konuIdx = len(m.konular) - 1
			}
		}
	case "p":
		if len(m.konular) > 0 {
			k := m.konular[m.konuIdx]
			m = m.profilAc(fEkKonular, k.AuthorKey, k.AuthorName)
		}
	case "n":
		if m.konuAcEtkin() {
			m.ekran = fEkYeniKonu
			m.konuOdak = 0
			m.errMsg = ""
			m.okMsg = ""
			m.konuIcerik.Blur()
			return m, m.konuBaslik.Focus()
		}
	}
	return m, nil
}

func (m forumModel) forumTusYeniKonu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.konuBaslik.Blur()
		m.konuIcerik.Blur()
		m.ekran = fEkKonular
		return m, nil
	case "tab", "shift+tab":
		if m.konuOdak == 0 {
			m.konuOdak = 1
			m.konuBaslik.Blur()
			return m, m.konuIcerik.Focus()
		}
		m.konuOdak = 0
		m.konuIcerik.Blur()
		return m, m.konuBaslik.Focus()
	case "ctrl+k":
		if m.konuOdak == 1 {
			m.konuIcerik.InsertString("[code]\n\n[/code]")
			return m, nil
		}
	case "ctrl+s":
		if m.gonderi || m.forum == nil {
			return m, nil
		}
		baslik := strings.TrimSpace(m.konuBaslik.Value())
		icerik := strings.TrimSpace(m.konuIcerik.Value())
		switch {
		case baslik == "":
			m.errMsg = dil.T("Başlık boş olamaz")
			return m, forumBildirimTemizle()
		case icerik == "":
			m.errMsg = dil.T("İçerik boş olamaz")
			return m, forumBildirimTemizle()
		case !bbcode.Dengeli(icerik):
			m.errMsg = dil.T("Kapanmamış [code] etiketi var, kontrol edin")
			return m, forumBildirimTemizle()
		case len(icerik) > forum.MaxBodyBytes:
			m.errMsg = dil.F("Yanıt çok uzun (%d/%d bayt)", len(icerik), forum.MaxBodyBytes)
			return m, forumBildirimTemizle()
		}
		m.gonderi = true
		f, kat := m.forum, m.kategori
		return m, func() tea.Msg {
			p, err := f.CreatePost(m.ctx, kat, baslik, icerik)
			if err != nil {
				return forumHataMsg(err.Error())
			}
			return forumKonuAcildiMsg{konu: p}
		}
	}
	var cmd tea.Cmd
	if m.konuOdak == 0 {
		m.konuBaslik, cmd = m.konuBaslik.Update(msg)
	} else {
		m.konuIcerik, cmd = m.konuIcerik.Update(msg)
	}
	return m, cmd
}

func (m forumModel) forumTusKonu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.silOnay {
		switch msg.String() {
		case "y", "Y":
			f, postID := m.forum, m.aktifKonu.ID
			return m, func() tea.Msg {
				return forumSilMsg{err: f.DeleteOwnPost(m.ctx, postID)}
			}
		default:
			m.silOnay = false
		}
		return m, nil
	}

	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.ekran = fEkKonular
	case "x":
		if m.aktifKonu != nil && m.identity != nil {
			myKey := hex.EncodeToString(m.identity.PublicKey())
			if m.aktifKonu.AuthorKey == myKey {
				m.silOnay = true
				return m, nil
			}
		}
	case "r":
		if m.aktifKonu == nil {
			return m, nil
		}
		// Kutu boşaltılmaz: bu konuya yarım kalmış bir yanıt varsa geri gelir.
		m.taslakKonu = m.aktifKonu.ID
		m.yanitAlan.SetValue(m.taslaklar.al(m.taslakKonu))
		cmd := m.yanitAlan.Focus()
		m.ekran = fEkYanit
		return m, cmd
	case "p":
		if m.aktifKonu != nil {
			m = m.profilAc(fEkKonu, m.aktifKonu.AuthorKey, m.aktifKonu.AuthorName)
		}
	case "up", "k":
		m.konuVP.LineUp(1)
	case "down", "j":
		m.konuVP.LineDown(1)
	case "pgup":
		m.konuVP.HalfViewUp()
	case "pgdown":
		m.konuVP.HalfViewDown()
	case "g":
		m.konuVP.GotoTop()
	case "G":
		m.konuVP.GotoBottom()
	}
	return m, nil
}

func (m forumModel) forumTusYanit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.taslaklar.kaydet()
		return m, tea.Quit
	case "esc":
		m.taslaklar.kaydet()
		m.yanitAlan.Blur()
		m.ekran = fEkKonu
		return m, nil
	case "ctrl+s":
		if m.gonderi {
			return m, nil
		}
		// Denetimlerden biri geçmezse kutu odakta kalır: kullanıcı metni
		// hemen düzeltebilir.
		icerik := strings.TrimSpace(m.yanitAlan.Value())
		if icerik == "" {
			m.errMsg = dil.T("Yanıt boş olamaz")
			return m, forumBildirimTemizle()
		}
		if !bbcode.Dengeli(icerik) {
			m.errMsg = dil.T("Kapanmamış [code] etiketi var, kontrol edin")
			return m, forumBildirimTemizle()
		}
		if len(icerik) > forum.MaxBodyBytes {
			m.errMsg = dil.F("Yanıt çok uzun (%d/%d bayt)", len(icerik), forum.MaxBodyBytes)
			return m, forumBildirimTemizle()
		}
		m.taslaklar.kaydet()
		m.yanitAlan.Blur()
		m.gonderi = true
		f, konuID := m.forum, m.taslakKonu
		return m, func() tea.Msg {
			if _, err := f.CreateReply(m.ctx, konuID, icerik); err != nil {
				return forumHataMsg(err.Error())
			}
			return forumYanitGonderildiMsg{konuID: konuID}
		}
	case "ctrl+k":
		m.yanitAlan.InsertString("[code]\n\n[/code]")
		m.yanitAlan.CursorUp()
		m.taslagiGuncelle()
		return m, nil
	}
	var cmd tea.Cmd
	m.yanitAlan, cmd = m.yanitAlan.Update(msg)
	m.taslagiGuncelle()
	return m, cmd
}

// taslagiGuncelle, yanıt kutusundaki metni konunun taslağına yazar; diske
// en çok taslakKayitAraligi'nda bir işlenir.
func (m forumModel) taslagiGuncelle() {
	if m.gonderi {
		return
	}
	m.taslaklar.koy(m.taslakKonu, m.yanitAlan.Value())
	m.taslaklar.belkiKaydet()
}

func (m forumModel) forumTusProfil(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.banConfirming {
		return m.forumTusBanOnay(msg)
	}
	if m.unbanConfirming {
		return m.forumTusUnbanOnay(msg)
	}
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "q":
		m.ekran = m.profilOnceki
		if m.ekran == fEkKonu {
			m.forumKonuVPGuncelle() // konuVP'yi profil içeriğinden konu gövdesine geri döndür
		}
	case "b":
		if m.profilCanBan {
			m.banConfirming = true
			m.banDurationIdx = 0
			m.banReasonInput.SetValue("")
			m.errMsg = ""
			m.okMsg = ""
			return m, m.banReasonInput.Focus()
		}
	case "u":
		if m.profilCanBan && m.profilIsBanned {
			m.unbanConfirming = true
			m.errMsg = ""
			m.okMsg = ""
		}
	case "up", "k":
		m.konuVP.LineUp(1)
	case "down", "j":
		m.konuVP.LineDown(1)
	case "pgup":
		m.konuVP.HalfViewUp()
	case "pgdown":
		m.konuVP.HalfViewDown()
	case "g":
		m.konuVP.GotoTop()
	case "G":
		m.konuVP.GotoBottom()
	}
	return m, nil
}

// forumTusBanOnay, fEkProfil içinde "b" ile açılan süre+sebep onay
// alt-durumunu (banConfirming) işler.
func (m forumModel) forumTusBanOnay(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.banConfirming = false
		m.banReasonInput.Blur()
		return m, nil
	case "left", "up":
		if m.banDurationIdx > 0 {
			m.banDurationIdx--
		}
		return m, nil
	case "right", "down":
		if m.banDurationIdx < len(banDurationPresets)-1 {
			m.banDurationIdx++
		}
		return m, nil
	case "enter":
		return m.issueBan()
	}
	var cmd tea.Cmd
	m.banReasonInput, cmd = m.banReasonInput.Update(msg)
	return m, cmd
}

// issueBan sends the ban confirmed via forumTusBanOnay.
func (m forumModel) issueBan() (tea.Model, tea.Cmd) {
	errNotice, label := issueBanCommon(m.ctx, m.mod, m.modTopic, m.identity.PrivateKey(), m.profilKey, m.banIsFounder, m.banCert, m.banReasonInput.Value(), m.banDurationIdx)
	if errNotice != "" {
		m.errMsg = errNotice
		return m, forumBildirimTemizle()
	}
	m.banConfirming = false
	m.banReasonInput.Blur()
	m.profilIsBanned = true
	m.okMsg = dil.F("%s banlandı (%s)", forumKisalt(pluginui.Safe(m.profilAd), 30), label)
	return m, forumBildirimTemizle()
}

// forumTusUnbanOnay, fEkProfil içinde "u" ile açılan basit e/h onayını
// işler — süre/sebep gerekmediğinden banConfirming'den ayrı ve daha basit.
func (m forumModel) forumTusUnbanOnay(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "h", "n":
		m.unbanConfirming = false
		return m, nil
	case "e", "y", "enter":
		return m.issueUnban()
	}
	return m, nil
}

// issueUnban, forumTusUnbanOnay'da onaylanan ban kaldırmayı gönderir.
func (m forumModel) issueUnban() (tea.Model, tea.Cmd) {
	m.unbanConfirming = false
	if errNotice := issueUnbanCommon(m.ctx, m.mod, m.modTopic, m.identity.PrivateKey(), m.profilKey, m.banIsFounder, m.banCert); errNotice != "" {
		m.errMsg = errNotice
		return m, forumBildirimTemizle()
	}
	m.profilIsBanned = false
	m.okMsg = dil.F("%s adlı kullanıcının banı kaldırıldı", forumKisalt(pluginui.Safe(m.profilAd), 30))
	return m, forumBildirimTemizle()
}

// profilAc, konuVP'yi authorKey'e ait profil içeriğiyle doldurup fEkProfil
// ekranına geçer; esc önceki ekrana döner. Yerel kimliğin bu yazarı
// banlama yetkisi profil açılırken bir kez hesaplanır (resolveBanAuthority).
func (m forumModel) profilAc(onceki forumEkran, authorKey, authorName string) forumModel {
	m.profilOnceki = onceki
	m.profilKey = authorKey
	m.profilAd = authorName
	m.ekran = fEkProfil
	m.banConfirming = false
	m.unbanConfirming = false
	myKey := hex.EncodeToString(m.identity.PublicKey())
	m.profilCanBan, m.banIsFounder, m.banCert = resolveBanAuthority(m.mod, m.dataDir, myKey, authorKey)
	m.profilIsBanned = false
	if m.mod != nil {
		_, m.profilIsBanned = m.mod.AuthorBanInfo(authorKey)
	}
	m.konuVP.SetContent(profilMetni(m.konuVP.Width, m.profileStore, m.forum, nil, m.siteStore, m.mod, authorKey))
	m.konuVP.GotoTop()
	return m
}

// profilMetni, authorKey'e ait profil ekranının içeriğini oluşturur. Bio,
// Durum, Link ve Etiketler ağdan geldiğinden pluginui.Safe() ile
// sanitize edilmeden terminale yazılmaz. Paket seviyesinde paylaşılan bir
// fonksiyon: hem forum (fEkProfil) hem sohbet (app.go'daki
// screenChatProfile) aynısını çağırır, mantık iki yerde çatallanmaz.
func (m *forumModel) forumKonuVPGuncelle() {
	if m.aktifKonu == nil {
		return
	}
	// Görünüm alanı tam ekran genişliğindedir ama yazı okuma genişliğinde sarılır.
	vw := ui.Measure(m.konuVP.Width)
	if vw < 10 {
		vw = 60
	}
	var b strings.Builder

	b.WriteString(bbcode.Render(m.aktifKonu.Body, vw))
	b.WriteString("\n\n")

	if len(m.yanitlar) == 0 {
		b.WriteString(ui.Divider(vw) + "\n")
		b.WriteString(ui.S.Muted.Render(dil.T("Henüz yanıt yok — ")) + ui.S.Key.Render("r") + ui.S.Muted.Render(dil.T(" ile ilk yanıtı yaz.")) + "\n")
		m.konuVP.SetContent(b.String())
		return
	}

	// "── 2 yanıt ─────────" biçiminde, sayıyı taşıyan tek bir ayraç.
	etiket := dil.F(" %d yanıt ", len(m.yanitlar))
	b.WriteString(ui.S.Subtle.Render("──") + ui.S.Muted.Bold(true).Render(etiket) +
		ui.S.Subtle.Render(strings.Repeat("─", max(vw-2-lipgloss.Width(etiket), 0))) + "\n\n")
	for i, y := range m.yanitlar {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ui.AuthorColor(y.AuthorKey)).Render(pluginui.Safe(y.AuthorName)))
		b.WriteString(ui.S.Muted.Render("  ·  " + forumNeZaman(y.CreatedAt)))
		b.WriteString("\n")
		b.WriteString(bbcode.Render(y.Body, vw))
		b.WriteString("\n")
	}
	m.konuVP.SetContent(b.String())
}

func (m forumModel) View() string {
	switch m.ekran {
	case fEkKategoriler:
		return m.forumGorunumKategoriler()
	case fEkKonular:
		return m.forumGorunumKonular()
	case fEkKonu:
		return m.forumGorunumKonu()
	case fEkYanit:
		return m.forumGorunumYanit()
	case fEkProfil:
		return m.forumGorunumProfil()
	case fEkYeniKonu:
		return m.forumGorunumYeniKonu()
	}
	return ""
}

func (m forumModel) forumHeader(crumbs []string, sag string) string {
	if sag == "" {
		sag = ui.S.Name.Render(pluginui.Safe(forumKullaniciAdi(m.identity)))
	}
	return ui.Header(icGenislik(m.genislik), crumbs, sag)
}

func (m forumModel) forumBildirimSatiri() string {
	switch {
	case m.gonderi:
		return ui.Notice(ui.KindPending, dil.T("Gönderiliyor"))
	case m.errMsg != "":
		return ui.Notice(ui.KindError, m.errMsg)
	case m.okMsg != "":
		return ui.Notice(ui.KindSuccess, m.okMsg)
	}
	return ""
}

// katSutunEnFazla, kategori listesindeki ad sütununun en geniş hâlidir;
// dil/ceviriler/kategoriler.json'daki çeviriler buna sığar (bkz.
// dil.TestKategoriCevirileriSigar).
const katSutunEnFazla = 32

// katPad, kategori adını w sütuna tamamlar; daha uzunsa "…" ile kısaltır
// ki çubuklar hizalı kalsın.
func katPad(s string, w int) string {
	r := []rune(s)
	if len(r) > w {
		return string(r[:w-1]) + "…"
	}
	return s + strings.Repeat(" ", w-len(r))
}

func (m forumModel) forumGorunumKategoriler() string {
	w := icGenislik(m.genislik)
	var b strings.Builder
	b.WriteString(m.forumHeader([]string{dil.T("Forum"), dil.T("Kategoriler")}, "") + "\n\n")

	var sayilar map[string]int // kategori → konu sayısı, tek geçişte
	if m.forum != nil {
		sayilar = m.forum.CategoryCounts()
	}
	maks := 1
	for _, c := range sayilar {
		maks = max(maks, c)
	}

	// Ad sütunu etkin dildeki en uzun kategori adına göre ayarlanır (en az
	// 26, en çok 32); ad ile çubuk arasında en az bir boşluk kalır.
	nameW := 26
	for _, kat := range forum.Categories {
		nameW = max(nameW, lipgloss.Width(dil.T(kat))+1)
	}
	nameW = min(nameW, katSutunEnFazla)
	const barW = 10

	gorubilirKat := m.gorubilirKatSayisi()
	katBaslangic := m.katScrollOff
	if m.katIdx < katBaslangic {
		katBaslangic = m.katIdx
	}
	if m.katIdx >= katBaslangic+gorubilirKat {
		katBaslangic = m.katIdx - gorubilirKat + 1
	}
	if katBaslangic < 0 {
		katBaslangic = 0
	}
	katBitis := katBaslangic + gorubilirKat
	if katBitis > len(forum.Categories) {
		katBitis = len(forum.Categories)
	}

	if katBaslangic > 0 {
		b.WriteString(ui.S.Muted.Render(dil.F("  ↑ %d kategori daha", katBaslangic)) + "\n")
	}

	for i := katBaslangic; i < katBitis; i++ {
		kat := forum.Categories[i]
		sayi := sayilar[kat]
		dolu := sayi * barW / maks
		if dolu == 0 && sayi > 0 {
			dolu = 1
		}
		// Konusu olan kategoriler birincil, boş olanlar soluk renkte: liste
		// göz ucuyla tarandığında "nerede hareket var" hemen görünür.
		ad := ui.T(katPad(dil.T(kat), nameW))
		if sayi == 0 {
			ad = ui.C(katPad(dil.T(kat), nameW), colorMuted)
		}
		b.WriteString(ui.Row(w, i == m.katIdx,
			ad,
			ui.C(strings.Repeat("━", dolu), colorAccent),
			ui.C(strings.Repeat("─", barW-dolu), ui.P.Subtle),
			ui.M(dil.F("   %d konu", sayi))) + "\n")
	}

	if katBitis < len(forum.Categories) {
		b.WriteString(ui.S.Muted.Render(dil.F("  ↓ %d kategori daha", len(forum.Categories)-katBitis)) + "\n")
	}

	return ui.Page(m.genislik, m.yukseklik, b.String(),
		m.forumAltBilgi(w, ui.H("↑↓", dil.T("gezin")), ui.H("enter", dil.T("aç")), ui.H("esc", dil.T("ana menü"))))
}

// forumAltBilgi, forum ekranlarının en alta yaslı alt bilgisidir: ayraç,
// varsa bildirim ve kısayol satırı.
func (m forumModel) forumAltBilgi(w int, hints ...ui.Hint) string {
	f := ui.Divider(w) + "\n"
	if bd := m.forumBildirimSatiri(); bd != "" {
		f += bd + "\n"
	}
	return f + ui.KeyHints(w, hints...)
}

func (m forumModel) forumGorunumKonular() string {
	w := icGenislik(m.genislik)
	var b strings.Builder

	sag := ""
	if len(m.konular) > 0 {
		sag = ui.S.Muted.Render(dil.F("%d konu", len(m.konular)))
	}
	b.WriteString(m.forumHeader([]string{dil.T("Forum"), dil.T(m.kategori)}, sag) + "\n\n")

	if len(m.konular) == 0 {
		b.WriteString(ui.S.Muted.Render(dil.T("Bu kategoride henüz konu yok.")))
		if m.konuAcEtkin() {
			b.WriteString(ui.S.Muted.Render(dil.T(" İlk konuyu açmak için ")) + ui.S.Key.Render("n") + ui.S.Muted.Render("."))
		}
		b.WriteString("\n\n")
	} else {
		gorubilirKonu := m.gorubilirKonuSayisi()
		konuBaslangic := m.konuScrollOff
		if m.konuIdx < konuBaslangic {
			konuBaslangic = m.konuIdx
		}
		if m.konuIdx >= konuBaslangic+gorubilirKonu {
			konuBaslangic = m.konuIdx - gorubilirKonu + 1
		}
		if konuBaslangic < 0 {
			konuBaslangic = 0
		}
		konuBitis := konuBaslangic + gorubilirKonu
		if konuBitis > len(m.konular) {
			konuBitis = len(m.konular)
		}

		if konuBaslangic > 0 {
			b.WriteString(ui.S.Muted.Render(dil.F("  ↑ %d konu daha", konuBaslangic)) + "\n\n")
		}

		for i := konuBaslangic; i < konuBitis; i++ {
			k := m.konular[i]
			secili := i == m.konuIdx
			yanit := 0
			if m.forum != nil {
				yanit = m.forum.ReplyCount(k.ID)
			}
			yanitStr := dil.T("yanıt yok")
			if yanit > 0 {
				yanitStr = dil.F("%d yanıt", yanit)
			}
			b.WriteString(ui.Row(w, secili, ui.Seg{Text: pluginui.Safe(k.Title), Bold: true}) + "\n")
			b.WriteString(ui.Row(w, secili,
				ui.Seg{Text: pluginui.Safe(k.AuthorName), Color: ui.AuthorColor(k.AuthorKey), Dim: true},
				ui.M("  ·  "+forumNeZaman(k.CreatedAt)+"  ·  "+yanitStr)) + "\n")
			b.WriteString("\n")
		}

		if konuBitis < len(m.konular) {
			b.WriteString(ui.S.Muted.Render(dil.F("  ↓ %d konu daha", len(m.konular)-konuBitis)) + "\n")
		}
	}

	hints := []ui.Hint{ui.H("↑↓", dil.T("gezin")), ui.H("enter", dil.T("aç"))}
	if m.konuAcEtkin() {
		hints = append(hints, ui.H("n", dil.T("yeni konu")))
	}
	hints = append(hints, ui.H("p", dil.T("yazarın profili")), ui.H("r", dil.T("yenile")), ui.H("esc", dil.T("kategoriler")))
	return ui.Page(m.genislik, m.yukseklik, b.String(), m.forumAltBilgi(w, hints...))
}

func (m forumModel) forumGorunumKonu() string {
	if m.aktifKonu == nil {
		return ui.Frame(m.genislik, m.yukseklik, "")
	}
	w := icGenislik(m.genislik)
	k := m.aktifKonu

	var b strings.Builder
	b.WriteString(m.forumHeader([]string{dil.T("Forum"), dil.T(k.Category), dil.T("Konu")}, "") + "\n\n")
	b.WriteString(ui.S.Heading.Render(ui.Truncate(pluginui.Safe(k.Title), w)) + "\n")
	meta := lipgloss.NewStyle().Bold(true).Foreground(ui.AuthorColor(k.AuthorKey)).Render(pluginui.Safe(k.AuthorName)) +
		ui.S.Muted.Render("  ·  "+forumNeZaman(k.CreatedAt))
	if !k.ExpiresAt.IsZero() {
		meta += ui.S.Subtle.Render("  ·  ") + konuOmruEtiketi(k.ExpiresAt)
	}
	b.WriteString(meta + "\n\n")

	b.WriteString(m.konuVP.View())
	b.WriteString("\n")
	if !m.konuVP.AtBottom() {
		b.WriteString(ui.S.Muted.Render(dil.T("  ↓ devamı var")) + "\n")
	}

	if m.silOnay {
		f := ui.Divider(w) + "\n" + ui.Notice(ui.KindWarning, dil.T("Bu konu herkes için kalıcı olarak silinsin mi?")) + "\n" +
			ui.KeyHints(w, ui.H("y", dil.T("sil")), ui.H(dil.T("başka bir tuş"), dil.T("vazgeç")))
		return ui.Page(m.genislik, m.yukseklik, b.String(), f)
	}
	yanitla := ui.H("r", dil.T("yanıtla"))
	if m.taslaklar.al(k.ID) != "" {
		yanitla = ui.H("r", dil.T("taslağa devam et"))
	}
	hints := []ui.Hint{ui.H("↑↓", dil.T("kaydır")), yanitla, ui.H("p", dil.T("yazarın profili"))}
	if m.identity != nil && k.AuthorKey == hex.EncodeToString(m.identity.PublicKey()) {
		hints = append(hints, ui.H("x", dil.T("sil")))
	}
	hints = append(hints, ui.H("esc", dil.T("konular")))
	return ui.Page(m.genislik, m.yukseklik, b.String(), m.forumAltBilgi(w, hints...))
}

// konuOmruEtiketi, bir konunun otomatik silinmesine (oluşturulduktan 5 gün
// sonra) kalan süreyi gösterir — son 24 saatte uyarı renginde. Emoji
// (ör. ⏱) BİLEREK kullanılmaz: genişliği terminale göre değişen bir
// karakter çerçevenin sağ kenarını kaydırırdı.
func konuOmruEtiketi(t time.Time) string {
	kalan := time.Until(t)
	switch {
	case kalan <= 0:
		return ui.S.Error.Render(dil.T("süresi doldu"))
	case kalan < time.Hour:
		return ui.S.Warning.Render(dil.T("1 saatten az kaldı"))
	case kalan < 24*time.Hour:
		return ui.S.Warning.Render(dil.F("%d sa sonra silinecek", int(kalan.Hours())))
	default:
		return ui.S.Muted.Render(dil.F("%d gün %d sa sonra silinecek", int(kalan.Hours()/24), int(kalan.Hours())%24))
	}
}

func (m forumModel) forumGorunumYanit() string {
	w := icGenislik(m.genislik)
	crumbs := []string{dil.T("Forum"), dil.T("Yanıtla")}
	if m.aktifKonu != nil {
		crumbs = []string{dil.T("Forum"), dil.T(m.aktifKonu.Category), dil.T("Yanıtla")}
	}

	var b strings.Builder
	b.WriteString(m.forumHeader(crumbs, "") + "\n\n")
	if m.aktifKonu != nil {
		b.WriteString(ui.S.Muted.Render(dil.T("Konu  ")) + ui.S.Bold.Render(ui.Truncate(pluginui.Safe(m.aktifKonu.Title), w-6)) + "\n\n")
	}

	icerikLen := len([]rune(m.yanitAlan.Value()))
	b.WriteString(ui.S.Title.Render(dil.T("Yanıtın")) + "   " + forumCharBar(icerikLen, fMaxYanit) + "\n")
	b.WriteString(m.yanitAlan.View())
	b.WriteString("\n")
	b.WriteString(ui.S.Muted.Render(dil.T("Kod bloğu için ")) + ui.S.Key.Render("ctrl+k") + ui.S.Muted.Render(dil.T("  ·  ör. [code=python] … [/code]")) + "\n")

	return ui.Page(m.genislik, m.yukseklik, b.String(),
		m.forumAltBilgi(w, ui.H("ctrl+s", dil.T("gönder")), ui.H("ctrl+k", dil.T("kod bloğu")), ui.H("esc", dil.T("taslağı sakla"))))
}

func (m forumModel) forumGorunumProfil() string {
	w := icGenislik(m.genislik)
	var b strings.Builder
	b.WriteString(m.forumHeader([]string{dil.T("Forum"), dil.T("Profil"), pluginui.Safe(m.profilAd)}, "") + "\n\n")

	b.WriteString(m.konuVP.View())
	b.WriteString("\n")
	if !m.konuVP.AtBottom() {
		b.WriteString(ui.S.Muted.Render(dil.T("  ↓ daha fazla")) + "\n")
	}

	if m.banConfirming {
		b.WriteString(banOnayGorunumu(m.profilAd, m.banDurationIdx, m.banReasonInput))
	}
	if m.unbanConfirming {
		b.WriteString(unbanOnayGorunumu(m.profilAd))
	}

	return ui.Page(m.genislik, m.yukseklik, b.String(),
		m.forumAltBilgi(w, profilKisayollari(m.banConfirming, m.unbanConfirming, m.profilCanBan, m.profilIsBanned, dil.T("geri"))...))
}

func (m forumModel) forumGorunumYeniKonu() string {
	w := icGenislik(m.genislik)
	var b strings.Builder
	b.WriteString(m.forumHeader([]string{dil.T("Forum"), dil.T(m.kategori), dil.T("yeni konu")}, "") + "\n\n")
	b.WriteString(ui.S.Title.Render(dil.T("Başlık")) + "   " + forumCharBar(len([]rune(m.konuBaslik.Value())), fMaxBaslik) + "\n")
	b.WriteString(m.konuBaslik.View() + "\n\n")
	b.WriteString(ui.S.Title.Render(dil.T("İçerik")) + "   " + forumCharBar(len(m.konuIcerik.Value()), forum.MaxBodyBytes) + "\n")
	b.WriteString(m.konuIcerik.View() + "\n")
	b.WriteString(ui.S.Muted.Render(dil.T("Kod bloğu için ")) + ui.S.Key.Render("ctrl+k") + ui.S.Muted.Render(dil.T("  ·  ör. [code=python] … [/code]")) + "\n")
	return ui.Page(m.genislik, m.yukseklik, b.String(),
		m.forumAltBilgi(w, ui.H("tab", dil.T("alan değiştir")), ui.H("ctrl+s", dil.T("gönder")), ui.H("ctrl+k", dil.T("kod bloğu")), ui.H("esc", dil.T("vazgeç"))))
}

func forumKullaniciAdi(id *stdcrypto.Identity) string {
	if id == nil {
		return dil.T("anonim")
	}
	if n := id.Name(); n != "" {
		return n
	}
	return dil.T("anonim")
}

func forumCharBar(suanki, maks int) string {
	pct := float64(suanki) / float64(maks)
	renk := colorOK
	if pct > 0.75 {
		renk = colorWarning
	}
	if pct > 0.92 {
		renk = colorError
	}
	return ui.Bar(suanki, maks, 16, renk) + " " + ui.S.Muted.Render(fmt.Sprintf("%d/%d", suanki, maks))
}
