package pluginmgr

// resmi.go — AND geliştiricilerinin yayımladığı resmi eklentiler.
//
// Hazır sürüm arşivi yalnızca AND'ı taşır; resmi eklentileri kullanıcı
// isterse kurar (masaüstünde Ayarlar › Eklentiler, terminalde "and eklenti kur
// <ad>"). Programları AND'ın kendi sürümünün yayınından indirilir ve imzalı
// özet dosyasıyla doğrulanır (bkz. updater.ResmiEklentiKur). Kurulan resmi
// eklenti AND programının yanındaki Eklentiler/<ad>/ klasörüne gider; orada
// AND'la gelen eklentiler gibi bulunur ve AND'la birlikte güncellenir.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginapi"
)

// ResmiAdlar, AND'ın sürümleriyle birlikte yayımlanan eklentilerin
// adlarıdır (.github/workflows/release.yml'deki EKLENTILER listesiyle aynı).
// Bu adlarla dışarıdan eklenti kurulamaz: kurulu olmasalar da ayrılmıştır,
// yoksa sahte bir "DeltaX" resmisinin yerine geçebilirdi.
var ResmiAdlar = []string{"admin", "DeltaX", "gazetez", "ozel_chat"}

// kaldirilanAdlar, bir zamanlar AND'la yayımlanıp sonra kaldırılan
// eklentilerdir. Eski bir kurulumdan diskte kalan kopyaları yüklenmez (AND'ın
// artık sunmadığı uçları çağırırlar); adları da ayrılmış kalır, yoksa dışarıdan
// bir paket kullanıcının eskiden tanıdığı resmi eklentinin yerine geçebilirdi.
var kaldirilanAdlar = []string{"site"}

func kaldirilanEklentiMi(ad string) bool {
	for _, k := range kaldirilanAdlar {
		if strings.EqualFold(k, ad) {
			return true
		}
	}
	return false
}

// ResmiAd, ad bir resmi eklentininse onun yazılışını (harf büyüklüğü
// manifestteki gibi) döner.
func ResmiAd(ad string) (string, bool) {
	for _, r := range ResmiAdlar {
		if strings.EqualFold(r, ad) {
			return r, true
		}
	}
	return "", false
}

// andDizini, AND programının bulunduğu klasördür; testler değiştirir.
var andDizini = func() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}

// AndDiziniAyarla, AND programının klasörünü dir sayar ve eskisine dönen
// işlevi verir. Yalnızca testler içindir (öteki paketlerin testleri
// Eklentiler/ klasörünü geçici bir klasörde kurar).
func AndDiziniAyarla(dir string) (geriAl func()) {
	eski := andDizini
	andDizini = func() (string, error) { return dir, nil }
	return func() { andDizini = eski }
}

var (
	dizinYazilabilirMi    = gercekDizinYazilabilirMi
	kullaniciResmiDizinFn = gercekKullaniciResmiDizin
)

func gercekDizinYazilabilirMi(dizin string) bool {
	f, err := os.CreateTemp(dizin, ".and-yaz-*")
	if err != nil {
		return false
	}
	ad := f.Name()
	_ = f.Close()
	_ = os.Remove(ad)
	return true
}

func hedefYazilabilirMi(andDir, eklentilerDir string) bool {
	if fi, err := os.Stat(eklentilerDir); err == nil && fi.IsDir() {
		return dizinYazilabilirMi(eklentilerDir)
	}
	return dizinYazilabilirMi(andDir)
}

func gercekKullaniciResmiDizin() (string, error) {
	if runtime.GOOS == "linux" {
		if veri := os.Getenv("XDG_DATA_HOME"); veri != "" {
			return filepath.Join(veri, "and", "Eklentiler"), nil
		}
		ev, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(ev, ".local", "share", "and", "Eklentiler"), nil
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, "and", "Eklentiler"), nil
}

// ResmiDizin, resmi eklentilerin kurulduğu klasördür: AND programının
// yanındaki Eklentiler/, veya sistem kurulumu salt-okunursa kullanıcı veri dizini.
func ResmiDizin() (string, error) {
	d, err := andDizini()
	if err != nil {
		return "", err
	}
	yerel := filepath.Join(d, "Eklentiler")
	if hedefYazilabilirMi(d, yerel) {
		return yerel, nil
	}
	if kullanici, kerr := kullaniciResmiDizinFn(); kerr == nil && kullanici != "" {
		return kullanici, nil
	}
	return yerel, nil
}

// ManifestCoz, bir plugin.json içeriğini çözer ve ekranda gösterilecek
// alanlarını temizler (bkz. sanitizeManifest).
func ManifestCoz(veri []byte) (pluginapi.Manifest, error) {
	var m pluginapi.Manifest
	if err := json.Unmarshal(veri, &m); err != nil {
		return pluginapi.Manifest{}, err
	}
	if m.Name == "" {
		return pluginapi.Manifest{}, errors.New("pluginmgr: manifest name alanı boş")
	}
	sanitizeManifest(&m)
	return m, nil
}

// ResmiMi, eklentinin kullanıcının kaldırabileceği bir resmi eklenti
// olmasıdır: adı resmi, dışarıdan kurulmamış ve Eklentiler/<klasör>/
// düzeninde.
func ResmiMi(p Plugin) bool {
	if p.Harici {
		return false
	}
	if _, ok := ResmiAd(p.Name()); !ok {
		return false
	}
	kok, err := ResmiDizin()
	if err != nil {
		return false
	}
	klasor := filepath.Dir(p.ExePath)
	return filepath.Clean(filepath.Dir(klasor)) == filepath.Clean(kok)
}

// ResmiKaldir, kurulu bir resmi eklentiyi klasörüyle birlikte kaldırır;
// verilmiş izinleri ve kapalı işareti de silinir (yeniden kurulursa izinler
// yeniden sorulur). Eklentinin veri dizinine yazdığı dosyalar silinmez.
// Eklenti çalışıyorsa (Windows çalışan programın klasörünü taşıtmaz) hata
// döner ve hiçbir şey değişmez.
func ResmiKaldir(dataDir string, p Plugin) error {
	if !ResmiMi(p) {
		return errors.New(dil.F("%s resmi bir eklenti değil ya da AND'ın Eklentiler klasöründe değil", p.Name()))
	}
	kok, _ := ResmiDizin()
	klasor := filepath.Dir(p.ExePath)
	gecici, err := os.MkdirTemp(kok, ".silinecek-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(gecici)
	if err := os.Rename(klasor, filepath.Join(gecici, filepath.Base(klasor))); err != nil {
		return errors.New(dil.F("%s kaldırılamadı; eklenti şu an açıksa kapatıp yeniden dene (%v)", p.Name(), err))
	}
	if dataDir == "" {
		return nil
	}
	return durumuSifirla(dataDir, p.Name())
}
