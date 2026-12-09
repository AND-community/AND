//go:build !windows && !linux

package uygulama

// UzantiKaydet ve UzantiSil, Windows ve Linux dışındaki sistemlerde şimdilik
// etkisizdir (.and paketleri uygulama içinden doğrudan seçilebilir).
func UzantiKaydet(string) error { return nil }
func UzantiSil() error          { return nil }
