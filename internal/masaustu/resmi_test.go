package masaustu

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/pluginapi"
)

// sahteResmi, GitHub yerine iki resmi eklentiyi (gazetez, DeltaX) sunan sahte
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
			{Ad: "gazetez", Manifest: []byte(`{"name":"gazetez","label":"Gazetez","version":"1.0.0","description":"Gazetez paylaşımları","category":"araclar"}`)},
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
		return exe, os.WriteFile(filepath.Join(klasor, "plugin.json"), []byte(`{"name":"`+ad+`","label":"Gazetez","version":"1.0.0"}`), 0o644)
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
	if len(liste) != 2 || liste["gazetez"]["kurulu"] != false || liste["gazetez"]["etiket"] != "Gazetez" {
		t.Fatalf("katalog = %v", liste)
	}
	if iz := liste["DeltaX"]["izinler"]; iz == nil || len(iz.([]any)) != 1 {
		t.Fatalf("DeltaX'in izinleri gösterilmeli: %v", liste["DeltaX"])
	}
	resmiListe(t, d)
	if s.surumIstegi != 1 {
		t.Fatalf("katalog önbellekten gelmeli; GitHub'a %d kez soruldu", s.surumIstegi)
	}

	w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "gazetez"})
	if w.Code != http.StatusOK {
		t.Fatalf("kur = %d %s", w.Code, w.Body.String())
	}
	o := jsonCoz(t, w)
	if !menudeMi(o["menu"], "gazetez") || !strings.Contains(o["mesaj"].(string), "kuruldu") {
		t.Fatalf("kurulan eklenti AND yeniden başlamadan menüde olmalı: %v", o)
	}
	if k := kuruluEklentiler(t, d)["gazetez"]; k == nil || k["resmi"] != true || k["etkin"] != true {
		t.Fatalf("kurulu listede resmi ve açık olmalı: %v", k)
	}
	if resmiListe(t, d)["gazetez"]["kurulu"] != true {
		t.Fatal("katalog kurulu olduğunu göstermeli")
	}
	if w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "gazetez"}); w.Code != http.StatusConflict {
		t.Fatalf("ikinci kurulum = %d", w.Code)
	}

	w = d.gonder("/api/eklenti/kaldir", map[string]string{"ad": "gazetez"})
	if w.Code != http.StatusOK {
		t.Fatalf("kaldır = %d %s", w.Code, w.Body.String())
	}
	if menudeMi(jsonCoz(t, w)["menu"], "gazetez") || kuruluEklentiler(t, d)["gazetez"] != nil {
		t.Fatal("kaldırılan eklenti listeden ve menüden çıkmalı")
	}
	if _, err := os.Stat(filepath.Join(andDir, "Eklentiler", "gazetez")); !os.IsNotExist(err) {
		t.Fatal("klasörü silinmeli")
	}
	if w := d.gonder("/api/eklenti/kaldir", map[string]string{"ad": "gazetez"}); w.Code != http.StatusNotFound {
		t.Fatalf("kurulu olmayanı kaldırma = %d", w.Code)
	}
}

func TestResmi_YalnizcaResmiAdlar(t *testing.T) {
	d, _, andDir := resmiDeneme(t)
	if w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "hava"}); w.Code != http.StatusNotFound {
		t.Fatalf("resmi olmayan ad = %d", w.Code)
	}
	if w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "../gazetez"}); w.Code != http.StatusNotFound {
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
	w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "gazetez"})
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "hazır sürüm") {
		t.Fatalf("kur = %d %s", w.Code, w.Body.String())
	}

	// Bölüm boş kalmaz: bütün resmi eklentiler görünür; kurulu olmayanların
	// derleme komutu, kurulu olanların manifest bilgisi vardır.
	kur := func(adlar ...string) {
		d.u.cek.Load().mu.Lock()
		defer d.u.cek.Load().mu.Unlock()
		d.u.cek.Load().eklentiler = nil
		for _, ad := range adlar {
			d.u.cek.Load().eklentiler = append(d.u.cek.Load().eklentiler, pluginmgr.Plugin{
				Manifest: pluginapi.Manifest{Name: ad, Label: "Etiket " + ad, Version: "1.2.3"}})
		}
	}
	kur("gazetez")
	o = jsonCoz(t, d.al("/api/eklentiler/resmi"))
	liste := o["eklentiler"].([]any)
	if len(liste) != len(pluginmgr.ResmiAdlar) || o["hata"] == nil {
		t.Fatalf("bütün resmi eklentiler ve neden görünmeli: %v", o)
	}
	for _, e := range liste {
		m := e.(map[string]any)
		komut, _ := m["komut"].(string)
		if m["ad"] == "gazetez" {
			if m["kurulu"] != true || komut != "" || m["etiket"] != "Etiket gazetez" || m["surum"] != "1.2.3" {
				t.Errorf("kurulu eklenti = %v", m)
			}
		} else if m["kurulu"] != false || !strings.Contains(komut, "./Eklentiler/"+m["ad"].(string)) {
			t.Errorf("kurulu olmayan eklenti = %v", m)
		}
	}
	kur(pluginmgr.ResmiAdlar...)
	if o = jsonCoz(t, d.al("/api/eklentiler/resmi")); o["hata"] != nil {
		t.Fatalf("hepsi kuruluyken uyarı gösterilmemeli: %v", o)
	}
}

func TestResmi_KurulumHatasi(t *testing.T) {
	d, s, _ := resmiDeneme(t)
	s.kurHatasi = errors.New("özet uyuşmuyor")
	w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "gazetez"})
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "gazetez kurulamadı") {
		t.Fatalf("kur = %d %s", w.Code, w.Body.String())
	}
	if kuruluEklentiler(t, d)["gazetez"] != nil {
		t.Fatal("başarısız kurulum listeye girmemeli")
	}
}

// Kurulum yavaş bir bağlantıda da bitebilsin diye en az 30 dakika sürebilir
// (eskiden 5 dakikada kesiliyordu: 32 MB'lık DeltaX yavaş bağlantıda hiç
// kurulamıyordu). Sürerken ilerleyişi hem olay olarak gönderilir hem
// listede görünür: sayfa yeniden çizilse de düğme "Kuruluyor… %50" kalır.
func TestResmi_KurulumUzunSurebilirVeIlerlemesiGorunur(t *testing.T) {
	d, _, _ := resmiDeneme(t)
	resmiListe(t, d) // katalog önbelleğe alınır

	kalanSure := make(chan time.Duration, 1)
	basladi := make(chan struct{})
	devam := make(chan struct{})
	eskiKur := resmiEklentiyiKur
	resmiEklentiyiKur = func(ctx context.Context, info *updater.ReleaseInfo, ad, dizin string) (string, error) {
		kalan := time.Duration(math.MaxInt64)
		if son, ok := ctx.Deadline(); ok {
			kalan = time.Until(son)
		}
		kalanSure <- kalan
		updater.IlerlemeBildir(ctx, 50, 100)
		close(basladi)
		<-devam
		return eskiKur(ctx, info, ad, dizin)
	}
	c := d.u.yayin.abone()
	defer d.u.yayin.birak(c)

	sonuc := make(chan *httptest.ResponseRecorder, 1)
	go func() { sonuc <- d.gonder("/api/eklenti/kur", map[string]string{"ad": "gazetez"}) }()
	select {
	case <-basladi:
	case <-time.After(10 * time.Second):
		close(devam)
		t.Fatal("kurulum başlamadı")
	}
	if k := <-kalanSure; k < 29*time.Minute {
		close(devam)
		t.Fatalf("kurulumun süresi %v; yavaş bağlantıda bitebilmesi için en az 30 dakika olmalı", k)
	}
	kur, _ := jsonCoz(t, d.al("/api/eklentiler/resmi"))["kurulum"].(map[string]any)
	if kur == nil || kur["ad"] != "gazetez" || kur["yuzde"] != float64(50) {
		close(devam)
		t.Fatalf("liste sürmekte olan kurulumu göstermeli: %v", kur)
	}
	close(devam)
	if w := <-sonuc; w.Code != http.StatusOK {
		t.Fatalf("kur = %d %s", w.Code, w.Body.String())
	}
	if _, ok := jsonCoz(t, d.al("/api/eklentiler/resmi"))["kurulum"]; ok {
		t.Fatal("biten kurulum listede kalmamalı")
	}

	// Olaylar: önce yüzdeler, en son "bitti".
	var yuzdeler []float64
	for zaman, bitti := time.After(5*time.Second), false; !bitti; {
		select {
		case ol := <-c:
			if ol.tur != "eklenti-kurulum" {
				continue
			}
			var k map[string]any
			if err := json.Unmarshal(ol.veri, &k); err != nil || k["ad"] != "gazetez" {
				t.Fatalf("kurulum olayı = %s (%v)", ol.veri, err)
			}
			if k["bitti"] == true {
				bitti = true
				continue
			}
			yuzdeler = append(yuzdeler, k["yuzde"].(float64))
		case <-zaman:
			t.Fatalf("kurulumun bittiği bildirilmedi; gelen yüzdeler: %v", yuzdeler)
		}
	}
	if !slices.Contains(yuzdeler, 50) {
		t.Fatalf("yüzde 50 bildirilmeliydi: %v", yuzdeler)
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
				Name:        "gazetez",
				Label:       "Gazetez",
				Version:     "1.4.0",
				Description: "Gazetez paylaşımları",
				Category:    pluginapi.KategoriIcerik,
				Permissions: []string{pluginapi.IzinForum},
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
			"gazetez": func(_ *pluginapi.Client, _ string) arayuz.Model { return sahteIcModel{} },
		},
	}))

	// Kurulum öncesi Ayarlar listesi boş, Resmi kataloğu ise dolu görünmeli.
	if len(kuruluEklentiler(t, d)) != 0 {
		t.Fatal("kurulum öncesi kurulu eklenti olmamalı")
	}
	rListe := resmiListe(t, d)
	if rListe["gazetez"] == nil || rListe["gazetez"]["kurulu"] != false {
		t.Fatalf("resmi katalog gazetez'i kurulmamış göstermeli: %+v", rListe["gazetez"])
	}

	// Kur -> menüye ve kurulu listeye (resmi=true) girer, diske kalıcı yazılır.
	w := d.gonder("/api/eklenti/kur", map[string]string{"ad": "gazetez"})
	if w.Code != http.StatusOK {
		t.Fatalf("gömülü kur = %d %s", w.Code, w.Body.String())
	}
	kurRes := jsonCoz(t, w)
	if !menudeMi(kurRes["menu"], "gazetez") {
		t.Fatalf("gazetez kurulduktan sonra menüde görünmeli: %v", kurRes)
	}
	gazetezKurulu := kuruluEklentiler(t, d)["gazetez"]
	if gazetezKurulu == nil || gazetezKurulu["resmi"] != true {
		t.Fatalf("kurulu gömülü eklenti resmi=true olmalı: %+v", gazetezKurulu)
	}
	if yeniden := MobilKuruluEklentiler(d.u.dir, katalog); len(yeniden) != 1 || yeniden[0].Name() != "gazetez" {
		t.Fatalf("MobilKuruluEklentiler kalıcı kaydı okumalı: %+v", yeniden)
	}

	// Aç -> gömülü model aynı süreçte başlatılabilmeli.
	ac := d.gonder("/api/eklenti/ac", map[string]any{"ad": "gazetez", "gomulu": true})
	if ac.Code != http.StatusOK {
		t.Fatalf("kurulan gömülü eklenti aç = %d %s", ac.Code, ac.Body.String())
	}

	// Kaldır -> oturum durdurulur, listeden ve kalıcı dosyadan silinir.
	kaldir := d.gonder("/api/eklenti/kaldir", map[string]string{"ad": "gazetez"})
	if kaldir.Code != http.StatusOK {
		t.Fatalf("gömülü kaldır = %d %s", kaldir.Code, kaldir.Body.String())
	}
	if kuruluEklentiler(t, d)["gazetez"] != nil {
		t.Fatal("kaldırılan gömülü eklenti kurulu listede kalmamalı")
	}
	if sonra := MobilKuruluEklentiler(d.u.dir, katalog); len(sonra) != 0 {
		t.Fatalf("kaldırma sonrası kalıcı kayıt boş olmalı: %+v", sonra)
	}
}
