package pluginmgr

import (
	"archive/zip"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginapi"
)

// deterministikArsivZamani, tüm .and paketlerinde aynı girdi dosyaları için
// platformdan bağımsız birebir aynı SHA-256 üretilmesi amacıyla kullanılır.
var deterministikArsivZamani = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// PaketleAyar, PaketleAyarli için isteğe bağlı paketleme seçenekleridir.
type PaketleAyar struct {
	AnahtarYolu string
}

// PaketleSonuc, Paketle ile üretilen taşınabilir .and paketinin özetidir.
type PaketleSonuc struct {
	Yol             string
	Ozet            string
	WasmOzeti       string
	Boyut           int64
	DosyaSayisi     int
	Imzali          bool
	YayinciAnahtari string
	ParmakIzi       string
	Dosyalar        []PaketDosya
	Manifest        pluginapi.Manifest
}

type paketGirdisi struct {
	arsivAd string
	kaynak  string
}

// Paketle, klasor içindeki plugin.json ve WebAssembly modülünü (plugin.wasm
// ya da and-plugin-<ad>.wasm) tek bir taşınabilir .and paketine sıkıştırır,
// üretilen arşivi Hazirla ile doğrulayıp sonucu döner.
func Paketle(klasor, hedef string) (PaketleSonuc, error) {
	return PaketleAyarli(klasor, hedef, PaketleAyar{})
}

// PaketleAyarli, Paketle'nin imza anahtarı destekli sürümüdür.
func PaketleAyarli(klasor, hedef string, ayar PaketleAyar) (PaketleSonuc, error) {
	if strings.TrimSpace(klasor) == "" {
		return PaketleSonuc{}, errors.New(dil.T("paketlenecek klasör verilmedi"))
	}
	mutlakKlasor, err := filepath.Abs(klasor)
	if err != nil {
		return PaketleSonuc{}, err
	}
	var pub ed25519.PublicKey
	var priv ed25519.PrivateKey
	if strings.TrimSpace(ayar.AnahtarYolu) != "" {
		pub, priv, err = AnahtarOku(ayar.AnahtarYolu)
		if err != nil {
			return PaketleSonuc{}, err
		}
	}

	manifestYolu := filepath.Join(mutlakKlasor, ManifestDosyasi)
	hamManifest, err := os.ReadFile(manifestYolu)
	if err != nil {
		return PaketleSonuc{}, errors.New(dil.F("plugin.json okunamadı: %v", err))
	}
	var m pluginapi.Manifest
	if err := json.Unmarshal(hamManifest, &m); err != nil {
		return PaketleSonuc{}, errors.New(dil.F("plugin.json okunamadı: %v", err))
	}
	if !GecerliAd(m.Name) {
		return PaketleSonuc{}, errors.New(dil.F("geçersiz eklenti adı %q: harf ya da rakamla başlamalı; yalnızca harf, rakam, _ ve - içermeli; en fazla 48 karakter", m.Name))
	}
	if m.UI < 1 {
		return PaketleSonuc{}, errors.New(dil.T("taşınabilir (.and) eklentisi plugin.json'da \"ui\": 1 (ya da üstü) belirtmeli"))
	}

	wasmKaynak := filepath.Join(mutlakKlasor, WasmProgramAdi)
	if !dosyaVar(wasmKaynak) {
		alt := filepath.Join(mutlakKlasor, "and-plugin-"+m.Name+".wasm")
		if dosyaVar(alt) {
			wasmKaynak = alt
		} else {
			return PaketleSonuc{}, errors.New(dil.F("%s içinde %s bulunamadı", mutlakKlasor, WasmProgramAdi))
		}
	}
	isletim, mimari, err := programPlatformu(wasmKaynak)
	if err != nil || isletim != "wasm" || mimari != "wasi" {
		return PaketleSonuc{}, errors.New(dil.F("%s geçerli bir WebAssembly (WASM) modülü değil", filepath.Base(wasmKaynak)))
	}

	if strings.TrimSpace(hedef) == "" {
		hedef = filepath.Join(mutlakKlasor, m.Name+PaketUzantisi)
	} else if !strings.HasSuffix(strings.ToLower(hedef), PaketUzantisi) {
		hedef += PaketUzantisi
	}
	mutlakHedef, err := filepath.Abs(hedef)
	if err != nil {
		return PaketleSonuc{}, err
	}
	if err := os.MkdirAll(filepath.Dir(mutlakHedef), 0o755); err != nil {
		return PaketleSonuc{}, err
	}

	yoksay := andYoksayKurallari(filepath.Join(mutlakKlasor, ".andignore"))
	eklenecek := []paketGirdisi{
		{arsivAd: ManifestDosyasi, kaynak: manifestYolu},
		{arsivAd: WasmProgramAdi, kaynak: wasmKaynak},
	}

	err = filepath.WalkDir(mutlakKlasor, func(yol string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		goreli, rerr := filepath.Rel(mutlakKlasor, yol)
		if rerr != nil || goreli == "." {
			return rerr
		}
		slashAd := filepath.ToSlash(goreli)
		if d.IsDir() {
			ad := d.Name()
			if strings.HasPrefix(ad, ".") || ad == "node_modules" || ad == "dist" || ad == "bin" || ad == "target" || ad == "src" || ad == "assembly" || yoksayEslesir(slashAd, ad, true, yoksay) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if filepath.Clean(yol) == filepath.Clean(mutlakHedef) ||
			filepath.Clean(yol) == filepath.Clean(manifestYolu) ||
			filepath.Clean(yol) == filepath.Clean(wasmKaynak) {
			return nil
		}
		ad := d.Name()
		kucuk := strings.ToLower(ad)
		if strings.HasPrefix(ad, ".") ||
			ad == ImzaDosyasi ||
			strings.HasPrefix(ad, "and-plugin-") ||
			strings.HasSuffix(kucuk, ".go") ||
			strings.HasSuffix(kucuk, ".rs") ||
			strings.HasSuffix(kucuk, ".ts") ||
			strings.HasSuffix(kucuk, ".c") ||
			strings.HasSuffix(kucuk, ".h") ||
			kucuk == "go.mod" || kucuk == "go.sum" || kucuk == "go.work" || kucuk == "go.work.sum" ||
			kucuk == "cargo.toml" || kucuk == "cargo.lock" || kucuk == "package.json" || kucuk == "package-lock.json" || kucuk == "makefile" ||
			strings.HasSuffix(kucuk, ".key") ||
			strings.HasSuffix(kucuk, ".wasm") ||
			strings.HasSuffix(kucuk, PaketUzantisi) ||
			strings.HasSuffix(kucuk, ".zip") ||
			strings.HasSuffix(kucuk, ".tar.gz") ||
			strings.HasSuffix(kucuk, ".tgz") ||
			strings.HasSuffix(kucuk, ".exe") ||
			yoksayEslesir(slashAd, ad, false, yoksay) {
			return nil
		}
		eklenecek = append(eklenecek, paketGirdisi{
			arsivAd: slashAd,
			kaynak:  yol,
		})
		return nil
	})
	if err != nil {
		return PaketleSonuc{}, err
	}

	return paketArsiviYazVeDogrula(mutlakHedef, eklenecek, pub, priv)
}

func paketArsiviYazVeDogrula(mutlakHedef string, eklenecek []paketGirdisi, pub ed25519.PublicKey, priv ed25519.PrivateKey) (PaketleSonuc, error) {
	sirali := append([]paketGirdisi(nil), eklenecek...)
	sort.Slice(sirali, func(i, j int) bool {
		return sirali[i].arsivAd < sirali[j].arsivAd
	})

	var imzaBayt []byte
	if len(pub) == ed25519.PublicKeySize && len(priv) == ed25519.PrivateKeySize {
		ozetler := make(map[string]string, len(sirali))
		for _, g := range sirali {
			oz, err := dosyaOzeti(g.kaynak)
			if err != nil {
				return PaketleSonuc{}, err
			}
			ozetler[g.arsivAd] = oz
		}
		var err error
		imzaBayt, err = PaketImzalaVeri(ozetler, pub, priv)
		if err != nil {
			return PaketleSonuc{}, err
		}
	}

	geciciDosya, err := os.CreateTemp(filepath.Dir(mutlakHedef), ".paket-*.tmp")
	if err != nil {
		return PaketleSonuc{}, err
	}
	geciciYol := geciciDosya.Name()
	temizle := true
	defer func() {
		if temizle {
			_ = os.Remove(geciciYol)
		}
	}()

	zw := zip.NewWriter(geciciDosya)
	yazGirdi := func(ad string, r io.Reader) error {
		h := &zip.FileHeader{
			Name:     ad,
			Method:   zip.Deflate,
			Modified: deterministikArsivZamani,
		}
		h.SetMode(0o644)
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, r)
		return err
	}

	// Deterministic sıralamayı SIGNATURE.json için de koru.
	imzaYazildi := len(imzaBayt) == 0
	for _, g := range sirali {
		if !imzaYazildi && ImzaDosyasi < g.arsivAd {
			if err := yazGirdi(ImzaDosyasi, strings.NewReader(string(imzaBayt))); err != nil {
				_ = zw.Close()
				_ = geciciDosya.Close()
				return PaketleSonuc{}, err
			}
			imzaYazildi = true
		}
		f, err := os.Open(g.kaynak)
		if err != nil {
			_ = zw.Close()
			_ = geciciDosya.Close()
			return PaketleSonuc{}, err
		}
		copyErr := yazGirdi(g.arsivAd, f)
		_ = f.Close()
		if copyErr != nil {
			_ = zw.Close()
			_ = geciciDosya.Close()
			return PaketleSonuc{}, copyErr
		}
	}
	if !imzaYazildi {
		if err := yazGirdi(ImzaDosyasi, strings.NewReader(string(imzaBayt))); err != nil {
			_ = zw.Close()
			_ = geciciDosya.Close()
			return PaketleSonuc{}, err
		}
	}

	if err := zw.Close(); err != nil {
		_ = geciciDosya.Close()
		return PaketleSonuc{}, err
	}
	if err := geciciDosya.Close(); err != nil {
		return PaketleSonuc{}, err
	}
	if err := os.Rename(geciciYol, mutlakHedef); err != nil {
		return PaketleSonuc{}, fmt.Errorf("paket yazılamadı: %w", err)
	}
	temizle = false

	p, err := Hazirla(mutlakHedef, "", "")
	if err != nil {
		_ = os.Remove(mutlakHedef)
		return PaketleSonuc{}, err
	}
	defer p.Kapat()

	st, err := os.Stat(mutlakHedef)
	if err != nil {
		return PaketleSonuc{}, err
	}
	return PaketleSonuc{
		Yol:             mutlakHedef,
		Ozet:            p.ArsivOzeti,
		WasmOzeti:       p.Ozet,
		Boyut:           st.Size(),
		DosyaSayisi:     p.DosyaSayisi,
		Imzali:          p.Imzali,
		YayinciAnahtari: p.YayinciAnahtari,
		ParmakIzi:       p.ParmakIzi,
		Dosyalar:        append([]PaketDosya(nil), p.Dosyalar...),
		Manifest:        p.Manifest,
	}, nil
}

func andYoksayKurallari(yol string) []string {
	ham, err := os.ReadFile(yol)
	if err != nil {
		return nil
	}
	var kurallar []string
	for _, satir := range strings.Split(string(ham), "\n") {
		s := strings.TrimSpace(strings.TrimSuffix(satir, "\r"))
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		kurallar = append(kurallar, filepath.ToSlash(s))
	}
	return kurallar
}

func yoksayEslesir(slashAd, taban string, dizinMi bool, kurallar []string) bool {
	for _, k := range kurallar {
		dizinKurali := strings.HasSuffix(k, "/")
		kural := strings.TrimSuffix(strings.TrimPrefix(k, "/"), "/")
		if kural == "" {
			continue
		}
		if dizinKurali && !dizinMi {
			continue
		}
		if slashAd == kural || strings.HasPrefix(slashAd, kural+"/") {
			return true
		}
		if !strings.Contains(kural, "/") {
			if ok, _ := path.Match(kural, taban); ok {
				return true
			}
		} else if ok, _ := path.Match(kural, slashAd); ok {
			return true
		}
	}
	return false
}
