package vitrin

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	lp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/storage"
)

func testHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func TestVitrinYayinlaDogrulaVeKalicilik(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "and.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id.SetName("yayinci")
	m, err := Yeni(id, nil, nil, db, nil)
	if err != nil {
		t.Fatal(err)
	}

	k, err := m.Yayinla(context.Background(), Girdi{
		Ad:         "not_defteri",
		Etiket:     "Not Defteri",
		Aciklama:   "Şifreli kişisel notlar",
		Surum:      "1.2.0",
		Yazar:      "Ayşe",
		Kategori:   "productivity",
		Izinler:    []string{"p2p", "network", "bilinmeyen"},
		WebUI:      true,
		IndirmeURL: "https://example.com/not_defteri.and",
		SHA256:     testHash("paket1"),
	})
	if err != nil {
		t.Fatalf("Yayinla hata = %v", err)
	}
	if len(k.Izinler) != 2 {
		t.Fatalf("beklenen 2 temiz izin, gelen %v", k.Izinler)
	}

	// İmzalı kaydın alanı değiştirilirse Dogrula reddetmelidir.
	bozuk := k
	bozuk.SHA256 = testHash("sahte")
	if Dogrula(&bozuk, time.Now()) == nil {
		t.Fatal("değiştirilmiş SHA256 doğrulamadan geçmemeliydi")
	}
	bozukURL := k
	bozukURL.IndirmeURL = "http://example.com/paket.and"
	if Dogrula(&bozukURL, time.Now()) == nil {
		t.Fatal("http:// adresi reddedilmeliydi")
	}

	// Yeniden yüklenen DB aynı kaydı geri getirmeli.
	m2, err := Yeni(id, nil, nil, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	liste := m2.Listele("not")
	if len(liste) != 1 || liste[0].Ad != "not_defteri" || !liste[0].WebUI {
		t.Fatalf("DB reload sonrası liste = %+v", liste)
	}

	// Kaldir imzalı tombstone yayınlayıp listeden kaldırmalı.
	if _, err := m2.Kaldir(context.Background(), "not_defteri"); err != nil {
		t.Fatalf("Kaldir = %v", err)
	}
	if got := m2.Listele(""); len(got) != 0 {
		t.Fatalf("Kaldir sonrası liste = %+v, boş beklendi", got)
	}
}

func TestVitrinEsSenkron(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	h1, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	if err != nil {
		t.Fatal(err)
	}
	defer h1.Close()

	h2, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	if err != nil {
		t.Fatal(err)
	}
	defer h2.Close()

	id1, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id1.SetName("birinci")
	id2, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	id2.SetName("ikinci")

	m1, err := Yeni(id1, nil, h1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	m2, err := Yeni(id2, nil, h2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := m1.Yayinla(ctx, Girdi{
		Ad:         "hava_durumu",
		Etiket:     "Hava Durumu",
		Surum:      "0.5.0",
		IndirmeURL: "https://example.com/hava.and",
		SHA256:     testHash("hava"),
	}); err != nil {
		t.Fatal(err)
	}

	if err := h2.Connect(ctx, peer.AddrInfo{ID: h1.ID(), Addrs: h1.Addrs()}); err != nil {
		t.Fatal(err)
	}
	if err := m2.EsleSenkronla(ctx, h1.ID()); err != nil {
		t.Fatalf("EsleSenkronla = %v", err)
	}
	got := m2.Listele("")
	if len(got) != 1 || got[0].Ad != "hava_durumu" {
		t.Fatalf("m2 senkron sonrası liste = %+v", got)
	}
}

func TestVitrin_GuvenlikModerasyonKotaVeIleriUyum(t *testing.T) {
	ctx := context.Background()

	idYasakli, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	lpPub, err := lp2pcrypto.UnmarshalEd25519PublicKey(idYasakli.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	pidYasakli, err := peer.IDFromPublicKey(lpPub)
	if err != nil {
		t.Fatal(err)
	}
	idTemiz, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}

	// Banlı yayıncı Moderator üzerinden hem kabulEt'te hem Listele'de elenmeli.
	modDir := t.TempDir()
	yasakVeri, _ := json.Marshal([]moderation.PersistedBan{{
		PeerID:    pidYasakli.String(),
		Permanent: true,
		Reason:    "spam",
	}})
	if err := os.WriteFile(filepath.Join(modDir, "active_bans.json"), yasakVeri, 0o600); err != nil {
		t.Fatal(err)
	}
	mod, err := moderation.New(modDir, peer.ID(""))
	if err != nil {
		t.Fatal(err)
	}

	mYasakli, _ := Yeni(idYasakli, nil, nil, nil, nil)
	kYasakli, err := mYasakli.Yayinla(ctx, Girdi{
		Ad:         "kotu_app",
		Etiket:     "Kötü App",
		Surum:      "1.0.0",
		IndirmeURL: "https://example.com/kotu.and",
		SHA256:     testHash("kotu"),
	})
	if err != nil {
		t.Fatal(err)
	}

	mAlici, _ := Yeni(idTemiz, nil, nil, nil, mod)
	if mAlici.kabulEt(&kYasakli, true) {
		t.Fatal("yasaklı yayıncının kaydı kabulEt'ten geçmemeliydi")
	}
	mAlici.kayitlar[kYasakli.Anahtar()] = &kYasakli
	if liste := mAlici.Listele(""); len(liste) != 0 {
		t.Fatalf("yasaklı yayıncı Listele'de görünmemeliydi: %+v", liste)
	}

	// İleri uyumluluk: bilinmeyen gelecek izni taşıyan geçerli imzalı kayıt Dogrula'dan geçebilmeli.
	kIleri := kYasakli
	kIleri.Izinler = []string{"future_perm"}
	kIleri.Imza = hex.EncodeToString(ed25519.Sign(idYasakli.PrivateKey(), vitrinImzaVerisi(kIleri)))
	if err := Dogrula(&kIleri, time.Now()); err != nil {
		t.Fatalf("bilinmeyen izinli geçerli imza forward-compatible kabul edilmeliydi: %v", err)
	}

	// Özel/yerel IP ve userinfo URL'leri reddedilmeli.
	for _, kotuURL := range []string{
		"https://127.0.0.1/a.and",
		"https://192.168.1.5/a.and",
		"https://user:pass@example.com/a.and",
	} {
		if _, err := mAlici.Yayinla(ctx, Girdi{
			Ad: "bad_url", Etiket: "Bad", Surum: "1.0.0", IndirmeURL: kotuURL, SHA256: testHash("u"),
		}); err == nil {
			t.Errorf("%q vitrin URL'i reddedilmeliydi", kotuURL)
		}
	}

	// Yayıncı kotası (maxYayinciKayit = 30) aşımını ağdan gelen kayıtlar için ve hızlı yayınla->kaldır->yayınla monotonikliğini doğrula.
	for i := 0; i < maxYayinciKayit; i++ {
		if _, err := mAlici.Yayinla(ctx, Girdi{
			Ad:         fmt.Sprintf("app_%02d", i),
			Etiket:     fmt.Sprintf("App %02d", i),
			Surum:      "1.0.0",
			IndirmeURL: fmt.Sprintf("https://example.com/app_%02d.and", i),
			SHA256:     testHash(fmt.Sprintf("app_%02d", i)),
		}); err != nil {
			t.Fatalf("%d. uygulama yayınlanamadı: %v", i, err)
		}
	}
	kTasan := kYasakli
	kTasan.Yayinci = hex.EncodeToString(idTemiz.PublicKey())
	kTasan.Ad = "app_tasan"
	kTasan.Guncellendi = time.Now().UTC()
	kTasan.Imza = hex.EncodeToString(ed25519.Sign(idTemiz.PrivateKey(), vitrinImzaVerisi(kTasan)))
	if mAlici.kabulEt(&kTasan, true) {
		t.Fatal("ağdan gelen maxYayinciKayit aşımı reddedilmeliydi")
	}
	if _, err := mAlici.Kaldir(ctx, "app_00"); err != nil {
		t.Fatalf("Kaldir: %v", err)
	}
	if _, err := mAlici.Yayinla(ctx, Girdi{
		Ad: "app_00", Etiket: "App 00 Yeniden", Surum: "1.0.1", IndirmeURL: "https://example.com/app_00.and", SHA256: testHash("yeniden"),
	}); err != nil {
		t.Fatalf("hızlı yayınla->kaldır->yayınla monotonik zaman damgasıyla çalışmalıydı: %v", err)
	}
}
