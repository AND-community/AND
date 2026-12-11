package vitrin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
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
	m, err := Yeni(id, nil, nil, db)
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
	m2, err := Yeni(id, nil, nil, db)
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

	m1, err := Yeni(id1, nil, h1, nil)
	if err != nil {
		t.Fatal(err)
	}
	m2, err := Yeni(id2, nil, h2, nil)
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
