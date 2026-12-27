//go:build !wasip1

package arayuz

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/dil"
)

// Model, arayüz kipinde çalışabilen bir bubbletea modelidir: View'in (terminal
// kipi) yanında ekranını Arayuz ile tarif eder.
type Model interface {
	tea.Model
	Arayuz() Ekran
}

// MenuIstegi, Menu'nün ürettiği mesajdır; Calistir onu modele vermez, AND'a
// yazar (yalnızca AND sürüm 2 ve üstüyse).
type MenuIstegi struct {
	Ogeler []MenuOgesi
}

// Menu, eklentinin menüsünü AND'a bildiren komuttur (bkz. TurMenu). AND
// sürüm 1 ise hiçbir şey yazılmaz; boş liste menüyü kaldırır. Menü Merhaba
// geldikten sonra gönderilmelidir: AND'ın sürümü ancak o zaman bilinir.
func Menu(ogeler []MenuOgesi) tea.Cmd {
	return func() tea.Msg { return MenuIstegi{Ogeler: ogeler} }
}

// WebMesajIstegi, WebGonder'in ürettiği mesajdır; Calistir onu modele vermez,
// AND'a webMesaj olarak yazar (yalnızca AND sürüm 3 ve üstüyse).
type WebMesajIstegi struct {
	Veri json.RawMessage
}

// WebGonder (sürüm 3), eklentinin sandboxed Web UI penceresine (manifest
// web_ui) JSON veri gönderen komuttur; sayfa onu AND.onMessage ile alır.
// Veri JSON'a çevrilemezse ya da WebMesajSiniri'ni aşarsa komut hiçbir şey
// üretmez (büyük veriyi parçala); AND sürüm 3'ten eskiyse hiçbir şey yazılmaz.
func WebGonder(veri any) tea.Cmd {
	return func() tea.Msg {
		b, err := json.Marshal(veri)
		if err != nil || len(b) > WebMesajSiniri {
			return nil
		}
		return WebMesajIstegi{Veri: b}
	}
}

// Bildir, AND'ın köşe bildirimini gösteren komuttur (durum: bilgi, iyi,
// uyari, hata). Bildirim modele iletilmez.
func Bildir(metin, durum string) tea.Cmd {
	return func() tea.Msg { return Bildirim{Metin: metin, Durum: durum} }
}

// Calistir, modeli arayüz kipinde çalıştırır: AND'ın standart girdiye
// yazdığı mesajlar modele tea.Msg olarak gelir, her güncellemeden sonra
// ekran (değiştiyse) standart çıktıya yazılır. Standart çıktı yalnız
// protokole ayrılır: os.Stdout standart hataya yönlendirilir, böylece
// yanlışlıkla yapılan bir fmt.Print protokolü bozmaz. Standart girdi
// kapanınca (AND kapandı) ya da model tea.Quit dönünce biter.
//
// Dil: AND'ın bildirdiği arayüz dili (Merhaba, DilDegisti) kendiliğinden
// uygulanır (dil.Ayarla); dil değişince ekran yeni dilde yeniden çizilir.
func Calistir(m Model) error {
	cikti := os.Stdout
	os.Stdout = os.Stderr
	return calistir(m, os.Stdin, cikti, true)
}

// CalistirBoru, modeli alt süreç açmadan bellek içi borular (io.Pipe)
// üzerinden çalıştırır; mobil (Android/iOS) gibi alt süreç başlatmanın yasak
// olduğu ortamlarda gömülü eklentiler için kullanılır. Etkin dil AND'ınkiyle
// ortaktır ve onu yalnızca AND değiştirir: dil değişince ekran yenilenir.
func CalistirBoru(m Model, girdi io.Reader, cikti io.Writer) error {
	return calistir(m, girdi, cikti, false)
}

func calistir(m Model, girdi io.Reader, cikti io.Writer, surec bool) error {
	s := &sarmal{m: m, yaz: &yazici{w: cikti}, surec: surec}
	p := tea.NewProgram(s, tea.WithoutRenderer(), tea.WithInput(nil),
		tea.WithOutput(io.Discard), tea.WithoutSignalHandler())
	go func() {
		r := bufio.NewReader(girdi)
		for {
			satir, err := r.ReadBytes('\n')
			if msg, ok := olayaCevir(satir); ok {
				p.Send(msg)
			}
			if err != nil {
				p.Quit()
				return
			}
		}
	}()
	_, err := p.Run()
	if errors.Is(err, tea.ErrProgramKilled) {
		return nil
	}
	return err
}

// olayaCevir, AND'ın bir satırını modele gidecek mesaja çevirir; tanınmayan
// ya da bozuk satırda false döner.
func olayaCevir(satir []byte) (tea.Msg, bool) {
	return OlayaCevir(satir)
}

// yazici, protokol satırlarını sırayla yazar.
type yazici struct {
	mu  sync.Mutex
	w   io.Writer
	son []byte // en son yazılan ekran
}

func (y *yazici) satir(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	_, _ = y.w.Write(append(b, '\n'))
}

func (y *yazici) ekran(e Ekran) {
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	y.mu.Lock()
	degisti := !bytes.Equal(b, y.son)
	y.son = b
	y.mu.Unlock()
	if degisti {
		y.satir(struct {
			Tur   string          `json:"tur"`
			Ekran json.RawMessage `json:"ekran"`
		}{"ekran", b})
	}
}

// sarmal, modeli bubbletea'ya verir ve her adımda ekranı yazar.
type sarmal struct {
	m   Model
	yaz *yazici
	// surum, AND'ın merhabada bildirdiği protokol sürümüdür (0: henüz yok).
	surum int
	// surec, eklentinin kendi sürecinde çalıştığıdır: AND'ın bildirdiği dil bu
	// süreçte uygulanır.
	surec bool
}

func (s *sarmal) Init() tea.Cmd {
	cmd := s.m.Init()
	s.yaz.ekran(s.m.Arayuz())
	return cmd
}

func (s *sarmal) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if b, ok := msg.(Bildirim); ok {
		if b.Durum == "" {
			b.Durum = bildirimVarsayi
		}
		s.yaz.satir(struct {
			Tur string `json:"tur"`
			Bildirim
		}{"bildirim", b})
		return s, nil
	}
	switch m := msg.(type) {
	case MenuIstegi:
		if s.surum >= 2 {
			ogeler := m.Ogeler
			if ogeler == nil {
				ogeler = []MenuOgesi{}
			}
			s.yaz.satir(struct {
				Tur    string      `json:"tur"`
				Ogeler []MenuOgesi `json:"ogeler"`
			}{TurMenu, ogeler})
		}
		return s, nil
	case WebMesajIstegi:
		if s.surum >= 3 && len(m.Veri) > 0 {
			s.yaz.satir(struct {
				Tur  string          `json:"tur"`
				Veri json.RawMessage `json:"veri"`
			}{TurWebMesaj, m.Veri})
		}
		return s, nil
	case Merhaba:
		s.surum = m.Surum
		if s.surec {
			dil.Ayarla(m.Dil)
		}
	case DilDegisti:
		if s.surec {
			dil.Ayarla(m.Dil)
		}
		// Onay ekrandan sonra yazılır: AND onu alınca yeni ekran da gelmiştir.
		if dil.Gecerli(m.Dil) {
			defer s.yaz.satir(AndMesaji{Tur: TurDil, Dil: m.Dil})
		}
	}
	yeni, cmd := s.m.Update(msg)
	if m, ok := yeni.(Model); ok {
		s.m = m
	}
	s.yaz.ekran(s.m.Arayuz())
	return s, cmd
}

func (s *sarmal) View() string { return "" }
