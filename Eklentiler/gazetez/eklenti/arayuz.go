package eklenti

// arayuz.go — Gazetez'in AND masaüstündeki yerel arayüzü (arayuz protokolü).
// Üst araç çubuğunda sayı gezintisi, bölüm süzgeci ve yenileme; gövdede
// Bugünün Gazetesi (bölünmüş okuma), Okur Mektupları ve Arşiv sekmeleri;
// alt şeritte İstanbul 00:00 baskı geri sayımı yer alır.

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
)

func (m model) Arayuz() arayuz.Ekran {
	yayin := m.yazimGunu + 1
	sayi := sayiNo(yayin)
	tarih := dil.Tarih(gunZamani(yayin))
	sayiEtiketi := dil.F("Sayı %d · %s", sayi, tarih)

	yol := []arayuz.Kirinti{{ID: "kok", Metin: "Gazetez"}, {Metin: sayiEtiketi}}
	if m.sekme == sekmeMektuplar {
		yol = append(yol, arayuz.Kirinti{Metin: dil.T("Okur Mektupları")})
	} else if m.sekme == sekmeArsiv {
		yol = []arayuz.Kirinti{{ID: "kok", Metin: "Gazetez"}, {Metin: dil.T("Arşiv")}}
	}

	araclar := []arayuz.Oge{
		arayuz.Dugme("onceki", dil.T("Önceki"), arayuz.Hayalet, arayuz.IleIkon("geri"), arayuz.IleKisayol("["),
			arayuz.DevreDisiIse(m.yazimGunu <= m.ilkYazimGunu())),
		arayuz.Dugme("bugun", dil.T("Bugün"), arayuz.Hayalet,
			arayuz.DevreDisiIse(m.yazimGunu >= m.enSonYazimGunu() && m.sekme == sekmeGazete)),
		arayuz.Dugme("sonraki", dil.T("Sonraki"), arayuz.Hayalet, arayuz.IleKisayol("]"),
			arayuz.DevreDisiIse(m.yazimGunu >= m.enSonYazimGunu())),
	}
	if m.sekme == sekmeGazete {
		araclar = append(araclar, m.bolumSecimi())
	}
	araclar = append(araclar,
		arayuz.Dugme("yenile", dil.T("Yenile"), arayuz.IleIkon("yenile"), arayuz.IleKisayol("r")),
	)

	sekmeler := arayuz.SekmeCubugu("sekmeler", m.sekme,
		arayuz.Sekme{ID: sekmeGazete, Etiket: dil.T("Bugünün Gazetesi"), Ikon: "belge", Sayac: len(m.baski.Haberler)},
		arayuz.Sekme{ID: sekmeMektuplar, Etiket: dil.T("Okur Mektupları"), Ikon: "sohbet", Sayac: len(m.baski.Mektuplar)},
		arayuz.Sekme{ID: sekmeArsiv, Etiket: dil.T("Arşiv"), Ikon: "kure", Sayac: len(m.arsiv)},
	)

	var govde arayuz.Oge
	switch m.sekme {
	case sekmeMektuplar:
		govde = m.tekSutunGovde(sekmeler, m.mektuplarGovdesi())
	case sekmeArsiv:
		govde = m.tekSutunGovde(sekmeler, m.arsivGovdesi())
	default:
		govde = m.gazeteGovdesi(sekmeler)
	}

	return arayuz.Ekran{
		Baslik:  "Gazetez",
		Ikon:    "belge",
		Yol:     yol,
		Araclar: araclar,
		Mesgul:  m.baskiYukleniyr || m.arsivYukleniyr,
		Govde:   &govde,
		Durum:   m.durumSatiri(),
	}
}

func (m model) tekSutunGovde(sekmeler, icerik arayuz.Oge) arayuz.Oge {
	var out []arayuz.Oge
	out = append(out, sekmeler)
	if m.hata != nil {
		out = append(out, arayuz.Kart(arayuz.Metin(m.hataMetni(), arayuz.IleStil("hata"))))
	}
	out = append(out, icerik)
	return arayuz.Yigin(out...)
}

func (m model) bolumSecimi() arayuz.Oge {
	say := map[string]int{}
	for _, h := range m.baski.Haberler {
		say[h.Bolum]++
	}
	secenekler := []arayuz.Secenek{{Deger: "", Etiket: dil.T("Tüm bölümler")}}
	for _, b := range Bolumler {
		if say[b.Kod] > 0 || b.Kod == m.bolum {
			secenekler = append(secenekler, arayuz.Secenek{Deger: b.Kod, Etiket: dil.T(b.Etiket)})
		}
	}
	return arayuz.Secim("bolum", "", m.bolum, secenekler, arayuz.Aninda)
}

func (m model) durumSatiri() string {
	kalan := sonrakiBaskiKalan(m.simdi())
	parcalar := []string{dil.F("Sonraki baskı (00:00): %s", kalan)}
	if m.baski.BekleyenYarin > 0 {
		parcalar = append(parcalar, dil.F("Yarınki baskı için %d yazı bekliyor", m.baski.BekleyenYarin))
	}
	if m.baski.Begeni > 0 {
		parcalar = append(parcalar, dil.F("♥ %d beğeni", m.baski.Begeni))
	}
	return strings.Join(parcalar, "  ·  ")
}

func (m model) gazeteGovdesi(sekmeler arayuz.Oge) arayuz.Oge {
	haberler := m.gorunenHaberler()
	ogeler := make([]arayuz.ListeOgesi, 0, len(haberler))
	for _, h := range haberler {
		alt := BolumAdi(h.Bolum) + " · @" + h.Yazar
		o := arayuz.ListeOgesi{
			ID:     h.ID,
			Baslik: h.Baslik,
			Alt:    alt,
		}
		if h.KoseYazari {
			o.Rozetler = append(o.Rozetler, arayuz.Rozet{Metin: dil.T("Köşe"), Renk: "vurgu"})
		}
		if tp := h.TepkiToplami(); tp > 0 {
			o.Sag = fmt.Sprintf("♥ %d", tp)
		}
		ogeler = append(ogeler, o)
	}
	secili := ""
	if h, ok := m.aktifHaber(); ok {
		secili = h.ID
	}
	bosMetin := dil.T("Bu sayıda henüz haber yok.")
	if m.baskiYukleniyr && !m.baskiYuklendi {
		bosMetin = dil.T("Gazete yükleniyor…")
	}

	var solOgeler []arayuz.Oge
	if m.baski.YenidenBaski {
		solOgeler = append(solOgeler, arayuz.Kart(
			arayuz.Zengin(
				arayuz.Parca{Metin: dil.T("Yeniden baskı"), Stil: "uyari"},
				arayuz.Parca{Metin: " · " + dil.Tarih(gunZamani(m.baski.YazimGunu+1)), Stil: "soluk"},
			),
		))
	}
	solOgeler = append(solOgeler,
		arayuz.Liste("haberler", ogeler, arayuz.IleSecili(secili), arayuz.Aranabilir, arayuz.IleBos(bosMetin)),
	)

	var sagOgeler []arayuz.Oge
	sagOgeler = append(sagOgeler, sekmeler)
	if m.hata != nil {
		sagOgeler = append(sagOgeler, arayuz.Kart(arayuz.Metin(m.hataMetni(), arayuz.IleStil("hata"))))
	}
	if m.baski.Duyuru != "" {
		sagOgeler = append(sagOgeler, arayuz.Kart(
			arayuz.Zengin(
				arayuz.Parca{Metin: dil.T("Yazı İşlerinden"), Stil: "vurgu"},
				arayuz.Parca{Metin: "  " + m.baski.Duyuru},
			),
		))
	}

	if h, ok := m.aktifHaber(); ok {
		sagOgeler = append(sagOgeler, m.haberDetayi(h)...)
	} else if m.baskiYukleniyr && !m.baskiYuklendi {
		sagOgeler = append(sagOgeler, arayuz.Ilerleme(-1))
	} else {
		sagOgeler = append(sagOgeler, arayuz.Bos("belge", dil.T("Bir haber seç"),
			dil.T("Okurların kaleminden günlük yazılar burada görünür; her gece 00:00'da yeni sayı çıkar.")))
	}

	return arayuz.Bolunmus(arayuz.Yigin(solOgeler...), arayuz.Yigin(sagOgeler...))
}

func (m model) haberDetayi(h Haber) []arayuz.Oge {
	yayin := m.baski.YayinGunu
	if yayin == 0 {
		yayin = m.yazimGunu + 1
	}
	haberURL := haberWebAdresi(yayin, h.ID)
	yazURL := gazetezWebTaban + "/#/yaz"

	rozetler := []arayuz.Rozet{{Metin: BolumAdi(h.Bolum)}}
	if h.KoseYazari {
		rozetler = append(rozetler, arayuz.Rozet{Metin: dil.T("Köşe Yazarı"), Renk: "vurgu"})
	}
	if h.Gorselli {
		rozetler = append(rozetler, arayuz.Rozet{Metin: dil.T("Fotoğraflı"), Renk: "iyi"})
	}

	araclar := []arayuz.Oge{
		{Tur: arayuz.TurBaglanti, Metin: dil.T("Gazetez'de aç"), URL: haberURL},
		arayuz.Dugme("linkKopyala", dil.T("Bağlantıyı kopyala"), arayuz.Hayalet, arayuz.IleIkon("kopyala"), arayuz.IleKopyala(haberURL)),
		{Tur: arayuz.TurBaglanti, Metin: dil.T("Yazı Masası"), URL: yazURL},
	}

	var out []arayuz.Oge
	if m.andSurumu >= 2 {
		ayarlar := []arayuz.Ayar{
			arayuz.IleBaslik(h.Baslik),
			arayuz.IleRozetler(rozetler...),
			arayuz.IleAraclar(araclar...),
		}
		if !h.Olusturma.IsZero() {
			ayarlar = append(ayarlar, arayuz.IleZaman(h.Olusturma.UTC().Format(time.RFC3339)))
		}
		out = append(out, arayuz.Gonderi(h.ID, "@"+h.Yazar, []arayuz.Oge{arayuz.Metin(h.Govde)}, ayarlar...))
	} else {
		ust := []arayuz.Parca{
			{Metin: "@" + h.Yazar, Stil: "kalin"},
			{Metin: " · " + BolumAdi(h.Bolum), Stil: "vurgu"},
		}
		if !h.Olusturma.IsZero() {
			ust = append(ust, arayuz.Parca{Metin: " · " + h.Olusturma.Local().Format("15:04"), Stil: "soluk"})
		}
		out = append(out, arayuz.Kart(
			arayuz.Baslik(2, h.Baslik),
			arayuz.Zengin(ust...),
			arayuz.Metin(h.Govde),
			arayuz.SatirOge(araclar...),
		))
	}

	if ozet := h.TepkiOzeti(); ozet != "" || h.KupurSayisi > 0 {
		var parcalar []arayuz.Parca
		if ozet != "" {
			parcalar = append(parcalar, arayuz.Parca{Metin: ozet})
		}
		if h.KupurSayisi > 0 {
			if len(parcalar) > 0 {
				parcalar = append(parcalar, arayuz.Parca{Metin: "  ·  ", Stil: "soluk"})
			}
			parcalar = append(parcalar, arayuz.Parca{Metin: dil.F("%d kupür", h.KupurSayisi), Stil: "soluk"})
		}
		out = append(out, arayuz.Kart(arayuz.Zengin(parcalar...)))
	}

	// Bu habere yazılmış okur mektupları varsa hemen altında göster.
	if mektuplar := m.haberMektuplari(h.ID); len(mektuplar) > 0 {
		var mc []arayuz.Oge
		for _, mk := range mektuplar {
			mc = append(mc, m.mektupOgesi(mk))
		}
		out = append(out, arayuz.Bolum(dil.F("Okur Mektupları (%d)", len(mektuplar)), mc...))
	}
	return out
}

func (m model) mektupOgesi(mk Mektup) arayuz.Oge {
	if m.andSurumu >= 2 {
		ayarlar := []arayuz.Ayar{arayuz.YanitGonderisi}
		if !mk.Olusturma.IsZero() {
			ayarlar = append(ayarlar, arayuz.IleZaman(mk.Olusturma.UTC().Format(time.RFC3339)))
		}
		if mk.HaberBaslik != "" {
			ayarlar = append(ayarlar, arayuz.IleRozetler(arayuz.Rozet{Metin: mk.HaberBaslik}))
		}
		return arayuz.Gonderi(mk.ID, "@"+mk.Yazar, []arayuz.Oge{arayuz.Metin(mk.Metin)}, ayarlar...)
	}
	var c []arayuz.Oge
	ust := []arayuz.Parca{{Metin: "@" + mk.Yazar, Stil: "kalin"}}
	if mk.HaberBaslik != "" {
		ust = append(ust, arayuz.Parca{Metin: " → " + mk.HaberBaslik, Stil: "soluk"})
	}
	c = append(c, arayuz.Zengin(ust...), arayuz.Metin(mk.Metin))
	return arayuz.Kart(c...)
}

func (m model) mektuplarGovdesi() arayuz.Oge {
	if len(m.baski.Mektuplar) == 0 {
		return arayuz.Bos("sohbet", dil.T("Bu sayıda okur mektubu yok"),
			dil.T("Okurların haberlere yazdığı mektuplar bir sonraki 00:00 baskısında burada yayımlanır."))
	}
	var ogeler []arayuz.Oge
	for _, mk := range m.baski.Mektuplar {
		ogeler = append(ogeler, m.mektupOgesi(mk))
	}
	return arayuz.Bolum(dil.F("Okur Mektupları (%d)", len(m.baski.Mektuplar)), ogeler...)
}

func (m model) arsivGovdesi() arayuz.Oge {
	sirala := arayuz.Secim("arsivSirala", "", m.arsivSirala, []arayuz.Secenek{
		{Deger: siralaTarih, Etiket: dil.T("En yeni")},
		{Deger: siralaBegeni, Etiket: dil.T("En beğenilen")},
	}, arayuz.Aninda)

	liste := m.siraliArsiv()
	if len(liste) == 0 {
		if m.arsivYukleniyr && !m.arsivYuklendi {
			return arayuz.Ilerleme(-1)
		}
		return arayuz.Bos("kure", dil.T("Arşiv boş"), dil.T("Geçmiş baskılar burada listelenir."))
	}

	satirlar := make([]arayuz.TabloSatiri, 0, len(liste))
	for _, b := range liste {
		id := strconv.Itoa(b.YazimGunu)
		satirlar = append(satirlar, arayuz.TabloSatiri{
			ID: id,
			Hucreler: [][]arayuz.Parca{
				{{Metin: dil.F("Sayı %d", b.SayiNo), Stil: "kalin"}},
				{{Metin: dil.Tarih(gunZamani(b.YayinGunu))}},
				{{Metin: strconv.Itoa(b.HaberSayisi), Stil: "kod"}},
				{{Metin: fmt.Sprintf("♥ %d", b.Begeni), Stil: "vurgu"}},
			},
			Dugmeler: []arayuz.Oge{
				arayuz.Dugme("arsivAc", dil.T("Oku"), arayuz.Birincil),
			},
		})
	}

	tablo := arayuz.Tablo("arsivTablo",
		[]arayuz.Sutun{
			{Baslik: dil.T("Sayı")},
			{Baslik: dil.T("Tarih")},
			{Baslik: dil.T("Haber"), Hizala: "son"},
			{Baslik: dil.T("Beğeni"), Hizala: "son"},
		},
		satirlar,
		arayuz.IleSecili(strconv.Itoa(m.yazimGunu)),
	)

	webSatir := arayuz.SatirOge(
		arayuz.Metin(dil.T("Kendi yazını göndermek, kupür kesmek ya da bulmaca çözmek için:"), arayuz.Soluk),
		arayuz.Oge{Tur: arayuz.TurBaglanti, Metin: gazetezWebTaban, URL: gazetezWebTaban},
	)

	return arayuz.Yigin(
		arayuz.Bolum(dil.F("Geçmiş Baskılar (%d)", len(liste)),
			arayuz.SatirOge(sirala, webSatir),
			tablo,
		),
	)
}
