package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	AndroidAPKAsset      = "AND-android.apk"
	androidSumsAsset     = "AND-android-SHA256SUMS.txt"
	androidSigAsset      = "AND-android-SHA256SUMS.txt.sig"
	androidLatestRelease = "android-latest"
)

// MobilGuncelleme, Android cihazı için bulunan bir APK güncellemesidir.
type MobilGuncelleme struct {
	Surum   string `json:"surum"`
	Etiket  string `json:"etiket"`
	Derleme string `json:"derleme,omitempty"`
	APKURL  string `json:"apk_url"`
	SumsURL string `json:"sums_url"`
	SigURL  string `json:"sig_url,omitempty"`
	Imzali  bool   `json:"imzali"`
}

var shaMetinDeseni = regexp.MustCompile("(?i)`([0-9a-f]{7,40})`")

// MobilKontrol, Android için daha yeni bir APK yayınlanıp yayınlanmadığını
// denetler. Resmi imzalı sürümler (UpdateSigningKeyHex dolu) yalnızca imzalı
// v*.*.* sürümlerine bakar; CI ön sürümleri (Derleme dolu, imzasız) önce
// APK içeren yeni bir sürümü, yoksa android-latest ön sürümünü denetler.
// Yerel geliştirme derlemeleri (Derleme boş veya "+" ekli) nil döner.
func MobilKontrol(ctx context.Context) (*MobilGuncelleme, error) {
	if GitHubRepo == "" {
		return nil, nil
	}
	resmiImzali := UpdateSigningKeyHex != ""
	derleme := DerlemeKodu()
	if !resmiImzali && (derleme == "" || strings.HasSuffix(derleme, "+")) {
		return nil, nil
	}

	latest, err := surumGetir(ctx, "https://api.github.com/repos/"+GitHubRepo+"/releases/latest")
	if err != nil {
		return nil, err
	}
	if latest != nil && latest.TagName != "" && isNewer(latest.TagName, Version) {
		if g := mobilYayindan(latest, resmiImzali); g != nil {
			return g, nil
		}
	}
	if resmiImzali {
		return nil, nil
	}

	pre, err := surumGetir(ctx, "https://api.github.com/repos/"+GitHubRepo+"/releases/tags/"+androidLatestRelease)
	if err != nil || pre == nil {
		return nil, err
	}
	g := mobilYayindan(pre, false)
	if g == nil {
		return nil, nil
	}
	uzakKod := uzakDerlemeKodu(pre)
	if uzakKod == "" || strings.EqualFold(uzakKod, derleme) {
		return nil, nil
	}
	g.Derleme = uzakKod
	g.Surum = "main · " + uzakKod
	return g, nil
}

func surumGetir(ctx context.Context, adres string) (*ReleaseInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adres, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AND/"+Version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api: %d", resp.StatusCode)
	}
	var info ReleaseInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

func mobilYayindan(info *ReleaseInfo, imzaGerekli bool) *MobilGuncelleme {
	apkURL := assetURL(info, AndroidAPKAsset)
	if apkURL == "" || !indirmeAdresiGuvenli(apkURL) {
		return nil
	}
	sumsURL := assetURL(info, androidSumsAsset)
	sigURL := assetURL(info, androidSigAsset)
	if sumsURL == "" {
		sumsURL = assetURL(info, checksumAssetName)
		if sigURL == "" {
			sigURL = assetURL(info, signatureAssetName)
		}
	}
	if sumsURL == "" || !indirmeAdresiGuvenli(sumsURL) {
		return nil
	}
	if imzaGerekli && (sigURL == "" || !indirmeAdresiGuvenli(sigURL)) {
		return nil
	}
	return &MobilGuncelleme{
		Surum:   info.TagName,
		Etiket:  info.TagName,
		APKURL:  apkURL,
		SumsURL: sumsURL,
		SigURL:  sigURL,
		Imzali:  imzaGerekli,
	}
}

func uzakDerlemeKodu(info *ReleaseInfo) string {
	if m := shaMetinDeseni.FindStringSubmatch(info.Body); len(m) == 2 {
		return kisaKod(m[1])
	}
	c := strings.TrimSpace(info.TargetCommitish)
	if len(c) >= 7 && hexMi(c) {
		return kisaKod(c)
	}
	return ""
}

func hexMi(s string) bool {
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return s != ""
}

// MobilIndir, APK'yı SHA256SUMS.txt (ve imza anahtarı gömülüyse .sig) ile
// doğrulayarak hedefYol'a atomik biçimde kaydeder.
func MobilIndir(ctx context.Context, g *MobilGuncelleme, hedefYol string) error {
	if g == nil || g.APKURL == "" || g.SumsURL == "" {
		return fmt.Errorf("geçersiz güncelleme bilgisi")
	}
	if !indirmeAdresiGuvenli(g.APKURL) || !indirmeAdresiGuvenli(g.SumsURL) {
		return fmt.Errorf("güvenilmeyen indirme adresi")
	}
	if (g.Imzali || UpdateSigningKeyHex != "") && !indirmeAdresiGuvenli(g.SigURL) {
		return fmt.Errorf("güvenilmeyen indirme adresi")
	}
	sumsRaw, err := fetchSmall(ctx, g.SumsURL, 1<<16)
	if err != nil {
		return fmt.Errorf("özet dosyası indirilemedi: %w", err)
	}
	if g.Imzali || UpdateSigningKeyHex != "" {
		if err := imzaAdrestenDogrula(ctx, g.SigURL, sumsRaw); err != nil {
			return err
		}
	}
	sums := parseChecksums(sumsRaw)
	want, ok := sums[AndroidAPKAsset]
	if !ok {
		return fmt.Errorf("özet dosyasında %s bulunamadı", AndroidAPKAsset)
	}
	if err := os.MkdirAll(filepath.Dir(hedefYol), 0o755); err != nil {
		return err
	}
	gecici := hedefYol + ".part"
	_ = os.Remove(gecici)
	if err := downloadFile(ctx, g.APKURL, gecici); err != nil {
		_ = os.Remove(gecici)
		return fmt.Errorf("APK indirilemedi: %w", err)
	}
	got, err := sha256File(gecici)
	if err != nil {
		_ = os.Remove(gecici)
		return err
	}
	if !strings.EqualFold(got, want) {
		_ = os.Remove(gecici)
		return fmt.Errorf("APK özeti uyuşmuyor (beklenen %s, hesaplanan %s)", want, got)
	}
	if err := os.Chmod(gecici, 0o644); err != nil {
		_ = os.Remove(gecici)
		return err
	}
	_ = os.Remove(hedefYol)
	if err := os.Rename(gecici, hedefYol); err != nil {
		_ = os.Remove(gecici)
		return err
	}
	return nil
}
