//go:build !linux || android

package updater

func guncellemeHedefYolu(exe string) (string, bool, error) {
	return exe, false, nil
}

func katmanSurumuKaydet(string, string, bool) {}

// KullaniciKatmaninaGec, Linux dışındaki platformlarda boş işlemdir.
func KullaniciKatmaninaGec() {}

func katmanEskiyiTemizle() {}
