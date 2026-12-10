//go:build !windows && !linux && !darwin

package uygulama

import "errors"

var errDesteklenmiyor = errors.New("bu özellik yalnızca Windows, Linux ve macOS'ta desteklenir")

func UygulamaKimligiAyarla()         {}
func Destekli() bool                 { return false }
func KurulumDizini() (string, error) { return "", errDesteklenmiyor }
func Durum() DurumBilgisi            { return DurumBilgisi{} }
func BaslangicAyarla(bool) error     { return errDesteklenmiyor }
func KurZip([]byte, string, KurSecenekleri) error {
	return errDesteklenmiyor
}
func MevcutDizindenKur(string, KurSecenekleri) (bool, error) {
	return false, errDesteklenmiyor
}
func Baslat() error                          { return errDesteklenmiyor }
func Kaldir(string, bool) error              { return errDesteklenmiyor }
func EtkilesimliKur(string) error            { return errDesteklenmiyor }
func EtkilesimliKaldir(string) (bool, error) { return false, errDesteklenmiyor }
