package tui

// webgiris.go — AND ile Giriş: bir web sitesi "AND ile kaydol / giriş yap"
// istediğinde açılan onay ekranı ve Ayarlar › Web siteleriyle giriş sekmesi
// (aç/kapat, geliştirici kipi, Kodla giriş, Bağlı siteler). Siteyle
// internal/webgiris konuşur; burası yalnızca kullanıcıya sorar.

import (
	"context"
	"crypto/ed25519"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	agiris "github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/webgiris"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/ui"
)

// WebGiris, AND ile Giriş servisidir; main kurar. nil ise onay ekranı hiç
// açılmaz ve Ayarlar'daki sekme bu AND'da olmadığını söyler.
var WebGiris *webgiris.Servis

// WebGirisSema, AND ile Giriş açılıp kapanınca and:// kaydını yapar ya da
// siler; main kurar (nil olabilir).
var WebGirisSema func(acik bool)

// settingsWebGiris, Ayarlar'daki "Web siteleriyle giriş" sekmesinin sırasıdır.
const settingsWebGiris = 5

// Sekmenin seçilebilir satırları; Bağlı siteler wgSabitSatir'dan başlar.
const (
	wgSatirAcik = iota
	wgSatirGelistirici
	wgSatirKod
	wgSabitSatir
)

// wgBildirimSuresi, girişin sonucunun ana menüde kalma süresidir.
const wgBildirimSuresi = 10 * time.Second

// wgTusKorumasi, onay ekranı açıldıktan sonra kararın kabul edilmediği
// süredir: ekran başka bir şey yazılırken birden açılırsa (ör. sohbette
// "e" ya da "h") yazılan harf onu onaylamasın ya da reddetmesin.
var wgTusKorumasi = 700 * time.Millisecond

type webGirisOlayMsg struct{ o webgiris.Olay }

type wgBildirimTemizleMsg struct{ metin string }

// wgOnayDurumu, ekrandaki onaydır: kullanıcının seçimleri ve imleç.
type wgOnayDurumu struct {
	onay                webgiris.Onay
	ad, kimlik, hatirla bool
	// adres: "adres çubuğunda … yazıyor" kutusu (yalnızca onay.OnceYerel);
	// adresUyari: kutu işaretlenmeden onaylanmak istendi.
	adres, adresUyari bool
	imlec             int
	acilis            time.Time
}

// secenekler, onay ekranındaki kutulardır (sırasıyla). Adres kutusu varsa
// ilk sıradadır: imleç açılışta onun üstündedir.
func (d *wgOnayDurumu) secenekler() []string {
	var s []string
	if d.onay.OnceYerel {
		s = append(s, "adres")
	}
	for _, x := range []string{agiris.IstenenAd, agiris.IstenenAndKimligi} {
		if slices.Contains(d.onay.Istek.Istenenler, x) {
			s = append(s, x)
		}
	}
	if d.onay.Kanal == agiris.KanalYerel {
		s = append(s, "hatirla")
	}
	return s
}

func (d *wgOnayDurumu) zorunlu(x string) bool { return slices.Contains(d.onay.Istek.Zorunlu, x) }

// webGirisDinle, servisin bir sonraki olayını bekler.
func webGirisDinle(s *webgiris.Servis) tea.Cmd {
	return func() tea.Msg {
		o, ok := <-s.Olaylar()
		if !ok {
			return nil
		}
		return webGirisOlayMsg{o}
	}
}

func webGirisDinleyici() tea.Cmd {
	if WebGiris == nil {
		return nil
	}
	return webGirisDinle(WebGiris)
}

// webGirisOlayi, servisten gelen olayı işler ve dinlemeyi sürdürür.
func (m appModel) webGirisOlayi(o webgiris.Olay) (tea.Model, tea.Cmd) {
	dinle := webGirisDinleyici()
	switch {
	case o.Onay != nil:
		m.wgOnayEkle(*o.Onay)
	case o.Iptal != "":
		m.wgOnayKaldir(o.Iptal)
	case o.Bildirim != "":
		m.wgBildirim, m.wgHata = o.Bildirim, o.Hata
		m.wgNot, m.wgNotHata = o.Bildirim, o.Hata
		if m.screen == screenSettings {
			m.syncSettingsVP()
		}
		metin := o.Bildirim
		return m, tea.Batch(dinle, tea.Tick(wgBildirimSuresi, func(time.Time) tea.Msg { return wgBildirimTemizleMsg{metin} }))
	}
	return m, dinle
}

// wgOnayEkle, yeni bir onayı açar; başka bir onay açıksa sıraya koyar.
func (m *appModel) wgOnayEkle(o webgiris.Onay) {
	if m.wgOnay != nil && m.wgOnay.onay.ID == o.ID || slices.ContainsFunc(m.wgKuyruk, func(k webgiris.Onay) bool { return k.ID == o.ID }) {
		return
	}
	if m.wgOnay != nil {
		m.wgKuyruk = append(m.wgKuyruk, o)
		return
	}
	m.wgOnceki = m.screen
	m.wgOnayAc(o)
}

func (m *appModel) wgOnayAc(o webgiris.Onay) {
	d := &wgOnayDurumu{onay: o, acilis: time.Now()}
	d.ad = slices.Contains(o.Istek.Istenenler, agiris.IstenenAd)
	d.kimlik = d.zorunlu(agiris.IstenenAndKimligi)
	m.wgOnay = d
	m.screen = screenWebGiris
}

// wgOnayKaldir, site vazgeçtiğinde (sayfa kapandı, süre doldu) onayı kapatır.
func (m *appModel) wgOnayKaldir(id string) {
	m.wgKuyruk = slices.DeleteFunc(m.wgKuyruk, func(k webgiris.Onay) bool { return k.ID == id })
	if m.wgOnay != nil && m.wgOnay.onay.ID == id {
		m.wgSiradaki()
	}
}

// wgSiradaki, sıradaki onayı açar; sıra boşsa onaydan önceki ekrana döner.
func (m *appModel) wgSiradaki() {
	if len(m.wgKuyruk) > 0 {
		o := m.wgKuyruk[0]
		m.wgKuyruk = m.wgKuyruk[1:]
		m.wgOnayAc(o)
		return
	}
	m.wgOnay = nil
	m.screen = m.wgOnceki
	if m.screen == screenSettings {
		m.syncSettingsVP()
	}
}

func (m appModel) handleWebGirisKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	d := m.wgOnay
	if d == nil {
		m.screen = screenMenu
		return m, nil
	}
	if msg.String() == "ctrl+c" {
		m.quitting = true
		return m, tea.Quit
	}
	if time.Since(d.acilis) < wgTusKorumasi {
		return m, nil
	}
	sec := d.secenekler()
	switch msg.String() {
	case "up", "k":
		if d.imlec > 0 {
			d.imlec--
		}
	case "down", "j":
		if d.imlec < len(sec)-1 {
			d.imlec++
		}
	case " ":
		if d.imlec < len(sec) && !d.zorunlu(sec[d.imlec]) {
			switch sec[d.imlec] {
			case agiris.IstenenAd:
				d.ad = !d.ad
			case agiris.IstenenAndKimligi:
				d.kimlik = !d.kimlik
			case "adres":
				d.adres = !d.adres
				d.adresUyari = false
			default:
				d.hatirla = !d.hatirla
			}
		}
	case "e", "y":
		if d.onay.OnceYerel && !d.adres {
			d.adresUyari = true
			return m, nil
		}
		return m.wgKarar(true)
	case "esc", "h", "n", "q":
		return m.wgKarar(false)
	}
	return m, nil
}

// wgKarar, kararı servise iletir ve sıradaki onaya geçer.
func (m appModel) wgKarar(onay bool) (tea.Model, tea.Cmd) {
	d := m.wgOnay
	sec := webgiris.Secim{Onay: onay}
	if onay {
		sec.Ad, sec.AndKimligi, sec.Hatirla, sec.Adres = d.ad, d.kimlik, d.hatirla, d.adres
	}
	if WebGiris != nil {
		switch err := WebGiris.Karar(d.onay.ID, sec); {
		case err != nil:
			m.wgBildirim, m.wgHata = dil.T("Bu istek artık geçerli değil (site vazgeçti ya da süre doldu)."), true
		case onay && d.onay.Kanal == agiris.KanalYerel:
			m.wgBildirim, m.wgHata = dil.F("%s sitesine giriş yapılıyor…", d.onay.Istek.Alan), false
		}
	}
	m.wgSiradaki()
	return m, nil
}

// wgUyari, uzun bir bildirimi ölçüye sarar; ilk satırda simge olur.
func wgUyari(tur ui.Kind, metin string, olcu int) string {
	var b strings.Builder
	for i, satir := range strings.Split(ui.Wrap(metin, max(olcu-2, 10)), "\n") {
		if i == 0 {
			b.WriteString(ui.Notice(tur, satir) + "\n")
			continue
		}
		st := ui.S.Muted
		switch tur {
		case ui.KindSuccess:
			st = ui.S.Success
		case ui.KindWarning:
			st = ui.S.Warning
		case ui.KindError:
			st = ui.S.Error
		}
		b.WriteString(st.Render("  "+satir) + "\n")
	}
	return b.String()
}

func (m appModel) viewWebGiris() string {
	iw := ui.ContentWidth(m.width)
	d := m.wgOnay
	if d == nil {
		return ui.Page(m.width, m.height, "", "")
	}
	ist := d.onay.Istek
	olcu := ui.Measure(iw)
	alan := pluginui.Safe(ist.Alan)

	sag := ""
	if n := len(m.wgKuyruk); n > 0 {
		sag = ui.S.Muted.Render(dil.F("%d istek daha bekliyor", n))
	}
	var b strings.Builder
	b.WriteString(ui.Header(iw, []string{dil.T("AND ile Giriş"), alan}, sag) + "\n\n")
	baslik := dil.F("%s giriş yapmak istiyor", alan)
	if d.onay.Ilk {
		baslik = dil.F("%s hesap açmak istiyor", alan)
	}
	b.WriteString(ui.S.Title.Render(baslik) + "\n")
	ad := pluginui.Safe(ist.Ad)
	if ad == "" {
		ad = alan
	}
	b.WriteString(ui.S.Bold.Render(ad) + "  " + ui.S.Muted.Render(pluginui.Safe(ist.Koken)) + "\n")
	b.WriteString(ui.S.Muted.Render(dil.T("Kod")+"  ") + ui.S.Accent.Bold(true).Render(ist.Kod) + "  " + ui.S.Subtle.Render(dil.T("Sayfadaki kod bununla aynı olmalı")) + "\n\n")
	// Tarayıcının adres çubuğunda görünen ad: kökenin ana bilgisayarı (ve portu).
	adresAdi := pluginui.Safe(ist.Koken)
	if _, sonra, ok := strings.Cut(adresAdi, "://"); ok {
		adresAdi = sonra
	}
	switch {
	case d.onay.Kanal == agiris.KanalYerel:
		b.WriteString(wgUyari(ui.KindSuccess, dil.F("Tarayıcın bu isteğin %s adresinden geldiğini doğruladı.", pluginui.Safe(ist.Koken)), olcu))
	case d.onay.OnceYerel:
		b.WriteString(wgUyari(ui.KindError, dil.F("Bu siteye daha önce tarayıcının doğruladığı yoldan girmiştin, bu kez adres doğrulanamadı. Taklit bir site gerçek sitenin isteğini sana onaylatmaya çalışıyor olabilir: tarayıcının adres çubuğunda %s yazmıyorsa vazgeç.", adresAdi), olcu))
	default:
		b.WriteString(wgUyari(ui.KindWarning, dil.F("Bu isteği tarayıcında %s sitesinde sen başlattıysan ve sayfadaki kod bununla aynıysa onayla.", alan), olcu))
	}
	if d.onay.Gelistirici {
		b.WriteString(ui.Notice(ui.KindWarning, dil.T("geliştirici kipi")) + "\n")
	}
	b.WriteString("\n")

	kutu := func(i int, secili bool, etiket, deger string, zorunlu bool) string {
		isaret := ui.C("[ ] ", ui.P.Subtle)
		if secili {
			isaret = ui.C("[x] ", colorAccent)
		}
		segs := []ui.Seg{isaret, ui.T(etiket)}
		if deger != "" {
			segs = append(segs, ui.M("  "+deger))
		}
		if zorunlu {
			segs = append(segs, ui.Seg{Text: "  " + dil.T("site zorunlu tutuyor"), Color: ui.P.Warning})
		}
		return ui.Row(iw, i == d.imlec, segs...) + "\n"
	}
	sec := d.secenekler()
	baslikYazildi := false
	for i, x := range sec {
		if !baslikYazildi && (x == agiris.IstenenAd || x == agiris.IstenenAndKimligi) {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString(ui.Section(dil.T("Paylaşılacaklar")) + "\n")
			baslikYazildi = true
		}
		switch x {
		case "adres":
			b.WriteString(kutu(i, d.adres, dil.F("Tarayıcımın adres çubuğunda %s yazıyor", adresAdi), "", false))
			if d.adresUyari {
				b.WriteString(wgUyari(ui.KindError, dil.T("Onaylamak için önce adres çubuğuna bakıp kutuyu işaretle."), olcu))
			}
		case agiris.IstenenAd:
			ben := m.identity.Name()
			if ben == "" {
				ben = dil.T("adsız")
			}
			b.WriteString(kutu(i, d.ad, dil.T("Görünen ad"), pluginui.Safe(ben), d.zorunlu(x)))
		case agiris.IstenenAndKimligi:
			peer := ""
			if pub, ok := m.identity.PrivateKey().Public().(ed25519.PublicKey); ok {
				peer = kisaPeerID(agiris.PeerID(pub))
			}
			b.WriteString(kutu(i, d.kimlik, dil.T("AND kimliğin"), peer, d.zorunlu(x)))
		default:
			b.WriteString(kutu(i, d.hatirla, dil.T("Bu siteyi hatırla: bir dahaki sefere sormadan giriş yap"), "", false))
		}
	}
	// Açıklama en sonda: dar bir terminalde kesilecekse seçenekler değil o kesilsin.
	b.WriteString("\n" + ui.S.Muted.Render(ui.Wrap(dil.T("Site yalnızca bu siteye özel bir kimlik alır; siteler seni birbirleriyle eşleştiremez. E-posta ya da parola paylaşılmaz."), olcu)) + "\n")

	onayla := dil.T("giriş yap")
	if d.onay.Ilk {
		onayla = dil.T("kaydol")
	}
	hints := []ui.Hint{ui.H("↑↓", dil.T("seç")), ui.H("space", dil.T("işaretle")), ui.H("e", onayla), ui.H("esc", dil.T("vazgeç"))}
	f := ui.Divider(iw) + "\n" + ui.KeyHints(iw, hints...)
	return ui.Page(m.width, m.height, b.String(), f)
}

// ─── Ayarlar › Web siteleriyle giriş ─────────────────────────────────────────

// yeniWgGirdisi, Kodla giriş'in metin alanlarından birini kurar.
func yeniWgGirdisi(yerTutucu string, sinir int) textinput.Model {
	in := textinput.New()
	in.Placeholder = yerTutucu
	in.CharLimit = sinir
	styleInput(&in)
	return in
}

// wgKodFormuAc, Kodla giriş'in adres ve kod alanlarını açar.
func (m *appModel) wgKodFormuAc() tea.Cmd {
	m.wgKodFormu, m.wgKodOdak = true, 0
	m.wgNot = ""
	m.wgKod.Blur()
	return m.wgAdres.Focus()
}

func (m *appModel) wgKodFormuKapat() {
	m.wgKodFormu = false
	m.wgAdres.Blur()
	m.wgKod.Blur()
}

// wgAyarDegistir, AND ile Giriş'i ya da geliştirici kipini tersine çevirir.
func (m *appModel) wgAyarDegistir(gelistirici bool) {
	a := WebGiris.Ayarlar()
	if gelistirici {
		a.Gelistirici = !a.Gelistirici
	} else {
		a.Acik = !a.Acik
	}
	if err := WebGiris.AyarlarKaydet(a); err != nil {
		m.wgNot, m.wgNotHata = dil.T("Kaydedilemedi: ")+err.Error(), true
		return
	}
	if !gelistirici && WebGirisSema != nil {
		WebGirisSema(a.Acik)
	}
	m.wgNot, m.wgNotHata = dil.T("Kaydedildi."), false
}

// webGirisSekmeTusu, sekmenin tuşlarıdır (sekme değiştirme ve esc dışında).
func (m *appModel) webGirisSekmeTusu(msg tea.KeyMsg) tea.Cmd {
	if WebGiris == nil {
		return nil
	}
	siteler := WebGiris.Siteler()
	switch msg.String() {
	case "up", "k":
		if m.settingsIdx > 0 {
			m.settingsIdx--
		}
	case "down", "j":
		if m.settingsIdx < wgSabitSatir+len(siteler)-1 {
			m.settingsIdx++
		}
	case " ", "enter":
		switch m.settingsIdx {
		case wgSatirAcik:
			m.wgAyarDegistir(false)
		case wgSatirGelistirici:
			m.wgAyarDegistir(true)
		case wgSatirKod:
			return m.wgKodFormuAc()
		}
	case "u":
		if i := m.settingsIdx - wgSabitSatir; i >= 0 && i < len(siteler) {
			m.wgUnutulecek = siteler[i].Alan
			m.wgNot = ""
		}
	}
	return nil
}

// handleWebGirisFormKey, Kodla giriş formu ya da unutma onayı açıkken
// tuşları alır (yazılan h/l sekme değiştirmesin).
func (m appModel) handleWebGirisFormKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		m.quitting = true
		return m, tea.Quit
	}
	if m.wgUnutulecek != "" {
		switch msg.String() {
		case "e", "y":
			alan := m.wgUnutulecek
			m.wgUnutulecek = ""
			if err := WebGiris.Unut(alan); err != nil {
				m.wgNot, m.wgNotHata = dil.T("Kaydedilemedi: ")+err.Error(), true
			} else {
				m.wgNot, m.wgNotHata = dil.F("%s unutuldu", alan), false
				m.settingsIdx = min(m.settingsIdx, wgSabitSatir+len(WebGiris.Siteler())-1)
			}
		case "esc", "h", "n", "q":
			m.wgUnutulecek = ""
		}
		m.syncSettingsVP()
		return m, nil
	}

	var cmd tea.Cmd
	switch msg.String() {
	case "esc":
		m.wgKodFormuKapat()
	case "tab", "shift+tab", "up", "down":
		m.wgKodOdak = 1 - m.wgKodOdak
		if m.wgKodOdak == 0 {
			m.wgKod.Blur()
			cmd = m.wgAdres.Focus()
		} else {
			m.wgAdres.Blur()
			cmd = m.wgKod.Focus()
		}
	case "enter":
		if m.wgKodOdak == 0 {
			m.wgKodOdak = 1
			m.wgAdres.Blur()
			cmd = m.wgKod.Focus()
			break
		}
		cmd = m.wgKodlaGiris()
	default:
		if m.wgKodOdak == 0 {
			m.wgAdres, cmd = m.wgAdres.Update(msg)
		} else {
			m.wgKod, cmd = m.wgKod.Update(msg)
		}
	}
	m.syncSettingsVP()
	return m, cmd
}

// wgKodlaGiris, adres ve kodu hemen denetler; geçerliyse giriş arka planda
// sürer (onay ekranı ve sonuç servisin olaylarından gelir).
func (m *appModel) wgKodlaGiris() tea.Cmd {
	s := WebGiris
	adres, kod := strings.TrimSpace(m.wgAdres.Value()), strings.TrimSpace(m.wgKod.Value())
	if err := s.KodDenetle(adres, kod); err != nil {
		m.wgNot, m.wgNotHata = err.Error(), true
		return nil
	}
	m.wgNot, m.wgNotHata = dil.T("Siteyle bağlantı kuruluyor; onay ekranı birazdan açılır."), false
	m.wgAdres.SetValue("")
	m.wgKod.SetValue("")
	m.wgKodFormuKapat()
	ctx := m.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return func() tea.Msg {
		_ = s.KodlaGiris(ctx, adres, kod) // sonuç bildirim olarak gelir
		return nil
	}
}

// webGirisSekmesi, sekmenin içeriğidir; seçili satırın ilk ve son satır
// numarası da döner (görünür tutmak için).
func (m appModel) webGirisSekmesi(w int) (string, int, int) {
	olcu := ui.Measure(w)
	if WebGiris == nil {
		return ui.S.Muted.Render(ui.Wrap(dil.T("AND ile Giriş bu AND'da yok"), olcu)) + "\n", -1, -1
	}
	a := WebGiris.Ayarlar()
	siteler := WebGiris.Siteler()
	var b strings.Builder
	ilk, son := -1, -1
	satirNo := func() int { return strings.Count(b.String(), "\n") }
	aciklama := func(metin string) {
		for _, s := range strings.Split(ui.Wrap(metin, max(olcu-4, 10)), "\n") {
			b.WriteString("    " + ui.S.Muted.Render(s) + "\n")
		}
	}
	etiketW := etiketGenisligi(20, "AND ile Giriş", "Geliştirici kipi", "Kodla giriş")
	durum := func(acik bool) ui.Seg {
		if acik {
			return ui.Seg{Text: dil.T("açık"), Color: ui.P.Success, Fixed: true}
		}
		return ui.M(dil.T("kapalı"))
	}
	secenek := func(i int, etiket string, deger ui.Seg, metin string) {
		secili := i == m.settingsIdx
		if secili {
			ilk = satirNo()
		}
		bosluk := strings.Repeat(" ", max(etiketW-lipgloss.Width(etiket), 1))
		b.WriteString(ui.Row(w, secili, ui.T(etiket+bosluk), deger) + "\n")
		if secili && metin != "" {
			aciklama(metin)
		}
		if i == wgSatirKod && m.wgKodFormu {
			alanW := etiketGenisligi(14, "Site adresi", "Kod")
			b.WriteString("    " + ui.KV(alanW, dil.T("Site adresi"), m.wgAdres.View()) + "\n")
			b.WriteString("    " + ui.KV(alanW, dil.T("Kod"), m.wgKod.View()) + "\n")
		}
		if secili {
			son = satirNo() - 1
		}
	}

	if m.wgNot != "" {
		tur := ui.KindSuccess
		if m.wgNotHata {
			tur = ui.KindError
		}
		b.WriteString(wgUyari(tur, m.wgNot, olcu) + "\n")
	}
	b.WriteString(ui.Section(dil.T("Web sitelerine AND ile giriş")) + "\n")
	secenek(wgSatirAcik, dil.T("AND ile Giriş"), durum(a.Acik),
		dil.T("Açıkken \"AND ile kaydol\" düğmesi olan siteler, senin onayınla seni AND kimliğinle tanır. Her siteye ayrı bir kimlik verilir; e-posta ya da parola paylaşılmaz."))
	secenek(wgSatirGelistirici, dil.T("Geliştirici kipi"), durum(a.Gelistirici),
		dil.T("http://localhost adreslerindeki sitelere de izin verir. Yalnızca kendi bilgisayarında site geliştirirken aç."))
	secenek(wgSatirKod, dil.T("Kodla giriş"), ui.M("enter"),
		dil.T("Başka bir cihazdaki (ör. telefondaki) sayfada AND ile giriş yapıyorsan, sayfanın gösterdiği adresi ve kodu buraya yaz."))

	b.WriteString("\n" + ui.Section(dil.T("Bağlı siteler")) + "\n")
	b.WriteString(ui.S.Muted.Render(ui.Wrap(dil.T("AND ile giriş yaptığın siteler. Bu kayıt yalnızca bu bilgisayardadır."), olcu)) + "\n")
	if len(siteler) == 0 {
		b.WriteString(ui.S.Subtle.Render("  "+dil.T("Henüz AND ile giriş yaptığın bir site yok.")) + "\n")
	}
	for i, s := range siteler {
		secili := wgSabitSatir+i == m.settingsIdx
		if secili {
			ilk = satirNo()
		}
		ad := pluginui.Safe(s.Ad)
		if ad == "" {
			ad = s.Alan
		}
		segs := []ui.Seg{{Text: ad, Bold: true}, ui.M("  " + s.Alan + " · " + dil.F("son giriş %s", forumNeZaman(s.Son)))}
		if s.Hatirla {
			segs = append(segs, ui.Seg{Text: "  " + dil.T("hatırlanıyor"), Color: ui.P.Accent})
		}
		b.WriteString(ui.Row(w, secili, segs...) + "\n")
		var paylasilan []string
		for _, p := range s.Paylasilanlar {
			switch p {
			case agiris.IstenenAd:
				paylasilan = append(paylasilan, dil.T("görünen ad"))
			case agiris.IstenenAndKimligi:
				paylasilan = append(paylasilan, dil.T("AND kimliği"))
			}
		}
		b.WriteString("    " + ui.S.Muted.Render(strings.Join(paylasilan, " · ")) + "\n")
		if m.wgUnutulecek == s.Alan {
			b.WriteString(wgUyari(ui.KindWarning, dil.F("%s unutulsun mu?", s.Alan), olcu))
			b.WriteString(ui.S.Muted.Render(ui.Wrap(dil.T("Bu bilgisayardaki kaydı ve hatırlamayı siler. Sitedeki hesabın silinmez; ona yeniden AND ile girebilirsin."), olcu)) + "\n")
			b.WriteString(ui.S.Key.Render("e") + ui.S.Muted.Render(dil.T(" ile onayla, ")) + ui.S.Key.Render("esc") + ui.S.Muted.Render(dil.T(" ile vazgeç.")) + "\n")
		}
		if secili {
			son = satirNo() - 1
		}
	}
	return b.String(), ilk, son
}

// wgGorunurTut, sekmede seçili satırın (ilk..son) görünür kalmasını sağlar.
func (m *appModel) wgGorunurTut(ilk, son int) {
	h := m.settingsVP.Height
	if h <= 0 || ilk < 0 {
		return
	}
	if son >= m.settingsVP.YOffset+h {
		m.settingsVP.SetYOffset(son - h + 1)
	}
	if ilk < m.settingsVP.YOffset {
		m.settingsVP.SetYOffset(ilk)
	}
}

// webGirisIpuclari, sekmenin alt satırındaki kısayollardır.
func (m appModel) webGirisIpuclari(sekme, geri ui.Hint) []ui.Hint {
	switch {
	case WebGiris == nil:
		return []ui.Hint{sekme, geri}
	case m.wgUnutulecek != "":
		return []ui.Hint{ui.H("e", dil.T("unut")), ui.H("esc", dil.T("vazgeç"))}
	case m.wgKodFormu:
		return []ui.Hint{ui.H("tab", dil.T("sonraki alan")), ui.H("enter", dil.T("giriş yap")), ui.H("esc", dil.T("iptal"))}
	}
	h := []ui.Hint{ui.H("↑↓", dil.T("seç")), ui.H("space", dil.T("aç/kapat"))}
	if m.settingsIdx >= wgSabitSatir {
		h = append(h, ui.H("u", dil.T("unut")))
	}
	return append(h, sekme, geri)
}
