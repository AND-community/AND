//go:build !wasip1

package arayuz

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/dil"
)

// dilli, başlığını etkin dilde çizen, dil mesajını alt başlığında gösteren
// modeldir. Dili kendisi ayarlamaz: bunu Calistir yapmalıdır.
type dilli struct{ gelen string }

func (d dilli) Init() tea.Cmd { return nil }

func (d dilli) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m, ok := msg.(DilDegisti); ok {
		d.gelen = m.Dil
	}
	return d, nil
}

func (d dilli) View() string { return "" }

func (d dilli) Arayuz() Ekran { return Ekran{Baslik: dil.T("vazgeç"), AltBaslik: d.gelen} }

// dilliDeneme, testi verilen dilde başlatır ve bitince önceki dile döner.
func dilliDeneme(t *testing.T, kod string) {
	t.Helper()
	onceki := dil.Etkin()
	dil.Ayarla(kod)
	t.Cleanup(func() { dil.Ayarla(onceki) })
}

func TestOlayaCevir_Dil(t *testing.T) {
	msg, ok := OlayaCevir([]byte(`{"tur":"dil","dil":"en"}`))
	if !ok || msg != (DilDegisti{Dil: "en"}) {
		t.Fatalf("OlayaCevir = %#v, %v", msg, ok)
	}
	if msg, ok := OlayaCevir([]byte(`{"tur":"dil"}`)); ok {
		t.Errorf("dilsiz dil mesajı kabul edildi: %#v", msg)
	}
}

// Ayrı süreçteki eklentide dil değişince ekran yeni dilde yeniden çizilir ve
// AND'a onay yazılır; onay ekrandan sonra gelir.
func TestCalistir_DilDegisinceYenidenCizer(t *testing.T) {
	dilliDeneme(t, "tr")
	d := protokolBaslatModel(t, dilli{}, true)
	if e := d.ekran(); e["baslik"] != "vazgeç" {
		t.Fatalf("ilk ekran = %v", e)
	}
	d.yaz(`{"tur":"merhaba","surum":5,"dil":"tr"}`)
	d.yaz(`{"tur":"dil","dil":"en"}`)
	if e := d.ekran(); e["baslik"] != "cancel" || e["altBaslik"] != "en" {
		t.Fatalf("dil değişince ekran = %v", e)
	}
	if m := d.oku(); m["tur"] != TurDil || m["dil"] != "en" {
		t.Fatalf("onay = %v", m)
	}
	// Bilinmeyen dil ekranı bozmaz ve onaylanmaz.
	d.yaz(`{"tur":"dil","dil":"xx"}`)
	if e := d.ekran(); e["baslik"] != "cancel" {
		t.Fatalf("bilinmeyen dilden sonra ekran = %v", e)
	}
	d.sessiz(300 * time.Millisecond)
}

// AND dili eklenti açılırken değişmişse eklentinin ortam değişkeni eskidir;
// ilk mesajdaki dil geçerlidir.
func TestCalistir_MerhabaDiliGecerli(t *testing.T) {
	dilliDeneme(t, "tr")
	d := protokolBaslatModel(t, dilli{}, true)
	d.ekran()
	d.yaz(`{"tur":"merhaba","surum":5,"dil":"en"}`)
	if e := d.ekran(); e["baslik"] != "cancel" {
		t.Fatalf("merhabadan sonra ekran = %v", e)
	}
}

// AND'la aynı süreçte çalışan (mobil) eklenti ortak dili değiştirmez: kuyrukta
// geciken bir mesaj AND'ı eski dile döndürürdü. Ekran yine yenilenir.
func TestCalistirBoru_OrtakDiliDegistirmez(t *testing.T) {
	dilliDeneme(t, "en")
	d := protokolBaslatModel(t, dilli{}, false)
	d.ekran()
	d.yaz(`{"tur":"merhaba","surum":5,"dil":"de"}`)
	d.yaz(`{"tur":"dil","dil":"de"}`)
	if e := d.ekran(); e["baslik"] != "cancel" || e["altBaslik"] != "de" {
		t.Fatalf("ekran = %v", e)
	}
	if m := d.oku(); m["tur"] != TurDil || m["dil"] != "de" {
		t.Fatalf("onay = %v", m)
	}
	if k := dil.Etkin(); k != "en" {
		t.Fatalf("eklenti AND'ın dilini %q yaptı", k)
	}
}

func TestCoz_DilOnayi(t *testing.T) {
	m, err := Coz([]byte(`{"tur":"dil","dil":"ru"}`))
	if err != nil || m.Tur != TurDil || m.Dil != "ru" {
		t.Fatalf("Coz = %+v, %v", m, err)
	}
	if _, err := Coz([]byte(`{"tur":"dil","dil":"\u001b[2J"}`)); err == nil {
		t.Error("geçersiz dil kodu kabul edildi")
	}
}
