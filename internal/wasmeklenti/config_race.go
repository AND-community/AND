//go:build race

package wasmeklenti

import "github.com/tetratelabs/wazero"

func yeniRuntimeConfig() wazero.RuntimeConfig {
	return wazero.NewRuntimeConfigInterpreter()
}
