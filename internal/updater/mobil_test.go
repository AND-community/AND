package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type sahteYanit struct {
	kod   int
	govde string
}

type sahteYonlendirici struct {
	yanitlar map[string]sahteYanit
}

func (s *sahteYonlendirici) RoundTrip(r *http.Request) (*http.Response, error) {
	y, ok := s.yanitlar[r.URL.String()]
	if !ok {
		return &http.Response{StatusCode: 404, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	}
	return &http.Response{StatusCode: y.kod, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(y.govde)), Request: r}, nil
}

func sahteAPKTransport(t *testing.T, yanitlar map[string]sahteYanit) {
	t.Helper()
	eski := http.DefaultClient.Transport
	http.DefaultClient.Transport = &sahteYonlendirici{yanitlar: yanitlar}
	t.Cleanup(func() { http.DefaultClient.Transport = eski })
	eskiAdres := indirmeAdresiGuvenli
	indirmeAdresiGuvenli = guvenliIndirmeAdresi
	t.Cleanup(func() { indirmeAdresiGuvenli = eskiAdres })
}

func testSurumJSON(t *testing.T, r ReleaseInfo) string {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRestartArgs_GirisBayragiSilinir(t *testing.T) {
	got := restartArgs([]string{"--masaustu", "--giris", "and://giris?x=1", "--giris=and://giris?y=2", "--terminal"})
	want := []string{"--masaustu", "--terminal"}
	if !slices.Equal(got, want) {
		t.Fatalf("restartArgs = %v, beklenen %v", got, want)
	}
}

func TestMobilKontrol_DevAndroidLatestVeAPKIndir(t *testing.T) {
	apkIcerik := "sahte-android-apk-baytlari"
	sum := sha256.Sum256([]byte(apkIcerik))
	sumsMetni := hex.EncodeToString(sum[:]) + "  " + AndroidAPKAsset + "\n"

	eskiDerleme := Derleme
	eskiVer := Version
	Derleme = "1111111aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	Version = "v0.1.0"
	t.Cleanup(func() { Derleme = eskiDerleme; Version = eskiVer })
	anahtarKur(t, "")

	apkURL := "https://github.com/AND-community/AND/releases/download/android-latest/" + AndroidAPKAsset
	sumsURL := "https://github.com/AND-community/AND/releases/download/android-latest/" + checksumAssetName

	sahteAPKTransport(t, map[string]sahteYanit{
		"https://api.github.com/repos/AND-community/AND/releases/latest": {404, ""},
		"https://api.github.com/repos/AND-community/AND/releases/tags/android-latest": {200, testSurumJSON(t, ReleaseInfo{
			TagName: "android-latest",
			Body:    "AND Android APK — `2222222`.",
			Assets: []Asset{
				{Name: AndroidAPKAsset, BrowserDownloadURL: apkURL},
				{Name: checksumAssetName, BrowserDownloadURL: sumsURL},
			},
		})},
		sumsURL: {200, sumsMetni},
		apkURL:  {200, apkIcerik},
	})

	g, err := MobilKontrol(context.Background())
	if err != nil || g == nil {
		t.Fatalf("MobilKontrol güncelleme bulmalıydı: g=%+v err=%v", g, err)
	}
	if g.Derleme != "2222222" || g.Etiket != "android-latest" {
		t.Fatalf("beklenmeyen güncelleme: %+v", g)
	}

	hedef := filepath.Join(t.TempDir(), "guncelleme", AndroidAPKAsset)
	if err := MobilIndir(context.Background(), g, hedef); err != nil {
		t.Fatalf("MobilIndir hatası: %v", err)
	}
	okunan, err := os.ReadFile(hedef)
	if err != nil || string(okunan) != apkIcerik {
		t.Fatalf("indirilen APK eşleşmiyor: err=%v len=%d", err, len(okunan))
	}
}

func TestMobilKontrol_AyniDerlemeGuncellemez(t *testing.T) {
	eskiDerleme := Derleme
	eskiVer := Version
	Derleme = "2222222bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	Version = "v0.1.0"
	t.Cleanup(func() { Derleme = eskiDerleme; Version = eskiVer })
	anahtarKur(t, "")

	sahteAPKTransport(t, map[string]sahteYanit{
		"https://api.github.com/repos/AND-community/AND/releases/tags/android-latest": {200, testSurumJSON(t, ReleaseInfo{
			TagName: "android-latest",
			Body:    "AND Android APK — `2222222`.",
			Assets: []Asset{
				{Name: AndroidAPKAsset, BrowserDownloadURL: "https://github.com/AND-community/AND/releases/download/android-latest/" + AndroidAPKAsset},
				{Name: checksumAssetName, BrowserDownloadURL: "https://github.com/AND-community/AND/releases/download/android-latest/" + checksumAssetName},
			},
		})},
	})

	g, err := MobilKontrol(context.Background())
	if err != nil || g != nil {
		t.Fatalf("aynı derlemede güncelleme olmamalıydı: g=%+v err=%v", g, err)
	}
}

func TestMobilKontrol_ResmiImzaliSurumVeImzaDogrulama(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	anahtarKur(t, hex.EncodeToString(pub))
	eskiVer := Version
	Version = "v1.1.0"
	t.Cleanup(func() { Version = eskiVer })

	apkIcerik := "imzali-apk"
	sum := sha256.Sum256([]byte(apkIcerik))
	sumsMetni := hex.EncodeToString(sum[:]) + "  " + AndroidAPKAsset + "\n"
	sigHex := hex.EncodeToString(ed25519.Sign(priv, []byte(sumsMetni)))

	apkURL := "https://github.com/AND-community/AND/releases/download/v1.2.0/" + AndroidAPKAsset
	sumsURL := "https://github.com/AND-community/AND/releases/download/v1.2.0/" + androidSumsAsset
	sigURL := "https://github.com/AND-community/AND/releases/download/v1.2.0/" + androidSigAsset

	sahteAPKTransport(t, map[string]sahteYanit{
		"https://api.github.com/repos/AND-community/AND/releases/latest": {200, testSurumJSON(t, ReleaseInfo{
			TagName: "v1.2.0",
			Assets: []Asset{
				{Name: AndroidAPKAsset, BrowserDownloadURL: apkURL},
				{Name: androidSumsAsset, BrowserDownloadURL: sumsURL},
				{Name: androidSigAsset, BrowserDownloadURL: sigURL},
			},
		})},
		sumsURL: {200, sumsMetni},
		sigURL:  {200, sigHex},
		apkURL:  {200, apkIcerik},
	})

	g, err := MobilKontrol(context.Background())
	if err != nil || g == nil || g.Surum != "v1.2.0" || !g.Imzali {
		t.Fatalf("imzalı sürüm bulunmalıydı: g=%+v err=%v", g, err)
	}
	hedef := filepath.Join(t.TempDir(), AndroidAPKAsset)
	if err := MobilIndir(context.Background(), g, hedef); err != nil {
		t.Fatalf("imzalı APK indirme hatası: %v", err)
	}

	// Bozuk imza reddedilmeli.
	sahteAPKTransport(t, map[string]sahteYanit{
		sumsURL: {200, sumsMetni},
		sigURL:  {200, strings.Repeat("00", 64)},
		apkURL:  {200, apkIcerik},
	})
	if err := MobilIndir(context.Background(), g, filepath.Join(t.TempDir(), AndroidAPKAsset)); err == nil {
		t.Fatal("bozuk imzalı APK reddedilmeliydi")
	}
}
