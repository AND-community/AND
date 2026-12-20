// Package bildirim, AND ve eklentileri için merkezi bildirim sistemidir.
//
// Hem AND çekirdeği (yeni forum yanıtı, gelen özel mesaj, güncelleme…) hem de
// eklentiler (POST /api/v1/notify) bildirimlerini buraya bırakır. Merkez,
// metinleri temizler, aynı gruptaki okunmamış bildirimleri birleştirir,
// rahatsız etme ve kaynak bazlı sessize alma tercihlerini uygular, veriyi
// veri dizininde atomik olarak saklar ve canlı aboneleri (masaüstü SSE,
// terminal) bilgilendirir.
package bildirim

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/pluginui"
)

const (
	// Bildirim türleri (Bildirim.Tur).
	TurBilgi = "bilgi"
	TurIyi   = "iyi"
	TurUyari = "uyari"
	TurHata  = "hata"

	// KaynakAND, AND çekirdeğinin kendi ürettiği bildirimlerin kaynağıdır.
	KaynakAND = "and"
	// KaynakForum, sisteme gömülü Forum'un ürettiği bildirimlerin kaynağıdır.
	KaynakForum = "forum"

	// EnCokBildirim, bellekte ve diskte saklanan en fazla bildirim sayısıdır.
	EnCokBildirim = 200

	// Metin uzunluk sınırları (rune cinsinden).
	enUzunBaslik = 120
	enUzunMetin  = 500
	enUzunHedef  = 256
	enUzunGrup   = 128
	enUzunEtiket = 64

	dosyaAdi = "bildirimler.json"
)

// Olay türleri (Olay.Tur).
const (
	OlayEklendi     = "eklendi"
	OlayGuncellendi = "guncellendi"
	OlayOkundu      = "okundu"
	OlaySilindi     = "silindi"
	OlayTemizlendi  = "temizlendi"
	OlayAyarlar     = "ayarlar"
)

// ErrBaslikGerekli, başlığı boş bir bildirim eklenmeye çalışıldığında döner.
var ErrBaslikGerekli = errors.New("bildirim: başlık boş olamaz")

// Bildirim, bildirim merkezindeki tek bir kayıttır.
type Bildirim struct {
	ID           string    `json:"id"`
	Kaynak       string    `json:"kaynak"`
	KaynakEtiket string    `json:"kaynakEtiket,omitempty"`
	Baslik       string    `json:"baslik"`
	Metin        string    `json:"metin,omitempty"`
	Tur          string    `json:"tur"`
	Hedef        string    `json:"hedef,omitempty"`
	Grup         string    `json:"grup,omitempty"`
	Sayac        int       `json:"sayac"`
	Zaman        time.Time `json:"zaman"`
	Okundu       bool      `json:"okundu,omitempty"`
}

// Girdi, yeni bir bildirim eklemek için gereken alanlardır.
type Girdi struct {
	Kaynak       string
	KaynakEtiket string
	Baslik       string
	Metin        string
	Tur          string
	Hedef        string
	Grup         string
}

// Ayarlar, kullanıcının bildirim tercihleridir.
type Ayarlar struct {
	RahatsizEtme    bool            `json:"rahatsizEtme,omitempty"`
	RahatsizBitis   *time.Time      `json:"rahatsizBitis,omitempty"`
	SistemKapali    bool            `json:"sistemKapali,omitempty"`
	SesKapali       bool            `json:"sesKapali,omitempty"`
	SessizKaynaklar map[string]bool `json:"sessizKaynaklar,omitempty"`
}

// Filtre, Listele için süzme seçenekleridir.
type Filtre struct {
	Kaynak          string
	SadeceOkunmamis bool
	EnCok           int
}

// Olay, canlı abonelere iletilen değişiklik bildirimidir.
type Olay struct {
	Tur       string    `json:"olay"`
	Bildirim  *Bildirim `json:"bildirim,omitempty"`
	Goster    bool      `json:"goster,omitempty"`
	Okunmamis int       `json:"okunmamis"`
	Ayarlar   Ayarlar   `json:"ayarlar"`
}

type kaliciDurum struct {
	Surum       int        `json:"surum"`
	Ayarlar     Ayarlar    `json:"ayarlar"`
	Bildirimler []Bildirim `json:"bildirimler"`
}

type sistemKuyrukOge struct {
	b      Bildirim
	sessiz bool
}

// Merkez, tüm bildirimlerin tutulduğu eşzamanlı-güvenli merkezdir.
type Merkez struct {
	yol string // boşsa yalnızca bellekte tutulur (testler)

	mu           sync.Mutex
	bildirimler  []Bildirim // en yeni başta
	ayarlar      Ayarlar
	aboneler     map[chan Olay]struct{}
	simdi        func() time.Time
	sistemKuyruk chan sistemKuyrukOge
	sistemIptal  context.CancelFunc
}

// Yeni, veri dizinindeki kalıcı bildirim merkezini açar. dir boşsa yalnızca
// bellekte çalışır.
func Yeni(dir string) *Merkez {
	m := &Merkez{
		aboneler: map[chan Olay]struct{}{},
		simdi:    time.Now,
	}
	if dir != "" {
		m.yol = filepath.Join(dir, dosyaAdi)
		m.yukle()
	}
	return m
}

func (m *Merkez) yukle() {
	veri, err := os.ReadFile(m.yol)
	if err != nil {
		return
	}
	var d kaliciDurum
	if json.Unmarshal(veri, &d) != nil {
		return
	}
	m.ayarlar = kopyalaAyarlar(d.Ayarlar)
	for _, b := range d.Bildirimler {
		if b.ID == "" || strings.TrimSpace(b.Baslik) == "" {
			continue
		}
		if b.Kaynak == "" {
			b.Kaynak = KaynakAND
		}
		b.Tur = turNormalize(b.Tur)
		if b.Sayac < 1 {
			b.Sayac = 1
		}
		m.bildirimler = append(m.bildirimler, b)
		if len(m.bildirimler) >= EnCokBildirim {
			break
		}
	}
}

// kaydet, kilidi tutarken çağrılır; diske yazılacak veriyi kopyalayıp yazar.
func (m *Merkez) kaydetKilitli() error {
	if m.yol == "" {
		return nil
	}
	d := kaliciDurum{
		Surum:       1,
		Ayarlar:     kopyalaAyarlar(m.ayarlar),
		Bildirimler: slices.Clone(m.bildirimler),
	}
	veri, err := json.Marshal(d)
	if err != nil {
		return err
	}
	return dosya.HizliAtomikYaz(m.yol, veri, 0o600)
}

// Ekle, yeni bir bildirimi doğrular, temizler, gerekirse aynı gruptaki
// okunmamış bildirimle birleştirir, saklar ve abonelere duyurur.
// İkinci dönüş değeri, anlık açılır bildirimin (toast) gösterilip
// gösterilmeyeceğidir (rahatsız etme ya da kaynak sessizse false).
func (m *Merkez) Ekle(g Girdi) (Bildirim, bool, error) {
	baslik := kirp(pluginui.Safe(strings.TrimSpace(g.Baslik)), enUzunBaslik)
	if baslik == "" {
		return Bildirim{}, false, ErrBaslikGerekli
	}
	metin := kirp(pluginui.Safe(strings.TrimSpace(g.Metin)), enUzunMetin)
	kaynak := strings.TrimSpace(pluginui.Safe(g.Kaynak))
	if kaynak == "" {
		kaynak = KaynakAND
	}
	etiket := kirp(pluginui.Safe(strings.TrimSpace(g.KaynakEtiket)), enUzunEtiket)
	hedef := kirp(pluginui.Safe(strings.TrimSpace(g.Hedef)), enUzunHedef)
	grup := kirp(pluginui.Safe(strings.TrimSpace(g.Grup)), enUzunGrup)
	tur := turNormalize(g.Tur)

	m.mu.Lock()
	zaman := m.simdi().UTC()
	olayTuru := OlayEklendi
	var b Bildirim

	if grup != "" {
		if idx := m.okunmamisGrupBulKilitli(kaynak, grup); idx >= 0 {
			eski := m.bildirimler[idx]
			eski.Baslik = baslik
			eski.Metin = metin
			eski.Tur = tur
			if etiket != "" {
				eski.KaynakEtiket = etiket
			}
			if hedef != "" {
				eski.Hedef = hedef
			}
			eski.Sayac++
			eski.Zaman = zaman
			// En başa taşı.
			m.bildirimler = slices.Delete(m.bildirimler, idx, idx+1)
			m.bildirimler = append([]Bildirim{eski}, m.bildirimler...)
			b = eski
			olayTuru = OlayGuncellendi
		}
	}

	if olayTuru == OlayEklendi {
		b = Bildirim{
			ID:           yeniID(),
			Kaynak:       kaynak,
			KaynakEtiket: etiket,
			Baslik:       baslik,
			Metin:        metin,
			Tur:          tur,
			Hedef:        hedef,
			Grup:         grup,
			Sayac:        1,
			Zaman:        zaman,
		}
		m.bildirimler = append([]Bildirim{b}, m.bildirimler...)
		if len(m.bildirimler) > EnCokBildirim {
			m.bildirimler = m.bildirimler[:EnCokBildirim]
		}
	}

	rahatsiz := m.rahatsizEtmeEtkinKilitli()
	goster := !rahatsiz && !m.ayarlar.SessizKaynaklar[kaynak]
	sistemAcik := goster && !m.ayarlar.SistemKapali
	sistemSessiz := m.ayarlar.SesKapali
	sistemKuyruk := m.sistemKuyruk
	_ = m.kaydetKilitli()
	bKopya := b
	olay := Olay{
		Tur:       olayTuru,
		Bildirim:  &bKopya,
		Goster:    goster,
		Okunmamis: m.okunmamisKilitli(),
		Ayarlar:   kopyalaAyarlar(m.ayarlar),
	}
	m.yayinlaKilitli(olay)
	m.mu.Unlock()
	if sistemAcik && sistemKuyruk != nil {
		select {
		case sistemKuyruk <- sistemKuyrukOge{b: bKopya, sessiz: sistemSessiz}:
		default:
		}
	}
	return b, goster, nil
}

func (m *Merkez) okunmamisGrupBulKilitli(kaynak, grup string) int {
	for i, b := range m.bildirimler {
		if !b.Okundu && b.Kaynak == kaynak && b.Grup == grup {
			return i
		}
	}
	return -1
}

// Listele, süzgece uyan bildirimleri en yeniden en eskiye döndürür.
func (m *Merkez) Listele(f Filtre) []Bildirim {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Bildirim, 0, len(m.bildirimler))
	for _, b := range m.bildirimler {
		if f.Kaynak != "" && b.Kaynak != f.Kaynak {
			continue
		}
		if f.SadeceOkunmamis && b.Okundu {
			continue
		}
		out = append(out, b)
		if f.EnCok > 0 && len(out) >= f.EnCok {
			break
		}
	}
	return out
}

// OkunmamisSayisi, okunmamış toplam bildirim sayısıdır.
func (m *Merkez) OkunmamisSayisi() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.okunmamisKilitli()
}

func (m *Merkez) okunmamisKilitli() int {
	n := 0
	for _, b := range m.bildirimler {
		if !b.Okundu {
			n++
		}
	}
	return n
}

// OkunduIsaretle, kimliği verilen bildirimi okundu işaretler.
// kaynak boş değilse yalnızca o kaynağa ait bildirim işaretlenir.
func (m *Merkez) OkunduIsaretle(id, kaynak string) bool {
	if id == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.bildirimler {
		if m.bildirimler[i].ID != id {
			continue
		}
		if kaynak != "" && m.bildirimler[i].Kaynak != kaynak {
			return false
		}
		if m.bildirimler[i].Okundu {
			return true
		}
		m.bildirimler[i].Okundu = true
		_ = m.kaydetKilitli()
		b := m.bildirimler[i]
		m.yayinlaKilitli(Olay{
			Tur:       OlayOkundu,
			Bildirim:  &b,
			Okunmamis: m.okunmamisKilitli(),
			Ayarlar:   kopyalaAyarlar(m.ayarlar),
		})
		return true
	}
	return false
}

// OkunmadiIsaretle, kimliği verilen okunmuş bildirimi tekrar okunmamış yapar.
// kaynak boş değilse yalnızca o kaynağa ait bildirim işaretlenir.
func (m *Merkez) OkunmadiIsaretle(id, kaynak string) bool {
	if id == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.bildirimler {
		if m.bildirimler[i].ID != id {
			continue
		}
		if kaynak != "" && m.bildirimler[i].Kaynak != kaynak {
			return false
		}
		if !m.bildirimler[i].Okundu {
			return true
		}
		m.bildirimler[i].Okundu = false
		_ = m.kaydetKilitli()
		b := m.bildirimler[i]
		m.yayinlaKilitli(Olay{
			Tur:       OlayOkundu,
			Bildirim:  &b,
			Okunmamis: m.okunmamisKilitli(),
			Ayarlar:   kopyalaAyarlar(m.ayarlar),
		})
		return true
	}
	return false
}

// GrupOkunduIsaretle, belirtilen kaynak ve gruptaki okunmamış bildirimleri
// okundu işaretler.
func (m *Merkez) GrupOkunduIsaretle(kaynak, grup string) int {
	grup = kirp(pluginui.Safe(strings.TrimSpace(grup)), enUzunGrup)
	if grup == "" {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	degisen := 0
	for i := range m.bildirimler {
		if m.bildirimler[i].Okundu {
			continue
		}
		if kaynak != "" && m.bildirimler[i].Kaynak != kaynak {
			continue
		}
		if m.bildirimler[i].Grup == grup {
			m.bildirimler[i].Okundu = true
			degisen++
		}
	}
	if degisen > 0 {
		_ = m.kaydetKilitli()
		m.yayinlaKilitli(Olay{
			Tur:       OlayOkundu,
			Okunmamis: m.okunmamisKilitli(),
			Ayarlar:   kopyalaAyarlar(m.ayarlar),
		})
	}
	return degisen
}

// HepsiniOkunduIsaretle, tüm bildirimleri (kaynak doluysa yalnızca o kaynağın)
// okundu işaretler.
func (m *Merkez) HepsiniOkunduIsaretle(kaynak string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	degisen := 0
	for i := range m.bildirimler {
		if m.bildirimler[i].Okundu {
			continue
		}
		if kaynak != "" && m.bildirimler[i].Kaynak != kaynak {
			continue
		}
		m.bildirimler[i].Okundu = true
		degisen++
	}
	if degisen > 0 {
		_ = m.kaydetKilitli()
		m.yayinlaKilitli(Olay{
			Tur:       OlayOkundu,
			Okunmamis: m.okunmamisKilitli(),
			Ayarlar:   kopyalaAyarlar(m.ayarlar),
		})
	}
	return degisen
}

// Sil, kimliği verilen bildirimi kaldırır. kaynak doluysa yalnızca o kaynağa
// ait bildirim silinir.
func (m *Merkez) Sil(id, kaynak string) bool {
	if id == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, b := range m.bildirimler {
		if b.ID != id {
			continue
		}
		if kaynak != "" && b.Kaynak != kaynak {
			return false
		}
		m.bildirimler = slices.Delete(m.bildirimler, i, i+1)
		_ = m.kaydetKilitli()
		silinen := b
		m.yayinlaKilitli(Olay{
			Tur:       OlaySilindi,
			Bildirim:  &silinen,
			Okunmamis: m.okunmamisKilitli(),
			Ayarlar:   kopyalaAyarlar(m.ayarlar),
		})
		return true
	}
	return false
}

// GrupSil, belirtilen kaynak ve gruptaki bildirimleri kaldırır.
func (m *Merkez) GrupSil(kaynak, grup string) int {
	grup = kirp(pluginui.Safe(strings.TrimSpace(grup)), enUzunGrup)
	if grup == "" {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	onceki := len(m.bildirimler)
	m.bildirimler = slices.DeleteFunc(m.bildirimler, func(b Bildirim) bool {
		if kaynak != "" && b.Kaynak != kaynak {
			return false
		}
		return b.Grup == grup
	})
	silinen := onceki - len(m.bildirimler)
	if silinen > 0 {
		_ = m.kaydetKilitli()
		m.yayinlaKilitli(Olay{
			Tur:       OlaySilindi,
			Okunmamis: m.okunmamisKilitli(),
			Ayarlar:   kopyalaAyarlar(m.ayarlar),
		})
	}
	return silinen
}

// Temizle, tüm bildirimleri (kaynak doluysa yalnızca o kaynağın) siler.
func (m *Merkez) Temizle(kaynak string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	onceki := len(m.bildirimler)
	if kaynak == "" {
		m.bildirimler = nil
	} else {
		m.bildirimler = slices.DeleteFunc(m.bildirimler, func(b Bildirim) bool {
			return b.Kaynak == kaynak
		})
	}
	silinen := onceki - len(m.bildirimler)
	if silinen > 0 {
		_ = m.kaydetKilitli()
		m.yayinlaKilitli(Olay{
			Tur:       OlayTemizlendi,
			Okunmamis: m.okunmamisKilitli(),
			Ayarlar:   kopyalaAyarlar(m.ayarlar),
		})
	}
	return silinen
}

// OkunanlariTemizle, yalnızca okunmuş bildirimleri (kaynak doluysa yalnızca o
// kaynağın okunmuşlarını) siler.
func (m *Merkez) OkunanlariTemizle(kaynak string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	onceki := len(m.bildirimler)
	m.bildirimler = slices.DeleteFunc(m.bildirimler, func(b Bildirim) bool {
		if !b.Okundu {
			return false
		}
		return kaynak == "" || b.Kaynak == kaynak
	})
	silinen := onceki - len(m.bildirimler)
	if silinen > 0 {
		_ = m.kaydetKilitli()
		m.yayinlaKilitli(Olay{
			Tur:       OlayTemizlendi,
			Okunmamis: m.okunmamisKilitli(),
			Ayarlar:   kopyalaAyarlar(m.ayarlar),
		})
	}
	return silinen
}

func (m *Merkez) rahatsizEtmeEtkinKilitli() bool {
	if m.ayarlar.RahatsizEtme && m.ayarlar.RahatsizBitis != nil && !m.simdi().Before(*m.ayarlar.RahatsizBitis) {
		m.ayarlar.RahatsizEtme = false
		m.ayarlar.RahatsizBitis = nil
		_ = m.kaydetKilitli()
		return false
	}
	return m.ayarlar.RahatsizEtme
}

// Ayarlar, geçerli bildirim ayarlarının bir kopyasını döndürür.
func (m *Merkez) Ayarlar() Ayarlar {
	m.mu.Lock()
	defer m.mu.Unlock()
	_ = m.rahatsizEtmeEtkinKilitli()
	return kopyalaAyarlar(m.ayarlar)
}

// SistemBildiriminiAc, yeni bildirimlerin işletim sisteminin yerel bildirim
// merkezinde (Windows sağ alt bildirim/Bildirim Merkezi, Linux notify-send,
// macOS Notification Center) gösterilmesini başlatır. ctx iptal edilince
// arka plan göndericisi durur.
func (m *Merkez) SistemBildiriminiAc(ctx context.Context, sec SistemSecenekleri) {
	m.SistemGondericiAyarla(ctx, SistemGondericiOlustur(sec))
}

// SistemGondericiAyarla, işletim sistemi bildirimi için özel bir gönderici
// bağlar (testler ve SistemBildiriminiAc kullanır).
func (m *Merkez) SistemGondericiAyarla(ctx context.Context, g SistemGonderici) {
	if g == nil {
		m.mu.Lock()
		eskiIptal := m.sistemIptal
		m.sistemIptal = nil
		m.sistemKuyruk = nil
		m.mu.Unlock()
		if eskiIptal != nil {
			eskiIptal()
		}
		return
	}
	wCtx, iptal := context.WithCancel(ctx)
	kuyruk := make(chan sistemKuyrukOge, 16)
	m.mu.Lock()
	eskiIptal := m.sistemIptal
	m.sistemIptal = iptal
	m.sistemKuyruk = kuyruk
	m.mu.Unlock()
	if eskiIptal != nil {
		eskiIptal()
	}
	go func() {
		defer iptal()
		for {
			select {
			case <-wCtx.Done():
				return
			case oge := <-kuyruk:
				if err := g(sistemSessizContext(wCtx, oge.sessiz), oge.b); err != nil && wCtx.Err() == nil {
					log.Printf("bildirim: sistem bildirimi gönderilemedi: %v", err)
				}
			}
		}
	}()
}

// SistemKapaliAyarla, işletim sistemi bildirimlerini kapatır ya da açar.
func (m *Merkez) SistemKapaliAyarla(kapali bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ayarlar.SistemKapali = kapali
	err := m.kaydetKilitli()
	m.yayinlaKilitli(Olay{
		Tur:       OlayAyarlar,
		Okunmamis: m.okunmamisKilitli(),
		Ayarlar:   kopyalaAyarlar(m.ayarlar),
	})
	return err
}

// SesKapaliAyarla, bildirim seslerini kapatır ya da açar.
func (m *Merkez) SesKapaliAyarla(kapali bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ayarlar.SesKapali = kapali
	err := m.kaydetKilitli()
	m.yayinlaKilitli(Olay{
		Tur:       OlayAyarlar,
		Okunmamis: m.okunmamisKilitli(),
		Ayarlar:   kopyalaAyarlar(m.ayarlar),
	})
	return err
}

// RahatsizEtmeAyarla, küresel rahatsız etme kipini açar ya da kapatır.
func (m *Merkez) RahatsizEtmeAyarla(acik bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ayarlar.RahatsizEtme = acik
	m.ayarlar.RahatsizBitis = nil
	err := m.kaydetKilitli()
	m.yayinlaKilitli(Olay{
		Tur:       OlayAyarlar,
		Okunmamis: m.okunmamisKilitli(),
		Ayarlar:   kopyalaAyarlar(m.ayarlar),
	})
	return err
}

// RahatsizEtmeSureliAyarla, rahatsız etme kipini belirli süreyle ayarlar.
// sure < 0 kapatır, sure == 0 süresiz açar, sure > 0 verilen süre boyunca açar.
func (m *Merkez) RahatsizEtmeSureliAyarla(sure time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case sure < 0:
		m.ayarlar.RahatsizEtme = false
		m.ayarlar.RahatsizBitis = nil
	case sure == 0:
		m.ayarlar.RahatsizEtme = true
		m.ayarlar.RahatsizBitis = nil
	default:
		m.ayarlar.RahatsizEtme = true
		bitis := m.simdi().UTC().Add(sure)
		m.ayarlar.RahatsizBitis = &bitis
	}
	err := m.kaydetKilitli()
	m.yayinlaKilitli(Olay{
		Tur:       OlayAyarlar,
		Okunmamis: m.okunmamisKilitli(),
		Ayarlar:   kopyalaAyarlar(m.ayarlar),
	})
	return err
}

// KaynakSessizAyarla, bir kaynağın (eklenti ya da "and") anlık açılır
// bildirimlerini sessize alır ya da açar.
func (m *Merkez) KaynakSessizAyarla(kaynak string, sessiz bool) error {
	kaynak = strings.TrimSpace(pluginui.Safe(kaynak))
	if kaynak == "" {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if sessiz {
		if m.ayarlar.SessizKaynaklar == nil {
			m.ayarlar.SessizKaynaklar = map[string]bool{}
		}
		m.ayarlar.SessizKaynaklar[kaynak] = true
	} else if m.ayarlar.SessizKaynaklar != nil {
		delete(m.ayarlar.SessizKaynaklar, kaynak)
		if len(m.ayarlar.SessizKaynaklar) == 0 {
			m.ayarlar.SessizKaynaklar = nil
		}
	}
	err := m.kaydetKilitli()
	m.yayinlaKilitli(Olay{
		Tur:       OlayAyarlar,
		Okunmamis: m.okunmamisKilitli(),
		Ayarlar:   kopyalaAyarlar(m.ayarlar),
	})
	return err
}

// Abone, canlı bildirim olayları için bir kanal döndürür. İş bitince
// döndürülen bırakma işlevi çağrılmalıdır.
func (m *Merkez) Abone() (<-chan Olay, func()) {
	c := make(chan Olay, 32)
	m.mu.Lock()
	m.aboneler[c] = struct{}{}
	m.mu.Unlock()
	var once sync.Once
	return c, func() {
		once.Do(func() {
			m.mu.Lock()
			delete(m.aboneler, c)
			m.mu.Unlock()
		})
	}
}

func (m *Merkez) yayinlaKilitli(o Olay) {
	for c := range m.aboneler {
		select {
		case c <- o:
		default:
		}
	}
}

// TurNormalize, Türkçe ya da İngilizce bildirim türünü standart biçime
// (bilgi, iyi, uyari, hata) çevirir.
func TurNormalize(tur string) string { return turNormalize(tur) }

func turNormalize(tur string) string {
	switch strings.ToLower(strings.TrimSpace(tur)) {
	case TurIyi, "success", "ok":
		return TurIyi
	case TurUyari, "warning", "warn":
		return TurUyari
	case TurHata, "error", "err":
		return TurHata
	default:
		return TurBilgi
	}
}

func kopyalaAyarlar(a Ayarlar) Ayarlar {
	out := Ayarlar{
		RahatsizEtme: a.RahatsizEtme,
		SistemKapali: a.SistemKapali,
		SesKapali:    a.SesKapali,
	}
	if a.RahatsizBitis != nil {
		t := *a.RahatsizBitis
		out.RahatsizBitis = &t
	}
	if len(a.SessizKaynaklar) > 0 {
		out.SessizKaynaklar = maps.Clone(a.SessizKaynaklar)
	}
	return out
}

func yeniID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func kirp(s string, sinir int) string {
	if sinir <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= sinir {
		return s
	}
	return string(r[:sinir])
}
