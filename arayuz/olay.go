package arayuz

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strconv"
)

// Olay türleri (Olay.Olay).
const (
	OlayTikla        = "tikla"
	OlaySec          = "sec"
	OlayAc           = "ac"
	OlayGonder       = "gonder"
	OlayDegisti      = "degisti"
	OlaySekme        = "sekme"
	OlayDiyalogKapat = "diyalogKapat"
	OlayGeri         = "geri"
	OlayZamanlayici  = "zamanlayici"
)

// Olay, kullanıcının ekranda yaptığı bir şeydir; modele tea.Msg olarak gelir.
// ID, olayın çıktığı öğenin kimliğidir; Deger seçilen öğe, sekme ya da yazılan
// değer (liste/tablo satırı düğmesinde satırın kimliği); Degerler, gönderilen
// formun bütün alanları.
type Olay struct {
	Olay     string
	ID       string
	Deger    string
	Degerler map[string]string
}

// Merhaba, AND'ın ilk mesajıdır: konuştuğu protokol sürümü ve arayüz dili.
type Merhaba struct {
	Surum int
	Dil   string
}

// DilDegisti (sürüm 5), kullanıcının AND'ın arayüz dilini eklenti açıkken
// değiştirdiğidir. Calistir dili modele iletmeden önce uygular ve ekranı
// yeniden çizer: metinlerini dil.T ile ekranını çizerken çeviren eklentinin
// yapması gereken bir şey yoktur. Çevrilmiş metin saklayan ya da AND'a menü
// gönderen eklenti onları bu mesajda yeniler.
type DilDegisti struct {
	Dil string
}

// Gorunurluk, eklentinin ekranının kullanıcıya görünüp görünmediğidir.
// Başlangıçta eklenti görünmüyor sayılır.
type Gorunurluk struct {
	Gorunur bool
}

// Git (sürüm 2), kullanıcının eklentiyi belli bir yere açmak istediğidir:
// eklentinin menü öğesine (bkz. Menu) tıklandı ya da AND bir bağlantıyı
// (ör. Ctrl+K'de bir konu) eklentiye yönlendirdi. Hedef eklentinin kendi
// verdiği kimliktir; tanımadığı hedefi eklenti yok sayar.
type Git struct {
	Hedef string
}

// WebMesaj (sürüm 3), eklentinin sandboxed Web UI penceresinden gelen JSON
// verisidir.
type WebMesaj struct {
	Veri json.RawMessage
}

// DosyaSecildi (sürüm 3), kullanıcının AND aracılığıyla seçtiği tek dosyanın
// sonucudur.
type DosyaSecildi struct {
	ID         string `json:"id,omitempty"`
	Ad         string `json:"ad,omitempty"`
	TurMime    string `json:"turMime,omitempty"`
	Boyut      int64  `json:"boyut,omitempty"`
	VeriBase64 string `json:"veriBase64,omitempty"`
	Iptal      bool   `json:"iptal,omitempty"`
	Hata       string `json:"hata,omitempty"`
}

// Baytlar, seçilen dosyanın base64 içeriğini ham baytlara çözer. Kullanıcı
// vazgeçtiyse (Iptal) nil, nil döner; Hata doluysa hata döner.
func (d DosyaSecildi) Baytlar() ([]byte, error) {
	if d.Hata != "" {
		return nil, errors.New(d.Hata)
	}
	if d.Iptal || d.VeriBase64 == "" {
		return nil, nil
	}
	return base64.StdEncoding.DecodeString(d.VeriBase64)
}

// AndMesaji, AND'ın eklentinin standart girdisine yazdığı bir satırdır (Tur:
// merhaba, dil, gorunur, olay, git, webMesaj, dosyaSecildi). Deger, gorunur'da bir
// JSON bool, olay'da bir JSON dizgesidir.
type AndMesaji struct {
	Tur      string            `json:"tur"`
	Surum    int               `json:"surum,omitempty"`
	Dil      string            `json:"dil,omitempty"`
	Olay     string            `json:"olay,omitempty"`
	ID       string            `json:"id,omitempty"`
	Deger    json.RawMessage   `json:"deger,omitempty"`
	Degerler map[string]string `json:"degerler,omitempty"`
	Hedef    string            `json:"hedef,omitempty"`
	Veri     json.RawMessage   `json:"veri,omitempty"`
	Dosya    *DosyaSecildi     `json:"dosya,omitempty"`
}

// Etkin, AND'ın eklentiyi arayüz kipinde başlatıp başlatmadığıdır.
func Etkin() bool {
	n, err := strconv.Atoi(os.Getenv(OrtamDegiskeni))
	return err == nil && n >= 1
}

// OlayaCevir, AND'ın standart girdiye yazdığı bir JSON satırını olaya
// (Merhaba, DilDegisti, Gorunurluk, Olay, Git…) çevirir; tanınmayan ya da bozuk
// satırda (nil, false) döner.
func OlayaCevir(satir []byte) (any, bool) {
	satir = bytes.TrimSpace(satir)
	if len(satir) == 0 {
		return nil, false
	}
	var a AndMesaji
	if json.Unmarshal(satir, &a) != nil {
		return nil, false
	}
	switch a.Tur {
	case "merhaba":
		return Merhaba{Surum: a.Surum, Dil: a.Dil}, true
	case TurDil:
		if a.Dil != "" {
			return DilDegisti{Dil: a.Dil}, true
		}
	case "gorunur":
		var g bool
		_ = json.Unmarshal(a.Deger, &g)
		return Gorunurluk{Gorunur: g}, true
	case "olay":
		var d string
		_ = json.Unmarshal(a.Deger, &d)
		return Olay{Olay: a.Olay, ID: a.ID, Deger: d, Degerler: a.Degerler}, true
	case "git":
		return Git{Hedef: a.Hedef}, true
	case "webMesaj":
		if len(a.Veri) > 0 && json.Valid(a.Veri) {
			return WebMesaj{Veri: a.Veri}, true
		}
	case "dosyaSecildi":
		if a.Dosya != nil {
			return *a.Dosya, true
		}
	}
	return nil, false
}
