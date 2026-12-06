package esle

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"net"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

var testPaketi = Paket{Kimlik: []byte("sifreli-kimlik-baytlari"), Ad: "Umut", KisaKimlik: "12D3KooW…abc", Gonderen: "MASAUSTU"}

// testSunucusu, yalnızca 127.0.0.1'i dinleyen (güvenlik duvarı sormasın),
// UDP keşfi kapalı bir oturum açar.
func testSunucusu(t *testing.T, ayar SunucuAyar) *Sunucu {
	t.Helper()
	if ayar.Dinle == "" {
		ayar.Dinle = "127.0.0.1"
	}
	if ayar.UDPPort == 0 {
		ayar.UDPPort = -1
	}
	if ayar.CihazAdi == "" {
		ayar.CihazAdi = "MASAUSTU"
	}
	if ayar.Paket == nil {
		ayar.Paket = func() (Paket, error) { return testPaketi, nil }
	}
	s, err := Baslat(context.Background(), ayar)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Kapat)
	return s
}

func adresi(s *Sunucu) string { return "127.0.0.1:" + strconv.Itoa(s.Port()) }

// olayBekle, sunucudan koşula uyan ilk olayı bekler.
func olayBekle(t *testing.T, s *Sunucu, uyar func(Olay) bool) Olay {
	t.Helper()
	zaman := time.After(5 * time.Second)
	for {
		select {
		case o, ok := <-s.Olaylar():
			if !ok {
				t.Fatal("olay kanalı beklenen olaydan önce kapandı")
			}
			if uyar(o) {
				return o
			}
		case <-zaman:
			t.Fatal("olay gelmedi")
		}
	}
}

func istekOlayi(o Olay) bool { return o.Istek != nil }

func TestUctanUca(t *testing.T) {
	s := testSunucusu(t, SunucuAyar{})
	ctx := context.Background()
	b, err := Baglan(ctx, adresi(s), "Pixel 8")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Kapat()
	if len(b.Kod) != 6 {
		t.Fatalf("kod 6 hane olmalı: %q", b.Kod)
	}
	ist := olayBekle(t, s, istekOlayi).Istek
	if ist.CihazAdi != "Pixel 8" || ist.Kod != b.Kod {
		t.Fatalf("istek = %+v, istemci kodu %s", ist, b.Kod)
	}
	if err := s.Karar(ist.ID, true); err != nil {
		t.Fatal(err)
	}
	p, err := b.Bekle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(p.Kimlik, testPaketi.Kimlik) || p.Ad != "Umut" || p.KisaKimlik != testPaketi.KisaKimlik || p.Gonderen != "MASAUSTU" {
		t.Fatalf("paket = %+v", p)
	}
	if err := b.Tamam(); err != nil {
		t.Fatal(err)
	}
	if o := olayBekle(t, s, func(o Olay) bool { return o.Tamam != "" }); o.Tamam != "Pixel 8" {
		t.Fatalf("tamam olayı = %+v", o)
	}
	olayBekle(t, s, func(o Olay) bool { return o.Bitti })
	if _, err := Baglan(ctx, adresi(s), "ikinci"); err == nil {
		t.Fatal("başarılı bağlamadan sonra oturum kapanmalı")
	}
}

func TestRetPaketGondermez(t *testing.T) {
	var cagri atomic.Int32
	s := testSunucusu(t, SunucuAyar{Paket: func() (Paket, error) { cagri.Add(1); return testPaketi, nil }})
	ctx := context.Background()
	b, err := Baglan(ctx, adresi(s), "Telefon")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Kapat()
	ist := olayBekle(t, s, istekOlayi).Istek
	if err := s.Karar(ist.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Bekle(ctx); !errors.Is(err, ErrReddedildi) {
		t.Fatalf("Bekle = %v, beklenen ErrReddedildi", err)
	}
	if cagri.Load() != 0 {
		t.Fatal("reddedilince paket hazırlanmamalı")
	}
	olayBekle(t, s, func(o Olay) bool { return o.Bitti })
	if _, err := Baglan(ctx, adresi(s), "yeniden"); err == nil {
		t.Fatal("ret oturumu kapatmalı")
	}
}

// TestOrtadakiVekil: iki tarafla ayrı ayrı anahtar değiştiren bir vekil
// (ortadaki saldırgan) varken iki ekrandaki kodlar farklı olmalı.
func TestOrtadakiVekil(t *testing.T) {
	s := testSunucusu(t, SunucuAyar{})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		// İstemciye sunucuymuş gibi davran...
		m, err := merhabaOku(c)
		if err != nil {
			return
		}
		k1, _, err := sunucuEl(c, m)
		if err != nil {
			return
		}
		var ad adMesaji
		if k1.oku(&ad) != nil {
			return
		}
		// ...gerçek sunucuya istemciymiş gibi bağlan.
		u, err := net.Dial("tcp", adresi(s))
		if err != nil {
			return
		}
		defer u.Close()
		k2, _, err := istemciEl(u)
		if err != nil {
			return
		}
		_ = k2.yaz(ad)
		time.Sleep(2 * time.Second)
	}()
	b, err := Baglan(context.Background(), ln.Addr().String(), "Telefon")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Kapat()
	ist := olayBekle(t, s, istekOlayi).Istek
	if ist.Kod == b.Kod {
		t.Fatalf("vekil varken kodlar aynı çıktı: %s", b.Kod)
	}
}

func TestOturumSuresiDolar(t *testing.T) {
	s := testSunucusu(t, SunucuAyar{Sure: 300 * time.Millisecond})
	port := s.Port()
	olayBekle(t, s, func(o Olay) bool { return o.Bitti })
	if c, err := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(port), time.Second); err == nil {
		c.Close()
		t.Fatal("süre dolunca port kapanmalı")
	}
}

func TestKapatSonrasiBaglanilmaz(t *testing.T) {
	s := testSunucusu(t, SunucuAyar{})
	s.Kapat()
	if _, err := Baglan(context.Background(), adresi(s), "Telefon"); err == nil {
		t.Fatal("Kapat'tan sonra bağlanılmamalı")
	}
}

func TestIkinciIstekMesgul(t *testing.T) {
	s := testSunucusu(t, SunucuAyar{})
	ctx := context.Background()
	b1, err := Baglan(ctx, adresi(s), "Bir")
	if err != nil {
		t.Fatal(err)
	}
	defer b1.Kapat()
	olayBekle(t, s, istekOlayi)
	if _, err := Baglan(ctx, adresi(s), "Iki"); !errors.Is(err, ErrMesgul) {
		t.Fatalf("ikinci istek = %v, beklenen ErrMesgul", err)
	}
}

func TestBaglantiKopunca(t *testing.T) {
	s := testSunucusu(t, SunucuAyar{})
	b, err := Baglan(context.Background(), adresi(s), "Telefon")
	if err != nil {
		t.Fatal(err)
	}
	ist := olayBekle(t, s, istekOlayi).Istek
	b.Kapat()
	if o := olayBekle(t, s, func(o Olay) bool { return o.Iptal != "" }); o.Iptal != ist.ID {
		t.Fatalf("iptal = %+v", o)
	}
	if err := s.Karar(ist.ID, true); err == nil {
		t.Fatal("düşen isteğe karar verilmemeli")
	}
}

func TestBaglantiSiniri(t *testing.T) {
	s := testSunucusu(t, SunucuAyar{})
	ctx := context.Background()
	for i := range azamiBaglanti {
		b, err := Baglan(ctx, adresi(s), "Telefon")
		if err != nil {
			t.Fatalf("%d. bağlantı: %v", i+1, err)
		}
		olayBekle(t, s, istekOlayi)
		b.Kapat()
		olayBekle(t, s, func(o Olay) bool { return o.Iptal != "" })
	}
	if _, err := Baglan(ctx, adresi(s), "Telefon"); !errors.Is(err, ErrSinir) {
		t.Fatalf("sınırdan sonra = %v, beklenen ErrSinir", err)
	}
}

func TestBuyukCerceveReddedilir(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go func() {
		var u [4]byte
		binary.BigEndian.PutUint32(u[:], azamiCerceve+1)
		_, _ = a.Write(u[:])
	}()
	if _, err := cerceveOku(b, azamiCerceve); err == nil {
		t.Fatal("64 KiB üstü çerçeve reddedilmeli")
	}
}

func TestKesif(t *testing.T) {
	ln, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	udpPort := ln.LocalAddr().(*net.UDPAddr).Port
	ln.Close()

	eskiY, eskiD := varsayilanYayinlar, araDinle
	varsayilanYayinlar, araDinle = false, "127.0.0.1:0"
	defer func() { varsayilanYayinlar, araDinle = eskiY, eskiD }()

	s := testSunucusu(t, SunucuAyar{UDPPort: udpPort, CihazAdi: "MASAUSTU"})
	bul := Ara(context.Background(), []string{"127.0.0.1"}, udpPort, 500*time.Millisecond)
	if len(bul) != 1 || bul[0].Ad != "MASAUSTU" || bul[0].Adres != adresi(s) {
		t.Fatalf("bulunanlar = %+v, beklenen MASAUSTU @ %s", bul, adresi(s))
	}
	s.Kapat()
	if bul := Ara(context.Background(), []string{"127.0.0.1"}, udpPort, 300*time.Millisecond); len(bul) != 0 {
		t.Fatalf("oturum kapalıyken bulunmamalı: %+v", bul)
	}
}

func TestKodBicimi(t *testing.T) {
	if k := KodGoster("042917"); k != "042 917" {
		t.Fatalf("KodGoster = %q", k)
	}
}

// TestTaahhutTutmazsa: istemcinin açtığı anahtar, önce gönderdiği taahhütle
// tutmazsa (anahtarını sonradan seçmeye çalışan ortadaki saldırgan) sunucu
// bağlantıyı keser; onay isteği hiç oluşmaz.
func TestTaahhutTutmazsa(t *testing.T) {
	s := testSunucusu(t, SunucuAyar{})
	c, err := net.Dial("tcp", adresi(s))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := merhabaYaz(c, merhaba{P: Protokol, Taahhut: bytes.Repeat([]byte{1}, 32)}); err != nil {
		t.Fatal(err)
	}
	if _, err := merhabaOku(c); err != nil {
		t.Fatal(err)
	}
	if err := merhabaYaz(c, merhaba{P: Protokol, Pub: bytes.Repeat([]byte{9}, 32), Nonce: bytes.Repeat([]byte{2}, 16)}); err != nil {
		t.Fatal(err)
	}
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Read(make([]byte, 1)); err == nil {
		t.Fatal("taahhüt tutmayınca sunucu bağlantıyı kesmeli")
	}
	select {
	case o := <-s.Olaylar():
		if o.Istek != nil {
			t.Fatal("taahhüt tutmayınca istek oluşmamalı")
		}
	default:
	}
}

// TestGelenMetinlerTemizlenir: hesabı veren cihazdan gelen ad, kısa kimlik,
// cihaz adı ve hata metni gösterilmeden ve kaydedilmeden önce denetim
// karakterlerinden (ör. terminal kaçış dizileri) arındırılır ve kısaltılır.
func TestGelenMetinlerTemizlenir(t *testing.T) {
	kotu := Paket{Kimlik: []byte("k"), Ad: "Umut\x1b[2J", KisaKimlik: "12D3\x07Koo", Gonderen: "MASA\x1b]0;x\x07USTU" + string(bytes.Repeat([]byte("A"), 100))}
	s := testSunucusu(t, SunucuAyar{Paket: func() (Paket, error) { return kotu, nil }})
	ctx := context.Background()
	b, err := Baglan(ctx, adresi(s), "Pixel 8")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Kapat()
	ist := olayBekle(t, s, istekOlayi).Istek
	if err := s.Karar(ist.ID, true); err != nil {
		t.Fatal(err)
	}
	p, err := b.Bekle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for ad, v := range map[string]string{"Ad": p.Ad, "KisaKimlik": p.KisaKimlik, "Gonderen": p.Gonderen} {
		for _, r := range v {
			if r < 0x20 || r == 0x7f {
				t.Fatalf("%s denetim karakteri taşıyor: %q", ad, v)
			}
		}
	}
	if p.Ad != "Umut[2J" || len([]rune(p.Gonderen)) > 40 {
		t.Fatalf("paket temizlenmedi: %+v", p)
	}
}
