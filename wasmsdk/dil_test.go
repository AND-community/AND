package wasmsdk

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
)

// dilsiz, dil değişimini dinlemeyen bir uygulamadır; ekranında oturumun dili
// ve olayla yenilenen bir satır vardır.
type dilsiz struct{}

func (dilsiz) Basla(o *Oturum, _ arayuz.Merhaba) { o.Ekran(arayuz.Ekran{Baslik: o.Dil()}) }
func (dilsiz) Olay(o *Oturum, _ arayuz.Olay)     { o.Ekran(arayuz.Ekran{Baslik: o.Dil()}) }

// dilli, dil değişince ekranını yeniden çizer.
type dilli struct{ dilsiz }

func (dilli) DilDegisti(o *Oturum, kod string) {
	o.Ekran(arayuz.Ekran{Baslik: dil.T("vazgeç"), AltBaslik: kod})
}

func satirlariCoz(t *testing.T, b []byte) []arayuz.EklentiMesaji {
	t.Helper()
	var out []arayuz.EklentiMesaji
	for s := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		var m arayuz.EklentiMesaji
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		out = append(out, m)
	}
	return out
}

const dilGirdisi = `{"tur":"merhaba","surum":5,"dil":"tr"}` + "\n" + `{"tur":"dil","dil":"en"}` + "\n"

// Dinleyen uygulama yeni ekranını çizer; AND'a onay satırı ekrandan sonra
// gider.
func TestDil_DinleyenGecer(t *testing.T) {
	onceki, ortam := dil.Etkin(), os.Getenv("AND_DIL")
	t.Cleanup(func() { dil.Ayarla(onceki) })
	t.Setenv("AND_DIL", ortam)
	dil.Ayarla("tr")
	var cikti bytes.Buffer
	if err := calistir(dilli{}, strings.NewReader(dilGirdisi), &cikti, true); err != nil {
		t.Fatal(err)
	}
	m := satirlariCoz(t, cikti.Bytes())
	if len(m) != 3 || m[1].Tur != "ekran" || m[1].Ekran.Baslik != "cancel" || m[1].Ekran.AltBaslik != "en" || m[2].Tur != arayuz.TurDil || m[2].Dil != "en" {
		t.Fatalf("satırlar = %+v", m)
	}
	if Lang() != "en" {
		t.Errorf("Lang() = %q, beklenen en", Lang())
	}
}

// Dinlemeyen uygulama onaylamaz (AND kullanıcıya yeniden başlatılması
// gerektiğini söyler); oturumun dili yine de günceldir.
func TestDil_DinlemeyenOnaylamaz(t *testing.T) {
	var cikti bytes.Buffer
	girdi := dilGirdisi + `{"tur":"olay","olay":"tikla","id":"x"}` + "\n"
	if err := CalistirBoru(dilsiz{}, strings.NewReader(girdi), &cikti); err != nil {
		t.Fatal(err)
	}
	m := satirlariCoz(t, cikti.Bytes())
	if len(m) != 2 || m[0].Ekran.Baslik != "tr" || m[1].Tur != "ekran" || m[1].Ekran.Baslik != "en" {
		t.Fatalf("satırlar = %+v", m)
	}
}

// CalistirBoru AND'ın süreci içinde de çalışabilir: etkin dile dokunmaz.
func TestDil_BoruEtkinDileDokunmaz(t *testing.T) {
	onceki := dil.Etkin()
	t.Cleanup(func() { dil.Ayarla(onceki) })
	dil.Ayarla("de")
	if err := CalistirBoru(dilli{}, strings.NewReader(dilGirdisi), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if dil.Etkin() != "de" {
		t.Errorf("etkin dil %q oldu", dil.Etkin())
	}
}
