// Package masaustu, AND'ın masaüstü arayüzüdür: terminal arayüzünün
// (internal/tui) yerine, AND'ın kendi penceresinde açılan, fareyle kullanılan
// bir arayüz. AND'ın çekirdeği (ağ, veritabanı, kimlik, eklenti API'si) iki
// arayüzde de aynıdır; bu paket yalnızca ekranları sunar.
//
// Ekranlar web teknolojileriyle (HTML, CSS, JavaScript) çizilir ve programın
// içine gömülüdür; yerel bir HTTP sunucusu (bkz. sunucu.go) onları ve
// arayüzün çağırdığı API'yi sunar. Windows'ta arayüz, sistemle gelen WebView2
// bileşeniyle AND'ın kendi penceresinde açılır (bkz. pencere_windows.go);
// WebView2 yoksa ve öteki sistemlerde varsayılan tarayıcıda açılır.
//
// Kullanım (cmd/and): Ac → Giris (kimlik açılana dek bekler) → çekirdek
// kurulur → Calistir (pencere kapanana dek bekler).
package masaustu

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/tui"
)

// ErrKapandi, kullanıcı girişten önce pencereyi kapattığında döner.
var ErrKapandi = errors.New("masaustu: pencere kapatıldı")

// pencere, arayüzü gösteren penceredir (ya da tarayıcı sekmesidir).
type pencere interface {
	// kapandi, pencere kapanınca kapanan kanaldır.
	kapandi() <-chan struct{}
	// kapat, pencereyi kapatır; birden çok kez çağrılabilir.
	kapat()
	// oneGetir, pencereyi öne getirir (ör. bir siteden giriş onayı gelince).
	oneGetir()
}

// arkaPlanPenceresi, kapatma düğmesine (X) basıldığında uygulamayı sonlandırmak
// yerine sistem tepsisine gizlenebilen masaüstü pencerelerinin isteğe bağlı
// arayüzüdür (bkz. pencere_windows.go, pencere_linux.go).
type arkaPlanPenceresi interface {
	arkaPlandaTut(etkin bool)
}

// renkliPencere, başlık çubuğunun rengi açıkken değiştirilebilen pencerelerin
// isteğe bağlı arayüzüdür: tema değişince çubuk da yeni temaya geçer
// (bkz. pencere_windows.go).
type renkliPencere interface {
	zeminDegistir(zemin [3]uint8)
}

// arkaPlanKontrollu, çalışma zamanında sistem tepsisi kütüphanesinin var olup
// olmadığını bildiren isteğe bağlı arayüzdür (ör. Linux'ta AppIndicator3).
type arkaPlanKontrollu interface {
	arkaPlanDestekli() bool
}

// Uygulama, açık bir masaüstü arayüzüdür.
type Uygulama struct {
	dir   string
	sv    *sunucu
	yayin *yayin
	pen   pencere

	bitti     chan struct{} // pencere kapandı ya da kullanıcı çıkış istedi
	bittiOnce sync.Once
	kapatOnce sync.Once

	giris *giris
	cek   atomic.Pointer[cekirdek]

	// term, AND'ın penceresinin içinde terminalde çalışan eklentilerdir;
	// arayuz, arayüz kipinde (AND'ın bileşenleriyle) çalışanlar.
	term   *terminaller
	arayuz *arayuzler
	// baslatmaMu, bir eklentinin içeride iki kez başlatılmasını önler (bkz.
	// icerideBaslat).
	baslatmaMu sync.Mutex
	// resmi, resmi eklentilerin kataloğu ve kurulumlarıdır (bkz. resmi.go).
	resmi resmiDurum
	// paketler, dışarıdan/dosyadan yüklenen .and paketlerinin önizleme ve kurulum
	// yönetimidir (bkz. paket_kur.go).
	paketler *paketYonetimi

	// guncelleme, indirilen yeni sürümün bildirimidir (boşsa yok).
	guncelleme atomic.Pointer[string]
	// baslangicHata, kimlik açıldıktan sonra çekirdek kurulamazsa arayüze
	// gösterilen hatadır (boşsa başlangıç sürüyor ya da tamamlanmıştır).
	baslangicHata atomic.Pointer[string]
	// baslangicAdim, çekirdek kurulurken hangi aşamada olunduğunu gösterir.
	baslangicAdim atomic.Pointer[string]

	// bekletme, yanlış şifre denemelerinin sayacıdır (kilit açma, şifre
	// değiştirme, cihaz ekleme; bkz. hesap.Bekletme).
	bekletme *hesap.Bekletme
	// esle, Ayarlar › Hesap › Cihaz ekle ile açılan bağlama oturumudur.
	esle esleSunucusu
	// yayinlar, sistemin bildirdiği yerel ağ yayın adresleridir (Android;
	// bkz. YayinAdresleriAyarla).
	yayinlar atomic.Pointer[[]string]
}

// YayinAdresleriAyarla, "Bilgisayardan bağla" aramasında kullanılacak ek
// yerel ağ yayın adreslerini bildirir (Android'de Wi-Fi alt ağının yayını;
// orada arayüzler Go'dan okunamaz).
func (u *Uygulama) YayinAdresleriAyarla(adresler []string) {
	if u == nil {
		return
	}
	l := append([]string(nil), adresler...)
	u.yayinlar.Store(&l)
}

func (u *Uygulama) yayinAdresleri() []string {
	if p := u.yayinlar.Load(); p != nil {
		return *p
	}
	return nil
}

// Ac, arayüzün sunucusunu başlatır ve pencereyi açar. kimlikDosyasi,
// girişte açılacak (yoksa kayıtta oluşturulacak) kimliğin yoludur.
func Ac(dir, kimlikDosyasi string) (*Uygulama, error) {
	u, err := yeniUygulama(dir, kimlikDosyasi)
	if err != nil {
		return nil, err
	}
	sv := u.sv
	sv.baslat()
	u.eklentiDevirBaslat()

	adres := sv.acilisAdresi()
	p, err := pencereAc(adres, filepath.Join(dir, "masaustu"), zeminRengi(tui.TemaOku(dir)))
	if err != nil {
		log.Printf("masaüstü: pencere açılamadı (%v); arayüz tarayıcıda açılıyor", err)
		if err := tarayicidaAc(adres); err != nil {
			sv.kapat()
			return nil, err
		}
		p = u.tarayiciIzle()
	}
	u.pen = p
	go func() {
		<-p.kapandi()
		u.bitir()
	}()
	return u, nil
}

// BaslatGomulu, yalnızca yerel HTTP sunucusunu başlatır; masaüstü penceresi
// ya da tarayıcı açmaz. Mobil uygulamalar (Android WebView / iOS WKWebView)
// arayüzü AcilisAdresi() üzerinden kendi penceresinde açar.
func BaslatGomulu(dir, kimlikDosyasi string) (*Uygulama, error) {
	u, err := yeniUygulama(dir, kimlikDosyasi)
	if err != nil {
		return nil, err
	}
	u.sv.baslat()
	return u, nil
}

// AcilisAdresi, tek kullanımlık oturum kodunu taşıyan başlangıç adresidir.
func (u *Uygulama) AcilisAdresi() string { return u.sv.acilisAdresi() }

// Adres, yerel HTTP sunucusunun dinlediği 127.0.0.1:<port> adresidir.
func (u *Uygulama) Adres() string { return u.sv.adres }

// yeniUygulama, sunucuyu ve uç noktaları kurar; dinlemeye başlamaz ve
// pencere açmaz (testler sunucunun işleyicisini doğrudan çağırır).
func yeniUygulama(dir, kimlikDosyasi string) (*Uygulama, error) {
	sv, err := yeniSunucu()
	if err != nil {
		return nil, err
	}
	u := &Uygulama{
		dir:      dir,
		sv:       sv,
		yayin:    yeniYayin(),
		bitti:    make(chan struct{}),
		giris:    yeniGiris(kimlikDosyasi),
		term:     yeniTerminaller(),
		arayuz:   yeniArayuzler(),
		paketler: yeniPaketYonetimi(),
		bekletme: hesap.YeniBekletme(dir),
	}
	u.rotalar()
	return u, nil
}

func (u *Uygulama) bitir() { u.bittiOnce.Do(func() { close(u.bitti) }) }

// Giris, kullanıcı arayüzde kimliğini açana (ya da yenisini oluşturana)
// dek bekler. Pencere kapatılırsa ErrKapandi döner.
func (u *Uygulama) Giris() (*stdcrypto.Identity, error) {
	select {
	case id := <-u.giris.sonuc:
		tui.KimlikOzetiYaz(u.dir, id)
		return id, nil
	case <-u.bitti:
		return nil, ErrKapandi
	}
}

// BaslangicHatasi, kimlik açıldıktan sonra çekirdek başlatılamazsa hatayı
// arayüze bildirir; böylece kullanıcı sonsuza kadar "başlatılıyor" ekranında kalmaz.
func (u *Uygulama) BaslangicHatasi(hata string) {
	if u == nil || hata == "" {
		return
	}
	u.baslangicHata.Store(&hata)
	u.yayin.gonder("baslangic-hata", hata)
}

// BaslangicAdimi, çekirdek kurulurken hangi aşamada olunduğunu arayüze iletir.
func (u *Uygulama) BaslangicAdimi(adim string) {
	if u == nil {
		return
	}
	u.baslangicAdim.Store(&adim)
	u.yayin.gonder("baslangic-adim", adim)
}

// Calistir, çekirdek hazır olunca arayüzün ana ekranlarını açar ve pencere
// kapanana (ya da ctx bitene) dek bekler.
func (u *Uygulama) Calistir(ctx context.Context, c Cekirdek) error {
	d := yeniCekirdek(u.dir, c)
	u.cek.Store(d)
	// Kimlik açılıp çekirdek çalıştıktan sonra kullanıcı ayarına göre (varsayılan:
	// açık) pencere kapatılınca uygulama sistem tepsisinde arka planda çalışır.
	if ap, ok := u.pen.(arkaPlanPenceresi); ok {
		ap.arkaPlandaTut(masaustuAyarlariOku(u.dir).ArkaPlan)
	}
	u.yayin.gonder("hazir", true)
	go u.olaylariIlet(ctx, d)
	go u.webGirisIlet(ctx, d)
	go u.guncellemeIlet(ctx, d)
	go u.adOgren(ctx, d)
	// İzinleri onaylı eklentiler AND açılınca arka planda başlar (bkz.
	// eklentileriBaslat).
	go u.eklentileriBaslat(d)
	go u.zamanlayiciCalistir(ctx, d)
	go u.bekleyenPaketiHazirla(d)
	// Kimliğini kurtarma koduyla geri yükleyen yeni bir cihaz (ör. telefon)
	// görünen adı ve şifreli kimlik dosyasını aynı ağdaki bu cihazdan alır
	// (bkz. hesap.KimlikYanitlayici, esle/kimlik.go).
	if c.Kimlik != nil {
		if y, err := hesap.KimlikYanitlayici(c.Kimlik, u.giris.dosya, kimlikYanitAyarla); err != nil {
			log.Printf("masaustu: kimlik yanıtlayıcısı açılamadı: %v", err)
		} else {
			defer y.Kapat()
		}
	}

	select {
	case <-ctx.Done():
	case <-u.bitti:
	}
	return nil
}

// kimlikYanitAyarla, testlerin ve önizlemenin yanıtlayıcıyı yalnızca
// 127.0.0.1'de ve keşifsiz açması içindir.
var kimlikYanitAyarla = func(*esle.KimlikAyar) {}

func (u *Uygulama) PencereyiKapat() {
	if u != nil && u.pen != nil {
		u.pen.kapat()
	}
}

// Kapat, pencereyi ve sunucuyu kapatır; AND'ın içinde çalışan eklentiler de
// kapanır (ekranları bu pencereydi). Ayrı pencerede açılanlar sürer.
func (u *Uygulama) Kapat() {
	u.kapatOnce.Do(func() {
		u.bitir()
		if u.pen != nil {
			u.pen.kapat()
		}
		u.eklentiDevirKapat()
		u.paketler.kapat()
		u.esleKapat()
		u.yayin.kapat()
		u.term.yayin.kapat()
		u.arayuz.yayin.kapat()
		u.term.hepsiniDurdur()
		u.arayuz.hepsiniDurdur()
		u.sv.kapat()
	})
}

// tarayiciIzle, tarayıcıda açılan arayüzün sekmesi kapatılınca (canlı olay
// bağlantısı 20 sn boyunca hiç kurulmazsa) kapanan bir "pencere" döner.
// Arayüz hiç bağlanmazsa (ör. tarayıcı açılamadı) AND 2 dk sonra kapanır.
func (u *Uygulama) tarayiciIzle() pencere {
	t := &tarayiciPenceresi{c: make(chan struct{})}
	go func() {
		basla := time.Now()
		tik := time.NewTicker(time.Second)
		defer tik.Stop()
		for {
			select {
			case <-t.c:
				return
			case <-tik.C:
			}
			if u.yayin.terkEdildi(20*time.Second) || (!u.yayin.baglandiMi() && time.Since(basla) > 2*time.Minute) {
				t.kapat()
				return
			}
		}
	}()
	return t
}

type tarayiciPenceresi struct {
	c    chan struct{}
	once sync.Once
}

func (t *tarayiciPenceresi) kapandi() <-chan struct{} { return t.c }
func (t *tarayiciPenceresi) kapat()                   { t.once.Do(func() { close(t.c) }) }

// oneGetir, tarayıcı sekmesini öne getiremez (tarayıcı izin vermez).
func (t *tarayiciPenceresi) oneGetir() {}

// kimlikVar, kimlik dosyasının bulunup bulunmadığıdır.
func kimlikVar(yol string) bool {
	_, err := os.Stat(yol)
	return err == nil
}
