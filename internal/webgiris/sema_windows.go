//go:build windows

package webgiris

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

// SemaKaydet, and:// bağlantılarını bu AND'a yönlendirir: kullanıcının kendi
// kayıt defteri dalına (HKCU\Software\Classes) yazar, yönetici izni gerekmez.
// Her açılışta çağrılır; AND taşınırsa yol güncellenir.
func SemaKaydet(exe string) error {
	kok := `Software\Classes\` + semaAdi
	yaz := func(yol, ad, deger string) error {
		k, _, err := registry.CreateKey(registry.CURRENT_USER, yol, registry.SET_VALUE)
		if err != nil {
			return err
		}
		defer k.Close()
		return k.SetStringValue(ad, deger)
	}
	for _, d := range []struct{ yol, ad, deger string }{
		{kok, "", "URL:AND"},
		{kok, "URL Protocol", ""},
		{kok + `\DefaultIcon`, "", `"` + exe + `",0`},
		{kok + `\shell\open\command`, "", `"` + exe + `" --giris "%1"`},
	} {
		if err := yaz(d.yol, d.ad, d.deger); err != nil {
			return err
		}
	}
	return nil
}

// SemaSil, SemaKaydet'in yazdığı kaydı siler (Ayarlar'da AND ile Giriş
// kapatılınca).
func SemaSil() error {
	kok := `Software\Classes\` + semaAdi
	for _, yol := range []string{kok + `\shell\open\command`, kok + `\shell\open`, kok + `\shell`, kok + `\DefaultIcon`, kok} {
		if err := registry.DeleteKey(registry.CURRENT_USER, yol); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
	}
	return nil
}
