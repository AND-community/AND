package wasmeklenti

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	experimentalsys "github.com/tetratelabs/wazero/experimental/sys"
	"github.com/tetratelabs/wazero/experimental/sysfs"
	"github.com/tetratelabs/wazero/sys"
)

const (
	// VeriKotasi, her .and eklentisinin kendi /data sanal klasörü için
	// varsayılan disk kotasıdır (64 MiB).
	VeriKotasi int64 = 64 << 20
	// AzamiDosyaSayisi, bir eklentinin /data altında oluşturabileceği en
	// fazla normal dosya sayısıdır.
	AzamiDosyaSayisi int64 = 4096
)

// VeriDizini, ad adlı eklentinin izole /data klasörünün ana bilgisayardaki
// gerçek yolunu döner; geçersiz adlar için boş döner.
func VeriDizini(veriDizini, ad string) string {
	temiz := filepath.Base(strings.TrimSpace(ad))
	if strings.TrimSpace(veriDizini) == "" || temiz == "" || temiz == "." || temiz == ".." || temiz != ad {
		return ""
	}
	return filepath.Join(veriDizini, "eklentiler-veri", temiz)
}

// VeriBoyutu, ad adlı eklentinin /data klasöründe kapladığı toplam baytı
// ve normal dosya sayısını döner. Klasör yoksa 0, 0, nil döner.
func VeriBoyutu(veriDizini, ad string) (boyut int64, dosyaSayisi int, err error) {
	kok := VeriDizini(veriDizini, ad)
	if kok == "" {
		return 0, 0, nil
	}
	err = filepath.WalkDir(kok, func(_ string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if d.Type().IsRegular() {
			info, ierr := d.Info()
			if ierr != nil {
				return ierr
			}
			boyut += info.Size()
			dosyaSayisi++
		}
		return nil
	})
	if os.IsNotExist(err) {
		return 0, 0, nil
	}
	return boyut, dosyaSayisi, err
}

// VeriTemizle, ad adlı eklentinin /data sanal klasöründeki tüm verileri siler.
func VeriTemizle(veriDizini, ad string) error {
	kok := VeriDizini(veriDizini, ad)
	if kok == "" {
		return nil
	}
	err := os.RemoveAll(kok)
	kvKok := filepath.Join(strings.TrimSpace(veriDizini), "eklentiler-kv", strings.TrimSpace(ad))
	if kvErr := os.RemoveAll(kvKok); err == nil {
		err = kvErr
	}
	return err
}

type kotaFS struct {
	experimentalsys.FS
	kota       int64
	kullanilan atomic.Int64
	dosyalar   atomic.Int64
}

func yeniKotaFS(kok string, kota int64) experimentalsys.FS {
	ic := sysfs.DirFS(kok)
	if kota <= 0 {
		return &baglantısizFS{FS: ic}
	}
	var baslangicBayt int64
	var baslangicSayi int64
	_ = filepath.WalkDir(kok, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if info, ierr := d.Info(); ierr == nil {
			baslangicBayt += info.Size()
			baslangicSayi++
		}
		return nil
	})
	kfs := &kotaFS{FS: ic, kota: kota}
	kfs.kullanilan.Store(baslangicBayt)
	kfs.dosyalar.Store(baslangicSayi)
	return kfs
}

// baglantısizFS, kota kapalıyken bile /data içinde symlink/hardlink oluşumunu engeller.
type baglantısizFS struct {
	experimentalsys.FS
}

func (b *baglantısizFS) Link(_, _ string) experimentalsys.Errno    { return experimentalsys.EPERM }
func (b *baglantısizFS) Symlink(_, _ string) experimentalsys.Errno { return experimentalsys.EPERM }
func (b *baglantısizFS) Readlink(_ string) (string, experimentalsys.Errno) {
	return "", experimentalsys.EINVAL
}

func (k *kotaFS) Link(_, _ string) experimentalsys.Errno    { return experimentalsys.EPERM }
func (k *kotaFS) Symlink(_, _ string) experimentalsys.Errno { return experimentalsys.EPERM }
func (k *kotaFS) Readlink(_ string) (string, experimentalsys.Errno) {
	return "", experimentalsys.EINVAL
}

func (k *kotaFS) OpenFile(path string, flag experimentalsys.Oflag, perm fs.FileMode) (experimentalsys.File, experimentalsys.Errno) {
	var oncekiBoyut int64
	var vardi bool
	if st, serr := k.FS.Lstat(path); serr == 0 {
		vardi = true
		oncekiBoyut = int64(st.Size)
	}
	if !vardi && flag&experimentalsys.O_CREAT != 0 {
		if k.dosyalar.Load() >= AzamiDosyaSayisi {
			return nil, experimentalsys.EACCES
		}
	}
	f, errno := k.FS.OpenFile(path, flag, perm)
	if errno != 0 {
		return nil, errno
	}
	if !vardi && flag&experimentalsys.O_CREAT != 0 {
		if st, serr := f.Stat(); serr == 0 && !st.Mode.IsDir() {
			k.dosyalar.Add(1)
		}
	}
	if vardi && flag&experimentalsys.O_TRUNC != 0 && oncekiBoyut > 0 {
		if k.kullanilan.Add(-oncekiBoyut) < 0 {
			k.kullanilan.Store(0)
		}
	}
	return &kotaFile{File: f, kfs: k}, 0
}

func (k *kotaFS) Unlink(path string) experimentalsys.Errno {
	var boyut int64
	var normal bool
	if st, serr := k.FS.Lstat(path); serr == 0 && !st.Mode.IsDir() {
		boyut = int64(st.Size)
		normal = true
	}
	errno := k.FS.Unlink(path)
	if errno == 0 && normal {
		if k.kullanilan.Add(-boyut) < 0 {
			k.kullanilan.Store(0)
		}
		if k.dosyalar.Add(-1) < 0 {
			k.dosyalar.Store(0)
		}
	}
	return errno
}

func (k *kotaFS) Rename(from, to string) experimentalsys.Errno {
	var hedefBoyut int64
	var hedefNormal bool
	if st, serr := k.FS.Lstat(to); serr == 0 && !st.Mode.IsDir() {
		hedefBoyut = int64(st.Size)
		hedefNormal = true
	}
	errno := k.FS.Rename(from, to)
	if errno == 0 && hedefNormal {
		if k.kullanilan.Add(-hedefBoyut) < 0 {
			k.kullanilan.Store(0)
		}
		if k.dosyalar.Add(-1) < 0 {
			k.dosyalar.Store(0)
		}
	}
	return errno
}

type kotaFile struct {
	experimentalsys.File
	kfs *kotaFS
	mu  sync.Mutex
}

func (kf *kotaFile) Stat() (sys.Stat_t, experimentalsys.Errno) {
	return kf.File.Stat()
}

func (kf *kotaFile) Write(buf []byte) (int, experimentalsys.Errno) {
	if len(buf) == 0 {
		return kf.File.Write(buf)
	}
	kf.mu.Lock()
	defer kf.mu.Unlock()

	stOnce, serr := kf.File.Stat()
	var onceki int64
	if serr == 0 {
		onceki = int64(stOnce.Size)
	}
	tahminiArtis := int64(len(buf))
	if serr == 0 && !kf.File.IsAppend() {
		if pos, perr := kf.File.Seek(0, io.SeekCurrent); perr == 0 {
			son := pos + int64(len(buf))
			if son <= onceki {
				tahminiArtis = 0
			} else {
				tahminiArtis = son - onceki
			}
		}
	}
	if tahminiArtis > 0 && kf.kfs.kullanilan.Load()+tahminiArtis > kf.kfs.kota {
		return 0, experimentalsys.EACCES
	}
	n, errno := kf.File.Write(buf)
	if serr == 0 {
		if stSonra, serr2 := kf.File.Stat(); serr2 == 0 {
			fark := int64(stSonra.Size) - onceki
			if fark != 0 {
				if kf.kfs.kullanilan.Add(fark) < 0 {
					kf.kfs.kullanilan.Store(0)
				}
			}
			return n, errno
		}
	}
	if n > 0 && tahminiArtis > 0 {
		kf.kfs.kullanilan.Add(min(int64(n), tahminiArtis))
	}
	return n, errno
}

func (kf *kotaFile) Pwrite(buf []byte, off int64) (int, experimentalsys.Errno) {
	if len(buf) == 0 || off < 0 {
		return kf.File.Pwrite(buf, off)
	}
	kf.mu.Lock()
	defer kf.mu.Unlock()

	stOnce, serr := kf.File.Stat()
	var onceki int64
	if serr == 0 {
		onceki = int64(stOnce.Size)
	}
	tahminiArtis := int64(len(buf))
	if serr == 0 {
		son := off + int64(len(buf))
		if son <= onceki {
			tahminiArtis = 0
		} else {
			tahminiArtis = son - onceki
		}
	}
	if tahminiArtis > 0 && kf.kfs.kullanilan.Load()+tahminiArtis > kf.kfs.kota {
		return 0, experimentalsys.EACCES
	}
	n, errno := kf.File.Pwrite(buf, off)
	if serr == 0 {
		if stSonra, serr2 := kf.File.Stat(); serr2 == 0 {
			fark := int64(stSonra.Size) - onceki
			if fark != 0 {
				if kf.kfs.kullanilan.Add(fark) < 0 {
					kf.kfs.kullanilan.Store(0)
				}
			}
			return n, errno
		}
	}
	if n > 0 && tahminiArtis > 0 {
		kf.kfs.kullanilan.Add(min(int64(n), tahminiArtis))
	}
	return n, errno
}

func (kf *kotaFile) Truncate(size int64) experimentalsys.Errno {
	if size < 0 {
		return kf.File.Truncate(size)
	}
	kf.mu.Lock()
	defer kf.mu.Unlock()

	stOnce, serr := kf.File.Stat()
	var onceki int64
	if serr == 0 {
		onceki = int64(stOnce.Size)
		if size > onceki && kf.kfs.kullanilan.Load()+(size-onceki) > kf.kfs.kota {
			return experimentalsys.EACCES
		}
	}
	errno := kf.File.Truncate(size)
	if errno == 0 && serr == 0 {
		fark := size - onceki
		if fark != 0 {
			if kf.kfs.kullanilan.Add(fark) < 0 {
				kf.kfs.kullanilan.Store(0)
			}
		}
	}
	return errno
}
