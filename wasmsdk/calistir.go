package wasmsdk

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
)

// Uygulama, taşınabilir (.and / WASM) bir eklentinin uygulaması gereken
// arayüzdür. Basla ilk açılışta (merhaba geldiğinde), Olay kullanıcı her
// etkileşiminde çağrılır.
type Uygulama interface {
	Basla(o *Oturum, m arayuz.Merhaba)
	Olay(o *Oturum, ev arayuz.Olay)
}

// GitDinleyici, menü ya da bildirim yönlendirmesi alan eklentiler için isteğe
// bağlı arayüzdür.
type GitDinleyici interface {
	Git(o *Oturum, hedef string)
}

// GorunurlukDinleyici, ekranın görünürlüğü değiştiğinde bildirim almak
// isteyen eklentiler için isteğe bağlı arayüzdür.
type GorunurlukDinleyici interface {
	Gorunurluk(o *Oturum, gorunur bool)
}

// DilDinleyici, kullanıcı AND'ın dilini eklenti açıkken değiştirince
// (protokol >= 5) ekranını ve menüsünü yeni dilde göndermek isteyen eklentiler
// için isteğe bağlı arayüzdür. Uygulamayan eklenti için AND, yeni dile
// yeniden başlatılınca geçeceğini kullanıcıya söyler.
type DilDinleyici interface {
	DilDegisti(o *Oturum, kod string)
}

// WebMesajDinleyici, sandboxed assets/ui/ Web UI penceresinden gelen
// JSON mesajlarını dinlemek isteyen eklentiler için isteğe bağlı arayüzdür.
type WebMesajDinleyici interface {
	WebMesaj(o *Oturum, veri json.RawMessage)
}

// DosyaDinleyici, kullanıcının AND dosya seçicisi üzerinden seçtiği tek
// dosyayı almak isteyen eklentiler için isteğe bağlı arayüzdür.
type DosyaDinleyici interface {
	DosyaSecildi(o *Oturum, d arayuz.DosyaSecildi)
}

// Oturum, eklentinin AND'a ekran, bildirim ve menü göndermesini sağlar.
type Oturum struct {
	mu    sync.Mutex
	w     io.Writer
	son   []byte
	surum int
	dil   string
}

func yeniOturum(w io.Writer) *Oturum {
	return &Oturum{w: w, surum: 1, dil: Lang()}
}

// Surum, AND'ın merhaba mesajında bildirdiği arayüz protokolü sürümüdür.
func (o *Oturum) Surum() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.surum
}

// Dil, AND'ın etkin arayüz dil kodudur.
func (o *Oturum) Dil() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.dil == "" {
		return Lang()
	}
	return o.dil
}

// dilAyarla, AND'ın bildirdiği dili oturuma ve (surec) sürece işler.
func (o *Oturum) dilAyarla(kod string, surec bool) {
	if kod == "" {
		return
	}
	o.mu.Lock()
	o.dil = kod
	o.mu.Unlock()
	if surec {
		dil.Ayarla(kod)
		_ = os.Setenv(dilOrtami, kod)
	}
}

func (o *Oturum) satir(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	_, _ = o.w.Write(append(b, '\n'))
}

// Ekran, eklentinin ekran ağacını (değiştiyse) AND'a gönderir.
func (o *Oturum) Ekran(e arayuz.Ekran) {
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	o.mu.Lock()
	degisti := !bytes.Equal(b, o.son)
	if degisti {
		o.son = b
		_, _ = o.w.Write(append([]byte(`{"tur":"ekran","ekran":`), append(b, '}', '\n')...))
	}
	o.mu.Unlock()
}

// Bildir, AND'ın köşesinde kısa bir bilgi/uyarı bildirimi gösterir.
func (o *Oturum) Bildir(metin, durum string) {
	if durum == "" {
		durum = "bilgi"
	}
	o.satir(struct {
		Tur   string `json:"tur"`
		Metin string `json:"metin"`
		Durum string `json:"durum,omitempty"`
	}{Tur: "bildirim", Metin: metin, Durum: durum})
}

// Menu, eklentinin kenar çubuğu alt menüsünü AND'a bildirir (protokol >= 2).
func (o *Oturum) Menu(ogeler []arayuz.MenuOgesi) {
	if o.Surum() < 2 {
		return
	}
	if ogeler == nil {
		ogeler = []arayuz.MenuOgesi{}
	}
	o.satir(struct {
		Tur    string             `json:"tur"`
		Ogeler []arayuz.MenuOgesi `json:"ogeler"`
	}{Tur: arayuz.TurMenu, Ogeler: ogeler})
}

// WebMesaj, sandboxed Web UI penceresine JSON veri gönderir (protokol >= 3).
func (o *Oturum) WebMesaj(veri any) error {
	if o.Surum() < 3 {
		return nil
	}
	ham, err := json.Marshal(veri)
	if err != nil {
		return err
	}
	if len(ham) > arayuz.WebMesajSiniri {
		return errors.New("wasmsdk: webMesaj boyutu sınırı aşıyor")
	}
	o.satir(struct {
		Tur  string          `json:"tur"`
		Veri json.RawMessage `json:"veri"`
	}{Tur: arayuz.TurWebMesaj, Veri: ham})
	return nil
}

// DosyaAc, kullanıcıdan AND üzerinden tek bir dosya seçmesini ister (protokol >= 3).
// Eklenti disk tarayamaz; sonuç DosyaDinleyici.DosyaSecildi üzerinden gelir.
func (o *Oturum) DosyaAc(istek arayuz.DosyaAcIstegi) {
	if o.Surum() < 3 {
		return
	}
	o.satir(struct {
		Tur     string `json:"tur"`
		ID      string `json:"id,omitempty"`
		Baslik  string `json:"baslik,omitempty"`
		Kabul   string `json:"kabul,omitempty"`
		EnBuyuk int64  `json:"enBuyuk,omitempty"`
	}{
		Tur:     arayuz.TurDosyaAc,
		ID:      istek.ID,
		Baslik:  istek.Baslik,
		Kabul:   istek.Kabul,
		EnBuyuk: istek.EnBuyuk,
	})
}

// DosyaKaydet, kullanıcı onayıyla bir dosyayı indirtir (protokol >= 3).
func (o *Oturum) DosyaKaydet(ad, turMime string, veri []byte) error {
	if len(veri) > arayuz.DosyaSecSiniri {
		return errors.New("wasmsdk: dosya boyutu sınırı aşıyor")
	}
	if o.Surum() < 3 {
		return nil
	}
	o.satir(struct {
		Tur        string `json:"tur"`
		Ad         string `json:"ad"`
		TurMime    string `json:"turMime,omitempty"`
		VeriBase64 string `json:"veriBase64"`
	}{
		Tur:        arayuz.TurDosyaKaydet,
		Ad:         ad,
		TurMime:    turMime,
		VeriBase64: base64.StdEncoding.EncodeToString(veri),
	})
	return nil
}

// Calistir, uygulamayı standart girdi/çıktı üzerinden AND protokolüne bağlar.
// Yanlışlıkla yapılan fmt.Print çağrılarının protokolü bozmaması için
// os.Stdout standart hataya yönlendirilir.
func Calistir(u Uygulama) error {
	cikti := os.Stdout
	os.Stdout = os.Stderr
	return calistir(u, os.Stdin, cikti, true)
}

// CalistirBoru, uygulamayı verilen okuyucu/yazıcı çifti üzerinde çalıştırır.
func CalistirBoru(u Uygulama, girdi io.Reader, cikti io.Writer) error {
	return calistir(u, girdi, cikti, false)
}

// calistir, AND'ın satırlarını uygulamaya dağıtır. surec: uygulama kendi
// sürecinde çalışıyor; AND'ın dili sürecin etkin dili (dil.T, Lang) olur.
func calistir(u Uygulama, girdi io.Reader, cikti io.Writer, surec bool) error {
	o := yeniOturum(cikti)
	r := bufio.NewReaderSize(girdi, 64<<10)
	for {
		satir, err := r.ReadBytes('\n')
		if msg, ok := arayuz.OlayaCevir(satir); ok {
			switch m := msg.(type) {
			case arayuz.Merhaba:
				o.mu.Lock()
				if m.Surum > 0 {
					o.surum = m.Surum
				}
				o.mu.Unlock()
				o.dilAyarla(m.Dil, surec)
				u.Basla(o, m)
			case arayuz.Olay:
				u.Olay(o, m)
			case arayuz.Git:
				if gd, ok := u.(GitDinleyici); ok {
					gd.Git(o, m.Hedef)
				}
			case arayuz.Gorunurluk:
				if gr, ok := u.(GorunurlukDinleyici); ok {
					gr.Gorunurluk(o, m.Gorunur)
				}
			case arayuz.DilDegisti:
				o.dilAyarla(m.Dil, surec)
				if dd, ok := u.(DilDinleyici); ok {
					dd.DilDegisti(o, m.Dil)
					o.satir(arayuz.AndMesaji{Tur: arayuz.TurDil, Dil: m.Dil})
				}
			case arayuz.WebMesaj:
				if wm, ok := u.(WebMesajDinleyici); ok {
					wm.WebMesaj(o, m.Veri)
				}
			case arayuz.DosyaSecildi:
				if dd, ok := u.(DosyaDinleyici); ok {
					dd.DosyaSecildi(o, m)
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}
