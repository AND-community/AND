package masaustu

import (
	"context"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

const zamanlayiciTikSuresi = 15 * time.Second

func (u *Uygulama) zamanlayiciCalistir(ctx context.Context, d *cekirdek) {
	tik := time.NewTicker(zamanlayiciTikSuresi)
	defer tik.Stop()
	sonCalisma := map[string]time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-u.bitti:
			return
		case simdi := <-tik.C:
			u.zamanlayiciAdim(d, simdi, sonCalisma)
		}
	}
}

func (u *Uygulama) zamanlayiciAdim(d *cekirdek, simdi time.Time, sonCalisma map[string]time.Time) {
	if u == nil || d == nil || u.arayuz == nil {
		return
	}
	d.mu.Lock()
	adaylar := append([]pluginmgr.Plugin(nil), d.eklentiler...)
	d.mu.Unlock()

	for _, pl := range adaylar {
		if !pl.Enabled || pl.Manifest.ScheduleSeconds < 60 || !arayuzKipinde(pl) {
			continue
		}
		if !pluginmgr.IzinOnayli(u.dir, pl.Name(), []string{pluginapi.IzinArkaPlan}) {
			continue
		}
		aralik := time.Duration(pl.Manifest.ScheduleSeconds) * time.Second
		if son, ok := sonCalisma[pl.Name()]; ok && simdi.Sub(son) < aralik {
			continue
		}
		sonCalisma[pl.Name()] = simdi

		o := u.arayuz.calisan(pl.Name())
		if o == nil && d.APIAdresi != "" {
			if _, err := u.icerideBaslat(d, pl, kendiligindenSutun, kendiligindenSatir); err == nil {
				o = u.arayuz.calisan(pl.Name())
			}
		}
		if o != nil {
			_ = o.gonder(arayuz.AndMesaji{Tur: "olay", Olay: arayuz.OlayZamanlayici})
		}
	}
}
