package updater

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// adresKaydeden, http.DefaultClient'ın isteklerini sabit bir yanıta yönlendirir
// ve istenen adresleri kaydeder.
type adresKaydeden struct {
	kod      int
	govde    string
	adresler []string
}

func (a *adresKaydeden) RoundTrip(r *http.Request) (*http.Response, error) {
	a.adresler = append(a.adresler, r.URL.String())
	return &http.Response{StatusCode: a.kod, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(a.govde)), Request: r}, nil
}

func adresKaydedenKur(t *testing.T, kod int, govde string) *adresKaydeden {
	t.Helper()
	a := &adresKaydeden{kod: kod, govde: govde}
	eski := http.DefaultClient.Transport
	http.DefaultClient.Transport = a
	t.Cleanup(func() { http.DefaultClient.Transport = eski })
	return a
}

func surumKur(t *testing.T, v string) {
	t.Helper()
	eski := Version
	Version = v
	t.Cleanup(func() { Version = eski })
}

func TestKendiSurumu_ImzasizDerlemeSormaz(t *testing.T) {
	a := adresKaydedenKur(t, 200, `{"tag_name":"v1.0.0"}`)
	anahtarKur(t, "")
	if _, err := KendiSurumu(context.Background()); !errors.Is(err, ErrResmiSurumDegil) {
		t.Fatalf("imzasız derleme ErrResmiSurumDegil almalıydı, %v", err)
	}
	if len(a.adresler) != 0 {
		t.Fatalf("imzasız derleme GitHub'a sormamalıydı: %v", a.adresler)
	}
}

func TestKendiSurumu_KendiEtiketiniIster(t *testing.T) {
	a := adresKaydedenKur(t, 200, `{"tag_name":"v1.2.3","assets":[{"name":"SHA256SUMS.txt","browser_download_url":"https://github.com/x"}]}`)
	anahtarKur(t, strings.Repeat("ab", 32))
	surumKur(t, "v1.2.3")
	info, err := KendiSurumu(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.TagName != "v1.2.3" || len(info.Assets) != 1 {
		t.Fatalf("beklenmeyen sürüm bilgisi: %+v", info)
	}
	if len(a.adresler) != 1 || !strings.HasSuffix(a.adresler[0], "/repos/"+GitHubRepo+"/releases/tags/v1.2.3") {
		t.Fatalf("son sürümü değil kendi etiketini istemeliydi: %v", a.adresler)
	}
}

func TestKendiSurumu_YayinYoksaAnlasilirHata(t *testing.T) {
	adresKaydedenKur(t, 404, `{"message":"Not Found"}`)
	anahtarKur(t, strings.Repeat("ab", 32))
	surumKur(t, "v7.7.7")
	_, err := KendiSurumu(context.Background())
	if err == nil || !strings.Contains(err.Error(), "v7.7.7") {
		t.Fatalf("yayın bulunamayınca sürümü anan bir hata beklendi, %v", err)
	}
}

// resmiSurum, iki eklentiden yalnızca birinin bu platform için programı olan
// sahte bir sürüm kurar.
func resmiSurum(t *testing.T, bozuk ...string) *ReleaseInfo {
	t.Helper()
	anahtarKur(t, "")
	return eklentiSurumu(t, map[string][]byte{
		EklentiAssetAdi("gazetez"):         []byte("gazetez programı"),
		eklentiManifestAdi("gazetez"):      []byte(`{"name":"gazetez","label":"Gazetez","version":"1.0.0"}`),
		eklentiManifestAdi("baskaYerde"):   []byte(`{"name":"baskaYerde"}`),
		"and-plugin-baskaYerde_plan9_mips": []byte("başka platform"),
	}, bozuk...)
}

func TestResmiEklentiler_YalnizcaBuPlatformIcinOlanlar(t *testing.T) {
	info := resmiSurum(t)
	liste, err := ResmiEklentiler(context.Background(), info, []string{"gazetez", "baskaYerde", "olmayan"})
	if err != nil {
		t.Fatal(err)
	}
	if len(liste) != 1 || liste[0].Ad != "gazetez" || !strings.Contains(string(liste[0].Manifest), `"label":"Gazetez"`) {
		t.Fatalf("yalnızca gazetez listelenmeliydi: %+v", liste)
	}
}

func TestResmiEklentiler_BozukManifestReddedilir(t *testing.T) {
	info := resmiSurum(t, eklentiManifestAdi("gazetez"))
	if _, err := ResmiEklentiler(context.Background(), info, []string{"gazetez"}); err == nil {
		t.Fatal("özeti tutmayan manifest reddedilmeliydi")
	}
}

func TestResmiEklentiKur_KurarVeYenidenKurar(t *testing.T) {
	info := resmiSurum(t)
	dizin := filepath.Join(t.TempDir(), "Eklentiler")
	exe, err := ResmiEklentiKur(context.Background(), info, "gazetez", dizin)
	if err != nil {
		t.Fatal(err)
	}
	ext := filepath.Ext(EklentiAssetAdi("gazetez"))
	if exe != filepath.Join(dizin, "gazetez", "and-plugin-gazetez"+ext) {
		t.Fatalf("program yanlış yerde: %s", exe)
	}
	if oku(t, exe) != "gazetez programı" || !strings.Contains(oku(t, filepath.Join(dizin, "gazetez", "plugin.json")), `"name":"gazetez"`) {
		t.Fatal("program ya da manifest yazılmadı")
	}
	// Yeniden kurmak (ör. elle bozulmuş bir kopya) aynı yere yazar.
	if err := os.WriteFile(exe, []byte("bozulmuş"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ResmiEklentiKur(context.Background(), info, "gazetez", dizin); err != nil {
		t.Fatal(err)
	}
	if oku(t, exe) != "gazetez programı" {
		t.Fatal("yeniden kurulum programı yenilemedi")
	}
	if _, err := os.Stat(exe + ".new"); !os.IsNotExist(err) {
		t.Fatal("geçici dosya kalmış")
	}
}

func TestResmiEklentiKur_BozukProgramHicbirSeyYazmaz(t *testing.T) {
	info := resmiSurum(t, EklentiAssetAdi("gazetez"))
	dizin := t.TempDir()
	if _, err := ResmiEklentiKur(context.Background(), info, "gazetez", dizin); err == nil {
		t.Fatal("özeti tutmayan program kurulmamalıydı")
	}
	girdiler, _ := os.ReadDir(filepath.Join(dizin, "gazetez"))
	if len(girdiler) != 0 {
		t.Fatalf("başarısız kurulum dosya bırakmamalı: %v", girdiler)
	}
}

func TestResmiEklentiKur_ImzaZorunluykenImzasizSurumKurulmaz(t *testing.T) {
	info := resmiSurum(t)
	anahtarKur(t, strings.Repeat("ab", 32)) // sürümde SHA256SUMS.txt.sig yok
	dizin := t.TempDir()
	if _, err := ResmiEklentiKur(context.Background(), info, "gazetez", dizin); err == nil {
		t.Fatal("imzası doğrulanamayan sürümden eklenti kurulmamalıydı")
	}
	if _, err := os.Stat(filepath.Join(dizin, "gazetez")); !os.IsNotExist(err) {
		t.Fatal("imzasız sürüm klasör oluşturmamalıydı")
	}
}

func TestResmiEklentiKur_GecersizAd(t *testing.T) {
	info := resmiSurum(t)
	for _, ad := range []string{"", "..", "../gazetez", `a\b`, ".gizli", "c:x"} {
		if _, err := ResmiEklentiKur(context.Background(), info, ad, t.TempDir()); err == nil {
			t.Errorf("%q adı reddedilmeliydi", ad)
		}
	}
}
