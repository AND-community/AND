package masaustu

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/tui"
)

func TestGiris_YanlisDenemedeBekletme(t *testing.T) {
	d, _ := kayitliDeneme(t, "Ali", "dogru-sifre")
	for i := range 3 {
		w := d.gonder("/api/giris", map[string]string{"sifre": "yanlis"})
		if w.Code != http.StatusUnauthorized || jsonCoz(t, w)["bekle"] != nil {
			t.Fatalf("%d. yanlış = %d %s", i+1, w.Code, w.Body.String())
		}
	}
	w := d.gonder("/api/giris", map[string]string{"sifre": "yanlis"})
	if w.Code != http.StatusUnauthorized || jsonCoz(t, w)["bekle"] != float64(30) {
		t.Fatalf("4. yanlış: bekleme bildirilmeli: %d %s", w.Code, w.Body.String())
	}
	// Bekleme sürerken doğru şifre bile denenmez.
	w = d.gonder("/api/giris", map[string]string{"sifre": "dogru-sifre"})
	if w.Code != http.StatusTooManyRequests || jsonCoz(t, w)["bekle"] == nil {
		t.Fatalf("bekleme sırasında = %d %s", w.Code, w.Body.String())
	}
	d.u.bekletme.Sifirla()
	if w := d.gonder("/api/giris", map[string]string{"sifre": "dogru-sifre"}); w.Code != http.StatusOK {
		t.Fatalf("bekleme bitince = %d", w.Code)
	}
	if d.u.bekletme.Kalan() != 0 {
		t.Fatal("doğru şifre sayacı sıfırlamalı")
	}
}

func TestKayit_ZayifVeYayginSifreReddedilir(t *testing.T) {
	d := yeniDeneme(t)
	for _, s := range []string{"abcdefgh", "Password123!", "Ayse.Yilmaz-9"} {
		w := d.gonder("/api/kayit", map[string]string{"ad": "Ayse", "sifre": s, "tekrar": s})
		if w.Code != http.StatusBadRequest || jsonCoz(t, w)["hata"] == "" {
			t.Errorf("%q kabul edildi (%d)", s, w.Code)
		}
	}
}

// TestGeriYukleme_YeniCihazdaAdsiz: bu cihazda özet yoksa ad sorulmaz, boş
// kalır (çekirdek ağdan öğrenir).
func TestGeriYukleme_YeniCihazdaAdsiz(t *testing.T) {
	d := yeniDeneme(t)
	id, _ := stdcrypto.GenerateIdentity()
	d.gonder("/api/geri-yukleme", map[string]bool{"geri": false})
	if w := d.gonder("/api/geri-yukleme/kod", map[string]string{"kod": id.RecoveryCode()}); w.Code != http.StatusOK {
		t.Fatalf("kod = %d", w.Code)
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]string{"sifre": "kisa", "tekrar": "kisa"}); w.Code != http.StatusBadRequest {
		t.Fatalf("kısa şifre = %d", w.Code)
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]string{"sifre": "Telefon-sifresi-7", "tekrar": "Telefon-sifresi-7"}); w.Code != http.StatusOK {
		t.Fatalf("kaydet = %d %s", w.Code, w.Body.String())
	}
	acilan, err := d.u.Giris()
	if err != nil || !bytes.Equal(acilan.PublicKey(), id.PublicKey()) || acilan.Name() != "" {
		t.Fatalf("geri yüklenen = %v, ad %q", err, acilan.Name())
	}
}

// TestGeriYukleme_DigerCihazSifresi: "diğer cihazımdaki şifreyi kullan"
// seçilince güç kuralı aranmaz (bilgisayardaki eski şifre kural gelmeden
// belirlenmiş olabilir); en az 8 karakter ve tekrarı yine aranır. Seçilmezse
// aynı zayıf şifre reddedilir.
func TestGeriYukleme_DigerCihazSifresi(t *testing.T) {
	d := yeniDeneme(t)
	id, _ := stdcrypto.GenerateIdentity()
	d.gonder("/api/geri-yukleme", map[string]bool{"geri": false})
	if w := d.gonder("/api/geri-yukleme/kod", map[string]string{"kod": id.RecoveryCode()}); w.Code != http.StatusOK {
		t.Fatalf("kod = %d", w.Code)
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]any{"sifre": "umut1995", "tekrar": "umut1995"}); w.Code != http.StatusBadRequest {
		t.Fatalf("yeni şifre seçiliyken zayıf şifre = %d", w.Code)
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]any{"ayni": true, "sifre": "umut", "tekrar": "umut"}); w.Code != http.StatusBadRequest {
		t.Fatalf("diğer cihaz şifresi 8 karakterden kısa = %d", w.Code)
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]any{"ayni": true, "sifre": "umut1995", "tekrar": "umut1996"}); w.Code != http.StatusBadRequest {
		t.Fatalf("tekrarı tutmayan = %d", w.Code)
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]any{"ayni": true, "sifre": "umut1995", "tekrar": "umut1995"}); w.Code != http.StatusOK {
		t.Fatalf("diğer cihaz şifresi = %d %s", w.Code, w.Body.String())
	}
	if _, err := stdcrypto.LoadEncrypted(filepath.Join(d.u.dir, "identity.dat"), "umut1995"); err != nil {
		t.Fatalf("kimlik diğer cihazdaki şifreyle açılmalı: %v", err)
	}
}

// bilgisayarli, telefonda kurtarma koduyla geri yüklemeyi açar; kimliğin
// "bilgisayardaki" kopyası (ad Umut, şifre bilgisayar-sifresi) gerçek
// and-kimlik-v1 yanıtlayıcısında, 127.0.0.1'de çalışır. Arama, keşif
// yerine doğrudan o adrese gider.
func bilgisayarli(t *testing.T) (*deneme, *stdcrypto.Identity) {
	t.Helper()
	pc, _ := stdcrypto.GenerateIdentity()
	pc.SetName("Umut")
	pcDosya := filepath.Join(t.TempDir(), "identity.dat")
	if err := pc.SaveEncrypted(pcDosya, "bilgisayar-sifresi"); err != nil {
		t.Fatal(err)
	}
	y, err := hesap.KimlikYanitlayici(pc, pcDosya, func(a *esle.KimlikAyar) { a.Dinle, a.UDPPort = "127.0.0.1", -1 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(y.Kapat)
	eski := kimlikAl
	adres := "127.0.0.1:" + strconv.Itoa(y.Port())
	kimlikAl = func(ctx context.Context, anahtar ed25519.PrivateKey, _ []string) (esle.Paket, error) {
		return esle.KimlikIsteAdres(ctx, adres, anahtar)
	}
	t.Cleanup(func() { kimlikAl = eski })

	d := yeniDeneme(t)
	d.gonder("/api/geri-yukleme", map[string]bool{"geri": false})
	if w := d.gonder("/api/geri-yukleme/kod", map[string]string{"kod": pc.RecoveryCode()}); w.Code != http.StatusOK {
		t.Fatalf("kod = %d", w.Code)
	}
	bekleKosul(t, func() bool { return jsonCoz(t, d.al("/api/geri-yukleme/bilgi"))["bilgisayar"] == "bulundu" })
	return d, pc
}

// TestGeriYukleme_BilgisayardanAdVeAyniSifre: kurtarma kodunu yazınca aynı
// ağdaki bilgisayar bulunur, ad oradan gelir (sorulmaz, adsız kalmaz);
// "aynı şifre" seçilince yazılan şifre bilgisayardan gelen kimlik
// dosyasıyla denetlenir ve telefon o şifreyle açılır.
func TestGeriYukleme_BilgisayardanAdVeAyniSifre(t *testing.T) {
	d, pc := bilgisayarli(t)
	if b := jsonCoz(t, d.al("/api/geri-yukleme/bilgi")); b["ad"] != "Umut" || b["gonderen"] != hesap.CihazAdi() {
		t.Fatalf("bilgi = %v", b)
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]any{"ayni": true, "sifre": "yanlis-sifre"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("yanlış bilgisayar şifresi = %d %s", w.Code, w.Body.String())
	}
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]any{"ayni": true, "sifre": "bilgisayar-sifresi"}); w.Code != http.StatusOK {
		t.Fatalf("bilgisayar şifresi = %d %s", w.Code, w.Body.String())
	}
	acilan, err := d.u.Giris()
	if err != nil || !bytes.Equal(acilan.PublicKey(), pc.PublicKey()) || acilan.Name() != "Umut" {
		t.Fatalf("geri yüklenen = %v, ad %q", err, acilan.Name())
	}
	dosyadaki, err := stdcrypto.LoadEncrypted(filepath.Join(d.u.dir, "identity.dat"), "bilgisayar-sifresi")
	if err != nil || dosyadaki.Name() != "Umut" {
		t.Fatalf("telefon bilgisayardaki şifreyle ve adla açılmalı: %v", err)
	}
	if l := hesap.CihazlarOku(d.u.dir); len(l) != 1 || l[0].Ad != hesap.CihazAdi() || l[0].Yon != hesap.YonBuraya {
		t.Fatalf("bağlı cihazlar = %+v", l)
	}
}

// TestGeriYukleme_BilgisayardanAdFarkliSifre: "farklı şifre" seçilince de
// ad bilgisayardan gelir; telefon kendi (kurala uyan) şifresiyle açılır.
func TestGeriYukleme_BilgisayardanAdFarkliSifre(t *testing.T) {
	d, _ := bilgisayarli(t)
	if w := d.gonder("/api/geri-yukleme/kaydet", map[string]any{"sifre": "Telefon-sifresi-7", "tekrar": "Telefon-sifresi-7"}); w.Code != http.StatusOK {
		t.Fatalf("farklı şifre = %d %s", w.Code, w.Body.String())
	}
	dosyadaki, err := stdcrypto.LoadEncrypted(filepath.Join(d.u.dir, "identity.dat"), "Telefon-sifresi-7")
	if err != nil || dosyadaki.Name() != "Umut" {
		t.Fatalf("telefon kendi şifresiyle ve bilgisayardaki adla açılmalı: %v, ad %q", err, dosyadaki.Name())
	}
}

// TestGeriYukleme_BilgisayarYok: aynı ağda bilgisayar bulunamazsa durum
// "yok" olur ve geri yükleme eskisi gibi sürer.
func TestGeriYukleme_BilgisayarYok(t *testing.T) {
	d := yeniDeneme(t)
	id, _ := stdcrypto.GenerateIdentity()
	d.gonder("/api/geri-yukleme", map[string]bool{"geri": false})
	d.gonder("/api/geri-yukleme/kod", map[string]string{"kod": id.RecoveryCode()})
	bekleKosul(t, func() bool { return jsonCoz(t, d.al("/api/geri-yukleme/bilgi"))["bilgisayar"] == "yok" })
}

// TestGiris_OzettekiAdSessizceYazilir: adsız geri yüklenmiş dosya, özette
// aynı kimliğin adı varsa ilk kilit açmada ad sormadan o adla kaydedilir.
func TestGiris_OzettekiAdSessizceYazilir(t *testing.T) {
	d, id := kayitliDeneme(t, "", "dogru-sifre-1")
	id.SetName("Ada")
	tui.KimlikOzetiYaz(d.u.dir, id)
	w := d.gonder("/api/giris", map[string]string{"sifre": "dogru-sifre-1"})
	if w.Code != http.StatusOK || jsonCoz(t, w)["asama"] != asamaBasliyor {
		t.Fatalf("giriş = %d %s", w.Code, w.Body.String())
	}
	if a, _ := stdcrypto.LoadEncrypted(d.u.giris.dosya, "dogru-sifre-1"); a.Name() != "Ada" {
		t.Fatalf("dosyadaki ad = %q", a.Name())
	}
}

// hesapliDeneme, kimlik dosyası ve çekirdeği olan (giriş yapılmış) bir
// uygulamadır.
func hesapliDeneme(t *testing.T, ad, sifre string) (*deneme, *stdcrypto.Identity) {
	t.Helper()
	d, id := kayitliDeneme(t, ad, sifre)
	d.u.giris.asama = asamaBasliyor
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{Kimlik: id}))
	return d, id
}

func TestHesap_SifreDegistir(t *testing.T) {
	d, _ := hesapliDeneme(t, "Ali", "Eski-sifre-12")
	if w := d.gonder("/api/hesap/sifre", map[string]string{"eski": "yanlis", "yeni": "Yeni.Sifre-345", "tekrar": "Yeni.Sifre-345"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("yanlış eski = %d", w.Code)
	}
	if w := d.gonder("/api/hesap/sifre", map[string]string{"eski": "Eski-sifre-12", "yeni": "qwertyuiop12", "tekrar": "qwertyuiop12"}); w.Code != http.StatusBadRequest {
		t.Fatalf("yaygın yeni = %d", w.Code)
	}
	if w := d.gonder("/api/hesap/sifre", map[string]string{"eski": "Eski-sifre-12", "yeni": "Yeni.Sifre-345", "tekrar": "Yeni.Sifre-345"}); w.Code != http.StatusOK {
		t.Fatalf("değiştir = %d %s", w.Code, w.Body.String())
	}
	if _, err := stdcrypto.LoadEncrypted(d.u.giris.dosya, "Yeni.Sifre-345"); err != nil {
		t.Fatal("yeni şifreyle açılmalı")
	}
}

func TestHesap_Cihazlar(t *testing.T) {
	d, _ := hesapliDeneme(t, "Ali", "Eski-sifre-12")
	_ = hesap.CihazEkle(d.u.dir, hesap.Cihaz{ID: "c1", Ad: "Pixel 8", Zaman: time.Now(), Yon: hesap.YonBuradan})
	m := jsonCoz(t, d.al("/api/hesap"))
	if m["ad"] != "Ali" || m["kimlik"] == "" {
		t.Fatalf("hesap = %v", m)
	}
	if l, _ := m["cihazlar"].([]any); len(l) != 1 {
		t.Fatalf("cihazlar = %v", m["cihazlar"])
	}
	if w := d.gonder("/api/hesap/cihaz-sil", map[string]string{"id": "c1"}); w.Code != http.StatusOK {
		t.Fatalf("sil = %d", w.Code)
	}
	if l, _ := jsonCoz(t, d.al("/api/hesap"))["cihazlar"].([]any); len(l) != 0 {
		t.Fatal("silinen cihaz listede kalmamalı")
	}
}

// TestAdOgrenme: adsız kimlikle çalışan çekirdek, ağdan gelen kendi
// konusundaki adı öğrenir, özete yazar ve arayüze bildirir.
func TestAdOgrenme(t *testing.T) {
	eski := adOgrenmeAraligi
	adOgrenmeAraligi = 10 * time.Millisecond
	defer func() { adOgrenmeAraligi = eski }()

	d := yeniDeneme(t)
	id, _ := stdcrypto.GenerateIdentity()
	f, err := forum.New(id, nil, filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dc := yeniCekirdek(d.u.dir, Cekirdek{Kimlik: id, Forum: f})
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	// Eski cihazdan eşlenmiş gibi: aynı anahtarla, adla imzalanmış bir konu
	// (adı sonra silinen aynı kimlikle yazılır).
	id.SetName("Eski Ad")
	if _, err := f.CreatePost(ctx, "genel", "Merhaba", "ilk konum"); err != nil {
		t.Fatal(err)
	}
	id.SetName("")

	bitti := make(chan struct{})
	go func() { d.u.adOgren(ctx, dc); close(bitti) }()

	select {
	case <-bitti:
	case <-time.After(5 * time.Second):
		t.Fatal("ad öğrenilmedi")
	}
	if id.Name() != "Eski Ad" {
		t.Fatalf("ad = %q", id.Name())
	}
	if durum, ad := tui.KimlikKarsilastir(d.u.dir, id); durum != "ayni" || ad != "Eski Ad" {
		t.Fatalf("özet = %s %q", durum, ad)
	}
}

// ─── Bilgisayardan bağla: iki uygulama, gerçek protokol (loopback) ─────────

func testEsleAyari(t *testing.T) {
	t.Helper()
	eski := esleAyarla
	esleAyarla = func(a *esle.SunucuAyar) { a.Dinle, a.UDPPort = "127.0.0.1", -1 }
	t.Cleanup(func() { esleAyarla = eski })
}

func bekleKosul(t *testing.T, kosul func() bool) {
	t.Helper()
	son := time.Now().Add(5 * time.Second)
	for !kosul() {
		if time.Now().After(son) {
			t.Fatal("koşul zamanında sağlanmadı")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// bagla, bilgisayarda Cihaz ekle'yi açar, telefondan bağlanır ve onaylar;
// telefon "geldi" durumunda kalır.
func bagla(t *testing.T, pc, tel *deneme, onay bool) map[string]any {
	t.Helper()
	if w := pc.gonder("/api/cihaz-ekle", map[string]string{"sifre": "yanlis"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("yanlış şifreyle cihaz ekle = %d", w.Code)
	}
	w := pc.gonder("/api/cihaz-ekle", map[string]string{"sifre": "Bilgisayar-Sifre-1"})
	if w.Code != http.StatusOK {
		t.Fatalf("cihaz ekle = %d %s", w.Code, w.Body.String())
	}
	port := int(jsonCoz(t, w)["port"].(float64))

	if a := jsonCoz(t, tel.gonder("/api/esle", map[string]bool{"geri": false}))["asama"]; a != asamaEsle {
		t.Fatalf("telefon aşaması = %v", a)
	}
	w = tel.gonder("/api/esle/baglan", map[string]string{"adres": "127.0.0.1:" + strconv.Itoa(port)})
	if w.Code != http.StatusOK {
		t.Fatalf("bağlan = %d %s", w.Code, w.Body.String())
	}
	telKod := jsonCoz(t, w)["kod"]

	var istek map[string]any
	bekleKosul(t, func() bool {
		istek, _ = jsonCoz(t, pc.al("/api/cihaz-ekle"))["istek"].(map[string]any)
		return istek != nil
	})
	if istek["kod"] != telKod || istek["cihaz"] == "" {
		t.Fatalf("istek = %v, telefon kodu %v", istek, telKod)
	}
	if w := pc.gonder("/api/cihaz-ekle/karar", map[string]any{"id": istek["id"], "onay": onay}); w.Code != http.StatusOK {
		t.Fatalf("karar = %d", w.Code)
	}
	var durum map[string]any
	bekleKosul(t, func() bool {
		durum = jsonCoz(t, tel.al("/api/esle/durum"))
		return durum["durum"] != "bekliyor"
	})
	return durum
}

func TestCihazBagla_AyniSifre(t *testing.T) {
	testEsleAyari(t)
	pc, id := hesapliDeneme(t, "Umut", "Bilgisayar-Sifre-1")
	tel := yeniDeneme(t)

	durum := bagla(t, pc, tel, true)
	if durum["durum"] != "geldi" || durum["ad"] != "Umut" || durum["kimlik"] == "" {
		t.Fatalf("telefon durumu = %v", durum)
	}
	if w := tel.gonder("/api/esle/kaydet", map[string]any{"sifre": "yanlis"}); w.Code != http.StatusUnauthorized {
		t.Fatalf("yanlış bilgisayar şifresi = %d", w.Code)
	}
	if w := tel.gonder("/api/esle/kaydet", map[string]any{"sifre": "Bilgisayar-Sifre-1"}); w.Code != http.StatusOK {
		t.Fatalf("kaydet = %d %s", w.Code, w.Body.String())
	}
	acilan, err := tel.u.Giris()
	if err != nil || !bytes.Equal(acilan.PublicKey(), id.PublicKey()) || acilan.Name() != "Umut" {
		t.Fatalf("telefondaki kimlik = %v %q", err, acilan.Name())
	}
	if _, err := stdcrypto.LoadEncrypted(tel.u.giris.dosya, "Bilgisayar-Sifre-1"); err != nil {
		t.Fatal("telefonda aynı şifreyle açılmalı")
	}
	bekleKosul(t, func() bool { return len(hesap.CihazlarOku(pc.u.dir)) == 1 })
	if c := hesap.CihazlarOku(pc.u.dir)[0]; c.Yon != hesap.YonBuradan {
		t.Fatalf("bilgisayardaki kayıt = %+v", c)
	}
	if l := hesap.CihazlarOku(tel.u.dir); len(l) != 1 || l[0].Yon != hesap.YonBuraya {
		t.Fatalf("telefondaki kayıt = %+v", l)
	}
}

func TestCihazBagla_AyriSifre(t *testing.T) {
	testEsleAyari(t)
	pc, _ := hesapliDeneme(t, "Umut", "Bilgisayar-Sifre-1")
	tel := yeniDeneme(t)
	bagla(t, pc, tel, true)
	if w := tel.gonder("/api/esle/kaydet", map[string]any{"sifre": "Bilgisayar-Sifre-1", "ayri": true, "yeni": "12345678", "tekrar": "12345678"}); w.Code != http.StatusBadRequest {
		t.Fatalf("zayıf ayrı şifre = %d", w.Code)
	}
	if w := tel.gonder("/api/esle/kaydet", map[string]any{"sifre": "Bilgisayar-Sifre-1", "ayri": true, "yeni": "Telefon.Sifresi-77", "tekrar": "Telefon.Sifresi-77"}); w.Code != http.StatusOK {
		t.Fatalf("kaydet = %d %s", w.Code, w.Body.String())
	}
	if _, err := stdcrypto.LoadEncrypted(tel.u.giris.dosya, "Telefon.Sifresi-77"); err != nil {
		t.Fatal("telefonda ayrı şifreyle açılmalı")
	}
	if _, err := stdcrypto.LoadEncrypted(tel.u.giris.dosya, "Bilgisayar-Sifre-1"); err == nil {
		t.Fatal("ayrı şifre seçilince bilgisayarın şifresi açmamalı")
	}
}

func TestCihazBagla_Ret(t *testing.T) {
	testEsleAyari(t)
	pc, _ := hesapliDeneme(t, "Umut", "Bilgisayar-Sifre-1")
	tel := yeniDeneme(t)
	if durum := bagla(t, pc, tel, false); durum["durum"] != "red" {
		t.Fatalf("ret sonrası durum = %v", durum)
	}
	if w := tel.gonder("/api/esle/kaydet", map[string]any{"sifre": "Bilgisayar-Sifre-1"}); w.Code == http.StatusOK {
		t.Fatal("ret sonrası kaydedilmemeli")
	}
}
