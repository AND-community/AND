package wasmsdk

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"sync"

	"github.com/lucian95511/and/arayuz"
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

// Calistir, uygulamayı standart girdi/çıktı üzerinden AND protokolüne bağlar.
// Yanlışlıkla yapılan fmt.Print çağrılarının protokolü bozmaması için
// os.Stdout standart hataya yönlendirilir.
func Calistir(u Uygulama) error {
	cikti := os.Stdout
	os.Stdout = os.Stderr
	return CalistirBoru(u, os.Stdin, cikti)
}

// CalistirBoru, uygulamayı verilen okuyucu/yazıcı çifti üzerinde çalıştırır.
func CalistirBoru(u Uygulama, girdi io.Reader, cikti io.Writer) error {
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
				if m.Dil != "" {
					o.dil = m.Dil
				}
				o.mu.Unlock()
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
