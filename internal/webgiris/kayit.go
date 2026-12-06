package webgiris

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/lucian95511/and/internal/dosya"
)

// sitelerDosyasi, kullanıcının AND ile giriş yaptığı sitelerin yerel kaydıdır
// (yalnızca bu bilgisayarda; GIZLILIK.md'de listelenir).
const sitelerDosyasi = "giris_siteler.json"

// SiteKaydi, AND ile giriş yapılmış bir sitenin yerel kaydıdır.
type SiteKaydi struct {
	Alan  string    `json:"alan"`
	Koken string    `json:"koken"`
	Ad    string    `json:"ad,omitempty"`
	Ilk   time.Time `json:"ilk"`
	Son   time.Time `json:"son"`
	// Istenenler, sitenin son girişte istedikleri; Paylasilanlar, kullanıcının
	// paylaştıklarıdır. Hatırlanan siteye sonraki girişte istenenler bunların
	// içindeyse aynı bilgiler sormadan paylaşılır.
	Istenenler    []string `json:"istenenler"`
	Paylasilanlar []string `json:"paylasilanlar"`
	Hatirla       bool     `json:"hatirla"`
	// Yerel, bu siteye en az bir kez tarayıcının kökeni doğruladığı yerel
	// köprüden girildiğidir. Böyle bir siteye sonra bağlantı yoluyla (and://
	// ya da kod) istek gelirse onay penceresi uyarır (Onay.OnceYerel).
	Yerel bool `json:"yerel,omitempty"`
}

func sitelerOku(dataDir string) map[string]SiteKaydi {
	m := map[string]SiteKaydi{}
	veri, err := os.ReadFile(filepath.Join(dataDir, sitelerDosyasi))
	if err != nil {
		return m
	}
	var liste []SiteKaydi
	if json.Unmarshal(veri, &liste) != nil {
		_, _ = dosya.KenaraAl(filepath.Join(dataDir, sitelerDosyasi), "bozuk")
		return m
	}
	for _, s := range liste {
		m[s.Alan] = s
	}
	return m
}

// siteListesi, kayıtları son girişe göre (yeniden eskiye) sıralar.
func siteListesi(m map[string]SiteKaydi) []SiteKaydi {
	liste := make([]SiteKaydi, 0, len(m))
	for _, s := range m {
		liste = append(liste, s)
	}
	sort.Slice(liste, func(i, j int) bool {
		if !liste[i].Son.Equal(liste[j].Son) {
			return liste[i].Son.After(liste[j].Son)
		}
		return liste[i].Alan < liste[j].Alan
	})
	return liste
}

func sitelerYaz(dataDir string, m map[string]SiteKaydi) error {
	veri, err := json.MarshalIndent(siteListesi(m), "", "  ")
	if err != nil {
		return err
	}
	return dosya.AtomikYaz(filepath.Join(dataDir, sitelerDosyasi), veri, 0o600)
}
