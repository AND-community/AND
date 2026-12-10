package wasmeklenti

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginapi/pluginapitest"
)

func ornekWasmDerle(t *testing.T) string {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go aracı bulunamadı")
	}
	repoKok, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	proje := t.TempDir()

	goMod := "module example.com/testwasm\n\ngo 1.26.4\n\n" +
		"require github.com/lucian95511/and v0.0.0-00010101000000-000000000000\n" +
		"replace github.com/lucian95511/and => \"" + filepath.ToSlash(repoKok) + "\"\n"
	if err := os.WriteFile(filepath.Join(proje, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	if sum, err := os.ReadFile(filepath.Join(repoKok, "go.sum")); err == nil {
		_ = os.WriteFile(filepath.Join(proje, "go.sum"), sum, 0o644)
	}

	mainGo := `package main

import (
	"os"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/wasmsdk"
)

type testUyg struct {
	c *wasmsdk.Client
}

func (u *testUyg) Basla(o *wasmsdk.Oturum, _ arayuz.Merhaba) {
	id, err := u.c.Identity()
	durum := "ok:" + id.Name
	if err != nil {
		durum = "err:" + err.Error()
	}

	// İzin dışı DM çağrısı 403 vermeli.
	dmErr := u.c.SendDM("12D3KooWtest", "yasak")
	dmDurum := "izin-verildi"
	if wasmsdk.IsForbidden(dmErr) {
		dmDurum = "403"
	}

	// Sanal alan içi dosya yazma başarılı olmalı.
	veriDurum := "yazildi"
	if werr := os.WriteFile("/data/deneme.txt", []byte("gizli-veri"), 0o600); werr != nil {
		veriDurum = "yazilamadi:" + werr.Error()
	}

	// Sanal alan dışı okuma engellenmeli.
	kacakDurum := "engellendi"
	if _, rerr := os.ReadFile("../identity.dat"); rerr == nil {
		kacakDurum = "okundu"
	}

	o.Ekran(arayuz.Ekran{
		Baslik:    durum,
		AltBaslik: dmDurum + "|" + veriDurum + "|" + kacakDurum,
	})
}

func (u *testUyg) Olay(o *wasmsdk.Oturum, ev arayuz.Olay) {
	if ev.ID == "selam" {
		o.Ekran(arayuz.Ekran{Baslik: "tiklandi"})
	}
}

func main() {
	_ = wasmsdk.Calistir(&testUyg{c: wasmsdk.NewClient()})
}
`
	if err := os.WriteFile(filepath.Join(proje, "main.go"), []byte(mainGo), 0o644); err != nil {
		t.Fatal(err)
	}

	wasmYolu := filepath.Join(proje, "plugin.wasm")
	cmd := exec.Command(goBin, "build", "-mod=mod", "-o", wasmYolu, ".")
	cmd.Dir = proje
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "GOWORK=off")
	if cikti, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("wasm derlenemedi: %v\n%s", err, cikti)
	}
	return wasmYolu
}

func TestWasmRuntime_SandboxVeAPIKopru(t *testing.T) {
	wasmYolu := ornekWasmDerle(t)
	dataDir := t.TempDir()
	// Sanal alan dışı bir dosya bırak: WASM bunu okuyamamalı.
	if err := os.WriteFile(filepath.Join(dataDir, "identity.dat"), []byte("gizli"), 0o600); err != nil {
		t.Fatal(err)
	}

	sahteDir := t.TempDir()
	// İzin yok: temel okuma (Identity) açık, SendDM (IzinDM) 403 vermeli.
	sn, err := pluginapitest.Yeni().Ornek().Baslat(sahteDir)
	if err != nil {
		t.Fatalf("pluginapitest.Baslat: %v", err)
	}
	defer sn.Kapat()

	girdiOku, girdiYaz := io.Pipe()
	ciktiOku, ciktiYaz := io.Pipe()
	defer girdiYaz.Close()
	defer ciktiOku.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	bitti := make(chan error, 1)
	go func() {
		defer func() {
			_ = ciktiYaz.Close()
			_ = girdiOku.Close()
		}()
		bitti <- Calistir(ctx, OturumAyar{
			Ad:          "testwasm",
			WasmYolu:    wasmYolu,
			VeriDizini:  dataDir,
			APIAdresi:   sn.Adres,
			APIAnahtari: sn.Anahtar,
			Dil:         "tr",
			Girdi:       girdiOku,
			Cikti:       ciktiYaz,
		})
	}()

	satirlar := make(chan map[string]any, 8)
	go func() {
		r := bufio.NewReader(ciktiOku)
		for {
			b, err := r.ReadBytes('\n')
			if len(b) > 0 {
				var m map[string]any
				if json.Unmarshal(b, &m) == nil {
					satirlar <- m
				}
			}
			if err != nil {
				close(satirlar)
				return
			}
		}
	}()

	go func() {
		_, _ = io.WriteString(girdiYaz, `{"tur":"merhaba","surum":2,"dil":"tr"}`+"\n")
	}()
	var ilk map[string]any
	select {
	case m, ok := <-satirlar:
		if !ok {
			t.Fatal("WASM eklenti çıktı akışını erken kapattı")
		}
		ilk = m
	case err := <-bitti:
		t.Fatalf("Calistir erken çıktı: %v", err)
	case <-time.After(45 * time.Second):
		t.Fatal("WASM eklenti ilk ekranı göndermedi")
	}
	ekran := ilk["ekran"].(map[string]any)
	baslik, _ := ekran["baslik"].(string)
	alt, _ := ekran["altBaslik"].(string)
	if !strings.HasPrefix(baslik, "ok:") || baslik == "ok:" {
		t.Fatalf("kimlik okuma başarısız: %v", ekran)
	}
	if alt != "403|yazildi|engellendi" {
		t.Fatalf("sandbox/izin sonucu beklenmedik: %q (ekran=%v)", alt, ekran)
	}

	// /data/deneme.txt gerçekten eklentinin kendi izole klasörüne yazılmış olmalı.
	yazilan, err := os.ReadFile(filepath.Join(dataDir, "eklentiler-veri", "testwasm", "deneme.txt"))
	if err != nil || string(yazilan) != "gizli-veri" {
		t.Fatalf("eklenti veri klasörü dosyası = %q, err=%v", yazilan, err)
	}

	// Etkileşim olayı.
	if _, err := io.WriteString(girdiYaz, `{"tur":"olay","olay":"tikla","id":"selam"}`+"\n"); err != nil {
		t.Fatalf("olay yazılamadı: %v", err)
	}
	select {
	case m, ok := <-satirlar:
		if !ok {
			t.Fatal("WASM eklenti yanıt öncesi kapandı")
		}
		if m["ekran"].(map[string]any)["baslik"] != "tiklandi" {
			t.Fatalf("tıklama yanıtı = %v", m)
		}
	case err := <-bitti:
		t.Fatalf("Calistir olaya yanıt vermeden çıktı: %v", err)
	case <-time.After(15 * time.Second):
		t.Fatal("WASM eklenti olaya yanıt vermedi")
	}

	// Girdi kapanınca temiz kapanmalı.
	_ = girdiYaz.Close()
	select {
	case err := <-bitti:
		if err != nil {
			t.Fatalf("Calistir hatası: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("WASM eklenti girdi kapanınca çıkmadı")
	}

	_ = pluginapi.IzinTemel
}

func TestWasmRuntime_SonsuzDonguDurdurulur(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go aracı bulunamadı")
	}
	proje := t.TempDir()
	if err := os.WriteFile(filepath.Join(proje, "go.mod"), []byte("module example.com/loop\n\ngo 1.26.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proje, "main.go"), []byte("package main\nfunc main() { for {} }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wasmYolu := filepath.Join(proje, "plugin.wasm")
	cmd := exec.Command(goBin, "build", "-o", wasmYolu, ".")
	cmd.Dir = proje
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "GOWORK=off")
	if cikti, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("wasm derlenemedi: %v\n%s", err, cikti)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	basla := time.Now()
	err = Calistir(ctx, OturumAyar{Ad: "loop", WasmYolu: wasmYolu})
	if err != nil {
		t.Fatalf("iptal edilen sonsuz döngü beklenmeyen hata verdi: %v", err)
	}
	if sure := time.Since(basla); sure > 10*time.Second {
		t.Fatalf("sonsuz döngü zamanında durmadı: %v", sure)
	}
}

func TestGecerliAPIIstegi(t *testing.T) {
	okPaths := []string{"/api/v1/identity", "/api/v1/forum/post?id=abc", "/api/v1/chat/all"}
	for _, p := range okPaths {
		if !gecerliAPIIstegi("GET", p) {
			t.Errorf("%q geçerli olmalıydı", p)
		}
	}
	bad := [][2]string{
		{"DELETE", "/api/v1/identity"},
		{"GET", "/api/eklenti/kur"},
		{"GET", "/api/v1/../gizli"},
		{"GET", "http://127.0.0.1/api/v1/identity"},
		{"GET", "/api/v1/a\r\nb"},
	}
	for _, c := range bad {
		if gecerliAPIIstegi(c[0], c[1]) {
			t.Errorf("%s %q reddedilmeliydi", c[0], c[1])
		}
	}
}

func TestWasmRuntime_AssetsVeKotaVeOnbellek(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go aracı bulunamadı")
	}
	repoKok, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	proje := t.TempDir()
	goMod := "module example.com/fswasm\n\ngo 1.26.4\n\n" +
		"require github.com/lucian95511/and v0.0.0-00010101000000-000000000000\n" +
		"replace github.com/lucian95511/and => \"" + filepath.ToSlash(repoKok) + "\"\n"
	_ = os.WriteFile(filepath.Join(proje, "go.mod"), []byte(goMod), 0o644)
	if sum, err := os.ReadFile(filepath.Join(repoKok, "go.sum")); err == nil {
		_ = os.WriteFile(filepath.Join(proje, "go.sum"), sum, 0o644)
	}
	_ = os.WriteFile(filepath.Join(proje, "plugin.json"), []byte(`{"name":"fswasm","label":"FS","version":"1.0.0","ui":1}`), 0o644)
	_ = os.WriteFile(filepath.Join(proje, "bilgi.txt"), []byte("varlik-icerik"), 0o644)

	mainGo := `package main

import (
	"os"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/wasmsdk"
)

type app struct{}

func (a *app) Basla(o *wasmsdk.Oturum, _ arayuz.Merhaba) {
	okunan, rerr := wasmsdk.ReadAsset("bilgi.txt")
	assetOku := "ok:" + string(okunan)
	if rerr != nil {
		assetOku = "err:" + rerr.Error()
	}
	assetYaz := "engellendi"
	if werr := os.WriteFile("/assets/yasak.txt", []byte("x"), 0o600); werr == nil {
		assetYaz = "yazildi"
	}
	kucuk := "yazildi"
	if werr := os.WriteFile("/data/kucuk.txt", make([]byte, 128), 0o600); werr != nil {
		kucuk = "hata:" + werr.Error()
	}
	buyuk := "engellendi"
	if werr := os.WriteFile("/data/buyuk.bin", make([]byte, 8192), 0o600); werr == nil {
		buyuk = "yazildi"
	}
	o.Ekran(arayuz.Ekran{
		Baslik:    assetOku,
		AltBaslik: assetYaz + "|" + kucuk + "|" + buyuk,
	})
}
func (a *app) Olay(*wasmsdk.Oturum, arayuz.Olay) {}

func main() { _ = wasmsdk.Calistir(&app{}) }
`
	_ = os.WriteFile(filepath.Join(proje, "main.go"), []byte(mainGo), 0o644)
	wasmYolu := filepath.Join(proje, "plugin.wasm")
	cmd := exec.Command(goBin, "build", "-mod=mod", "-o", wasmYolu, ".")
	cmd.Dir = proje
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "GOWORK=off")
	if cikti, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("wasm derlenemedi: %v\n%s", err, cikti)
	}

	dataDir := t.TempDir()
	t.Cleanup(func() { OnbellekTemizle(dataDir) })

	calistirBirKez := func() (string, string) {
		t.Helper()
		gR, gW := io.Pipe()
		cR, cW := io.Pipe()
		defer gW.Close()
		defer cR.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		bitti := make(chan error, 1)
		go func() {
			defer func() {
				_ = cW.Close()
				_ = gR.Close()
			}()
			bitti <- Calistir(ctx, OturumAyar{
				Ad:         "fswasm",
				WasmYolu:   wasmYolu,
				VeriDizini: dataDir,
				VeriKotasi: 4096,
				Girdi:      gR,
				Cikti:      cW,
			})
		}()
		satirlar := make(chan map[string]any, 4)
		go func() {
			r := bufio.NewReader(cR)
			for {
				b, err := r.ReadBytes('\n')
				if len(b) > 0 {
					var m map[string]any
					if json.Unmarshal(b, &m) == nil {
						satirlar <- m
					}
				}
				if err != nil {
					close(satirlar)
					return
				}
			}
		}()
		go func() { _, _ = io.WriteString(gW, `{"tur":"merhaba","surum":2,"dil":"tr"}`+"\n") }()
		select {
		case m, ok := <-satirlar:
			if !ok {
				t.Fatal("çıktı erken kapandı")
			}
			_ = gW.Close()
			<-bitti
			ek := m["ekran"].(map[string]any)
			baslik, _ := ek["baslik"].(string)
			alt, _ := ek["altBaslik"].(string)
			return baslik, alt
		case err := <-bitti:
			t.Fatalf("Calistir erken çıktı: %v", err)
		case <-time.After(30 * time.Second):
			t.Fatal("ilk ekran zaman aşımı")
		}
		return "", ""
	}

	baslik1, alt1 := calistirBirKez()
	if baslik1 != "ok:varlik-icerik" {
		t.Fatalf("/assets okuma başarısız: %q", baslik1)
	}
	if alt1 != "engellendi|yazildi|engellendi" {
		t.Fatalf("/assets veya kota sonucu beklenmedik: %q", alt1)
	}

	boyut, dosyaSayi, err := VeriBoyutu(dataDir, "fswasm")
	if err != nil || boyut < 128 || boyut > 4096 || dosyaSayi < 1 {
		t.Fatalf("VeriBoyutu = %d boyut, %d dosya, err=%v", boyut, dosyaSayi, err)
	}

	// İkinci çalıştırmada önbellek devredeyken aynı sonuç alınmalı.
	baslik2, alt2 := calistirBirKez()
	if baslik2 != baslik1 || alt2 != alt1 {
		t.Fatalf("ikinci çalıştırma sonucu farklı: %q / %q", baslik2, alt2)
	}

	if err := VeriTemizle(dataDir, "fswasm"); err != nil {
		t.Fatalf("VeriTemizle: %v", err)
	}
	boyutSonra, dosyaSonra, err := VeriBoyutu(dataDir, "fswasm")
	if err != nil || boyutSonra != 0 || dosyaSonra != 0 {
		t.Fatalf("VeriTemizle sonrası boyut = %d, dosya=%d, err=%v", boyutSonra, dosyaSonra, err)
	}
}
