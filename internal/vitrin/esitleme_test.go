package vitrin

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/hizsiniri"
	"github.com/lucian95511/and/internal/storage"
)

func imzaliKayit(id *stdcrypto.Identity, ad string, degistir func(*Kayit)) Kayit {
	k := Kayit{
		Ad: ad, Etiket: "Uygulama", Surum: "1.0.0",
		IndirmeURL: "https://example.com/" + ad + ".and", SHA256: testHash(ad),
		Yayinci: hex.EncodeToString(id.PublicKey()), Guncellendi: time.Now().UTC(),
	}
	if degistir != nil {
		degistir(&k)
	}
	k.Imza = hex.EncodeToString(ed25519.Sign(id.PrivateKey(), vitrinImzaVerisi(k)))
	return k
}

func testKimligi(t *testing.T) *stdcrypto.Identity {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// TestVitrin_BilinmeyenIzinliKayitBozulmadanSaklanir: yeni bir sürümün izinini
// taşıyan kaydı eski bir düğüm de saklar ve öbürlerine verir. Bilinmeyen
// alanlar ayıklanmış hali saklansaydı imzası artık tutmaz, kayıt yeniden
// başlatınca kaybolur ve verdiği eşlerce reddedilirdi.
func TestVitrin_BilinmeyenIzinliKayitBozulmadanSaklanir(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "and.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	id := testKimligi(t)
	m, err := Yeni(testKimligi(t), nil, nil, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	k := imzaliKayit(id, "gelecek", func(k *Kayit) {
		k.Izinler = []string{"p2p", "gelecekten_izin"}
		k.Kategori = "gelecekten_kategori"
	})
	if !m.kabulEt(&k, true) {
		t.Fatal("kayıt kabul edilmeli")
	}
	verilen := m.tumKayitlar()
	if len(verilen) != 1 || Dogrula(&verilen[0], time.Now()) != nil {
		t.Fatalf("öbür eşlere verilen kaydın imzası tutmalı: %+v", verilen)
	}
	m2, err := Yeni(testKimligi(t), nil, nil, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, mag := range []*Magaza{m, m2} {
		l := mag.Listele("")
		if len(l) != 1 || len(l[0].Izinler) != 1 || l[0].Izinler[0] != "p2p" || l[0].Kategori == "gelecekten_kategori" {
			t.Fatalf("listede yalnızca bilinen izin ve kategori görünmeli: %+v", l)
		}
		if b, ok := mag.Bul(k.Yayinci, "gelecek"); !ok || len(b.Izinler) != 1 {
			t.Fatalf("Bul da yalnızca bilinen izinleri dönmeli: %+v", b)
		}
	}
}

// TestVitrin_SinirsizAlanlarReddedilir: kaldırma kaydının adresi ve her kaydın
// kategorisi de sınırlıdır; yoksa megabaytlarca veri her düğümde saklanırdı.
func TestVitrin_SinirsizAlanlarReddedilir(t *testing.T) {
	m, _ := Yeni(testKimligi(t), nil, nil, nil, nil)
	uzun := strings.Repeat("a", 50_000)
	for ad, degistir := range map[string]func(*Kayit){
		"kaldirma_adresi": func(k *Kayit) { k.Kaldirildi, k.IndirmeURL = true, uzun },
		"kaldirma_ozeti":  func(k *Kayit) { k.Kaldirildi, k.SHA256 = true, uzun },
		"kategori":        func(k *Kayit) { k.Kategori = uzun },
	} {
		k := imzaliKayit(testKimligi(t), ad, degistir)
		if m.kabulEt(&k, true) {
			t.Errorf("%s: çok uzun alan reddedilmeli", ad)
		}
	}
	k := imzaliKayit(testKimligi(t), "kaldirilan", func(k *Kayit) { k.Kaldirildi = true })
	if !m.kabulEt(&k, true) {
		t.Fatal("sıradan kaldırma kaydı kabul edilmeli")
	}
}

func bagliMagazalar(t *testing.T) (context.Context, *Magaza, *Magaza) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	var ms []*Magaza
	for range 2 {
		h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = h.Close() })
		m, err := Yeni(testKimligi(t), nil, h, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		ms = append(ms, m)
	}
	if err := ms[1].host.Connect(ctx, peer.AddrInfo{ID: ms[0].host.ID(), Addrs: ms[0].host.Addrs()}); err != nil {
		t.Fatal(err)
	}
	return ctx, ms[0], ms[1]
}

// TestVitrin_EsitlemeAyniYayincininButunKayitlariniAlir: yayıncı başına canlı
// yayın aralığı, eşitlemede art arda gelen kayıtlara uygulanmaz. Eskiden bir
// eşitlemede her yayıncının yalnızca bir uygulaması alınıyordu.
func TestVitrin_EsitlemeAyniYayincininButunKayitlariniAlir(t *testing.T) {
	ctx, m1, m2 := bagliMagazalar(t)
	for i := range 5 {
		if _, err := m1.Yayinla(ctx, Girdi{Ad: fmt.Sprintf("app_%d", i), Etiket: "App", Surum: "1.0.0",
			IndirmeURL: "https://example.com/a.and", SHA256: testHash("a")}); err != nil {
			t.Fatal(err)
		}
	}
	if err := m2.EsleSenkronla(ctx, m1.host.ID()); err != nil {
		t.Fatal(err)
	}
	if n := len(m2.Listele("")); n != 5 {
		t.Fatalf("yayıncının 5 uygulaması da gelmeli, %d geldi", n)
	}
}

// TestVitrin_EsitlemeYanitiSinirda: alıcı en çok enFazlaAkisBayt okur; uzun
// kayıtlar yanıtı bu sınırın üstüne çıkarıp eşitlemeyi bozamamalı.
func TestVitrin_EsitlemeYanitiSinirda(t *testing.T) {
	ctx, m1, m2 := bagliMagazalar(t)
	toplam := 0
	for range 20 {
		id := testKimligi(t)
		for i := range 25 {
			k := imzaliKayit(id, fmt.Sprintf("app_%d", i), func(k *Kayit) {
				k.Aciklama = strings.Repeat("<", enFazlaAciklama)
				k.Etiket = strings.Repeat("<", enFazlaEtiket)
				k.IndirmeURL = "https://example.com/?" + strings.Repeat("&", enFazlaURLBayt-30)
			})
			b, _ := json.Marshal(k)
			toplam += len(b)
			m1.kayitlar[k.Anahtar()] = &k
		}
	}
	if toplam <= enFazlaAkisBayt {
		t.Fatalf("kurulum: kayıtlar sınırı aşmalı (%d bayt)", toplam)
	}
	if err := m2.EsleSenkronla(ctx, m1.host.ID()); err != nil {
		t.Fatalf("eşitleme çalışmalı: %v", err)
	}
	if n := len(m2.Listele("")); n < 100 {
		t.Fatalf("sığan kayıtlar gelmeli, %d geldi", n)
	}
}

// TestVitrin_EsitlemeEsBasinaSinir: hakkı biten eşin isteği yanıtsız kapanır.
func TestVitrin_EsitlemeEsBasinaSinir(t *testing.T) {
	ctx, m1, m2 := bagliMagazalar(t)
	m1.esitlemeSinir = hizsiniri.YeniKova(2, time.Hour)
	for i := range 2 {
		if err := m2.EsleSenkronla(ctx, m1.host.ID()); err != nil {
			t.Fatalf("%d. eşitleme pay içinde: %v", i+1, err)
		}
	}
	if err := m2.EsleSenkronla(ctx, m1.host.ID()); err == nil {
		t.Fatal("payı biten eşin isteği reddedilmeli")
	}
}
