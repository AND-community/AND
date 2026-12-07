package tui

// geri_yukle.go — kurtarma koduyla kimlik geri yükleme.
//
// Kayıtta gösterilen kurtarma kodu, kimliği başka bir cihazda ya da şifre
// unutulduğunda geri getirmenin tek yoludur; ama giriş ekranında bu kodu
// girecek bir yer yoktu. Kimlik dosyası kaybolan ya da şifresini unutan
// kullanıcı kimliğini — ve onunla birlikte kimlikten türetilen anahtarla
// şifreli DM geçmişini, moderatörlüğünü, site sayfalarını düzenleme
// hakkını — geri dönüşsüz kaybediyordu. Giriş ekranında ctrl+r artık
// kurtarma kodunu sorar, kimliği yeniden üretir ve bir şifreyle kaydeder.
// Şifresi unutulan eski kimlik dosyası silinmez, kenara alınır.
//
// Kodun sağlama toplamı yoktur: yanlış yazılmış bir hane geçerli ama BAŞKA
// bir kimlik üretir. Bunu yakalamak için her girişte bu cihazda açılan
// kimliğin genel anahtarı (zaten herkese açıktır) kimlik_ozeti.json'a
// yazılır; geri yüklenen kimlik ondan farklıysa kullanıcı uyarılır ve
// ancak ikinci onayla devam edilir.
//
// Kurtarma kodu yalnızca anahtarı üretir; görünen ad ve diğer cihazdaki
// şifre oradaki kimlik dosyasındadır. Kod kabul edilince aynı ağda bu
// hesabın açık olduğu cihaz arka planda aranır (and-kimlik-v1, bkz.
// esle/kimlik.go). Bulunursa ad oradan gelir ve "İki cihazda aynı şifre"
// seçildiğinde yazılan şifre oradan gelen kimlik dosyasıyla denetlenir
// (tekrarı sorulmaz; yanlış denemeler girişteki sayaçla ortaktır).
// Aranırken şifre sorulmaz. Bulunamazsa önce bir uyarı çıkar (ctrl+r
// yeniden arar); şifre ancak bilgisayar olmadan devam edilirse (enter)
// sorulur. O zaman ad bu cihazdaki özetten ya da AND açılınca ağdaki kendi konu
// ve yanıtlarından öğrenilir (bkz. hesap.AdOgren); "aynı şifre" ise
// denetlenemez: o şifre güç kuralı gelmeden belirlenmiş olabileceğinden
// yalnızca en az 8 karakter ve tekrarı aranır (bkz.
// hesap.VarOlanSifreDenetle). "İki cihazda farklı şifre" bu cihaz için güç
// kuralına uyan yeni bir şifredir.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/ui"
)

const kimlikOzetiDosyasi = "kimlik_ozeti.json"

// kimlikAramaSuresi, kod kabul edildikten sonra diğer cihazın en çok ne
// kadar arandığıdır (keşif ve aktarım birlikte).
const kimlikAramaSuresi = 8 * time.Second

// kimlikAl, kurtarma kodundan üretilen kimliğin açık olduğu aynı ağdaki
// cihazı arar ve ondan paketi alır. Testlerde değiştirilir.
var kimlikAl = func(ctx context.Context, anahtar ed25519.PrivateKey) (esle.Paket, error) {
	return esle.KimlikAl(ctx, anahtar, esle.KimlikArama{})
}

// restoreUzakMsg, diğer cihaz aramasının sonucudur.
type restoreUzakMsg struct {
	arama int
	paket esle.Paket
	err   error
}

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
		return m.geriYuklemeFormu(id).uzakAra()
	}
	var cmd tea.Cmd
	m.restoreCode, cmd = m.restoreCode.Update(msg)
	return m, cmd
}

// geriYuklemeFormu, kodu çözülen kimlik için ad ve şifre formunu kurar.
func (m loginModel) geriYuklemeFormu(id *stdcrypto.Identity) loginModel {
	ozet := kimlikOzetiOku(m.dataDir)
	m.restoreID, m.restoreConfirmed, m.restoreAd, m.restoreAyni = id, false, "", false
	m.restoreUzak, m.restoreUzakDurum, m.restoreSecildi, m.restoreBilgisayarsiz = nil, "", false, false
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

// uzakAra, hesabın açık olduğu aynı ağdaki cihazı arayan komutu başlatır;
// önceki aramanın sonucu gelirse yok sayılır.
func (m loginModel) uzakAra() (tea.Model, tea.Cmd) {
	m.restoreArama++
	m.restoreUzak, m.restoreUzakDurum, m.restoreBilgisayarsiz = nil, "araniyor", false
	no, anahtar, al := m.restoreArama, m.restoreID.PrivateKey(), kimlikAl
	return m, func() tea.Msg {
		ctx, iptal := context.WithTimeout(context.Background(), kimlikAramaSuresi)
		defer iptal()
		p, err := al(ctx, anahtar)
		return restoreUzakMsg{arama: no, paket: p, err: err}
	}
}

// uzakSonucu, diğer cihaz aramasının sonucunu forma uygular. Bulunduysa ad
// oradan gelir ve kullanıcı seçime dokunmadıysa "aynı şifre" seçilir.
func (m loginModel) uzakSonucu(msg restoreUzakMsg) loginModel {
	if m.stage != stageRestoreForm || msg.arama != m.restoreArama {
		return m
	}
	if msg.err != nil {
		m.restoreUzakDurum = "yok"
		return m
	}
	p := msg.paket
	m.restoreUzak, m.restoreUzakDurum = &p, "bulundu"
	if ad := gecerliAd(p.Ad); ad != "" {
		m.restoreAd = ad
	}
	if !m.restoreSecildi {
		m.restoreAyni = true
	}
	if m.tekrarGizli() && m.restoreFocus == geriTekrar {
		m.restoreFocus = geriSifre
		m = m.restoreRefocus()
	}
	return m
}

// sifreSoruluyor: diğer cihaz aranırken ve bulunamadı uyarısı açıkken
// şifre sorulmaz.
func (m loginModel) sifreSoruluyor() bool {
	return m.restoreUzakDurum != "araniyor" && (m.restoreUzakDurum != "yok" || m.restoreBilgisayarsiz)
}

// tekrarGizli: diğer cihazdan gelen hesapla denetlenen şifrenin tekrarı
// sorulmaz.
func (m loginModel) tekrarGizli() bool {
	return m.restoreAyni && m.restoreUzak != nil
}

// gecerliAd, diğer cihazdan gelen görünen adı denetler; geçersizse boş
// döner.
func gecerliAd(ad string) string {
	ad = strings.TrimSpace(ad)
	if ad == "" || utf8.RuneCountInString(ad) > 32 || strings.ContainsFunc(ad, unicode.IsControl) {
		return ""
	}
	return ad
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
	// Sıra yukarıdan aşağı: seçenek → şifre → tekrar → seçenek (tekrar
	// gizliyse atlanır).
	sonraki := map[int]int{geriSecim: geriSifre, geriSifre: geriTekrar, geriTekrar: geriSecim}
	onceki := map[int]int{geriSecim: geriTekrar, geriSifre: geriSecim, geriTekrar: geriSifre}
	if m.tekrarGizli() {
		sonraki[geriSifre], onceki[geriSecim] = geriSecim, geriSifre
	}
	switch msg.String() {
	case "esc":
		m.err = nil
		m.stage = stageRestoreCode
		return m, nil
	case "ctrl+r":
		if m.restoreUzakDurum == "yok" {
			m.err = nil
			return m.uzakAra()
		}
		return m, nil
	}
	if !m.sifreSoruluyor() {
		// Aranırken şifre sorulmaz; bulunamadı uyarısında enter bilgisayar
		// olmadan devam eder.
		if msg.String() == "enter" && m.restoreUzakDurum == "yok" {
			m.restoreBilgisayarsiz, m.restoreFocus, m.err = true, geriSifre, nil
			return m.restoreRefocus(), nil
		}
		return m, nil
	}
	switch msg.String() {
	case "tab", "down":
		m.restoreFocus = sonraki[m.restoreFocus]
		return m.restoreRefocus(), nil
	case "shift+tab", "up":
		m.restoreFocus = onceki[m.restoreFocus]
		return m.restoreRefocus(), nil
	case "enter":
		switch {
		case m.restoreFocus == geriSecim:
			m.restoreFocus = geriSifre
			return m.restoreRefocus(), nil
		case m.restoreFocus == geriSifre && !m.tekrarGizli():
			m.restoreFocus = geriTekrar
			return m.restoreRefocus(), nil
		}
		return m.geriYukle()
	}
	if m.restoreFocus == geriSecim {
		switch msg.String() {
		case " ", "left", "right", "h", "l":
			m.restoreAyni = !m.restoreAyni
			m.restoreSecildi = true
			m.err = nil
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.restoreInputs[m.restoreFocus], cmd = m.restoreInputs[m.restoreFocus].Update(msg)
	return m, cmd
}

// geriYukle, geri üretilen kimliği seçilen şifreyle kaydeder. Bu cihazda
// bir kimlik dosyası varsa (şifresi unutulmuş olan) silinmez, önce kenara
// alınır; kayıt başarısız olursa yerine geri konur.
func (m loginModel) geriYukle() (tea.Model, tea.Cmd) {
	if m.restoreUzakDurum == "araniyor" {
		m.err = errors.New(dil.T("diğer cihaz hâlâ aranıyor; birkaç saniye bekle"))
		return m, nil
	}
	ad := strings.TrimSpace(m.restoreAd)
	sifre := m.restoreInputs[geriSifre].Value()
	tekrar := m.restoreInputs[geriTekrar].Value()
	id := m.restoreID
	if m.tekrarGizli() {
		acilan, err := m.uzakSifreDenetle(sifre)
		if err != nil {
			m.err, m.restoreFocus = err, geriSifre
			m.restoreInputs[geriSifre].SetValue("")
			return m.restoreRefocus(), nil
		}
		id = acilan
	} else {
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
	}
	if m.eslesme == eslesmeFarkli && !m.restoreConfirmed {
		m.restoreConfirmed = true
		m.err = errors.New(dil.T("bu kod, bu cihazda son açılan kimlikten farklı bir kimlik üretiyor; kodu düzeltmek için esc, yine de devam etmek için tekrar enter"))
		return m, nil
	}

	if ad != "" && id.Name() == "" {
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
	if m.restoreUzak != nil && m.dataDir != "" {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		_ = hesap.CihazEkle(m.dataDir, hesap.Cihaz{ID: hex.EncodeToString(b), Ad: m.restoreUzak.Gonderen, Zaman: time.Now(), Yon: hesap.YonBuraya})
	}
	m.identity, m.passphrase = id, sifre
	m.err = nil
	m.stage = stageDone
	return m, tea.Quit
}

// uzakSifreDenetle, yazılan şifreyi diğer cihazdan gelen kimlik dosyasıyla
// açar. Yanlış denemeler girişteki sayaçla ortaktır (bkz. hesap.Bekletme).
func (m loginModel) uzakSifreDenetle(sifre string) (*stdcrypto.Identity, error) {
	if sifre == "" {
		return nil, hesap.SifreBos
	}
	bek := m.bekletme()
	if bek != nil {
		if err := bek.Denetle(); err != nil {
			return nil, err
		}
	}
	acilan, err := stdcrypto.DecryptIdentity(m.restoreUzak.Kimlik, sifre)
	if errors.Is(err, stdcrypto.ErrWrongPassphrase) {
		mesaj := dil.T("şifre yanlış: diğer cihazda AND'ı açarken kullandığın şifreyi yaz")
		if bek != nil {
			if k := bek.Hata(); k > 0 {
				mesaj += " — " + (&hesap.BekleHatasi{Kalan: k}).Error()
			}
		}
		return nil, errors.New(mesaj)
	}
	if err != nil || !bytes.Equal(acilan.PublicKey(), m.restoreID.PublicKey()) {
		return nil, errors.New(dil.T("Gelen hesap okunamadı."))
	}
	if bek != nil {
		bek.Sifirla()
	}
	return acilan, nil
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
	ust := ui.S.Muted.Render(dil.T("Kimlik")+"  ") + ui.S.Bold.Render(kisaKimlik(m.restoreID)) + "\n" + durum
	if m.restoreAd != "" {
		ust = ui.S.Muted.Render(dil.T("Ad")+"      ") + ui.S.Bold.Render(m.restoreAd) + "\n" + ust
	}
	sar := func(s string) string { return ui.Wrap(s, girisKartW-2) }
	switch m.restoreUzakDurum {
	case "araniyor":
		ust += "\n" + ui.Notice(ui.KindPending, sar(dil.T("Aynı ağda bu hesabın açık olduğu cihaz aranıyor…")))
	case "bulundu":
		ust += "\n" + ui.Notice(ui.KindSuccess, sar(fmt.Sprintf(dil.T("Adın ve hesabın %s cihazından alındı."), m.restoreUzak.Gonderen)))
	case "yok":
		ust += "\n" + ui.Notice(ui.KindWarning, sar(dil.T("Hesabın açık olduğu cihaz bulunamadı.")))
	}
	baslik := dil.T("Adın ve şifren")
	aciklama := dil.T("Kimliğin kurtarma kodundan yeniden üretildi. Adın, hesabın açık olduğu diğer cihazından alınır; şifre için birini seç.")
	switch {
	case m.restoreUzakDurum == "araniyor":
		// Aranırken şifre sorulmaz.
		return m.ekran(-1, baslik, aciklama, ust, ui.H("esc", dil.T("koda dön")))
	case m.restoreUzakDurum == "yok" && !m.restoreBilgisayarsiz:
		// Bulunamadı uyarısı: önce yeniden aramak önerilir; şifre ancak
		// bilgisayar olmadan devam edilirse sorulur.
		madde := func(s string) string {
			satirlar := strings.Split(ui.Wrap(s, girisKartW-2), "\n")
			return ui.S.Muted.Render("• ") + strings.Join(satirlar, "\n  ")
		}
		govde := ust + "\n\n" +
			madde(dil.T("Bilgisayarında AND açık olmalı (şifrenle giriş yapılmış).")) + "\n" +
			madde(dil.T("İki cihaz aynı Wi-Fi'a bağlı olmalı.")) + "\n" +
			madde(dil.T("Bilgisayardaki AND güncel olmalı; eski sürümler hesabı veremez.")) + "\n" +
			madde(dil.T("Bilgisayarın güvenlik duvarı AND için izin sorarsa izin ver.")) + "\n\n" +
			yardimci(ui.S.Muted.Render(ui.Wrap(dil.T("Bilgisayar olmadan devam edersen adın ağdaki konu ve yanıtlarından öğrenilir; şifren diğer cihazla karşılaştırılamaz."), girisKartW)))
		return m.ekran(-1, baslik, aciklama, govde,
			ui.H("ctrl+r", dil.T("yeniden ara")), ui.H("enter", dil.T("bilgisayar olmadan devam")), ui.H("esc", dil.T("koda dön")))
	}
	if m.restoreAd == "" {
		ust += "\n" + yardimci(ui.S.Muted.Render(ui.Wrap(dil.T("Görünen adın, AND açılınca ağdaki konu ve yanıtlarından alınır."), girisKartW)))
	}
	etiket, not := dil.T("Şifre"), dil.T("Bu cihaz için yeni bir şifre belirle; diğer cihazdaki şifren değişmez.")
	switch {
	case m.tekrarGizli():
		etiket, not = dil.T("Diğer cihazdaki şifren"), dil.T("Şifren, diğer cihazdan gelen hesapla denetlenir; yanlışsa kabul edilmez.")
	case m.restoreAyni:
		etiket, not = dil.T("Diğer cihazdaki şifren"), dil.T("Bu cihaz şifreni diğer cihazla karşılaştıramaz; dikkatli yaz. Güç kuralı aranmaz, en az 8 karakter yeter.")
	}
	govde := ust + "\n\n" + m.restoreSecenekleri() + "\n" + yardimci(ui.S.Muted.Render(ui.Wrap(not, girisKartW))) + "\n\n"
	if m.tekrarGizli() {
		govde += alan(girisKartW, etiket, "", m.restoreInputs[geriSifre], m.restoreFocus == geriSifre)
	} else {
		govde += alan(girisKartW, etiket, sifreGucuGostergesi(sifre), m.restoreInputs[geriSifre], m.restoreFocus == geriSifre) + "\n\n" +
			alan(girisKartW, dil.T("Şifre (tekrar)"), eslesmeDurumu(sifre, tekrar), m.restoreInputs[geriTekrar], m.restoreFocus == geriTekrar)
	}
	ipuclari := []ui.Hint{ui.H("tab ↑↓", dil.T("alanlar arası"))}
	if m.restoreFocus == geriSecim {
		ipuclari = append(ipuclari, ui.H("space", dil.T("seç")))
	}
	ipuclari = append(ipuclari, ui.H("enter", dil.T("kaydet")))
	if m.restoreUzakDurum == "yok" {
		ipuclari = append(ipuclari, ui.H("ctrl+r", dil.T("yeniden ara")))
	}
	ipuclari = append(ipuclari, ui.H("esc", dil.T("koda dön")))
	return m.ekran(-1, baslik, aciklama, govde, ipuclari...)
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
	return satir(m.restoreAyni, dil.T("İki cihazda aynı şifre")) + "\n" +
		satir(!m.restoreAyni, dil.T("İki cihazda farklı şifre"))
}
