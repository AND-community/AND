package bildirim

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestEkleVeListele(t *testing.T) {
	m := Yeni("")
	t0 := time.Date(2026, 12, 2, 18, 0, 0, 0, time.UTC)
	m.simdi = func() time.Time { return t0 }

	if _, _, err := m.Ekle(Girdi{Baslik: "   "}); !errors.Is(err, ErrBaslikGerekli) {
		t.Fatalf("boş başlık reddedilmeli: %v", err)
	}

	b1, goster, err := m.Ekle(Girdi{
		Kaynak:       "ozel_chat",
		KaynakEtiket: "Özel Chat",
		Baslik:       "Yeni mesaj\x1b[31m",
		Metin:        "Merhaba!",
		Tur:          "success",
		Hedef:        "peer:12D3KooW",
	})
	if err != nil {
		t.Fatalf("ekle: %v", err)
	}
	if !goster {
		t.Fatal("varsayılan olarak bildirim gösterilmeli")
	}
	if b1.Tur != TurIyi {
		t.Fatalf("tür normalize edilmedi: %q", b1.Tur)
	}
	if strings.Contains(b1.Baslik, "\x1b") {
		t.Fatalf("kaçış dizisi temizlenmedi: %q", b1.Baslik)
	}

	m.simdi = func() time.Time { return t0.Add(time.Minute) }
	b2, _, err := m.Ekle(Girdi{Baslik: "İkinci bildirim"})
	if err != nil {
		t.Fatalf("ekle 2: %v", err)
	}
	if b2.Kaynak != KaynakAND {
		t.Fatalf("boş kaynak %q olmalı, gelen: %q", KaynakAND, b2.Kaynak)
	}

	liste := m.Listele(Filtre{})
	if len(liste) != 2 || liste[0].ID != b2.ID || liste[1].ID != b1.ID {
		t.Fatalf("en yeni başta olmalı: %+v", liste)
	}
	if m.OkunmamisSayisi() != 2 {
		t.Fatalf("okunmamış sayısı 2 olmalı: %d", m.OkunmamisSayisi())
	}
}

func TestGrupBirlestirme(t *testing.T) {
	m := Yeni("")
	b1, _, err := m.Ekle(Girdi{Kaynak: "ozel_chat", Baslik: "Ali", Metin: "Selam", Grup: "dm:ali"})
	if err != nil {
		t.Fatal(err)
	}
	b2, _, err := m.Ekle(Girdi{Kaynak: "ozel_chat", Baslik: "Ali", Metin: "Nasılsın?", Grup: "dm:ali"})
	if err != nil {
		t.Fatal(err)
	}
	if b1.ID != b2.ID {
		t.Fatalf("aynı gruptaki okunmamış bildirim birleşmeliydi: %q != %q", b1.ID, b2.ID)
	}
	if b2.Sayac != 2 || b2.Metin != "Nasılsın?" {
		t.Fatalf("beklenen sayac=2, metin='Nasılsın?', gelen: %+v", b2)
	}

	// Okundu işaretlendikten sonra aynı grup yeni bir bildirim açar.
	if !m.OkunduIsaretle(b1.ID, "ozel_chat") {
		t.Fatal("okundu işaretlenemedi")
	}
	b3, _, err := m.Ekle(Girdi{Kaynak: "ozel_chat", Baslik: "Ali", Metin: "Yeni", Grup: "dm:ali"})
	if err != nil {
		t.Fatal(err)
	}
	if b3.ID == b1.ID || b3.Sayac != 1 {
		t.Fatalf("okunmuş grup yerine yeni kayıt açılmalıydı: %+v", b3)
	}
}

func TestKaynakSinirlamasiVeKalicilik(t *testing.T) {
	dir := t.TempDir()
	m := Yeni(dir)

	b, _, err := m.Ekle(Girdi{Kaynak: "hava", Baslik: "Yağmur uyarısı", Grup: "uyari"})
	if err != nil {
		t.Fatal(err)
	}

	// Başka bir kaynak bu bildirimi okundu işaretleyemez ya da silemez.
	if m.OkunduIsaretle(b.ID, "baska") {
		t.Fatal("başka kaynak okundu işaretleyememeli")
	}
	if m.Sil(b.ID, "baska") {
		t.Fatal("başka kaynak silememeli")
	}

	if err := m.RahatsizEtmeAyarla(true); err != nil {
		t.Fatal(err)
	}
	if err := m.KaynakSessizAyarla("hava", true); err != nil {
		t.Fatal(err)
	}
	_, goster, err := m.Ekle(Girdi{Kaynak: "hava", Baslik: "Sessiz bildirim"})
	if err != nil {
		t.Fatal(err)
	}
	if goster {
		t.Fatal("rahatsız etme ve sessiz kaynakta goster false olmalı")
	}

	// Diskten yeniden yükleme.
	m2 := Yeni(dir)
	if len(m2.Listele(Filtre{})) != 2 {
		t.Fatalf("kalıcı bildirimler yüklenmedi: %d", len(m2.Listele(Filtre{})))
	}
	ay := m2.Ayarlar()
	if !ay.RahatsizEtme || !ay.SessizKaynaklar["hava"] {
		t.Fatalf("ayarlar korunmadı: %+v", ay)
	}
}

func TestAboneCanliOlay(t *testing.T) {
	m := Yeni("")
	ch, birak := m.Abone()
	defer birak()

	b, _, err := m.Ekle(Girdi{Kaynak: "forum", Baslik: "Yeni yanıt"})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case o := <-ch:
		if o.Tur != OlayEklendi || o.Bildirim == nil || o.Bildirim.ID != b.ID || o.Okunmamis != 1 {
			t.Fatalf("beklenmeyen olay: %+v", o)
		}
	case <-time.After(time.Second):
		t.Fatal("abone olayı gelmedi")
	}

	m.HepsiniOkunduIsaretle("")
	select {
	case o := <-ch:
		if o.Tur != OlayOkundu || o.Okunmamis != 0 {
			t.Fatalf("okundu olayı yanlış: %+v", o)
		}
	case <-time.After(time.Second):
		t.Fatal("okundu olayı gelmedi")
	}
}

func TestUstSinir(t *testing.T) {
	m := Yeni("")
	for i := range EnCokBildirim + 25 {
		if _, _, err := m.Ekle(Girdi{Baslik: "bildirim", Metin: strings.Repeat("a", i%5)}); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(m.Listele(Filtre{})); n != EnCokBildirim {
		t.Fatalf("üst sınır %d olmalı, gelen: %d", EnCokBildirim, n)
	}
}

func TestSistemBildirimiGonderimVeBastirma(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := Yeni("")
	gelen := make(chan Bildirim, 4)
	m.SistemGondericiAyarla(ctx, func(_ context.Context, b Bildirim) error {
		gelen <- b
		return nil
	})

	// Normal bildirim işletim sistemi göndericisine iletilir.
	b1, _, err := m.Ekle(Girdi{Kaynak: "ozel_chat", KaynakEtiket: "Özel Chat", Baslik: "Elif", Metin: "Selam!"})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case g := <-gelen:
		if g.ID != b1.ID || g.Kaynak != "ozel_chat" {
			t.Fatalf("beklenmeyen sistem bildirimi: %+v", g)
		}
	case <-time.After(time.Second):
		t.Fatal("sistem bildirimi tetiklenmedi")
	}

	// Sistem bildirimleri kapalıyken gönderilmez.
	if err := m.SistemKapaliAyarla(true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Ekle(Girdi{Kaynak: "forum", Baslik: "Kapalıyken gelmemeli"}); err != nil {
		t.Fatal(err)
	}
	select {
	case g := <-gelen:
		t.Fatalf("sistem bildirimleri kapalıyken gönderilmemeliydi: %+v", g)
	case <-time.After(80 * time.Millisecond):
	}

	// Tekrar açılıp kaynak sessize alınırsa o kaynaktan gönderilmez.
	_ = m.SistemKapaliAyarla(false)
	_ = m.KaynakSessizAyarla("hava", true)
	if _, _, err := m.Ekle(Girdi{Kaynak: "hava", Baslik: "Sessiz eklenti"}); err != nil {
		t.Fatal(err)
	}
	select {
	case g := <-gelen:
		t.Fatalf("sessiz eklenti sistem bildirimi göndermemeliydi: %+v", g)
	case <-time.After(80 * time.Millisecond):
	}
}

// TestCanliSistemBildirimi, AND_CANLI_BILDIRIM=1 verildiğinde geçerli işletim
// sisteminin gerçek bildirim merkezine bir test bildirimi gönderir.
func TestCanliSistemBildirimi(t *testing.T) {
	if os.Getenv("AND_CANLI_BILDIRIM") != "1" {
		t.Skip("canlı sistem bildirimi için AND_CANLI_BILDIRIM=1 ayarlayın")
	}
	g := SistemGondericiOlustur(SistemSecenekleri{
		UygulamaAdi: "AND",
		LogoYolu:    os.Getenv("AND_CANLI_LOGO"),
	})
	err := g(context.Background(), Bildirim{
		ID:           "canli-test-discord",
		Kaynak:       "ozel_chat",
		KaynakEtiket: "Özel Chat",
		Baslik:       "Elif",
		Metin:        "Selam! Yeni Discord tarzı AND bildirimi nasıl görünüyor?",
		Tur:          TurBilgi,
		Grup:         "dm:elif",
		Sayac:        1,
		Zaman:        time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("canlı sistem bildirimi başarısız: %v", err)
	}
}

func TestGrupNormalizasyonuVeSistemGondericiDegisimi(t *testing.T) {
	m := Yeni("")
	if _, _, err := m.Ekle(Girdi{Kaynak: "ozel_chat", Baslik: "Ada", Grup: "  dm:peer1  "}); err != nil {
		t.Fatal(err)
	}
	if degisen := m.GrupOkunduIsaretle("ozel_chat", "  dm:peer1  "); degisen != 1 {
		t.Fatalf("boşluklu grup okundu işaretlenemedi: %d", degisen)
	}
	if silinen := m.GrupSil("ozel_chat", "dm:peer1"); silinen != 1 {
		t.Fatalf("normalleştirilmiş grup silinemedi: %d", silinen)
	}

	// İkinci SistemGondericiAyarla çağrısı önceki işçi bağlamını iptal etmeli.
	iptalEdildi := make(chan struct{}, 1)
	m.SistemGondericiAyarla(context.Background(), func(ctx context.Context, _ Bildirim) error {
		<-ctx.Done()
		iptalEdildi <- struct{}{}
		return nil
	})
	if _, _, err := m.Ekle(Girdi{Kaynak: KaynakAND, Baslik: "ilk"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	m.SistemGondericiAyarla(context.Background(), nil)
	select {
	case <-iptalEdildi:
	case <-time.After(time.Second):
		t.Fatal("önceki sistem göndericisi iptal edilmedi")
	}
}

func TestSureliRahatsizEtmeSesOkunmadiVeOkunanlariTemizle(t *testing.T) {
	m := Yeni("")
	simdi := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	m.simdi = func() time.Time { return simdi }

	sessizDurum := make(chan bool, 4)
	m.SistemGondericiAyarla(context.Background(), func(ctx context.Context, _ Bildirim) error {
		sessizDurum <- sistemSessizMi(ctx)
		return nil
	})
	defer m.SistemGondericiAyarla(context.Background(), nil)

	// Süreli rahatsız etme: süre dolana kadar gizler, dolunca kendiliğinden kapanır.
	if err := m.RahatsizEtmeSureliAyarla(30 * time.Minute); err != nil {
		t.Fatal(err)
	}
	if ay := m.Ayarlar(); !ay.RahatsizEtme || ay.RahatsizBitis == nil {
		t.Fatalf("süreli rahatsız etme ayarlanmadı: %+v", ay)
	}
	b1, goster1, err := m.Ekle(Girdi{Kaynak: KaynakAND, Baslik: "Sessizde"})
	if err != nil || goster1 {
		t.Fatalf("süreli rahatsız etmede goster=false olmalı: goster=%v err=%v", goster1, err)
	}
	simdi = simdi.Add(31 * time.Minute)
	if ay := m.Ayarlar(); ay.RahatsizEtme || ay.RahatsizBitis != nil {
		t.Fatalf("süresi dolan rahatsız etme kapanmalıydı: %+v", ay)
	}

	// Ses ayarı işletim sistemi bağlamına (sistemSessizMi) aktarılmalı.
	if err := m.SesKapaliAyarla(true); err != nil {
		t.Fatal(err)
	}
	b2, goster2, err := m.Ekle(Girdi{Kaynak: KaynakAND, Baslik: "Sessiz ses"})
	if err != nil || !goster2 {
		t.Fatalf("goster=true olmalı: %v %v", goster2, err)
	}
	select {
	case s := <-sessizDurum:
		if !s {
			t.Fatal("sesKapali=true iken sistemSessizMi=true bekleniyordu")
		}
	case <-time.After(time.Second):
		t.Fatal("sistem göndericisi çağrılmadı")
	}

	// Okundu / Okunmadı işaretleme ve OkunanlariTemizle.
	if !m.OkunduIsaretle(b1.ID, "") {
		t.Fatal("b1 okundu işaretlenemedi")
	}
	if !m.OkunmadiIsaretle(b1.ID, "") {
		t.Fatal("b1 okunmadı işaretlenemedi")
	}
	if m.OkunmamisSayisi() != 2 {
		t.Fatalf("2 okunmamış olmalı, gelen=%d", m.OkunmamisSayisi())
	}
	if !m.OkunduIsaretle(b2.ID, "") {
		t.Fatal("b2 okundu işaretlenemedi")
	}
	if silinen := m.OkunanlariTemizle(""); silinen != 1 {
		t.Fatalf("1 okunmuş silinmeliydi, gelen=%d", silinen)
	}
	kalan := m.Listele(Filtre{})
	if len(kalan) != 1 || kalan[0].ID != b1.ID {
		t.Fatalf("yalnızca okunmamış b1 kalmalıydı: %+v", kalan)
	}
}
