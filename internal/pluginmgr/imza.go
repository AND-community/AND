package pluginmgr

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/dosya"
)

const (
	// ImzaDosyasi, imzalı bir .and paketindeki Ed25519 geliştirici imzasıdır.
	ImzaDosyasi = "SIGNATURE.json"
	// ImzaAlgoritma, PaketImzasi.Algoritma için tek desteklenen değerdir.
	ImzaAlgoritma = "ed25519-sha256-v1"
	// ImzaSurumu, SIGNATURE.json şema sürümüdür.
	ImzaSurumu = 1

	imzaOnEki = "and-eklenti-paket-v1\n"
)

// ErrImzaAnahtariDegisti, imzalı kurulu bir eklentinin farklı veya imzasız bir
// paketle sessizce değiştirilmek istenmesidir (TOFU koruması).
var ErrImzaAnahtariDegisti = errors.New("pluginmgr: yayıncı imza anahtarı değişti")

// PaketDosya, paketin içindeki tek bir dosyanın özeti ve boyutudur.
type PaketDosya struct {
	Yol    string `json:"yol"`
	Boyut  int64  `json:"boyut"`
	SHA256 string `json:"sha256"`
}

// PaketImzasi, .and paketindeki tüm dosyaların bütünlüğünü ve yazarını
// doğrulayan Ed25519 imzasıdır.
type PaketImzasi struct {
	Surum     int               `json:"surum"`
	Algoritma string            `json:"algoritma"`
	Anahtar   string            `json:"anahtar"`
	Dosyalar  map[string]string `json:"dosyalar"`
	Imza      string            `json:"imza"`
}

// ImzaDurumu, ImzaDogrula sonucudur.
type ImzaDurumu struct {
	Imzali      bool
	AcikAnahtar string
	ParmakIzi   string
}

type anahtarKaydi struct {
	Surum       int    `json:"surum"`
	AcikAnahtar string `json:"acik_anahtar"`
	OzelAnahtar string `json:"ozel_anahtar"`
}

// AnahtarParmakIzi, Ed25519 açık anahtarının insan tarafından kolayca
// karşılaştırılabilen kısa SHA-256 parmak izidir (ör. "A1B2-C3D4-E5F6-0718").
func AnahtarParmakIzi(acikHex string) string {
	ham, err := hex.DecodeString(strings.TrimSpace(acikHex))
	if err != nil || len(ham) != ed25519.PublicKeySize {
		return ""
	}
	oz := sha256.Sum256(ham)
	h := strings.ToUpper(hex.EncodeToString(oz[:8]))
	return h[0:4] + "-" + h[4:8] + "-" + h[8:12] + "-" + h[12:16]
}

// AnahtarUret, yol'a bir Ed25519 eklenti imzalama anahtar çifti yazar (0600)
// ve açık anahtar ile kısa parmak izini döner.
func AnahtarUret(yol string) (acikHex, parmakIzi string, err error) {
	if strings.TrimSpace(yol) == "" {
		return "", "", errors.New(dil.T("anahtar dosyası yolu verilmedi"))
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	acikHex = hex.EncodeToString(pub)
	parmakIzi = AnahtarParmakIzi(acikHex)
	veri, err := json.MarshalIndent(anahtarKaydi{
		Surum:       ImzaSurumu,
		AcikAnahtar: acikHex,
		OzelAnahtar: hex.EncodeToString(priv),
	}, "", "  ")
	if err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(filepath.Dir(yol), 0o700); err != nil {
		return "", "", err
	}
	if err := dosya.AtomikYaz(yol, append(veri, '\n'), 0o600); err != nil {
		return "", "", err
	}
	return acikHex, parmakIzi, nil
}

// AnahtarOku, AnahtarUret ile oluşturulmuş bir anahtar dosyasını okur.
func AnahtarOku(yol string) (ed25519.PublicKey, ed25519.PrivateKey, error) {
	ham, err := os.ReadFile(yol)
	if err != nil {
		return nil, nil, err
	}
	var k anahtarKaydi
	if err := json.Unmarshal(ham, &k); err != nil {
		return nil, nil, errors.New(dil.F("imza anahtarı okunamadı: %v", err))
	}
	privBytes, err := hex.DecodeString(strings.TrimSpace(k.OzelAnahtar))
	if err != nil || len(privBytes) != ed25519.PrivateKeySize {
		return nil, nil, errors.New(dil.T("geçersiz eklenti imza anahtarı"))
	}
	priv := ed25519.PrivateKey(privBytes)
	pub := priv.Public().(ed25519.PublicKey)
	if k.AcikAnahtar != "" && !strings.EqualFold(k.AcikAnahtar, hex.EncodeToString(pub)) {
		return nil, nil, errors.New(dil.T("anahtar dosyasındaki açık ve özel anahtarlar eşleşmiyor"))
	}
	return pub, priv, nil
}

func imzalanacakMetin(dosyalar map[string]string) []byte {
	adlar := siraliAdlar(dosyalar)
	var b strings.Builder
	b.Grow(len(imzaOnEki) + len(adlar)*80)
	b.WriteString(imzaOnEki)
	for _, ad := range adlar {
		b.WriteString(strings.ToLower(dosyalar[ad]))
		b.WriteString("  ")
		b.WriteString(ad)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// PaketImzalaVeri, verilen dosya SHA-256 haritası için SIGNATURE.json baytlarını üretir.
func PaketImzalaVeri(dosyalar map[string]string, pub ed25519.PublicKey, priv ed25519.PrivateKey) ([]byte, error) {
	if len(pub) != ed25519.PublicKeySize || len(priv) != ed25519.PrivateKeySize {
		return nil, errors.New(dil.T("geçersiz eklenti imza anahtarı"))
	}
	temiz := make(map[string]string, len(dosyalar))
	for k, v := range dosyalar {
		if k == ImzaDosyasi || !gecerliOzet(v) {
			continue
		}
		temiz[filepath.ToSlash(k)] = strings.ToLower(v)
	}
	if len(temiz) == 0 {
		return nil, errors.New(dil.T("imzalanacak dosya yok"))
	}
	sig := ed25519.Sign(priv, imzalanacakMetin(temiz))
	pi := PaketImzasi{
		Surum:     ImzaSurumu,
		Algoritma: ImzaAlgoritma,
		Anahtar:   hex.EncodeToString(pub),
		Dosyalar:  temiz,
		Imza:      hex.EncodeToString(sig),
	}
	veri, err := json.MarshalIndent(pi, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(veri, '\n'), nil
}

// KlasorDosyaOzetleri, kok altındaki tüm normal dosyaların SHA-256 özetlerini
// sıralı biçimde döner; haric (varsa) slash göreli adları atlar.
func KlasorDosyaOzetleri(kok string, haric map[string]bool) (map[string]string, []PaketDosya, int64, error) {
	ozetler := map[string]string{}
	var liste []PaketDosya
	var toplam int64
	err := filepath.WalkDir(kok, func(yol string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.Type().IsRegular() {
			return nil
		}
		goreli, rerr := filepath.Rel(kok, yol)
		if rerr != nil {
			return rerr
		}
		ad := filepath.ToSlash(goreli)
		if haric != nil && haric[ad] {
			return nil
		}
		bilgi, err := d.Info()
		if err != nil {
			return err
		}
		oz, err := dosyaOzeti(yol)
		if err != nil {
			return err
		}
		ozetler[ad] = oz
		liste = append(liste, PaketDosya{
			Yol:    ad,
			Boyut:  bilgi.Size(),
			SHA256: oz,
		})
		toplam += bilgi.Size()
		return nil
	})
	if err != nil {
		return nil, nil, 0, err
	}
	slices.SortFunc(liste, func(a, b PaketDosya) int {
		return strings.Compare(a.Yol, b.Yol)
	})
	return ozetler, liste, toplam, nil
}

// ImzaDogrula, kok içindeki SIGNATURE.json imzasını ve tüm dosyaların SHA-256
// eşleşmesini doğrular. SIGNATURE.json yoksa hata döndürmez (Imzali: false).
func ImzaDogrula(kok string) (ImzaDurumu, error) {
	imzaYolu := filepath.Join(kok, ImzaDosyasi)
	ham, err := os.ReadFile(imzaYolu)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ImzaDurumu{}, nil
		}
		return ImzaDurumu{}, err
	}
	var pi PaketImzasi
	if err := json.Unmarshal(ham, &pi); err != nil {
		return ImzaDurumu{}, errors.New(dil.F("paket imzası okunamadı: %v", err))
	}
	if pi.Surum != ImzaSurumu || pi.Algoritma != ImzaAlgoritma {
		return ImzaDurumu{}, errors.New(dil.T("desteklenmeyen paket imza biçimi"))
	}
	pubBytes, err := hex.DecodeString(strings.TrimSpace(pi.Anahtar))
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return ImzaDurumu{}, errors.New(dil.T("paketteki geliştirici açık anahtarı geçersiz"))
	}
	sigBytes, err := hex.DecodeString(strings.TrimSpace(pi.Imza))
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return ImzaDurumu{}, errors.New(dil.T("paketin geliştirici imzası geçersiz"))
	}

	fiili, _, _, err := KlasorDosyaOzetleri(kok, map[string]bool{ImzaDosyasi: true})
	if err != nil {
		return ImzaDurumu{}, err
	}
	if len(fiili) != len(pi.Dosyalar) {
		return ImzaDurumu{}, errors.New(dil.T("paketin geliştirici imzası geçersiz ya da dosyalar değiştirilmiş"))
	}
	norm := make(map[string]string, len(fiili))
	for ad, oz := range fiili {
		beklenen, ok := pi.Dosyalar[ad]
		if !ok || !strings.EqualFold(beklenen, oz) {
			return ImzaDurumu{}, errors.New(dil.T("paketin geliştirici imzası geçersiz ya da dosyalar değiştirilmiş"))
		}
		norm[ad] = oz
	}
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), imzalanacakMetin(norm), sigBytes) {
		return ImzaDurumu{}, errors.New(dil.T("paketin geliştirici imzası geçersiz ya da dosyalar değiştirilmiş"))
	}
	acikHex := hex.EncodeToString(pubBytes)
	return ImzaDurumu{
		Imzali:      true,
		AcikAnahtar: acikHex,
		ParmakIzi:   AnahtarParmakIzi(acikHex),
	}, nil
}

// PaketiImzala, var olan bir .and paketini Ed25519 anahtarıyla imzalayarak
// içindeki SIGNATURE.json dosyasını deterministik biçimde günceller.
func PaketiImzala(andYolu, anahtarYolu string) (PaketleSonuc, error) {
	if strings.TrimSpace(andYolu) == "" {
		return PaketleSonuc{}, errors.New(dil.T("kurulacak paket verilmedi"))
	}
	if strings.TrimSpace(anahtarYolu) == "" {
		return PaketleSonuc{}, errors.New(dil.T("anahtar dosyası yolu verilmedi"))
	}
	pub, priv, err := AnahtarOku(anahtarYolu)
	if err != nil {
		return PaketleSonuc{}, err
	}
	mutlakHedef, err := filepath.Abs(andYolu)
	if err != nil {
		return PaketleSonuc{}, err
	}
	if !strings.HasSuffix(strings.ToLower(mutlakHedef), PaketUzantisi) {
		return PaketleSonuc{}, errors.New(dil.F("%s geçerli bir .and paketi değil", filepath.Base(mutlakHedef)))
	}

	p, err := Hazirla(mutlakHedef, "", "")
	if err != nil {
		return PaketleSonuc{}, err
	}
	defer p.Kapat()
	if !p.Wasm {
		return PaketleSonuc{}, errors.New(dil.T("yalnızca taşınabilir .and paketleri bu komutla imzalanabilir"))
	}

	var girdiler []paketGirdisi
	for _, d := range p.Dosyalar {
		if d.Yol == ImzaDosyasi {
			continue
		}
		girdiler = append(girdiler, paketGirdisi{
			arsivAd: d.Yol,
			kaynak:  filepath.Join(p.Kok, filepath.FromSlash(d.Yol)),
		})
	}
	return paketArsiviYazVeDogrula(mutlakHedef, girdiler, pub, priv)
}

// TOFUHatasi, eski kurulu imzalı eklentiyle yeni paketin yayıncı anahtarını
// karşılaştırır; sorun yoksa boş döner.
func TOFUHatasi(dataDir string, p *Paket) string {
	if dataDir == "" || p == nil {
		return ""
	}
	eski, ok := Kurulumlar(dataDir)[p.Manifest.Name]
	if !ok || !eski.Imzali || eski.YayinciAnahtari == "" {
		return ""
	}
	ad := p.Manifest.Label
	if ad == "" {
		ad = p.Manifest.Name
	}
	if !p.Imzali {
		return dil.F("%s daha önce imzalı olarak kurulmuştu ama bu paket imzasız.", ad)
	}
	if !strings.EqualFold(p.YayinciAnahtari, eski.YayinciAnahtari) {
		return dil.F("%s farklı bir geliştirici anahtarıyla (%s) imzalanmış; önceki: %s.",
			ad, p.ParmakIzi, AnahtarParmakIzi(eski.YayinciAnahtari))
	}
	return ""
}

// fmt referansı ileride biçimlendirmede kullanılabilir; derleme uyarısı önlenir.
var _ = fmt.Sprintf
