package kendicihaz

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/lucian95511/and/internal/esle"
	"github.com/lucian95511/and/pluginapi"
)

const deneAlan = "yerel/DeltaX"

func yeniAnahtar(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv
}

func yeniServis(t *testing.T, anahtar ed25519.PrivateKey, ad, platform string) *Servis {
	t.Helper()
	dizin := t.TempDir()
	id, err := KaliciKimlik(filepath.Join(dizin, "cihaz_kimligi"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := Baslat(Ayar{Anahtar: anahtar, Cihaz: Cihaz{ID: id, Ad: ad, Platform: platform}, Dizin: filepath.Join(dizin, "kendi-cihaz"), Dinle: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Kapat)
	return s
}

func (s *Servis) adres() string { return net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Port())) }

// tanistir, a'nın b'yi doğrulamasını bekler (ve b'nin de a'yı kaydettiğini).
func tanistir(t *testing.T, a, b *Servis) {
	t.Helper()
	if err := a.tanis(context.Background(), b.adres()); err != nil {
		t.Fatalf("tanışma: %v", err)
	}
}

func cihazBul(s *Servis, id string) (pluginapi.OwnDevice, bool) {
	_, cihazlar := s.OwnDevices()
	for _, c := range cihazlar {
		if c.ID == id {
			return c, true
		}
	}
	return pluginapi.OwnDevice{}, false
}

func TestKendiCihaz_TanismaIkiYonluKayit(t *testing.T) {
	k := yeniAnahtar(t)
	pc := yeniServis(t, k, "Masaüstü", "windows")
	tel := yeniServis(t, k, "Pixel 8", "android")
	tanistir(t, tel, pc)

	c, ok := cihazBul(tel, pc.benim().ID)
	if !ok || !c.Online || c.Name != "Masaüstü" || c.Platform != "windows" {
		t.Fatalf("telefon bilgisayarı kanıtlanmış ve çevrimiçi görmeli: %+v %v", c, ok)
	}
	c, ok = cihazBul(pc, tel.benim().ID)
	if !ok || !c.Online || c.Name != "Pixel 8" {
		t.Fatalf("bilgisayar gelen bağlantıdan telefonu kaydetmeli: %+v %v", c, ok)
	}
	self, _ := pc.OwnDevices()
	if self.ID != pc.benim().ID || !self.Online {
		t.Fatalf("self: %+v", self)
	}
}

func TestKendiCihaz_IletiAdAlaniYalitilmis(t *testing.T) {
	k := yeniAnahtar(t)
	pc := yeniServis(t, k, "PC", "windows")
	tel := yeniServis(t, k, "Tel", "android")
	tanistir(t, pc, tel)

	yuk := []byte{0, 1, 2, 0xff, 'x'}
	if err := pc.SendOwnDevice(context.Background(), deneAlan, tel.benim().ID, "deltax-cihaz", yuk); err != nil {
		t.Fatalf("gönderim: %v", err)
	}
	m, imlec := tel.PollOwnDevice(deneAlan, 0)
	if len(m) != 1 || imlec != 1 {
		t.Fatalf("bir ileti beklenirdi: %+v imleç %d", m, imlec)
	}
	if !bytes.Equal(m[0].Veri(), yuk) || m[0].Device != pc.benim().ID || m[0].DeviceName != "PC" || m[0].Channel != "deltax-cihaz" || m[0].File != "" {
		t.Fatalf("ileti: %+v", m[0])
	}
	if m2, _ := tel.PollOwnDevice(deneAlan, imlec); len(m2) != 0 {
		t.Fatalf("imleçten sonra yeni ileti olmamalı: %+v", m2)
	}
	if m3, _ := tel.PollOwnDevice("yerel/Baska", 0); len(m3) != 0 {
		t.Fatalf("başka ad alanı iletiyi görmemeli: %+v", m3)
	}
	// Boş cihaz: çevrimiçi hepsi.
	if err := pc.SendOwnDevice(context.Background(), deneAlan, "", "k", []byte("hepsi")); err != nil {
		t.Fatalf("hepsine gönderim: %v", err)
	}
	if m, _ := tel.PollOwnDevice(deneAlan, imlec); len(m) != 1 || string(m[0].Veri()) != "hepsi" {
		t.Fatalf("hepsine gönderilen ileti: %+v", m)
	}
}

func TestKendiCihaz_CihazYoksaHata(t *testing.T) {
	k := yeniAnahtar(t)
	pc := yeniServis(t, k, "PC", "windows")
	if err := pc.SendOwnDevice(context.Background(), deneAlan, "", "k", []byte("x")); !errors.Is(err, pluginapi.ErrKendiCihazYok) {
		t.Fatalf("cihaz yokken ErrKendiCihazYok beklenirdi: %v", err)
	}
	tel := yeniServis(t, k, "Tel", "android")
	tanistir(t, pc, tel)
	if err := pc.SendOwnDevice(context.Background(), deneAlan, "0123456789abcdef0123456789abcdef", "k", []byte("x")); !errors.Is(err, pluginapi.ErrKendiCihazYok) {
		t.Fatalf("bilinmeyen cihaz için ErrKendiCihazYok beklenirdi: %v", err)
	}
	// Çevrimiçi süresi geçince cihaz çevrimdışı sayılır.
	pc.simdi = func() time.Time { return time.Now().Add(cevrimiciSure + time.Second) }
	if err := pc.SendOwnDevice(context.Background(), deneAlan, tel.benim().ID, "k", []byte("x")); !errors.Is(err, pluginapi.ErrKendiCihazYok) {
		t.Fatalf("süresi geçmiş cihaz için ErrKendiCihazYok beklenirdi: %v", err)
	}
	if c, _ := cihazBul(pc, tel.benim().ID); c.Online {
		t.Fatal("süresi geçmiş cihaz çevrimdışı görünmeli")
	}
}

func TestKendiCihaz_Dosya(t *testing.T) {
	k := yeniAnahtar(t)
	pc := yeniServis(t, k, "PC", "linux")
	tel := yeniServis(t, k, "Tel", "android")
	tanistir(t, pc, tel)

	veri := make([]byte, 3*parcaBoyu+1234) // birden çok parça
	_, _ = rand.Read(veri)
	if err := pc.SendOwnDeviceFile(context.Background(), deneAlan, tel.benim().ID, "paket", `..\..\gizli/x.pack`, bytes.NewReader(veri), int64(len(veri))); err != nil {
		t.Fatalf("dosya gönderimi: %v", err)
	}
	m, _ := tel.PollOwnDevice(deneAlan, 0)
	if len(m) != 1 || m[0].File == "" || m[0].FileName != "x.pack" || m[0].Size != int64(len(veri)) || m[0].Channel != "paket" {
		t.Fatalf("dosya kaydı: %+v", m)
	}
	if filepath.Dir(m[0].File) != tel.gelen {
		t.Fatalf("dosya gelen kutusunda olmalı: %s", m[0].File)
	}
	alinan, err := os.ReadFile(m[0].File)
	if err != nil || !bytes.Equal(alinan, veri) {
		t.Fatalf("dosya içeriği tutmuyor (%v)", err)
	}
	if g, _ := os.ReadDir(pc.giden); len(g) != 0 {
		t.Fatalf("gönderenin giden klasörü boşalmalı: %d dosya", len(g))
	}
	// Bildirilen boyut gelenle tutmazsa gönderilmez.
	if err := pc.SendOwnDeviceFile(context.Background(), deneAlan, "", "paket", "a", bytes.NewReader(veri[:10]), 11); err == nil {
		t.Fatal("eksik gelen dosya reddedilmeli")
	}
}

func TestKendiCihaz_GelenKutusuSiniri(t *testing.T) {
	k := yeniAnahtar(t)
	pc := yeniServis(t, k, "PC", "linux")
	tel := yeniServis(t, k, "Tel", "android")
	tanistir(t, pc, tel)
	tel.sinirG = 1000
	veri := bytes.Repeat([]byte{1}, 600)
	if err := pc.SendOwnDeviceFile(context.Background(), deneAlan, "", "p", "a", bytes.NewReader(veri), 600); err != nil {
		t.Fatalf("ilk dosya sığmalı: %v", err)
	}
	if err := pc.SendOwnDeviceFile(context.Background(), deneAlan, "", "p", "b", bytes.NewReader(veri), 600); err == nil {
		t.Fatal("sınırı aşan dosya reddedilmeli")
	}
	if g, _ := os.ReadDir(tel.gelen); len(g) != 1 {
		t.Fatalf("reddedilen dosya gelen kutusunda kalmamalı: %d dosya", len(g))
	}
}

func TestKendiCihaz_KutuTasincaDosyaSilinir(t *testing.T) {
	s := yeniServis(t, yeniAnahtar(t), "PC", "linux")
	ilk := filepath.Join(s.gelen, "gelen-ilk")
	if err := os.WriteFile(ilk, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.kutuyaEkle(deneAlan, pluginapi.OwnDeviceMessage{File: ilk}, nil)
	for range kutuBoyu {
		s.kutuyaEkle(deneAlan, pluginapi.OwnDeviceMessage{Channel: "k"}, nil)
	}
	if _, err := os.Stat(ilk); !os.IsNotExist(err) {
		t.Fatalf("kutudan düşen kaydın dosyası silinmeli: %v", err)
	}
	m, imlec := s.PollOwnDevice(deneAlan, 0)
	if len(m) != kutuBoyu || imlec != kutuBoyu+1 || m[0].Seq != 2 {
		t.Fatalf("kutu %d kayıt, imleç %d, ilk sıra %d", len(m), imlec, m[0].Seq)
	}
	for i := range azamiAlan - 1 {
		s.kutuyaEkle("alan/"+strconv.Itoa(i), pluginapi.OwnDeviceMessage{}, nil)
	}
	if s.kutuyaEkle("alan/fazla", pluginapi.OwnDeviceMessage{}, nil) {
		t.Fatal("ad alanı sınırı aşılmamalı")
	}
}

// Tüm kutulardaki yükler bellek sınırını aşınca, hangi ad alanında olursa
// olsun en eski kayıtlar düşer; yeni gelen her zaman yer bulur.
func TestKendiCihaz_KutuBellekSiniri(t *testing.T) {
	s := yeniServis(t, yeniAnahtar(t), "PC", "linux")
	s.sinirB = 250
	yuk := func(b byte) []byte { return bytes.Repeat([]byte{b}, 100) }
	s.kutuyaEkle("a", pluginapi.OwnDeviceMessage{Channel: "1"}, yuk(1))
	s.kutuyaEkle("b", pluginapi.OwnDeviceMessage{Channel: "2"}, yuk(2))
	s.kutuyaEkle("a", pluginapi.OwnDeviceMessage{Channel: "3"}, yuk(3)) // 300 > 250: "a"nın ilki düşer
	a, _ := s.PollOwnDevice("a", 0)
	b, _ := s.PollOwnDevice("b", 0)
	if len(a) != 1 || a[0].Channel != "3" || len(b) != 1 || b[0].Channel != "2" {
		t.Fatalf("en eski kayıt düşmeli: a=%+v b=%+v", a, b)
	}
	s.kutuyaEkle("a", pluginapi.OwnDeviceMessage{Channel: "4"}, yuk(4)) // en eski artık "b"deki
	b, _ = s.PollOwnDevice("b", 0)
	a, _ = s.PollOwnDevice("a", 0)
	if len(b) != 0 || len(a) != 2 || s.bellek != 200 {
		t.Fatalf("başka ad alanındaki en eski kayıt düşmeli: a=%d b=%d bellek=%d", len(a), len(b), s.bellek)
	}
	if !bytes.Equal(a[1].Veri(), yuk(4)) || a[1].Payload != string(yuk(4)) {
		t.Fatal("yük çekilirken iki biçimde de verilmeli")
	}
}

// Başka bir kimlik ne istemci ne sunucu olarak kabul edilir; listeye girmez
// ve hiçbir istek işlenmez.
func TestKendiCihaz_BaskaKimlikReddedilir(t *testing.T) {
	pc := yeniServis(t, yeniAnahtar(t), "PC", "windows")
	yabanci := yeniServis(t, yeniAnahtar(t), "Yabancı", "linux")

	if err := pc.tanis(context.Background(), yabanci.adres()); !errors.Is(err, ErrKanit) {
		t.Fatalf("başka kimliğe bağlanmak ErrKanit vermeli: %v", err)
	}
	if _, cihazlar := pc.OwnDevices(); len(cihazlar) != 0 {
		t.Fatalf("başka kimlik listeye girmemeli: %+v", cihazlar)
	}
	if _, cihazlar := yabanci.OwnDevices(); len(cihazlar) != 0 {
		t.Fatalf("yabancı da pc'yi kaydetmemeli: %+v", cihazlar)
	}
}

// hamIstemci, servise elle kanıt gönderir ve yanıtı döndürür.
func hamIstemci(t *testing.T, adres string, kanitUret func(bag []byte) kanit) kanitYaniti {
	t.Helper()
	c, err := net.DialTimeout("tcp4", adres, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	k, err := esle.KanalAc(c, Protokol)
	if err != nil {
		t.Fatal(err)
	}
	if err := k.Yaz(kanitUret(k.Bag())); err != nil {
		t.Fatal(err)
	}
	var y kanitYaniti
	if err := k.Oku(&y); err != nil {
		t.Fatal(err)
	}
	return y
}

func TestKendiCihaz_KanitDenetimi(t *testing.T) {
	k := yeniAnahtar(t)
	pc := yeniServis(t, k, "PC", "windows")
	pub := k.Public().(ed25519.PublicKey)
	baska := yeniAnahtar(t)
	cihaz := Cihaz{ID: "0123456789abcdef0123456789abcdef", Ad: "X", Platform: "linux", Port: 1}

	durumlar := map[string]func(bag []byte) kanit{
		// Sunucu rolünün imzası istemci kanıtı yerine geçmez (yansıtma).
		"sunucu rolü imzası": func(bag []byte) kanit {
			return kanit{Anahtar: pub, Imza: ed25519.Sign(k, imzaMetni("sunucu", bag)), Cihaz: cihaz}
		},
		// Başka bir kanalın bağlamı üzerindeki imza geçmez (taşıma).
		"başka kanalın imzası": func([]byte) kanit {
			return kanit{Anahtar: pub, Imza: ed25519.Sign(k, imzaMetni("istemci", make([]byte, 32))), Cihaz: cihaz}
		},
		// Başka protokolün (and-kimlik-v1) etiketiyle imza geçmez.
		"başka protokol etiketi": func(bag []byte) kanit {
			return kanit{Anahtar: pub, Imza: ed25519.Sign(k, append([]byte("and-kimlik-v1 istemci "), bag...)), Cihaz: cihaz}
		},
		// Kendi anahtarıyla imzalayan yabancı, anahtar alanına bizimkini koysa da geçmez.
		"yabancı anahtarla imza": func(bag []byte) kanit {
			return kanit{Anahtar: pub, Imza: ed25519.Sign(baska, imzaMetni("istemci", bag)), Cihaz: cihaz}
		},
		// Geçerli imza ama bu cihazın kendi kimliği: kendine bağlanma.
		"kendi cihaz kimliği": func(bag []byte) kanit {
			kendi := cihaz
			kendi.ID = pc.benim().ID
			return kanit{Anahtar: pub, Imza: ed25519.Sign(k, imzaMetni("istemci", bag)), Cihaz: kendi}
		},
	}
	for ad, uret := range durumlar {
		y := hamIstemci(t, pc.adres(), uret)
		if y.Hata != hataKanit || len(y.Imza) != 0 {
			t.Errorf("%s: reddedilmeli ve sunucu imzası verilmemeli: %+v", ad, y)
		}
	}
	if _, cihazlar := pc.OwnDevices(); len(cihazlar) != 0 {
		t.Fatalf("reddedilen kanıtlar listeye girmemeli: %+v", cihazlar)
	}
	// Doğru kanıt kabul edilir ve sunucu kendi kanıtını verir.
	y := hamIstemci(t, pc.adres(), func(bag []byte) kanit {
		return kanit{Anahtar: pub, Imza: ed25519.Sign(k, imzaMetni("istemci", bag)), Cihaz: cihaz}
	})
	if y.Hata != "" || len(y.Imza) == 0 || y.Cihaz.ID != pc.benim().ID {
		t.Fatalf("doğru kanıt kabul edilmeli: %+v", y)
	}
}

func TestKendiCihaz_GorulduDogrularVeSinirlar(t *testing.T) {
	k := yeniAnahtar(t)
	pc := yeniServis(t, k, "PC", "windows")
	tel := yeniServis(t, k, "Tel", "android")
	pc.Goruldu(tel.adres())
	son := time.Now().Add(5 * time.Second)
	for {
		if c, ok := cihazBul(pc, tel.benim().ID); ok && c.Online {
			break
		}
		if time.Now().After(son) {
			t.Fatal("ilan görülünce cihaz doğrulanmalı")
		}
		time.Sleep(20 * time.Millisecond)
	}
	// Yakın zamanda doğrulanmış adres yeniden denenmez; geçersiz adresler yok sayılır.
	pc.Goruldu(tel.adres())
	pc.Goruldu("telefon:1")
	pc.Goruldu("[::1]:80")
	pc.Goruldu("10.0.0.1:0")
	pc.mu.Lock()
	n := len(pc.denemeler)
	pc.mu.Unlock()
	if n != 1 {
		t.Fatalf("yalnızca ilk geçerli deneme kaydedilmeli: %d", n)
	}
}

func TestKendiCihaz_KaliciKimlik(t *testing.T) {
	dosya := filepath.Join(t.TempDir(), "alt", "cihaz_kimligi")
	a, err := KaliciKimlik(dosya)
	if err != nil || !reCihazID.MatchString(a) {
		t.Fatalf("kimlik üretilmeli: %q %v", a, err)
	}
	b, err := KaliciKimlik(dosya)
	if err != nil || a != b {
		t.Fatalf("kimlik kalıcı olmalı: %q %q %v", a, b, err)
	}
	if err := os.WriteFile(dosya, []byte("bozuk"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := KaliciKimlik(dosya)
	if err != nil || c == a || !reCihazID.MatchString(c) {
		t.Fatalf("bozuk kimlik yenilenmeli: %q %v", c, err)
	}
}

func TestKendiCihaz_BaslangicteKutularBosalir(t *testing.T) {
	dizin := t.TempDir()
	eski := filepath.Join(dizin, "gelen", "gelen-eski")
	if err := os.MkdirAll(filepath.Dir(eski), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(eski, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Baslat(Ayar{Anahtar: yeniAnahtar(t), Cihaz: Cihaz{ID: "0123456789abcdef0123456789abcdef", Ad: "\x00 PC\n", Platform: "Windows!"}, Dizin: dizin, Dinle: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Kapat()
	if _, err := os.Stat(eski); !os.IsNotExist(err) {
		t.Fatal("önceki çalışmadan kalan gelen dosya silinmeli")
	}
	if b := s.benim(); b.Ad != "PC" || b.Platform != "" || b.Port != s.Port() {
		t.Fatalf("cihaz bilgisi temizlenmeli: %+v", b)
	}
	if _, err := Baslat(Ayar{Anahtar: yeniAnahtar(t), Cihaz: Cihaz{ID: "kisa"}, Dizin: dizin}); err == nil {
		t.Fatal("geçersiz cihaz kimliği reddedilmeli")
	}
}
