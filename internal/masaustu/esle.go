package masaustu

// esle.go — "Bilgisayardan bağla": hesabı aynı ağdaki bir cihazdan almak
// (giriş ekranında, asamaEsle) ve vermek (Ayarlar › Hesap › Cihaz ekle).
// Protokol internal/esle'dedir: iki ekranda aynı 6 haneli kod görünür,
// hesabı veren cihazda onaylanır, şifreli kimlik dosyası yeni cihaza geçer.
// Yeni cihazda diğer cihazdaki şifre yazılır (dosya onunla açılır, ad
// dosyadan gelir); kullanıcı ister aynı şifreyi kullanır ister bu cihaz için
// yeni bir şifre belirler.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/tui"
)

// esleAyarla, testlerin oturumu yalnızca 127.0.0.1'de ve keşifsiz açması
// içindir.
var esleAyarla = func(*esle.SunucuAyar) {}

// esleAramaSuresi, aynı ağdaki oturumların ne kadar süre arandığıdır.
const esleAramaSuresi = 1500 * time.Millisecond

// ─── Hesabı veren cihaz: Ayarlar › Hesap › Cihaz ekle ──────────────────────

type esleSunucusu struct {
	mu       sync.Mutex
	s        *esle.Sunucu
	istek    *esle.Istek
	adresler []string
	cihaz    string
}

func (u *Uygulama) esleKapat() {
	u.esle.mu.Lock()
	s := u.esle.s
	u.esle.mu.Unlock()
	if s != nil {
		s.Kapat()
	}
}

func (u *Uygulama) cihazEkle(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Sifre string `json:"sifre"`
	}
	if jsonOku(r, &istek) != nil || istek.Sifre == "" {
		hataYaz(w, http.StatusBadRequest, dil.T("şifre boş olamaz"))
		return
	}
	if u.bekletmede(w) {
		return
	}
	if _, err := stdcrypto.LoadEncrypted(u.giris.dosya, istek.Sifre); err != nil {
		if errors.Is(err, stdcrypto.ErrWrongPassphrase) {
			u.yanlisSifre(w, dil.T("şifre yanlış, tekrar dene"))
			return
		}
		hataYaz(w, http.StatusInternalServerError, err.Error())
		return
	}
	u.bekletme.Sifirla()

	cihaz := hesap.CihazAdi()
	ayar := esle.SunucuAyar{CihazAdi: cihaz, Paket: func() (esle.Paket, error) {
		blob, err := os.ReadFile(u.giris.dosya)
		if err != nil {
			return esle.Paket{}, err
		}
		p := esle.Paket{Kimlik: blob, Gonderen: cihaz}
		if d.Kimlik != nil {
			p.Ad, p.KisaKimlik = d.Kimlik.Name(), tui.KisaKimlik(d.Kimlik)
		}
		return p, nil
	}}
	esleAyarla(&ayar)
	u.esleKapat() // açık bir oturum varsa yenisi onun yerini alır
	s, err := esle.Baslat(context.Background(), ayar)
	if err != nil {
		hataYaz(w, http.StatusInternalServerError, fmt.Errorf(dil.T("bağlama başlatılamadı: %w"), err).Error())
		return
	}
	u.esle.mu.Lock()
	u.esle.s, u.esle.istek, u.esle.adresler, u.esle.cihaz = s, nil, s.Adresler(), cihaz
	adresler := append([]string{}, u.esle.adresler...)
	u.esle.mu.Unlock()
	go u.esleOlaylari(s, d)
	jsonYaz(w, map[string]any{"acik": true, "port": s.Port(), "adresler": adresler, "cihaz": cihaz,
		"sure": int(esle.VarsayilanSure / time.Second)})
}

func istekJSON(i *esle.Istek) map[string]string {
	if i == nil {
		return nil
	}
	return map[string]string{"id": i.ID, "cihaz": i.CihazAdi, "kod": esle.KodGoster(i.Kod)}
}

// cihazEkleDurumu, açık oturumu ve bekleyen isteği verir (sayfa yenilenirse).
func (u *Uygulama) cihazEkleDurumu(w http.ResponseWriter, _ *http.Request, _ *cekirdek) {
	u.esle.mu.Lock()
	defer u.esle.mu.Unlock()
	if u.esle.s == nil {
		jsonYaz(w, map[string]any{"acik": false})
		return
	}
	o := map[string]any{"acik": true, "port": u.esle.s.Port(), "adresler": u.esle.adresler, "cihaz": u.esle.cihaz}
	if u.esle.istek != nil {
		o["istek"] = istekJSON(u.esle.istek)
	}
	jsonYaz(w, o)
}

func (u *Uygulama) cihazEkleKarar(w http.ResponseWriter, r *http.Request, _ *cekirdek) {
	var istek struct {
		ID   string `json:"id"`
		Onay bool   `json:"onay"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	u.esle.mu.Lock()
	s := u.esle.s
	if s != nil && u.esle.istek != nil && u.esle.istek.ID == istek.ID {
		u.esle.istek = nil
	}
	u.esle.mu.Unlock()
	if s == nil || s.Karar(istek.ID, istek.Onay) != nil {
		hataYaz(w, http.StatusConflict, dil.T("Bu istek artık açık değil."))
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

func (u *Uygulama) cihazEkleKapat(w http.ResponseWriter, _ *http.Request, _ *cekirdek) {
	u.esleKapat()
	jsonYaz(w, map[string]bool{"tamam": true})
}

// esleOlaylari, oturumun olaylarını arayüze iletir; bağlanan cihazı listeye
// ekler ve bildirim bırakır.
func (u *Uygulama) esleOlaylari(s *esle.Sunucu, d *cekirdek) {
	for o := range s.Olaylar() {
		u.esle.mu.Lock()
		guncel := u.esle.s == s
		if guncel {
			switch {
			case o.Istek != nil:
				u.esle.istek = o.Istek
			case o.Iptal != "" && u.esle.istek != nil && u.esle.istek.ID == o.Iptal:
				u.esle.istek = nil
			case o.Bitti:
				u.esle.s, u.esle.istek, u.esle.adresler = nil, nil, nil
			}
		}
		u.esle.mu.Unlock()
		switch {
		case o.Istek != nil:
			u.yayin.gonder("cihaz-ekle", map[string]any{"tur": "istek", "istek": istekJSON(o.Istek)})
			if u.pen != nil {
				u.pen.oneGetir()
			}
		case o.Iptal != "":
			u.yayin.gonder("cihaz-ekle", map[string]any{"tur": "iptal", "id": o.Iptal})
		case o.Hata != "":
			u.yayin.gonder("cihaz-ekle", map[string]any{"tur": "hata", "metin": o.Hata})
		case o.Tamam != "":
			_ = hesap.CihazEkle(u.dir, hesap.Cihaz{ID: rastgeleKimlik(), Ad: o.Tamam, Zaman: time.Now(), Yon: hesap.YonBuradan})
			if d != nil && d.Bildirim != nil {
				_, _, _ = d.Bildirim.Ekle(bildirim.Girdi{
					Kaynak: bildirim.KaynakAND,
					Baslik: dil.T("Yeni cihaz bağlandı"),
					Metin:  dil.F("%s bu hesaba bağlandı", o.Tamam),
					Tur:    bildirim.TurBilgi,
					Hedef:  "ayarlar/hesap",
				})
			}
			u.yayin.gonder("cihaz-ekle", map[string]any{"tur": "tamam", "cihaz": o.Tamam})
		case o.Bitti && guncel:
			u.yayin.gonder("cihaz-ekle", map[string]any{"tur": "bitti"})
		}
	}
}

// ─── Hesabı alan cihaz: giriş ekranında "Bilgisayarımdaki hesapla gir" ─────

// esleSifirla, bağlama denemesini kapatır ve verisini siler (g.mu tutulurken).
func (g *giris) esleSifirla() {
	if g.esleIptal != nil {
		g.esleIptal()
	}
	if g.esleB != nil {
		g.esleB.Kapat()
	}
	g.esleB, g.esleKod, g.esleDurum, g.eslePaket, g.esleMetin, g.esleIptal = nil, "", "", nil, "", nil
}

func (g *giris) esleDurumu() map[string]string {
	o := map[string]string{"durum": g.esleDurum, "kod": esle.KodGoster(g.esleKod), "metin": g.esleMetin}
	if p := g.eslePaket; p != nil {
		o["ad"], o["kimlik"], o["gonderen"] = p.Ad, p.KisaKimlik, p.Gonderen
	}
	return o
}

// esleyeGec, giriş ya da kayıt ekranından bağlama aşamasına geçer; Geri ile
// geldiği ekrana döner.
func (u *Uygulama) esleyeGec(w http.ResponseWriter, r *http.Request) {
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
	case istek.Geri && g.asama == asamaEsle:
		g.esleSifirla()
		g.asama = g.onceki
	case !istek.Geri && (g.asama == asamaGiris || g.asama == asamaKayit):
		g.onceki, g.asama = g.asama, asamaEsle
	}
	jsonYaz(w, map[string]string{"asama": g.asama})
}

func (u *Uygulama) esleAra(w http.ResponseWriter, r *http.Request) {
	if u.giris.durum() != asamaEsle {
		hataYaz(w, http.StatusConflict, "")
		return
	}
	bulunanlar := esle.Ara(r.Context(), u.yayinAdresleri(), 0, esleAramaSuresi)
	if bulunanlar == nil {
		bulunanlar = []esle.Bulunan{}
	}
	jsonYaz(w, map[string]any{"bulunanlar": bulunanlar})
}

// esleAdresi, elle yazılan adresi denetler: "192.168.1.20:52341".
func esleAdresi(s string) (string, error) {
	s = strings.TrimSpace(s)
	host, port, err := net.SplitHostPort(s)
	if err != nil || host == "" || port == "" {
		return "", errors.New(dil.T("Adresi diğer cihazda göründüğü gibi yaz: ör. 192.168.1.20:52341"))
	}
	return s, nil
}

// esleHataMetni, bağlanma hatasının kullanıcıya gösterilecek metnidir.
func esleHataMetni(err error) string {
	switch {
	case errors.Is(err, esle.ErrMesgul):
		return dil.T("Diğer cihazda başka bir istek onay bekliyor; onu sonuçlandırıp yeniden dene.")
	case errors.Is(err, esle.ErrSinir):
		return dil.T("Bu bağlama için deneme hakkı doldu; diğer cihazda Cihaz ekle'yi yeniden aç.")
	case errors.Is(err, esle.ErrKapali), errors.Is(err, syscall.ECONNREFUSED), errors.Is(err, os.ErrDeadlineExceeded):
		return dil.T("Bağlanılamadı: diğer cihazda Ayarlar › Hesap › Cihaz ekle açık mı, iki cihaz aynı Wi-Fi'da mı?")
	}
	var uzak *esle.UzakHata
	if errors.As(err, &uzak) {
		return dil.F("Diğer cihaz hesabı gönderemedi: %s", uzak.Metin)
	}
	return dil.T("Bağlanılamadı: diğer cihazda Ayarlar › Hesap › Cihaz ekle açık mı, iki cihaz aynı Wi-Fi'da mı?")
}

func (u *Uygulama) esleBaglan(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Adres string `json:"adres"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	adres, err := esleAdresi(istek.Adres)
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	g := u.giris
	g.mu.Lock()
	if g.asama != asamaEsle {
		g.mu.Unlock()
		hataYaz(w, http.StatusConflict, "")
		return
	}
	g.esleSifirla()
	g.mu.Unlock()

	ctx, iptal := context.WithCancel(context.Background())
	b, err := esle.Baglan(ctx, adres, hesap.CihazAdi())
	if err != nil {
		iptal()
		hataYaz(w, http.StatusBadGateway, esleHataMetni(err))
		return
	}
	g.mu.Lock()
	if g.asama != asamaEsle {
		g.mu.Unlock()
		b.Kapat()
		iptal()
		hataYaz(w, http.StatusConflict, "")
		return
	}
	g.esleSifirla() // aynı anda iki bağlanma isteği gelmişse öncekini kapat
	g.esleB, g.esleKod, g.esleDurum, g.esleIptal = b, b.Kod, "bekliyor", iptal
	g.mu.Unlock()
	go u.esleBekle(ctx, b)
	jsonYaz(w, map[string]string{"kod": esle.KodGoster(b.Kod)})
}

// esleBekle, diğer cihazdaki kararı bekler ve sonucu arayüze bildirir.
func (u *Uygulama) esleBekle(ctx context.Context, b *esle.Baglanti) {
	p, err := b.Bekle(ctx)
	g := u.giris
	g.mu.Lock()
	if g.esleB != b {
		g.mu.Unlock()
		return
	}
	switch {
	case err == nil:
		g.eslePaket, g.esleDurum = &p, "geldi"
	case errors.Is(err, esle.ErrReddedildi):
		g.esleDurum = "red"
		b.Kapat()
	default:
		g.esleDurum, g.esleMetin = "hata", esleHataMetni(err)
		b.Kapat()
	}
	durum := g.esleDurumu()
	g.mu.Unlock()
	u.yayin.gonder("esle", durum)
}

func (u *Uygulama) esleDurum(w http.ResponseWriter, _ *http.Request) {
	g := u.giris
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.asama != asamaEsle {
		jsonYaz(w, map[string]string{"durum": ""})
		return
	}
	o := g.esleDurumu()
	if kimlikVar(g.dosya) {
		o["kimlikVar"] = "1" // bu cihazdaki hesap yedeğe alınacak
	}
	o["cihaz"] = hesap.CihazAdi()
	jsonYaz(w, o)
}

// esleKaydet, gelen hesabı diğer cihazdaki şifreyle açar ve bu cihaza
// kaydeder: aynı şifreyle ya da (ayri) bu cihaz için seçilen yeni şifreyle.
func (u *Uygulama) esleKaydet(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		Sifre  string `json:"sifre"`
		Ayri   bool   `json:"ayri"`
		Yeni   string `json:"yeni"`
		Tekrar string `json:"tekrar"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	g := u.giris
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.asama != asamaEsle || g.esleDurum != "geldi" || g.eslePaket == nil {
		hataYaz(w, http.StatusConflict, dil.T("Önce diğer cihazdan onay gelmeli."))
		return
	}
	if istek.Sifre == "" {
		hataYaz(w, http.StatusBadRequest, dil.T("şifre boş olamaz"))
		return
	}
	if u.bekletmede(w) {
		return
	}
	id, err := stdcrypto.DecryptIdentity(g.eslePaket.Kimlik, istek.Sifre)
	if err != nil {
		if errors.Is(err, stdcrypto.ErrWrongPassphrase) {
			u.yanlisSifre(w, dil.T("şifre yanlış: diğer cihazda AND'ı açarken kullandığın şifreyi yaz"))
			return
		}
		hataYaz(w, http.StatusBadRequest, dil.T("Gelen hesap okunamadı."))
		return
	}
	if id.Name() == "" {
		if ad := temiz(g.eslePaket.Ad); ad != "" && adDenetle(ad) == "" {
			id.SetName(ad)
		}
	}
	sifre := istek.Sifre
	if istek.Ayri {
		if err := hesap.YeniSifreDenetle(istek.Yeni, istek.Tekrar, id.Name()); err != nil {
			hataYaz(w, http.StatusBadRequest, err.Error())
			return
		}
		sifre = istek.Yeni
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
	if err := id.SaveEncrypted(g.dosya, sifre); err != nil {
		if eski != "" {
			_ = os.Rename(eski, g.dosya)
		}
		hataYaz(w, http.StatusInternalServerError, fmt.Errorf(dil.T("kimlik kaydedilemedi: %w"), err).Error())
		return
	}
	u.bekletme.Sifirla()
	_ = g.esleB.Tamam()
	gonderen := g.eslePaket.Gonderen
	g.esleSifirla()
	_ = hesap.CihazEkle(u.dir, hesap.Cihaz{ID: rastgeleKimlik(), Ad: gonderen, Zaman: time.Now(), Yon: hesap.YonBuraya})
	g.kimlik, g.sifre = id, sifre
	g.teslim()
	jsonYaz(w, map[string]string{"asama": g.asama})
}
