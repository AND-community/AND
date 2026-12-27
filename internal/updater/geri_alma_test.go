package updater

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// yenidenYayimlanmis, surum için imzalanmış özet dosyasını ve dosyaları etiket
// adıyla sunan bir yayın kurar.
func yenidenYayimlanmis(t *testing.T, surum, etiket string) *ReleaseInfo {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	anahtarKur(t, hex.EncodeToString(pub))
	paket := "AND-" + surum + "-" + runtime.GOOS + "-" + runtime.GOARCH + ".zip"
	info := eklentiSurumu(t, map[string][]byte{
		paket:                         []byte("paket"),
		AssetName():                   []byte("program"),
		EklentiAssetAdi("gazetez"):    []byte("gazetez programı"),
		eklentiManifestAdi("gazetez"): []byte(`{"name":"gazetez"}`),
	})
	info.TagName = etiket
	ozetler, err := fetchSmall(context.Background(), assetURL(info, checksumAssetName), 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	imza := ed25519.Sign(priv, ozetler)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(imza) }))
	t.Cleanup(srv.Close)
	info.Assets = append(info.Assets, Asset{Name: signatureAssetName, BrowserDownloadURL: srv.URL + "/imza"})
	return info
}

// TestEskiImzaliSurumYeniDiyeKurulamaz: imza yalnızca dosyaların özetlerini
// kapsar. GitHub hesabını ele geçiren ama imza anahtarı olmayan biri, açığı
// bilinen eski bir sürümün imzalı dosyalarını yeni bir etiketle yayımlayıp
// herkesi o sürüme döndürebilirdi. İmzalı özet dosyası etiketin sürümünün
// paketini içermiyorsa yayın reddedilir.
func TestEskiImzaliSurumYeniDiyeKurulamaz(t *testing.T) {
	info := yenidenYayimlanmis(t, "v1.3.8", "v1.4.0")
	program := filepath.Join(t.TempDir(), "and")
	if err := os.WriteFile(program, []byte("program"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := verifyChecksum(t.Context(), info, AssetName(), program); err == nil || !strings.Contains(err.Error(), "v1.4.0") {
		t.Fatalf("eski sürümün dosyaları yeni etiketle kabul edilmemeli: %v", err)
	}
	h := kurulu(t, "gazetez", []byte("gazetez eski"), nil)
	if guncel, _ := ApplyPlugins(t.Context(), info, []EklentiHedefi{h}); len(guncel) != 0 {
		t.Fatal("eklenti de güncellenmemeli")
	}
	if _, err := ResmiEklentiler(t.Context(), info, []string{"gazetez"}); err == nil {
		t.Fatal("eklenti listesi de alınmamalı")
	}
}

func TestKendiEtiketiyleYayimlananSurumKurulur(t *testing.T) {
	info := yenidenYayimlanmis(t, "v1.4.0", "v1.4.0")
	program := filepath.Join(t.TempDir(), "and")
	if err := os.WriteFile(program, []byte("program"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := verifyChecksum(t.Context(), info, AssetName(), program); err != nil {
		t.Fatalf("sürüm kabul edilmeli: %v", err)
	}
	if l, err := ResmiEklentiler(t.Context(), info, []string{"gazetez"}); err != nil || len(l) != 1 {
		t.Fatalf("eklenti listesi alınmalı: %v %v", l, err)
	}
}
