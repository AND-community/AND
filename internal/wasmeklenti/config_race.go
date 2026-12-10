//go:build race

package wasmeklenti

import "github.com/tetratelabs/wazero"

// OnbellekTemizle, -race derlemelerinde yorumlayıcı kipi kullanıldığı için
// boş işlemdir.
func OnbellekTemizle(string) {}

func yeniRuntimeConfig(string) wazero.RuntimeConfig {
	return wazero.NewRuntimeConfigInterpreter()
}
