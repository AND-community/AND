package webgiris

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lucian95511/and/internal/dosya"
)

// ayarDosyasi, "Web siteleriyle giriş" ayarlarının veri dizinindeki dosyasıdır.
const ayarDosyasi = "web_giris.json"

// Ayarlar, Ayarlar › Web siteleriyle giriş'teki seçeneklerdir.
type Ayarlar struct {
	// Acik: yerel köprü dinler ve and:// bağlantıları işlenir (varsayılan açık).
	Acik bool `json:"acik"`
	// Gelistirici: http://localhost ve http://127.0.0.1 kökenlerine ve bu
	// adreslere ağ isteğine izin verir (varsayılan kapalı).
	Gelistirici bool `json:"gelistirici"`
}

func ayarOku(dataDir string) Ayarlar {
	a := Ayarlar{Acik: true}
	veri, err := os.ReadFile(filepath.Join(dataDir, ayarDosyasi))
	if err != nil {
		return a
	}
	if json.Unmarshal(veri, &a) != nil {
		_, _ = dosya.KenaraAl(filepath.Join(dataDir, ayarDosyasi), "bozuk")
		return Ayarlar{Acik: true}
	}
	return a
}

func ayarYaz(dataDir string, a Ayarlar) error {
	veri, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return dosya.AtomikYaz(filepath.Join(dataDir, ayarDosyasi), veri, 0o600)
}
