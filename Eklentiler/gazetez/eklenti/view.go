package eklenti

// view.go — Gazetez eklentisinin terminal arayüzü (and --terminal).

import (
	"fmt"
	"strings"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/ui"
)

func (m model) View() string {
	iw := ui.ContentWidth(m.w)
	yayin := m.yazimGunu + 1
	baslikSag := dil.F("Sayı %d · %s", sayiNo(yayin), dil.Tarih(gunZamani(yayin)))

	var b strings.Builder
	b.WriteString(ui.Header(iw, []string{"Gazetez", m.sekmeBasligi()}, ui.S.Muted.Render(baslikSag)))
	b.WriteString("\n\n")

	if !m.okumaModu {
		aktif := 0
		if m.sekme == sekmeMektuplar {
			aktif = 1
		} else if m.sekme == sekmeArsiv {
			aktif = 2
		}
		b.WriteString(ui.Tabs(aktif, dil.T("Bugünün Gazetesi"), dil.T("Okur Mektupları"), dil.T("Arşiv")))
		b.WriteString("\n\n")
	}

	if m.hata != nil {
		b.WriteString(ui.Notice(ui.KindError, m.hataMetni()))
		b.WriteString("\n\n")
	}

	switch {
	case m.okumaModu:
		b.WriteString(m.haberOkumaTUI(iw))
	case m.sekme == sekmeMektuplar:
		b.WriteString(m.mektuplarTUI(iw))
	case m.sekme == sekmeArsiv:
		b.WriteString(m.arsivTUI(iw))
	default:
		b.WriteString(m.haberListesiTUI(iw))
	}

	var ipuclari []ui.Hint
	if m.okumaModu {
		ipuclari = []ui.Hint{
			ui.H("↑/↓", dil.T("kaydır")),
			ui.H("esc", dil.T("geri")),
			ui.H("q", dil.T("çıkış")),
		}
	} else {
		ipuclari = []ui.Hint{
			ui.H("↑/↓", dil.T("seç")),
			ui.H("enter", dil.T("aç")),
			ui.H("←/→", dil.T("önceki/sonraki sayı")),
			ui.H("tab", dil.T("sekme")),
			ui.H("r", dil.T("yenile")),
			ui.H("q", dil.T("çıkış")),
		}
	}
	alt := ui.Divider(iw) + "\n" +
		ui.S.Muted.Render(m.durumSatiri()) + "\n" +
		ui.KeyHints(iw, ipuclari...)

	return ui.Page(m.w, m.h, b.String(), alt)
}

func (m model) sekmeBasligi() string {
	switch m.sekme {
	case sekmeMektuplar:
		return dil.T("Okur Mektupları")
	case sekmeArsiv:
		return dil.T("Arşiv")
	default:
		return dil.T("Bugünün Gazetesi")
	}
}

func (m model) haberListesiTUI(iw int) string {
	var b strings.Builder
	if m.baski.Duyuru != "" {
		b.WriteString(ui.Notice(ui.KindInfo, ui.Truncate(m.baski.Duyuru, max(iw-4, 20))))
		b.WriteString("\n\n")
	}
	liste := m.gorunenHaberler()
	if len(liste) == 0 {
		if m.baskiYukleniyr {
			return b.String() + ui.Notice(ui.KindPending, dil.T("Gazete yükleniyor…"))
		}
		return b.String() + ui.S.Muted.Render(dil.T("Bu sayıda henüz haber yok."))
	}
	for i, h := range liste {
		seg := []ui.Seg{
			ui.C("["+BolumAdi(h.Bolum)+"] ", ui.P.Accent),
			ui.T(h.Baslik),
			ui.M("  @" + h.Yazar),
		}
		if tp := h.TepkiToplami(); tp > 0 {
			seg = append(seg, ui.M(fmt.Sprintf("  ♥ %d", tp)))
		}
		b.WriteString(ui.Row(iw, i == m.imlec, seg...))
		b.WriteByte('\n')
	}
	return b.String()
}

func (m model) haberOkumaTUI(iw int) string {
	h, ok := m.aktifHaber()
	if !ok {
		return ui.S.Muted.Render(dil.T("Bu sayıda henüz haber yok."))
	}
	olcu := ui.Measure(iw)
	var b strings.Builder
	b.WriteString(ui.S.Title.Render(ui.Wrap(h.Baslik, olcu)))
	b.WriteByte('\n')
	b.WriteString(ui.S.Muted.Render("@" + h.Yazar + " · " + BolumAdi(h.Bolum)))
	if ozet := h.TepkiOzeti(); ozet != "" {
		b.WriteString("  " + ui.S.Accent.Render(ozet))
	}
	b.WriteString("\n" + ui.Divider(olcu) + "\n\n")
	b.WriteString(ui.Wrap(h.Govde, olcu))
	b.WriteString("\n\n" + ui.S.Muted.Render(haberWebAdresi(m.yazimGunu+1, h.ID)))

	satirlar := strings.Split(b.String(), "\n")
	if m.okumaKaydir > 0 && m.okumaKaydir < len(satirlar) {
		satirlar = satirlar[m.okumaKaydir:]
	}
	return strings.Join(satirlar, "\n")
}

func (m model) mektuplarTUI(iw int) string {
	if len(m.baski.Mektuplar) == 0 {
		return ui.S.Muted.Render(dil.T("Bu sayıda okur mektubu yok"))
	}
	olcu := ui.Measure(iw)
	var b strings.Builder
	for i, mk := range m.baski.Mektuplar {
		if i > 0 {
			b.WriteByte('\n')
		}
		baslik := "@" + mk.Yazar
		if mk.HaberBaslik != "" {
			baslik += " → " + mk.HaberBaslik
		}
		b.WriteString(ui.Row(iw, i == m.imlec, ui.C(baslik, ui.P.Name)))
		b.WriteByte('\n')
		b.WriteString("  " + strings.ReplaceAll(ui.Wrap(mk.Metin, max(olcu-2, 20)), "\n", "\n  "))
		b.WriteByte('\n')
	}
	return b.String()
}

func (m model) arsivTUI(iw int) string {
	liste := m.siraliArsiv()
	if len(liste) == 0 {
		if m.arsivYukleniyr {
			return ui.Notice(ui.KindPending, dil.T("Gazete yükleniyor…"))
		}
		return ui.S.Muted.Render(dil.T("Arşiv boş"))
	}
	var b strings.Builder
	for i, bs := range liste {
		b.WriteString(ui.Row(iw, i == m.imlec,
			ui.C(dil.F("Sayı %d", bs.SayiNo), ui.P.Accent),
			ui.T("  "+dil.Tarih(gunZamani(bs.YayinGunu))),
			ui.M(fmt.Sprintf("  ·  %d %s  ·  ♥ %d", bs.HaberSayisi, dil.T("Haber"), bs.Begeni)),
		))
		b.WriteByte('\n')
	}
	return b.String()
}
