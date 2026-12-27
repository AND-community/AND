package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestKatmanGecisKarari(t *testing.T) {
	dir := t.TempDir()
	sistemExe := filepath.Join(dir, "usr-bin-and")
	katmanExe := filepath.Join(dir, "local-share-and")
	surumDosyasi := filepath.Join(dir, ".surum")

	if err := os.WriteFile(katmanExe, []byte("yeni ikili"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := katmanSurumuYaz(surumDosyasi, "v1.2.5"); err != nil {
		t.Fatal(err)
	}

	hedef, gec := katmanGecisKarari(sistemExe, "v1.2.4", katmanExe, surumDosyasi, nil)
	if !gec || hedef != katmanExe {
		t.Fatalf("daha yeni katmana geçilmeliydi; hedef=%q gec=%v", hedef, gec)
	}

	// Aynı ya da daha eski katman devralınmamalı ve .surum temizlenmeli.
	if _, gec := katmanGecisKarari(sistemExe, "v1.2.5", katmanExe, surumDosyasi, nil); gec {
		t.Fatal("aynı sürümde katmana geçilmemeliydi")
	}
	if _, err := os.Stat(surumDosyasi); !os.IsNotExist(err) {
		t.Fatalf("aynı sürümde .surum silinmeliydi: %v", err)
	}

	// Katman dosyası yeniden yazılsa bile kendisi çalışıyorken geçmemeli.
	if err := katmanSurumuYaz(surumDosyasi, "v1.3.0"); err != nil {
		t.Fatal(err)
	}
	if _, gec := katmanGecisKarari(katmanExe, "v1.2.4", katmanExe, surumDosyasi, nil); gec {
		t.Fatal("katman kendisini yeniden başlatmamalıydı")
	}

	// Çalıştırılabilir değilse veya dosya yoksa geçmemeli.
	if _, gec := katmanGecisKarari(sistemExe, "v1.2.4", katmanExe, surumDosyasi, func(os.FileInfo) bool { return false }); gec {
		t.Fatal("çalıştırılabilir olmayan katmana geçilmemeliydi")
	}
	if err := os.Remove(katmanExe); err != nil {
		t.Fatal(err)
	}
	if _, gec := katmanGecisKarari(sistemExe, "v1.2.4", katmanExe, surumDosyasi, nil); gec {
		t.Fatal("olmayan katman ikilisine geçilmemeliydi")
	}
}

func TestApply_UygularVeYenidenBaslatmaHedefiniKaydeder(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	anahtarKur(t, hex.EncodeToString(pub))

	eskiAdres := indirmeAdresiGuvenli
	indirmeAdresiGuvenli = func(string) bool { return true }
	t.Cleanup(func() { indirmeAdresiGuvenli = eskiAdres })

	dir := t.TempDir()
	mevcutExe := filepath.Join(dir, "and-mevcut")
	if err := os.WriteFile(mevcutExe, []byte("eski"), 0o755); err != nil {
		t.Fatal(err)
	}
	eskiExeFn := mevcutExeYolu
	mevcutExeYolu = func() (string, error) { return mevcutExe, nil }
	t.Cleanup(func() {
		mevcutExeYolu = eskiExeFn
		sonGuncelExeAyarla("")
	})

	yeniIcerik := []byte("yeni imzali binary v1.2.5")
	ozet := sha256.Sum256(yeniIcerik)
	sums := []byte(hex.EncodeToString(ozet[:]) + "  " + AssetName() + "\n" + hex.EncodeToString(ozet[:]) + "  AND-v1.2.5-" + runtime.GOOS + "-" + runtime.GOARCH + ".zip\n")
	imza := ed25519.Sign(priv, sums)

	mux := http.NewServeMux()
	mux.HandleFunc("/bin", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(yeniIcerik) })
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(sums) })
	mux.HandleFunc("/sig", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(imza) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	info := &ReleaseInfo{
		TagName: "v1.2.5",
		Assets: []Asset{
			{Name: AssetName(), BrowserDownloadURL: srv.URL + "/bin"},
			{Name: checksumAssetName, BrowserDownloadURL: srv.URL + "/sums"},
			{Name: signatureAssetName, BrowserDownloadURL: srv.URL + "/sig"},
		},
	}

	if err := Apply(context.Background(), info); err != nil {
		t.Fatalf("Apply başarısız: %v", err)
	}
	okunan, err := os.ReadFile(mevcutExe)
	if err != nil {
		t.Fatal(err)
	}
	if string(okunan) != string(yeniIcerik) {
		t.Fatalf("exe içeriği güncellenmedi: %q", string(okunan))
	}
	if !katmanYoluEslesir(sonGuncelExeOku(), mevcutExe) {
		t.Fatalf("sonGuncelExeOku() = %q; %q beklenirdi", sonGuncelExeOku(), mevcutExe)
	}
}
