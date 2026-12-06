package hesap

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/dosya"
)

// SifreDegistir, dosyadaki kimliği eski şifreyle açıp yeni şifreyle yeniden
// kaydeder ve kimliği döndürür. Eski şifre yanlışsa
// stdcrypto.ErrWrongPassphrase döner ve dosyaya dokunulmaz; yazma atomiktir,
// yarıda kalırsa eski dosya sağlam kalır. Yeni şifrenin kurallara uyduğunu
// (YeniSifreDenetle) çağıran denetler. Dosyada ad yoksa (kurtarma koduyla
// adsız geri yüklenmiş) ve ad verilmişse o da yazılır.
func SifreDegistir(dosyaYolu, eski, yeni, ad string) (*stdcrypto.Identity, error) {
	id, err := stdcrypto.LoadEncrypted(dosyaYolu, eski)
	if err != nil {
		return nil, err
	}
	if id.Name() == "" && strings.TrimSpace(ad) != "" {
		id.SetName(strings.TrimSpace(ad))
	}
	if err := id.SaveEncrypted(dosyaYolu, yeni); err != nil {
		return nil, err
	}
	return id, nil
}

// Bağlı cihazlar: bu hesabın "Bilgisayardan bağla" ile aktarıldığı ya da
// alındığı cihazların yerel kaydı. Yalnızca bilgi içindir; bir kaydı silmek
// o cihazdaki hesabı kapatmaz (kimlik orada da aynı anahtardır).
const (
	cihazlarDosyasi = "cihazlar.json"
	cihazSiniri     = 50

	YonBuradan = "buradan" // bu cihazdan o cihaza aktarıldı
	YonBuraya  = "buraya"  // o cihazdan bu cihaza alındı
)

// Cihaz, bağlı cihazlar listesindeki bir kayıttır.
type Cihaz struct {
	ID    string    `json:"id"`
	Ad    string    `json:"ad"`
	Zaman time.Time `json:"zaman"`
	Yon   string    `json:"yon"`
}

// CihazlarOku, bağlı cihazları en yenisi başta olmak üzere döndürür.
func CihazlarOku(dir string) []Cihaz {
	var l []Cihaz
	if veri, err := os.ReadFile(filepath.Join(dir, cihazlarDosyasi)); err == nil {
		_ = json.Unmarshal(veri, &l)
	}
	slices.SortStableFunc(l, func(a, b Cihaz) int { return b.Zaman.Compare(a.Zaman) })
	return l
}

func cihazlarYaz(dir string, l []Cihaz) error {
	veri, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return dosya.AtomikYaz(filepath.Join(dir, cihazlarDosyasi), veri, 0o600)
}

// CihazEkle, listeye bir cihaz ekler; liste cihazSiniri kayıtta tutulur
// (en eskiler düşer).
func CihazEkle(dir string, c Cihaz) error {
	if c.ID == "" {
		return errors.New("hesap: cihaz kimliği boş")
	}
	l := append(CihazlarOku(dir), c)
	slices.SortStableFunc(l, func(a, b Cihaz) int { return b.Zaman.Compare(a.Zaman) })
	if len(l) > cihazSiniri {
		l = l[:cihazSiniri]
	}
	return cihazlarYaz(dir, l)
}

// CihazSil, bir kaydı listeden kaldırır.
func CihazSil(dir, id string) error {
	l := CihazlarOku(dir)
	i := slices.IndexFunc(l, func(c Cihaz) bool { return c.ID == id })
	if i < 0 {
		return fmt.Errorf("hesap: %q cihazı listede yok", id)
	}
	return cihazlarYaz(dir, slices.Delete(l, i, i+1))
}

// cihazAdiBul, platforma özgü cihaz adıdır (bkz. cihaz_android.go).
var cihazAdiBul = func() string {
	ad, _ := os.Hostname()
	return ad
}

// CihazAdi, bu cihazın bağlı cihazlar listesinde görünecek adıdır:
// masaüstünde bilgisayar adı, Android'de telefon modeli.
func CihazAdi() string {
	ad := strings.TrimSpace(cihazAdiBul())
	if ad == "" || ad == "localhost" {
		return "AND"
	}
	if r := []rune(ad); len(r) > 40 {
		ad = string(r[:40])
	}
	return ad
}

// AdAdayi, ağdaki bir konu ya da yanıtta bu kimliğin kullandığı görünen
// addır.
type AdAdayi struct {
	Ad    string
	Zaman time.Time
}

// AdSec, kurtarma koduyla adsız geri yüklenen bir kimliğin ağdaki kendi
// konu ve yanıtlarından adını seçer: en yeni, boş ve "anonymous" olmayan ad.
// Hiçbiri yoksa boş döner.
func AdSec(adaylar []AdAdayi) string {
	var en AdAdayi
	for _, a := range adaylar {
		ad := strings.TrimSpace(a.Ad)
		if ad == "" || strings.EqualFold(ad, "anonymous") {
			continue
		}
		if en.Ad == "" || a.Zaman.After(en.Zaman) {
			en = AdAdayi{Ad: ad, Zaman: a.Zaman}
		}
	}
	return en.Ad
}
