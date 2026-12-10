//go:build !race

package wasmeklenti

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"github.com/tetratelabs/wazero"
)

var (
	onbellekMu sync.Mutex
	onbellek   = map[string]wazero.CompilationCache{}
)

func alDerlemeOnbellegi(veriDizini string) wazero.CompilationCache {
	anahtar := ""
	if veriDizini != "" {
		anahtar = filepath.Join(veriDizini, "wasm-cache")
	}
	onbellekMu.Lock()
	defer onbellekMu.Unlock()
	if c, ok := onbellek[anahtar]; ok {
		return c
	}
	var c wazero.CompilationCache
	if anahtar != "" {
		if dc, err := wazero.NewCompilationCacheWithDir(anahtar); err == nil {
			c = dc
		}
	}
	if c == nil {
		c = wazero.NewCompilationCache()
	}
	onbellek[anahtar] = c
	return c
}

// OnbellekTemizle, veriDizini altındaki derlenmiş WASM makine kodu
// önbelleğini kapatır ve siler.
func OnbellekTemizle(veriDizini string) {
	if veriDizini == "" {
		return
	}
	anahtar := filepath.Join(veriDizini, "wasm-cache")
	onbellekMu.Lock()
	c := onbellek[anahtar]
	delete(onbellek, anahtar)
	onbellekMu.Unlock()
	if c != nil {
		_ = c.Close(context.Background())
	}
	_ = os.RemoveAll(anahtar)
}

func yeniRuntimeConfig(veriDizini string) wazero.RuntimeConfig {
	return wazero.NewRuntimeConfig().WithCompilationCache(alDerlemeOnbellegi(veriDizini))
}
