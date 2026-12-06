package tui

// hesap_sekmesi.go — Ayarlar › Hesap: görünen ad, kimlik ve bu cihaz; şifre
// değiştirme (yanlış denemelerde masaüstüyle ortak bekletme, bkz.
// hesap.Bekletme) ve hesabın "Bilgisayardan bağla" ile verildiği ya da
// alındığı cihazların listesi. Cihaz ekleme ekranı (eşleme kodu, onay)
// yalnızca masaüstü ve mobil arayüzdedir.

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/pluginui"
	"github.com/lucian95511/and/ui"
)

// settingsHesap, Ayarlar'daki Hesap sekmesinin sırasıdır.
const settingsHesap = 6

// Sekmenin ilk satırı şifre değiştirmedir; ardından cihazlar gelir.
const hsSabitSatir = 1

// Şifre formunun alanları.
const (
	hsEski = iota
	hsYeni
	hsTekrar
)

// hsSifreFormuAc, şifre değiştirme formunu boş alanlarla açar.
func (m *appModel) hsSifreFormuAc() tea.Cmd {
	if len(m.hsGirdiler) == 0 {
		for _, yt := range []string{dil.T("mevcut şifre"), dil.T("yeni şifre"), dil.T("yeni şifre (tekrar)")} {
			in := textinput.New()
			in.Placeholder = yt
			in.EchoMode, in.EchoCharacter = textinput.EchoPassword, '•'
			in.CharLimit = 256
			styleInput(&in)
			m.hsGirdiler = append(m.hsGirdiler, in)
		}
	}
	m.hsSifreFormu, m.hsNot = true, ""
	return m.hsAlanlariBosalt()
}

// hsAlanlariBosalt, alanları boşaltır ve imleci ilk alana koyar.
func (m *appModel) hsAlanlariBosalt() tea.Cmd {
	for i := range m.hsGirdiler {
		m.hsGirdiler[i].SetValue("")
		m.hsGirdiler[i].Blur()
	}
	m.hsOdak = hsEski
	return m.hsGirdiler[hsEski].Focus()
}

func (m *appModel) hsSifreFormuKapat() {
	m.hsSifreFormu = false
	for i := range m.hsGirdiler {
		m.hsGirdiler[i].SetValue("")
		m.hsGirdiler[i].Blur()
	}
}

// hesapSekmeTusu, sekmenin tuşlarıdır (sekme değiştirme ve esc dışında).
func (m *appModel) hesapSekmeTusu(msg tea.KeyMsg) tea.Cmd {
	cihazlar := hesap.CihazlarOku(m.dataDir)
	switch msg.String() {
	case "up", "k":
		if m.settingsIdx > 0 {
			m.settingsIdx--
		}
	case "down", "j":
		if m.settingsIdx < hsSabitSatir+len(cihazlar)-1 {
			m.settingsIdx++
		}
	case " ", "enter":
		if m.settingsIdx == 0 {
			return m.hsSifreFormuAc()
		}
	case "u", "x":
		if i := m.settingsIdx - hsSabitSatir; i >= 0 && i < len(cihazlar) {
			m.hsKaldirilacak = cihazlar[i].ID
			m.hsNot = ""
		}
	}
	return nil
}

// handleHesapFormKey, şifre formu ya da cihaz kaldırma onayı açıkken
// tuşları alır (şifrede yazılan h/l sekme değiştirmesin).
func (m appModel) handleHesapFormKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		m.quitting = true
		return m, tea.Quit
	}
	if m.hsKaldirilacak != "" {
		switch msg.String() {
		case "e", "y":
			id := m.hsKaldirilacak
			m.hsKaldirilacak = ""
			ad := id
			for _, c := range hesap.CihazlarOku(m.dataDir) {
				if c.ID == id {
					ad = pluginui.Safe(c.Ad)
				}
			}
			if err := hesap.CihazSil(m.dataDir, id); err != nil {
				m.hsNot, m.hsNotHata = dil.T("Bu cihaz listede yok."), true
			} else {
				m.hsNot, m.hsNotHata = dil.F("%s listeden kaldırıldı", ad), false
				m.settingsIdx = max(0, min(m.settingsIdx, hsSabitSatir+len(hesap.CihazlarOku(m.dataDir))-1))
			}
		case "esc", "h", "n", "q":
			m.hsKaldirilacak = ""
		}
		m.syncSettingsVP()
		return m, nil
	}

	var cmd tea.Cmd
	odakla := func(i int) {
		m.hsGirdiler[m.hsOdak].Blur()
		m.hsOdak = i
		cmd = m.hsGirdiler[i].Focus()
	}
	switch msg.String() {
	case "esc":
		m.hsSifreFormuKapat()
	case "tab", "down":
		odakla((m.hsOdak + 1) % len(m.hsGirdiler))
	case "shift+tab", "up":
		odakla((m.hsOdak + len(m.hsGirdiler) - 1) % len(m.hsGirdiler))
	case "enter":
		if m.hsOdak < hsTekrar {
			odakla(m.hsOdak + 1)
			break
		}
		cmd = m.hsSifreDegistir()
	default:
		m.hsGirdiler[m.hsOdak], cmd = m.hsGirdiler[m.hsOdak].Update(msg)
	}
	m.syncSettingsVP()
	return m, cmd
}

// hsSifreDegistir, kimlik dosyasını mevcut şifreyle açıp yeni şifreyle
// yeniden kaydeder (masaüstündeki Ayarlar › Hesap ile aynı kurallar).
// Hata olursa form açık kalır, alanlar boşalır.
func (m *appModel) hsSifreDegistir() tea.Cmd {
	eski, yeni, tekrar := m.hsGirdiler[hsEski].Value(), m.hsGirdiler[hsYeni].Value(), m.hsGirdiler[hsTekrar].Value()
	hata := func(metin string) tea.Cmd {
		m.hsNot, m.hsNotHata = metin, true
		return m.hsAlanlariBosalt()
	}
	bek := hesap.YeniBekletme(m.dataDir)
	if err := bek.Denetle(); err != nil {
		return hata(err.Error())
	}
	ad := ""
	if m.identity != nil {
		ad = m.identity.Name()
	}
	if err := hesap.YeniSifreDenetle(yeni, tekrar, ad); err != nil {
		return hata(err.Error())
	}
	if yeni == eski {
		return hata(dil.T("yeni şifre mevcut şifreyle aynı"))
	}
	if _, err := hesap.SifreDegistir(filepath.Join(m.dataDir, "identity.dat"), eski, yeni, ad); err != nil {
		if errors.Is(err, stdcrypto.ErrWrongPassphrase) {
			mesaj := dil.T("mevcut şifre yanlış")
			if k := bek.Hata(); k > 0 {
				mesaj += " — " + (&hesap.BekleHatasi{Kalan: k}).Error()
			}
			return hata(mesaj)
		}
		return hata(err.Error())
	}
	bek.Sifirla()
	m.hsSifreFormuKapat()
	m.hsNot, m.hsNotHata = dil.T("Şifren değişti. Bu cihazda artık yeni şifrenle açarsın."), false
	return nil
}

// hesapSekmesi, sekmenin içeriğidir; seçili satırın ilk ve son satır
// numarası da döner (görünür tutmak için).
func (m appModel) hesapSekmesi(w int) (string, int, int) {
	olcu := ui.Measure(w)
	var b strings.Builder
	ilk, son := -1, -1
	satirNo := func() int { return strings.Count(b.String(), "\n") }
	soluk := func(metin string, girinti string) {
		for _, s := range strings.Split(ui.Wrap(metin, max(olcu-len(girinti), 10)), "\n") {
			b.WriteString(girinti + ui.S.Muted.Render(s) + "\n")
		}
	}

	if m.hsNot != "" {
		tur := ui.KindSuccess
		if m.hsNotHata {
			tur = ui.KindError
		}
		b.WriteString(wgUyari(tur, m.hsNot, olcu) + "\n")
	}

	b.WriteString(ui.Section(dil.T("Hesap")) + "\n")
	ad, kimlik := "", ""
	if m.identity != nil {
		ad, kimlik = m.identity.Name(), KisaKimlik(m.identity)
	}
	if ad == "" {
		ad = dil.T("(henüz bilinmiyor)")
	}
	etiketW := etiketGenisligi(12, "Görünen ad", "Kimlik", "Bu cihaz")
	b.WriteString("  " + ui.KV(etiketW, dil.T("Görünen ad"), ad) + "\n")
	b.WriteString("  " + ui.KV(etiketW, dil.T("Kimlik"), kimlik) + "\n")
	b.WriteString("  " + ui.KV(etiketW, dil.T("Bu cihaz"), hesap.CihazAdi()) + "\n\n")

	secili := m.settingsIdx == 0
	if secili {
		ilk = satirNo()
	}
	b.WriteString(ui.Row(w, secili, ui.T(dil.T("Şifreyi değiştir")), ui.M("  enter")) + "\n")
	if secili {
		soluk(dil.T("Şifre yalnızca bu cihazdaki kimlik dosyasını korur; diğer cihazlarındaki şifreler değişmez. Çok sayıda yanlış denemeden sonra yeni deneme bir süre bekletilir."), "    ")
	}
	if m.hsSifreFormu {
		alanW := etiketGenisligi(14, "Mevcut şifre", "Yeni şifre", "Yeni şifre (tekrar)")
		yeni, tekrar := m.hsGirdiler[hsYeni].Value(), m.hsGirdiler[hsTekrar].Value()
		b.WriteString("    " + ui.KV(alanW, dil.T("Mevcut şifre"), m.hsGirdiler[hsEski].View()) + "\n")
		b.WriteString("    " + ui.KV(alanW, dil.T("Yeni şifre"), m.hsGirdiler[hsYeni].View()) + "  " + sifreGucuGostergesi(yeni) + "\n")
		b.WriteString("    " + ui.KV(alanW, dil.T("Yeni şifre (tekrar)"), m.hsGirdiler[hsTekrar].View()) + "  " + eslesmeDurumu(yeni, tekrar) + "\n")
	}
	if secili {
		son = satirNo() - 1
	}

	b.WriteString("\n" + ui.Section(dil.T("Cihazlar")) + "\n")
	b.WriteString(ui.S.Muted.Render(ui.Wrap(dil.T("Bu hesabı başka bir cihaza (ör. telefonuna) almak için masaüstü arayüzünü aç (and --masaustu) ve Ayarlar › Hesap › Cihaz ekle'yi kullan; terminal arayüzünde bu ekran yok."), olcu)) + "\n")
	cihazlar := hesap.CihazlarOku(m.dataDir)
	if len(cihazlar) == 0 {
		b.WriteString(ui.S.Subtle.Render("  "+dil.T("Henüz bağlı bir cihaz yok.")) + "\n")
	}
	for i, c := range cihazlar {
		secili := hsSabitSatir+i == m.settingsIdx
		if secili {
			ilk = satirNo()
		}
		yon := dil.T("hesap bu cihaza buradan verildi")
		if c.Yon == hesap.YonBuraya {
			yon = dil.T("hesap buraya bu cihazdan alındı")
		}
		b.WriteString(ui.Row(w, secili, ui.Seg{Text: pluginui.Safe(c.Ad), Bold: true}, ui.M("  "+yon+" · "+dil.Tarih(c.Zaman))) + "\n")
		if m.hsKaldirilacak == c.ID {
			b.WriteString(wgUyari(ui.KindWarning, dil.F("%s listeden kaldırılsın mı?", pluginui.Safe(c.Ad)), olcu))
			b.WriteString(ui.S.Muted.Render(ui.Wrap(dil.T("Yalnızca bu listedeki kayıt silinir; o cihazdaki hesap açık kalır. Bir cihazdaki hesabı orada kimlik dosyasını silerek kapatabilirsin."), olcu)) + "\n")
			b.WriteString(ui.S.Key.Render("e") + ui.S.Muted.Render(dil.T(" ile onayla, ")) + ui.S.Key.Render("esc") + ui.S.Muted.Render(dil.T(" ile vazgeç.")) + "\n")
		}
		if secili {
			son = satirNo() - 1
		}
	}
	return b.String(), ilk, son
}

// hesapIpuclari, sekmenin alt satırındaki kısayollardır.
func (m appModel) hesapIpuclari(sekme, geri ui.Hint) []ui.Hint {
	switch {
	case m.hsKaldirilacak != "":
		return []ui.Hint{ui.H("e", dil.T("kaldır")), ui.H("esc", dil.T("vazgeç"))}
	case m.hsSifreFormu:
		return []ui.Hint{ui.H("tab", dil.T("sonraki alan")), ui.H("enter", dil.T("değiştir")), ui.H("esc", dil.T("iptal"))}
	}
	h := []ui.Hint{ui.H("↑↓", dil.T("seç"))}
	if m.settingsIdx == 0 {
		h = append(h, ui.H("enter", dil.T("şifreyi değiştir")))
	} else {
		h = append(h, ui.H("u", dil.T("listeden kaldır")))
	}
	return append(h, sekme, geri)
}
