package updater

// resmi.go — resmi eklentilerin isteğe bağlı kurulumu. Hazır sürüm arşivi
// yalnızca AND'ı taşır; resmi eklentiler AND'ın KENDİ sürümünün GitHub
// yayınındaki dosyalardan (and-plugin-<ad>_<os>_<arch>, and-plugin-<ad>.json)
// kurulur. Hepsi, otomatik güncellemenin kullandığı imzalı SHA256SUMS.txt'ye
// karşı denetlenir: eklenti listesi (manifestler) de, programlar da. Böylece
// kurulan eklenti AND'la aynı sürümden gelir ve eklenti API'si ile uyumludur.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/lucian95511/and/dil"
)

// ErrResmiSurumDegil, bu derlemenin imza anahtarı gömülü bir resmi sürüm
// olmamasıdır (ör. kaynaktan derlenmiş): resmi eklentileri doğrulayamaz,
// bu yüzden kuramaz.
var ErrResmiSurumDegil = errors.New("updater: resmi sürüm değil")

// ResmiEklenti, AND'ın sürümünde yayımlanan bir eklentidir.
type ResmiEklenti struct {
	Ad string
	// Manifest, eklentinin imzalı özet dosyasıyla doğrulanmış plugin.json
	// içeriğidir.
	Manifest []byte
}

// KendiSurumu, bu derlemenin sürümünün (Version) GitHub yayınıdır. Yalnızca
// imza anahtarı gömülü resmi sürümler sorar; ötekiler ErrResmiSurumDegil alır.
func KendiSurumu(ctx context.Context) (*ReleaseInfo, error) {
	if GitHubRepo == "" || UpdateSigningKeyHex == "" {
		return nil, ErrResmiSurumDegil
	}
	adres := "https://api.github.com/repos/" + GitHubRepo + "/releases/tags/" + url.PathEscape(Version)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adres, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AND/"+Version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.New(dil.F("GitHub'a ulaşılamadı: %v", err))
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, errors.New(dil.F("AND %s sürümünün yayını GitHub'da bulunamadı.", Version))
	default:
		return nil, errors.New(dil.F("GitHub yanıt vermedi (HTTP %d); biraz sonra yeniden dene.", resp.StatusCode))
	}
	var info ReleaseInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

// ResmiEklentiler, adlar arasından bu sürümde bu platform için yayımlanan
// eklentileri, doğrulanmış manifestleriyle döner. Sürümde olmayan ad atlanır.
func ResmiEklentiler(ctx context.Context, info *ReleaseInfo, adlar []string) ([]ResmiEklenti, error) {
	sums, err := ozetleriAl(ctx, info)
	if err != nil {
		return nil, errors.New(dil.F("Sürümün özet dosyası doğrulanamadı: %v", err))
	}
	var out []ResmiEklenti
	for _, ad := range adlar {
		if assetURL(info, EklentiAssetAdi(ad)) == "" {
			continue
		}
		m, err := manifestAl(ctx, info, sums, ad)
		if err != nil {
			return nil, err
		}
		out = append(out, ResmiEklenti{Ad: ad, Manifest: m})
	}
	return out, nil
}

// manifestAl, eklentinin sürümdeki manifestini indirir ve özet dosyasına
// karşı denetler.
func manifestAl(ctx context.Context, info *ReleaseInfo, sums map[string]string, ad string) ([]byte, error) {
	adi := eklentiManifestAdi(ad)
	mURL := assetURL(info, adi)
	want, ok := sums[adi]
	if mURL == "" || !ok || !indirmeAdresiGuvenli(mURL) {
		return nil, errors.New(dil.F("%s doğrulanamıyor", adi))
	}
	data, err := fetchSmall(ctx, mURL, 64<<10)
	if err != nil {
		return nil, errors.New(dil.F("%s indirilemedi: %v", adi, err))
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), want) {
		return nil, errors.New(dil.F("%s doğrulanamıyor", adi))
	}
	return data, nil
}

// ResmiEklentiKur, ad'lı resmi eklentiyi info'daki sürümden indirip dizin/ad/
// klasörüne kurar (orada eski bir kopyası varsa yerine koyar) ve programın
// yolunu döner. Program ve manifest yerine konmadan önce imzalı özet
// dosyasıyla doğrulanır; doğrulanamazsa hiçbir şey yazılmaz.
func ResmiEklentiKur(ctx context.Context, info *ReleaseInfo, ad, dizin string) (string, error) {
	if ad == "" || ad != filepath.Base(ad) || strings.ContainsAny(ad, `/\:`) || strings.HasPrefix(ad, ".") {
		return "", fmt.Errorf("updater: geçersiz eklenti adı %q", ad)
	}
	sums, err := ozetleriAl(ctx, info)
	if err != nil {
		return "", errors.New(dil.F("Sürümün özet dosyası doğrulanamadı: %v", err))
	}
	asset := EklentiAssetAdi(ad)
	dlURL := assetURL(info, asset)
	if dlURL == "" {
		return "", errors.New(dil.F("%s bu sürümde bu bilgisayar için yayımlanmamış.", ad))
	}
	want, ok := sums[asset]
	if !ok || !indirmeAdresiGuvenli(dlURL) {
		return "", errors.New(dil.F("%s doğrulanamıyor", asset))
	}
	manifest, err := manifestAl(ctx, info, sums, ad)
	if err != nil {
		return "", err
	}

	klasor := filepath.Join(dizin, ad)
	if err := os.MkdirAll(klasor, 0o755); err != nil {
		return "", errors.New(dil.F("AND'ın klasörüne yazılamıyor (%v). AND'ı yazma iznin olan bir klasöre taşıyıp yeniden dene.", err))
	}
	ext := ""
	if strings.HasSuffix(asset, ".exe") {
		ext = ".exe"
	}
	exe := filepath.Join(klasor, "and-plugin-"+ad+ext)
	tmp := exe + ".new"
	if err := downloadFile(ctx, dlURL, tmp); err != nil {
		os.Remove(tmp)
		return "", errors.New(dil.F("%s indirilemedi: %v", asset, err))
	}
	got, err := sha256File(tmp)
	if err != nil || !strings.EqualFold(got, want) {
		os.Remove(tmp)
		return "", errors.New(dil.F("%s doğrulanamıyor", asset))
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := dosyaDegistir(exe, tmp); err != nil {
		return "", err
	}
	// Manifest en son yazılır: o olmadan klasör eklenti sayılmaz, böylece
	// yarıda kalan bir kurulum yarım bir eklenti bırakmaz.
	if err := atomikYaz(filepath.Join(klasor, "plugin.json"), manifest); err != nil {
		return "", err
	}
	return exe, nil
}
