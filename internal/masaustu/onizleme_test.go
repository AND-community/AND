//go:build onizleme

package masaustu

// onizleme_test.go — arayüzü örnek verilerle, ağ ve pencere açmadan sunar;
// tarayıcıda bakıp ekran görüntüsü almak için. Normal testlerde derlenmez:
//
//	ONIZLEME_SURE=120s go test -tags onizleme -run TestOnizleme -v ./internal/masaustu
//
// Adres http://127.0.0.1:<port>/ac?kod=onizleme biçimindedir; kod her
// kullanımdan sonra yenilenir. ONIZLEME_ASAMA: kayit | giris | (boş: uygulama).
// ONIZLEME_KURALLAR=1 kurallar onayını gösterir. ONIZLEME_DIL: tr, en, …
// ONIZLEME_VITRIN=1 bütün arayüz bileşenlerini gösteren sahte bir arayüz
// eklentisini ("Vitrin", Araçlar) başlatır. ONIZLEME_ARAYUZ=<exe> gerçek bir
// arayüz eklentisini (ör. DeltaX) sahte bir AND API'siyle "DeltaX" olarak
// başlatır (manifest'inde web_ui varsa sayfası da bağlanır;
// ONIZLEME_ARAYUZ_VERI eklentinin veri klasörüdür). AND ile Giriş:
// ONIZLEME_WEBGIRIS=1 örnek bir giriş isteği getirir;
// ONIZLEME_WEBGIRIS_PORTLAR=standart köprüyü gerçek AND'ın portlarında
// (47391-47393) dinletir (tarayıcıdaki düğme bulsun diye; giris/e2e);
// ONIZLEME_SAAT_KAYMASI=-5m AND'ın saatini kaydırır. ONIZLEME_ESLE=1 örnek
// bir "Cihaz ekle" oturumu açar (adresi "ESLE <adres>" satırında yazılır; gelen
// istek 4 sn sonra kendiliğinden onaylanır, şifre "onizleme-sifre").
// ONIZLEME_GERI_BILGISAYAR=1 kurtarma koduyla geri yüklemede hesabın açık
// olduğu bir bilgisayarı taklit eder (bkz. onizlemeGeriBilgisayar).

import (
	"bytes"
	"cmp"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	agiris "github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/profile"
	"github.com/lucian95511/and/internal/storage"
	"github.com/lucian95511/and/internal/tui"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/webgiris"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginapi/pluginapitest"
	"github.com/lucian95511/and/ui"
)

func ornekKimlik(t *testing.T, ad string) (*stdcrypto.Identity, string) {
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName(ad)
	return id, hex.EncodeToString(id.PublicKey())
}

func TestOnizleme(t *testing.T) {
	sure, err := time.ParseDuration(os.Getenv("ONIZLEME_SURE"))
	if err != nil {
		sure = 60 * time.Second
	}
	if kod := os.Getenv("ONIZLEME_DIL"); kod != "" {
		dil.Ayarla(kod)
	}
	dir := t.TempDir()
	kimlikYolu := filepath.Join(dir, "identity.dat")
	ben, benAnahtar := ornekKimlik(t, "Umut")
	if os.Getenv("ONIZLEME_ASAMA") == "giris" {
		if err := ben.SaveEncrypted(kimlikYolu, "onizleme-sifre"); err != nil {
			t.Fatal(err)
		}
	}
	if os.Getenv("ONIZLEME_KURALLAR") != "1" {
		_ = tui.KurallariOnayla(dir)
	}

	// Örnek forum: farklı yazarlar, kategoriler, yanıtlar, kod ve bağlantı.
	dbYolu := filepath.Join(dir, "forum.db")
	db, err := storage.Open(dbYolu)
	if err != nil {
		t.Fatal(err)
	}
	simdi := time.Now().UTC()
	yazarlar := map[string]string{}
	for _, ad := range []string{"Elif", "Can", "Zeynep", "Mert"} {
		_, a := ornekKimlik(t, ad)
		yazarlar[ad] = a
	}
	yazarlar["Umut"] = benAnahtar
	konular := []struct {
		id, kat, yazar, baslik, govde string
		once                          time.Duration
		yanitlar                      [][3]string // yazar, metin, dakika önce
	}{
		{"k1", "Yazılım", "Elif", "Go ile eşten eşe uygulama geliştirirken dikkat edilmesi gerekenler",
			"Merhaba! libp2p ile küçük bir proje yapıyorum. Bağlantı kurulduktan sonra mesajları nasıl doğruluyorsunuz?\n\nŞu an şöyle yapıyorum:\n[code=go]\nimza := ed25519.Sign(anahtar, veri)\nif !ed25519.Verify(genel, veri, imza) {\n\treturn errors.New(\"imza geçersiz\")\n}\n[/code]\nBelgeler için: https://docs.libp2p.io/concepts/",
			3 * time.Hour, [][3]string{{"Can", "Ben de aynı yöntemi kullanıyorum; ek olarak mesaj kimliğini imzalı içerikten türetmek tekrar saldırılarını kolayca ayıklıyor.", "150"}, {"Umut", "AND'da da öyle: her konu ve yanıt Ed25519 ile imzalanıyor, kimlik imzalı içerikten türetiliyor.", "95"}, {"Zeynep", "Teşekkürler, çok faydalı oldu!", "20"}}},
		{"k2", "Etkinlikler ve Duyurular", "Mert", "Bu hafta sonu açık kaynak oyun gecesi?", "Cumartesi akşamı birlikte Minetest oynamak isteyen var mı? Sunucuyu ben açarım.", 26 * time.Hour,
			[][3]string{{"Elif", "Ben varım!", "900"}}},
		{"k3", "Genel", "Zeynep", "AND'a hoş geldiniz — kendinizi tanıtın", "Yeni katılanlar buraya kısaca kendilerini tanıtabilir. Ben Zeynep, İzmir'den yazıyorum.", 2 * 24 * time.Hour, nil},
		{"k4", "Siber Güvenlik", "Can", "Kuantum bilgisayarlar şifrelemeyi ne zaman kırar?", "Son okuduğum makaleye göre RSA-2048 için milyonlarca kararlı kübit gerekiyor. Sizce ne kadar zamanımız var?", 40 * time.Minute, nil},
		{"k5", "Genel", "Elif", "Çalışırken dinlediğiniz albümler", "Ben son günlerde lo-fi ve klasik karışık dinliyorum. Önerilerinizi bekliyorum.", 3 * 24 * time.Hour,
			[][3]string{{"Mert", "Pink Floyd — The Dark Side of the Moon, her zaman.", "3000"}}},
	}
	for _, k := range konular {
		_ = db.InsertPost(storage.RawPost{ID: k.id, Category: k.kat, AuthorName: k.yazar, AuthorKey: yazarlar[k.yazar],
			Title: k.baslik, Body: k.govde, CreatedAt: simdi.Add(-k.once), Sig: "00"})
		for i, y := range k.yanitlar {
			var dk int
			fmt.Sscan(y[2], &dk)
			_ = db.InsertReply(storage.RawReply{ID: fmt.Sprintf("%s-y%d", k.id, i), PostID: k.id, AuthorName: y[0],
				AuthorKey: yazarlar[y[0]], Body: y[1], CreatedAt: simdi.Add(-time.Duration(dk) * time.Minute), Sig: "00"})
		}
	}
	db.Close()
	f, err := forum.New(ben, nil, dbYolu)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	prof, err := profile.New(ben, nil, f.DB(), nil)
	if err != nil {
		t.Fatal(err)
	}
	eklentiler := []pluginmgr.Plugin{
		{Manifest: pluginapi.Manifest{Name: "site", Label: "Site", Version: "1.0.0", Author: "AND", Category: pluginapi.KategoriIcerik, Description: "Forum konularını kişisel bir web sitesi olarak yayımlar."}, Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "ozel_chat", Label: "Özel Chat", Version: "1.0.0", Author: "AND", Category: pluginapi.KategoriIletisim, Description: "Uçtan uca şifreli özel mesajlar.", Permissions: []string{pluginapi.IzinDM, pluginapi.IzinBildirim}}, Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "admin", Label: "Yönetici Paneli", Version: "4.2.0", Author: "AND", Category: pluginapi.KategoriYonetim, Description: "Konu yönetimi, yasaklar ve moderatörler.", Permissions: []string{pluginapi.IzinModerasyon}}, Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "DeltaX", Label: "DeltaX", Version: "0.9.0", Author: "AND", Category: pluginapi.KategoriGelistirme, Description: "Eşler arası sürüm denetimi."}, Enabled: true},
		{Manifest: pluginapi.Manifest{Name: "hava", Label: "Hava durumu", Version: "0.1.0", Author: "Ayşe"}, Enabled: false, Harici: true},
	}
	// ONIZLEME_RESMI: Ayarlar › Eklentiler'deki "Resmi eklentiler" bölümü
	// sahte bir sürümle denenir (bkz. onizlemeResmi).
	if os.Getenv("ONIZLEME_RESMI") != "" {
		eklentiler = onizlemeResmi(t, eklentiler)
	}
	// ONIZLEME_TERMINAL, "--deneme" kipi olan bir eklenti programıdır (ör.
	// "and eklenti yeni" iskeletinden derlenen): AND'ın içinde, Araçlar
	// bölümünde "Örnek" adıyla çalışır.
	if os.Getenv("ONIZLEME_VITRIN") != "" {
		eklentiler = append(eklentiler, pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "vitrin", Label: "Vitrin", Version: "1.0.0", Author: "AND",
			Category: pluginapi.KategoriArac, Description: "Eklenti arayüzünün bütün bileşenleri.", UI: arayuz.Surum}, Enabled: true})
	}
	arayuzProgrami := os.Getenv("ONIZLEME_ARAYUZ")
	// ONIZLEME_ARAYUZ_AD, ONIZLEME_ARAYUZ'un hangi eklenti olarak açılacağıdır
	// (varsayılan DeltaX; ör. ozel_chat).
	arayuzAdi := cmp.Or(os.Getenv("ONIZLEME_ARAYUZ_AD"), "DeltaX")
	arayuzEtiketi := arayuzAdi
	if arayuzProgrami != "" {
		for i := range eklentiler {
			if eklentiler[i].Name() == arayuzAdi {
				eklentiler[i].Manifest.UI = arayuz.Surum
				arayuzEtiketi = eklentiler[i].Label()
			}
		}
	}
	terminalProgrami := os.Getenv("ONIZLEME_TERMINAL")
	if terminalProgrami != "" {
		eklentiler = append(eklentiler, pluginmgr.Plugin{Manifest: pluginapi.Manifest{Name: "ornek", Label: "Örnek", Version: "0.1.0", Author: "Umut",
			Category: pluginapi.KategoriArac, Description: "Kimliğini, bağlı AND düğümlerini ve genel sohbeti gösteren bir AND eklentisi."}, Enabled: true})
	}

	u, err := yeniUygulama(dir, kimlikYolu)
	if err != nil {
		t.Fatal(err)
	}
	if terminalProgrami != "" {
		// Gerçek AND'daki gibi (bkz. eklentileriBaslat) eklenti açılışta,
		// arayüz yüklendikten biraz sonra arka planda başlar ve arayüze
		// "terminaller" olayı gider.
		go func() {
			time.Sleep(4 * time.Second)
			cmd := exec.Command(terminalProgrami, "--deneme")
			cmd.Dir = filepath.Dir(terminalProgrami)
			cmd.Env = append(os.Environ(), dil.OrtamDegiskeni+"="+dil.Etkin(), ui.GomuluOrtamDegiskeni+"=1")
			if _, err := u.term.baslat("ornek", "Örnek", cmd, kendiligindenSutun, kendiligindenSatir, nil); err != nil {
				t.Error(err)
				return
			}
			u.yayin.gonder("terminaller", true)
		}()
		defer u.term.hepsiniDurdur()
	}
	// Arayüz eklentileri de gerçek AND'daki gibi açılıştan biraz sonra
	// başlar (bkz. eklentileriBaslat).
	// pl verilirse (nil olabilir) manifest'indeki Web UI gerçek AND'daki gibi
	// bağlanır (bkz. webUIHazirla).
	arayuzBaslat := func(ad, etiket string, cmd *exec.Cmd, pl *pluginmgr.Plugin) {
		go func() {
			time.Sleep(2 * time.Second)
			o, err := u.arayuz.baslat(ad, etiket, cmd, nil)
			if err != nil {
				t.Error(err)
				return
			}
			if pl != nil {
				u.webUIHazirla(o, *pl)
			}
			u.yayin.gonder("terminaller", true)
		}()
	}
	defer u.arayuz.hepsiniDurdur()
	if os.Getenv("ONIZLEME_VITRIN") != "" {
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), sahteArayuzDegiskeni+"=vitrin")
		arayuzBaslat("vitrin", "Vitrin", cmd, nil)
	}
	if arayuzProgrami != "" {
		sahte := pluginapitest.Yeni().Ornek()
		if arayuzAdi == "ozel_chat" {
			for i := range 14 {
				sahte.DMGelsin("12D3KooWAzizeAbCdEfGhJkLmNpQrStUvWxYz123456789abcde", "Azize", fmt.Sprintf("Merhaba, %d. mesaj", i+1))
			}
			sahte.DMGelsin("12D3KooWBerkAbCdEfGhJkLmNpQrStUvWxYz123456789abcdef", "Berk", "Yarın toplantı var mı?")
		}
		sn, err := sahte.Baslat(t.TempDir(), pluginapi.IzinDM, pluginapi.IzinDosya, pluginapi.IzinSite,
			pluginapi.IzinForum, pluginapi.IzinModerasyon, pluginapi.IzinSohbet)
		if err != nil {
			t.Fatal(err)
		}
		defer sn.Kapat()
		if arayuzAdi == "admin" {
			k := pluginapitest.VarsayilanKimlik
			k.Kurucu = true
			sahte.KimlikAyarla(k)
			sahte.YasakEkle(pluginapi.BanEntryInfo{AuthorKey: strings.Repeat("cd", 32), DisplayName: "reklamci", Reason: "reklam", ExpiresAt: time.Now().Add(70 * time.Hour), IsFounderMod: true})
			sahte.YasakEkle(pluginapi.BanEntryInfo{PeerID: "12D3KooWEsDuzeyiYasak5555555555555555555555555", Reason: "saldırı", Permanent: true, IsFounderMod: true})
		}
		if arayuzAdi == "forum" {
			// Masaüstü forumunun örnek verisine benzer konular (bkz. yukarıdaki f).
			go1 := sahte.KonuEkle("Yazılım", "Go ile eşten eşe uygulama geliştirirken dikkat edilmesi gerekenler",
				"Merhaba! libp2p ile küçük bir proje yapıyorum. Bağlantı kurulduktan sonra mesajları nasıl doğruluyorsunuz?\n\nŞu an şöyle yapıyorum:\n[code=go]imza := ed25519.Sign(anahtar, veri)\nif !ed25519.Verify(genel, veri, imza) {\n\treturn errors.New(\"imza geçersiz\")\n}[/code]\nBelgeler için: https://docs.libp2p.io/concepts/", "Elif")
			sahte.YanitEkle(go1, "Ben de aynı yöntemi kullanıyorum; ek olarak mesaj kimliğini imzalı içerikten türetmek tekrar saldırılarını kolayca ayıklıyor.", "Can")
			sahte.YanitEkle(go1, "Bağlantı başına bir oturum anahtarı da düşünülebilir.", "Mert")
			sahte.KonuEkle("Siber Güvenlik", "Kuantum bilgisayarlar şifrelemeyi ne zaman kırar?", "Merak ediyorum, tahminleriniz neler?", "Can")
			sahte.KonuEkle("Etkinlikler ve Duyurular", "Bu hafta sonu açık kaynak oyun gecesi?", "Katılmak isteyen?", "Mert")
			sahte.KonuEkle("Genel", "Çalışırken dinlediğiniz albümler", "Paylaşın!", "Elif")
			if err := sn.Istemci.CreatePost("Genel", "Kendi konum", "Bu konuyu ben açtım; silebilirim."); err != nil {
				t.Fatal(err)
			}
		}
		if arayuzAdi == "site" {
			for _, p := range [][3]string{
				{"home", "Ana Sayfa", "AND'da kendi sitem.\n\n## Neler var\n\n- Projeler\n- Yazılar"},
				{"projeler", "Projelerim", "## DeltaX\n\nEşler arası sürüm denetimi."},
				{"blog-ilk", "İlk yazım", "Merhaba dünya."},
			} {
				if err := sn.Istemci.PublishSitePage(p[0], p[1], p[2]); err != nil {
					t.Fatal(err)
				}
			}
		}
		cmd := exec.Command(arayuzProgrami)
		cmd.Dir = filepath.Dir(arayuzProgrami)
		cmd.Env = append(append(os.Environ(), sn.Ortam()...), dil.OrtamDegiskeni+"="+dil.Etkin(),
			ui.GomuluOrtamDegiskeni+"=1", arayuz.OrtamDegiskeni+"=1")
		// ONIZLEME_ARAYUZ_VERI, eklentinin veri klasörüdür (ör. önceden
		// hazırlanmış örnek projeler); yoksa geçici bir klasör.
		if v := os.Getenv("ONIZLEME_ARAYUZ_VERI"); v != "" {
			cmd.Env = append(cmd.Env, "AND_DATA_DIR="+v)
		}
		// Eklentinin manifest'i (--manifest): web_ui varsa sayfası bağlanır.
		var pl *pluginmgr.Plugin
		if b, err := exec.Command(arayuzProgrami, "--manifest").Output(); err == nil {
			var m pluginapi.Manifest
			if json.Unmarshal(b, &m) == nil && m.WebUI != "" {
				pl = &pluginmgr.Plugin{Manifest: m, ExePath: arayuzProgrami, Enabled: true}
			}
		}
		arayuzBaslat(arayuzAdi, arayuzEtiketi, cmd, pl)
	}
	if os.Getenv("ONIZLEME_ASAMA") == "" {
		merkez := bildirim.Yeni(dir)
		_, _, _ = merkez.Ekle(bildirim.Girdi{
			Kaynak:       bildirim.KaynakAND,
			KaynakEtiket: "AND",
			Baslik:       "Yeni sürüm hazır",
			Metin:        "v0.9.4 ve 2 eklenti indirildi — çıkışta otomatik yenilenir.",
			Tur:          bildirim.TurIyi,
			Grup:         "guncelleme",
		})
		_, _, _ = merkez.Ekle(bildirim.Girdi{
			Kaynak:       "forum",
			KaynakEtiket: "Forum",
			Baslik:       "Zeynep konuna yanıt yazdı",
			Metin:        "Go ile eşten eşe uygulama geliştirirken dikkat edilmesi gerekenler",
			Tur:          bildirim.TurBilgi,
			Hedef:        "konu:k1",
			Grup:         "forum-yanit:k1",
		})
		_, _, _ = merkez.Ekle(bildirim.Girdi{
			Kaynak:       "ozel_chat",
			KaynakEtiket: "Özel Chat",
			Baslik:       "Elif",
			Metin:        "Merhaba, yeni bildirim sistemini denedin mi?",
			Tur:          bildirim.TurBilgi,
			Hedef:        "peer:12D3KooWElif",
			Grup:         "dm:elif",
		})
		_, _, _ = merkez.Ekle(bildirim.Girdi{
			Kaynak:       "ozel_chat",
			KaynakEtiket: "Özel Chat",
			Baslik:       "Elif",
			Metin:        "Eklentilerden gelen bildirimler çok temiz görünüyor!",
			Tur:          bildirim.TurBilgi,
			Hedef:        "peer:12D3KooWElif",
			Grup:         "dm:elif",
		})
		_, _, _ = merkez.Ekle(bildirim.Girdi{
			Kaynak:       "DeltaX",
			KaynakEtiket: "DeltaX",
			Baslik:       "İnceleme bekliyor",
			Metin:        "bildirim-sistemi dalı için yeni birleştirme isteği açıldı.",
			Tur:          bildirim.TurUyari,
			Grup:         "pr:42",
		})
		u.giris.mu.Lock()
		u.giris.asama = asamaBasliyor
		u.giris.mu.Unlock()
		wg := onizlemeWebGiris(t, ben)
		u.cek.Store(yeniCekirdek(dir, Cekirdek{Kimlik: ben, Forum: f, Profil: prof, Bildirim: merkez, Eklentiler: eklentiler,
			OkunmamisDM: func() int { return 2 }, Harici: &sahteHarici{}, WebGiris: wg}))
		go u.olaylariIlet(context.Background(), u.cek.Load())
		go u.webGirisIlet(context.Background(), u.cek.Load())
		if os.Getenv("ONIZLEME_CANLI_BILDIRIM") == "1" {
			go func() {
				time.Sleep(6 * time.Second)
				_, _, _ = merkez.Ekle(bildirim.Girdi{
					Kaynak:       "vitrin",
					KaynakEtiket: "Vitrin",
					Baslik:       "Eklentiden canlı bildirim",
					Metin:        "POST /api/v1/notify ile gönderildi — tıklayarak eklentiye git.",
					Tur:          bildirim.TurIyi,
					Hedef:        "sekme:gonderi",
				})
			}()
		}
	}
	if os.Getenv("ONIZLEME_ESLE") != "" {
		defer onizlemeEsle(t, ben)()
	}
	if os.Getenv("ONIZLEME_GERI_BILGISAYAR") != "" {
		onizlemeGeriBilgisayar(t)
	}
	u.sv.baslat()
	defer u.sv.kapat()
	go func() {
		for {
			u.sv.mu.Lock()
			u.sv.acilisKodu = "onizleme"
			u.sv.mu.Unlock()
			time.Sleep(50 * time.Millisecond)
		}
	}()
	t.Logf("ADRES http://%s/ac?kod=onizleme", u.sv.adres)
	fmt.Printf("ADRES http://%s/ac?kod=onizleme\n", u.sv.adres)
	time.Sleep(sure)
}

// onizlemeEsle, ben'i "onizleme-sifre" ile gönderen örnek bir "Cihaz ekle"
// oturumu açar; gelen her istek 4 sn sonra onaylanır. Kapatan işlevi döner.
// onizlemeGeriBilgisayar, kurtarma kodu 0123456789abcdef0123456789abcdef
// olan "Umut" hesabının "MASAUSTU-PC" adlı bilgisayarda "bilgisayar-sifresi"
// ile açık olduğunu taklit eder; bilgisayar 2 sn sonra bulunur. Başka bir
// kod girilirse bulunamaz.
func onizlemeGeriBilgisayar(t *testing.T) {
	pc, err := stdcrypto.RestoreFromRecovery("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	pc.SetName("Umut")
	yol := filepath.Join(t.TempDir(), "pc.dat")
	if err := pc.SaveEncrypted(yol, "bilgisayar-sifresi"); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(yol)
	if err != nil {
		t.Fatal(err)
	}
	kimlikAl = func(ctx context.Context, anahtar ed25519.PrivateKey, _ []string) (esle.Paket, error) {
		select {
		case <-ctx.Done():
			return esle.Paket{}, ctx.Err()
		case <-time.After(2 * time.Second):
		}
		if !bytes.Equal(anahtar.Public().(ed25519.PublicKey), pc.PublicKey()) {
			return esle.Paket{}, esle.ErrKimlikYok
		}
		return esle.Paket{Kimlik: blob, Ad: "Umut", Gonderen: "MASAUSTU-PC"}, nil
	}
}

func onizlemeEsle(t *testing.T, ben *stdcrypto.Identity) func() {
	t.Helper()
	yol := filepath.Join(t.TempDir(), "identity.dat")
	if err := ben.SaveEncrypted(yol, "onizleme-sifre"); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(yol)
	if err != nil {
		t.Fatal(err)
	}
	s, err := esle.Baslat(context.Background(), esle.SunucuAyar{CihazAdi: "Masaüstü", Dinle: "127.0.0.1",
		Paket: func() (esle.Paket, error) {
			return esle.Paket{Kimlik: blob, Ad: ben.Name(), KisaKimlik: tui.KisaKimlik(ben), Gonderen: "Masaüstü"}, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for o := range s.Olaylar() {
			if o.Istek != nil {
				id := o.Istek.ID
				time.AfterFunc(4*time.Second, func() { _ = s.Karar(id, true) })
			}
		}
	}()
	fmt.Printf("ESLE 127.0.0.1:%d\n", s.Port())
	return s.Kapat
}

// onizlemeWebGiris, iki bağlı sitesi olan bir AND ile Giriş servisi kurar.
// ONIZLEME_WEBGIRIS=1 ise açılıştan 6 sn sonra bir sitenin giriş isteği gelir
// (onay diyaloğu); ONIZLEME_WEBGIRIS=baglanti ise istek and:// yolundan gelir
// gibi (kanal baglanti) gösterilir.
func onizlemeWebGiris(t *testing.T, ben *stdcrypto.Identity) *webgiris.Servis {
	t.Helper()
	dir := t.TempDir()
	simdi := time.Now().UTC()
	siteler := []webgiris.SiteKaydi{
		{Alan: "ornek-magaza.com", Koken: "https://ornek-magaza.com", Ad: "Örnek Mağaza", Ilk: simdi.Add(-72 * time.Hour), Son: simdi.Add(-2 * time.Hour),
			Istenenler: []string{"ad"}, Paylasilanlar: []string{"ad"}, Hatirla: true},
		{Alan: "kodcu.dev", Koken: "https://kodcu.dev", Ad: "Kodcu", Ilk: simdi.Add(-240 * time.Hour), Son: simdi.Add(-50 * time.Hour),
			Istenenler: []string{"ad", "and_kimligi"}, Paylasilanlar: []string{"ad", "and_kimligi"}},
	}
	veri, _ := json.Marshal(siteler)
	if err := os.WriteFile(filepath.Join(dir, "giris_siteler.json"), veri, 0o600); err != nil {
		t.Fatal(err)
	}
	portlar := []int{bosPort(t), bosPort(t), bosPort(t)}
	if os.Getenv("ONIZLEME_WEBGIRIS_PORTLAR") == "standart" {
		portlar = nil
	}
	wg, err := webgiris.Yeni(dir, "onizleme", portlar...)
	if err != nil {
		t.Fatal(err)
	}
	if k := os.Getenv("ONIZLEME_SAAT_KAYMASI"); k != "" {
		kayma, err := time.ParseDuration(k)
		if err != nil {
			t.Fatal(err)
		}
		wg.SaatAyarla(func() time.Time { return time.Now().Add(kayma) })
	}
	wg.KimlikAyarla(ben)
	if err := wg.Baslat(context.Background()); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("ONIZLEME_WEBGIRIS") != "" {
		go func() {
			time.Sleep(6 * time.Second)
			ist, _ := agiris.IstekUret("https://ornek.com", "", "Örnek Site", []string{"ad", "and_kimligi"}, []string{"ad"}, time.Now())
			b, _ := json.Marshal(ist)
			r, _ := http.NewRequest("POST", "http://127.0.0.1:"+strconv.Itoa(wg.Port())+"/giris/v1", bytes.NewReader(b))
			r.Header.Set("Origin", "https://ornek.com")
			r.Header.Set("Content-Type", "application/json")
			if y, err := http.DefaultClient.Do(r); err == nil {
				io.Copy(io.Discard, y.Body)
				y.Body.Close()
			}
		}()
	}
	return wg
}

// onizlemeResmi, resmi eklentileri GitHub yerine sahte bir sürümden sunar:
// Özel Chat ile Yönetici Paneli AND'ın Eklentiler klasöründe kuruludur
// (Kaldır düğmesi), Site ile DeltaX kurulabilir. Kurulum, "Kuruluyor… %40"
// görünsün diye yavaş bir indirme gibi sekiz saniye sürer.
func onizlemeResmi(t *testing.T, eklentiler []pluginmgr.Plugin) []pluginmgr.Plugin {
	andDir := t.TempDir()
	t.Cleanup(pluginmgr.AndDiziniAyarla(andDir))
	ek := ""
	if runtime.GOOS == "windows" {
		ek = ".exe"
	}
	yerlestir := func(dizin, ad string, manifest []byte) (string, error) {
		klasor := filepath.Join(dizin, ad)
		if err := os.MkdirAll(klasor, 0o755); err != nil {
			return "", err
		}
		exe := filepath.Join(klasor, "and-plugin-"+ad+ek)
		if err := os.WriteFile(exe, []byte("onizleme"), 0o755); err != nil {
			return "", err
		}
		return exe, os.WriteFile(filepath.Join(klasor, "plugin.json"), manifest, 0o644)
	}
	var katalog []updater.ResmiEklenti
	var kalan []pluginmgr.Plugin
	for _, p := range eklentiler {
		if p.Harici {
			kalan = append(kalan, p)
			continue
		}
		veri, err := json.Marshal(p.Manifest)
		if err != nil {
			t.Fatal(err)
		}
		katalog = append(katalog, updater.ResmiEklenti{Ad: p.Name(), Manifest: veri})
		if p.Name() == "ozel_chat" || p.Name() == "admin" {
			if p.ExePath, err = yerlestir(filepath.Join(andDir, "Eklentiler"), p.Name(), veri); err != nil {
				t.Fatal(err)
			}
			kalan = append(kalan, p)
		}
	}
	resmiSurumuAl = func(context.Context) (*updater.ReleaseInfo, error) {
		return &updater.ReleaseInfo{TagName: "v1.1.0"}, nil
	}
	resmiKatalogAl = func(context.Context, *updater.ReleaseInfo, []string) ([]updater.ResmiEklenti, error) {
		return katalog, nil
	}
	resmiEklentiyiKur = func(ctx context.Context, _ *updater.ReleaseInfo, ad, dizin string) (string, error) {
		// Yavaş bir indirme gibi: düğmedeki yüzde ilerler.
		for inen := int64(0); inen <= 100; inen += 5 {
			updater.IlerlemeBildir(ctx, inen, 100)
			time.Sleep(400 * time.Millisecond)
		}
		for _, k := range katalog {
			if k.Ad == ad {
				return yerlestir(dizin, ad, k.Manifest)
			}
		}
		return "", fmt.Errorf("%s bu sürümde yok", ad)
	}
	return kalan
}
