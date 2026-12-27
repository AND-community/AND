package pluginmgr

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lucian95511/and/pluginapi"
)

// andDizininiKur, AND programının klasörünü geçici bir klasör yapar.
func andDizininiKur(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	eski := andDizini
	andDizini = func() (string, error) { return dir, nil }
	t.Cleanup(func() { andDizini = eski })
	return dir
}

// resmiKur, AND'ın klasöründe Eklentiler/<ad>/ düzeninde bir eklenti kurar.
func resmiKur(t *testing.T, andDir, ad string) {
	t.Helper()
	klasor := filepath.Join(andDir, "Eklentiler", ad)
	if err := os.MkdirAll(klasor, 0o755); err != nil {
		t.Fatal(err)
	}
	m := pluginapi.Manifest{Name: ad, Label: ad, Permissions: []string{pluginapi.IzinForum}}
	if err := os.WriteFile(filepath.Join(klasor, ManifestDosyasi), manifestJSON(t, m), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(klasor, "and-plugin-"+ad+exeEki()), []byte("program"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func bul(t *testing.T, ad string) Plugin {
	t.Helper()
	for _, p := range Discover() {
		if p.Name() == ad {
			return p
		}
	}
	t.Fatalf("%s bulunamadı", ad)
	return Plugin{}
}

func TestResmiAd(t *testing.T) {
	if ad, ok := ResmiAd("deltax"); !ok || ad != "DeltaX" {
		t.Fatalf("ResmiAd(deltax) = %q %v", ad, ok)
	}
	if ad, ok := ResmiAd("GAZETEZ"); !ok || ad != "gazetez" {
		t.Fatalf("ResmiAd(GAZETEZ) = %q %v", ad, ok)
	}
	if _, ok := ResmiAd("hava"); ok {
		t.Fatal("hava resmi değil")
	}
}

// "site" eklentisi AND'dan kaldırıldı. Eski bir AND'dan Eklentiler/ içinde (ya
// da AND'ın yanında) kalan kopyası, artık olmayan uçları çağırır; bulunmaz ve
// başlatılmaz. Adı da ayrılmış kalır: eski sürümlerde resmi olan bir adla
// dışarıdan paket kurulamaz.
func TestKaldirilanEklenti_YuklenmezVeAdiAyrilmisKalir(t *testing.T) {
	andDir := andDizininiKur(t)
	resmiKur(t, andDir, "site")
	resmiKur(t, andDir, "gazetez")

	var adlar []string
	for _, p := range Discover() {
		adlar = append(adlar, p.Name())
	}
	if len(adlar) != 1 || adlar[0] != "gazetez" {
		t.Fatalf("yalnızca gazetez bulunmalı: %v", adlar)
	}
	if ad, ok := ResmiAd("site"); ok {
		t.Fatalf("kaldırılan eklenti resmi sayılmamalı: %q", ad)
	}

	dataDir := t.TempDir()
	m := havaManifest
	m.Name = "Site"
	src := paketKlasoru(t, m, testProgrami(t))
	if _, _, err := Kur(dataDir, hazirla(t, src, dataDir, "")); err == nil {
		t.Fatal("kaldırılan eklentinin adıyla dışarıdan kurulum reddedilmeli")
	}
	yerlesikYok(t)
	if _, _, err := Kur(dataDir, hazirla(t, src, dataDir, "")); err != nil {
		t.Fatal(err)
	}
	if n := len(discoverHarici(dataDir, nil)); n != 0 {
		t.Fatalf("kaldırılan adlı dış eklenti atlanmalı, %d bulundu", n)
	}
}

// Resmi eklentiler artık AND'la gelmiyor; kurulu olmasalar da adları
// dışarıdan bir pakete verilemez, yoksa sahte bir "gazetez" resmisinin yerine
// geçerdi.
func TestResmiAdlar_KuruluOlmasaDaAyrilmis(t *testing.T) {
	andDizininiKur(t) // boş: hiçbir eklenti AND'la gelmiyor
	dataDir := t.TempDir()
	m := havaManifest
	m.Name = "Gazetez"
	src := paketKlasoru(t, m, testProgrami(t))
	if _, _, err := Kur(dataDir, hazirla(t, src, dataDir, "")); err == nil {
		t.Fatal("resmi bir eklentinin adıyla dışarıdan kurulum reddedilmeli")
	}
	// Daha önce (eski bir AND'la) kurulmuş olsa da dış eklenti olarak
	// bulunmaz.
	yerlesikYok(t)
	if _, _, err := Kur(dataDir, hazirla(t, src, dataDir, "")); err != nil {
		t.Fatal(err)
	}
	if n := len(discoverHarici(dataDir, nil)); n != 0 {
		t.Fatalf("resmi adlı dış eklenti atlanmalı, %d bulundu", n)
	}
}

func TestResmiKaldir(t *testing.T) {
	andDir := andDizininiKur(t)
	dataDir := t.TempDir()
	resmiKur(t, andDir, "gazetez")
	resmiKur(t, andDir, "hava") // resmi değil

	p := bul(t, "gazetez")
	if !ResmiMi(p) {
		t.Fatal("Eklentiler/gazetez resmi sayılmalı")
	}
	if err := IzinOnayla(dataDir, "gazetez", []string{pluginapi.IzinForum}); err != nil {
		t.Fatal(err)
	}
	p.Enabled = false
	if err := SaveState([]Plugin{p}, dataDir); err != nil {
		t.Fatal(err)
	}

	if err := ResmiKaldir(dataDir, p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(andDir, "Eklentiler", "gazetez")); !os.IsNotExist(err) {
		t.Fatal("klasör silinmeli")
	}
	for _, q := range Discover() {
		if q.Name() == "gazetez" {
			t.Fatal("kaldırılan eklenti bulunmamalı")
		}
	}
	if IzinOnayli(dataDir, "gazetez", []string{pluginapi.IzinForum}) || len(loadState(dataDir).Disabled) != 0 {
		t.Fatal("izin onayı ve kapalı işareti silinmeli: yeniden kurulunca izin yeniden sorulur")
	}
	girdiler, _ := os.ReadDir(filepath.Join(andDir, "Eklentiler"))
	if len(girdiler) != 1 || girdiler[0].Name() != "hava" {
		t.Fatalf("Eklentiler'de yalnızca hava kalmalı: %v", girdiler)
	}

	g := bul(t, "hava")
	if ResmiMi(g) || ResmiKaldir(dataDir, g) == nil {
		t.Fatal("resmi olmayan eklenti bu yoldan kaldırılmamalı")
	}
	if _, err := os.Stat(g.ExePath); err != nil {
		t.Fatal("resmi olmayan eklentiye dokunulmamalı")
	}
}

// Eski düzen (programı AND'ın yanında duran) ya da dışarıdan kurulmuş bir
// eklenti, adı resmi olsa da bu yoldan kaldırılmaz.
func TestResmiMi_YalnizcaEklentilerKlasoru(t *testing.T) {
	andDir := andDizininiKur(t)
	exe := filepath.Join(andDir, "and-plugin-gazetez"+exeEki())
	if err := os.WriteFile(exe, []byte("program"), 0o755); err != nil {
		t.Fatal(err)
	}
	if ResmiMi(Plugin{Manifest: pluginapi.Manifest{Name: "gazetez"}, ExePath: exe}) {
		t.Fatal("AND'ın yanındaki eski düzen resmi kurulum sayılmamalı")
	}
	harici := Plugin{Manifest: pluginapi.Manifest{Name: "gazetez"}, ExePath: filepath.Join(andDir, "Eklentiler", "gazetez", "x"), Harici: true}
	if ResmiMi(harici) {
		t.Fatal("dışarıdan kurulan eklenti resmi sayılmamalı")
	}
}

func TestManifestCoz(t *testing.T) {
	m, err := ManifestCoz([]byte(`{"name":"gazetez","label":"Si\u001b[2Jte","permissions":["forum","uydurma"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if m.Label != "Si[2Jte" || len(m.Permissions) != 1 {
		t.Fatalf("manifest temizlenmeli: %+v", m)
	}
	if _, err := ManifestCoz([]byte(`{"label":"adsız"}`)); err == nil {
		t.Fatal("adsız manifest reddedilmeli")
	}
}

func TestResmiDizin_SaltOkunurKurulumdaKullaniciDizinineGecer(t *testing.T) {
	sistemDir := andDizininiKur(t)
	kullaniciKok := filepath.Join(t.TempDir(), "kullanici-and")
	kullaniciEklentiDir := filepath.Join(kullaniciKok, "Eklentiler")

	eskiYaz := dizinYazilabilirMi
	eskiKullanici := kullaniciResmiDizinFn
	dizinYazilabilirMi = func(dizin string) bool {
		return filepath.Clean(dizin) != filepath.Clean(sistemDir) &&
			filepath.Clean(dizin) != filepath.Clean(filepath.Join(sistemDir, "Eklentiler"))
	}
	kullaniciResmiDizinFn = func() (string, error) { return kullaniciEklentiDir, nil }
	t.Cleanup(func() {
		dizinYazilabilirMi = eskiYaz
		kullaniciResmiDizinFn = eskiKullanici
	})

	dizin, err := ResmiDizin()
	if err != nil {
		t.Fatalf("ResmiDizin: %v", err)
	}
	if filepath.Clean(dizin) != filepath.Clean(kullaniciEklentiDir) {
		t.Fatalf("ResmiDizin() = %q; %q beklenirdi", dizin, kullaniciEklentiDir)
	}

	resmiKur(t, kullaniciKok, "ozel_chat")
	p := bul(t, "ozel_chat")
	if !ResmiMi(p) {
		t.Fatal("kullanıcı dizinindeki resmi eklenti ResmiMi == true olmalıydı")
	}
	if err := ResmiKaldir(t.TempDir(), p); err != nil {
		t.Fatalf("ResmiKaldir: %v", err)
	}
	for _, q := range Discover() {
		if q.Name() == "ozel_chat" {
			t.Fatal("kaldırılan eklenti Discover çıktısında kalmamalı")
		}
	}
}
