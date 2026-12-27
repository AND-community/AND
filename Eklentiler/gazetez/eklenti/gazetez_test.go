package eklenti

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/arayuz/arayuztest"
	"github.com/lucian95511/and/dil"
)

func TestTakvimHesaplari(t *testing.T) {
	// 2026-12-03 20:55 UTC == 2026-12-03 23:55 İstanbul (UTC+3).
	an := time.Date(2026, 12, 3, 20, 55, 0, 0, time.UTC)
	bugun := gunNo(an)
	if got := gunISO(bugun); got != "2026-12-03" {
		t.Fatalf("gunISO(bugun) = %q, beklenen 2026-12-03", got)
	}
	// Bugün 3 Aralık → 28 Kasım Sayı 1 olduğuna göre Sayı 6.
	if got := sayiNo(bugun); got != 6 {
		t.Fatalf("sayiNo(2026-12-03) = %d, beklenen 6", got)
	}
	if got := sonrakiBaskiKalan(an); got != "00:05:00" {
		t.Fatalf("sonrakiBaskiKalan = %q, beklenen 00:05:00", got)
	}
	// 5 dakika sonra İstanbul'da 4 Aralık 00:00 olur.
	if got := gunISO(gunNo(an.Add(5 * time.Minute))); got != "2026-12-04" {
		t.Fatalf("gece yarısı sonrası gün = %q, beklenen 2026-12-04", got)
	}
}

type sahteTasima func(*http.Request) (*http.Response, error)

func (f sahteTasima) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFirestoreIstemci_BaskiVeArsiv(t *testing.T) {
	isleyici := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/documents/site/announcement":
			_, _ = w.Write([]byte(`{"name":".../site/announcement","fields":{"text":{"stringValue":"Duyuru metni"}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/documents/days/20789":
			_, _ = w.Write([]byte(`{"name":".../days/20789","fields":{"dayNum":{"integerValue":"20789"},"pending":{"integerValue":"2"},"likes":{"integerValue":"5"}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/documents/days/20790":
			_, _ = w.Write([]byte(`{"name":".../days/20790","fields":{"dayNum":{"integerValue":"20790"},"pending":{"integerValue":"10"}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/documents/editionReactions/20789":
			_, _ = w.Write([]byte(`{"name":".../editionReactions/20789","fields":{"h1":{"mapValue":{"fields":{"love":{"integerValue":"3"},"clap":{"integerValue":"1"}}}}}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/documents:runQuery":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			sq, _ := body["structuredQuery"].(map[string]any)
			from, _ := sq["from"].([]any)
			col := from[0].(map[string]any)["collectionId"].(string)
			switch col {
			case "news":
				_, _ = w.Write([]byte(`[{"document":{"name":"projects/gazetez/databases/default/documents/news/h1","fields":{"username":{"stringValue":"gazetez"},"dayNum":{"integerValue":"20789"},"title":{"stringValue":"İlk haber"},"body":{"stringValue":"Gövde metni burada."},"section":{"stringValue":"hikaye-siir"},"hasImage":{"booleanValue":true},"cornerSince":{"integerValue":"20780"},"createdAt":{"timestampValue":"2026-12-02T18:14:17Z"}}}}]`))
			case "comments":
				_, _ = w.Write([]byte(`[{"document":{"name":"projects/gazetez/databases/default/documents/comments/m1","fields":{"username":{"stringValue":"okur"},"dayNum":{"integerValue":"20789"},"articleId":{"stringValue":"h1"},"articleTitle":{"stringValue":"İlk haber"},"text":{"stringValue":"Harika yazı olmuş!"}}}}]`))
			case "days":
				_, _ = w.Write([]byte(`[{"document":{"name":".../days/20790","fields":{"dayNum":{"integerValue":"20790"},"pending":{"integerValue":"10"}}}},{"document":{"name":".../days/20789","fields":{"dayNum":{"integerValue":"20789"},"pending":{"integerValue":"2"},"likes":{"integerValue":"5"}}}}]`))
			}
		default:
			http.NotFound(w, r)
		}
	})

	c := yeniFirestoreIstemci("https://ornek.local/documents")
	c.http = &http.Client{Transport: sahteTasima(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		isleyici.ServeHTTP(w, r)
		return w.Result(), nil
	})}
	b, err := c.BaskiGetir(context.Background(), 20789, 20790)
	if err != nil {
		t.Fatal(err)
	}
	if b.Duyuru != "Duyuru metni" || b.Begeni != 5 || b.BekleyenYarin != 10 {
		t.Fatalf("baskı üst bilgileri yanlış: %+v", b)
	}
	if len(b.Haberler) != 1 || b.Haberler[0].Baslik != "İlk haber" || !b.Haberler[0].KoseYazari || b.Haberler[0].TepkiToplami() != 4 {
		t.Fatalf("haberler yanlış: %+v", b.Haberler)
	}
	if len(b.Mektuplar) != 1 || b.Mektuplar[0].Yazar != "okur" {
		t.Fatalf("mektuplar yanlış: %+v", b.Mektuplar)
	}

	arsiv, err := c.ArsivGetir(context.Background(), 20790)
	if err != nil {
		t.Fatal(err)
	}
	// Bugünün yayımlanmamış günü (20790) arşivden ayıklanmalı.
	if len(arsiv) != 1 || arsiv[0].YazimGunu != 20789 || arsiv[0].Begeni != 5 {
		t.Fatalf("arşiv = %+v", arsiv)
	}
}

// AND'ın dili Gazetez açıkken değişince yan menü de ekrandaki hata da yeni
// dile geçer.
func TestArayuz_AcikkenDilDegisir(t *testing.T) {
	onceki := dil.Etkin()
	t.Cleanup(func() { dil.Ayarla(onceki) })
	dil.Ayarla("tr")
	m := yeniModelZamanla(denemeKaynagi{}, func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC) })
	s := arayuztest.Yeni(m)
	s.Yurut(s.Gonder(arayuz.Merhaba{Surum: arayuz.Surum, Dil: "tr"}), 2)
	s.Gonder(baskiGeldiMsg{yazimGunu: m.yazimGunu, err: errors.New("timeout")})
	hata := func() string { return strings.Join(arayuztest.Metinler(s.Ekran()), "\n") }
	if !strings.Contains(hata(), "Gazetez'e ulaşılamadı: timeout") {
		t.Fatalf("hata görünmüyor: %q", hata())
	}

	s.Yurut(s.DilDegistir("en"), 2)
	if menu := s.Menu(); len(menu) != 3 || menu[0].Etiket != dil.T("Bugünün Gazetesi") || menu[0].Etiket == "Bugünün Gazetesi" {
		t.Errorf("menü yeni dile geçmedi: %+v", menu)
	}
	if strings.Contains(hata(), "ulaşılamadı") || !strings.Contains(hata(), "timeout") {
		t.Errorf("hata yeni dile geçmedi: %q", hata())
	}
}

func TestArayuzVeTerminal(t *testing.T) {
	sabit := func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC) }
	m := yeniModelZamanla(denemeKaynagi{}, sabit)

	// Sürüm 2 masaüstü arayüzü (Gonderi + Menu).
	s := arayuztest.Yeni(m)
	s.Yurut(s.Gonder(arayuz.Merhaba{Surum: 2, Dil: "tr"}), 2)
	s.Yurut(m.Init(), 4)
	arayuztest.Denetle(t, s.Ekran())
	if len(s.Menu()) != 3 {
		t.Fatalf("menü öğesi = %d, beklenen 3", len(s.Menu()))
	}

	// Bölüm süzgeci ve haber seçimi.
	s.Olay(arayuz.Olay{Olay: arayuz.OlayDegisti, ID: "bolum", Deger: "hikaye-siir"})
	arayuztest.Denetle(t, s.Ekran())
	s.Olay(arayuz.Olay{Olay: arayuz.OlayDegisti, ID: "bolum", Deger: ""})

	// Okur Mektupları ve Arşiv sekmeleri.
	s.SekmeSec("sekmeler", sekmeMektuplar)
	arayuztest.Denetle(t, s.Ekran())

	s.SekmeSec("sekmeler", sekmeArsiv)
	arayuztest.Denetle(t, s.Ekran())
	s.Olay(arayuz.Olay{Olay: arayuz.OlayDegisti, ID: "arsivSirala", Deger: siralaBegeni})
	arayuztest.Denetle(t, s.Ekran())

	// Önceki sayıya geçiş.
	s.Yurut(s.Tikla("onceki"), 4)
	arayuztest.Denetle(t, s.Ekran())

	// Sürüm 1 uyumluluğu (Gonderi yerine Kart).
	m1 := yeniModelZamanla(denemeKaynagi{}, sabit)
	m1.andSurumu = 1
	mm, cmd := m1.Update(m1.baskiYukleCmd(m1.yazimGunu)())
	_ = cmd
	m1 = mm.(model)
	arayuztest.Denetle(t, m1.Arayuz())

	// Terminal görünümü (liste + okuma modu).
	mm, _ = m1.Update(tea.WindowSizeMsg{Width: 100, Height: 32})
	m1 = mm.(model)
	if v := m1.View(); !strings.Contains(v, "Gazetez") {
		t.Fatalf("terminal görünümü beklenmedik: %q", v)
	}
	mm, _ = m1.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m1 = mm.(model)
	if !m1.okumaModu || !strings.Contains(m1.View(), "https://gazetez.web.app") {
		t.Fatal("okuma modu açılmadı")
	}
}
