package tui

// geri_yukle.go — kurtarma koduyla kimlik geri yükleme.
//
// Kayıtta gösterilen kurtarma kodu, kimliği başka bir cihazda ya da şifre
// unutulduğunda geri getirmenin tek yoludur; ama giriş ekranında bu kodu
// girecek bir yer yoktu. Kimlik dosyası kaybolan ya da şifresini unutan
// kullanıcı kimliğini — ve onunla birlikte kimlikten türetilen anahtarla
// şifreli DM geçmişini, moderatörlüğünü, site sayfalarını düzenleme
// hakkını — geri dönüşsüz kaybediyordu. Giriş ekranında ctrl+r artık
// kurtarma kodunu sorar, kimliği yeniden üretir ve yeni bir şifreyle
// kaydeder. Şifresi unutulan eski kimlik dosyası silinmez, kenara alınır.
//
// Kodun sağlama toplamı yoktur: yanlış yazılmış bir hane geçerli ama BAŞKA
// bir kimlik üretir. Bunu yakalamak için her girişte bu cihazda açılan
// kimliğin genel anahtarı (zaten herkese açıktır) kimlik_ozeti.json'a
// yazılır; geri yüklenen kimlik ondan farklıysa kullanıcı uyarılır ve
// ancak ikinci onayla devam edilir.
//
// Görünen ad sorulmaz: kod bu cihazda daha önce açılan kimliği üretiyorsa
// ad özetten alınır; yeni bir cihazda kimlik adsız kaydedilir ve AND
// açılınca adı ağdaki kendi konu ve yanıtlarından öğrenilir (bkz.
// hesap.AdOgren).
//
// Şifre için iki seçenek vardır: bu cihaz için güç kuralına uyan yeni bir
// şifre (varsayılan) ya da diğer cihazda zaten kullanılan şifre. İkincisi
// kural gelmeden belirlenmiş olabileceğinden ve bu cihaz onu diğer cihazla
// karşılaştıramadığından yalnızca en az 8 karakter ve tekrarı aranır (bkz.
// hesap.VarOlanSifreDenetle).

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/ui"
)

const kimlikOzetiDosyasi = "kimlik_ozeti.json"

// Geri yükleme formunun odak yerleri: iki şifre alanı (restoreInputs'taki
// sıraları) ve üstlerindeki şifre seçeneği satırı.
const (
	geriSifre = iota
	geriTekrar
	geriSecim
)

// kimlikOzeti, bu cihazda en son açılan kimliğin şifresiz özetidir:
// yalnızca genel anahtar ve görünen ad — ikisi de her konu ve mesajla
// zaten herkese yayılır.
type kimlikOzeti struct {
	GenelAnahtar string `json:"genel_anahtar"`
	Ad           string `json:"ad,omitempty"`
}

func (o *kimlikOzeti) ayniMi(id *stdcrypto.Identity) bool {
	return o != nil && id != nil && o.GenelAnahtar == hex.EncodeToString(id.PublicKey())
}

func kimlikOzetiOku(dataDir string) *kimlikOzeti {
	if dataDir == "" {
		return nil
	}
	veri, err := os.ReadFile(filepath.Join(dataDir, kimlikOzetiDosyasi))
	if err != nil {
		return nil
	}
	var o kimlikOzeti
	if json.Unmarshal(veri, &o) != nil || o.GenelAnahtar == "" {
		return nil
	}
	return &o
}

func kimlikOzetiYaz(dataDir string, id *stdcrypto.Identity) {
	if dataDir == "" || id == nil {
		return
	}
	veri, err := json.Marshal(kimlikOzeti{GenelAnahtar: hex.EncodeToString(id.PublicKey()), Ad: id.Name()})
	if err != nil {
		return
	}
	_ = dosya.AtomikYaz(filepath.Join(dataDir, kimlikOzetiDosyasi), veri, 0o600)
}

// kimlikEslesmesi, geri yüklenen kimliğin bu cihazda son açılan kimlikle
// karşılaştırmasıdır.
type kimlikEslesmesi int

const (
	eslesmeBilinmiyor kimlikEslesmesi = iota // bu cihazda özet yok (yeni cihaz)
	eslesmeAyni
	eslesmeFarkli
)

// geriYuklemeyiAc, kurtarma kodunun sorulduğu aşamaya geçer.
func (m loginModel) geriYuklemeyiAc() (tea.Model, tea.Cmd) {
	in := textinput.New()
	in.Placeholder = "XXXXXXXX-XXXXXXXX-XXXXXXXX-XXXXXXXX"
	in.CharLimit = 400 // eski sürümlerin 24 kelimelik kodu da sığsın
	in.Width = girisKartW - 4
	styleInput(&in)
	m.restoreCode = in
	m.err = nil
	m.stage = stageRestoreCode
	return m, m.restoreCode.Focus()
}

func (m loginModel) updateRestoreCode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.err = nil
		m.stage = stageForm
		return m, nil
	case "enter":
		id, err := stdcrypto.RestoreFromRecovery(m.restoreCode.Value())
		if err != nil {
			m.err = errors.New(dil.T("kurtarma kodu geçersiz: 32 haneli kodun tamamını ya da 12 kelimeyi eksiksiz yaz"))
			return m, nil
		}
		return m.geriYuklemeFormu(id), nil
	}
	var cmd tea.Cmd
	m.restoreCode, cmd = m.restoreCode.Update(msg)
	return m, cmd
}

// geriYuklemeFormu, kodu çözülen kimlik için yeni şifre formunu kurar.
func (m loginModel) geriYuklemeFormu(id *stdcrypto.Identity) loginModel {
	ozet := kimlikOzetiOku(m.dataDir)
	m.restoreID, m.restoreConfirmed, m.restoreAd, m.restoreAyni = id, false, "", false
	m.eslesme = eslesmeBilinmiyor
	if ozet != nil {
		m.eslesme = eslesmeFarkli
		if ozet.ayniMi(id) {
			m.eslesme, m.restoreAd = eslesmeAyni, ozet.Ad
		}
	}

	sifre := textinput.New()
	sifre.Placeholder = dil.T("şifre")
	sifre.EchoMode, sifre.EchoCharacter = textinput.EchoPassword, '•'
	sifre.Width = girisKartW - 4
	tekrar := textinput.New()
	tekrar.Placeholder = dil.T("şifre (tekrar)")
	tekrar.EchoMode, tekrar.EchoCharacter = textinput.EchoPassword, '•'
	tekrar.Width = girisKartW - 4
	m.restoreInputs = []textinput.Model{sifre, tekrar}
	for i := range m.restoreInputs {
		styleInput(&m.restoreInputs[i])
	}
	m.restoreFocus = geriSifre
	m.err = nil
	m.stage = stageRestoreForm
	return m.restoreRefocus()
}

func (m loginModel) restoreRefocus() loginModel {
	for i := range m.restoreInputs {
		if i == m.restoreFocus {
			m.restoreInputs[i].Focus()
		} else {
			m.restoreInputs[i].Blur()
		}
	}
	return m
}

func (m loginModel) updateRestoreForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.err = nil
		m.stage = stageRestoreCode
		return m, nil
	case "tab", "down":
		// Sıra yukarıdan aşağı: seçenek → şifre → tekrar → seçenek.
		m.restoreFocus = map[int]int{geriSecim: geriSifre, geriSifre: geriTekrar, geriTekrar: geriSecim}[m.restoreFocus]
		return m.restoreRefocus(), nil
	case "shift+tab", "up":
		m.restoreFocus = map[int]int{geriSecim: geriTekrar, geriSifre: geriSecim, geriTekrar: geriSifre}[m.restoreFocus]
		return m.restoreRefocus(), nil
	case "enter":
		switch m.restoreFocus {
		case geriSecim:
			m.restoreFocus = geriSifre
			return m.restoreRefocus(), nil
		case geriSifre:
			m.restoreFocus = geriTekrar
			return m.restoreRefocus(), nil
		}
		return m.geriYukle()
	}
	if m.restoreFocus == geriSecim {
		switch msg.String() {
		case " ", "left", "right", "h", "l":
			m.restoreAyni = !m.restoreAyni
			m.err = nil
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.restoreInputs[m.restoreFocus], cmd = m.restoreInputs[m.restoreFocus].Update(msg)
	return m, cmd
}

// geriYukle, geri üretilen kimliği yeni şifreyle kaydeder. Bu cihazda bir
// kimlik dosyası varsa (şifresi unutulmuş olan) silinmez, önce kenara
// alınır; kayıt başarısız olursa yerine geri konur.
func (m loginModel) geriYukle() (tea.Model, tea.Cmd) {
	ad := strings.TrimSpace(m.restoreAd)
	sifre := m.restoreInputs[geriSifre].Value()
	tekrar := m.restoreInputs[geriTekrar].Value()
	denetle := func() error { return hesap.YeniSifreDenetle(sifre, tekrar, ad) }
	if m.restoreAyni {
		denetle = func() error { return hesap.VarOlanSifreDenetle(sifre, tekrar) }
	}
	if err := denetle(); err != nil {
		m.err, m.restoreFocus = err, geriSifre
		if err == hesap.SifreEslesmiyor {
			m.restoreInputs[geriTekrar].SetValue("")
			m.restoreFocus = geriTekrar
		}
		return m.restoreRefocus(), nil
	}
	if m.eslesme == eslesmeFarkli && !m.restoreConfirmed {
		m.restoreConfirmed = true
		m.err = errors.New(dil.T("bu kod, bu cihazda son açılan kimlikten farklı bir kimlik üretiyor; kodu düzeltmek için esc, yine de devam etmek için tekrar enter"))
		return m, nil
	}

	id := m.restoreID
	if ad != "" {
		id.SetName(ad)
	}
	eski := ""
	if _, err := os.Stat(m.path); err == nil {
		k, err := dosya.KenaraAl(m.path, "eski")
		if err != nil {
			m.err = fmt.Errorf(dil.T("eski kimlik dosyası kenara alınamadı: %w"), err)
			return m, nil
		}
		eski = k
	}
	if err := id.SaveEncrypted(m.path, sifre); err != nil {
		if eski != "" {
			_ = os.Rename(eski, m.path)
		}
		m.err = fmt.Errorf(dil.T("kimlik kaydedilemedi: %w"), err)
		return m, nil
	}
	m.identity, m.passphrase = id, sifre
	m.err = nil
	m.stage = stageDone
	return m, tea.Quit
}

// kisaKimlik, kimliğin Peer ID'sinin karşılaştırmaya yetecek kısaltmasıdır
// (Ayarlar → Bilgi'de tamamı görünür).
func kisaKimlik(id *stdcrypto.Identity) string {
	anahtar := hex.EncodeToString(id.PublicKey())
	pid, err := moderation.AuthorKeyToPeerID(anahtar)
	if err != nil {
		return anahtar[:16]
	}
	s := pid.String()
	if len(s) > 26 {
		return s[:12] + "…" + s[len(s)-12:]
	}
	return s
}

func (m loginModel) viewRestoreCode() string {
	govde := alan(girisKartW, dil.T("Kurtarma kodu"), "", m.restoreCode, true)
	if !m.register {
		govde += "\n\n" + ui.Notice(ui.KindInfo, dil.T("Bu cihazdaki kimlik dosyası silinmez; yanına yedek olarak alınır."))
	}
	return m.ekran(-1, dil.T("Kimliğini geri yükle"),
		dil.T("Kimliğini oluştururken kaydettiğin kurtarma kodunu yaz. Tire ve boşluk önemsiz; eski sürümlerin 12 kelimelik kodu da olur."),
		govde, ui.H("enter", dil.T("devam")), ui.H("esc", dil.T("geri")))
}

func (m loginModel) viewRestoreForm() string {
	var durum string
	switch m.eslesme {
	case eslesmeAyni:
		durum = ui.Notice(ui.KindSuccess, dil.T("bu cihazda son açılan kimlikle aynı"))
	case eslesmeFarkli:
		durum = ui.Notice(ui.KindWarning, dil.T("bu cihazda son açılan kimlikten farklı"))
	default:
		durum = ui.Notice(ui.KindInfo, dil.T("eski Peer ID'nle aynı mı, kontrol et"))
	}
	sifre, tekrar := m.restoreInputs[geriSifre].Value(), m.restoreInputs[geriTekrar].Value()
	// Ad sorulmaz: bu cihazda biliniyorsa gösterilir, yoksa ağdan öğrenilir.
	ust := ui.S.Muted.Render(dil.T("Kimlik")+"  ") + ui.S.Bold.Render(kisaKimlik(m.restoreID)) + "\n" + durum
	if m.restoreAd != "" {
		ust = ui.S.Muted.Render(dil.T("Ad")+"      ") + ui.S.Bold.Render(m.restoreAd) + "\n" + ust
	} else {
		ust += "\n" + yardimci(ui.S.Muted.Render(ui.Wrap(dil.T("Görünen adın, AND açılınca ağdaki konu ve yanıtlarından alınır."), girisKartW)))
	}
	etiket, not := dil.T("Şifre"), dil.T("Diğer cihazdaki şifren değişmez.")
	if m.restoreAyni {
		etiket, not = dil.T("Diğer cihazdaki şifren"), dil.T("Bu cihaz şifreni diğer cihazla karşılaştıramaz; dikkatli yaz. Güç kuralı aranmaz, en az 8 karakter yeter.")
	}
	govde := ust + "\n\n" + m.restoreSecenekleri() + "\n" + yardimci(ui.S.Muted.Render(ui.Wrap(not, girisKartW))) + "\n\n" +
		alan(girisKartW, etiket, sifreGucuGostergesi(sifre), m.restoreInputs[geriSifre], m.restoreFocus == geriSifre) + "\n\n" +
		alan(girisKartW, dil.T("Şifre (tekrar)"), eslesmeDurumu(sifre, tekrar), m.restoreInputs[geriTekrar], m.restoreFocus == geriTekrar)
	ipuclari := []ui.Hint{ui.H("tab ↑↓", dil.T("alanlar arası"))}
	if m.restoreFocus == geriSecim {
		ipuclari = append(ipuclari, ui.H("space", dil.T("seç")))
	}
	ipuclari = append(ipuclari, ui.H("enter", dil.T("kaydet")), ui.H("esc", dil.T("koda dön")))
	return m.ekran(-1, dil.T("Yeni şifre belirle"),
		dil.T("Kimliğin kurtarma kodundan yeniden üretildi; bu cihazda kullanacağın şifreyi belirle."), govde, ipuclari...)
}

// restoreSecenekleri, şifre seçeneğinin iki satırıdır: seçili olan ● ile
// işaretlenir, satır odaktayken seçili olan vurgulanır.
func (m loginModel) restoreSecenekleri() string {
	satir := func(secili bool, metin string) string {
		isaret := ui.C("○ ", ui.P.Subtle)
		if secili {
			isaret = ui.C("● ", colorAccent)
		}
		return ui.Row(girisKartW, m.restoreFocus == geriSecim && secili, isaret, ui.T(metin))
	}
	return satir(m.restoreAyni, dil.T("Diğer cihazımdaki şifreyi kullan")) + "\n" +
		satir(!m.restoreAyni, dil.T("Bu cihaz için yeni şifre belirle"))
}
