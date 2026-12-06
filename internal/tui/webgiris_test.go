package tui

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	agiris "github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/internal/webgiris"
)

func bosPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// ornekSiteler, Bağlı siteler listesinde görünen iki kayıttır (adlar her
// dilin ekranında görünür; Türkçe harf taşımaz).
func ornekSiteler(t *testing.T, dir string) {
	t.Helper()
	simdi := time.Now().UTC()
	siteler := []webgiris.SiteKaydi{
		{Alan: "kitapevi.com", Koken: "https://kitapevi.com", Ad: "Kitap Evi", Ilk: simdi.Add(-72 * time.Hour), Son: simdi.Add(-2 * time.Hour),
			Istenenler: []string{"ad"}, Paylasilanlar: []string{"ad"}, Hatirla: true},
		{Alan: "kodcu.dev", Koken: "https://kodcu.dev", Ad: "Kodcu", Ilk: simdi.Add(-240 * time.Hour), Son: simdi.Add(-50 * time.Hour),
			Istenenler: []string{"ad", "and_kimligi"}, Paylasilanlar: []string{"ad", "and_kimligi"}},
	}
	veri, _ := json.Marshal(siteler)
	if err := os.WriteFile(filepath.Join(dir, "giris_siteler.json"), veri, 0o600); err != nil {
		t.Fatal(err)
	}
}

// webGirisle, paket değişkeni WebGiris'e bir servis atar (test bitince
// eskisi geri gelir). baslat ise köprü boş bir portta dinler.
func webGirisle(t *testing.T, m appModel, baslat bool) *webgiris.Servis {
	t.Helper()
	dir := t.TempDir()
	ornekSiteler(t, dir)
	s, err := webgiris.Yeni(dir, "test", bosPort(t), bosPort(t), bosPort(t))
	if err != nil {
		t.Fatal(err)
	}
	s.KimlikAyarla(m.identity)
	if baslat {
		ctx, iptal := context.WithCancel(context.Background())
		t.Cleanup(iptal)
		if err := s.Baslat(ctx); err != nil {
			t.Fatal(err)
		}
	}
	eski := WebGiris
	WebGiris = s
	t.Cleanup(func() { WebGiris = eski })
	return s
}

// kopruyeIstek, köprüye tarayıcı gibi bir giriş isteği yapar; yanıt
// gövdesi kanaldan gelir.
func kopruyeIstek(t *testing.T, s *webgiris.Servis, ist agiris.Istek) chan map[string]string {
	t.Helper()
	b, _ := json.Marshal(ist)
	r, _ := http.NewRequest("POST", "http://127.0.0.1:"+strconv.Itoa(s.Port())+"/giris/v1", bytes.NewReader(b))
	r.Header.Set("Origin", ist.Koken)
	r.Header.Set("Content-Type", "application/json")
	y, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	c := make(chan map[string]string, 1)
	go func() {
		defer y.Body.Close()
		var m map[string]string
		veri, _ := io.ReadAll(y.Body)
		json.Unmarshal(veri, &m)
		c <- m
	}()
	return c
}

// tusKorumasiz, onay ekranının açılış korumasını test boyunca kapatır.
func tusKorumasiz(t *testing.T) {
	eski := wgTusKorumasi
	wgTusKorumasi = 0
	t.Cleanup(func() { wgTusKorumasi = eski })
}

// olayiAl, servisin bir sonraki olayını arayüzün dinleyicisiyle alır.
func olayiAl(t *testing.T, s *webgiris.Servis) tea.Msg {
	t.Helper()
	c := make(chan tea.Msg, 1)
	go func() { c <- webGirisDinle(s)() }()
	select {
	case msg := <-c:
		return msg
	case <-time.After(5 * time.Second):
		t.Fatal("AND ile Giriş olayı gelmedi")
		return nil
	}
}

func tusla(t *testing.T, m appModel, tuslar ...string) appModel {
	t.Helper()
	for _, k := range tuslar {
		var msg tea.KeyMsg
		switch k {
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case " ":
			msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		mm, _ := m.Update(msg)
		m = mm.(appModel)
	}
	return m
}

func yanitBekle(t *testing.T, c chan map[string]string) map[string]string {
	t.Helper()
	select {
	case y := <-c:
		return y
	case <-time.After(5 * time.Second):
		t.Fatal("köprü yanıt vermedi")
		return nil
	}
}

// TestWebGiris_OnayEkrani: bir site giriş isteyince onay ekranı açılır
// (site, kod, paylaşılacaklar); boşluk seçili kutuyu değiştirir (zorunlu
// olanı değil), e onaylar: site seçilenlerle bir giriş belgesi alır ve
// ekran önceki yere döner.
func TestWebGiris_OnayEkrani(t *testing.T) {
	tusKorumasiz(t)
	m := dilTestModeli(t, 100, 30)
	s := webGirisle(t, m, true)
	ist, _ := agiris.IstekUret("https://ornek.com", "", "Örnek Site", []string{"ad", "and_kimligi"}, []string{"ad"}, time.Now())
	yanit := kopruyeIstek(t, s, ist)

	mm, cmd := m.Update(olayiAl(t, s))
	m = mm.(appModel)
	if cmd == nil {
		t.Fatal("olaydan sonra dinleyici yeniden kurulmalı")
	}
	if m.screen != screenWebGiris {
		t.Fatalf("onay ekranı açılmadı (ekran %d)", m.screen)
	}
	duz := ansi.Strip(m.View())
	for _, beklenen := range []string{"ornek.com hesap açmak istiyor", "Örnek Site", ist.Kod, "Paylaşılacaklar", "Görünen ad", "alice", "AND kimliğin", "site zorunlu tutuyor", "Bu siteyi hatırla"} {
		if !strings.Contains(duz, beklenen) {
			t.Fatalf("onay ekranında %q yok:\n%s", beklenen, duz)
		}
	}

	// Ad zorunlu: boşluk onu kaldırmaz. AND kimliği varsayılan kapalı; boşluk açar.
	m = tusla(t, m, " ")
	if !m.wgOnay.ad {
		t.Fatal("zorunlu ad boşlukla kaldırılmamalı")
	}
	m = tusla(t, m, "down", " ")
	if !m.wgOnay.kimlik {
		t.Fatal("boşluk AND kimliğini seçmeliydi")
	}

	m = tusla(t, m, "e")
	y := yanitBekle(t, yanit)
	if y["belge"] == "" {
		t.Fatalf("onaydan sonra belge gelmedi: %v", y)
	}
	yuk, err := agiris.Ayristir(y["belge"])
	if err != nil {
		t.Fatal(err)
	}
	if yuk.Name != "alice" || yuk.AndID == "" || yuk.Aud != "https://ornek.com" {
		t.Fatalf("belge seçilenleri taşımıyor: %+v", yuk)
	}
	if m.screen != screenMenu || m.wgOnay != nil {
		t.Fatalf("onaydan sonra ana menüye dönülmeli (ekran %d)", m.screen)
	}
	if len(s.Siteler()) != 3 {
		t.Fatalf("site kaydedilmedi: %v", s.Siteler())
	}
}

// TestWebGiris_Ret: h (ve esc) isteği reddeder; site "reddedildi" alır.
func TestWebGiris_Ret(t *testing.T) {
	tusKorumasiz(t)
	for _, tus := range []string{"h", "esc"} {
		m := dilTestModeli(t, 100, 30)
		m.screen = screenSettings
		s := webGirisle(t, m, true)
		ist, _ := agiris.IstekUret("https://ornek.com", "", "", []string{"ad"}, nil, time.Now())
		yanit := kopruyeIstek(t, s, ist)
		mm, _ := m.Update(olayiAl(t, s))
		m = tusla(t, mm.(appModel), tus)
		if y := yanitBekle(t, yanit); y["hata"] != "reddedildi" {
			t.Fatalf("%s: ret yanıtı bekleniyordu: %v", tus, y)
		}
		if m.screen != screenSettings || m.wgOnay != nil {
			t.Fatalf("%s: retten sonra önceki ekrana (Ayarlar) dönülmeli (ekran %d)", tus, m.screen)
		}
	}
}

// TestWebGiris_TusKorumasi: ekran açılır açılmaz basılan tuş (ör. sohbette
// yazılan "e") kararı vermez; koruma süresi geçince verir.
func TestWebGiris_TusKorumasi(t *testing.T) {
	m := dilTestModeli(t, 100, 30)
	s := webGirisle(t, m, true)
	ist, _ := agiris.IstekUret("https://ornek.com", "", "", []string{"ad"}, nil, time.Now())
	yanit := kopruyeIstek(t, s, ist)
	mm, _ := m.Update(olayiAl(t, s))
	m = tusla(t, mm.(appModel), "e", "h", "esc")
	if m.screen != screenWebGiris || len(s.Bekleyenler()) != 1 {
		t.Fatal("açılıştan hemen sonraki tuşlar karar vermemeli")
	}
	m.wgOnay.acilis = time.Now().Add(-wgTusKorumasi)
	m = tusla(t, m, "e")
	if y := yanitBekle(t, yanit); y["belge"] == "" {
		t.Fatalf("koruma geçince e onaylamalı: %v", y)
	}
}

// TestWebGiris_OnceYerelUyarisi: daha önce tarayıcının doğruladığı yoldan
// girilmiş bir siteye bağlantı yoluyla (and:// ya da kod) istek gelince ekran
// sert uyarır; "adres çubuğunda … yazıyor" kutusu işaretlenmeden e onaylamaz
// (onay açık kalır, ne yapılacağı söylenir), işaretlenince onaylar.
func TestWebGiris_OnceYerelUyarisi(t *testing.T) {
	tusKorumasiz(t)
	m := dilTestModeli(t, 100, 40)
	var h http.Handler
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.ServeHTTP(w, r) }))
	t.Cleanup(site.Close)
	h, err := agiris.Isleyici(agiris.Ayar{Koken: site.URL, Ad: "Yerel Site", Istenenler: []string{agiris.IstenenAd}, Gelistirici: true,
		GirisYapildi: func(http.ResponseWriter, *http.Request, agiris.Kullanici) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.Post(site.URL+"/and-giris/baslat", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	var b struct {
		Istek agiris.Istek `json:"istek"`
	}
	json.NewDecoder(r.Body).Decode(&b)
	r.Body.Close()

	dir := t.TempDir()
	simdi := time.Now().UTC()
	kayit, _ := json.Marshal([]webgiris.SiteKaydi{{Alan: b.Istek.Alan, Koken: site.URL, Ilk: simdi, Son: simdi,
		Istenenler: []string{"ad"}, Paylasilanlar: []string{"ad"}, Yerel: true}})
	if err := os.WriteFile(filepath.Join(dir, "giris_siteler.json"), kayit, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := webgiris.Yeni(dir, "test", bosPort(t), bosPort(t), bosPort(t))
	if err != nil {
		t.Fatal(err)
	}
	s.KimlikAyarla(m.identity)
	if err := s.AyarlarKaydet(webgiris.Ayarlar{Acik: true, Gelistirici: true}); err != nil {
		t.Fatal(err)
	}
	eski := WebGiris
	WebGiris = s
	t.Cleanup(func() { WebGiris = eski })

	hata := make(chan error, 1)
	go func() {
		hata <- s.BaglantiAc(context.Background(), "and://giris?site="+url.QueryEscape(site.URL)+"&kod="+url.QueryEscape(b.Istek.Kod))
	}()
	mm, _ := m.Update(olayiAl(t, s))
	m = mm.(appModel)
	host := strings.TrimPrefix(site.URL, "http://")
	duz := ansi.Strip(m.View())
	for _, beklenen := range []string{"adres doğrulanamadı", "Tarayıcımın adres çubuğunda " + host + " yazıyor"} {
		if !strings.Contains(duz, beklenen) {
			t.Fatalf("onay ekranında %q yok:\n%s", beklenen, duz)
		}
	}

	m = tusla(t, m, "e")
	if m.screen != screenWebGiris || len(s.Bekleyenler()) != 1 {
		t.Fatal("adres işaretlenmeden e onaylamamalı")
	}
	if duz := ansi.Strip(m.View()); !strings.Contains(duz, "önce adres çubuğuna bakıp kutuyu işaretle") {
		t.Fatalf("ne yapılacağı söylenmeli:\n%s", duz)
	}

	m = tusla(t, m, " ", "e")
	select {
	case err := <-hata:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("işaretlenip onaylanan giriş bitmedi")
	}
	if m.screen != screenMenu || len(s.Bekleyenler()) != 0 {
		t.Fatalf("onaydan sonra ana menüye dönülmeli (ekran %d)", m.screen)
	}
}

// TestWebGiris_KuyrukVeIptal: ikinci istek ilkinin kararını bekler; site
// vazgeçince (iptal olayı) açık onay kapanır ve sıradaki açılır.
func TestWebGiris_KuyrukVeIptal(t *testing.T) {
	m := dilTestModeli(t, 100, 30)
	birinci, _ := agiris.IstekUret("https://bir.com", "", "", []string{"ad"}, nil, time.Now())
	ikinci, _ := agiris.IstekUret("https://iki.com", "", "", []string{"ad"}, nil, time.Now())
	mm, _ := m.Update(webGirisOlayMsg{webgiris.Olay{Onay: &webgiris.Onay{ID: "a", Istek: birinci, Kanal: agiris.KanalYerel, Ilk: true}}})
	mm, _ = mm.Update(webGirisOlayMsg{webgiris.Olay{Onay: &webgiris.Onay{ID: "b", Istek: ikinci, Kanal: agiris.KanalBaglanti}}})
	m = mm.(appModel)
	duz := ansi.Strip(m.View())
	if !strings.Contains(duz, "bir.com hesap açmak istiyor") || !strings.Contains(duz, "1 istek daha bekliyor") {
		t.Fatalf("ilk istek ve bekleyen sayısı görünmeli:\n%s", duz)
	}
	mm, _ = m.Update(webGirisOlayMsg{webgiris.Olay{Iptal: "a"}})
	m = mm.(appModel)
	duz = ansi.Strip(m.View())
	if !strings.Contains(duz, "iki.com giriş yapmak istiyor") || !strings.Contains(duz, "sayfadaki kod bununla aynıysa") {
		t.Fatalf("iptalden sonra sıradaki (and:// ile gelen) istek açılmalı:\n%s", duz)
	}
	if strings.Contains(duz, "Bu siteyi hatırla") {
		t.Fatal("and:// ile gelen istekte hatırlama seçeneği olmamalı")
	}
	mm, _ = m.Update(webGirisOlayMsg{webgiris.Olay{Iptal: "b"}})
	if m = mm.(appModel); m.screen != screenMenu {
		t.Fatalf("son onay kapanınca ana menüye dönülmeli (ekran %d)", m.screen)
	}
}

// TestWebGiris_Bildirim: girişin sonucu ana menünün altında görünür.
func TestWebGiris_Bildirim(t *testing.T) {
	m := dilTestModeli(t, 100, 30)
	mm, _ := m.Update(webGirisOlayMsg{webgiris.Olay{Bildirim: "ornek.com: sitenin keşif belgesi geçersiz", Hata: true}})
	if duz := ansi.Strip(mm.(appModel).View()); !strings.Contains(duz, "sitenin keşif belgesi geçersiz") {
		t.Fatalf("bildirim ana menüde görünmeli:\n%s", duz)
	}
}

func webGirisSekmesiAc(t *testing.T, m appModel) appModel {
	t.Helper()
	m.screen = screenSettings
	m.settingsTab, m.settingsIdx = settingsWebGiris, 0
	m.syncSettingsVP()
	return m
}

// TestAyarlar_WebGirisSekmesi: sekme AND ile Giriş'i ve geliştirici kipini
// açıp kapatır, Bağlı siteleri gösterir; u + e bir siteyi unutur.
func TestAyarlar_WebGirisSekmesi(t *testing.T) {
	m := dilTestModeli(t, 100, 40)
	s := webGirisle(t, m, false)
	m = webGirisSekmesiAc(t, m)
	duz := ansi.Strip(m.View())
	for _, beklenen := range []string{"Web siteleriyle giriş", "AND ile Giriş", "Geliştirici kipi", "Kodla giriş", "Bağlı siteler", "Kitap Evi", "kitapevi.com", "hatırlanıyor", "Kodcu", "AND kimliği"} {
		if !strings.Contains(duz, beklenen) {
			t.Fatalf("sekmede %q yok:\n%s", beklenen, duz)
		}
	}

	m = tusla(t, m, " ")
	if s.Ayarlar().Acik {
		t.Fatal("boşluk AND ile Giriş'i kapatmalıydı")
	}
	m = tusla(t, m, " ", "down", " ")
	if a := s.Ayarlar(); !a.Acik || !a.Gelistirici {
		t.Fatalf("ayarlar yanlış: %+v", a)
	}

	// Kodla giriş satırından sonra siteler gelir (son girişe göre).
	m = tusla(t, m, "down", "down", "u")
	if duz := ansi.Strip(m.View()); !strings.Contains(duz, "kitapevi.com unutulsun mu?") {
		t.Fatalf("unutma onayı sorulmalı:\n%s", duz)
	}
	m = tusla(t, m, "e")
	if len(s.Siteler()) != 1 || s.Siteler()[0].Alan != "kodcu.dev" {
		t.Fatalf("site unutulmadı: %v", s.Siteler())
	}
	if duz := ansi.Strip(m.View()); strings.Contains(duz, "Kitap Evi") {
		t.Fatalf("unutulan site listede kalmamalı:\n%s", duz)
	}
	// esc onayı kapatır, siteye dokunmaz.
	m = tusla(t, m, "u", "esc")
	if len(s.Siteler()) != 1 || m.screen != screenSettings {
		t.Fatal("esc unutmadan vazgeçmeli")
	}
}

// TestAyarlar_KodlaGiris: enter adres ve kod alanlarını açar; yazılan h/l
// sekme değiştirmez; geçersiz kod hemen söylenir, geçerli olanla giriş arka
// planda başlar.
func TestAyarlar_KodlaGiris(t *testing.T) {
	m := dilTestModeli(t, 100, 40)
	webGirisle(t, m, false)
	m = webGirisSekmesiAc(t, m)
	m = tusla(t, m, "down", "down", "enter")
	if !m.wgKodFormu {
		t.Fatal("enter Kodla giriş formunu açmalıydı")
	}
	m = tusla(t, m, "h", "l", ".", "c", "o", "m", "enter", "a", "b", "c", "enter")
	if m.settingsTab != settingsWebGiris {
		t.Fatal("formda yazılan h/l sekme değiştirmemeli")
	}
	if got := m.wgAdres.Value(); got != "hl.com" {
		t.Fatalf("adres %q", got)
	}
	if duz := ansi.Strip(m.View()); !strings.Contains(duz, "kod geçersiz") {
		t.Fatalf("geçersiz kod söylenmeli:\n%s", duz)
	}
	m.wgKod.SetValue("k7q4m2xd")
	mm, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = mm.(appModel)
	if cmd == nil || m.wgKodFormu {
		t.Fatal("geçerli kodla giriş başlamalı ve form kapanmalı")
	}
	if duz := ansi.Strip(m.View()); !strings.Contains(duz, "Siteyle bağlantı kuruluyor") {
		t.Fatalf("bağlanılıyor bildirimi yok:\n%s", duz)
	}
	if m.wgAdres.Value() != "" || m.wgKod.Value() != "" {
		t.Fatal("başlayan girişten sonra alanlar boşalmalı")
	}
}

// TestAyarlar_WebGirisYok: servis yoksa sekme yalnızca bunu söyler.
func TestAyarlar_WebGirisYok(t *testing.T) {
	eski := WebGiris
	WebGiris = nil
	t.Cleanup(func() { WebGiris = eski })
	m := webGirisSekmesiAc(t, dilTestModeli(t, 100, 30))
	m = tusla(t, m, " ", "enter", "u")
	if duz := ansi.Strip(m.View()); !strings.Contains(duz, "AND ile Giriş bu AND'da yok") {
		t.Fatalf("servis yokken bilgi gösterilmeli:\n%s", duz)
	}
}

// TestAyarlar_WebGirisSemaKancasi: AND ile Giriş açılıp kapanınca and://
// kaydı da güncellenir (geliştirici kipi kayda dokunmaz).
func TestAyarlar_WebGirisSemaKancasi(t *testing.T) {
	var cagrilar []bool
	eski := WebGirisSema
	WebGirisSema = func(acik bool) { cagrilar = append(cagrilar, acik) }
	t.Cleanup(func() { WebGirisSema = eski })
	m := dilTestModeli(t, 100, 40)
	webGirisle(t, m, false)
	m = webGirisSekmesiAc(t, m)
	m = tusla(t, m, " ", " ", "down", " ")
	if len(cagrilar) != 2 || cagrilar[0] || !cagrilar[1] {
		t.Fatalf("and:// kancası kapat/aç için çağrılmalıydı: %v", cagrilar)
	}
}
