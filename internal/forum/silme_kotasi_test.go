package forum

// silme_kotasi_test.go — zaten bilinen bir silmenin yeniden gelmesi
// (eşitleme her turda bütün silme kayıtlarını yeniden gönderir; gossip aynı
// iletiyi tekrar getirebilir) yazarın saatlik silme kotasından düşmez.
//
// Eskiden düşüyordu: aynı hesabı kullanan telefon ve bilgisayar birkaç
// saniyede bir eşitlendiği için 3-4 eski silme 40 saniyede 20'lik kotayı
// dolduruyor, sonra öbür cihazda yapılan yeni silme reddediliyordu (konu
// silen cihazdan kalkıyor, diğerinde kalıyordu). Ağdan gelen yolda red
// ayrıca ihlal sayılıp kullanıcının kendi anahtarını susturabiliyordu.

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
)

type silmeYazari struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
	key  string
}

func yeniSilmeYazari(t *testing.T) silmeYazari {
	pub, priv := genPostKey(t)
	return silmeYazari{pub: pub, priv: priv, key: hex.EncodeToString(pub)}
}

// konuVeSilme, yazarın imzaladığı bir konu ile onun silme kaydını (JSON) üretir.
func (y silmeYazari) konuVeSilme(t *testing.T, n int) (*Post, string) {
	t.Helper()
	p := newSignedPost(y.priv, y.pub, "Go", fmt.Sprintf("Konu %d", n), fmt.Sprintf("İçerik %d", n))
	d := newSignedDelete(t, y.priv, y.key, p.ID)
	js, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return p, string(js)
}

// yeniSilmeUygulanir, yazarın yeni bir konusunun ağdan gelen silmesinin hâlâ
// uygulandığını doğrular.
func yeniSilmeUygulanir(t *testing.T, f *Forum, y silmeYazari) {
	t.Helper()
	p, _ := y.konuVeSilme(t, 999)
	f.storePost(p)
	d := newSignedDelete(t, y.priv, y.key, p.ID)
	f.handleMessage(envJSON(t, envelope{Type: "delete", Delete: d}))
	if f.PostByID(p.ID) != nil {
		t.Fatal("tekrarlanan eski silmelerden sonra yeni silme reddedildi (kota eski silmelerle dolmuş)")
	}
	if f.rl.muted(y.key) {
		t.Fatal("yazar kendi silmelerinin tekrarı yüzünden susturuldu")
	}
}

func TestSilmeKotasi_EsitlemeTekrariTuketmez(t *testing.T) {
	f := newTestForum(t)
	y := yeniSilmeYazari(t)
	var silmeler []string
	for i := 0; i < 4; i++ {
		p, s := y.konuVeSilme(t, i)
		f.storePost(p)
		silmeler = append(silmeler, s)
	}
	// Aynı hesabın iki cihazı arasındaki eşitleme turları: her turda iki
	// yönde de bütün silme kayıtları yeniden gelir.
	for tur := 0; tur < 10; tur++ {
		f.senkronYanitiUygula(syncResponse{Tombstones: silmeler})
		f.senkronYanitiHazirla(syncRequest{Tombstones: silmeler}, 0)
	}
	for i := 0; i < 4; i++ {
		var d DeleteMsg
		_ = json.Unmarshal([]byte(silmeler[i]), &d)
		if f.PostByID(d.PostID) != nil {
			t.Fatalf("eşitlemeyle gelen silme uygulanmadı: %s", d.PostID)
		}
	}
	yeniSilmeUygulanir(t, f, y)
}

func TestSilmeKotasi_GossipTekrariTuketmez(t *testing.T) {
	f := newTestForum(t)
	y := yeniSilmeYazari(t)
	p, _ := y.konuVeSilme(t, 1)
	f.storePost(p)
	d := newSignedDelete(t, y.priv, y.key, p.ID)
	for i := 0; i < 25; i++ {
		f.handleMessage(envJSON(t, envelope{Type: "delete", Delete: d}))
	}
	yeniSilmeUygulanir(t, f, y)
}

// Henüz gelmemiş konular için bekleyen silmelerin tekrarı da kotayı tüketmez.
func TestSilmeKotasi_BekleyenSilmeTekrariTuketmez(t *testing.T) {
	f := newTestForum(t)
	y := yeniSilmeYazari(t)
	var silmeler []string
	for i := 0; i < 4; i++ {
		_, s := y.konuVeSilme(t, i) // konu bu düğüme hiç gelmedi
		silmeler = append(silmeler, s)
	}
	for tur := 0; tur < 10; tur++ {
		f.senkronYanitiUygula(syncResponse{Tombstones: silmeler})
	}
	yeniSilmeUygulanir(t, f, y)
}

// TestSilmeKotasi_EsCihazSikEsitleme, kullanıcının yaşadığı durumun uçtan
// uca hâli: aynı kimlikli PC ve telefon gerçek eş cihaz eşitlemesiyle (TCP)
// defalarca eşitlenir; sonra iki yönde de yeni bir silme diğer cihaza geçer.
func TestSilmeKotasi_EsCihazSikEsitleme(t *testing.T) {
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	pc, err := New(id, nil, filepath.Join(t.TempDir(), "pc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	telefon, err := New(id, nil, filepath.Join(t.TempDir(), "tel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer telefon.Close()
	esPC, err := pc.EsCihazSenkronBaslat(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer esPC.Close()
	esTel, err := telefon.EsCihazSenkronBaslat(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer esTel.Close()
	telAdres := fmt.Sprintf("127.0.0.1:%d", esTel.Port())
	esitle := func() {
		t.Helper()
		if err := esPC.Senkronla(ctx, telAdres); err != nil {
			t.Fatalf("eşitleme: %v", err)
		}
	}

	// Telefonda birkaç deneme konusu açılıp silinir.
	for i := 0; i < 4; i++ {
		p, err := telefon.CreatePost(ctx, "General", fmt.Sprintf("Deneme %d", i), "silinecek")
		if err != nil {
			t.Fatal(err)
		}
		esitle()
		if err := telefon.DeleteOwnPost(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
	}
	// İki cihaz açık kaldıkça birkaç saniyede bir eşitlenir.
	for i := 0; i < 10; i++ {
		esitle()
	}

	pPC, err := pc.CreatePost(ctx, "General", "PC'den silinecek", "metin")
	if err != nil {
		t.Fatal(err)
	}
	pTel, err := telefon.CreatePost(ctx, "General", "Telefondan silinecek", "metin")
	if err != nil {
		t.Fatal(err)
	}
	esitle()
	if telefon.PostByID(pPC.ID) == nil || pc.PostByID(pTel.ID) == nil {
		t.Fatal("kurulum: yeni konular karşı cihaza geçmedi")
	}
	if err := pc.DeleteOwnPost(ctx, pPC.ID); err != nil {
		t.Fatal(err)
	}
	if err := telefon.DeleteOwnPost(ctx, pTel.ID); err != nil {
		t.Fatal(err)
	}
	esitle()
	if telefon.PostByID(pPC.ID) != nil {
		t.Error("PC'de silinen konu telefonda kaldı")
	}
	if pc.PostByID(pTel.ID) != nil {
		t.Error("telefonda silinen konu PC'de kaldı")
	}
}

// TestSilmeKotasi_KendiHesabimKotayaTakilmaz: kendi kimliğinle imzalı silme
// yalnızca kendi cihazlarından gelebilir; kota (ör. eski hatanın diske
// yazdığı dolu kota ya da yoğun deneme) onu durdurmaz. Kullanıcının
// cihazlarında kota 18:21'de eski silmelerin tekrarıyla dolmuştu ve bir saat
// boyunca öbür cihazdaki silmeler reddedildi.
func TestSilmeKotasi_KendiHesabimKotayaTakilmaz(t *testing.T) {
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	pc, err := New(id, nil, filepath.Join(t.TempDir(), "pc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	telefon, err := New(id, nil, filepath.Join(t.TempDir(), "tel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer telefon.Close()
	esPC, err := pc.EsCihazSenkronBaslat(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer esPC.Close()
	esTel, err := telefon.EsCihazSenkronBaslat(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer esTel.Close()
	telAdres := fmt.Sprintf("127.0.0.1:%d", esTel.Port())
	esitle := func() {
		t.Helper()
		if err := esPC.Senkronla(ctx, telAdres); err != nil {
			t.Fatalf("eşitleme: %v", err)
		}
	}

	benim := hex.EncodeToString(id.PublicKey())
	for _, f := range []*Forum{pc, telefon} {
		for i := 0; i < rlMaxDeletes; i++ {
			f.rl.allowDelete(benim) // diskten yüklenen dolu kota
		}
	}
	pPC, err := pc.CreatePost(ctx, "General", "PC'de açılıp silinecek", "metin")
	if err != nil {
		t.Fatal(err)
	}
	pTel, err := telefon.CreatePost(ctx, "General", "Telefonda açılıp silinecek", "metin")
	if err != nil {
		t.Fatal(err)
	}
	esitle()
	if err := pc.DeleteOwnPost(ctx, pPC.ID); err != nil {
		t.Fatal(err)
	}
	if err := telefon.DeleteOwnPost(ctx, pTel.ID); err != nil {
		t.Fatal(err)
	}
	esitle()
	if telefon.PostByID(pPC.ID) != nil {
		t.Error("PC'de silinen konu telefonda kaldı (kota kendi silmeni durdurdu)")
	}
	if pc.PostByID(pTel.ID) != nil {
		t.Error("telefonda silinen konu PC'de kaldı (kota kendi silmeni durdurdu)")
	}

	// Ağdan (gossip) gelen kendi silmen de kotaya takılmaz.
	ben := silmeYazari{pub: id.PublicKey(), priv: id.PrivateKey(), key: benim}
	p3, _ := ben.konuVeSilme(t, 3)
	pc.storePost(p3)
	d := newSignedDelete(t, ben.priv, benim, p3.ID)
	pc.handleMessage(envJSON(t, envelope{Type: "delete", Delete: d}))
	if pc.PostByID(p3.ID) != nil {
		t.Error("ağdan gelen kendi silmen kotaya takıldı")
	}
}

// Kota, başkalarının hedefi bu düğümde OLMAYAN yeni silmeleri için hâlâ
// geçerli: saatte 20'den fazlası bekletilmez, böylece görülmemiş konu
// kimlikleri için sınırsız bekleyen silme yığılamaz. (Bu düğümdeki bir
// konunun kendi yazarınca silinmesi kotaya sayılmaz; bkz. silmeKotasiIzin
// ve yeni_dugum_silme_test.go.)
func TestSilmeKotasi_YeniSilmelerHalaSinirli(t *testing.T) {
	f := newTestForum(t)
	y := yeniSilmeYazari(t)
	var konular []*Post
	for i := 0; i <= rlMaxDeletes; i++ {
		p, _ := y.konuVeSilme(t, i) // konu bu düğüme henüz gelmedi
		d := newSignedDelete(t, y.priv, y.key, p.ID)
		f.handleMessage(envJSON(t, envelope{Type: "delete", Delete: d}))
		konular = append(konular, p)
	}
	// Kota içindeki silmeler bekletilir: konu sonradan gelince saklanmaz.
	f.storePost(konular[0])
	if f.PostByID(konular[0].ID) != nil {
		t.Fatal("kota içindeki bekleyen silme, konu gelince uygulanmalıydı")
	}
	// Kotayı aşan silme bekletilmez: konu sonradan gelince saklanır.
	sonuncu := konular[rlMaxDeletes]
	f.storePost(sonuncu)
	if f.PostByID(sonuncu.ID) == nil {
		t.Fatalf("%d. farklı silme kotayı aşmalı ve bekletilmemeliydi", rlMaxDeletes+1)
	}
}
