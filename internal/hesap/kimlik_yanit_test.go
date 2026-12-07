package hesap

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/esle"
)

// TestKimlikYanitla: AND açıkken çalışan yanıtlayıcı, aynı kimliği
// kurtarma kodundan üreten cihaza bu cihazdaki şifreli kimlik dosyasını,
// görünen adı ve cihaz adını verir.
func TestKimlikYanitla(t *testing.T) {
	id, _ := stdcrypto.GenerateIdentity()
	id.SetName("Umut")
	dosya := filepath.Join(t.TempDir(), "identity.dat")
	if err := id.SaveEncrypted(dosya, "bilgisayar-sifresi"); err != nil {
		t.Fatal(err)
	}
	y, err := KimlikYanitlayici(id, dosya, func(a *esle.KimlikAyar) { a.Dinle, a.UDPPort = "127.0.0.1", -1 })
	if err != nil {
		t.Fatal(err)
	}
	defer y.Kapat()
	port := y.Port()

	telefon, err := stdcrypto.RestoreFromRecovery(id.RecoveryCode())
	if err != nil {
		t.Fatal(err)
	}
	p, err := esle.KimlikIsteAdres(context.Background(), "127.0.0.1:"+strconv.Itoa(port), telefon.PrivateKey())
	if err != nil {
		t.Fatal(err)
	}
	blob, _ := os.ReadFile(dosya)
	if !bytes.Equal(p.Kimlik, blob) || p.Ad != "Umut" || p.Gonderen != CihazAdi() {
		t.Fatalf("paket = ad %q, gönderen %q, dosya aynı %v", p.Ad, p.Gonderen, bytes.Equal(p.Kimlik, blob))
	}
	acilan, err := stdcrypto.DecryptIdentity(p.Kimlik, "bilgisayar-sifresi")
	if err != nil || !bytes.Equal(acilan.PublicKey(), telefon.PublicKey()) {
		t.Fatalf("gelen dosya bilgisayardaki şifreyle aynı kimliği açmalı: %v", err)
	}
}
