//go:build android

package hesap

import (
	"os/exec"
	"strings"
)

// Android'de bilgisayar adı "localhost"tur; liste için telefonun modeli
// (ör. "Pixel 8") kullanılır.
func init() {
	cihazAdiBul = func() string {
		out, err := exec.Command("getprop", "ro.product.model").Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
}
