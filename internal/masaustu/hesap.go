package masaustu

// hesap.go — Ayarlar › Hesap: görünen ad ve kimlik, bağlı cihazlar, şifre
// değiştirme; yanlış şifre denemelerinde bekletme (bkz. internal/hesap) ve
// adsız geri yüklenen kimliğin adının ağdan öğrenilmesi.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/tui"
)

// bekleYaz, bekletme süresini (saniye, yukarı yuvarlanmış) taşıyan bir hata
// yanıtıdır; arayüz geri sayım gösterir.
func bekleYaz(w http.ResponseWriter, kod int, mesaj string, kalan time.Duration) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(kod)
	_ = json.NewEncoder(w).Encode(map[string]any{"hata": mesaj, "bekle": int((kalan + time.Second - 1) / time.Second)})
}

// bekletmede, şifre şimdilik denenemiyorsa 429 yazar ve true döner.
func (u *Uygulama) bekletmede(w http.ResponseWriter) bool {
	var bh *hesap.BekleHatasi
	if err := u.bekletme.Denetle(); errors.As(err, &bh) {
		bekleYaz(w, http.StatusTooManyRequests, err.Error(), bh.Kalan)
		return true
	}
	return false
}

// yanlisSifre, yanlış bir denemeyi sayar ve 401 yazar; bundan sonra
// beklenecekse süresi de yanıttadır.
func (u *Uygulama) yanlisSifre(w http.ResponseWriter, mesaj string) {
	if k := u.bekletme.Hata(); k > 0 {
		bekleYaz(w, http.StatusUnauthorized, mesaj+" — "+(&hesap.BekleHatasi{Kalan: k}).Error(), k)
		return
	}
	hataYaz(w, http.StatusUnauthorized, mesaj)
}

func rastgeleKimlik() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (u *Uygulama) hesapGetir(w http.ResponseWriter, _ *http.Request, d *cekirdek) {
	cihazlar := []map[string]string{}
	for _, c := range hesap.CihazlarOku(u.dir) {
		cihazlar = append(cihazlar, map[string]string{"id": c.ID, "ad": c.Ad, "yon": c.Yon, "tarih": dil.Tarih(c.Zaman)})
	}
	ad, kimlik := "", ""
	if d.Kimlik != nil {
		ad, kimlik = d.Kimlik.Name(), tui.KisaKimlik(d.Kimlik)
	}
	jsonYaz(w, map[string]any{"ad": ad, "kimlik": kimlik, "cihaz": hesap.CihazAdi(), "cihazlar": cihazlar})
}

func (u *Uygulama) hesapSifre(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Eski   string `json:"eski"`
		Yeni   string `json:"yeni"`
		Tekrar string `json:"tekrar"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if u.bekletmede(w) {
		return
	}
	ad := ""
	if d.Kimlik != nil {
		ad = d.Kimlik.Name()
	}
	if err := hesap.YeniSifreDenetle(istek.Yeni, istek.Tekrar, ad); err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	if istek.Yeni == istek.Eski {
		hataYaz(w, http.StatusBadRequest, dil.T("yeni şifre mevcut şifreyle aynı"))
		return
	}
	if _, err := hesap.SifreDegistir(u.giris.dosya, istek.Eski, istek.Yeni, ad); err != nil {
		if errors.Is(err, stdcrypto.ErrWrongPassphrase) {
			u.yanlisSifre(w, dil.T("mevcut şifre yanlış"))
			return
		}
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	u.bekletme.Sifirla()
	jsonYaz(w, map[string]bool{"tamam": true})
}

func (u *Uygulama) hesapCihazSil(w http.ResponseWriter, r *http.Request, _ *cekirdek) {
	var istek struct {
		ID string `json:"id"`
	}
	if jsonOku(r, &istek) != nil || istek.ID == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if err := hesap.CihazSil(u.dir, istek.ID); err != nil {
		hataYaz(w, http.StatusNotFound, dil.T("Bu cihaz listede yok."))
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

// adOgrenmeAraligi, adsız kimliğin adı için forumun yeniden tarandığı aralıktır.
var adOgrenmeAraligi = 15 * time.Second

// adOgren: kurtarma koduyla adsız geri yüklenen kimlik çalışırken, forum
// eşlendikçe kendi konu ve yanıtlarımızdaki ad aranır; bulununca bellekteki
// kimliğe (yeni konular o adla imzalanır) ve özete yazılır, arayüze
// bildirilir. Dosyaya bir sonraki kilit açmada yazılır (bkz. girisAc).
func (u *Uygulama) adOgren(ctx context.Context, d *cekirdek) {
	if d == nil || d.Kimlik == nil || d.Forum == nil || d.Kimlik.Name() != "" {
		return
	}
	ctx, iptal := context.WithCancel(ctx)
	defer iptal()
	go func() {
		select {
		case <-u.bitti:
			iptal()
		case <-ctx.Done():
		}
	}()
	ad := hesap.AdOgren(ctx, d.Kimlik, func() []hesap.AdAdayi { return hesap.ForumAdlari(d.Forum, d.anahtar) }, adOgrenmeAraligi)
	if ad == "" {
		return
	}
	tui.KimlikOzetiYaz(u.dir, d.Kimlik)
	u.yayin.gonder("ad", ad)
}
