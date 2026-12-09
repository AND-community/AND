package pluginmgr

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginapi"
)

// PaketleSonuc, Paketle ile üretilen taşınabilir .and paketinin özetidir.
type PaketleSonuc struct {
	Yol         string
	Ozet        string
	WasmOzeti   string
	Boyut       int64
	DosyaSayisi int
	Manifest    pluginapi.Manifest
}

// Paketle, klasor içindeki plugin.json ve WebAssembly modülünü (plugin.wasm
// ya da and-plugin-<ad>.wasm) tek bir taşınabilir .and paketine sıkıştırır,
// üretilen arşivi Hazirla ile doğrulayıp sonucu döner.
func Paketle(klasor, hedef string) (PaketleSonuc, error) {
	if strings.TrimSpace(klasor) == "" {
		return PaketleSonuc{}, errors.New(dil.T("paketlenecek klasör verilmedi"))
	}
	mutlakKlasor, err := filepath.Abs(klasor)
	if err != nil {
		return PaketleSonuc{}, err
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

	type girdi struct {
		arsivAd string
		kaynak  string
	}
	eklenecek := []girdi{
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
		if d.IsDir() {
			ad := d.Name()
			if strings.HasPrefix(ad, ".") || ad == "node_modules" || ad == "dist" || ad == "bin" {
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
			strings.HasPrefix(ad, "and-plugin-") ||
			strings.HasSuffix(kucuk, ".go") ||
			kucuk == "go.mod" || kucuk == "go.sum" || kucuk == "go.work" || kucuk == "go.work.sum" ||
			strings.HasSuffix(kucuk, ".wasm") ||
			strings.HasSuffix(kucuk, PaketUzantisi) ||
			strings.HasSuffix(kucuk, ".zip") ||
			strings.HasSuffix(kucuk, ".tar.gz") ||
			strings.HasSuffix(kucuk, ".tgz") ||
			strings.HasSuffix(kucuk, ".exe") {
			return nil
		}
		eklenecek = append(eklenecek, girdi{
			arsivAd: filepath.ToSlash(goreli),
			kaynak:  yol,
		})
		return nil
	})
	if err != nil {
		return PaketleSonuc{}, err
	}

	sort.Slice(eklenecek[2:], func(i, j int) bool {
		return eklenecek[2+i].arsivAd < eklenecek[2+j].arsivAd
	})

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
	for _, g := range eklenecek {
		bilgi, err := os.Stat(g.kaynak)
		if err != nil {
			_ = zw.Close()
			_ = geciciDosya.Close()
			return PaketleSonuc{}, err
		}
		h, err := zip.FileInfoHeader(bilgi)
		if err != nil {
			_ = zw.Close()
			_ = geciciDosya.Close()
			return PaketleSonuc{}, err
		}
		h.Name = g.arsivAd
		h.Method = zip.Deflate
		w, err := zw.CreateHeader(h)
		if err != nil {
			_ = zw.Close()
			_ = geciciDosya.Close()
			return PaketleSonuc{}, err
		}
		f, err := os.Open(g.kaynak)
		if err != nil {
			_ = zw.Close()
			_ = geciciDosya.Close()
			return PaketleSonuc{}, err
		}
		_, copyErr := io.Copy(w, f)
		_ = f.Close()
		if copyErr != nil {
			_ = zw.Close()
			_ = geciciDosya.Close()
			return PaketleSonuc{}, copyErr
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
		Yol:         mutlakHedef,
		Ozet:        p.ArsivOzeti,
		WasmOzeti:   p.Ozet,
		Boyut:       st.Size(),
		DosyaSayisi: p.DosyaSayisi,
		Manifest:    p.Manifest,
	}, nil
}
