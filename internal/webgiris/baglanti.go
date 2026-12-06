package webgiris

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/dil"
)

// baglanti, ayrıştırılmış bir and://giris bağlantısıdır.
type baglanti struct {
	koken string // sitenin kökeni (normalleştirilmiş)
	kesif string // keşif belgesinin adresi (aynı kökende)
	kod   string // KodNormalize edilmiş eşleşme kodu
}

// ayniKoken, adresin kökenle aynı köken olup olmadığıdır.
func ayniKoken(adres, koken string, gelistirici bool) bool {
	u, err := url.Parse(adres)
	if err != nil || u.Host == "" {
		return false
	}
	k, err := giris.KokenNormalize(u.Scheme+"://"+u.Host, gelistirici)
	return err == nil && k == koken
}

// baglantiAyristir, and://giris?site=…&kod=…[&kesif=…] bağlantısını ayrıştırır.
func baglantiAyristir(b string, gelistirici bool) (baglanti, error) {
	gecersiz := errors.New(dil.T("geçersiz AND ile giriş bağlantısı"))
	u, err := url.Parse(strings.TrimSpace(b))
	if err != nil || u.Scheme != semaAdi || u.Host != "giris" {
		return baglanti{}, gecersiz
	}
	q := u.Query()
	koken, err := giris.KokenNormalize(q.Get("site"), gelistirici)
	if err != nil {
		return baglanti{}, fmt.Errorf(dil.T("site adresi geçersiz: %v"), err)
	}
	kod, ok := giris.KodNormalize(q.Get("kod"))
	if !ok {
		return baglanti{}, errors.New(dil.T("kod geçersiz: 8 karakter olmalı (ör. K7Q4-M2XD)"))
	}
	kesif := q.Get("kesif")
	if kesif == "" {
		kesif = koken + "/.well-known/and-giris.json"
	}
	if !ayniKoken(kesif, koken, gelistirici) {
		return baglanti{}, errors.New(dil.T("keşif belgesi sitenin kendi adresinde değil"))
	}
	return baglanti{koken: koken, kesif: kesif, kod: kod}, nil
}

// adresCoz, kullanıcının "Kodla giriş"e yazdığı site adresinden kökeni ve
// keşif adresini çıkarır: "ornek.com" → .well-known; yol içeren adres (PHP
// ve WordPress kütüphanelerinin gösterdiği) → o uç noktanın kesif'i.
func adresCoz(adres string, gelistirici bool) (koken, kesif string, err error) {
	adres = strings.TrimSpace(adres)
	if !strings.Contains(adres, "://") {
		host := strings.ToLower(strings.SplitN(adres, "/", 2)[0])
		h := host
		if i := strings.LastIndexByte(h, ':'); i > 0 {
			h = h[:i]
		}
		switch {
		case yerelAd(h) && !gelistirici:
			return "", "", errors.New(dil.T("localhost bu cihazın kendisidir; başka bir cihazdaki siteye girmek için o cihazın ağdaki adresini (ör. 192.168.1.20:3000) ya da sitenin alan adını yaz. localhost yalnızca geliştirici kipinde kullanılabilir."))
		case yerelAd(h):
			adres = "http://" + adres
		default:
			adres = "https://" + adres
		}
	}
	u, err := url.Parse(adres)
	if err != nil || u.Host == "" {
		return "", "", fmt.Errorf(dil.T("site adresi geçersiz: %v"), adres)
	}
	koken, err = giris.KokenNormalize(u.Scheme+"://"+u.Host, gelistirici)
	if err != nil {
		return "", "", fmt.Errorf(dil.T("site adresi geçersiz: %v"), err)
	}
	yol := strings.TrimRight(u.EscapedPath(), "/")
	switch {
	case yol == "":
		kesif = koken + "/.well-known/and-giris.json"
	case strings.HasSuffix(yol, ".php"):
		kesif = koken + yol + "?u=kesif"
	default:
		kesif = koken + yol + "/kesif"
	}
	return koken, kesif, nil
}

func yerelAd(h string) bool {
	return h == "localhost" || h == "127.0.0.1" || h == "[::1]"
}

// BaglantiAc, bir and://giris bağlantısını işler: siteden isteği alır,
// kullanıcıya sorar ve onaylanırsa giriş belgesini siteye gönderir. Kimlik
// kilitliyse bağlantı kilit açılana dek bekletilir. Sonuç arayüze bildirim
// olarak da gider.
func (s *Servis) BaglantiAc(ctx context.Context, b string) error {
	s.mu.Lock()
	acik, gel, kilitli := s.ayar.Acik, s.ayar.Gelistirici, s.kimlik == nil
	if acik && kilitli {
		s.kuyruk = append(s.kuyruk, b)
	}
	s.mu.Unlock()
	if !acik {
		return s.sonuc("", errors.New(dil.T("AND ile Giriş kapalı (Ayarlar › Web siteleriyle giriş)")))
	}
	if kilitli {
		return nil
	}
	bg, err := baglantiAyristir(b, gel)
	if err != nil {
		return s.sonuc("", err)
	}
	return s.yol1(ctx, bg)
}

// KodDenetle, Kodla giriş'in adresini ve kodunu ağa çıkmadan denetler
// (arayüz hatayı hemen gösterir; giriş KodlaGiris ile arka planda sürer).
func (s *Servis) KodDenetle(adres, kod string) error {
	a := s.Ayarlar()
	if !a.Acik {
		return errors.New(dil.T("AND ile Giriş kapalı (Ayarlar › Web siteleriyle giriş)"))
	}
	if _, _, err := adresCoz(adres, a.Gelistirici); err != nil {
		return err
	}
	if _, ok := giris.KodNormalize(kod); !ok {
		return errors.New(dil.T("kod geçersiz: 8 karakter olmalı (ör. K7Q4-M2XD)"))
	}
	return nil
}

// KodlaGiris, kullanıcının AND'a yazdığı site adresi ve kodla girişi
// başlatır (başka cihazdaki sayfa için).
func (s *Servis) KodlaGiris(ctx context.Context, adres, kod string) error {
	gel := s.Ayarlar().Gelistirici
	koken, kesif, err := adresCoz(adres, gel)
	if err != nil {
		return err
	}
	k, ok := giris.KodNormalize(kod)
	if !ok {
		return errors.New(dil.T("kod geçersiz: 8 karakter olmalı (ör. K7Q4-M2XD)"))
	}
	if !s.Ayarlar().Acik {
		return errors.New(dil.T("AND ile Giriş kapalı (Ayarlar › Web siteleriyle giriş)"))
	}
	return s.yol1(ctx, baglanti{koken: koken, kesif: kesif, kod: k})
}

// sonuc, yol 1'in sonucunu arayüze bildirir ve hatayı döndürür.
func (s *Servis) sonuc(alan string, err error) error {
	if err != nil {
		metin := err.Error()
		if alan != "" {
			metin = alan + ": " + metin
		}
		s.olay(Olay{Bildirim: metin, Hata: true})
	}
	return err
}

type kesifBelgesi struct {
	Surum       int    `json:"surum"`
	Ad          string `json:"ad"`
	IstekAdresi string `json:"istek_adresi"`
	YanitAdresi string `json:"yanit_adresi"`
}

// yol1, and:// ya da kodla girişi yürütür.
func (s *Servis) yol1(ctx context.Context, b baglanti) error {
	gel := s.Ayarlar().Gelistirici
	var k kesifBelgesi
	if err := s.jsonAl(ctx, "GET", b.kesif, nil, &k); err != nil {
		return s.sonuc(b.koken, err)
	}
	if k.Surum != giris.Surum || !ayniKoken(k.IstekAdresi, b.koken, gel) || !ayniKoken(k.YanitAdresi, b.koken, gel) {
		return s.sonuc(b.koken, errors.New(dil.T("sitenin keşif belgesi geçersiz")))
	}
	iu, err := url.Parse(k.IstekAdresi)
	if err != nil {
		return s.sonuc(b.koken, errors.New(dil.T("sitenin keşif belgesi geçersiz")))
	}
	q := iu.Query()
	q.Set("kod", b.kod)
	iu.RawQuery = q.Encode()
	var y struct {
		Istek giris.Istek `json:"istek"`
	}
	if err := s.jsonAl(ctx, "GET", iu.String(), nil, &y); err != nil {
		var sh *siteHatasi
		if errors.As(err, &sh) && sh.hata == "bulunamadi" {
			err = errors.New(dil.T("site bu kodla açık bir giriş isteği bulamadı; sayfadaki kodu kontrol et"))
		}
		return s.sonuc(b.koken, err)
	}
	ist := y.Istek
	if err := s.istekDenetle(ist, b.koken); err != nil {
		return s.sonuc(b.koken, errors.New(dil.T("sitenin giriş isteği geçersiz")))
	}

	s.mu.Lock()
	if kod := s.sinirAsildi(b.koken); kod != "" {
		s.mu.Unlock()
		if kod == "bekleyen" {
			return s.sonuc(ist.Alan, errors.New(dil.T("bu site için açık bir onay penceresi zaten var")))
		}
		return s.sonuc(ist.Alan, errors.New(dil.T("çok fazla giriş isteği; biraz sonra yeniden dene")))
	}
	s.sira++
	kayit, ilkDegil := s.siteler[ist.Alan]
	bk := &bekleyen{koken: b.koken, karar: make(chan Secim, 1), onay: Onay{ID: rastgeleKimlik(), Istek: ist,
		Kanal: giris.KanalBaglanti, Ilk: !ilkDegil, Gelistirici: gel, OnceYerel: kayit.Yerel, sira: s.sira}}
	s.bekleyenler[bk.onay.ID] = bk
	s.mu.Unlock()
	onay := bk.onay
	s.olay(Olay{Onay: &onay})

	zaman := time.NewTimer(kararSuresi)
	defer zaman.Stop()
	var sec Secim
	select {
	case sec = <-bk.karar:
	case <-zaman.C:
		s.kapat(bk.onay.ID)
		return s.sonuc(ist.Alan, errors.New(dil.T("onay süresi doldu")))
	case <-ctx.Done():
		s.kapat(bk.onay.ID)
		return ctx.Err()
	}
	if !sec.Onay {
		return nil
	}
	belge, err := s.belgeUret(ist, giris.KanalBaglanti, sec)
	if err != nil {
		return s.sonuc(ist.Alan, err)
	}
	if err := s.jsonAl(ctx, "POST", k.YanitAdresi, map[string]string{"belge": belge}, nil); err != nil {
		return s.sonuc(ist.Alan, fmt.Errorf(dil.T("site girişi kabul etmedi: %v"), err))
	}
	s.olay(Olay{Bildirim: dil.F("%s: giriş tamamlandı, tarayıcına dönebilirsin", ist.Alan)})
	return nil
}
