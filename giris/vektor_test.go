package giris

// vektor_test.go — testdata/vektorler.json: Node, PHP ve Python
// kütüphanelerinin Go ile aynı sonucu verdiğini gösteren ortak test
// vektörleri. "go test ./giris/ -run Vektor -guncelle" dosyayı yeniden üretir;
// bayraksız koşu dosyadaki her vektörün bu paketle tuttuğunu denetler.

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var vektorGuncelle = flag.Bool("guncelle", false, "testdata/vektorler.json'u yeniden üret")

type vektorBeklenen struct {
	Koken       string   `json:"koken"`
	Alan        string   `json:"alan"`
	YalnizYerel bool     `json:"yalniz_yerel"`
	Zorunlu     []string `json:"zorunlu"`
}

type vektorBelge struct {
	Ad       string         `json:"ad"`
	Belge    string         `json:"belge"`
	Beklenen vektorBeklenen `json:"beklenen"`
	Istek    Istek          `json:"istek"`
	Simdi    int64          `json:"simdi"`
	Sonuc    *Kullanici     `json:"sonuc"`
	Hata     string         `json:"hata"`
}

type vektorPaylasim struct {
	Ad         bool `json:"ad"`
	AndKimligi bool `json:"and_kimligi"`
}

type vektorUretim struct {
	Istek    Istek          `json:"istek"`
	Kanal    string         `json:"kanal"`
	Paylasim vektorPaylasim `json:"paylasim"`
	Ad       string         `json:"ad"`
	Simdi    int64          `json:"simdi"`
	Belge    string         `json:"belge"`
}

type vektorDosyasi struct {
	Aciklama        string `json:"aciklama"`
	KimlikTohumuHex string `json:"kimlik_tohumu_hex"`
	PeerID          string `json:"peer_id"`
	AlanVektorleri  []struct {
		Alan string `json:"alan"`
		Sub  string `json:"sub"`
	} `json:"alan_vektorleri"`
	Belgeler  []vektorBelge `json:"belgeler"`
	PeerIDler []struct {
		PeerID         string  `json:"peer_id"`
		AcikAnahtarHex *string `json:"acik_anahtar_hex"`
	} `json:"peer_idler"`
	Kodlar []struct {
		Girdi  string  `json:"girdi"`
		Normal *string `json:"normal"`
	} `json:"kodlar"`
	Uretim []vektorUretim `json:"uretim"`
}

const vektorYolu = "testdata/vektorler.json"

// sabitIstek, vektörlerin rastgelelik içermeyen isteğidir.
func sabitIstek(istenenler ...string) Istek {
	return Istek{Surum: Surum, ID: "dGVzdC1pc3Rlay0wMDAx", Nonce: "dGVzdC1ub25jZS0wMDAwMDAwMDAwMDAwMDAwMDAwMDAw",
		Koken: "https://ornek.com", Alan: "ornek.com", Ad: "Örnek Mağaza", Istenenler: append([]string{}, istenenler...),
		Zorunlu: []string{}, Kod: "K7Q4-M2XD", Bitis: t0.Add(IstekOmru)}
}

func vektorleriUret(t *testing.T) vektorDosyasi {
	t.Helper()
	priv, peer := testKimlik()
	var v vektorDosyasi
	v.Aciklama = "AND ile Giriş protokol 1 test vektörleri; giris/vektor_test.go üretir (go test ./giris/ -run Vektor -guncelle)."
	v.KimlikTohumuHex = hex.EncodeToString(priv.Seed())
	v.PeerID = peer
	for _, alan := range []string{"ornek.com", "baska.com", "giris.ornek.com", "localhost"} {
		v.AlanVektorleri = append(v.AlanVektorleri, struct {
			Alan string `json:"alan"`
			Sub  string `json:"sub"`
		}{alan, siteKimligi(SiteAnahtari(priv, alan))})
	}

	uret := func(ist Istek, kanal string, p vektorPaylasim, ad string, simdi time.Time) string {
		b, err := BelgeUret(priv, peer, ad, ist, kanal, Paylasim{Ad: p.Ad, AndKimligi: p.AndKimligi}, simdi)
		if err != nil {
			t.Fatal(err)
		}
		v.Uretim = append(v.Uretim, vektorUretim{Istek: ist, Kanal: kanal, Paylasim: p, Ad: ad, Simdi: simdi.Unix(), Belge: b})
		return b
	}
	istAd := sabitIstek(IstenenAd)
	istIkisi := sabitIstek(IstenenAd, IstenenAndKimligi)
	yerel := uret(istAd, KanalYerel, vektorPaylasim{Ad: true}, "Umut", t0)
	baglanti := uret(istIkisi, KanalBaglanti, vektorPaylasim{Ad: true, AndKimligi: true}, "Umut", t0)
	unicode := uret(istAd, KanalYerel, vektorPaylasim{Ad: true}, "Ümit Çağrı 🎉 <b>&", t0)
	uzun := uret(istAd, KanalYerel, vektorPaylasim{Ad: true}, strings.Repeat("Ş", 70), t0)
	adsiz := uret(istAd, KanalYerel, vektorPaylasim{}, "Umut", t0)

	bk := vektorBeklenen{Koken: "https://ornek.com", Alan: "ornek.com", Zorunlu: []string{}}
	ekle := func(ad, belge string, b vektorBeklenen, ist Istek, simdi time.Time) {
		vb := vektorBelge{Ad: ad, Belge: belge, Beklenen: b, Istek: ist, Simdi: simdi.Unix()}
		k, err := Dogrula(belge, Beklenen{Koken: b.Koken, Alan: b.Alan, YalnizYerel: b.YalnizYerel, Zorunlu: b.Zorunlu}, ist, simdi)
		if err != nil {
			vb.Hata = HataKodu(err)
			if vb.Hata == "" {
				t.Fatalf("%s: kodsuz hata %v", ad, err)
			}
		} else {
			vb.Sonuc = &k
		}
		v.Belgeler = append(v.Belgeler, vb)
	}
	ekle("geçerli yerel", yerel, bk, istAd, t0.Add(30*time.Second))
	ekle("geçerli bağlantı ve AND kimliği", baglanti, bk, istIkisi, t0)
	ekle("Türkçe ve emojili ad", unicode, bk, istAd, t0)
	ekle("uzun ad kırpılır", uzun, bk, istAd, t0)
	ekle("ad paylaşılmadı", adsiz, bk, istAd, t0)

	y, _ := Ayristir(yerel)
	turBaska, _ := belgeImzala(SiteAnahtari(priv, "ornek.com"), `{"alg":"EdDSA","typ":"JWT"}`, y)
	ekle("bicim: başka tür", turBaska, bk, istAd, t0)
	ekle("bicim: iki parça", "a.b", bk, istAd, t0)
	p := strings.Split(yerel, ".")
	yukJSON, _ := base64.RawURLEncoding.DecodeString(p[1])
	degismis := base64.RawURLEncoding.EncodeToString(bytes.Replace(yukJSON, []byte(`"Umut"`), []byte(`"Umat"`), 1))
	ekle("imza: değişmiş yük", p[0]+"."+degismis+"."+p[2], bk, istAd, t0)
	ekle("koken: başka site", yerel, vektorBeklenen{Koken: "https://baska.com", Alan: "ornek.com", Zorunlu: []string{}}, istAd, t0)
	ekle("alan: başka alan", yerel, vektorBeklenen{Koken: "https://ornek.com", Alan: "baska.com", Zorunlu: []string{}}, istAd, t0)
	baskaNonce := istAd
	baskaNonce.Nonce = "YmFza2E"
	ekle("istek: başka nonce", yerel, bk, baskaNonce, t0)
	ekle("saat: süresi geçmiş", yerel, bk, istAd, t0.Add(5*time.Minute))
	ekle("saat: gelecekten", yerel, bk, istAd, t0.Add(-3*time.Minute))
	ekle("kanal: yalnız yerel", baglanti, vektorBeklenen{Koken: "https://ornek.com", Alan: "ornek.com", YalnizYerel: true, Zorunlu: []string{}}, istIkisi, t0)
	ekle("eksik: zorunlu ad", adsiz, vektorBeklenen{Koken: "https://ornek.com", Alan: "ornek.com", Zorunlu: []string{IstenenAd}}, istAd, t0)
	yb, _ := Ayristir(baglanti)
	yb.AndKanit = KanitUret(priv, "baska.com", yb.Sub)
	kotuKanit, _ := belgeImzala(SiteAnahtari(priv, "ornek.com"), baslikVarsayilan, yb)
	ekle("kanit: başka alanın kanıtı", kotuKanit, bk, istIkisi, t0)

	for _, p := range []string{peer, "12D3KooWGzBBy3Bq7Bz7Mc5bVuMd8ftxcnxxCa4VvkWU1LNZ2A3s", "QmYyQSo1c1Ym7orWxLYvCrM2EmxFTANf8wXmmE7DWjhx5N", "12D3KooW0OIl", ""} {
		var h *string
		if pub, err := PeerAnahtari(p); err == nil {
			s := hex.EncodeToString(pub)
			h = &s
		}
		v.PeerIDler = append(v.PeerIDler, struct {
			PeerID         string  `json:"peer_id"`
			AcikAnahtarHex *string `json:"acik_anahtar_hex"`
		}{p, h})
	}
	for _, g := range []string{"k7q4 m2xd", "K7Q4-M2XD", "O0I1-L000", "K7Q4-M2X", "K7Q4-M2XU", ""} {
		var n *string
		if s, ok := KodNormalize(g); ok {
			n = &s
		}
		v.Kodlar = append(v.Kodlar, struct {
			Girdi  string  `json:"girdi"`
			Normal *string `json:"normal"`
		}{g, n})
	}
	return v
}

func vektorJSON(t *testing.T, v vektorDosyasi) []byte {
	t.Helper()
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	if err := e.Encode(v); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestVektor: dosyadaki vektörler bu paketin ürettiğiyle birebir aynıdır ve
// her belge kaydedilen sonucu ya da hata kodunu verir.
func TestVektor(t *testing.T) {
	uretilen := vektorleriUret(t)
	if *vektorGuncelle {
		if err := os.MkdirAll(filepath.Dir(vektorYolu), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(vektorYolu, vektorJSON(t, uretilen), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	veri, err := os.ReadFile(vektorYolu)
	if err != nil {
		t.Fatalf("%v (önce: go test ./giris/ -run Vektor -guncelle)", err)
	}
	if !bytes.Equal(bytes.ReplaceAll(veri, []byte("\r\n"), []byte("\n")), vektorJSON(t, uretilen)) {
		t.Fatal("testdata/vektorler.json bu paketin ürettiğinden farklı (protokol değiştiyse -guncelle ile yeniden üret)")
	}
	var v vektorDosyasi
	if err := json.Unmarshal(veri, &v); err != nil {
		t.Fatal(err)
	}
	tohum, _ := hex.DecodeString(v.KimlikTohumuHex)
	priv := ed25519.NewKeyFromSeed(tohum)
	for _, u := range v.Uretim {
		b, err := BelgeUret(priv, v.PeerID, u.Ad, u.Istek, u.Kanal, Paylasim{Ad: u.Paylasim.Ad, AndKimligi: u.Paylasim.AndKimligi}, time.Unix(u.Simdi, 0))
		if err != nil || b != u.Belge {
			t.Errorf("üretim yeniden üretilmedi: %v", err)
		}
	}
	for _, b := range v.Belgeler {
		k, err := Dogrula(b.Belge, Beklenen{Koken: b.Beklenen.Koken, Alan: b.Beklenen.Alan, YalnizYerel: b.Beklenen.YalnizYerel, Zorunlu: b.Beklenen.Zorunlu}, b.Istek, time.Unix(b.Simdi, 0))
		if HataKodu(err) != b.Hata || (b.Sonuc != nil && k != *b.Sonuc) {
			t.Errorf("%s: %+v %v, beklenen %+v %q", b.Ad, k, err, b.Sonuc, b.Hata)
		}
	}
	kodlar := map[string]bool{}
	for _, b := range v.Belgeler {
		kodlar[b.Hata] = true
	}
	for _, h := range hataKodlari {
		if !kodlar[h.kod] {
			t.Errorf("%s hata kodu için vektör yok", h.kod)
		}
	}
}
