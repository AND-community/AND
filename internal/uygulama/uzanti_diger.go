//go:build !windows && !linux && !darwin

package uygulama

// UzantiKaydet ve UzantiSil, desteklenmeyen platformlarda boş işlemdir.
func UzantiKaydet(string) error { return nil }
func UzantiSil() error          { return nil }
