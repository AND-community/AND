package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/webgiris"
)

const ornekGirisBaglantisi = "and://giris?site=https%3A%2F%2Fornek.com&kod=K7Q4-M2XD&kesif=https%3A%2F%2Fornek.com%2F.well-known%2Fand-giris.json"

func TestGirisBaglantisi(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--giris", ornekGirisBaglantisi}, ornekGirisBaglantisi},
		{[]string{"--giris=" + ornekGirisBaglantisi}, ornekGirisBaglantisi},
		{[]string{"--masaustu", "--giris", ornekGirisBaglantisi}, ornekGirisBaglantisi},
		{[]string{ornekGirisBaglantisi}, ornekGirisBaglantisi},
		{[]string{"--masaustu", ornekGirisBaglantisi}, ornekGirisBaglantisi},
		{[]string{"--giris"}, ""},
		{[]string{"--terminal"}, ""},
		{nil, ""},
	} {
		if got := girisBaglantisi(c.args); got != c.want {
			t.Errorf("girisBaglantisi(%q) = %q, beklenen %q", c.args, got, c.want)
		}
	}
}

func TestEklentiPaketiArgumani_FileURI(t *testing.T) {
	got := eklentiPaketiArgumani([]string{"--masaustu", "file:///tmp/my%20plugin.and"})
	if !strings.HasSuffix(filepath.ToSlash(got), "/tmp/my plugin.and") {
		t.Fatalf("file URI çözülemedi: %q", got)
	}
	if eklentiPaketiArgumani([]string{"file:///tmp/not-a-plugin.txt"}) != "" {
		t.Fatal(".and olmayan file URI yok sayılmalıydı")
	}
}

// TestGirisBaglantisiArayuzAcar: tarayıcının başlattığı "and --giris …"
// bir komut gibi yanıtlanıp kapanmaz; AND masaüstü arayüzüyle açılır.
func TestGirisBaglantisiArayuzAcar(t *testing.T) {
	if bitti, cikti := komut(t, "--giris", ornekGirisBaglantisi); bitti || cikti != "" {
		t.Fatalf("--giris komut gibi işlenmemeli (bitti=%v, çıktı %q)", bitti, cikti)
	}
	if !masaustuSecilsin([]string{"--giris", ornekGirisBaglantisi}, func(string) string { return "" }, "windows") {
		t.Fatal("--giris ile masaüstü arayüzü açılmalı")
	}
	if _, yardim := komut(t, "--help"); !strings.Contains(yardim, "--giris") {
		t.Fatalf("yardımda --giris yok:\n%s", yardim)
	}
}

func bosPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func olayBekle(t *testing.T, s *webgiris.Servis, sure time.Duration) (webgiris.Olay, bool) {
	t.Helper()
	select {
	case o := <-s.Olaylar():
		return o, true
	case <-time.After(sure):
		return webgiris.Olay{}, false
	}
}

// TestWebGirisKur_BaglantiKimlikAcilincaIslenir: AND and:// bağlantısıyla
// açıldığında bağlantı kimlik açılana dek bekler, sonra işlenir (buradaki
// bağlantı eksik olduğu için sonuç bir hata bildirimidir).
func TestWebGirisKur_BaglantiKimlikAcilincaIslenir(t *testing.T) {
	ctx := t.Context()
	s := webGirisKur(ctx, t.TempDir(), "and://giris?site=https%3A%2F%2Fornek.com", bosPort(t), bosPort(t), bosPort(t))
	if s == nil {
		t.Fatal("servis kurulmadı")
	}
	if o, geldi := olayBekle(t, s, 300*time.Millisecond); geldi {
		t.Fatalf("kimlik açılmadan bağlantı işlenmemeli: %+v", o)
	}
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	s.KimlikAyarla(id)
	o, geldi := olayBekle(t, s, 5*time.Second)
	if !geldi || !o.Hata || o.Bildirim == "" {
		t.Fatalf("kimlik açılınca bağlantı işlenip sonucu bildirilmeliydi: %+v", o)
	}
}

// TestWebGirisKur_IkinciSurecDevreder: köprü kimlik açılmadan dinler; böylece
// giriş ekranındaki AND'a tarayıcının açtığı ikinci süreç bağlantıyı devreder.
func TestWebGirisKur_IkinciSurecDevreder(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	if s := webGirisKur(ctx, dir, "", bosPort(t), bosPort(t), bosPort(t)); s == nil || s.Port() == 0 {
		t.Fatal("köprü dinlemiyor")
	}
	if _, err := os.Stat(filepath.Join(dir, "giris_devir.anahtar")); err != nil {
		t.Fatalf("devir anahtarı yazılmadı: %v", err)
	}
	if !webgiris.Devret(dir, ornekGirisBaglantisi) {
		t.Fatal("ikinci süreç bağlantıyı çalışan AND'a devredemedi")
	}
}

// TestWebGirisSema_GeciciDerlemeKaydaDokunmaz: "go run"/"go test" derlemeleri
// and:// kaydını ne yazar ne siler (ayarın kapalı olduğu bir deneme dizininde
// açılsalar bile kurulu AND'ın kaydı korunur); kurulu AND ikisini de yapar.
func TestWebGirisSema_GeciciDerlemeKaydaDokunmaz(t *testing.T) {
	eskiK, eskiS, eskiE := semaKaydet, semaSil, calistirilabilir
	t.Cleanup(func() { semaKaydet, semaSil, calistirilabilir = eskiK, eskiS, eskiE })
	var kaydedilen, silinen int
	semaKaydet = func(string) error { kaydedilen++; return nil }
	semaSil = func() error { silinen++; return nil }
	for exe, kurulu := range map[string]bool{
		`C:\Users\a\AppData\Local\Temp\go-build123\b001\exe\and.exe`: false,
		"/tmp/TestX/and.test":                  false,
		`C:\Users\a\AppData\Local\AND\and.exe`: true,
	} {
		calistirilabilir = func() (string, error) { return exe, nil }
		kaydedilen, silinen = 0, 0
		webGirisSema(true)
		webGirisSema(false)
		want := 0
		if kurulu {
			want = 1
		}
		if kaydedilen != want || silinen != want {
			t.Errorf("%s: %d kayıt, %d silme; beklenen %d ve %d", exe, kaydedilen, silinen, want, want)
		}
	}
}

// TestMenuKisayoluKaydet_GeciciDerlemeAtlanir: menü kısayolu yalnızca kalıcı
// bir AND için eklenir.
func TestMenuKisayoluKaydet_GeciciDerlemeAtlanir(t *testing.T) {
	eskiM, eskiE := menuKaydet, calistirilabilir
	t.Cleanup(func() { menuKaydet, calistirilabilir = eskiM, eskiE })
	var kaydedilen []string
	menuKaydet = func(exe string) error { kaydedilen = append(kaydedilen, exe); return nil }
	for _, exe := range []string{"/tmp/go-build123/b001/exe/and", "/tmp/TestX/and.test", "/home/a/AND/and"} {
		calistirilabilir = func() (string, error) { return exe, nil }
		menuKisayoluKaydet()
	}
	if len(kaydedilen) != 1 || kaydedilen[0] != "/home/a/AND/and" {
		t.Fatalf("kaydedilen = %q, yalnızca kalıcı AND bekleniyordu", kaydedilen)
	}
}

// TestSemaKaydedilsin: and:// yalnızca kurulu bir AND için kaydedilir; "go
// run"/"go test"in geçici derlemesi kullanıcının kaydını ezmez.
func TestSemaKaydedilsin(t *testing.T) {
	for exe, want := range map[string]bool{
		`C:\Users\a\AppData\Local\AND\and.exe`:                       true,
		"/home/a/.local/bin/and":                                     true,
		`C:\Users\a\AppData\Local\Temp\go-build123\b001\exe\and.exe`: false,
		"/tmp/go-build4567/b001/exe/and":                             false,
		"/tmp/TestX/and.test":                                        false,
		`C:\x\and.test.exe`:                                          false,
		"":                                                           false,
	} {
		if got := semaKaydedilsin(exe); got != want {
			t.Errorf("semaKaydedilsin(%q) = %v, beklenen %v", exe, got, want)
		}
	}
}
