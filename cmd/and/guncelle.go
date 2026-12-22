package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/updater"
)

var (
	guncelleDenetleFn          = updater.Check
	guncelleBilgiFn            = updater.BilgiSor
	guncelleUygulaFn           = updater.Apply
	guncelleEklentiUygulaFn    = updater.ApplyPlugins
	guncelleEklentiHedefleriFn = func() []updater.EklentiHedefi {
		dir, err := veriDiziniYolu()
		if err != nil {
			return nil
		}
		return eklentiHedefleri(pluginmgr.DiscoverWithState(dir))
	}
	guncelleImzaliMi = func() bool { return updater.UpdateSigningKeyHex != "" }
)

func guncelleKomutu(out io.Writer) error {
	// Denetim küçük bir istektir; indirmenin süresi aşağıda ayrıca verilir.
	ctx, iptal := context.WithTimeout(context.Background(), 2*time.Minute)
	defer iptal()

	if !guncelleImzaliMi() {
		info, err := guncelleBilgiFn(ctx)
		if err != nil {
			return err
		}
		if info != nil {
			_, err = fmt.Fprintln(out, dil.F("AND %s (kaynak derlemesi) — son resmi sürüm: %s", updater.Version, info.TagName))
			return err
		}
		_, err = fmt.Fprintln(out, dil.F("AND %s (kaynak derlemesi) — otomatik güncelleme yalnızca resmi sürümlerde çalışır.", updater.Version))
		return err
	}

	info, err := guncelleDenetleFn(ctx)
	if err != nil {
		return err
	}
	if info == nil {
		_, err = fmt.Fprintln(out, dil.F("AND %s zaten güncel.", updater.Version))
		return err
	}

	if _, err := fmt.Fprintln(out, dil.F("Yeni sürüm indiriliyor: %s...", info.TagName)); err != nil {
		return err
	}
	// İndirme yavaş ama ilerliyorsa sürer; takılan bağlantıyı updater'ın
	// durma bekçisi keser.
	uctx, uiptal := context.WithTimeout(context.Background(), updater.UzunIndirmeSiniri)
	defer uiptal()
	if err := guncelleUygulaFn(uctx, info); err != nil {
		return err
	}
	var guncellenen []string
	if guncelleEklentiUygulaFn != nil && guncelleEklentiHedefleriFn != nil {
		var hatalar []error
		guncellenen, hatalar = guncelleEklentiUygulaFn(uctx, info, guncelleEklentiHedefleriFn())
		for _, e := range hatalar {
			_, _ = fmt.Fprintln(out, "updater: eklenti:", e)
		}
	}
	if len(guncellenen) > 0 {
		_, err = fmt.Fprintln(out, dil.F("AND %s ve %d eklenti kuruldu.", info.TagName, len(guncellenen)))
		return err
	}
	_, err = fmt.Fprintln(out, dil.F("AND %s kuruldu.", info.TagName))
	return err
}
