package masaustu

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/lucian95511/and/internal/bildirim"
)

func TestBildirimAPI(t *testing.T) {
	merkez := bildirim.Yeni(t.TempDir())
	d := yeniDeneme(t)
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{Bildirim: merkez}))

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

	// Okundu işaretle
	r = d.gonder("/api/bildirim/okundu", map[string]any{"id": b.ID})
	if r.Code != http.StatusOK || merkez.OkunmamisSayisi() != 0 {
		t.Fatalf("okundu işaretlenmedi: %d okunmamis=%d", r.Code, merkez.OkunmamisSayisi())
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
	if r.Code != http.StatusOK || len(merkez.Listele(bildirim.Filtre{})) != 0 {
		t.Fatalf("bildirim silinmedi: %d", r.Code)
	}
}
