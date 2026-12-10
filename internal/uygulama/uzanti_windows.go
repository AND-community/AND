//go:build windows

package uygulama

import (
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

var (
	uzantiRegKok   = `Software\Classes\.and`
	progIDRegKok   = `Software\Classes\AND.Eklenti`
	uzantiMimeTuru = "application/vnd.and.plugin"
)

// UzantiKaydet, .and eklenti paketi uzantısını kullanıcının Windows kayıt
// defterine (HKCU\Software\Classes) kaydeder; yönetici izni gerektirmez.
// Çift tıklanan .and dosyaları "and.exe --eklenti-ac <yol>" ile açılır.
func UzantiKaydet(andExe string) error {
	if strings.TrimSpace(andExe) == "" {
		return nil
	}
	absExe, err := filepath.Abs(andExe)
	if err == nil {
		andExe = absExe
	}
	yaz := func(yol, ad, deger string) error {
		k, _, err := registry.CreateKey(registry.CURRENT_USER, yol, registry.SET_VALUE)
		if err != nil {
			return err
		}
		defer k.Close()
		return k.SetStringValue(ad, deger)
	}
	kayitlar := []struct{ yol, ad, deger string }{
		{uzantiRegKok, "", "AND.Eklenti"},
		{uzantiRegKok, "Content Type", uzantiMimeTuru},
		{uzantiRegKok, "PerceivedType", "compressed"},
		{uzantiRegKok + `\OpenWithProgids`, "AND.Eklenti", ""},
		{progIDRegKok, "", "AND Eklenti Paketi"},
		{progIDRegKok, "FriendlyTypeName", "AND Eklenti Paketi"},
		{progIDRegKok + `\DefaultIcon`, "", `"` + andExe + `",0`},
		{progIDRegKok + `\shell\open\command`, "", `"` + andExe + `" --eklenti-ac "%1"`},
	}
	for _, d := range kayitlar {
		if err := yaz(d.yol, d.ad, d.deger); err != nil {
			return err
		}
	}
	const shcneAssocChanged = 0x08000000
	pSHChangeNotify.Call(shcneAssocChanged, 0, 0, 0)
	return nil
}

// UzantiSil, UzantiKaydet tarafından yazılan .and uzantı kaydını kaldırır.
func UzantiSil() error {
	sil := []string{
		progIDRegKok + `\shell\open\command`,
		progIDRegKok + `\shell\open`,
		progIDRegKok + `\shell`,
		progIDRegKok + `\DefaultIcon`,
		progIDRegKok,
		uzantiRegKok + `\OpenWithProgids`,
		uzantiRegKok,
	}
	for _, yol := range sil {
		if err := registry.DeleteKey(registry.CURRENT_USER, yol); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
	}
	const shcneAssocChanged = 0x08000000
	pSHChangeNotify.Call(shcneAssocChanged, 0, 0, 0)
	return nil
}
