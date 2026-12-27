package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	agiris "github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/dil/diltest"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/webgiris"
	"github.com/lucian95511/and/pluginapi"
)

// ozelAdlar, çevrilmeyen özel adlardır (eklenti ve tema adları). Denetlenen
// ekranlarda şu an böyle bir ad yok.
var ozelAdlar []string

// ekranDokumDegiskeni bir dizinse TestEkranlarHerDilde çizdiği ekranları
// oraya düz metin olarak yazar (gözle denetim için):
//
//	AND_EKRAN_DOKUM=/tmp/ekranlar go test ./internal/tui -run HerDilde
const ekranDokumDegiskeni = "AND_EKRAN_DOKUM"

func dilTestModeli(t *testing.T, w, h int) appModel {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName("alice")
	plugins := []pluginmgr.Plugin{
		{Manifest: pluginapi.Manifest{Name: "ozel_chat", Label: "Özel Chat", Version: "2.1.0", Author: "AND",
			Description: "Eşlerle doğrudan mesajlaş, dosya gönder ve gelen dosya isteklerini onayla",
			Permissions: []string{pluginapi.IzinDM, pluginapi.IzinDosya}},
			ExePath: "and-plugin-ozel_chat.exe", Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "gazetez", Label: "Gazetez", Version: "1.0.1", Author: "AND",
			Description: "Okurların kaleminden günlük dijital gazete — bugünün sayısı, okur mektupları ve arşiv",
			Permissions: []string{pluginapi.IzinForum}},
			ExePath: "and-plugin-gazetez.exe", Enabled: false},
		{Manifest: pluginapi.Manifest{Name: "admin", Label: "Yönetici Paneli", Version: "4.2.0", Author: "AND",
			Category:    pluginapi.KategoriYonetim,
			Description: "Konu yönetimi, ban listesi, moderasyon geçmişi ve moderatör atama (kurucu/moderatör yetkisi gerekir)",
			Permissions: []string{pluginapi.IzinModerasyon}},
			ExePath: "and-plugin-admin.exe", Enabled: true},
	}
	m := newAppModel(context.Background(), id, nil, plugins, "127.0.0.1:1", nil, nil, t.TempDir(), nil, nil)
	mm, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return mm.(appModel)
}

// dilEkranlari, denetlenen ekranlardır: ad → çizilmiş ekran.
func dilEkranlari(t *testing.T, w, h int) map[string]string {
	t.Helper()
	boyut := tea.WindowSizeMsg{Width: w, Height: h}
	ekranlar := map[string]string{}
	// Ayarlar › Eklentiler'deki VS Code bağlantısı satırı da denetlensin.
	hariciyle(t, &sahteHarici{})

	m := dilTestModeli(t, w, h)
	// Ayarlar › Web siteleriyle giriş ve onay ekranı da denetlensin.
	webGirisle(t, m, false)
	for i, oge := range m.menuItems {
		m.menuIndex = i
		ekranlar["ana_"+strings.ReplaceAll(strings.ToLower(oge), " ", "_")] = m.View()
	}
	m.menuIndex = 0

	m.screen = screenSettings
	for sekme := range settingsTabSayisi {
		m.settingsTab, m.settingsIdx = sekme, 0
		m.syncSettingsVP()
		ekranlar["ayarlar_"+string(rune('0'+sekme))] = m.View()
	}

	m.screen = screenHakkinda
	for sekme := range hakkindaSekmeSayisi {
		m.hakkindaTab = sekme
		m.hakkindaSekmesiAc()
		ekranlar["hakkinda_"+string(rune('0'+sekme))] = m.View()
	}
	m.screen = screenKurallar
	m.syncKurallarVP()
	ekranlar["kurallar"] = m.View()

	fm := newForumModel(context.Background(), nil, m.identity, nil, m.dataDir, nil, nil)
	f, _ := fm.Update(boyut)
	ekranlar["forum_kategoriler"] = f.View()

	// İki onay: ilki (geliştirici kipinde, tarayıcıdan) açık, ikincisi sırada.
	m.screen = screenMenu
	ist, _ := agiris.IstekUret("http://localhost:8080", "", "Kitap Evi", []string{agiris.IstenenAd, agiris.IstenenAndKimligi}, []string{agiris.IstenenAd}, time.Now())
	ist2, _ := agiris.IstekUret("https://kodcu.dev", "", "", []string{agiris.IstenenAd}, nil, time.Now())
	om, _ := m.Update(webGirisOlayMsg{webgiris.Olay{Onay: &webgiris.Onay{ID: "a", Istek: ist, Kanal: agiris.KanalYerel, Ilk: true, Gelistirici: true}}})
	om, _ = om.Update(webGirisOlayMsg{webgiris.Olay{Onay: &webgiris.Onay{ID: "b", Istek: ist2, Kanal: agiris.KanalBaglanti}}})
	ekranlar["webgiris_onay"] = om.View()
	om, _ = om.Update(webGirisOlayMsg{webgiris.Olay{Iptal: "a"}})
	ekranlar["webgiris_onay_baglanti"] = om.View()
	om, _ = om.Update(webGirisOlayMsg{webgiris.Olay{Iptal: "b"}})
	// Daha önce tarayıcı doğrulamasıyla girilen siteye bağlantı yoluyla istek:
	// sert uyarı, adres kutusu ve kutu işaretlenmeden onaylama denemesi.
	om, _ = om.Update(webGirisOlayMsg{webgiris.Olay{Onay: &webgiris.Onay{ID: "c", Istek: ist2, Kanal: agiris.KanalBaglanti, OnceYerel: true}}})
	om.(appModel).wgOnay.acilis = time.Now().Add(-wgTusKorumasi)
	om, _ = om.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	ekranlar["webgiris_onay_once_yerel"] = om.View()
	om, _ = om.Update(webGirisOlayMsg{webgiris.Olay{Iptal: "c"}})
	om, _ = om.Update(webGirisOlayMsg{webgiris.Olay{Bildirim: "kodcu.dev", Hata: true}})
	ekranlar["webgiris_bildirim"] = om.View()
	m.screen = screenSettings
	m.settingsTab, m.settingsIdx = settingsWebGiris, 2
	m.wgKodFormuAc()
	m.syncSettingsVP()
	ekranlar["ayarlar_kodla_giris"] = m.View()
	m.wgKodFormu = false
	m.settingsIdx, m.wgUnutulecek = wgSabitSatir+1, "kodcu.dev" // ikinci site (daha eski)
	m.syncSettingsVP()
	ekranlar["ayarlar_unut"] = m.View()
	m.wgUnutulecek = ""

	mm, _ := m.eklentiAc(m.eklentiIndeksi("ozel_chat"), nil)
	ekranlar["izin"] = mm.(appModel).View()

	giris := func(lm loginModel) string {
		g, _ := lm.Update(boyut)
		return g.View()
	}
	ekranlar["giris_kayit"] = giris(newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true))
	ekranlar["giris_kilit"] = giris(newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), false))
	kod := kayitliModel(t)
	ekranlar["giris_kod"] = giris(kod)
	dogrula, _ := kod.goToVerify()
	ekranlar["giris_dogrula"] = giris(dogrula.(loginModel))
	for ad, kayit := range map[string]bool{"kayit": true, "kilit": false} {
		gk, _ := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), kayit).geriYuklemeyiAc()
		ekranlar["giris_geri_kod_"+ad] = giris(gk.(loginModel))
	}
	gid, _ := stdcrypto.GenerateIdentity()
	for ad, e := range map[string]kimlikEslesmesi{"bilinmiyor": eslesmeBilinmiyor, "farkli": eslesmeFarkli} {
		gf := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true).geriYuklemeFormu(gid)
		gf.eslesme = e
		ekranlar["giris_geri_form_"+ad] = giris(gf)
	}
	// Diğer cihaz aranıyor / bulunamadı uyarısı / bulundu.
	for _, durum := range []string{"araniyor", "yok", "bulundu"} {
		gu := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true).geriYuklemeFormu(gid)
		gu.restoreUzakDurum = durum
		if durum == "bulundu" {
			gu.restoreUzak = &esle.Paket{Ad: "Umut", Gonderen: "MASAUSTU"}
			gu.restoreAd, gu.restoreAyni = "Umut", true
		}
		ekranlar["giris_geri_uzak_"+durum] = giris(gu)
	}
	return ekranlar
}

// TestEkranlarHerDilde, ana ekranların her arayüz dilinde tam ekranı
// kapladığını (her satır terminal genişliğinde, satır sayısı yükseklikte)
// ve Türkçe dışındaki dillerde çevrilmemiş metin kalmadığını doğrular.
func TestEkranlarHerDilde(t *testing.T) {
	t.Cleanup(func() { dil.Ayarla(dil.Kaynak) })
	dokum := os.Getenv(ekranDokumDegiskeni)
	denetci := diltest.YeniDenetci(t, ozelAdlar)
	for _, d := range dil.Diller {
		dil.Ayarla(d.Kod)
		for _, sz := range [][2]int{{120, 34}, {100, 30}, {80, 24}} {
			for ad, ekran := range dilEkranlari(t, sz[0], sz[1]) {
				satirlar := strings.Split(ekran, "\n")
				if len(satirlar) != sz[1] {
					t.Errorf("%s %s %dx%d: %d satır; %d beklenirdi", d.Kod, ad, sz[0], sz[1], len(satirlar), sz[1])
				}
				for i, s := range satirlar {
					if g := lipgloss.Width(s); g != sz[0] {
						t.Errorf("%s %s %dx%d: satır %d genişliği %d: %q", d.Kod, ad, sz[0], sz[1], i, g, ansi.Strip(s))
					}
				}
				duz := ansi.Strip(ekran)
				for _, k := range denetci.Kalintilar(d.Kod, duz) {
					t.Errorf("%s %s: %s", d.Kod, ad, k)
				}
				if dokum != "" && sz[0] == 100 {
					yol := filepath.Join(dokum, d.Kod+"_"+ad+".txt")
					if err := os.WriteFile(yol, []byte(duz), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

// TestAyarlarDilSekmesi: Dil sekmesine girince etkin dil seçili gelir;
// enter seçilen dili hemen uygular, kaydeder ve yer tutucuları çevirir.
func TestAyarlarDilSekmesi(t *testing.T) {
	t.Cleanup(func() { dil.Ayarla(dil.Kaynak) })
	m := dilTestModeli(t, 100, 30)
	m.screen = screenSettings
	tus := func(k tea.KeyType) {
		t.Helper()
		mm, _ := m.handleSettingsKey(tea.KeyMsg{Type: k})
		m = mm.(appModel)
	}
	for range 3 { // Bilgi → Eklentiler → Temalar → Dil
		tus(tea.KeyRight)
	}
	if m.settingsTab != 3 || m.dilIdx != dilSirasi(dil.Kaynak) {
		t.Fatalf("Dil sekmesi: sekme %d, seçili dil %d", m.settingsTab, m.dilIdx)
	}
	tus(tea.KeyDown)
	if dil.Etkin() != dil.Kaynak {
		t.Fatal("ok tuşu dili değiştirmemeli; enter değiştirir")
	}
	tus(tea.KeyEnter)
	if dil.Etkin() != "en" || dil.Yukle(m.dataDir) != "en" {
		t.Fatalf("enter İngilizceyi uygulamalı ve kaydetmeli: etkin %q, kayıtlı %q", dil.Etkin(), dil.Yukle(m.dataDir))
	}
	if m.settingsNotice != "Interface language: English" || m.bioInput.Placeholder != "tell others briefly about yourself…" {
		t.Errorf("bildirim %q, yer tutucu %q", m.settingsNotice, m.bioInput.Placeholder)
	}
	if ekran := ansi.Strip(m.View()); !strings.Contains(ekran, "Settings") || !strings.Contains(ekran, "English") {
		t.Error("Ayarlar ekranı yeni dilde çizilmeli")
	}

	// Sekmeden çıkıp dönünce imleç yine etkin dilde olur.
	tus(tea.KeyLeft)
	tus(tea.KeyRight)
	if m.dilIdx != dilSirasi("en") {
		t.Errorf("sekmeye dönünce seçili dil %d; %d beklenirdi", m.dilIdx, dilSirasi("en"))
	}
}

// TestGirisDilDugmesi: giriş ekranında ctrl+l dili sıradakine çevirir,
// kaydeder ve açık formun yer tutucularını yeni dilde kurar.
func TestGirisDilDugmesi(t *testing.T) {
	t.Cleanup(func() { dil.Ayarla(dil.Kaynak) })
	lm := newLoginModel(filepath.Join(t.TempDir(), "identity.dat"), true)
	lm.dataDir = t.TempDir()
	mm, _ := lm.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	lm = mm.(loginModel)
	if dil.Etkin() != "en" || dil.Yukle(lm.dataDir) != "en" {
		t.Fatalf("ctrl+l İngilizceye geçmeli ve kaydetmeli: etkin %q", dil.Etkin())
	}
	if p := lm.inputs[fieldPass].Placeholder; p != "password" {
		t.Errorf("şifre yer tutucusu %q", p)
	}
	if ekran := ansi.Strip(lm.View()); !strings.Contains(ekran, "Create your identity") || !strings.Contains(ekran, "language: English") {
		t.Error("giriş ekranı yeni dilde çizilmeli")
	}
	for range len(dil.Diller) - 1 {
		mm, _ = lm.Update(tea.KeyMsg{Type: tea.KeyF2})
		lm = mm.(loginModel)
	}
	if dil.Etkin() != dil.Kaynak || lm.inputs[fieldPass].Placeholder != "şifre" {
		t.Errorf("bütün diller dolaşılınca Türkçeye dönmeli: %q", dil.Etkin())
	}
}

// Dışarıdan kurulan eklentinin plugin.json'daki kendi çevirileri terminal
// arayüzünde de kullanılır; ad yalnızca gösterimde çevrilir.
func TestEklentininKendiAdCevirisi(t *testing.T) {
	t.Cleanup(func() { dil.Ayarla(dil.Kaynak) })
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	hava := pluginmgr.Plugin{Enabled: true, ExePath: "and-plugin-hava.exe", Manifest: pluginapi.Manifest{
		Name: "hava", Label: "Hava Durumu", Description: "Bugünün havası",
		Translations: map[string]pluginapi.ManifestMetni{"en": {Label: "Weather", Description: "Today's weather"}},
	}}
	m := newAppModel(context.Background(), id, nil, []pluginmgr.Plugin{hava}, "127.0.0.1:1", nil, nil, t.TempDir(), nil, nil)
	mm, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 34})
	m = mm.(appModel)
	for i, pl := range m.pluginByIdx {
		if pl != nil {
			m.menuIndex = i
		}
	}
	for kod, beklenen := range map[string][2]string{"tr": {"Hava Durumu", "Bugünün havası"}, "en": {"Weather", "Today's weather"}} {
		dil.Ayarla(kod)
		ekran := ansi.Strip(m.View())
		if strings.Count(ekran, beklenen[0]) < 2 || !strings.Contains(ekran, beklenen[1]) {
			t.Errorf("%s: ana ekranda %q (menü ve başlık) ve %q yok:\n%s", kod, beklenen[0], beklenen[1], ekran)
		}
		if satir := ansi.Strip(m.eklentiSatiri(100, true, hava)); !strings.Contains(satir, beklenen[0]) || !strings.Contains(satir, beklenen[1]) {
			t.Errorf("%s: ayarlar satırı = %q", kod, satir)
		}
	}
}
