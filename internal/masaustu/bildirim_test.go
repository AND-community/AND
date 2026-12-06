package masaustu

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

func TestBildirimAPI(t *testing.T) {
	merkez := bildirim.Yeni(t.TempDir())
	d := yeniDeneme(t)
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{
		Bildirim: merkez,
		Eklentiler: []pluginmgr.Plugin{
			{
				Manifest: pluginapi.Manifest{
					Name:        "hava",
					Label:       "Hava Durumu",
					Category:    pluginapi.KategoriIletisim,
					Permissions: []string{pluginapi.IzinBildirim},
				},
				Enabled: true,
			},
			{
				Manifest: pluginapi.Manifest{
					Name:        "kapali",
					Label:       "Kapalı Eklenti",
					Category:    pluginapi.KategoriIletisim,
					Permissions: []string{pluginapi.IzinBildirim},
				},
				Enabled: false,
			},
			{
				Manifest: pluginapi.Manifest{
					Name:        "forum",
					Label:       "Forum",
					Category:    pluginapi.KategoriIletisim,
					Permissions: []string{pluginapi.IzinForum},
				},
				Enabled: true,
			},
			{
				Manifest: pluginapi.Manifest{
					Name:        "site",
					Label:       "Kişisel site",
					Category:    pluginapi.KategoriIcerik,
					Permissions: []string{pluginapi.IzinSite},
				},
				Enabled: true,
			},
		},
	}))

	b, _, err := merkez.Ekle(bildirim.Girdi{
		Kaynak:       "hava",
		KaynakEtiket: "Hava Durumu",
		Baslik:       "Yağmur başlıyor",
		Metin:        "15 dakika içinde yağış bekleniyor.",
		Tur:          bildirim.TurUyari,
		Hedef:        "sehir:ankara",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Kurulu olmayan ve devre dışı eklenti bildirimleri listede ve kaynaklarda görünmemeli.
	if _, _, err := merkez.Ekle(bildirim.Girdi{
		Kaynak: "kaldirilmis",
		Baslik: "Görünmemeli",
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := merkez.Ekle(bildirim.Girdi{
		Kaynak: "kapali",
		Baslik: "Kapalı görünmemeli",
	}); err != nil {
		t.Fatal(err)
	}

	// Listele
	r := d.al("/api/bildirimler")
	if r.Code != http.StatusOK {
		t.Fatalf("GET /api/bildirimler: %d %s", r.Code, r.Body.String())
	}
	var yanit struct {
		Bildirimler []bildirim.Bildirim `json:"bildirimler"`
		Okunmamis   int                 `json:"okunmamis"`
		Ayarlar     bildirim.Ayarlar    `json:"ayarlar"`
		Kaynaklar   []bildirimKaynagi   `json:"kaynaklar"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &yanit); err != nil {
		t.Fatal(err)
	}
	if len(yanit.Bildirimler) != 1 || yanit.Okunmamis != 1 || yanit.Bildirimler[0].ID != b.ID {
		t.Fatalf("beklenmeyen liste: %+v", yanit)
	}
	if len(yanit.Kaynaklar) != 3 {
		t.Fatalf("yalnızca AND, yerleşik Forum ve kurulu/etkin bildirim destekleyen eklentiler kaynak olmalı, gelen: %+v", yanit.Kaynaklar)
	}

	// Okundu işaretle
	r = d.gonder("/api/bildirim/okundu", map[string]any{"id": b.ID})
	if r.Code != http.StatusOK {
		t.Fatalf("okundu işaretlenmedi: %d", r.Code)
	}
	var okunduYanit struct {
		Okunmamis int `json:"okunmamis"`
	}
	_ = json.Unmarshal(r.Body.Bytes(), &okunduYanit)
	if okunduYanit.Okunmamis != 0 {
		t.Fatalf("geçerli kaynaklar için okunmamis=0 olmalı, gelen=%d", okunduYanit.Okunmamis)
	}

	// Ayarlar (rahatsız etme + kaynak sessize alma)
	r = d.gonder("/api/bildirim/ayarlar", map[string]any{
		"rahatsizEtme": true,
		"kaynak":       "hava",
		"sessiz":       true,
	})
	if r.Code != http.StatusOK {
		t.Fatalf("ayarlar: %d %s", r.Code, r.Body.String())
	}
	ay := merkez.Ayarlar()
	if !ay.RahatsizEtme || !ay.SessizKaynaklar["hava"] {
		t.Fatalf("ayarlar uygulanmadı: %+v", ay)
	}

	// Sil
	r = d.gonder("/api/bildirim/sil", map[string]any{"id": b.ID})
	if r.Code != http.StatusOK || len(merkez.Listele(bildirim.Filtre{Kaynak: "hava"})) != 0 {
		t.Fatalf("bildirim silinmedi: %d", r.Code)
	}
}

func TestBildirimBaslangicVeDurumOzetiFiltresi(t *testing.T) {
	d := yeniDeneme(t)
	// Çekirdek kurulmadan önce eklenti kaynakları geçersiz, AND geçerli olmalı.
	if !d.u.BildirimKaynagiGecerli(bildirim.KaynakAND) || !d.u.BildirimKaynagiGecerli(bildirim.KaynakForum) {
		t.Fatal("AND ve yerleşik Forum kaynakları çekirdek hazır olmadan da geçerli olmalı")
	}
	if d.u.BildirimKaynagiGecerli("ozel_chat") {
		t.Fatal("çekirdek yokken eklenti kaynağı geçerli sayılmamalı")
	}

	merkez := bildirim.Yeni("")
	_, _, _ = merkez.Ekle(bildirim.Girdi{Kaynak: "ozel_chat", Baslik: "Kurulu olmayan"})
	_, _, _ = merkez.Ekle(bildirim.Girdi{Kaynak: bildirim.KaynakForum, Baslik: "Forum yanıtı"})
	_, _, _ = merkez.Ekle(bildirim.Girdi{Kaynak: bildirim.KaynakAND, Baslik: "Sistem"})
	cek := &cekirdek{Cekirdek: Cekirdek{Bildirim: merkez}}
	d.u.cek.Store(cek)
	if n := d.u.GecerliOkunmamisSayisi(); n != 2 {
		t.Fatalf("GecerliOkunmamisSayisi = %d, beklenen 2", n)
	}
	if got := d.u.durumOzeti(cek)["okunmamisBildirim"]; got != 2 {
		t.Fatalf("durumOzeti okunmamisBildirim = %v, beklenen 2", got)
	}
}
