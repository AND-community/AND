// Package wasmeklenti, taşınabilir (.and / WebAssembly) topluluk eklentilerini
// tam korumalı bir sanal alan (wazero + WASI) içinde çalıştırır.
//
// Güvenlik sınırları:
//   - Eklenti işletim sistemine, ana bilgisayardaki dosyalara veya ham ağ
//     soketlerine doğrudan erişemez; yalnızca kendi <VeriDizini>/eklentiler-veri/<Ad>
//     klasörünü "/data" olarak görür.
//   - AND API anahtarı konuk belleğine hiç verilmez; eklenti yalnızca host
//     köprüsü (and.api_cagir / and.api_oku) üzerinden yalnızca "/api/v1/..."
//     uç noktalarını çağırabilir ve izin denetimi AND API sunucusunda yapılır.
//   - Bellek üst sınırı 64 MiB (1024 WASM sayfası) ile sınırlıdır ve bağlam
//     iptal edildiğinde modül anında durdurulur.
package wasmeklenti

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental/sysfs"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

const (
	// bellekSayfaSiniri, her WASM eklentisi için azami doğrusal bellek
	// sayfasıdır (1024 × 64 KiB = 64 MiB).
	bellekSayfaSiniri = 1024
	// istekSiniri ve yanitSiniri, host API köprüsünden geçebilecek en büyük
	// tekil JSON yükünü sınırlar.
	istekSiniri = 1 << 20
	yanitSiniri = 4 << 20
)

// OturumAyar, başlatılacak WASM eklentisinin çalışma yapılandırmasıdır.
type OturumAyar struct {
	Ad           string
	WasmYolu     string
	VeriDizini   string
	AssetsDizini string
	VeriKotasi   int64
	APIAdresi    string
	APIAnahtari  string
	Dil          string
	BellekBayt   *atomic.Uint64
	Girdi        io.Reader
	Cikti        io.Writer
	Hata         io.Writer
}

type hostIstek struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Body   string `json:"body,omitempty"`
}

type hostYanit struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
	Error  string `json:"error,omitempty"`
}

type apiKopru struct {
	apiAdresi   string
	apiAnahtari string
	hc          *http.Client
	bellek      *atomic.Uint64

	mu       sync.Mutex
	sonYanit []byte
}

func (k *apiKopru) bellegiGuncelle(m api.Module) {
	if k.bellek != nil && m != nil && m.Memory() != nil {
		k.bellek.Store(uint64(m.Memory().Size()))
	}
}

func (k *apiKopru) cagir(ctx context.Context, m api.Module, reqPtr, reqLen uint32) int32 {
	k.bellegiGuncelle(m)
	if reqLen == 0 || reqLen > istekSiniri {
		return -1
	}
	ham, ok := m.Memory().Read(reqPtr, reqLen)
	if !ok {
		return -1
	}
	var istek hostIstek
	if err := json.Unmarshal(ham, &istek); err != nil {
		return -1
	}
	if !gecerliAPIIstegi(istek.Method, istek.Path) || k.apiAdresi == "" {
		return -2
	}

	var govde io.Reader
	if istek.Method == http.MethodPost && istek.Body != "" {
		govde = strings.NewReader(istek.Body)
	}
	req, err := http.NewRequestWithContext(ctx, istek.Method, "http://"+k.apiAdresi+istek.Path, govde)
	if err != nil {
		return -2
	}
	req.Header.Set("X-And-Token", k.apiAnahtari)
	if govde != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := k.hc.Do(req)
	var out hostYanit
	if err != nil {
		out = hostYanit{Status: 0, Error: err.Error()}
	} else {
		veri, rerr := io.ReadAll(io.LimitReader(resp.Body, yanitSiniri))
		_ = resp.Body.Close()
		if rerr != nil {
			out = hostYanit{Status: resp.StatusCode, Error: rerr.Error()}
		} else {
			out = hostYanit{Status: resp.StatusCode, Body: string(veri)}
		}
	}

	b, err := json.Marshal(out)
	if err != nil {
		return -3
	}
	k.mu.Lock()
	k.sonYanit = b
	k.mu.Unlock()
	return int32(len(b))
}

func (k *apiKopru) oku(_ context.Context, m api.Module, bufPtr, bufLen uint32) int32 {
	k.bellegiGuncelle(m)
	k.mu.Lock()
	veri := k.sonYanit
	k.sonYanit = nil
	k.mu.Unlock()
	if len(veri) == 0 {
		return 0
	}
	if uint32(len(veri)) > bufLen {
		return -1
	}
	if !m.Memory().Write(bufPtr, veri) {
		return -1
	}
	return int32(len(veri))
}

func gecerliAPIIstegi(method, path string) bool {
	if method != http.MethodGet && method != http.MethodPost {
		return false
	}
	if !strings.HasPrefix(path, "/api/v1/") {
		return false
	}
	if strings.Contains(path, "://") || strings.ContainsAny(path, "\r\n\\") || strings.Contains(path, "..") {
		return false
	}
	u, err := url.ParseRequestURI(path)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(u.Path, "/api/v1/") {
		return false
	}
	return true
}

// Calistir, WasmYolu'ndaki eklentiyi izole WASI sanal alanında başlatır ve
// çıkana ya da ctx iptal edilene dek sürdürür.
func Calistir(ctx context.Context, a OturumAyar) error {
	if strings.TrimSpace(a.Ad) == "" || strings.TrimSpace(a.WasmYolu) == "" {
		return errors.New("wasmeklenti: eklenti adı ya da wasm yolu boş")
	}
	wasmBayt, err := os.ReadFile(a.WasmYolu)
	if err != nil {
		return fmt.Errorf("wasmeklenti: modül okunamadı: %w", err)
	}

	fsCfg := wazero.NewFSConfig()
	kota := a.VeriKotasi
	if kota == 0 {
		kota = VeriKotasi
	}
	dataEnv := ""
	if eklentiVeri := VeriDizini(a.VeriDizini, a.Ad); eklentiVeri != "" {
		if err := os.MkdirAll(eklentiVeri, 0o700); err != nil {
			return fmt.Errorf("wasmeklenti: veri dizini oluşturulamadı: %w", err)
		}
		fsCfg = fsCfg.(sysfs.FSConfig).WithSysFSMount(yeniKotaFS(eklentiVeri, kota), "/data")
		dataEnv = "/data"
	}
	assetsDir := strings.TrimSpace(a.AssetsDizini)
	if assetsDir == "" {
		aday := filepath.Dir(a.WasmYolu)
		if st, serr := os.Stat(filepath.Join(aday, "plugin.json")); serr == nil && st.Mode().IsRegular() {
			assetsDir = aday
		}
	}
	assetsEnv := ""
	if assetsDir != "" {
		if st, serr := os.Stat(assetsDir); serr == nil && st.IsDir() {
			fsCfg = fsCfg.WithReadOnlyDirMount(assetsDir, "/assets")
			assetsEnv = "/assets"
		}
	}

	rtCfg := yeniRuntimeConfig(a.VeriDizini).
		WithCloseOnContextDone(true).
		WithMemoryLimitPages(bellekSayfaSiniri)
	rt := wazero.NewRuntimeWithConfig(ctx, rtCfg)
	defer rt.Close(context.Background())

	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return fmt.Errorf("wasmeklenti: WASI başlatılamadı: %w", err)
	}

	kopru := &apiKopru{
		apiAdresi:   a.APIAdresi,
		apiAnahtari: a.APIAnahtari,
		hc:          &http.Client{Timeout: 35 * time.Second},
		bellek:      a.BellekBayt,
	}
	if a.BellekBayt != nil {
		a.BellekBayt.Store(max(uint64(len(wasmBayt)), 64<<10))
		defer a.BellekBayt.Store(0)
	}
	if _, err := rt.NewHostModuleBuilder("and").
		NewFunctionBuilder().WithFunc(kopru.cagir).Export("api_cagir").
		NewFunctionBuilder().WithFunc(kopru.oku).Export("api_oku").
		Instantiate(ctx); err != nil {
		return fmt.Errorf("wasmeklenti: host modülü kurulamadı: %w", err)
	}

	girdi := a.Girdi
	if girdi == nil {
		girdi = bytes.NewReader(nil)
	}
	cikti := a.Cikti
	if cikti == nil {
		cikti = io.Discard
	}
	hata := a.Hata
	if hata == nil {
		hata = io.Discard
	}
	dilKodu := a.Dil
	if dilKodu == "" {
		dilKodu = "tr"
	}

	modCfg := wazero.NewModuleConfig().
		WithName(a.Ad).
		WithArgs(a.Ad).
		WithStdin(girdi).
		WithStdout(cikti).
		WithStderr(hata).
		WithFSConfig(fsCfg).
		WithSysWalltime().
		WithSysNanotime().
		WithSysNanosleep().
		WithRandSource(rand.Reader).
		WithEnv(arayuz.OrtamDegiskeni, strconv.Itoa(arayuz.Surum)).
		WithEnv(dil.OrtamDegiskeni, dilKodu).
		WithEnv("AND_DATA_DIR", dataEnv).
		WithEnv("AND_ASSETS_DIR", assetsEnv).
		WithEnv("AND_DATA_QUOTA_BYTES", strconv.FormatInt(max(kota, 0), 10)).
		WithEnv("AND_EKLENTI_AD", a.Ad).
		WithStartFunctions("_start")

	mod, err := rt.InstantiateWithConfig(ctx, wasmBayt, modCfg)
	if mod != nil {
		_ = mod.Close(context.Background())
	}
	if err != nil {
		var exitErr *sys.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 0 {
			return nil
		}
		if ctx.Err() != nil {
			return nil
		}
		return err
	}
	return nil
}
