package giris

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// testKimlik, sabit tohumlu bir AND kimliğidir (tohum 1, 2, …, 32).
func testKimlik() (ed25519.PrivateKey, string) {
	tohum := make([]byte, ed25519.SeedSize)
	for i := range tohum {
		tohum[i] = byte(i + 1)
	}
	priv := ed25519.NewKeyFromSeed(tohum)
	return priv, PeerID(priv.Public().(ed25519.PublicKey))
}

var t0 = time.Unix(1764756000, 0).UTC()

func testIstegi(t *testing.T, istenenler ...string) Istek {
	t.Helper()
	ist, err := IstekUret("https://ornek.com", "ornek.com", "Örnek", istenenler, nil, t0)
	if err != nil {
		t.Fatal(err)
	}
	return ist
}

func TestBelge_GidisDonus(t *testing.T) {
	priv, peer := testKimlik()
	ist := testIstegi(t, IstenenAd)
	belge, err := BelgeUret(priv, peer, "Umut", ist, KanalYerel, Paylasim{Ad: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	k, err := Dogrula(belge, Beklenen{Koken: "https://ornek.com", Alan: "ornek.com"}, ist, t0.Add(30*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	sub := base64.RawURLEncoding.EncodeToString(SiteAnahtari(priv, "ornek.com").Public().(ed25519.PublicKey))
	if k != (Kullanici{Kimlik: sub, Ad: "Umut", Kanal: KanalYerel}) {
		t.Errorf("kullanıcı %+v, kimlik %s bekleniyordu", k, sub)
	}
}

// yukDegistir, belgenin yükünü değiştirip siteye özel anahtarla yeniden
// imzalar (geçerli imzalı ama kuralı çiğneyen belgeler için).
func yukDegistir(t *testing.T, belge string, priv ed25519.PrivateKey, alan string, f func(*Yuk)) string {
	t.Helper()
	y, err := Ayristir(belge)
	if err != nil {
		t.Fatal(err)
	}
	f(&y)
	b, err := belgeImzala(SiteAnahtari(priv, alan), baslikVarsayilan, y)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBelge_Kurallar(t *testing.T) {
	priv, peer := testKimlik()
	ist := testIstegi(t, IstenenAd, IstenenAndKimligi)
	tam := func(kanal string, p Paylasim) string {
		b, err := BelgeUret(priv, peer, "Umut", ist, kanal, p, t0)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	gecerli := tam(KanalYerel, Paylasim{Ad: true, AndKimligi: true})
	beklenen := Beklenen{Koken: "https://ornek.com", Alan: "ornek.com"}
	baskaIstek := func(f func(*Istek)) Istek { i := ist; f(&i); return i }
	parcalar := strings.Split(gecerli, ".")
	yuk, _ := base64.RawURLEncoding.DecodeString(parcalar[1])
	yuk[len(yuk)-3] ^= 1
	bozukImza := parcalar[0] + "." + base64.RawURLEncoding.EncodeToString(yuk) + "." + parcalar[2]
	y0, _ := Ayristir(gecerli)
	turBaska, err := belgeImzala(SiteAnahtari(priv, "ornek.com"), `{"alg":"EdDSA","typ":"JWT"}`, y0)
	if err != nil {
		t.Fatal(err)
	}

	vakalar := []struct {
		ad       string
		belge    string
		beklenen Beklenen
		istek    Istek
		simdi    time.Time
		hata     error
	}{
		{"başka köken", gecerli, Beklenen{Koken: "https://baska.com", Alan: "ornek.com"}, ist, t0, ErrKoken},
		{"başka alan", gecerli, Beklenen{Koken: "https://ornek.com", Alan: "baska.com"}, ist, t0, ErrAlan},
		{"başka nonce", gecerli, beklenen, baskaIstek(func(i *Istek) { i.Nonce = "baska" }), t0, ErrIstek},
		{"başka istek", gecerli, beklenen, baskaIstek(func(i *Istek) { i.ID = "baska" }), t0, ErrIstek},
		{"süresi geçmiş", gecerli, beklenen, ist, t0.Add(10 * time.Minute), ErrSaat},
		{"gelecekten", gecerli, beklenen, ist, t0.Add(-5 * time.Minute), ErrSaat},
		{"yalnız yerel", tam(KanalBaglanti, Paylasim{Ad: true}), Beklenen{Koken: "https://ornek.com", Alan: "ornek.com", YalnizYerel: true}, ist, t0, ErrKanal},
		{"zorunlu ad yok", tam(KanalYerel, Paylasim{}), Beklenen{Koken: "https://ornek.com", Alan: "ornek.com", Zorunlu: []string{IstenenAd}}, ist, t0, ErrEksik},
		{"bozuk kanıt", yukDegistir(t, gecerli, priv, "ornek.com", func(y *Yuk) { y.AndKanit = y.AndKanit[:len(y.AndKanit)-2] + "AA" }), beklenen, ist, t0, ErrKanit},
		{"kanıtsız kimlik", yukDegistir(t, gecerli, priv, "ornek.com", func(y *Yuk) { y.AndKanit = "" }), beklenen, ist, t0, ErrKanit},
		{"değişmiş yük", bozukImza, beklenen, ist, t0, ErrImza},
		{"başka tür", turBaska, beklenen, ist, t0, ErrBicim},
		{"bozuk biçim", "a.b", beklenen, ist, t0, ErrBicim},
	}
	for _, v := range vakalar {
		t.Run(v.ad, func(t *testing.T) {
			_, err := Dogrula(v.belge, v.beklenen, v.istek, v.simdi)
			if !errors.Is(err, v.hata) {
				t.Errorf("hata %v, beklenen %v", err, v.hata)
			}
			if HataKodu(err) == "" {
				t.Errorf("hata kodu boş: %v", err)
			}
		})
	}
	if _, err := Dogrula(gecerli, beklenen, ist, t0); err != nil {
		t.Errorf("geçerli belge reddedildi: %v", err)
	}
}

func TestSiteAnahtari_SabitVeAyri(t *testing.T) {
	priv, _ := testKimlik()
	sub := func(alan string) string {
		return base64.RawURLEncoding.EncodeToString(SiteAnahtari(priv, alan).Public().(ed25519.PublicKey))
	}
	ilk, ikinci := sub("ornek.com"), sub("ornek.com")
	if ilk != ikinci {
		t.Error("aynı alanın kimliği değişti")
	}
	if sub("ornek.com") == sub("baska.com") {
		t.Error("iki alan aynı kimliği aldı")
	}
	if len(sub("ornek.com")) != 43 {
		t.Errorf("kimlik uzunluğu %d", len(sub("ornek.com")))
	}
	if sub("ornek.com") == base64.RawURLEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)) {
		t.Error("site kimliği AND kimliğiyle aynı")
	}
}

func TestKanit(t *testing.T) {
	priv, peer := testKimlik()
	sub := base64.RawURLEncoding.EncodeToString(SiteAnahtari(priv, "ornek.com").Public().(ed25519.PublicKey))
	k := KanitUret(priv, "ornek.com", sub)
	if err := KanitDogrula(peer, "ornek.com", sub, k); err != nil {
		t.Fatal(err)
	}
	if err := KanitDogrula(peer, "baska.com", sub, k); err == nil {
		t.Error("başka alanda kanıt geçti")
	}
	if err := KanitDogrula(peer, "ornek.com", "baska"+sub[5:], k); err == nil {
		t.Error("başka kimlikte kanıt geçti")
	}
}

func TestAd_UTF8VeKirpma(t *testing.T) {
	priv, peer := testKimlik()
	ist := testIstegi(t, IstenenAd)
	b := Beklenen{Koken: "https://ornek.com", Alan: "ornek.com"}
	for _, v := range []struct{ ad, beklenen string }{
		{"Ümit Çağrı 🎉", "Ümit Çağrı 🎉"},
		{strings.Repeat("ş", 100), strings.Repeat("ş", AdSiniri)},
		{"<b>&\"kaçış\"</b>", "<b>&\"kaçış\"</b>"},
	} {
		belge, err := BelgeUret(priv, peer, v.ad, ist, KanalYerel, Paylasim{Ad: true}, t0)
		if err != nil {
			t.Fatal(err)
		}
		k, err := Dogrula(belge, b, ist, t0)
		if err != nil || k.Ad != v.beklenen {
			t.Errorf("ad %q → %q (%v)", v.ad, k.Ad, err)
		}
		// HTML kaçışı kapalı: yük < > & karakterlerini olduğu gibi taşır.
		yuk, _ := base64.RawURLEncoding.DecodeString(strings.Split(belge, ".")[1])
		if strings.Contains(string(yuk), "u003c") { // Go'nun HTML kaçışı "<"yu ters eğik çizgi + u003c yazardı

			t.Errorf("yükte HTML kaçışı var: %s", yuk)
		}
	}
}

func TestBelge_AlanSirasi(t *testing.T) {
	priv, peer := testKimlik()
	ist := testIstegi(t, IstenenAd, IstenenAndKimligi)
	belge, err := BelgeUret(priv, peer, "Umut", ist, KanalYerel, Paylasim{Ad: true, AndKimligi: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	parcalar := strings.Split(belge, ".")
	baslik, _ := base64.RawURLEncoding.DecodeString(parcalar[0])
	if string(baslik) != `{"alg":"EdDSA","typ":"and-giris+jwt"}` {
		t.Errorf("başlık %s", baslik)
	}
	yuk, _ := base64.RawURLEncoding.DecodeString(parcalar[1])
	var sira []string
	d := json.NewDecoder(strings.NewReader(string(yuk)))
	d.Token()
	for d.More() {
		tok, _ := d.Token()
		sira = append(sira, tok.(string))
		var atla json.RawMessage
		d.Decode(&atla)
	}
	if strings.Join(sira, ",") != "surum,iss,sub,aud,alan,istek,nonce,kanal,iat,exp,name,and_id,and_kanit" {
		t.Errorf("alan sırası %v", sira)
	}
	if strings.HasSuffix(string(yuk), "\n") {
		t.Error("yük satır sonuyla bitiyor")
	}
}
