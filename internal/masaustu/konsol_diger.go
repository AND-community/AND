//go:build !windows

package masaustu

import (
	"errors"
	"os/exec"
	"runtime"

	"github.com/lucian95511/and/dil"
)

// oykunuculer, Linux'ta denenecek terminal öykünücüleridir ve programı
// çalıştırmak için bekledikleri bayraktır.
var oykunuculer = [][]string{
	{"x-terminal-emulator", "-e"},
	{"gnome-terminal", "--"},
	{"konsole", "-e"},
	{"xfce4-terminal", "-x"},
	{"ghostty", "-e"},
	{"foot", "-e"},
	{"wezterm", "start", "--"},
	{"kitty", "--"},
	{"alacritty", "-e"},
	{"tilix", "-e"},
	{"mate-terminal", "-x"},
	{"lxterminal", "-e"},
	{"xterm", "-e"},
}

// konsoldaBaslat, cmd'yi bir terminal öykünücüsünün penceresinde başlatır.
// macOS'ta ve terminal bulunamayan sistemlerde hata döner: eklentiler orada
// terminal arayüzünden (and) açılır.
func konsoldaBaslat(cmd *exec.Cmd) (func() error, error) {
	if runtime.GOOS == "linux" || runtime.GOOS == "freebsd" {
		for _, t := range oykunuculer {
			yol, err := exec.LookPath(t[0])
			if err != nil {
				continue
			}
			args := make([]string, 0, len(t)-1+len(cmd.Args))
			args = append(args, t[1:]...)
			args = append(args, cmd.Args...)
			k := exec.Command(yol, args...)
			k.Dir, k.Env = cmd.Dir, cmd.Env
			if err := k.Start(); err != nil {
				continue
			}
			return k.Wait, nil
		}
	}
	return nil, errors.New(dil.T("Eklentiler bu sistemde şimdilik yalnızca terminal arayüzünden açılabilir: and --terminal"))
}
