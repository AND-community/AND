package giris

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Protokol sabitleri.
const (
	Surum             = 1
	KanalYerel        = "yerel"    // köken tarayıcıdan doğrulandı (yerel köprü)
	KanalBaglanti     = "baglanti" // and:// bağlantısı ya da elle yazılan kod
	IstenenAd         = "ad"
	IstenenAndKimligi = "and_kimligi"
	AdSiniri          = 64 // görünen adın en çok rune sayısı

	BelgeOmru = 120 * time.Second
	IstekOmru = 10 * time.Minute
	SaatPayi  = 60 * time.Second

	yayinci          = "and"
	baslikVarsayilan = `{"alg":"EdDSA","typ":"and-giris+jwt"}`
)

// Doğrulama hataları. HataKodu, bunların dillerden bağımsız kodudur.
var (
	ErrBicim = errors.New("belge biçimi geçersiz")
	ErrImza  = errors.New("belgenin imzası geçersiz")
	ErrKoken = errors.New("belge bu site için değil")
	ErrAlan  = errors.New("belgenin alanı bu sitenin alanı değil")
	ErrIstek = errors.New("belge bu giriş isteğine ait değil ya da istek geçersiz")
	ErrSaat  = errors.New("belgenin zamanı geçersiz: bilgisayarın saati yanlış olabilir")
	ErrKanal = errors.New("bu site yalnızca yerel bağlantıyla girişe izin veriyor")
	ErrEksik = errors.New("sitenin zorunlu tuttuğu bilgi paylaşılmadı")
	ErrKanit = errors.New("AND kimliği kanıtı geçersiz")
)

var hataKodlari = []struct {
	err error
	kod string
}{
	{ErrBicim, "bicim"}, {ErrImza, "imza"}, {ErrKoken, "koken"}, {ErrAlan, "alan"}, {ErrIstek, "istek"},
	{ErrSaat, "saat"}, {ErrKanal, "kanal"}, {ErrEksik, "eksik"}, {ErrKanit, "kanit"},
}

// HataKodu, doğrulama hatasının kısa kodudur (bicim, imza, koken, alan,
// istek, saat, kanal, eksik, kanit); bu paketin hatalarından değilse boştur.
func HataKodu(err error) string {
	for _, h := range hataKodlari {
		if errors.Is(err, h.err) {
			return h.kod
		}
	}
	return ""
}

// Istek, site sunucusunun ürettiği tek kullanımlık giriş isteğidir.
type Istek struct {
	Surum      int       `json:"surum"`
	ID         string    `json:"id"`
	Nonce      string    `json:"nonce"`
	Koken      string    `json:"koken"`
	Alan       string    `json:"alan"`
	Ad         string    `json:"ad,omitempty"`
	Istenenler []string  `json:"istenenler"`
	Zorunlu    []string  `json:"zorunlu"`
	Kod        string    `json:"kod,omitempty"`
	Bitis      time.Time `json:"bitis"`
}

// Yuk, giriş belgesinin yüküdür. Alan sırası protokolün parçasıdır (diğer
// dillerin test yardımcıları belgeyi bayt bayt yeniden üretir).
type Yuk struct {
	Surum    int    `json:"surum"`
	Iss      string `json:"iss"`
	Sub      string `json:"sub"`
	Aud      string `json:"aud"`
	Alan     string `json:"alan"`
	Istek    string `json:"istek"`
	Nonce    string `json:"nonce"`
	Kanal    string `json:"kanal"`
	Iat      int64  `json:"iat"`
	Exp      int64  `json:"exp"`
	Name     string `json:"name,omitempty"`
	AndID    string `json:"and_id,omitempty"`
	AndKanit string `json:"and_kanit,omitempty"`
}

// Paylasim, kullanıcının onay penceresinde paylaşmayı seçtikleridir.
type Paylasim struct {
	Ad         bool
	AndKimligi bool
}

// Kullanici, doğrulanmış belgenin siteye söyledikleridir.
type Kullanici struct {
	Kimlik     string `json:"kimlik"`
	Ad         string `json:"ad,omitempty"`
	AndKimligi string `json:"and_kimligi,omitempty"`
	Kanal      string `json:"kanal"`
}

// Beklenen, sitenin bir belgeden beklediğidir.
type Beklenen struct {
	Koken       string
	Alan        string
	YalnizYerel bool
	Zorunlu     []string
}

func rastgele(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// adKirp, adı boşluklarından arındırıp AdSiniri rune'a kırpar.
func adKirp(ad string) string {
	ad = strings.TrimSpace(ad)
	if utf8.RuneCountInString(ad) > AdSiniri {
		ad = string([]rune(ad)[:AdSiniri])
	}
	return ad
}

// IstekUret, yeni bir giriş isteği üretir. alan boşsa kökenin ana
// bilgisayarıdır. Bilinmeyen istenenler ya da istenenlerde olmayan zorunlular
// hatadır.
func IstekUret(koken, alan, ad string, istenenler, zorunlu []string, simdi time.Time) (Istek, error) {
	k, err := KokenNormalize(koken, true)
	if err != nil {
		return Istek{}, err
	}
	if alan == "" {
		alan = strings.TrimPrefix(strings.TrimPrefix(k, "https://"), "http://")
		if i := strings.LastIndexByte(alan, ':'); i > 0 && !strings.HasSuffix(alan, "]") {
			alan = alan[:i]
		}
	}
	alan = strings.ToLower(alan)
	if err := AlanGecerli(k, alan); err != nil {
		return Istek{}, err
	}
	ist := Istek{Surum: Surum, ID: rastgele(16), Nonce: rastgele(32), Koken: k, Alan: alan, Ad: adKirp(ad),
		Istenenler: []string{}, Zorunlu: []string{}, Kod: KodUret(), Bitis: simdi.UTC().Truncate(time.Second).Add(IstekOmru)}
	for _, i := range istenenler {
		if i != IstenenAd && i != IstenenAndKimligi {
			return Istek{}, fmt.Errorf("bilinmeyen istenen: %q (ad ya da and_kimligi olabilir)", i)
		}
		if !slices.Contains(ist.Istenenler, i) {
			ist.Istenenler = append(ist.Istenenler, i)
		}
	}
	for _, z := range zorunlu {
		if !slices.Contains(ist.Istenenler, z) {
			return Istek{}, fmt.Errorf("zorunlu %q istenenlerde yok", z)
		}
		if !slices.Contains(ist.Zorunlu, z) {
			ist.Zorunlu = append(ist.Zorunlu, z)
		}
	}
	return ist, nil
}

// BelgeUret, AND'ın onaydan sonra imzaladığı giriş belgesidir. Yalnızca
// istekte istenen ve kullanıcının paylaşmayı seçtiği bilgiler belgeye girer.
func BelgeUret(kimlik ed25519.PrivateKey, peerID, ad string, ist Istek, kanal string, p Paylasim, simdi time.Time) (string, error) {
	if kanal != KanalYerel && kanal != KanalBaglanti {
		return "", fmt.Errorf("bilinmeyen kanal: %q", kanal)
	}
	anahtar := SiteAnahtari(kimlik, ist.Alan)
	sub := siteKimligi(anahtar)
	y := Yuk{Surum: Surum, Iss: yayinci, Sub: sub, Aud: ist.Koken, Alan: ist.Alan, Istek: ist.ID, Nonce: ist.Nonce,
		Kanal: kanal, Iat: simdi.Unix(), Exp: simdi.Unix() + int64(BelgeOmru/time.Second)}
	if p.Ad && slices.Contains(ist.Istenenler, IstenenAd) {
		y.Name = adKirp(ad)
	}
	if p.AndKimligi && slices.Contains(ist.Istenenler, IstenenAndKimligi) {
		y.AndID = peerID
		y.AndKanit = KanitUret(kimlik, ist.Alan, sub)
	}
	return belgeImzala(anahtar, baslikVarsayilan, y)
}

// belgeImzala, başlık ve yükü JWS Compact olarak imzalar. Yük, HTML kaçışı
// kapalı ve sondaki satır sonu atılmış JSON'dur.
func belgeImzala(anahtar ed25519.PrivateKey, baslik string, y Yuk) (string, error) {
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetEscapeHTML(false)
	if err := e.Encode(y); err != nil {
		return "", err
	}
	yuk := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	girdi := base64.RawURLEncoding.EncodeToString([]byte(baslik)) + "." + base64.RawURLEncoding.EncodeToString(yuk)
	return girdi + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(anahtar, []byte(girdi))), nil
}

// Ayristir, belgenin biçimini ve imzasını (yükteki sub anahtarıyla) denetler
// ve yükü döndürür. İsteğe, kökene ya da zamana bakmaz (bkz. Dogrula).
func Ayristir(belge string) (Yuk, error) {
	var y Yuk
	p := strings.Split(belge, ".")
	if len(p) != 3 {
		return y, fmt.Errorf("%w: üç parça değil", ErrBicim)
	}
	bb, err := base64.RawURLEncoding.DecodeString(p[0])
	if err != nil {
		return y, fmt.Errorf("%w: başlık", ErrBicim)
	}
	var baslik struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if json.Unmarshal(bb, &baslik) != nil || baslik.Alg != "EdDSA" || baslik.Typ != "and-giris+jwt" {
		return y, fmt.Errorf("%w: başlık alg=EdDSA, typ=and-giris+jwt olmalı", ErrBicim)
	}
	yb, err := base64.RawURLEncoding.DecodeString(p[1])
	if err != nil || json.Unmarshal(yb, &y) != nil {
		return y, fmt.Errorf("%w: yük", ErrBicim)
	}
	pub, err := base64.RawURLEncoding.DecodeString(y.Sub)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return y, fmt.Errorf("%w: sub bir Ed25519 açık anahtarı değil", ErrBicim)
	}
	imza, err := base64.RawURLEncoding.DecodeString(p[2])
	if err != nil || len(imza) != ed25519.SignatureSize {
		return y, fmt.Errorf("%w: imza", ErrBicim)
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), []byte(p[0]+"."+p[1]), imza) {
		return y, ErrImza
	}
	return y, nil
}

// Dogrula, bir giriş belgesini sitenin beklentisine ve kendi isteğine göre
// doğrular. İsteği "kullanıldı" işaretlemek (tekrar oynatmaya karşı)
// çağıranın işidir.
func Dogrula(belge string, b Beklenen, ist Istek, simdi time.Time) (Kullanici, error) {
	y, err := Ayristir(belge)
	if err != nil {
		return Kullanici{}, err
	}
	if y.Iss != yayinci || y.Surum != Surum || (y.Kanal != KanalYerel && y.Kanal != KanalBaglanti) ||
		y.Exp < y.Iat || y.Exp-y.Iat > int64(BelgeOmru/time.Second) {
		return Kullanici{}, fmt.Errorf("%w: yük alanları", ErrBicim)
	}
	koken := b.Koken
	if n, err := KokenNormalize(koken, true); err == nil {
		koken = n
	}
	if y.Aud != koken {
		return Kullanici{}, fmt.Errorf("%w: belge %s için, bu site %s", ErrKoken, y.Aud, koken)
	}
	alan := b.Alan
	if alan == "" {
		alan = ist.Alan
	}
	if y.Alan != strings.ToLower(alan) {
		return Kullanici{}, fmt.Errorf("%w: belge %s, beklenen %s", ErrAlan, y.Alan, alan)
	}
	if y.Istek != ist.ID || y.Nonce != ist.Nonce || ist.ID == "" || ist.Nonce == "" {
		return Kullanici{}, ErrIstek
	}
	s := simdi.Unix()
	if y.Iat > s+int64(SaatPayi/time.Second) || y.Exp < s-int64(SaatPayi/time.Second) {
		return Kullanici{}, fmt.Errorf("%w (belge %s, sunucu %s)", ErrSaat,
			time.Unix(y.Iat, 0).UTC().Format(time.RFC3339), simdi.UTC().Format(time.RFC3339))
	}
	if !ist.Bitis.IsZero() && simdi.After(ist.Bitis.Add(SaatPayi)) {
		return Kullanici{}, fmt.Errorf("%w: isteğin süresi doldu", ErrIstek)
	}
	if b.YalnizYerel && y.Kanal != KanalYerel {
		return Kullanici{}, ErrKanal
	}
	if y.AndID != "" || y.AndKanit != "" {
		if err := KanitDogrula(y.AndID, y.Alan, y.Sub, y.AndKanit); err != nil {
			return Kullanici{}, err
		}
	}
	for _, z := range b.Zorunlu {
		if (z == IstenenAd && y.Name == "") || (z == IstenenAndKimligi && y.AndID == "") {
			return Kullanici{}, fmt.Errorf("%w: %s", ErrEksik, z)
		}
	}
	return Kullanici{Kimlik: y.Sub, Ad: y.Name, AndKimligi: y.AndID, Kanal: y.Kanal}, nil
}
