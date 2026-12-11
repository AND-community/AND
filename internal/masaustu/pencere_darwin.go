//go:build darwin

package masaustu

import "os/exec"

// MevcutPencereyiGoster, macOS'ta yerleşik sistem tepsisi penceresi olmadığı için
// false döner.
func MevcutPencereyiGoster() bool { return false }

// pencereAc, macOS'ta kurulu Chromium tabanlı bir tarayıcıyı adres çubuğu
// olmadan tek başına uygulama (--app) penceresi olarak açar; bulunamazsa
// Ac() varsayılan tarayıcıya (tarayicidaAc) düşer.
func pencereAc(adres, veriDizini string, _ [3]uint8) (pencere, error) {
	return tarayiciUygulamaPenceresiAc(adres, veriDizini)
}

// tarayicidaAc, adresi varsayılan macOS tarayıcısında açar.
func tarayicidaAc(adres string) error {
	cmd := exec.Command("open", adres)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
