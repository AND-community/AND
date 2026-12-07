package updater

import (
	"runtime"
	"runtime/debug"
)

// Derleme, bu ikilinin derlendiği commit'tir. CI'da -ldflags
// "-X …/updater.Derleme=<sha>" ile gömülür (gomobile bind git bilgisini
// kendiliğinden yazmaz); boşsa Go'nun derlemeye eklediği vcs.revision
// kullanılır. "Hakkında" ekranında gösterilir: aynı sürüm numaralı iki
// derlemeden (ör. telefondaki eski ve yeni APK) hangisinin kurulu olduğu
// görülebilsin.
var Derleme = ""

// DerlemeKodu, kısa commit kodunu döner; bilinmiyorsa "". Değiştirilmiş
// (commit edilmemiş) bir ağaçtan derlenmişse sonuna "+" eklenir.
func DerlemeKodu() string {
	if Derleme != "" {
		return kisaKod(Derleme)
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	var kod string
	var degisti bool
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			kod = s.Value
		case "vcs.modified":
			degisti = s.Value == "true"
		}
	}
	if kod == "" {
		return ""
	}
	kod = kisaKod(kod)
	if degisti {
		kod += "+"
	}
	return kod
}

// DerlemeSatiri, "Hakkında"daki "Derleme" satırıdır: Go sürümü, platform
// ve (biliniyorsa) commit kodu.
func DerlemeSatiri() string {
	s := runtime.Version() + " · " + runtime.GOOS + "/" + runtime.GOARCH
	if kod := DerlemeKodu(); kod != "" {
		s += " · " + kod
	}
	return s
}

func kisaKod(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}
