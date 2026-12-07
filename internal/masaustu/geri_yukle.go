package masaustu

// geri_yukle.go — kimliğin kurtarma koduyla geri yüklenmesi (şifre
// unutulduğunda ya da yeni bir cihazda). Terminal arayüzündeki akışın
// (tui/geri_yukle.go) aynısı.
//
// Kurtarma kodu yalnızca kimliğin anahtarını üretir; görünen ad ve diğer
// cihazdaki şifre oradaki kimlik dosyasındadır. Kod kabul edilince aynı
// ağda bu kimliğin açık olduğu cihaz (ör. bilgisayar) arka planda aranır
// (and-kimlik-v1, bkz. esle/kimlik.go): bulunursa ad oradan gelir ve "aynı
// şifre" seçildiğinde yazılan şifre oradan gelen kimlik dosyasıyla
// denetlenir. Bulunamazsa ad bu cihazda son açılan kimliğin özetinden ya da
// AND açılınca ağdaki kendi konu ve yanıtlarından öğrenilir (bkz. adOgren).

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/tui"
)

// kimlikAramaSuresi, kod kabul edildikten sonra diğer cihazın en çok ne
// kadar arandığıdır (keşif ve aktarım birlikte).
const kimlikAramaSuresi = 8 * time.Second

// kimlikAl, kurtarma kodundan üretilen kimliğin açık olduğu aynı ağdaki
// cihazı arar ve ondan paketi alır; ek, sistemin bildirdiği ek yayın
// adresleridir (Android). Testlerde değiştirilir.
var kimlikAl = func(ctx context.Context, anahtar ed25519.PrivateKey, ek []string) (esle.Paket, error) {
	return esle.KimlikAl(ctx, anahtar, esle.KimlikArama{Ek: ek})
}

// geriYuklemeyeGec, giriş ya da kayıt ekranından kurtarma kodu aşamasına
// geçer; Geri ile geldiği ekrana (formdan koda) döner.
func (u *Uygulama) geriYuklemeyeGec(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Geri bool `json:"geri"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	g := u.giris
	g.mu.Lock()
	defer g.mu.Unlock()
	switch {
	case istek.Geri && g.asama == asamaGeriForm:
		g.uzakSifirla()
		g.kimlik, g.uyarildi = nil, false
		g.asama = asamaGeriKod
	case istek.Geri && g.asama == asamaGeriKod:
		g.asama = g.onceki
	case !istek.Geri && (g.asama == asamaGiris || g.asama == asamaKayit):
		g.onceki, g.asama = g.asama, asamaGeriKod
	}
	jsonYaz(w, map[string]string{"asama": g.asama})
}

func (u *Uygulama) geriYuklemeKodu(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Kod string `json:"kod"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	g := u.giris
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.asama != asamaGeriKod {
		hataYaz(w, http.StatusConflict, "")
		return
	}
	id, err := stdcrypto.RestoreFromRecovery(istek.Kod)
	if err != nil {
		hataYaz(w, http.StatusBadRequest, dil.T("kurtarma kodu geçersiz: 32 haneli kodun tamamını ya da 12 kelimeyi eksiksiz yaz"))
		return
	}
	durum, ad := tui.KimlikKarsilastir(u.dir, id)
	g.kimlik, g.eslesme, g.uyarildi = id, durum, false
	g.asama = asamaGeriForm
	u.geriUzakAra(g)
	jsonYaz(w, g.geriBilgisi(durum, ad))
}

// geriUzakAra, g.kimlik'in açık olduğu aynı ağdaki cihazı arka planda arar;
// g.mu tutulurken çağrılır. Sonuç gelince arayüze formun yeni bilgisiyle
// "geri" olayı gider (istemci yeniden sormaz; böylece farklı kimlik uyarısı
// bayrağı sıfırlanmaz).
func (u *Uygulama) geriUzakAra(g *giris) {
	g.uzakSifirla()
	id := g.kimlik
	ctx, iptal := context.WithTimeout(context.Background(), kimlikAramaSuresi)
	bitti := make(chan struct{})
	g.uzakDurum, g.uzakBitti, g.uzakIptal = "araniyor", bitti, iptal
	ek := u.yayinAdresleri()
	al := kimlikAl // kanca burada okunur (testler değiştirir; yarış olmasın)
	go func() {
		defer close(bitti)
		defer iptal()
		p, err := al(ctx, id.PrivateKey(), ek)
		durum, ad := tui.KimlikKarsilastir(u.dir, id)
		g.mu.Lock()
		if g.kimlik != id || g.uzakBitti != bitti {
			g.mu.Unlock()
			return
		}
		if err == nil {
			g.uzak, g.uzakDurum = &p, "bulundu"
		} else {
			g.uzakDurum = "yok"
		}
		bilgi := g.geriBilgisi(durum, ad)
		g.mu.Unlock()
		u.yayin.gonder("geri", bilgi)
	}()
}

// uzakSifirla, süren aramayı durdurur ve gelen hesabı unutur; g.mu
// tutulurken çağrılır.
func (g *giris) uzakSifirla() {
	if g.uzakIptal != nil {
		g.uzakIptal()
	}
	g.uzak, g.uzakDurum, g.uzakBitti, g.uzakIptal = nil, "", nil, nil
}

// uzakAd, diğer cihazdan gelen görünen addır (geçersizse boş).
func (g *giris) uzakAd() string {
	if g.uzak == nil {
		return ""
	}
	if ad := temiz(g.uzak.Ad); ad != "" && adDenetle(ad) == "" {
		return ad
	}
	return ""
}

// geriBilgisi, geri yükleme formunun gösterdiği bilgidir; g.mu tutulurken
// çağrılır. bilgisayar: "" | araniyor | bulundu | yok.
func (g *giris) geriBilgisi(durum, ad string) map[string]string {
	o := geriBilgiHaritasi(g.asama, durum, g.kimlik, ad)
	o["bilgisayar"] = g.uzakDurum
	if g.uzak != nil {
		if a := g.uzakAd(); a != "" {
			o["ad"] = a
		}
		o["gonderen"] = g.uzak.Gonderen
	}
	return o
}

func geriBilgiHaritasi(asama, durum string, id *stdcrypto.Identity, ad string) map[string]string {
	o := map[string]string{"asama": asama, "eslesme": durum, "kimlik": tui.KisaKimlik(id), "ad": ad}
	switch durum {
	case "ayni":
		o["eslesmeMetni"] = dil.T("bu cihazda son açılan kimlikle aynı")
	case "farkli":
		o["eslesmeMetni"] = dil.T("bu cihazda son açılan kimlikten farklı")
	default:
		o["eslesmeMetni"] = dil.T("eski Peer ID'nle aynı mı, kontrol et")
	}
	return o
}

// geriYuklemeBilgisi, geri-form aşamasında sayfa yenilendiğinde, dil
// değiştirildiğinde ya da diğer cihaz araması bitince üretilen kimliğin
// önizlemesini geri verir ve uyarildi bayrağını sıfırlar (farklı kimlik
// uyarısı sessizce atlanmasın).
func (u *Uygulama) geriYuklemeBilgisi(w http.ResponseWriter, _ *http.Request) {
	g := u.giris
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.asama != asamaGeriForm || g.kimlik == nil {
		hataYaz(w, http.StatusConflict, "")
		return
	}
	durum, ad := tui.KimlikKarsilastir(u.dir, g.kimlik)
	g.eslesme, g.uyarildi = durum, false
	jsonYaz(w, g.geriBilgisi(durum, ad))
}

// geriYuklemeAra, diğer cihazı yeniden arar (ilk arama bulamadıysa).
func (u *Uygulama) geriYuklemeAra(w http.ResponseWriter, _ *http.Request) {
	g := u.giris
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.asama != asamaGeriForm || g.kimlik == nil {
		hataYaz(w, http.StatusConflict, "")
		return
	}
	if g.uzakDurum != "araniyor" {
		u.geriUzakAra(g)
	}
	durum, ad := tui.KimlikKarsilastir(u.dir, g.kimlik)
	jsonYaz(w, g.geriBilgisi(durum, ad))
}

// geriYukle, geri üretilen kimliği kaydeder. Bu cihazda bir kimlik dosyası
// varsa silinmez, önce kenara alınır; kayıt başarısız olursa yerine geri
// konur.
//
// Görünen ad sorulmaz: diğer cihaz bulunduysa oradan, kimlik bu cihazda
// daha önce açıldıysa özetten gelir; ikisi de yoksa boş kalır ve çekirdek
// çalışınca ağdaki kendi konu ve yanıtlarından öğrenilir (bkz. adOgren).
//
// Ayni seçiliyse kullanıcı diğer cihazında kullandığı şifreyi yazar. Diğer
// cihaz bulunduysa şifre oradan gelen kimlik dosyasıyla denetlenir (tekrar
// sorulmaz). Bulunamadıysa denetlenemez; o şifre güç kuralı gelmeden
// belirlenmiş olabileceğinden yalnızca en az 8 karakter ve tekrarı aranır
// (bkz. hesap.VarOlanSifreDenetle). Diğer cihaz hâlâ aranıyorsa önce sonuç
// beklenir.
func (u *Uygulama) geriYukle(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Ayni   bool   `json:"ayni"`
		Sifre  string `json:"sifre"`
		Tekrar string `json:"tekrar"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	g := u.giris
	g.mu.Lock()
	bitti := g.uzakBitti
	g.mu.Unlock()
	if bitti != nil {
		select {
		case <-bitti:
		case <-r.Context().Done():
			return
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.asama != asamaGeriForm || g.kimlik == nil {
		hataYaz(w, http.StatusConflict, "")
		return
	}
	ad := ""
	if durum, ozetAdi := tui.KimlikKarsilastir(u.dir, g.kimlik); durum == "ayni" {
		ad = ozetAdi
	}
	if a := g.uzakAd(); a != "" {
		ad = a
	}
	uzak := g.uzak
	id := g.kimlik
	switch {
	case istek.Ayni && uzak != nil:
		if istek.Sifre == "" {
			hataYaz(w, http.StatusBadRequest, hesap.SifreBos.Error())
			return
		}
		if u.bekletmede(w) {
			return
		}
		acilan, err := stdcrypto.DecryptIdentity(uzak.Kimlik, istek.Sifre)
		if err != nil && errors.Is(err, stdcrypto.ErrWrongPassphrase) {
			u.yanlisSifre(w, dil.T("şifre yanlış: diğer cihazda AND'ı açarken kullandığın şifreyi yaz"))
			return
		}
		if err != nil || !bytes.Equal(acilan.PublicKey(), id.PublicKey()) {
			hataYaz(w, http.StatusBadRequest, dil.T("Gelen hesap okunamadı."))
			return
		}
		id = acilan
	case istek.Ayni:
		if err := hesap.VarOlanSifreDenetle(istek.Sifre, istek.Tekrar); err != nil {
			hataYaz(w, http.StatusBadRequest, err.Error())
			return
		}
	default:
		if err := hesap.YeniSifreDenetle(istek.Sifre, istek.Tekrar, ad); err != nil {
			hataYaz(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if g.eslesme == "farkli" && !g.uyarildi {
		g.uyarildi = true
		jsonYaz(w, map[string]any{"onayGerekli": true,
			"uyari": dil.T("Bu kod, bu cihazda son açılan kimlikten farklı bir kimlik üretiyor. Kodu düzeltmek için geri dön; yine de devam etmek için yeniden Geri yükle'ye bas.")})
		return
	}
	if ad != "" && id.Name() == "" {
		id.SetName(ad)
	}
	eski := ""
	if kimlikVar(g.dosya) {
		k, err := dosya.KenaraAl(g.dosya, "eski")
		if err != nil {
			hataYaz(w, http.StatusInternalServerError, fmt.Errorf(dil.T("eski kimlik dosyası kenara alınamadı: %w"), err).Error())
			return
		}
		eski = k
	}
	if err := id.SaveEncrypted(g.dosya, istek.Sifre); err != nil {
		if eski != "" {
			_ = os.Rename(eski, g.dosya)
		}
		hataYaz(w, http.StatusInternalServerError, fmt.Errorf(dil.T("kimlik kaydedilemedi: %w"), err).Error())
		return
	}
	if uzak != nil {
		if istek.Ayni {
			u.bekletme.Sifirla()
		}
		_ = hesap.CihazEkle(u.dir, hesap.Cihaz{ID: rastgeleKimlik(), Ad: uzak.Gonderen, Zaman: time.Now(), Yon: hesap.YonBuraya})
	}
	g.uzakSifirla()
	g.kimlik = id
	g.teslim()
	jsonYaz(w, map[string]string{"asama": g.asama})
}

// adDenetle, bir görünen adı denetler; sorun yoksa boş döner.
func adDenetle(ad string) string {
	switch {
	case ad == "":
		return dil.T("görünen ad boş olamaz")
	case len([]rune(ad)) > 32:
		return dil.T("görünen ad en çok 32 karakter olabilir")
	}
	return ""
}
