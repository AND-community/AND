package arayuz

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCozWebMesajVeDosya(t *testing.T) {
	// Geçerli webMesaj
	m, err := Coz([]byte(`{"tur":"webMesaj","veri":{"komut":"ping","deger":42}}`))
	if err != nil {
		t.Fatalf("webMesaj hata = %v", err)
	}
	if m.Tur != TurWebMesaj || string(m.WebVeri) != `{"komut":"ping","deger":42}` {
		t.Fatalf("beklenmeyen webMesaj: %+v", m)
	}

	// Veri eksik veya geçersiz JSON
	if _, err := Coz([]byte(`{"tur":"webMesaj"}`)); !errors.Is(err, ErrBicim) {
		t.Fatalf("veri yok -> ErrBicim beklendi, gelen %v", err)
	}
	// Aşırı büyük webMesaj
	dev := `{"tur":"webMesaj","veri":"` + strings.Repeat("a", WebMesajSiniri+10) + `"}`
	if _, err := Coz([]byte(dev)); !errors.Is(err, ErrSinir) {
		t.Fatalf("büyük webMesaj -> ErrSinir beklendi, gelen %v", err)
	}

	// Geçerli dosyaAc: sınır aşımı güvenli tavana çekilir, kabul temizlenir.
	m, err = Coz([]byte(`{"tur":"dosyaAc","id":"f1","baslik":"Görsel\u001b[31m","kabul":".png,.jpg;<script>","enBuyuk":99999999}`))
	if err != nil {
		t.Fatalf("dosyaAc hata = %v", err)
	}
	if m.DosyaAc == nil || m.DosyaAc.EnBuyuk != DosyaSecSiniri {
		t.Fatalf("dosyaAc sınırı: %+v", m.DosyaAc)
	}
	if strings.ContainsAny(m.DosyaAc.Kabul, ";<>") {
		t.Fatalf("dosyaAc kabul temizlenmedi: %q", m.DosyaAc.Kabul)
	}

	// Geçerli dosyaKaydet: dosya adındaki dizin kaçışı temizlenir.
	b64 := base64.StdEncoding.EncodeToString([]byte("merhaba dünya"))
	m, err = Coz([]byte(`{"tur":"dosyaKaydet","ad":"../../gizli\\not.txt","turMime":"text/plain","veriBase64":"` + b64 + `"}`))
	if err != nil {
		t.Fatalf("dosyaKaydet hata = %v", err)
	}
	if m.DosyaKaydet == nil || m.DosyaKaydet.Ad != "not.txt" || m.DosyaKaydet.TurMime != "text/plain" {
		t.Fatalf("dosyaKaydet temizlik hatası: %+v", m.DosyaKaydet)
	}

	// Bozuk base64 veya sınırı aşan veri reddedilir.
	if _, err := Coz([]byte(`{"tur":"dosyaKaydet","ad":"a.txt","veriBase64":"***"}`)); !errors.Is(err, ErrBicim) {
		t.Fatalf("bozuk base64 -> ErrBicim beklendi, gelen %v", err)
	}
	asiri := base64.StdEncoding.EncodeToString(make([]byte, DosyaSecSiniri+1))
	if _, err := Coz([]byte(`{"tur":"dosyaKaydet","ad":"a.bin","veriBase64":"` + asiri + `"}`)); !errors.Is(err, ErrSinir) {
		t.Fatalf("büyük dosyaKaydet -> ErrSinir beklendi, gelen %v", err)
	}
}

func TestOlayaCevirWebVeDosya(t *testing.T) {
	msg, ok := OlayaCevir([]byte(`{"tur":"webMesaj","veri":{"tip":"kaydet"}}`))
	if !ok {
		t.Fatal("webMesaj çözülemedi")
	}
	wm, isWM := msg.(WebMesaj)
	if !isWM || string(wm.Veri) != `{"tip":"kaydet"}` {
		t.Fatalf("beklenmeyen WebMesaj: %#v", msg)
	}

	b64 := base64.StdEncoding.EncodeToString([]byte("abc"))
	raw, _ := json.Marshal(AndMesaji{
		Tur: "dosyaSecildi",
		Dosya: &DosyaSecildi{
			ID: "ist1", Ad: "ornek.txt", TurMime: "text/plain", Boyut: 3, VeriBase64: b64,
		},
	})
	msg, ok = OlayaCevir(raw)
	if !ok {
		t.Fatal("dosyaSecildi çözülemedi")
	}
	ds, isDS := msg.(DosyaSecildi)
	if !isDS || ds.ID != "ist1" || ds.Ad != "ornek.txt" {
		t.Fatalf("beklenmeyen DosyaSecildi: %#v", msg)
	}
	bayt, err := ds.Baytlar()
	if err != nil || string(bayt) != "abc" {
		t.Fatalf("Baytlar = (%q, %v)", bayt, err)
	}
}
