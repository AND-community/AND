package masaustu

import (
	"context"
	"slices"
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
	if u == nil || d == nil || u.arayuz == nil || d.APIAdresi == "" {
		return
	}
	d.mu.Lock()
	adaylar := append([]pluginmgr.Plugin(nil), d.eklentiler...)
	d.mu.Unlock()

	for _, pl := range adaylar {
		if !pl.Enabled || pl.Manifest.ScheduleSeconds < 60 || !arayuzKipinde(pl) {
			continue
		}
		if !slices.Contains(pl.Manifest.Permissions, pluginapi.IzinArkaPlan) {
			continue
		}
		gomulu := d.GomuluEklentiler != nil && d.GomuluEklentiler[pl.Name()] != nil
		if pluginmgr.Uyumlu(pl) != nil || (!gomulu && pluginmgr.Dogrula(pl) != nil) {
			continue
		}
		if !gomulu && !pluginmgr.IzinOnayli(u.dir, pl.Name(), pl.Manifest.Permissions) {
			continue
		}
		aralik := time.Duration(pl.Manifest.ScheduleSeconds) * time.Second
		if son, ok := sonCalisma[pl.Name()]; ok && simdi.Sub(son) < aralik {
			continue
		}

		o := u.arayuz.calisan(pl.Name())
		if o == nil {
			if _, err := u.icerideBaslat(d, pl, kendiligindenSutun, kendiligindenSatir); err == nil {
				o = u.arayuz.calisan(pl.Name())
			}
		}
		if o != nil {
			sonCalisma[pl.Name()] = simdi
			_ = o.gonder(arayuz.AndMesaji{Tur: "olay", Olay: arayuz.OlayZamanlayici})
		}
	}
}
