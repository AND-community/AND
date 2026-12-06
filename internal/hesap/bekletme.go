package hesap

// bekletme.go — yanlış şifre denemelerinde artan bekleme. Kimlik dosyası
// (identity.dat) zaten Argon2id ile korunur: dosyayı ele geçiren biri her
// tahmine pahalı bir anahtar türetmesi öder. Bu bekletme, dosyaya değil
// arayüze — kilitli bırakılmış bir bilgisayarın ya da telefonun başına geçen
// birinin tahmin denemelerine — karşıdır. Sayaç veri dizinindeki bir
// dosyadadır; uygulamayı yeniden başlatmak sıfırlamaz.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/dosya"
)

const (
	bekletmeDosyasi = "giris_denemeleri.json"

	// Ücretsiz deneme sayısı; sonrakiler ilk bekletmeden başlayıp her yanlış
	// denemede ikiye katlanır, en çok enUzunBekleme kadar.
	ucretsizDeneme = 3
	ilkBekleme     = 30 * time.Second
	enUzunBekleme  = 15 * time.Minute
)

// Bekletme, bir veri dizinindeki yanlış şifre sayacıdır. Kilit açma, şifre
// değiştirme ve cihaz ekleme aynı sayacı paylaşır: hepsi aynı şifreyi sorar.
type Bekletme struct {
	yol   string
	simdi func() time.Time

	mu     sync.Mutex
	bellek bekletmeKaydi // yol yoksa (dizinsiz kullanım) sayaç burada tutulur
}

type bekletmeKaydi struct {
	Hata int       `json:"hata"`
	Son  time.Time `json:"son"`
}

// YeniBekletme, dir'deki sayaçla çalışan bir Bekletme döndürür; dir boşsa
// sayaç yalnızca bellekte tutulur.
func YeniBekletme(dir string) *Bekletme {
	b := &Bekletme{simdi: time.Now}
	if dir != "" {
		b.yol = filepath.Join(dir, bekletmeDosyasi)
	}
	return b
}

func (b *Bekletme) oku() bekletmeKaydi {
	if b.yol == "" {
		return b.bellek
	}
	var k bekletmeKaydi
	veri, err := os.ReadFile(b.yol)
	if err != nil || json.Unmarshal(veri, &k) != nil || k.Hata < 0 {
		return bekletmeKaydi{} // bozuk sayaç kimseyi kilitlemesin
	}
	return k
}

func (b *Bekletme) yaz(k bekletmeKaydi) {
	if b.yol == "" {
		b.bellek = k
		return
	}
	if k.Hata == 0 {
		_ = os.Remove(b.yol)
		return
	}
	if veri, err := json.Marshal(k); err == nil {
		_ = dosya.AtomikYaz(b.yol, veri, 0o600)
	}
}

// bekleme, n yanlış denemeden sonra beklenecek süredir.
func bekleme(n int) time.Duration {
	if n <= ucretsizDeneme {
		return 0
	}
	d := ilkBekleme
	for i := ucretsizDeneme + 1; i < n && d < enUzunBekleme; i++ {
		d *= 2
	}
	return min(d, enUzunBekleme)
}

func (b *Bekletme) kalan(k bekletmeKaydi) time.Duration {
	sure := bekleme(k.Hata)
	if sure == 0 {
		return 0
	}
	kalan := k.Son.Add(sure).Sub(b.simdi())
	// Saat geri alınırsa son deneme gelecekte görünür; bekleme yine de
	// kendi süresini aşmaz.
	return max(0, min(kalan, sure))
}

// Kalan, yeni bir denemeye kadar beklenecek süredir (0: denenebilir).
func (b *Bekletme) Kalan() time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.kalan(b.oku())
}

// Denetle, şimdi şifre denenebiliyorsa nil, değilse kalan süreyi taşıyan
// bir *BekleHatasi döndürür.
func (b *Bekletme) Denetle() error {
	if k := b.Kalan(); k > 0 {
		return &BekleHatasi{Kalan: k}
	}
	return nil
}

// Hata, yanlış bir denemeyi kaydeder ve bundan sonra beklenecek süreyi
// döndürür.
func (b *Bekletme) Hata() time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	k := b.oku()
	k.Hata++
	k.Son = b.simdi()
	b.yaz(k)
	return b.kalan(k)
}

// Sifirla, doğru şifreden sonra sayacı sıfırlar.
func (b *Bekletme) Sifirla() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.yaz(bekletmeKaydi{})
}

// BekleHatasi, çok fazla yanlış denemeden sonra şifrenin şimdilik
// denenemeyeceğidir.
type BekleHatasi struct{ Kalan time.Duration }

func (h *BekleHatasi) Error() string {
	return dil.F("çok fazla yanlış deneme; %s sonra tekrar dene", SureYazi(h.Kalan))
}

// SureYazi, bekleme süresinin "1 dk 30 sn" biçimidir (yukarı yuvarlanır).
func SureYazi(d time.Duration) string {
	sn := int((d + time.Second - 1) / time.Second)
	dk, sn := sn/60, sn%60
	switch {
	case dk == 0:
		return dil.F("%d sn", sn)
	case sn == 0:
		return dil.F("%d dk", dk)
	}
	return dil.F("%d dk %d sn", dk, sn)
}
