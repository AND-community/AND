//go:build !linux

package uygulama

// MenuKisayoluKaydet, Linux dışında boş işlemdir: Windows'ta kısayolları
// kurucu ekler, macOS'ta AND.app kullanılır.
func MenuKisayoluKaydet(string) error { return nil }
