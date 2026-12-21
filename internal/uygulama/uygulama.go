package uygulama

import (
	"io"
	"os"
	"path/filepath"
	"sync"
)

// uygulama.go — AND'ı işletim sisteminde tam bir masaüstü uygulaması
// (kurulum dizini, uygulama menüsü / masaüstü kısayolları, başlangıçta açma,
// program kaldırma ve sürüm yenileme) olarak yöneten paket.

// AppUserModelID, görev çubuğu ve bildirimlerin AND penceresini
// uygulama kısayollarıyla doğru eşlemesi için kullanılan uygulama kimliğidir.
const AppUserModelID = "AND.Community.AND"

var (
	simgeMu    sync.RWMutex
	simgeGetir func() []byte
)

// SimgeKaydet, masaüstü simge (PNG) sağlayıcısını kaydeder (döngüsel bağımlılık olmadan).
func SimgeKaydet(f func() []byte) {
	simgeMu.Lock()
	simgeGetir = f
	simgeMu.Unlock()
}

func simgeBaytlari() []byte {
	simgeMu.RLock()
	f := simgeGetir
	simgeMu.RUnlock()
	if f == nil {
		return nil
	}
	return f()
}

func dosyaKopyala(kaynak, hedef string, kip os.FileMode) error {
	in, err := os.Open(kaynak)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(hedef), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(hedef), ".kopya-*.tmp")
	if err != nil {
		return err
	}
	tmpYol := tmp.Name()
	_, kErr := io.Copy(tmp, in)
	if cErr := tmp.Close(); kErr == nil {
		kErr = cErr
	}
	if kErr != nil {
		_ = os.Remove(tmpYol)
		return kErr
	}
	if err := os.Chmod(tmpYol, kip); err != nil {
		_ = os.Remove(tmpYol)
		return err
	}
	if err := os.Rename(tmpYol, hedef); err != nil {
		_ = os.Remove(tmpYol)
		return err
	}
	return nil
}

// DurumBilgisi, AND masaüstü uygulamasının sistemdeki kurulum durumudur.
type DurumBilgisi struct {
	Destekli           bool   `json:"destekli"`
	Kurulu             bool   `json:"kurulu"`
	KuruluYerden       bool   `json:"kuruluYerden"`
	BaslatMenuKisayolu bool   `json:"baslatMenuKisayolu"`
	MasaustuKisayolu   bool   `json:"masaustuKisayolu"`
	Baslangic          bool   `json:"baslangic"`
	Dizin              string `json:"dizin,omitempty"`
}

// KurSecenekleri, uygulama kurulumu sırasında uygulanacak seçeneklerdir.
type KurSecenekleri struct {
	Masaustu          bool
	BaslangicDegistir bool
	Baslangic         bool
}

func eklentileriKopyala(kaynak, hedef string) error {
	return filepath.WalkDir(kaynak, func(yol string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		goreli, rerr := filepath.Rel(kaynak, yol)
		if rerr != nil {
			return nil
		}
		dst := filepath.Join(hedef, goreli)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		if b, serr := os.Stat(dst); serr == nil && !b.IsDir() {
			return nil
		}
		perm := os.FileMode(0o644)
		if info, ierr := d.Info(); ierr == nil {
			if p := info.Mode().Perm(); p != 0 {
				perm = p
			}
		}
		return dosyaKopyala(yol, dst, perm)
	})
}
