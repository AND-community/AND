package tui

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/githubverify"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/profile"
	"github.com/lucian95511/and/internal/site"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/webgiris"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/ui"
)

type appScreen int

const (
	screenMenu appScreen = iota
	screenForum
	screenSettings
	screenIzin     // eklenti izin onayı (bkz. izin.go)
	screenHakkinda // sürüm, yasal bildirim ve lisanslar (bkz. hakkinda.go)
	screenKurallar // açılışta kurallar ve gizlilik onayı (bkz. hakkinda.go)
	screenWebGiris // bir sitenin AND ile giriş isteğinin onayı (bkz. webgiris.go)
)

// UpdateReadyMsg, yeni sürümün indirildiğini bildirir; Eklentiler, aynı
// sürümle güncellenen eklenti sayısıdır.
type UpdateReadyMsg struct {
	Version    string
	Eklentiler int
}

type peerTickMsg time.Time

func peerTick() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg { return peerTickMsg(t) })
}

// profileField identifies which field of the local identity's profile (if
// any) Settings' Bilgi tab is currently editing.
type profileField int

const (
	profileFieldNone profileField = iota
	profileFieldBio
	profileFieldStatus
	profileFieldLink
	profileFieldTags
)

// roleBadgeText renders authorKey's role label via ps, styled with
// colorBadge when the role is elevated (Moderatör/Kurucu) so every screen
// that shows a role (Settings' own-profile view, forum's viewed-profile
// screen — see forum.go's profileSummaryText) looks consistent, and the
// theme's Badge color (see styles.go/ThemeConfig.Badge) actually renders
// somewhere.
func roleBadgeText(ps *profile.Store, authorKey string) string {
	if ps == nil {
		return dil.T(profile.RoleMember.Label())
	}
	role := ps.RoleOf(authorKey)
	label := dil.T(role.Label())
	if role == profile.RoleMember {
		return label
	}
	return lipgloss.NewStyle().Bold(true).Foreground(colorBadge).Render(label)
}

type appModel struct {
	ctx      context.Context
	identity *stdcrypto.Identity
	node     *network.Node

	plugins []pluginmgr.Plugin
	apiAddr string

	forumStore   *forum.Forum
	profileStore *profile.Store
	siteStore    *site.Store
	dataDir      string
	forumModel   tea.Model

	screen appScreen

	// mod/modTopic: moderasyon (peer ban) sistemine erişim, nil olabilir
	// (moderasyon topic'i açılamamışsa) — ban aksiyonu bu durumda gizlenir.
	mod      *moderation.Moderator
	modTopic *network.Topic

	menuItems   []string
	menuGroups  []string // menuItems ile paralel — her öğenin ağaç görünümünde ait olduğu dal ("Topluluk"/"Eklentiler"/"Sistem")
	menuIndex   int
	pluginByIdx []*pluginmgr.Plugin

	settingsIdx  int
	settingsTab  int // 0=Bilgi 1=Eklentiler 2=Temalar 3=Dil 4=Ağ 5=Web siteleriyle giriş 6=Hesap
	dilIdx       int // Dil sekmesinde seçili dil (dil.Diller içinde)
	settingsVP   viewport.Model
	showMnemonic bool
	// settingsNotice, Eklentiler/Temalar sekmelerinin geri bildirimi (ör.
	// "Orman teması uygulandı") — Bilgi sekmesinin profileNotice'ından ayrı.
	settingsNotice string

	// izinIstegi, onay ekranında (screenIzin) bekleyen eklenti başlatmasıdır.
	izinIstegi *izinIstegi

	// AND ile Giriş (bkz. webgiris.go): ekrandaki onay, sıradakiler, onaydan
	// önceki ekran, ana menüdeki son sonuç (wgBildirim) ve Ayarlar sekmesinin
	// geri bildirimi (wgNot), Kodla giriş formu ve unutma onayı.
	wgOnay       *wgOnayDurumu
	wgKuyruk     []webgiris.Onay
	wgOnceki     appScreen
	wgBildirim   string
	wgHata       bool
	wgNot        string
	wgNotHata    bool
	wgKodFormu   bool
	wgKodOdak    int // 0: adres, 1: kod
	wgAdres      textinput.Model
	wgKod        textinput.Model
	wgUnutulecek string

	// Ayarlar › Hesap (bkz. hesap_sekmesi.go): şifre değiştirme formu,
	// sekmenin geri bildirimi ve listeden kaldırılması onay bekleyen cihaz.
	hsSifreFormu   bool
	hsOdak         int
	hsGirdiler     []textinput.Model // mevcut, yeni, yeni (tekrar)
	hsNot          string
	hsNotHata      bool
	hsKaldirilacak string

	// hakkindaTab/hakkindaVP: "AND hakkında" ekranının seçili sekmesi ve
	// kaydırılan içeriği; kurallarVP açılıştaki onay ekranınınkidir.
	hakkindaTab  int
	hakkindaVP   viewport.Model
	kurallarVP   viewport.Model
	kurallarHata string
	// kurallarSonaKaydir, metnin sonu görülmeden kabul denendiğini işaretler
	// (uyarı, sona gelinince kalkar).
	kurallarSonaKaydir bool

	// settingsDiskStatsAt/DBSize/Bans cache syncSettingsVP's disk-derived
	// "Depolama" fields (os.Stat/os.ReadDir) — see settingsDiskStats. Without
	// this, every keystroke in Settings (and the 5s peerTickMsg while it's
	// open) would hit the filesystem synchronously inside Update(), which on
	// a slow/portable/USB data dir stalls all TUI input.
	settingsDiskStatsAt  time.Time
	settingsDBSizeStr    string
	settingsBansCountStr string

	profileEdit      profileField
	bioInput         textinput.Model
	statusInput      textinput.Model
	linkInput        textinput.Model
	tagSelected      map[string]bool
	tagIdx           int
	profileNotice    string
	profileNoticeErr bool

	// GitHub hesap doğrulama (OAuth Device Flow) durumu — bkz.
	// startGitHubLink/handleGitHubLinkKey ve msgs.go'daki
	// githubDeviceCodeMsg/githubLinkedMsg. githubCtx/githubCancel, kullanıcı
	// esc ile akışı iptal ettiğinde ya da uygulama kapandığında (m.ctx'in
	// çocuğu olduğundan) arka plandaki yoklama goroutine'inin sızmadan
	// durmasını sağlar.
	githubLinking         bool
	githubUserCode        string
	githubVerificationURI string
	githubCtx             context.Context
	githubCancel          context.CancelFunc
	githubLastAttempt     time.Time

	width, height int
	quitting      bool
	updateNotice  string
}

type themeChangedMsg struct{ theme ThemeConfig }

func Run(ctx context.Context, id *stdcrypto.Identity, node *network.Node,
	plugins []pluginmgr.Plugin, apiAddr string,
	forumStore *forum.Forum, profileStore *profile.Store, siteStore *site.Store, dataDir string,
	mod *moderation.Moderator, modTopic *network.Topic,
	updateCh <-chan UpdateReadyMsg, themeCh <-chan pluginapi.ThemeReq) error {

	loadAndApplyTheme(dataDir)
	ui.FrameTag = updater.Version

	m := newAppModel(ctx, id, node, plugins, apiAddr, forumStore, profileStore, siteStore, dataDir, mod, modTopic).kurallarOnayiIste()
	p := tea.NewProgram(m, tea.WithContext(ctx), tea.WithAltScreen())

	if updateCh != nil {
		go func() {
			for {
				select {
				case msg, ok := <-updateCh:
					if !ok {
						return
					}
					p.Send(msg)
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	if themeCh != nil {
		go func() {
			for {
				select {
				case req, ok := <-themeCh:
					if !ok {
						return
					}
					t := ThemeConfig{
						ThemeName: req.ThemeName,
						Accent:    req.Accent,
						SelBG:     req.SelBG,
						SelFG:     req.SelFG,
						Muted:     req.Muted,
						Name:      req.Name,
						Badge:     req.Badge,
					}
					// applyThemeColors, paylaşılan paket-seviyeli stil
					// değişkenlerini mutasyona uğratır (styles.go) — bu
					// goroutine'den değil, Bubble Tea'nin tek goroutine'li
					// Update() döngüsünden çağrılmalı (aşağıdaki
					// themeChangedMsg işleyicisi), aksi halde View()'un
					// aynı anda okumasıyla veri yarışı oluşur.
					SaveTheme(dataDir, t)
					p.Send(themeChangedMsg{theme: t})
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	son, err := p.Run()
	cikistaTaslaklariKaydet(son)
	if err != nil {
		return fmt.Errorf("tui: run app program: %w", err)
	}
	return nil
}

func newAppModel(ctx context.Context, id *stdcrypto.Identity, node *network.Node,
	plugins []pluginmgr.Plugin, apiAddr string,
	forumStore *forum.Forum, profileStore *profile.Store, siteStore *site.Store, dataDir string,
	mod *moderation.Moderator, modTopic *network.Topic) appModel {

	bioIn := textinput.New()
	bioIn.Placeholder = dil.T("kendinden kısaca bahset…")
	bioIn.CharLimit = profile.MaxBioBytes

	statusIn := textinput.New()
	statusIn.Placeholder = dil.T("şu an ne yapıyorsun?…")
	statusIn.CharLimit = profile.MaxStatusBytes

	linkIn := textinput.New()
	linkIn.Placeholder = dil.T("github.com/kullanici-adi")
	linkIn.CharLimit = profile.MaxLinkBytes

	for _, in := range []*textinput.Model{&bioIn, &statusIn, &linkIn} {
		styleInput(in)
	}

	// Ana menü, ağaç görünümünde dallara ayrılır: Topluluk (Forum),
	// eklentilerin kategorilerine göre birer dal (İletişim, İçerik, Yönetim…;
	// bkz. pluginapi.EklentiKategorileri) ve Sistem (Ayarlar/Çıkış).
	items := []string{dil.K("Forum")}
	byIdx := []*pluginmgr.Plugin{nil}
	groups := []string{dil.K("Topluluk")}
	var menudekiler []int
	for i := range plugins {
		if plugins[i].Label() == "" || plugins[i].Manifest.Category == pluginapi.KategoriTema {
			continue
		}
		menudekiler = append(menudekiler, i)
	}
	sira := func(i int) int {
		_, s := pluginapi.EklentiKategorisiBul(plugins[i].Manifest.Category)
		return s
	}
	sort.SliceStable(menudekiler, func(a, b int) bool { return sira(menudekiler[a]) < sira(menudekiler[b]) })
	for _, i := range menudekiler {
		items = append(items, plugins[i].Label())
		byIdx = append(byIdx, &plugins[i])
		k, _ := pluginapi.EklentiKategorisiBul(plugins[i].Manifest.Category)
		groups = append(groups, k.Baslik)
	}
	// "AND hakkında", AGPL-3.0'ın istediği yasal bildirimleri (telif, garanti
	// olmadığı, lisansın nasıl görüleceği) menüde belirgin bir öğe yapar.
	items = append(items, dil.K("Ayarlar"), dil.K("AND hakkında"), dil.K("Çıkış"))
	byIdx = append(byIdx, nil, nil, nil)
	groups = append(groups, dil.K("Sistem"), dil.K("Sistem"), dil.K("Sistem"))

	return appModel{
		ctx:          ctx,
		identity:     id,
		node:         node,
		plugins:      plugins,
		apiAddr:      apiAddr,
		forumStore:   forumStore,
		profileStore: profileStore,
		siteStore:    siteStore,
		dataDir:      dataDir,
		mod:          mod,
		modTopic:     modTopic,
		screen:       screenMenu,
		menuItems:    items,
		menuGroups:   groups,
		pluginByIdx:  byIdx,
		bioInput:     bioIn,
		statusInput:  statusIn,
		linkInput:    linkIn,
		tagSelected:  make(map[string]bool),
		wgAdres:      yeniWgGirdisi("ornek.com", 253),
		wgKod:        yeniWgGirdisi("K7Q4-M2XD", 12),
	}
}

func (m appModel) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		peerTick(),
		webGirisDinleyici(),
	)
}

func (m appModel) peerCount() int {
	if m.node == nil {
		return 0
	}
	return len(m.node.Host.Network().Peers())
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case peerTickMsg:
		if m.screen == screenSettings {
			m.syncSettingsVP()
		}
		return m, peerTick()

	case webGirisOlayMsg:
		return m.webGirisOlayi(msg.o)

	case wgBildirimTemizleMsg:
		if m.wgBildirim == msg.metin {
			m.wgBildirim = ""
		}
		return m, nil

	case UpdateReadyMsg:
		m.updateNotice = dil.F("%s indirildi — çıkışta otomatik yenilenir", msg.Version)
		if msg.Eklentiler > 0 {
			m.updateNotice = dil.F("%s ve %d eklenti indirildi — çıkışta otomatik yenilenir", msg.Version, msg.Eklentiler)
		}
		return m, nil

	case themeChangedMsg:
		// Paylaşılan stil değişkenlerine tek dokunan yer burası olmalı —
		// bkz. Run()'daki themeCh goroutine'i.
		applyThemeColors(msg.theme)
		m.restyleInputs()
		switch m.screen {
		case screenSettings:
			m.syncSettingsVP()
		case screenHakkinda:
			m.hakkindaVP.SetContent(m.hakkindaIcerik(m.hakkindaVP.Width))
		case screenKurallar:
			m.syncKurallarVP()
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		vw := icGenislik(msg.Width)
		// Çerçeve (4) + başlık (2) + sekmeler (2) + "daha fazla" (1) + ayraç
		// ve iki satıra kadar kısayol (3).
		svh := msg.Height - 12
		if svh < 4 {
			svh = 4
		}
		m.settingsVP.Width = vw
		m.settingsVP.Height = svh
		// "AND hakkında" Ayarlar'la aynı düzendedir; onay ekranında sekme
		// satırı yoktur ama hata bildirimi için bir satır ayrılır.
		m.hakkindaVP.Width, m.hakkindaVP.Height = vw, svh
		m.kurallarVP.Width, m.kurallarVP.Height = vw, max(msg.Height-11, 4)
		switch m.screen {
		case screenHakkinda:
			m.hakkindaVP.SetContent(m.hakkindaIcerik(vw))
		case screenKurallar:
			m.syncKurallarVP()
		}
		if m.screen == screenForum && m.forumModel != nil {
			var cmd tea.Cmd
			m.forumModel, cmd = m.forumModel.Update(msg)
			return m, cmd
		}
		return m, nil

	case backMsg:
		m.screen = screenMenu
		m.forumModel = nil
		return m, nil

	case openExternalPluginMsg:
		return m.launchPlugin(msg.name, msg.env)

	case pluginExitMsg:
		return m, nil

	case profileSavedMsg:
		if msg.err != nil {
			m.profileNotice = dil.T("Kaydedilemedi: ") + msg.err.Error()
			m.profileNoticeErr = true
		} else {
			m.profileNotice = dil.T("Profil kaydedildi")
			m.profileNoticeErr = false
		}
		m.syncSettingsVP()
		return m, nil

	case githubDeviceCodeMsg:
		if errors.Is(msg.err, context.Canceled) {
			// Kullanıcı kod dönmeden önce esc ile zaten iptal etti ve
			// "iptal edildi" bildirimini gördü — RequestDeviceCode'un geç
			// gelen bu sonucu o bildirimin üzerine yazmamalı (bkz.
			// githubLinkedMsg'deki aynı korumaya paralel).
			return m, nil
		}
		if msg.err != nil {
			m.githubLinking = false
			if m.githubCancel != nil {
				m.githubCancel()
			}
			m.githubCancel = nil
			m.githubCtx = nil
			m.profileNotice = dil.T("GitHub bağlantısı başlatılamadı: ") + msg.err.Error()
			m.profileNoticeErr = true
			m.syncSettingsVP()
			return m, nil
		}
		m.githubUserCode = msg.dc.UserCode
		m.githubVerificationURI = msg.dc.VerificationURI
		m.profileNotice = ""
		m.syncSettingsVP()
		ctx, ps, myKey, dc := m.githubCtx, m.profileStore, hex.EncodeToString(m.identity.PublicKey()), msg.dc
		return m, func() tea.Msg {
			token, err := githubverify.PollForToken(ctx, dc)
			if err != nil {
				return githubLinkedMsg{err: err}
			}
			username, err := githubverify.FetchUsername(ctx, token)
			if err != nil {
				return githubLinkedMsg{err: err}
			}
			// PublishOwn tam değiştirme yapar (kısmi güncelleme yok) —
			// diğer alanları mevcut depolanmış profilden taşımazsak GitHub
			// bağlama işlemi bio/durum/link/etiketleri sessizce silerdi.
			u := profile.OwnUpdate{GitHubUser: username}
			if p := ps.Get(myKey); p != nil {
				u.Bio, u.Status, u.Link, u.Tags = p.Bio, p.Status, p.Link, p.Tags
			}
			if err := ps.PublishOwn(ctx, u); err != nil {
				return githubLinkedMsg{err: err}
			}
			return githubLinkedMsg{username: username}
		}

	case githubLinkedMsg:
		if errors.Is(msg.err, context.Canceled) {
			// Kullanıcı esc ile zaten iptal etti ve "iptal edildi" bildirimini
			// gördü — arka planda iptalden önce başlamış bu isteğin geç gelen
			// sonucu o bildirimin üzerine yazmamalı.
			return m, nil
		}
		m.githubLinking = false
		m.githubUserCode = ""
		m.githubVerificationURI = ""
		// context.WithCancel'ın sözleşmesi, işlem kendiliğinden bittiğinde
		// bile cancel'ın çağrılmasını gerektirir — aksi halde küçük bir
		// cancelCtx düğümü m.ctx'in children kümesinde oturum sonuna kadar
		// serbest bırakılmadan kalır.
		if m.githubCancel != nil {
			m.githubCancel()
		}
		m.githubCancel = nil
		m.githubCtx = nil
		if msg.err != nil {
			m.profileNotice = dil.T("GitHub bağlanamadı: ") + msg.err.Error()
			m.profileNoticeErr = true
		} else {
			m.profileNotice = dil.T("GitHub bağlandı: @") + msg.username
			m.profileNoticeErr = false
		}
		m.syncSettingsVP()
		return m, nil

	case tea.KeyMsg:
		if m.screen == screenForum && m.forumModel != nil {
			var cmd tea.Cmd
			m.forumModel, cmd = m.forumModel.Update(msg)
			return m, cmd
		}
		return m.handleKey(msg)
	}
	if m.screen == screenForum && m.forumModel != nil {
		var cmd tea.Cmd
		m.forumModel, cmd = m.forumModel.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m appModel) launchPlugin(name string, extraEnv []string) (tea.Model, tea.Cmd) {
	return m.eklentiAc(m.eklentiIndeksi(name), extraEnv)
}

func (m appModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenIzin:
		return m.handleIzinKey(msg)
	case screenWebGiris:
		return m.handleWebGirisKey(msg)
	case screenMenu:
		return m.handleMenuKey(msg)
	case screenSettings:
		return m.handleSettingsKey(msg)
	case screenHakkinda:
		return m.handleHakkindaKey(msg)
	case screenKurallar:
		return m.handleKurallarKey(msg)
	}
	return m, nil
}

func (m appModel) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		m.quitting = true
		return m, tea.Quit
	case "up", "k":
		if m.menuIndex > 0 {
			m.menuIndex--
		}
	case "down", "j":
		if m.menuIndex < len(m.menuItems)-1 {
			m.menuIndex++
		}
	case " ":
		if pl := m.pluginByIdx[m.menuIndex]; pl != nil {
			pl.Enabled = !pl.Enabled
			pluginmgr.SaveState(m.plugins, m.dataDir) //nolint:errcheck
		}
	case "enter":
		label := m.menuItems[m.menuIndex]
		pl := m.pluginByIdx[m.menuIndex]
		switch {
		case label == "Çıkış":
			m.quitting = true
			return m, tea.Quit
		case label == "Forum":
			fm := newForumModel(m.ctx, m.forumStore, m.identity, m.profileStore, m.siteStore, m.dataDir, m.mod, m.modTopic)
			initCmd := fm.Init()
			sized, sizeCmd := fm.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
			m.forumModel = sized
			m.screen = screenForum
			return m, tea.Batch(initCmd, sizeCmd)
		case label == "Ayarlar":
			m.screen = screenSettings
			m.settingsIdx = 0
			m.syncSettingsVP()
		case label == "AND hakkında":
			m.screen = screenHakkinda
			m.hakkindaTab = hakkindaSekmeGenel
			m.hakkindaSekmesiAc()
		case pl != nil:
			return m.eklentiAc(m.eklentiIndeksi(pl.Name()), nil)
		}
	}
	return m, nil
}

// restyleInputs, metin kutularını etkin temaya göre yeniden biçimlendirir —
// tema çalışma anında değiştiğinde (bkz. themeChangedMsg, Temalar sekmesi)
// kutuların istem/yer tutucu renkleri eski temada kalmasın diye.
func (m *appModel) restyleInputs() {
	for _, in := range []*textinput.Model{&m.bioInput, &m.statusInput, &m.linkInput, &m.wgAdres, &m.wgKod} {
		styleInput(in)
	}
}

func (m appModel) View() string {
	if m.quitting {
		return ""
	}
	switch m.screen {
	case screenForum:
		if m.forumModel != nil {
			return m.forumModel.View()
		}
		return m.viewMenu()
	case screenSettings:
		return m.viewSettings()
	case screenIzin:
		return m.viewIzin()
	case screenWebGiris:
		return m.viewWebGiris()
	case screenHakkinda:
		return m.viewHakkinda()
	case screenKurallar:
		return m.viewKurallar()
	default:
		return m.viewMenu()
	}
}

// profilKisayollari, profil ekranının kısayol satırıdır — onay
// alt-durumlarında yalnızca o durumun tuşları gösterilir.
func profilKisayollari(banOnay, unbanOnay, banlayabilir, banli bool, geri string) []ui.Hint {
	switch {
	case banOnay:
		return []ui.Hint{ui.H("←→", dil.T("süre seç")), ui.H("enter", dil.T("banla")), ui.H("esc", dil.T("vazgeç"))}
	case unbanOnay:
		return []ui.Hint{ui.H("e", dil.T("banı kaldır")), ui.H("esc", dil.T("vazgeç"))}
	}
	hints := []ui.Hint{ui.H("↑↓", dil.T("kaydır"))}
	if banlayabilir {
		hints = append(hints, ui.H("b", dil.T("banla")))
		if banli {
			hints = append(hints, ui.H("u", dil.T("banı kaldır")))
		}
	}
	return append(hints, ui.H("esc", geri))
}

func (m appModel) settingsPluginList() []int {
	var out []int
	cat := ""
	if m.settingsTab == 2 {
		cat = "theme"
	}
	for i, pl := range m.plugins {
		if m.settingsTab == 1 && pl.Manifest.Category != "theme" {
			out = append(out, i)
		} else if m.settingsTab == 2 && pl.Manifest.Category == cat {
			out = append(out, i)
		}
	}
	return out
}

func (m appModel) handleSettingsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.githubLinking {
		return m.handleGitHubLinkKey(msg)
	}
	if m.profileEdit != profileFieldNone {
		return m.handleProfileEditKey(msg)
	}
	if m.settingsTab == settingsWebGiris && WebGiris != nil && (m.wgKodFormu || m.wgUnutulecek != "") {
		return m.handleWebGirisFormKey(msg)
	}
	if m.settingsTab == settingsHesap && (m.hsSifreFormu || m.hsKaldirilacak != "") {
		return m.handleHesapFormKey(msg)
	}

	oncekiTab := m.settingsTab
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		m.screen = screenMenu
		m.syncSettingsVP()
		return m, nil

	case "left", "h":
		if m.settingsTab > 0 {
			m.settingsTab--
			m.settingsIdx = 0
			m.settingsNotice = ""
		}
	case "right", "l":
		if m.settingsTab < settingsTabSayisi-1 {
			m.settingsTab++
			m.settingsIdx = 0
			m.settingsNotice = ""
		}
	case "tab":
		m.settingsTab = (m.settingsTab + 1) % settingsTabSayisi
		m.settingsIdx = 0
		m.settingsNotice = ""
	}
	if m.settingsTab == 3 && oncekiTab != 3 {
		m.dilIdx = dilSirasi(dil.Etkin()) // sekmeye girerken etkin dil seçili gelsin
	}

	switch m.settingsTab {
	case settingsWebGiris:
		cmd := m.webGirisSekmeTusu(msg)
		m.syncSettingsVP()
		return m, cmd
	case settingsHesap:
		cmd := m.hesapSekmeTusu(msg)
		m.syncSettingsVP()
		return m, cmd
	case 3: // Dil
		switch msg.String() {
		case "up", "k":
			if m.dilIdx > 0 {
				m.dilIdx--
			}
		case "down", "j":
			if m.dilIdx < len(dil.Diller)-1 {
				m.dilIdx++
			}
		case "enter":
			m.diliUygula(dil.Diller[m.dilIdx].Kod)
		}
	case 4: // Ağ — yalnızca kaydırma
		switch msg.String() {
		case "up", "k":
			m.settingsVP.LineUp(1)
		case "down", "j":
			m.settingsVP.LineDown(1)
		case "pgup":
			m.settingsVP.HalfViewUp()
		case "pgdown":
			m.settingsVP.HalfViewDown()
		case "g":
			m.settingsVP.GotoTop()
		case "G":
			m.settingsVP.GotoBottom()
		}
	case 0: // Bilgi — sadece scroll
		switch msg.String() {
		case "up", "k":
			m.settingsVP.LineUp(1)
		case "down", "j":
			m.settingsVP.LineDown(1)
		case "pgup":
			m.settingsVP.HalfViewUp()
		case "pgdown":
			m.settingsVP.HalfViewDown()
		case "g":
			m.settingsVP.GotoTop()
		case "G":
			m.settingsVP.GotoBottom()
		case "m":
			m.showMnemonic = !m.showMnemonic
		case "b":
			if m.profileStore != nil {
				m.enterProfileEdit(profileFieldBio)
				m.syncSettingsVP()
				return m, m.bioInput.Focus()
			}
		case "s":
			if m.profileStore != nil {
				m.enterProfileEdit(profileFieldStatus)
				m.syncSettingsVP()
				return m, m.statusInput.Focus()
			}
		case "w":
			if m.profileStore != nil {
				m.enterProfileEdit(profileFieldLink)
				m.syncSettingsVP()
				return m, m.linkInput.Focus()
			}
		case "t":
			if m.profileStore != nil {
				m.enterProfileEdit(profileFieldTags)
			}
		case "v":
			if m.profileStore != nil {
				return m.startGitHubLink()
			}
		}

	case 1, 2: // Eklentiler / Temalar — liste navigasyonu
		list := m.settingsPluginList()
		// Temalar sekmesinde listenin başında yerleşik temalar (ui.Presets)
		// yer alır, tema eklentileri onlardan sonra gelir.
		onek := 0
		if m.settingsTab == 2 {
			onek = len(ui.Presets)
		}
		switch msg.String() {
		case "v":
			if m.settingsTab == 1 {
				m.hariciDegistir()
			}
		case "up", "k":
			if m.settingsIdx > 0 {
				m.settingsIdx--
			}
		case "down", "j":
			if m.settingsIdx < onek+len(list)-1 {
				m.settingsIdx++
			}
		case " ":
			if i := m.settingsIdx - onek; i >= 0 && i < len(list) {
				pl := &m.plugins[list[i]]
				pl.Enabled = !pl.Enabled
				pluginmgr.SaveState(m.plugins, m.dataDir) //nolint:errcheck
			}
		case "enter":
			if m.settingsTab != 2 {
				break
			}
			if m.settingsIdx < onek {
				// theme.json'a kaydedilir: GET /api/v1/theme onu okur, böylece
				// eklentiler ve and-vscode da aynı temayla açılır.
				t := ui.Presets[m.settingsIdx]
				applyThemeColors(t)
				SaveTheme(m.dataDir, t)
				m.restyleInputs()
				m.settingsNotice = dil.F("%s teması uygulandı", dil.T(t.ThemeName))
			} else if i := m.settingsIdx - onek; i < len(list) {
				m.syncSettingsVP()
				return m.eklentiAc(list[i], nil)
			}
		case "r":
			// Eklentinin izin onayını geri al: bir sonraki açılışta yeniden sorulur.
			if i := m.settingsIdx - onek; i >= 0 && i < len(list) {
				pl := m.plugins[list[i]]
				if len(pl.Manifest.Permissions) > 0 && pluginmgr.IzinOnayli(m.dataDir, pl.Name(), pl.Manifest.Permissions) {
					if err := pluginmgr.IzinleriGeriAl(m.dataDir, pl.Name()); err != nil {
						m.settingsNotice = dil.T("İzinler geri alınamadı: ") + err.Error()
					} else {
						m.settingsNotice = dil.F("%s için verilen izinler geri alındı; bir sonraki açılışta yeniden sorulacak", dil.T(pluginui.Safe(pl.Label())))
					}
				}
			}
		}
	}

	m.syncSettingsVP()
	return m, nil
}

// settingsDiskStatsInterval throttles refreshSettingsDiskStats — see its doc.
const settingsDiskStatsInterval = 2 * time.Second

// refreshSettingsDiskStats refreshes the disk-derived "Depolama" stats
// (forum.db size, bans/ entry count) that syncSettingsVP renders, throttled
// to at most once per settingsDiskStatsInterval. syncSettingsVP runs
// synchronously inside Update() on every keystroke in Settings and on every
// 5s peerTickMsg while that screen is open — without this cache, each of
// those would hit the filesystem directly, which on a slow, contended, or
// portable/USB data dir would stall all TUI input for the syscall's
// duration.
func (m *appModel) refreshSettingsDiskStats() {
	if !m.settingsDiskStatsAt.IsZero() && time.Since(m.settingsDiskStatsAt) < settingsDiskStatsInterval {
		return
	}
	m.settingsDiskStatsAt = time.Now()

	m.settingsDBSizeStr = ""
	if info, err := os.Stat(filepath.Join(m.dataDir, "forum.db")); err == nil {
		sz := info.Size()
		switch {
		case sz < 1024:
			m.settingsDBSizeStr = fmt.Sprintf("%d B", sz)
		case sz < 1024*1024:
			m.settingsDBSizeStr = fmt.Sprintf("%.1f KB", float64(sz)/1024)
		default:
			m.settingsDBSizeStr = fmt.Sprintf("%.1f MB", float64(sz)/1024/1024)
		}
	}

	m.settingsBansCountStr = ""
	if entries, err := os.ReadDir(filepath.Join(m.dataDir, "bans")); err == nil {
		m.settingsBansCountStr = dil.F("%d kayıt", len(entries))
	}
}

func (m *appModel) syncSettingsVP() {
	w := m.settingsVP.Width
	if w <= 0 {
		w = icGenislik(m.width)
	}
	// Etiket sütunu Türkçede 18; daha uzun çevirilerde genişler.
	labelW := etiketGenisligi(18, "Sürüm", "Platform", "Veri dizini", "Ad", "Genel anahtar", "Rol", "Aktivite",
		"Kurtarma kodu", "Bio", "Durum", "Bağlantı", "Etiketler", "Peer ID", "Bağlantı durumu",
		"Yasaklar", "Ağ", "Forum", "Toplam konu", "Toplam yanıt", "VS Code bağlantısı")
	girinti := strings.Repeat(" ", labelW)
	row := func(k, v string) string { return ui.KV(labelW, k, v) + "\n" }
	// ipucu, bir alanın altındaki "x ile düzenle" türü küçük açıklamadır.
	ipucu := func(s string) string { return girinti + ui.S.Subtle.Render(s) + "\n" }
	bildirim := func(metin string, hata bool) string {
		kind := ui.KindSuccess
		if hata {
			kind = ui.KindError
		}
		return ui.Notice(kind, metin)
	}

	var b strings.Builder

	switch m.settingsTab {

	case 0: // ── Bilgi ──────────────────────────────────────────
		myKey := hex.EncodeToString(m.identity.PublicKey())

		if m.profileEdit == profileFieldTags {
			b.WriteString(ui.Section(dil.T("Etiketlerini seç")) + "\n")
			b.WriteString(ui.S.Muted.Render(dil.F("En fazla %d etiket — profilinde ilgi alanların olarak görünür.", profile.MaxTags)) + "\n\n")
			const headerLines = 3
			for i, cat := range forum.Categories {
				isaret := ui.C("○ ", ui.P.Subtle)
				if m.tagSelected[cat] {
					isaret = ui.C("● ", colorAccent)
				}
				b.WriteString(ui.Row(w, i == m.tagIdx, isaret, ui.T(dil.T(cat))) + "\n")
			}
			if m.profileNotice != "" {
				b.WriteString("\n" + bildirim(m.profileNotice, m.profileNoticeErr) + "\n")
			}
			visible := m.settingsVP.Height
			if visible <= 0 {
				visible = 15
			}
			target := headerLines + m.tagIdx
			switch {
			case target < m.settingsVP.YOffset:
				m.settingsVP.SetYOffset(target)
			case target >= m.settingsVP.YOffset+visible:
				m.settingsVP.SetYOffset(target - visible + 1)
			}
			break
		}

		b.WriteString(ui.Section(dil.T("Sistem")) + "\n")
		b.WriteString(row(dil.T("Sürüm"), updater.Version+ui.S.Muted.Render(dil.T("  ·  alfa"))))
		b.WriteString(row(dil.T("Platform"), runtime.GOOS+"/"+runtime.GOARCH))
		b.WriteString(row(dil.T("Veri dizini"), ui.Truncate(m.dataDir, w-labelW)))
		b.WriteString("\n")

		b.WriteString(ui.Section(dil.T("Kimlik")) + "\n")
		name := m.identity.Name()
		if name == "" {
			name = dil.T("(adsız)")
		}
		b.WriteString(row(dil.T("Ad"), ui.S.Name.Render(pluginui.Safe(name))))
		pubHex := hex.EncodeToString(m.identity.PublicKey())
		b.WriteString(row(dil.T("Genel anahtar"), pubHex[:16]+"…"+pubHex[len(pubHex)-8:]))
		if m.profileStore != nil {
			b.WriteString(row(dil.T("Rol"), roleBadgeText(m.profileStore, myKey)))
		}
		if m.forumStore != nil {
			postCount, replyCount, joinDate := m.forumStore.AuthorStats(myKey)
			stat := dil.F("%d konu · %d yanıt", postCount, replyCount)
			if !joinDate.IsZero() {
				stat += ui.S.Muted.Render(dil.T("  ·  ilk görülme ") + yerelTarih(joinDate.Local()))
			}
			b.WriteString(row(dil.T("Aktivite"), stat))
		}
		if mnemo := m.identity.RecoveryCode(); mnemo != "" {
			if m.showMnemonic {
				satirlar := strings.Split(ui.Wrap(mnemo, w-labelW), "\n")
				b.WriteString(row(dil.T("Kurtarma kodu"), ui.S.Warning.Bold(true).Render(satirlar[0])))
				for _, s := range satirlar[1:] {
					b.WriteString(girinti + ui.S.Warning.Bold(true).Render(s) + "\n")
				}
				b.WriteString(ipucu(dil.T("m ile gizle · kimseyle paylaşma")))
			} else {
				b.WriteString(row(dil.T("Kurtarma kodu"), ui.S.Muted.Render("•••• •••• •••• ••••")))
				b.WriteString(ipucu(dil.T("m ile göster")))
			}
		}
		b.WriteString("\n")

		if m.profileStore != nil {
			b.WriteString(ui.Section(dil.T("Profil")) + "\n")

			fieldRow := func(label string, field profileField, key, storedVal string, input textinput.Model, maxBytes int) {
				if m.profileEdit == field {
					b.WriteString(row(label, ""))
					b.WriteString(girinti + input.View() + "\n")
					used := len([]byte(input.Value()))
					sayac := ui.S.Muted
					if used > maxBytes {
						sayac = ui.S.Error
					}
					b.WriteString(girinti + sayac.Render(dil.F("%d/%d bayt", used, maxBytes)) + ui.S.Subtle.Render(dil.T("  ·  enter kaydet · esc iptal")) + "\n")
					return
				}
				if storedVal == "" {
					b.WriteString(row(label, ui.S.Muted.Render(dil.T("belirtilmemiş"))))
				} else {
					b.WriteString(row(label, storedVal))
				}
				b.WriteString(ipucu(dil.F("%s ile düzenle", key)))
			}

			p := m.profileStore.Get(myKey)
			bio, status, link, tags := "", "", "", ""
			if p != nil {
				bio, status, link = pluginui.Safe(p.Bio), pluginui.Safe(p.Status), pluginui.Safe(p.Link)
				if len(p.Tags) > 0 {
					adlar := make([]string, len(p.Tags))
					for i, t := range p.Tags {
						adlar[i] = dil.T(pluginui.Safe(t)) // etiketler kategori adlarıdır
					}
					tags = strings.Join(adlar, ", ")
				}
			}

			fieldRow(dil.T("Bio"), profileFieldBio, "b", bio, m.bioInput, profile.MaxBioBytes)
			fieldRow(dil.T("Durum"), profileFieldStatus, "s", status, m.statusInput, profile.MaxStatusBytes)
			fieldRow(dil.T("Bağlantı"), profileFieldLink, "w", link, m.linkInput, profile.MaxLinkBytes)

			if tags == "" {
				b.WriteString(row(dil.T("Etiketler"), ui.S.Muted.Render(dil.T("belirtilmemiş"))))
			} else {
				b.WriteString(row(dil.T("Etiketler"), tags))
			}
			b.WriteString(ipucu(dil.T("t ile düzenle")))

			// GitHub — metin girişi değil: bir hesap adı yazmak onu
			// KANITLAMAZ, bu yüzden burada bir textinput yok. Değer
			// yalnızca startGitHubLink'in OAuth Device Flow akışı GitHub'ın
			// kendi API'sinden başarıyla bir kullanıcı adı çektiğinde
			// dolar (bkz. Update'teki githubDeviceCodeMsg/githubLinkedMsg
			// işleyicileri).
			githubUser := ""
			if p != nil {
				githubUser = pluginui.Safe(p.GitHubUser)
			}
			switch {
			case m.githubLinking && m.githubUserCode != "":
				b.WriteString(row("GitHub", dil.T("Kod: ")+ui.S.Title.Render(m.githubUserCode)))
				b.WriteString(ipucu(dil.F("%s adresinde onayla", m.githubVerificationURI)))
				b.WriteString(ipucu(dil.T("onay bekleniyor… (esc ile iptal)")))
			case m.githubLinking:
				b.WriteString(row("GitHub", ui.S.Muted.Render(dil.T("kod alınıyor…"))))
			case githubUser != "":
				b.WriteString(row("GitHub", ui.S.Success.Render("@"+githubUser)+ui.S.Muted.Render(dil.T("  doğrulandı"))))
				b.WriteString(ipucu(dil.T("v ile yeniden bağla")))
			default:
				b.WriteString(row("GitHub", ui.S.Muted.Render(dil.T("bağlanmamış"))))
				b.WriteString(ipucu(dil.T("v ile GitHub hesabını doğrula")))
			}

			if m.profileNotice != "" {
				b.WriteString(girinti + bildirim(m.profileNotice, m.profileNoticeErr) + "\n")
			}
			b.WriteString("\n")
		}

		b.WriteString(ui.Section(dil.T("Ağ")) + "\n")
		if m.node != nil {
			b.WriteString(row(dil.T("Peer ID"), kisaPeerID(m.node.Host.ID().String())))
			b.WriteString(row(dil.T("Bağlantı durumu"), esDurumu(m.peerCount())+ui.S.Muted.Render("  ·  "+dil.F("%d AND düğümü", m.andEsSayisi()))))
			b.WriteString(ipucu(dil.T("Ayrıntılar: Ağ sekmesi")))
		} else {
			b.WriteString(row(dil.T("Ağ"), ui.S.Muted.Render(dil.T("başlatılmadı"))))
		}
		b.WriteString("\n")

		b.WriteString(ui.Section(dil.T("Depolama")) + "\n")
		m.refreshSettingsDiskStats()
		dbSize := m.settingsDBSizeStr
		if dbSize == "" {
			dbSize = ui.S.Muted.Render(dil.T("yok"))
		}
		b.WriteString(row("forum.db", dbSize))
		if m.settingsBansCountStr != "" {
			b.WriteString(row(dil.T("Yasaklar"), m.settingsBansCountStr))
		}
		b.WriteString("\n")

		b.WriteString(ui.Section(dil.T("Forum")) + "\n")
		if m.forumStore != nil {
			posts := m.forumStore.AllInMemoryPosts()
			replies := 0
			for _, p := range posts {
				replies += m.forumStore.ReplyCount(p.ID)
			}
			b.WriteString(row(dil.T("Toplam konu"), fmt.Sprintf("%d", len(posts))))
			b.WriteString(row(dil.T("Toplam yanıt"), fmt.Sprintf("%d", replies)))
		} else {
			b.WriteString(row(dil.T("Forum"), ui.S.Muted.Render(dil.T("başlatılmadı"))))
		}

	case 1: // ── Eklentiler ────────────────────────────────────
		if HariciBaglanti != nil {
			durum := HariciBaglanti.HariciDurumu()
			deger := ui.S.Muted.Render(dil.T("kapalı"))
			if durum.Acik {
				deger = ui.S.Success.Render(dil.T("açık"))
			}
			b.WriteString(row(dil.T("VS Code bağlantısı"), deger))
			if durum.Ortamdan {
				b.WriteString(ipucu(dil.T("AND_ENABLE_EXTERNAL_API ile açık; buradan kapatılamaz")))
			} else {
				b.WriteString(ipucu(dil.T("v ile aç/kapat · VS Code'daki AND eklentisi bu AND'a bağlanır")))
			}
			b.WriteString("\n")
		}
		list := m.settingsPluginList()
		if len(list) == 0 {
			b.WriteString(ui.S.Muted.Render(dil.T("Yüklü eklenti yok — and-plugin-* dosyaları AND ile aynı dizine konur.")) + "\n")
			break
		}
		for localIdx, globalIdx := range list {
			b.WriteString(m.eklentiSatiri(w, localIdx == m.settingsIdx, m.plugins[globalIdx]))
		}

	case 3: // ── Dil ───────────────────────────────────────────
		b.WriteString(ui.S.Muted.Render(ui.Wrap(dil.T("Arayüz dili. Seçim hemen uygulanır ve kaydedilir; eklentiler bir sonraki açılışlarında bu dili kullanır."), ui.Measure(w))) + "\n\n")
		for i, d := range dil.Diller {
			segs := []ui.Seg{{Text: fmt.Sprintf("%-10s", d.Ad), Bold: d.Kod == dil.Etkin()}, ui.M("  " + d.Kod)}
			if d.Kod == dil.Etkin() {
				segs = append(segs, ui.Seg{Text: "   " + dil.T("● etkin"), Color: ui.P.Success, Fixed: true})
			}
			b.WriteString(ui.Row(w, i == m.dilIdx, segs...) + "\n")
		}

	case 2: // ── Temalar ───────────────────────────────────────
		b.WriteString(ui.S.Muted.Render(dil.T("Yerleşik temalar")) + "\n")
		// Renk örnekleri doğru değerlendirilebilsin diye bu listede seçim
		// zemini KULLANILMAZ (tema kendi seçim rengini gösterirken o zemin
		// örneği yutardı) — seçili tema vurgu çubuğu ve kalın adla belirtilir.
		ornek := func(renk string) string { return lipgloss.NewStyle().Foreground(lipgloss.Color(renk)).Render("██") }
		for i, t := range ui.Presets {
			isaret, ad := "  ", ui.S.Text.Render(fmt.Sprintf("%-14s", dil.T(t.ThemeName)))
			if i == m.settingsIdx {
				isaret = ui.S.Accent.Render("▌ ")
				ad = ui.S.Bold.Render(fmt.Sprintf("%-14s", dil.T(t.ThemeName)))
			}
			satir := isaret + ad + ornek(t.Accent) + " " + ornek(t.SelBG) + " " + ornek(t.Name) + " " + ornek(t.Badge)
			if t.ThemeName == ActiveThemeName {
				satir += "   " + ui.S.Success.Render(dil.T("● etkin"))
			}
			b.WriteString(satir + "\n")
		}
		b.WriteString("\n" + ui.S.Muted.Render(dil.T("Tema eklentileri")) + "\n")
		list := m.settingsPluginList()
		if len(list) == 0 {
			b.WriteString(ui.S.Subtle.Render(dil.T("  Yüklü tema eklentisi yok.")) + "\n")
		}
		for localIdx, globalIdx := range list {
			b.WriteString(m.eklentiSatiri(w, len(ui.Presets)+localIdx == m.settingsIdx, m.plugins[globalIdx]))
		}

	case 4: // ── Ağ ────────────────────────────────────────────
		b.WriteString(m.agSekmesi(w))

	case settingsWebGiris: // ── Web siteleriyle giriş ─────────────
		icerik, ilk, son := m.webGirisSekmesi(w)
		b.WriteString(icerik)
		defer m.wgGorunurTut(ilk, son)

	case settingsHesap: // ── Hesap ───────────────────────────────
		icerik, ilk, son := m.hesapSekmesi(w)
		b.WriteString(icerik)
		defer m.wgGorunurTut(ilk, son)
	}

	m.settingsVP.SetContent(b.String())
}

// eklentiSatiri, Eklentiler/Temalar sekmelerindeki tek bir eklentinin
// satırıdır; seçiliyse açıklaması da altında gösterilir.
func (m appModel) eklentiSatiri(w int, secili bool, pl pluginmgr.Plugin) string {
	mf := pl.Manifest
	label := mf.Label
	if label == "" {
		label = mf.Name
	}
	durum := ui.C(dil.T("● etkin "), colorOK)
	if !pl.Enabled {
		durum = ui.M(dil.T("○ kapalı"))
	}
	ver := ""
	if mf.Version != "" {
		ver = "v" + mf.Version
	}
	if pl.Harici {
		ver += "  " + dil.T("dışarıdan")
	}
	satir := ui.Row(w, secili, ui.Seg{Text: fmt.Sprintf("%-24s", dil.T(pluginui.Safe(label))), Bold: secili}, durum, ui.M("   "+ver)) + "\n"
	if secili && mf.Description != "" {
		satir += "    " + ui.S.Muted.Render(ui.Truncate(dil.T(pluginui.Safe(mf.Description)), w-4)) + "\n"
	}
	if secili && mf.Category != "theme" {
		satir += "    " + ui.S.Muted.Render(ui.Truncate(m.izinOzeti(pl), w-4)) + "\n"
	}
	return satir
}

// enterProfileEdit switches Settings' Bilgi tab into edit mode for field,
// first re-syncing all editable inputs (and the tag-selection map) from the
// currently stored profile — so saving after editing just one field (say,
// Status) publishes the others' actual current values instead of stale or
// blank state (PublishOwn always replaces the whole Profile; there's no
// partial-update wire format).
func (m *appModel) enterProfileEdit(field profileField) {
	if m.profileStore == nil {
		return
	}
	m.syncProfileInputsFromStore()
	m.profileEdit = field
	m.profileNotice = ""
	m.profileNoticeErr = false
	switch field {
	case profileFieldBio:
		m.bioInput.CursorEnd()
	case profileFieldStatus:
		m.statusInput.CursorEnd()
	case profileFieldLink:
		m.linkInput.CursorEnd()
	}
}

func (m *appModel) syncProfileInputsFromStore() {
	if m.profileStore == nil {
		return
	}
	myKey := hex.EncodeToString(m.identity.PublicKey())
	p := m.profileStore.Get(myKey)
	m.tagSelected = make(map[string]bool)
	if p == nil {
		m.bioInput.SetValue("")
		m.statusInput.SetValue("")
		m.linkInput.SetValue("")
		return
	}
	m.bioInput.SetValue(p.Bio)
	m.statusInput.SetValue(p.Status)
	m.linkInput.SetValue(p.Link)
	for _, t := range p.Tags {
		m.tagSelected[t] = true
	}
}

func (m appModel) handleProfileEditKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.profileEdit == profileFieldTags {
		return m.handleTagPickerKey(msg)
	}
	return m.handleProfileTextKey(msg)
}

func (m appModel) handleProfileTextKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		m.profileEdit = profileFieldNone
		m.bioInput.Blur()
		m.statusInput.Blur()
		m.linkInput.Blur()
		m.syncSettingsVP()
		return m, nil
	case "enter":
		return m.savePublishedProfile()
	}
	var cmd tea.Cmd
	switch m.profileEdit {
	case profileFieldBio:
		m.bioInput, cmd = m.bioInput.Update(msg)
	case profileFieldStatus:
		m.statusInput, cmd = m.statusInput.Update(msg)
	case profileFieldLink:
		m.linkInput, cmd = m.linkInput.Update(msg)
	}
	return m, cmd
}

func (m appModel) handleTagPickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		m.profileEdit = profileFieldNone
		m.syncProfileInputsFromStore() // kaydedilmemiş seçim değişikliklerini at
		m.syncSettingsVP()
		return m, nil
	case "up", "k":
		if m.tagIdx > 0 {
			m.tagIdx--
		}
	case "down", "j":
		if m.tagIdx < len(forum.Categories)-1 {
			m.tagIdx++
		}
	case "enter", " ":
		cat := forum.Categories[m.tagIdx]
		switch {
		case m.tagSelected[cat]:
			delete(m.tagSelected, cat)
		case len(m.tagSelected) < profile.MaxTags:
			m.tagSelected[cat] = true
		default:
			m.profileNotice = dil.F("en fazla %d etiket seçebilirsin", profile.MaxTags)
			m.profileNoticeErr = true
		}
	case "ctrl+s":
		return m.savePublishedProfile()
	}
	m.syncSettingsVP()
	return m, nil
}

func (m appModel) savePublishedProfile() (tea.Model, tea.Cmd) {
	bio := strings.TrimSpace(m.bioInput.Value())
	status := strings.TrimSpace(m.statusInput.Value())
	link := strings.TrimSpace(m.linkInput.Value())
	tags := make([]string, 0, len(m.tagSelected))
	for _, cat := range forum.Categories {
		if m.tagSelected[cat] {
			tags = append(tags, cat)
		}
	}

	m.profileEdit = profileFieldNone
	m.bioInput.Blur()
	m.statusInput.Blur()
	m.linkInput.Blur()
	if m.profileStore == nil {
		return m, nil
	}
	// GitHubUser burada düzenlenmiyor (v ile ayrı bir akışta doğrulanıyor),
	// ama PublishOwn kısmi güncelleme yapmıyor — mevcut bağlı hesabı
	// taşımazsak sadece bio'yu değiştirmek GitHub bağlantısını sessizce
	// silerdi.
	githubUser := ""
	if p := m.profileStore.Get(hex.EncodeToString(m.identity.PublicKey())); p != nil {
		githubUser = p.GitHubUser
	}
	ps, ctx := m.profileStore, m.ctx
	return m, func() tea.Msg {
		return profileSavedMsg{err: ps.PublishOwn(ctx, profile.OwnUpdate{
			Bio: bio, Status: status, Link: link, Tags: tags, GitHubUser: githubUser,
		})}
	}
}

// githubLinkCooldown bounds how often startGitHubLink can fire a fresh
// RequestDeviceCode call — without it, rapidly alternating "v" (start) and
// "esc" (cancel) sends an unbounded stream of POSTs to GitHub's device-code
// endpoint (esc only cancels the pending HTTP round-trip, it doesn't stop
// the caller from immediately starting another one), which can trip
// GitHub's own abuse-rate limiting for the shared ClientID.
const githubLinkCooldown = 3 * time.Second

// startGitHubLink kicks off githubverify's OAuth Device Flow by requesting
// a short user code from GitHub. The code (once it arrives — see the
// githubDeviceCodeMsg handler in Update) is shown in Settings while a
// second, chained tea.Cmd polls in the background until the user approves
// it at github.com/login/device.
func (m appModel) startGitHubLink() (tea.Model, tea.Cmd) {
	if m.profileStore == nil || m.githubLinking {
		return m, nil
	}
	if !m.githubLastAttempt.IsZero() && time.Since(m.githubLastAttempt) < githubLinkCooldown {
		return m, nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.githubLinking = true
	m.githubUserCode = ""
	m.githubVerificationURI = ""
	m.githubCtx = ctx
	m.githubCancel = cancel
	m.githubLastAttempt = time.Now()
	m.profileNotice = dil.T("GitHub kodu alınıyor…")
	m.profileNoticeErr = false
	m.syncSettingsVP()
	return m, func() tea.Msg {
		dc, err := githubverify.RequestDeviceCode(ctx)
		return githubDeviceCodeMsg{dc: dc, err: err}
	}
}

// handleGitHubLinkKey is Settings' key handler while a GitHub link flow is
// in progress (see appModel.githubLinking) — the only live action is
// cancelling; every other key is swallowed so the code/URL box stays put
// until the flow resolves.
func (m appModel) handleGitHubLinkKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "esc":
		if m.githubCancel != nil {
			m.githubCancel()
		}
		m.githubLinking = false
		m.githubUserCode = ""
		m.githubVerificationURI = ""
		m.githubCancel = nil
		m.githubCtx = nil
		m.profileNotice = dil.T("GitHub bağlantısı iptal edildi")
		m.profileNoticeErr = false
		m.syncSettingsVP()
		return m, nil
	}
	return m, nil
}

func (m appModel) viewSettings() string {
	iw := icGenislik(m.width)

	var b strings.Builder
	b.WriteString(ui.Header(iw, []string{dil.T("Ayarlar")}, ui.S.Muted.Render(dil.F("%s teması", dil.T(ActiveThemeName)))) + "\n")
	b.WriteString(ui.Tabs(m.settingsTab, dil.T("Bilgi"), dil.T("Eklentiler"), dil.T("Temalar"), dil.T("Dil"), dil.T("Ağ"), dil.T("Web siteleriyle giriş"), dil.T("Hesap")) + "\n\n")

	b.WriteString(m.settingsVP.View())
	b.WriteString("\n")
	if !m.settingsVP.AtBottom() {
		b.WriteString(ui.S.Muted.Render(dil.T("  ↓ daha fazla")) + "\n")
	}
	var f strings.Builder
	if m.settingsNotice != "" {
		f.WriteString(ui.Notice(ui.KindSuccess, m.settingsNotice) + "\n")
	}
	f.WriteString(ui.Divider(iw) + "\n")

	sekme := ui.H("←→", dil.T("sekme"))
	geri := ui.H("esc", dil.T("ana menü"))
	var hints []ui.Hint
	switch {
	case m.settingsTab == 0 && m.githubLinking:
		hints = []ui.Hint{ui.H("esc", dil.T("iptal"))}
	case m.settingsTab == 0 && m.profileEdit == profileFieldTags:
		hints = []ui.Hint{ui.H("↑↓", dil.T("gezin")), ui.H("space", dil.T("işaretle")), ui.H("ctrl+s", dil.T("kaydet")), ui.H("esc", dil.T("iptal"))}
	case m.settingsTab == 0 && m.profileEdit != profileFieldNone:
		hints = []ui.Hint{ui.H("enter", dil.T("kaydet")), ui.H("esc", dil.T("iptal"))}
	case m.settingsTab == 0:
		hints = []ui.Hint{ui.H("↑↓", dil.T("kaydır")), ui.H("b/s/w", dil.T("bio/durum/bağlantı")), ui.H("t", dil.T("etiketler")),
			ui.H("v", dil.T("GitHub doğrula")), ui.H("m", dil.T("kurtarma kodu")), sekme, geri}
	case m.settingsTab == 1:
		hints = []ui.Hint{ui.H("↑↓", dil.T("seç")), ui.H("space", dil.T("aç/kapat")), ui.H("r", dil.T("izinleri geri al"))}
		if HariciBaglanti != nil {
			hints = append(hints, ui.H("v", "VS Code")) // özel ad; çevrilmez
		}
		hints = append(hints, sekme, geri)
	case m.settingsTab == 4:
		hints = []ui.Hint{ui.H("↑↓", dil.T("kaydır")), sekme, geri}
	case m.settingsTab == settingsWebGiris:
		hints = m.webGirisIpuclari(sekme, geri)
	case m.settingsTab == settingsHesap:
		hints = m.hesapIpuclari(sekme, geri)
	case m.settingsTab == 3:
		hints = []ui.Hint{ui.H("↑↓", dil.T("seç")), ui.H("enter", dil.T("uygula")), sekme, geri}
	default:
		hints = []ui.Hint{ui.H("↑↓", dil.T("seç")), ui.H("enter", dil.T("uygula")), ui.H("space", dil.T("eklentiyi aç/kapat")), sekme, geri}
	}
	f.WriteString(ui.KeyHints(iw, hints...))
	return ui.Page(m.width, m.height, b.String(), f.String())
}
