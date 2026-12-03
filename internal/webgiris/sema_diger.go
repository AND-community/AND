//go:build !windows && !linux

package webgiris

// SemaKaydet bu işletim sisteminde yapılmaz (macOS'ta and:// kaydı bir .app
// paketi gerektirir); yerel köprü ve kodla giriş çalışır.
func SemaKaydet(string) error { return nil }

// SemaSil bu işletim sisteminde yapılacak bir şey bırakmaz.
func SemaSil() error { return nil }
