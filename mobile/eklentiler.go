package mobile

// eklentiler.go — mobilde süreç-içi (io.Pipe + arayuz.Model) çalıştırılan
// resmi eklenti kataloğu ve kalıcı kurulum yükleyicisi. Varsayılan
// kurulumda hiçbir eklenti önceden yüklü gelmez; kullanıcı Ayarlar ›
// Eklentiler › Resmi eklentiler üzerinden kurduğunda görünür ve etkinleşir.

import (
	admin "github.com/lucian95511/and/Eklentiler/admin/eklenti"
	gazetez "github.com/lucian95511/and/Eklentiler/gazetez/eklenti"
	ozelchat "github.com/lucian95511/and/Eklentiler/ozel_chat/eklenti"
	site "github.com/lucian95511/and/Eklentiler/site/eklenti"
	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/internal/masaustu"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

type mobilResmiGomulu struct {
	manifest pluginapi.Manifest
	fabrika  func(*pluginapi.Client, string) arayuz.Model
}

var mobilGomuluListesi = []mobilResmiGomulu{
	{manifest: admin.Manifest, fabrika: admin.New},
	{manifest: gazetez.Manifest, fabrika: gazetez.New},
	{manifest: ozelchat.Manifest, fabrika: ozelchat.New},
	{manifest: site.Manifest, fabrika: site.New},
}

func mobilGomuluEklentiler(dir string) (kurulu, katalog []pluginmgr.Plugin, fabrikalar map[string]func(*pluginapi.Client, string) arayuz.Model) {
	katalog = make([]pluginmgr.Plugin, 0, len(mobilGomuluListesi))
	fabrikalar = make(map[string]func(*pluginapi.Client, string) arayuz.Model, len(mobilGomuluListesi))
	for _, g := range mobilGomuluListesi {
		katalog = append(katalog, pluginmgr.Plugin{Manifest: g.manifest, Enabled: true})
		fabrikalar[g.manifest.Name] = g.fabrika
	}
	kurulu = masaustu.MobilKuruluEklentiler(dir, katalog)
	harici := pluginmgr.DiscoverHarici(dir, katalog)
	if len(harici) > 0 {
		pluginmgr.ApplySavedState(harici, dir)
		kurulu = append(kurulu, harici...)
	}
	return kurulu, katalog, fabrikalar
}
