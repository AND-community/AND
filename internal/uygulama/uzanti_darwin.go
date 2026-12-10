//go:build darwin

package uygulama

import (
	"os/exec"
	"path/filepath"
	"strings"
)

const lsregisterYolu = "/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

// UzantiKaydet, macOS LaunchServices veritabanına AND.app paketini kaydeder.
func UzantiKaydet(exe string) error {
	if strings.TrimSpace(exe) == "" {
		return nil
	}
	appDir := appPaketiYolu(exe)
	if appDir == "" {
		return nil
	}
	_ = exec.Command(lsregisterYolu, "-f", appDir).Run()
	return nil
}

// UzantiSil, macOS LaunchServices veritabanından AND.app kaydını siler.
func UzantiSil() error {
	if dir, err := KurulumDizini(); err == nil {
		_ = exec.Command(lsregisterYolu, "-u", dir).Run()
	}
	return nil
}

func appPaketiYolu(exe string) string {
	// AND.app/Contents/MacOS/and -> AND.app
	macos := filepath.Dir(exe)
	contents := filepath.Dir(macos)
	app := filepath.Dir(contents)
	if strings.HasSuffix(strings.ToLower(app), ".app") {
		return app
	}
	return ""
}
