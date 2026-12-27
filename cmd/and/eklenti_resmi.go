package main

// eklenti_resmi.go — "and eklenti kur <ad>" ve "and eklenti kaldir <ad>"in
// resmi eklentiler için olan yolu. Hazır sürüm arşivi yalnızca AND'ı taşır;
// resmi eklentiler AND'ın kendi sürümünün yayınından indirilir, imzalı özet
// dosyasıyla doğrulanır ve AND'ın yanındaki Eklentiler/<ad>/ klasörüne
// kurulur (masaüstündeki Ayarlar › Eklentiler ile aynı yol).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
)

// GitHub'a giden adımlar; testler değiştirir.
var (
	resmiSurumuAl     = updater.KendiSurumu
	resmiKatalogAl    = updater.ResmiEklentiler
	resmiEklentiyiKur = updater.ResmiEklentiKur
)

// resmiKatalogSuresi, sürüm bilgisi ve eklentinin manifesti (küçük dosyalar)
// için beklenen en uzun süredir.
const resmiKatalogSuresi = 2 * time.Minute

// yolVar, s'nin var olan bir dosya ya da klasör olmasıdır.
func yolVar(s string) bool {
	_, err := os.Stat(s)
	return err == nil
}

// kuruluResmi, ad'lı resmi eklenti AND'ın Eklentiler klasöründe kuruluysa
// onu döner.
func kuruluResmi(ad string) (pluginmgr.Plugin, bool) {
	resmi, ok := pluginmgr.ResmiAd(ad)
	if !ok {
		return pluginmgr.Plugin{}, false
	}
	for _, p := range pluginmgr.Discover() {
		if p.Name() == resmi && pluginmgr.ResmiMi(p) {
			return p, true
		}
	}
	return pluginmgr.Plugin{}, false
}

// resmiAdBaskaYerde, resmi bir adın Eklentiler/<ad>/ dışında da bulunmasıdır
// (AND'ın yanında tek başına ya da eski bir sürümde dışarıdan kurulmuş). O
// zaman kaldırma genel yoldan gider ve ne yapılacağını o söyler; hiçbir yerde
// yoksa eklenti kurulu değildir.
func resmiAdBaskaYerde(ad string) bool {
	for _, p := range pluginmgr.Discover() {
		if strings.EqualFold(p.Name(), ad) {
			return true
		}
	}
	if dir, err := eklentiVeriDizini(); err == nil {
		for k := range pluginmgr.Kurulumlar(dir) {
			if strings.EqualFold(k, ad) {
				return true
			}
		}
	}
	return false
}

func eklentiResmiKur(ad string, evet bool, in io.Reader, out io.Writer) error {
	if p, ok := kuruluResmi(ad); ok {
		fmt.Fprintln(out, dil.F("%s zaten kurulu.", ad)+" "+filepath.Dir(p.ExePath))
		return nil
	}
	// Sürüm bilgisi ve manifest küçük dosyalardır; onay sorusunda geçen süre
	// hiçbir sınıra sayılmaz.
	kctx, kiptal := context.WithTimeout(context.Background(), resmiKatalogSuresi)
	defer kiptal()
	info, err := resmiSurumuAl(kctx)
	if errors.Is(err, updater.ErrResmiSurumDegil) {
		return errors.New(dil.T("Resmi eklentiler yalnızca AND'ın hazır sürümlerinden kurulabilir. AND'ı kaynaktan derlediysen eklentileri de derle (bkz. README)."))
	}
	if err != nil {
		return err
	}
	katalog, err := resmiKatalogAl(kctx, info, []string{ad})
	if err != nil {
		return err
	}
	if len(katalog) == 0 {
		return errors.New(dil.F("%s bu sürümde bu bilgisayar için yayımlanmamış.", ad))
	}
	m, err := pluginmgr.ManifestCoz(katalog[0].Manifest)
	if err != nil {
		return err
	}
	resmiOzeti(out, m, info.TagName)
	fmt.Fprintln(out)
	if !evet && !onayla(in, out, dil.T("Kurulsun mu?")) {
		fmt.Fprintln(out, dil.T("Kurulmadı."))
		return nil
	}
	dizin, err := pluginmgr.ResmiDizin()
	if err != nil {
		return err
	}
	// İndirme yavaş ama ilerliyorsa sürer; takılan bağlantıyı updater'ın
	// durma bekçisi keser.
	ctx, cancel := context.WithTimeout(context.Background(), updater.UzunIndirmeSiniri)
	defer cancel()
	exe, err := resmiEklentiyiKur(ctx, info, ad, dizin)
	if err != nil {
		return errors.New(dil.F("%s kurulamadı: %v", ad, err))
	}
	fmt.Fprintln(out, "✓ "+dil.F("%s kuruldu: %s", ad, filepath.Dir(exe)))
	if len(m.Permissions) > 0 {
		fmt.Fprintln(out, dil.T("İstediği izinler eklentiyi ilk açtığında sorulacak."))
	}
	if dir, err := eklentiVeriDizini(); err == nil && andCalisiyor(dir) {
		fmt.Fprintln(out, dil.T("AND şu an açık: eklentiyi menüde görmek için AND'ı yeniden başlat."))
	}
	return nil
}

// resmiOzeti, kurulacak resmi eklentiyi kullanıcıya anlatır.
func resmiOzeti(out io.Writer, m pluginapi.Manifest, surum string) {
	lw := etiketGenisligi(9, dil.K("Eklenti"), "Açıklama", "Kaynak", dil.K("İzinler"))
	kv := func(k, v string) { fmt.Fprintf(out, "%-*s %s\n", lw, dil.T(k)+":", v) }
	s := ""
	if m.Version != "" {
		s = " v" + strings.TrimPrefix(m.Version, "v")
	}
	kv("Eklenti", fmt.Sprintf("%s (%s)%s", pluginui.Safe(m.GorunenAd()), m.Name, s))
	if m.Description != "" {
		kv("Açıklama", pluginui.Safe(m.GorunenAciklama()))
	}
	kv("Kaynak", dil.F("AND %s resmi sürümü (imzası doğrulandı)", surum))
	if len(m.Permissions) == 0 {
		kv("İzinler", dil.T("izin istemiyor: yalnızca herkese açık içeriği (forum, genel sohbet, kimliğin) okuyabilir"))
		return
	}
	kv("İzinler", "")
	for _, iz := range m.Permissions {
		if b, ok := pluginapi.IzinBul(iz); ok {
			fmt.Fprintf(out, "  ● %s — %s\n", dil.T(b.Baslik), dil.T(b.Aciklama))
		}
	}
}

func eklentiResmiKaldir(p pluginmgr.Plugin, evet bool, in io.Reader, out io.Writer) error {
	dir, err := eklentiVeriDizini()
	if err != nil {
		return err
	}
	if !evet && !onayla(in, out, dil.F("%s kaldırılsın mı?", p.Name())) {
		fmt.Fprintln(out, dil.T("Kaldırılmadı."))
		return nil
	}
	if err := pluginmgr.ResmiKaldir(dir, p); err != nil {
		return err
	}
	fmt.Fprintln(out, "✓ "+dil.F("%s kaldırıldı.", p.Name()))
	fmt.Fprintln(out, dil.F("Eklentinin kendi kaydettiği dosyalar silinmedi; varsa %s içindedir.", dir))
	if andCalisiyor(dir) {
		fmt.Fprintln(out, dil.T("AND şu an açık: değişikliği menüde görmek için AND'ı yeniden başlat."))
	}
	return nil
}
