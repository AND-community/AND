package masaustu

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/pluginapi"
)

// sahteResmi, GitHub yerine iki resmi eklentiyi (site, DeltaX) sunan sahte
// bir sürümdür.
type sahteResmi struct {
	surumIstegi int
	surumHatasi error
	kurHatasi   error
}

func resmiDeneme(t *testing.T) (*deneme, *sahteResmi, string) {
	t.Helper()
	onceki := dil.Etkin()
	dil.Ayarla("tr")
	d := yeniDeneme(t)
	andDir := t.TempDir()
	geriAl := pluginmgr.AndDiziniAyarla(andDir)
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{}))

	s := &sahteResmi{}
	eskiSurum, eskiKatalog, eskiKur := resmiSurumuAl, resmiKatalogAl, resmiEklentiyiKur
	resmiSurumuAl = func(context.Context) (*updater.ReleaseInfo, error) {
		s.surumIstegi++
		if s.surumHatasi != nil {
			return nil, s.surumHatasi
		}
		return &updater.ReleaseInfo{TagName: "v9.0.0"}, nil
	}
	resmiKatalogAl = func(_ context.Context, _ *updater.ReleaseInfo, adlar []string) ([]updater.ResmiEklenti, error) {
		return []updater.ResmiEklenti{
			{Ad: "site", Manifest: []byte(`{"name":"site","label":"Site","version":"1.0.0","description":"Kişisel site","category":"araclar"}`)},
			{Ad: "DeltaX", Manifest: []byte(`{"name":"DeltaX","label":"DeltaX","version":"2.1.0","permissions":["forum"]}`)},
		}, nil
	}
	resmiEklentiyiKur = func(_ context.Context, _ *updater.ReleaseInfo, ad, dizin string) (string, error) {
		if s.kurHatasi != nil {
			return "", s.kurHatasi
		}
		klasor := filepath.Join(dizin, ad)
		if err := os.MkdirAll(klasor, 0o755); err != nil {
			return "", err
		}
		ek := ""
		if runtime.GOOS == "windows" {
			ek = ".exe"
		}
		exe := filepath.Join(klasor, "and-plugin-"+ad+ek)
		if err := os.WriteFile(exe, []byte("program"), 0o755); err != nil {
			return "", err
		}
		return exe, os.WriteFile(filepath.Join(klasor, "plugin.json"), []byte(`{"name":"`+ad+`","label":"Site","version":"1.0.0"}`), 0o644)
	}
	t.Cleanup(func() {
		resmiSurumuAl, resmiKatalogAl, resmiEklentiyiKur = eskiSurum, eskiKatalog, eskiKur
		geriAl()
		dil.Ayarla(onceki)
	})
	return d, s, andDir
}

func resmiListe(t *testing.T, d *deneme) map[string]map[string]any {
	t.Helper()
	o := jsonCoz(t, d.al("/api/eklentiler/resmi"))
	if h, ok := o["hata"]; ok {
		t.Fatalf("hata: %v", h)
	}
	out := map[string]map[string]any{}
	for _, e := range o["eklentiler"].([]any) {
		m := e.(map[string]any)
		out[m["ad"].(string)] = m
	}
	return out
}

func kuruluEklentiler(t *testing.T, d *deneme) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, e := range jsonCoz(t, d.al("/api/eklentiler"))["eklentiler"].([]any) {
		m := e.(map[string]any)
		out[m["ad"].(string)] = m
	}
	return out
}

func menudeMi(menu any, ad string) bool {
	liste, _ := menu.([]any) // boş menü null gelir
	for _, o := range liste {
		if o.(map[string]any)["ad"] == ad {
			return true
		}
	}
	return false
}

func TestResmi_KurVeKaldir(t *testing.T) {
	d, s, andDir := resmiDeneme(t)

	liste := resmiListe(t, d)
	if len(liste) != 2 || liste["site"]["kurulu"] != false || liste["site"]["etiket"] != "Site" {
		t.Fatalf("katalog = %v", liste)
	}
	if iz := liste["DeltaX"]["izinler"]; iz == nil || len(iz.([]any)) != 1 {
		t.Fatalf("DeltaX'in izinleri gösterilmeli: %v", liste["DeltaX"])
	}
	resmiListe(t, d)
	if s.surumIstegi != 1 {
		t.Fatalf("katalog önbellekten gelmeli; GitHub'a %d kez soruldu", s.surumIstegi)
	}

	w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "site"})
	if w.Code != http.StatusOK {
		t.Fatalf("kur = %d %s", w.Code, w.Body.String())
	}
	o := jsonCoz(t, w)
	if !menudeMi(o["menu"], "site") || !strings.Contains(o["mesaj"].(string), "kuruldu") {
		t.Fatalf("kurulan eklenti AND yeniden başlamadan menüde olmalı: %v", o)
	}
	if k := kuruluEklentiler(t, d)["site"]; k == nil || k["resmi"] != true || k["etkin"] != true {
		t.Fatalf("kurulu listede resmi ve açık olmalı: %v", k)
	}
	if resmiListe(t, d)["site"]["kurulu"] != true {
		t.Fatal("katalog kurulu olduğunu göstermeli")
	}
	if w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "site"}); w.Code != http.StatusConflict {
		t.Fatalf("ikinci kurulum = %d", w.Code)
	}

	w = d.gonder("/api/eklenti/kaldir", map[string]string{"ad": "site"})
	if w.Code != http.StatusOK {
		t.Fatalf("kaldır = %d %s", w.Code, w.Body.String())
	}
	if menudeMi(jsonCoz(t, w)["menu"], "site") || kuruluEklentiler(t, d)["site"] != nil {
		t.Fatal("kaldırılan eklenti listeden ve menüden çıkmalı")
	}
	if _, err := os.Stat(filepath.Join(andDir, "Eklentiler", "site")); !os.IsNotExist(err) {
		t.Fatal("klasörü silinmeli")
	}
	if w := d.gonder("/api/eklenti/kaldir", map[string]string{"ad": "site"}); w.Code != http.StatusNotFound {
		t.Fatalf("kurulu olmayanı kaldırma = %d", w.Code)
	}
}

func TestResmi_YalnizcaResmiAdlar(t *testing.T) {
	d, _, andDir := resmiDeneme(t)
	if w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "hava"}); w.Code != http.StatusNotFound {
		t.Fatalf("resmi olmayan ad = %d", w.Code)
	}
	if w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "../site"}); w.Code != http.StatusNotFound {
		t.Fatalf("yol içeren ad = %d", w.Code)
	}
	if girdiler, _ := os.ReadDir(andDir); len(girdiler) != 0 {
		t.Fatalf("hiçbir şey yazılmamalı: %v", girdiler)
	}
}

func TestResmi_KaynaktanDerlenmisSurum(t *testing.T) {
	d, s, _ := resmiDeneme(t)
	s.surumHatasi = updater.ErrResmiSurumDegil
	o := jsonCoz(t, d.al("/api/eklentiler/resmi"))
	if h, _ := o["hata"].(string); !strings.Contains(h, "hazır sürüm") {
		t.Fatalf("kaynaktan derlenmiş sürüm nedenini söylemeli: %v", o)
	}
	w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "site"})
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "hazır sürüm") {
		t.Fatalf("kur = %d %s", w.Code, w.Body.String())
	}
}

func TestResmi_KurulumHatasi(t *testing.T) {
	d, s, _ := resmiDeneme(t)
	s.kurHatasi = errors.New("özet uyuşmuyor")
	w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "site"})
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "site kurulamadı") {
		t.Fatalf("kur = %d %s", w.Code, w.Body.String())
	}
	if kuruluEklentiler(t, d)["site"] != nil {
		t.Fatal("başarısız kurulum listeye girmemeli")
	}
}

func TestResmi_GomuluKatalogKurVeKaldir(t *testing.T) {
	onceki := dil.Etkin()
	dil.Ayarla("tr")
	t.Cleanup(func() { dil.Ayarla(onceki) })

	d := yeniDeneme(t)
	katalog := []pluginmgr.Plugin{
		{
			Manifest: pluginapi.Manifest{
				Name:        "site",
				Label:       "Site",
				Version:     "1.4.0",
				Description: "Kişisel site",
				Category:    pluginapi.KategoriIcerik,
				Permissions: []string{pluginapi.IzinSite},
				UI:          arayuz.Surum,
			},
			Enabled: true,
		},
	}
	if got := MobilKuruluEklentiler(d.u.dir, katalog); len(got) != 0 {
		t.Fatalf("kurulum yokken MobilKuruluEklentiler boş olmalı: %+v", got)
	}
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{
		ResmiGomulu: katalog,
		APIAdresi:   "127.0.0.1:1",
		GomuluEklentiler: map[string]func(*pluginapi.Client, string) arayuz.Model{
			"site": func(_ *pluginapi.Client, _ string) arayuz.Model { return sahteIcModel{} },
		},
	}))

	// Kurulum öncesi Ayarlar listesi boş, Resmi kataloğu ise dolu görünmeli.
	if len(kuruluEklentiler(t, d)) != 0 {
		t.Fatal("kurulum öncesi kurulu eklenti olmamalı")
	}
	rListe := resmiListe(t, d)
	if rListe["site"] == nil || rListe["site"]["kurulu"] != false {
		t.Fatalf("resmi katalog site'i kurulmamış göstermeli: %+v", rListe["site"])
	}

	// Kur -> menüye ve kurulu listeye (resmi=true) girer, diske kalıcı yazılır.
	w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "site"})
	if w.Code != http.StatusOK {
		t.Fatalf("gömülü kur = %d %s", w.Code, w.Body.String())
	}
	kurRes := jsonCoz(t, w)
	if !menudeMi(kurRes["menu"], "site") {
		t.Fatalf("site kurulduktan sonra menüde görünmeli: %v", kurRes)
	}
	siteKurulu := kuruluEklentiler(t, d)["site"]
	if siteKurulu == nil || siteKurulu["resmi"] != true {
		t.Fatalf("kurulu gömülü eklenti resmi=true olmalı: %+v", siteKurulu)
	}
	if yeniden := MobilKuruluEklentiler(d.u.dir, katalog); len(yeniden) != 1 || yeniden[0].Name() != "site" {
		t.Fatalf("MobilKuruluEklentiler kalıcı kaydı okumalı: %+v", yeniden)
	}

	// Aç -> gömülü model aynı süreçte başlatılabilmeli.
	ac := d.gonder("/api/eklenti/ac", map[string]any{"ad": "site", "gomulu": true})
	if ac.Code != http.StatusOK {
		t.Fatalf("kurulan gömülü eklenti aç = %d %s", ac.Code, ac.Body.String())
	}

	// Kaldır -> oturum durdurulur, listeden ve kalıcı dosyadan silinir.
	kaldir := d.gonder("/api/eklenti/kaldir", map[string]string{"ad": "site"})
	if kaldir.Code != http.StatusOK {
		t.Fatalf("gömülü kaldır = %d %s", kaldir.Code, kaldir.Body.String())
	}
	if kuruluEklentiler(t, d)["site"] != nil {
		t.Fatal("kaldırılan gömülü eklenti kurulu listede kalmamalı")
	}
	if sonra := MobilKuruluEklentiler(d.u.dir, katalog); len(sonra) != 0 {
		t.Fatalf("kaldırma sonrası kalıcı kayıt boş olmalı: %+v", sonra)
	}
}
