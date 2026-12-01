package pluginapi

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"net/http"
	"testing"
)

// imzaSunucusu, Ed25519 anahtarıyla imzalayan bir test sunucusu başlatır.
func imzaSunucusu(t *testing.T, dataDir string, imzalayan bool) (srv *Server, addr, ana string, pub ed25519.PublicKey) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	srv = NewServer(&mockID{name: "ben", peerID: "12D3KooWBen", pubKeyHex: hex.EncodeToString(pub)}, &mockForum{}, nil, nil, nil, nil, nil, dataDir, nil)
	if imzalayan {
		srv.ImzalayiciAyarla(func(b []byte) []byte { return ed25519.Sign(priv, b) })
	}
	addr, ana, err = srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return srv, addr, ana, pub
}

// TestImza_IzinVeAlanAyirici: imza yalnızca imza izniyle alınır; AND veriyi
// olduğu gibi değil, alan ayırıcı ve eklentinin adıyla imzalar — imza ne ham
// veri için ne de başka bir eklentinin adı için geçerlidir.
func TestImza_IzinVeAlanAyirici(t *testing.T) {
	srv, addr, _, pub := imzaSunucusu(t, "", true)
	veri := []byte("kayıt verisi")

	izinsiz, _ := izinliIstemci(t, srv, addr)
	if _, err := izinsiz.Sign(veri); durumKodu(err) != http.StatusForbidden {
		t.Fatalf("imza izni olmadan imzalanmamalı: %v", err)
	}

	c, _ := izinliIstemci(t, srv, addr, IzinImza)
	y, err := c.Sign(veri)
	if err != nil {
		t.Fatal(err)
	}
	if y.PeerID != "12D3KooWBen" || y.AcikAnahtar != hex.EncodeToString(pub) {
		t.Errorf("yanıt %+v", y)
	}
	if !ed25519.Verify(pub, EklentiImzaVerisi("deneme", veri), y.Imza) {
		t.Fatal("imza, alan ayırıcı ve eklenti adıyla doğrulanmalı")
	}
	if ed25519.Verify(pub, veri, y.Imza) {
		t.Fatal("imza ham veri için geçerli olmamalı")
	}
	if ed25519.Verify(pub, EklentiImzaVerisi("baska", veri), y.Imza) {
		t.Fatal("imza başka bir eklentinin adı için geçerli olmamalı")
	}

	// Eklenti, başka bir eklentinin adıyla imzalatamaz: ad anahtardan gelir.
	y2, err := c.SignFor("baska", veri)
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, EklentiImzaVerisi("deneme", veri), y2.Imza) {
		t.Fatal("eklentinin verdiği ad yok sayılmalı")
	}
}

// TestImza_TamYetki: AND'ın kendisi ve harici araçlar (tam yetki) adı
// kendileri verir; ad verilmezse istek reddedilir.
func TestImza_TamYetki(t *testing.T) {
	_, addr, ana, pub := imzaSunucusu(t, "", true)
	c := NewClient(addr, ana)
	if _, err := c.Sign([]byte("x")); durumKodu(err) != http.StatusBadRequest {
		t.Fatalf("tam yetkide eklenti adı gerekli: %v", err)
	}
	y, err := c.SignFor("DeltaX", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, EklentiImzaVerisi("DeltaX", []byte("x")), y.Imza) {
		t.Fatal("verilen adla doğrulanmalı")
	}
	if _, err := c.SignFor("kötü\x00ad", []byte("x")); durumKodu(err) != http.StatusBadRequest {
		t.Fatalf("NUL içeren ad reddedilmeli: %v", err)
	}
	if _, err := c.SignFor("DeltaX", bytes.Repeat([]byte("x"), maxImzaVerisi+1)); err == nil {
		t.Fatal("çok büyük veri reddedilmeli")
	}
}

func TestImza_ImzalayiciYoksa(t *testing.T) {
	_, addr, ana, _ := imzaSunucusu(t, "", false)
	if _, err := NewClient(addr, ana).SignFor("DeltaX", []byte("x")); durumKodu(err) != http.StatusServiceUnavailable {
		t.Fatalf("imzalayıcı yokken 503 beklenirdi: %v", err)
	}
}

func TestEklentiImzaVerisi(t *testing.T) {
	got := EklentiImzaVerisi("DeltaX", []byte("veri"))
	if string(got) != "AND-EKLENTI-IMZA/1\x00DeltaX\x00veri" {
		t.Fatalf("%q", got)
	}
}

// TestHariciIstemci: harici dinleyiciye (ayardan açık) NewHariciClient ile
// bağlanılır ve tam yetkiyle imzalatılır.
func TestHariciIstemci(t *testing.T) {
	t.Setenv("AND_ENABLE_EXTERNAL_API", "")
	dir := t.TempDir()
	if err := hariciAyariKaydet(dir, true); err != nil {
		t.Fatal(err)
	}
	_, _, _, pub := imzaSunucusu(t, dir, true)
	c := NewHariciClient(dir)
	if _, err := c.Identity(); err != nil {
		t.Fatalf("harici istemci bağlanamadı: %v", err)
	}
	y, err := c.SignFor("DeltaX", []byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if !ed25519.Verify(pub, EklentiImzaVerisi("DeltaX", []byte("x")), y.Imza) {
		t.Fatal("harici imza doğrulanmalı")
	}
}
