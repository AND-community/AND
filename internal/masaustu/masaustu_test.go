package masaustu

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/arayuz/arayuztest"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/tui"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/ui"
)

// deneme, sunucunun işleyicisini ağ açmadan çağıran bir test istemcisidir.
type deneme struct {
	t     *testing.T
	u     *Uygulama
	cerez *http.Cookie
}

func yeniDeneme(t *testing.T) *deneme {
	t.Helper()
	dir := t.TempDir()
	u, err := yeniUygulama(dir, filepath.Join(dir, "identity.dat"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { u.sv.ln.Close() })
	d := &deneme{t: t, u: u}
	// Tek kullanımlık kodla oturum çerezi alınır.
	w := d.istek(httptest.NewRequest("GET", strings.TrimPrefix(u.sv.acilisAdresi(), "http://"+u.sv.adres), nil))
	if w.Code != http.StatusSeeOther {
		t.Fatalf("açılış kodu: %d", w.Code)
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == cerezAdi {
			d.cerez = c
		}
	}
	if d.cerez == nil || !d.cerez.HttpOnly || d.cerez.SameSite != http.SameSiteStrictMode {
		t.Fatalf("oturum çerezi = %+v", d.cerez)
	}
	return d
}

func (d *deneme) istek(r *http.Request) *httptest.ResponseRecorder {
	if r.Host == "" || r.Host == "example.com" {
		r.Host = d.u.sv.adres
	}
	w := httptest.NewRecorder()
	d.u.sv.srv.Handler.ServeHTTP(w, r)
	return w
}

func (d *deneme) al(yol string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", yol, nil)
	r.AddCookie(d.cerez)
	return d.istek(r)
}

func (d *deneme) gonder(yol string, govde any) *httptest.ResponseRecorder {
	veri, _ := json.Marshal(govde)
	r := httptest.NewRequest("POST", yol, bytes.NewReader(veri))
	r.AddCookie(d.cerez)
	r.Header.Set(istekBasligi, "1")
	r.Header.Set("Content-Type", "application/json")
	return d.istek(r)
}

func jsonCoz(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("JSON değil (%d): %q", w.Code, w.Body.String())
	}
	return m
}

func TestSunucu_Korumalar(t *testing.T) {
	d := yeniDeneme(t)

	// Çerezsiz hiçbir şey (sayfa dahil) sunulmaz.
	if w := d.istek(httptest.NewRequest("GET", "/", nil)); w.Code != http.StatusForbidden {
		t.Errorf("çerezsiz / = %d", w.Code)
	}
	// Açılış kodu yalnızca bir kez geçerlidir.
	if w := d.istek(httptest.NewRequest("GET", "/ac?kod=yanlis", nil)); w.Code != http.StatusForbidden {
		t.Errorf("yanlış kod = %d", w.Code)
	}
	if d.u.sv.acilisKodu != "" {
		t.Error("kullanılan açılış kodu silinmeli")
	}
	// Başka bir Host (DNS yeniden bağlama) reddedilir.
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "kotu.example:80"
	r.AddCookie(d.cerez)
	if w := d.istek(r); w.Code != http.StatusMisdirectedRequest {
		t.Errorf("yabancı Host = %d", w.Code)
	}
	// Başka siteden gelen istek reddedilir.
	r = httptest.NewRequest("GET", "/api/baslangic", nil)
	r.AddCookie(d.cerez)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	if w := d.istek(r); w.Code != http.StatusForbidden {
		t.Errorf("cross-site = %d", w.Code)
	}
	// Durum değiştiren istek X-AND başlığı olmadan ve yabancı kökenle reddedilir.
	r = httptest.NewRequest("POST", "/api/dil", strings.NewReader(`{"kod":"en"}`))
	r.AddCookie(d.cerez)
	if w := d.istek(r); w.Code != http.StatusForbidden {
		t.Errorf("X-AND'sız POST = %d", w.Code)
	}
	r = httptest.NewRequest("POST", "/api/dil", strings.NewReader(`{"kod":"en"}`))
	r.AddCookie(d.cerez)
	r.Header.Set(istekBasligi, "1")
	r.Header.Set("Origin", "https://kotu.example")
	if w := d.istek(r); w.Code != http.StatusForbidden {
		t.Errorf("yabancı Origin = %d", w.Code)
	}

	// Çerezle sayfa sunulur ve güvenlik başlıkları vardır.
	w := d.al("/")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "uygulama.js") {
		t.Fatalf("/ = %d", w.Code)
	}
	csp := w.Header().Get("Content-Security-Policy")
	for _, parca := range []string{"default-src 'none'", "script-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, parca) {
			t.Errorf("CSP'de %q yok: %q", parca, csp)
		}
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("nosniff yok")
	}
}

// Tarayıcı manifest'i varsayılan olarak çerezsiz ister; sunucu her dosyayı
// oturum çereziyle sunduğu için çerezsiz istek 403 alır ve her açılışta
// konsola hata düşer. Bağlantı çerezi yollatmalı (use-credentials), sunucu
// koruması gevşetilmemeli.
func TestSunucu_ManifestCerezleIstenir(t *testing.T) {
	d := yeniDeneme(t)
	if w := d.istek(httptest.NewRequest("GET", "/manifest.json", nil)); w.Code != http.StatusForbidden {
		t.Errorf("çerezsiz manifest = %d, 403 olmalı", w.Code)
	}
	if w := d.al("/manifest.json"); w.Code != http.StatusOK {
		t.Errorf("çerezli manifest = %d", w.Code)
	}
	sayfa := d.al("/").Body.String()
	baglantilar := regexp.MustCompile(`<link[^>]*rel="manifest"[^>]*>`).FindAllString(sayfa, -1)
	if len(baglantilar) == 0 {
		t.Fatal("sayfada manifest bağlantısı yok")
	}
	for _, b := range baglantilar {
		if !strings.Contains(b, `crossorigin="use-credentials"`) {
			t.Errorf("manifest çerezsiz istenir (403): %s", b)
		}
	}
}

func TestSunucu_GovdeSiniri(t *testing.T) {
	d := yeniDeneme(t)
	w := d.gonder("/api/giris", map[string]string{"sifre": strings.Repeat("a", enBuyukGovde+10)})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("büyük gövde = %d", w.Code)
	}
}

func TestGiris_KayitVeDogrulama(t *testing.T) {
	d := yeniDeneme(t)
	if a := jsonCoz(t, d.al("/api/baslangic"))["asama"]; a != asamaKayit {
		t.Fatalf("ilk aşama = %v", a)
	}
	// Denetimler: kısa şifre, eşleşmeyen tekrar, boş ad.
	for _, g := range []map[string]string{
		{"ad": "Ayşe", "sifre": "kisa", "tekrar": "kisa"},
		{"ad": "Ayşe", "sifre": "uzun-bir-sifre", "tekrar": "baska-bir-sifre"},
		{"ad": "  ", "sifre": "uzun-bir-sifre", "tekrar": "uzun-bir-sifre"},
		{"ad": strings.Repeat("a", 33), "sifre": "uzun-bir-sifre", "tekrar": "uzun-bir-sifre"},
	} {
		if w := d.gonder("/api/kayit", g); w.Code != http.StatusBadRequest || jsonCoz(t, w)["hata"] == "" {
			t.Errorf("%v kabul edildi (%d)", g, w.Code)
		}
	}
	w := d.gonder("/api/kayit", map[string]string{"ad": "Ayşe", "sifre": "uzun-bir-sifre", "tekrar": "uzun-bir-sifre"})
	kod, _ := jsonCoz(t, w)["kod"].(string)
	if w.Code != http.StatusOK || kod == "" {
		t.Fatalf("kayıt = %d %q", w.Code, w.Body.String())
	}
	// Kod yeniden istenebilir (sayfa yenilenirse).
	if k := jsonCoz(t, d.al("/api/kayit/kod"))["kod"]; k != kod {
		t.Errorf("kod yeniden = %v", k)
	}
	if w := d.gonder("/api/kayit/dogrula", map[string]string{"kod": "yanlis"}); w.Code != http.StatusBadRequest {
		t.Errorf("yanlış kod = %d", w.Code)
	}
	if kimlikVar(d.u.giris.dosya) {
		t.Fatal("kimlik doğrulamadan önce kaydedilmemeli")
	}
	// Tireler, boşluklar ve büyük/küçük harf önemsizdir.
	if w := d.gonder("/api/kayit/dogrula", map[string]string{"kod": " " + strings.ToLower(strings.ReplaceAll(kod, "-", "")) + " "}); w.Code != http.StatusOK {
		t.Fatalf("doğrulama = %d %s", w.Code, w.Body.String())
	}
	id, err := d.u.Giris()
	if err != nil || id.Name() != "Ayşe" {
		t.Fatalf("Giris = %v, %v", id, err)
	}
	// Kaydedilen kimlik aynı şifreyle açılır.
	acilan, err := stdcrypto.LoadEncrypted(d.u.giris.dosya, "uzun-bir-sifre")
	if err != nil || acilan.Name() != "Ayşe" {
		t.Fatalf("kaydedilen kimlik: %v", err)
	}
	if d.u.giris.sifre != "" || d.u.giris.kimlik != nil {
		t.Error("teslimden sonra şifre ve kimlik bellekte tutulmamalı")
	}
}

func kayitliDeneme(t *testing.T, ad, sifre string) (*deneme, *stdcrypto.Identity) {
	t.Helper()
	dir := t.TempDir()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName(ad)
	yol := filepath.Join(dir, "identity.dat")
	if err := id.SaveEncrypted(yol, sifre); err != nil {
		t.Fatal(err)
	}
	u, err := yeniUygulama(dir, yol)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { u.sv.ln.Close() })
	d := &deneme{t: t, u: u}
	w := d.istek(httptest.NewRequest("GET", strings.TrimPrefix(u.sv.acilisAdresi(), "http://"+u.sv.adres), nil))
	d.cerez = w.Result().Cookies()[0]
	return d, id
}

func TestGiris_SifreIle(t *testing.T) {
	d, id := kayitliDeneme(t, "Ali", "dogru-sifre")
	if a := jsonCoz(t, d.al("/api/baslangic"))["asama"]; a != asamaGiris {
		t.Fatalf("aşama = %v", a)
	}
	if w := d.gonder("/api/giris", map[string]string{"sifre": "yanlis-sifre"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("yanlış şifre = %d", w.Code)
	}
	if w := d.gonder("/api/giris", map[string]string{"sifre": "dogru-sifre"}); w.Code != http.StatusOK {
		t.Fatalf("doğru şifre = %d %s", w.Code, w.Body.String())
	}
	acilan, err := d.u.Giris()
	if err != nil || !bytes.Equal(acilan.PublicKey(), id.PublicKey()) {
		t.Fatalf("Giris = %v", err)
	}
	if a := d.u.giris.durum(); a != asamaBasliyor {
		t.Errorf("girişten sonra aşama = %s", a)
	}
}

func TestGeriYukleme(t *testing.T) {
	d, id := kayitliDeneme(t, "Eski", "unutulan-sifre")
	tui.KimlikOzetiYaz(d.u.dir, id) // bu cihazda daha önce açılmış
	kod := id.RecoveryCode()
	if w := d.gonder("/api/geri-yukleme", map[string]bool{"geri": false}); jsonCoz(t, w)["asama"] != asamaGeriKod {
		t.Fatalf("geri yüklemeye geçilemedi: %s", w.Body.String())
	}
	if w := d.gonder("/api/geri-yukleme/kod", map[string]string{"kod": "gecersiz"}); w.Code != http.StatusBadRequest {
		t.Errorf("geçersiz kod = %d", w.Code)
	}
	w := d.gonder("/api/geri-yukleme/kod", map[string]string{"kod": kod})
	if w.Code != http.StatusOK || jsonCoz(t, w)["asama"] != asamaGeriForm {
		t.Fatalf("kod = %d %s", w.Code, w.Body.String())
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]string{"sifre": "yeni-sifre-123", "tekrar": "yeni-sifre-123"}); w.Code != http.StatusOK {
		t.Fatalf("kaydet = %d %s", w.Code, w.Body.String())
	}
	acilan, err := d.u.Giris()
	if err != nil || !bytes.Equal(acilan.PublicKey(), id.PublicKey()) || acilan.Name() != "Eski" {
		t.Fatalf("geri yüklenen kimlik yanlış (ad özetten gelmeli): %v", err)
	}
	if _, err := stdcrypto.LoadEncrypted(d.u.giris.dosya, "yeni-sifre-123"); err != nil {
		t.Fatalf("yeni şifreyle açılmadı: %v", err)
	}
	// Eski dosya silinmedi, kenara alındı.
	girdiler, _ := os.ReadDir(filepath.Dir(d.u.giris.dosya))
	kenarda := false
	for _, g := range girdiler {
		if strings.HasPrefix(g.Name(), "identity.dat") && g.Name() != "identity.dat" {
			kenarda = true
		}
	}
	if !kenarda {
		t.Error("eski kimlik dosyası kenara alınmalı")
	}
}

func TestGiris_PencereKapaninca(t *testing.T) {
	d := yeniDeneme(t)
	go d.u.bitir()
	if _, err := d.u.Giris(); err != ErrKapandi {
		t.Fatalf("err = %v", err)
	}
}

// cekirdekli, gerçek bir forum ve sohbet deposuyla çalışan bir uygulamadır.
func cekirdekli(t *testing.T, eklentiler ...pluginmgr.Plugin) (*deneme, *forum.Forum) {
	t.Helper()
	d := yeniDeneme(t)
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName("Deniz")
	f, err := forum.New(id, nil, filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{Kimlik: id, Forum: f, Eklentiler: eklentiler}))
	return d, f
}

// TestForum_YerlesikUclarVeSohbetYok: forum sisteme gömülüdür (konu açma,
// okuma, yanıtlama, silme çalışır); genel sohbet uçları yoktur.
func TestForum_YerlesikUclarVeSohbetYok(t *testing.T) {
	d, _ := cekirdekli(t)
	o := jsonCoz(t, d.al("/api/forum"))
	if len(o["kategoriler"].([]any)) == 0 {
		t.Fatalf("özet = %v", o)
	}
	// Konu aç -> oku -> yanıtla -> sil
	w := d.gonder("/api/forum/konu", map[string]string{"kategori": "Genel", "baslik": "Deneme", "metin": "Merhaba [code]x[/code]"})
	if w.Code != http.StatusOK {
		t.Fatalf("konu aç = %d %s", w.Code, w.Body.String())
	}
	id, _ := jsonCoz(t, w)["id"].(string)
	if id == "" {
		t.Fatalf("konu id boş")
	}
	w = d.al("/api/forum/konu?id=" + id)
	if w.Code != http.StatusOK {
		t.Fatalf("konu getir = %d %s", w.Code, w.Body.String())
	}
	if w := d.gonder("/api/forum/yanit", map[string]string{"konu": id, "metin": "İlk yanıt"}); w.Code != http.StatusOK {
		t.Fatalf("yanıt yaz = %d %s", w.Code, w.Body.String())
	}
	if w := d.gonder("/api/forum/sil", map[string]string{"id": id}); w.Code != http.StatusOK {
		t.Fatalf("konu sil = %d %s", w.Code, w.Body.String())
	}
	// Genel sohbet uçları artık yoktur.
	for _, rw := range []*httptest.ResponseRecorder{
		d.al("/api/sohbet"),
		d.gonder("/api/sohbet", map[string]string{"metin": "merhaba"}),
	} {
		if rw.Code != http.StatusNotFound && rw.Code != http.StatusMethodNotAllowed {
			t.Errorf("sohbet ucu yanıt verdi: %d", rw.Code)
		}
	}
}

func TestCekirdekYokken(t *testing.T) {
	d := yeniDeneme(t)
	if w := d.al("/api/forum"); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("çekirdeksiz = %d", w.Code)
	}
}

func TestOlaylar_Akis(t *testing.T) {
	d := yeniDeneme(t)
	ctx, iptal := context.WithCancel(context.Background())
	r := httptest.NewRequest("GET", "/api/olaylar", nil).WithContext(ctx)
	r.AddCookie(d.cerez)
	w := httptest.NewRecorder()
	bitti := make(chan struct{})
	go func() {
		r.Host = d.u.sv.adres
		d.u.sv.srv.Handler.ServeHTTP(w, r)
		close(bitti)
	}()
	for i := 0; !d.u.yayin.baglandiMi(); i++ {
		if i > 200 {
			t.Fatal("abone olunmadı")
		}
		time.Sleep(5 * time.Millisecond)
	}
	d.u.yayin.gonder("hazir", true)
	time.Sleep(50 * time.Millisecond)
	iptal()
	<-bitti
	if !strings.Contains(w.Body.String(), "event: hazir\ndata: true\n\n") {
		t.Fatalf("olay akışı: %q", w.Body.String())
	}
	if !d.u.yayin.terkEdildi(0) {
		t.Error("bağlantı kapanınca terk edilmiş sayılmalı")
	}
}

// TestArayuzMetinleri: metinler.go, uygulama.js'deki t/tf/tb/K metinleriyle
// bire bir aynı olmalı (yoksa metin çevrilmeden görünür ya da kullanılmayan
// bir çeviri kalır).
func TestArayuzMetinleri(t *testing.T) {
	dosyalar, err := fs.Glob(webDosyalari, "web/*.js")
	if err != nil || len(dosyalar) == 0 {
		t.Fatalf("web/*.js bulunamadı: %v", err)
	}
	re := regexp.MustCompile(`\b(?:t|tf|tb|K)\("((?:[^"\\]|\\.)*)"`)
	jsde := map[string]bool{}
	for _, ad := range dosyalar {
		js, err := webDosyalari.ReadFile(ad)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(js), -1) {
			s, err := strconv.Unquote(`"` + m[1] + `"`)
			if err != nil {
				t.Fatalf("%s: %q: %v", ad, m[1], err)
			}
			jsde[s] = true
		}
	}
	listede := map[string]bool{}
	for _, s := range arayuzKaynaklari {
		listede[s] = true
		if !jsde[s] {
			t.Errorf("metinler.go'da var, web/*.js'de yok: %q", s)
		}
	}
	for s := range jsde {
		if !listede[s] {
			t.Errorf("web/*.js'de var, metinler.go'da yok: %q (metinler.go'yu yeniden üret)", s)
		}
	}
}

// TestArayuzHTMLYorumlamaz: ağdan gelen içerik yalnızca metin düğümü olarak
// yazılır; HTML yorumlayan API'ler arayüzde hiç kullanılmamalı.
func TestArayuzHTMLYorumlamaz(t *testing.T) {
	dosyalar, err := fs.Glob(webDosyalari, "web/*.js")
	if err != nil || len(dosyalar) == 0 {
		t.Fatalf("web/*.js bulunamadı: %v", err)
	}
	for _, ad := range dosyalar {
		js, err := webDosyalari.ReadFile(ad)
		if err != nil {
			t.Fatal(err)
		}
		for _, yasak := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval(", "new Function", "srcdoc"} {
			if bytes.Contains(js, []byte(yasak)) {
				t.Errorf("%s %q kullanıyor", ad, yasak)
			}
		}
	}
}

func TestXtermHex(t *testing.T) {
	for kod, beklenen := range map[string]string{
		"63": "#5f5fff", "57": "#5f00ff", "255": "#eeeeee", "232": "#080808", "0": "#000000", "15": "#ffffff",
		"#ABCDEF": "#abcdef", "256": "yedek", "": "yedek", "kırmızı": "yedek",
	} {
		if got := xtermHex(kod, "yedek"); got != beklenen {
			t.Errorf("xtermHex(%q) = %q, beklenen %q", kod, got, beklenen)
		}
	}
}

func TestTema_OzelRenk(t *testing.T) {
	d := yeniDeneme(t)
	// Önizleme kaydetmez.
	w := d.al("/api/tema/ozel?renk=%23ff8800")
	if w.Code != http.StatusOK || jsonCoz(t, w)["vurgu"] != "#ff8800" {
		t.Fatalf("önizleme = %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(filepath.Join(d.u.dir, "theme.json")); err == nil {
		t.Fatal("önizleme temayı kaydetmemeli")
	}
	if w := d.al("/api/tema/ozel?renk=turuncu"); w.Code != http.StatusBadRequest {
		t.Errorf("geçersiz renk = %d", w.Code)
	}
	// Uygulama kaydeder; terminal arayüzü de aynı dosyayı okur.
	if w := d.gonder("/api/tema/ozel", map[string]string{"renk": "#ff8800"}); w.Code != http.StatusOK {
		t.Fatalf("uygula = %d %s", w.Code, w.Body.String())
	}
	r := jsonCoz(t, d.al("/api/temalar"))
	etkin := r["etkin"].(map[string]any)
	if etkin["ad"] != r["ozelAd"] || etkin["vurgu"] != "#ff8800" {
		t.Fatalf("etkin tema = %v", etkin)
	}
}

func TestUzerindekiYazi(t *testing.T) {
	for zemin, beklenen := range map[string]string{
		"#5f5fff": "#ffffff", // Klasik: beyaz okunur
		"#00afff": "#0b0b0e", // Okyanus: açık, koyu yazı
		"#87d787": "#0b0b0e", // Orman
		"#eeeeee": "#0b0b0e", // Mono
		"#af005f": "#ffffff",
		"bozuk":   "#ffffff",
	} {
		if got := uzerindekiYazi(zemin); got != beklenen {
			t.Errorf("uzerindekiYazi(%s) = %s, beklenen %s", zemin, got, beklenen)
		}
	}
}

// Kenar çubuğu ve Ayarlar › Eklentiler, eklentileri kategorilerine göre
// bölümlere ayırır: liste bölüm sırasıyla (bkz. pluginapi.EklentiKategorileri),
// bölüm içinde ada göre gelir; kategorisi olmayanlar "Diğer"e, temalar menüye
// girmez.
func TestEklentiler_KategoriyeGoreBolumlenir(t *testing.T) {
	d, _ := cekirdekli(t,
		pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "hava", Label: "Hava"}, Enabled: true},
		pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "DeltaX", Label: "DeltaX", Category: pluginapi.KategoriGelistirme}, Enabled: true},
		pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "gazetez", Label: "Gazetez", Category: pluginapi.KategoriIcerik}, Enabled: true},
		pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "ozel_chat", Label: "Özel Chat", Category: pluginapi.KategoriIletisim}, Enabled: true},
		pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "notlar", Label: "Notlar", Category: pluginapi.KategoriIcerik}, Enabled: true},
		pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "gece", Label: "Gece Teması", Category: pluginapi.KategoriTema}, Enabled: true},
		pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "admin", Label: "Yönetici Paneli", Category: pluginapi.KategoriYonetim}, Enabled: false},
	)
	ozetle := func(liste []any) []string {
		var out []string
		for _, o := range liste {
			e := o.(map[string]any)
			out = append(out, e["kategori"].(string)+"/"+e["etiket"].(string))
		}
		return out
	}

	menu := ozetle(jsonCoz(t, d.al("/api/oturum"))["menu"].([]any))
	want := []string{"İletişim/Özel Chat", "İçerik/Gazetez", "İçerik/Notlar", "Geliştirme/DeltaX", "Diğer/Hava"}
	if strings.Join(menu, ", ") != strings.Join(want, ", ") {
		t.Errorf("menü = %v\n  istenen %v", menu, want)
	}

	hepsi := ozetle(jsonCoz(t, d.al("/api/eklentiler"))["eklentiler"].([]any))
	want = []string{"İletişim/Özel Chat", "İçerik/Gazetez", "İçerik/Notlar", "Yönetim/Yönetici Paneli", "Geliştirme/DeltaX", "Görünüm/Gece Teması", "Diğer/Hava"}
	if strings.Join(hepsi, ", ") != strings.Join(want, ", ") {
		t.Errorf("ayarlar = %v\n  istenen %v", hepsi, want)
	}
}

// sahteEklentiDegiskeni verilince test ikilisi bir eklenti gibi davranır
// (bkz. TestMain): AND'ın içinde çalışıp çalışmadığını yazar ve durdurulana
// dek bekler.
const sahteEklentiDegiskeni = "AND_SAHTE_EKLENTI"

func TestMain(m *testing.M) {
	if kip := os.Getenv(sahteArayuzDegiskeni); kip != "" {
		sahteArayuzEklentisi(kip)
		return
	}
	if os.Getenv(sahteEklentiDegiskeni) != "" {
		fmt.Printf("sahte eklenti gomulu=%s\n", os.Getenv(ui.GomuluOrtamDegiskeni))
		time.Sleep(time.Hour)
		return
	}
	// Testler ve önizleme gerçek ağda dinlemez (güvenlik duvarı sorulmasın).
	kimlikYanitAyarla = func(a *esle.KimlikAyar) { a.Dinle, a.UDPPort = "127.0.0.1", -1 }
	// Kurtarma koduyla geri yüklemede aynı ağdaki diğer cihaz aranmaz;
	// isteyen test (bkz. bilgisayarli) gerçek yanıtlayıcıya yönlendirir.
	kimlikAl = func(context.Context, ed25519.PrivateKey, []string) (esle.Paket, error) {
		return esle.Paket{}, esle.ErrKimlikYok
	}
	os.Exit(m.Run())
}

// AND açılınca yalnızca etkin, menüde görünen, uyumlu, doğrulanmış ve
// izinleri önceden onaylanmış eklentiler kendiliğinden başlar.
func TestEklentiler_KendiligindenBaslayacaklar(t *testing.T) {
	eklenti := func(ad, etiket string, izinler ...string) pluginmgr.Plugin {
		return pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: ad, Label: etiket, Permissions: izinler}, Enabled: true}
	}
	kapali := eklenti("admin", "Yönetici Paneli", "moderation")
	kapali.Enabled = false
	tema := eklenti("gece", "Gece Teması", "theme")
	tema.Manifest.Category = pluginapi.KategoriTema
	yeni := eklenti("yeni", "Yeni", "dm")
	yeni.Manifest.MinAPI = pluginapi.APIVersion + 1
	disari := eklenti("disari", "Dışarıdan", "dm")
	disari.Harici = true // kurulum kaydı yok: Dogrula reddeder
	d, _ := cekirdekli(t,
		eklenti("ozel_chat", "Özel Chat", "dm", "file"),
		eklenti("gazetez", "Gazetez", "forum"), // izni onaylanmadı
		kapali,
		eklenti("gizli", "", "forum"), // etiketsiz: menüde görünmez
		tema,
		yeni,
		disari,
		eklenti("izinsiz", "İzinsiz"), // onay kaydı olmaz
		eklenti("eksik", "Eksik", "dm", "file"),
	)
	for ad, izinler := range map[string][]string{
		"ozel_chat": {"dm", "file"}, "admin": {"moderation"}, "gizli": {"forum"}, "gece": {"theme"},
		"yeni": {"dm"}, "disari": {"dm"}, "eksik": {"dm"}, // "file" onaylanmadı
	} {
		if err := pluginmgr.IzinOnayla(d.u.dir, ad, izinler); err != nil {
			t.Fatal(err)
		}
	}
	var adlar []string
	for _, p := range d.u.cek.Load().kendiligindenBaslayacaklar(d.u.dir) {
		adlar = append(adlar, p.Name())
	}
	if strings.Join(adlar, ",") != "ozel_chat" {
		t.Errorf("kendiliğinden başlayacaklar = %v, istenen [ozel_chat]", adlar)
	}

	// Eklenti API'si yoksa (ya da sözde terminal yoksa) hiçbiri başlamaz.
	d.u.eklentileriBaslat(d.u.cek.Load())
	if l := jsonCoz(t, d.al("/api/terminal/liste"))["terminaller"].([]any); len(l) != 0 {
		t.Errorf("API adresi yokken başlayan eklentiler: %v", l)
	}
}

// TestArayuzIkonlari: eklentilerin kullanabileceği ikonlar (arayuz.Ikonlar)
// pencerenin ikon kümesinde olmalı; yoksa eklentinin ikonu boş çizilir.
func TestArayuzIkonlari(t *testing.T) {
	js, err := webDosyalari.ReadFile("web/uygulama.js")
	if err != nil {
		t.Fatal(err)
	}
	s := string(js)
	bas := strings.Index(s, "const IKONLAR = {")
	son := strings.Index(s[bas:], "\n  };")
	if bas < 0 || son < 0 {
		t.Fatal("IKONLAR bulunamadı")
	}
	var adlar []string
	for _, m := range regexp.MustCompile(`(?m)^\s{4}(\w+):`).FindAllStringSubmatch(s[bas:bas+son], -1) {
		adlar = append(adlar, m[1])
	}
	for _, ad := range arayuz.Ikonlar {
		if !slices.Contains(adlar, ad) {
			t.Errorf("arayuz.Ikonlar'daki %q uygulama.js'in IKONLAR'ında yok", ad)
		}
	}
}

// TestVitrinGecerli: önizlemenin vitrini her sekmede ve diyalogla AND'ın
// kabul edeceği bir ekrandır.
func TestVitrinGecerli(t *testing.T) {
	s := arayuztest.Yeni(vitrin{})
	for _, sekme := range []string{"genel", "form", "fark", "tablo"} {
		s.SekmeSec("sekmeler", sekme)
		arayuztest.Denetle(t, s.Ekran())
	}
	s.Tikla("diyalogAc")
	if _, ok := arayuztest.Bul(s.Ekran(), "dTamam"); !ok {
		t.Fatal("diyalog açılmadı")
	}
	arayuztest.Denetle(t, s.Ekran())
	s.FormGonder("dForm", map[string]string{"dAd": "Ekip"})
	if s.Ekran().Diyalog != nil {
		t.Error("form gönderilince diyalog kapanmadı")
	}
}

func TestProfilKurtarmaKodu(t *testing.T) {
	d := yeniDeneme(t)
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName("Ada")
	if err := id.SaveEncrypted(d.u.giris.dosya, "gizli-sifre-42"); err != nil {
		t.Fatal(err)
	}
	d.u.cek.Store(&cekirdek{Cekirdek: Cekirdek{Kimlik: id}, anahtar: "a", peerID: "p"})

	// Boş şifre: 400
	if w := d.gonder("/api/profil/kurtarma-kodu", map[string]string{"sifre": ""}); w.Code != http.StatusBadRequest {
		t.Fatalf("boş şifre = %d, beklenen 400", w.Code)
	}
	// Yanlış şifre: 401
	if w := d.gonder("/api/profil/kurtarma-kodu", map[string]string{"sifre": "yanlis"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("yanlış şifre = %d, beklenen 401", w.Code)
	}
	// Doğru şifre: 200 ve kimliğin gerçek kurtarma kodu
	w := d.gonder("/api/profil/kurtarma-kodu", map[string]string{"sifre": "gizli-sifre-42"})
	if w.Code != http.StatusOK {
		t.Fatalf("doğru şifre = %d, beklenen 200: %s", w.Code, w.Body.String())
	}
	if got := jsonCoz(t, w)["kod"]; got != id.RecoveryCode() {
		t.Fatalf("kod = %q, beklenen %q", got, id.RecoveryCode())
	}
}

// TestArayuzModulleriBaglanti: modüllere ayrılan web/*.js dosyalarının AND.fn,
// AND.ui ve window._AND dışa aktarımlarıyla bire bir eşleştiğini doğrular.
func TestArayuzModulleriBaglanti(t *testing.T) {
	dosyalar, err := fs.Glob(webDosyalari, "web/*.js")
	if err != nil || len(dosyalar) == 0 {
		t.Fatalf("web/*.js bulunamadı: %v", err)
	}
	regFn := map[string]bool{}
	regUi := map[string]bool{}
	usedFn := map[string]bool{}
	usedUi := map[string]bool{}

	regFnRe := regexp.MustCompile(`Object\.assign\(AND\.fn,\s*\{([\s\S]*?)\}\)`)
	regUiRe := regexp.MustCompile(`Object\.assign\(AND\.ui,\s*\{([\s\S]*?)\}\)`)
	useFnRe := regexp.MustCompile(`AND\.fn\.([A-Za-z0-9_]+)`)
	useUiRe := regexp.MustCompile(`AND\.ui\.([A-Za-z0-9_]+)`)

	coreBytes, err := webDosyalari.ReadFile("web/uygulama.js")
	if err != nil {
		t.Fatal(err)
	}
	coreStr := string(coreBytes)
	exportRe := regexp.MustCompile(`window\._AND\s*=\s*\{([\s\S]*?)\}\);`)
	em := exportRe.FindStringSubmatch(coreStr)
	if em == nil {
		t.Fatal("web/uygulama.js içinde window._AND dışa aktarımı bulunamadı")
	}
	exported := map[string]bool{}
	getterRe := regexp.MustCompile(`^\s*get\s+([A-Za-z0-9_]+)\s*\(`)
	propRe := regexp.MustCompile(`^\s*([A-Za-z0-9_]+)\s*:`)
	for _, line := range strings.Split(em[1], "\n") {
		if m := getterRe.FindStringSubmatch(line); m != nil {
			exported[m[1]] = true
			continue
		}
		if m := propRe.FindStringSubmatch(line); m != nil {
			exported[m[1]] = true
			continue
		}
		for _, tok := range strings.FieldsFunc(line, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\t' || r == '\r'
		}) {
			if tok != "" {
				exported[tok] = true
			}
		}
	}

	destRe := regexp.MustCompile(`const\s*\{([\s\S]*?)\}\s*=\s*AND;`)
	bareDilRe := regexp.MustCompile(`(^|[^.\w$])DIL([^.\w$]|$)`)
	bareSvgRe := regexp.MustCompile(`(^|[^.\w$])svgEl\(`)
	strRe := regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

	for _, ad := range dosyalar {
		b, err := webDosyalari.ReadFile(ad)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		for _, m := range regFnRe.FindAllStringSubmatch(s, -1) {
			for _, part := range strings.Split(m[1], ",") {
				k := strings.TrimSpace(strings.Split(part, ":")[0])
				if k != "" {
					regFn[k] = true
				}
			}
		}
		for _, m := range regUiRe.FindAllStringSubmatch(s, -1) {
			for _, part := range strings.Split(m[1], ",") {
				k := strings.TrimSpace(strings.Split(part, ":")[0])
				if k != "" {
					regUi[k] = true
				}
			}
		}
		for _, m := range useFnRe.FindAllStringSubmatch(s, -1) {
			usedFn[m[1]] = true
		}
		for _, m := range useUiRe.FindAllStringSubmatch(s, -1) {
			usedUi[m[1]] = true
		}

		// hareket.js uygulama.js'ten önce yüklenir ve hiçbir modüle dayanmaz.
		if ad == "web/uygulama.js" || ad == "web/hareket.js" {
			continue
		}
		dm := destRe.FindStringSubmatch(s)
		if dm == nil {
			t.Fatalf("%s içinde 'const { ... } = AND;' bulunamadı", ad)
		}
		destSet := map[string]bool{}
		for _, tok := range strings.FieldsFunc(dm[1], func(r rune) bool {
			return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
		}) {
			if tok != "" {
				destSet[tok] = true
				if !exported[tok] {
					t.Errorf("%s içindeki %q sembolü window._AND içinde yok", ad, tok)
				}
			}
		}
		for i, line := range strings.Split(s, "\n") {
			if idx := strings.Index(line, "//"); idx >= 0 {
				line = line[:idx]
			}
			line = strRe.ReplaceAllString(line, `""`)
			if bareDilRe.MatchString(line) && !destSet["DIL"] {
				t.Errorf("%s:%d çıplak DIL kullanıyor (AND.DIL olmalı)", ad, i+1)
			}
			if bareSvgRe.MatchString(line) && !destSet["svgEl"] {
				t.Errorf("%s:%d içe aktarılmamış svgEl() kullanıyor", ad, i+1)
			}
		}
	}

	for k := range usedFn {
		if !regFn[k] {
			t.Errorf("AND.fn.%s kullanılmış ama kayıtlı değil", k)
		}
	}
	for k := range usedUi {
		if !regUi[k] {
			t.Errorf("AND.ui.%s kullanılmış ama kayıtlı değil", k)
		}
	}
}
