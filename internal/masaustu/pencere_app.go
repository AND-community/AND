//go:build (linux && !android) || darwin

package masaustu

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"
)

var linuxTarayiciAdaylari = []string{
	"google-chrome",
	"google-chrome-stable",
	"chromium",
	"chromium-browser",
	"brave-browser",
	"brave",
	"microsoft-edge",
	"microsoft-edge-stable",
	"vivaldi",
	"vivaldi-stable",
}

var darwinTarayiciAdaylari = []string{
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
	"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
	"/Applications/Chromium.app/Contents/MacOS/Chromium",
	"/Applications/Vivaldi.app/Contents/MacOS/Vivaldi",
}

// tarayiciUygulamaKomutu, hedef işletim sisteminde --app kipini destekleyen
// Chromium tabanlı bir tarayıcı bulur ve AND için izole profil argümanlarını
// döndürür.
func tarayiciUygulamaKomutu(
	goos, adres, veriDizini string,
	lookPath func(string) (string, error),
	stat func(string) (os.FileInfo, error),
) (string, []string, bool) {
	var yol string
	switch goos {
	case "linux":
		for _, aday := range linuxTarayiciAdaylari {
			if p, err := lookPath(aday); err == nil && p != "" {
				yol = p
				break
			}
		}
	case "darwin":
		for _, aday := range darwinTarayiciAdaylari {
			if info, err := stat(aday); err == nil && !info.IsDir() {
				yol = aday
				break
			}
		}
	}
	if yol == "" {
		return "", nil, false
	}

	profil := filepath.Join(veriDizini, "tarayici")
	args := []string{
		"--app=" + adres,
		"--user-data-dir=" + profil,
		"--class=AND",
		"--name=AND",
		"--start-maximized",
		"--no-first-run",
		"--no-default-browser-check",
	}
	return yol, args, true
}

type uygulamaTarayiciPenceresi struct {
	cmd       *exec.Cmd
	kapandiCh chan struct{}
	kapatOnce sync.Once
	kapandiO  sync.Once
}

func tarayiciUygulamaPenceresiAc(adres, veriDizini string) (pencere, error) {
	yol, args, ok := tarayiciUygulamaKomutu(runtime.GOOS, adres, veriDizini, exec.LookPath, os.Stat)
	if !ok {
		return nil, errors.New("masaustu: --app destekli tarayıcı bulunamadı")
	}
	if veriDizini != "" {
		_ = os.MkdirAll(filepath.Join(veriDizini, "tarayici"), 0o700)
	}
	cmd := exec.Command(yol, args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &uygulamaTarayiciPenceresi{
		cmd:       cmd,
		kapandiCh: make(chan struct{}),
	}
	go func() {
		_ = cmd.Wait()
		p.kapandiO.Do(func() { close(p.kapandiCh) })
	}()
	return p, nil
}

func (p *uygulamaTarayiciPenceresi) kapandi() <-chan struct{} { return p.kapandiCh }

func (p *uygulamaTarayiciPenceresi) kapat() {
	p.kapatOnce.Do(func() {
		if p.cmd != nil && p.cmd.Process != nil {
			_ = p.cmd.Process.Signal(syscall.SIGTERM)
			select {
			case <-p.kapandiCh:
				return
			case <-time.After(500 * time.Millisecond):
			}
			_ = p.cmd.Process.Kill()
		}
	})
}

func (p *uygulamaTarayiciPenceresi) oneGetir() {}
