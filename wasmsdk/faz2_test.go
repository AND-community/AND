package wasmsdk

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lucian95511/and/arayuz"
)

type webVeDosyaUygulama struct {
	webVeri json.RawMessage
	dosya   arayuz.DosyaSecildi
}

func (u *webVeDosyaUygulama) Basla(o *Oturum, _ arayuz.Merhaba) {
	_ = o.WebMesaj(map[string]string{"hazir": "evet"})
	o.DosyaAc(arayuz.DosyaAcIstegi{ID: "ac1", Baslik: "Metin seç", Kabul: ".txt"})
	_ = o.DosyaKaydet("cikti.txt", "text/plain", []byte("selam"))
}

func (u *webVeDosyaUygulama) Olay(_ *Oturum, _ arayuz.Olay) {}

func (u *webVeDosyaUygulama) WebMesaj(o *Oturum, veri json.RawMessage) {
	u.webVeri = veri
	_ = o.WebMesaj(map[string]any{"yanki": json.RawMessage(veri)})
}

func (u *webVeDosyaUygulama) DosyaSecildi(_ *Oturum, d arayuz.DosyaSecildi) {
	u.dosya = d
}

func TestFaz2WebMesajVeDosyaAkisi(t *testing.T) {
	u := &webVeDosyaUygulama{}
	var girdi bytes.Buffer
	girdi.WriteString(`{"tur":"merhaba","surum":3,"dil":"tr"}` + "\n")
	girdi.WriteString(`{"tur":"webMesaj","veri":{"tik":1}}` + "\n")
	girdi.WriteString(`{"tur":"dosyaSecildi","dosya":{"id":"ac1","ad":"test.txt","boyut":4,"veriBase64":"` +
		base64.StdEncoding.EncodeToString([]byte("veri")) + `"}}` + "\n")

	var cikti bytes.Buffer
	if err := CalistirBoru(u, &girdi, &cikti); err != nil {
		t.Fatalf("CalistirBoru: %v", err)
	}
	if string(u.webVeri) != `{"tik":1}` {
		t.Fatalf("WebMesaj gelmedi: %q", u.webVeri)
	}
	gotBytes, err := u.dosya.Baytlar()
	if err != nil || string(gotBytes) != "veri" {
		t.Fatalf("DosyaSecildi Baytlar = (%q, %v)", gotBytes, err)
	}

	satirlar := strings.Split(strings.TrimSpace(cikti.String()), "\n")
	if len(satirlar) < 4 {
		t.Fatalf("beklenen en az 4 çıkış satırı, gelen %d: %s", len(satirlar), cikti.String())
	}
	m0, err := arayuz.Coz([]byte(satirlar[0]))
	if err != nil || m0.Tur != arayuz.TurWebMesaj {
		t.Fatalf("satır 0 = (%+v, %v)", m0, err)
	}
	m1, err := arayuz.Coz([]byte(satirlar[1]))
	if err != nil || m1.Tur != arayuz.TurDosyaAc || m1.DosyaAc.ID != "ac1" {
		t.Fatalf("satır 1 = (%+v, %v)", m1, err)
	}
	m2, err := arayuz.Coz([]byte(satirlar[2]))
	if err != nil || m2.Tur != arayuz.TurDosyaKaydet || m2.DosyaKaydet.Ad != "cikti.txt" {
		t.Fatalf("satır 2 = (%+v, %v)", m2, err)
	}
}
