package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/dmmgr"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/filemgr"
	"github.com/lucian95511/and/internal/masaustu"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/protokol"
)

// bildirimLogosuHazirla, gömülü AND logosunu veri dizinine yazar ve yolunu
// döndürür; işletim sistemi bildirimleri bu dosyayı simge olarak gösterir.
func bildirimLogosuHazirla(dir string) string {
	if dir == "" {
		return ""
	}
	yol := filepath.Join(dir, "bildirim_logo.png")
	if _, err := os.Stat(yol); err == nil {
		return yol
	}
	b := masaustu.LogoBaytlari()
	if len(b) == 0 {
		return ""
	}
	if err := dosya.HizliAtomikYaz(yol, b, 0o644); err != nil {
		return ""
	}
	return yol
}

// bildirimAdapter, bildirim.Merkez'i pluginapi.NotificationBackend arayüzüne
// bağlar ve eklenti adlarını görünen etiketlerine çevirir.
type bildirimAdapter struct {
	merkez    *bildirim.Merkez
	etiketler map[string]string
	izinli    func(string) bool
}

func eklentiEtiketleri(plugins []pluginmgr.Plugin) map[string]string {
	m := make(map[string]string, len(plugins))
	for _, p := range plugins {
		etiket := p.Label()
		if etiket == "" {
			etiket = p.Name()
		}
		m[p.Name()] = etiket
	}
	return m
}

func (a *bildirimAdapter) kaynakEtiketi(kaynak string) string {
	if kaynak == bildirim.KaynakAND {
		return "AND"
	}
	if kaynak == bildirim.KaynakForum {
		return dil.T("Forum")
	}
	if e := a.etiketler[kaynak]; e != "" {
		return dil.T(e)
	}
	return kaynak
}

func (a *bildirimAdapter) AddNotification(source string, req pluginapi.NotifyReq) (pluginapi.NotifyResp, error) {
	if a.izinli != nil && !a.izinli(source) {
		return pluginapi.NotifyResp{}, errors.New("bildirim kaynağı etkin değil")
	}
	b, goster, err := a.merkez.Ekle(bildirim.Girdi{
		Kaynak:       source,
		KaynakEtiket: a.kaynakEtiketi(source),
		Baslik:       req.Title,
		Metin:        req.Body,
		Tur:          req.Kind,
		Hedef:        req.Target,
		Grup:         req.Group,
	})
	if err != nil {
		return pluginapi.NotifyResp{}, err
	}
	return pluginapi.NotifyResp{ID: b.ID, Shown: goster}, nil
}

func (a *bildirimAdapter) ListNotifications(source string) []pluginapi.NotificationInfo {
	liste := a.merkez.Listele(bildirim.Filtre{Kaynak: source})
	out := make([]pluginapi.NotificationInfo, 0, len(liste))
	for _, b := range liste {
		out = append(out, pluginapi.NotificationInfo{
			ID:          b.ID,
			Source:      b.Kaynak,
			SourceLabel: b.KaynakEtiket,
			Title:       b.Baslik,
			Body:        b.Metin,
			Kind:        bildirimTuruAPI(b.Tur),
			Target:      b.Hedef,
			Group:       b.Grup,
			Count:       b.Sayac,
			CreatedAt:   b.Zaman,
			Read:        b.Okundu,
		})
	}
	return out
}

func (a *bildirimAdapter) MarkNotificationRead(source, id, group string) bool {
	if id != "" {
		return a.merkez.OkunduIsaretle(id, source)
	}
	return a.merkez.GrupOkunduIsaretle(source, group) > 0
}

func (a *bildirimAdapter) DismissNotification(source, id, group string) bool {
	if id != "" {
		return a.merkez.Sil(id, source)
	}
	return a.merkez.GrupSil(source, group) > 0
}

func bildirimTuruAPI(tur string) string {
	switch tur {
	case bildirim.TurIyi:
		return pluginapi.BildirimIyi
	case bildirim.TurUyari:
		return pluginapi.BildirimUyari
	case bildirim.TurHata:
		return pluginapi.BildirimHata
	default:
		return pluginapi.BildirimBilgi
	}
}

// bildirimleriDinle, gelen özel mesajları (insanlar arası olanları; eklenti
// makine iletileri değil) ve gelen dosya aktarımı onay isteklerini bildirim
// merkezine iletir. Böylece Özel Chat kapalıyken bile kullanıcı haberdar olur.
func bildirimleriDinle(ctx context.Context, merkez *bildirim.Merkez, dm *dmmgr.Broker, fm *filemgr.Broker, izinli func(string) bool) {
	if merkez == nil {
		return
	}
	var (
		dmCh   chan pluginapi.DMMsg
		onayCh chan pluginapi.FileConsentReq
	)
	if dm != nil {
		dmCh = dm.Subscribe()
		defer dm.Unsubscribe(dmCh)
	}
	if fm != nil {
		onayCh = fm.SubscribeConsentObserver()
		defer fm.UnsubscribeConsentObserver(onayCh)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case m, ok := <-dmCh:
			if !ok {
				dmCh = nil
				continue
			}
			if protokol.MakineIletisiMi(m.Text) {
				continue
			}
			if izinli != nil && !izinli("ozel_chat") {
				continue
			}
			kimden := m.From
			if kimden == "" {
				kimden = m.VerifiedPeerID
			}
			_, _, _ = merkez.Ekle(bildirim.Girdi{
				Kaynak:       "ozel_chat",
				KaynakEtiket: dil.T("Özel Chat"),
				Baslik:       kimden,
				Metin:        m.Text,
				Tur:          bildirim.TurBilgi,
				Hedef:        "peer:" + m.VerifiedPeerID,
				Grup:         "dm:" + m.VerifiedPeerID,
			})
		case req, ok := <-onayCh:
			if !ok {
				onayCh = nil
				continue
			}
			if protokol.MakineDosyasiMi(req.Filename) {
				continue
			}
			if izinli != nil && !izinli("ozel_chat") {
				continue
			}
			_, _, _ = merkez.Ekle(bildirim.Girdi{
				Kaynak:       "ozel_chat",
				KaynakEtiket: dil.T("Özel Chat"),
				Baslik:       dil.T("Gelen dosya isteği"),
				Metin:        req.Filename,
				Tur:          bildirim.TurUyari,
				Grup:         "dosya:" + req.TransferID,
			})
		}
	}
}
