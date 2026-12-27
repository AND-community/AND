package pluginmgr

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/pluginapi"
)

// stateMu, plugins_state.json üzerindeki oku-değiştir-yaz döngülerini
// eşzamanlı çağrılara karşı sıralar.
var stateMu sync.Mutex

type Plugin struct {
	Manifest pluginapi.Manifest
	ExePath  string
	Enabled  bool
	// Harici, eklentinin AND'la birlikte gelmediği, kullanıcının "and eklenti
	// kur" ile veri dizinine kurduğudur (bkz. kurulum.go). Böyle bir eklenti
	// başlatılmadan önce Dogrula ile denetlenir ve AND'ın güncelleyicisi ona
	// dokunmaz.
	Harici bool
	// kurulum, Harici eklentinin kurulum kaydıdır (beklenen özetler).
	kurulum *Kurulum
}

func (p *Plugin) Name() string  { return p.Manifest.Name }
func (p *Plugin) Label() string { return p.Manifest.Label }

// WasmMi, eklentinin izole WebAssembly (.and) modülü olup olmadığını bildirir.
func (p *Plugin) WasmMi() bool {
	if strings.EqualFold(filepath.Ext(p.ExePath), ".wasm") {
		return true
	}
	return p.kurulum != nil && p.kurulum.Wasm
}

// WebUIDizini, eklentinin manifest'inde geçerli bir web_ui giriş dosyası
// tanımlıysa kök dizini (<eklenti>/assets/ui) ve göreli giriş yolunu döndürür.
func (p Plugin) WebUIDizini() (kok, giris string, ok bool) {
	if p.Manifest.WebUI == "" || p.ExePath == "" {
		return "", "", false
	}
	temiz, gecerli := pluginapi.WebUIYoluTemizle(p.Manifest.WebUI)
	if !gecerli {
		return "", "", false
	}
	kok = filepath.Join(filepath.Dir(p.ExePath), "assets", "ui")
	root, err := os.OpenRoot(kok)
	if err != nil {
		return "", "", false
	}
	defer root.Close()
	st, err := root.Stat(filepath.FromSlash(temiz))
	if err != nil || !st.Mode().IsRegular() {
		return "", "", false
	}
	return kok, temiz, true
}

func (p *Plugin) Launch(apiAddr, apiToken, dataDir string, extraEnv ...string) *exec.Cmd {
	cmd := exec.Command(p.ExePath)
	cmd.Dir = filepath.Dir(p.ExePath) // her eklenti kendi dizininde çalışır
	cmd.Env = append(os.Environ(),
		"AND_API_ADDR="+apiAddr,
		"AND_API_TOKEN="+apiToken,
		"AND_DATA_DIR="+dataDir,
		// Eklenti arayüzünü AND'ın etkin dilinde açar (bkz. dil.OrtamdanAyarla).
		dil.OrtamDegiskeni+"="+dil.Etkin(),
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	return cmd
}

type pluginsState struct {
	Disabled []string `json:"disabled"`
	// Izinler, kullanıcının eklenti başına onayladığı izinlerdir (bkz.
	// pluginapi.IzinBilgileri).
	Izinler map[string][]string `json:"approved_permissions,omitempty"`
}

const stateFile = "plugins_state.json"

func Discover() []Plugin {
	andDir, err := andDizini()
	if err != nil {
		return nil
	}

	var plugins []Plugin
	gorulen := map[string]bool{}
	ekle := func(liste []Plugin) {
		for _, p := range liste {
			ad := p.Name()
			if !gorulen[ad] {
				gorulen[ad] = true
				plugins = append(plugins, p)
			}
		}
	}

	resmiDir, rerr := ResmiDizin()
	if rerr == nil && resmiDir != "" {
		ekle(discoverEklentiler(resmiDir))
	}

	// Önce Eklentiler/ alt dizinlerini tara (her eklenti kendi klasöründe)
	eklentilerDir := filepath.Join(andDir, "Eklentiler")
	if resmiDir == "" || filepath.Clean(eklentilerDir) != filepath.Clean(resmiDir) {
		ekle(discoverEklentiler(eklentilerDir))
	}

	// Geriye dönük uyumluluk: AND dizininde de ara; zaten bulunanları atla
	ekle(discoverAndDir(andDir))

	return plugins
}

// DiscoverWithState, AND'la gelen eklentileri ve veri dizinine dışarıdan
// kurulmuş olanları bulur, kullanıcının açık/kapalı seçimini uygular.
func DiscoverWithState(dataDir string) []Plugin {
	plugins := Discover()
	plugins = append(plugins, discoverHarici(dataDir, plugins)...)
	if len(plugins) == 0 {
		return plugins
	}
	applyState(plugins, loadState(dataDir))
	return plugins
}

func Toggle(plugins []Plugin, name string) {
	for i := range plugins {
		if plugins[i].Name() == name {
			plugins[i].Enabled = !plugins[i].Enabled
			return
		}
	}
}

func SaveState(plugins []Plugin, dataDir string) error {
	if dataDir == "" {
		return nil
	}
	stateMu.Lock()
	defer stateMu.Unlock()

	// Mevcut durumu koru: listede bulunmayan (ör. mobilde olmayan masaüstü
	// eklentileri) eklentilerin kapalı kayıtları silinmez.
	st, err := loadStateLocked(dataDir)
	if err != nil {
		return err
	}
	guncel := make(map[string]bool, len(plugins))
	for _, p := range plugins {
		guncel[p.Name()] = p.Enabled
	}
	disabled := make([]string, 0, len(st.Disabled)+len(plugins))
	gorulen := map[string]bool{}
	for _, ad := range st.Disabled {
		if etkin, varMi := guncel[ad]; varMi && etkin {
			continue
		}
		if !gorulen[ad] {
			disabled = append(disabled, ad)
			gorulen[ad] = true
		}
	}
	for _, p := range plugins {
		if !p.Enabled && !gorulen[p.Name()] {
			disabled = append(disabled, p.Name())
			gorulen[p.Name()] = true
		}
	}
	st.Disabled = disabled
	return writeState(dataDir, st)
}

func writeState(dataDir string, st pluginsState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return dosya.AtomikYaz(filepath.Join(dataDir, stateFile), data, 0o600)
}

// IzinOnayli, kullanıcının eklenti için istenen izinlerin hepsini daha önce
// onaylayıp onaylamadığını söyler. İzin istemeyen eklenti için her zaman
// true'dur. Eklenti bir güncellemede yeni bir izin isterse yeniden sorulur.
func IzinOnayli(dataDir, eklenti string, istenen []string) bool {
	if len(istenen) == 0 {
		return true
	}
	onayli := map[string]bool{}
	for _, iz := range loadState(dataDir).Izinler[eklenti] {
		onayli[iz] = true
	}
	for _, iz := range istenen {
		if !onayli[iz] {
			return false
		}
	}
	return true
}

// OnayliIzinler, eklenti için onaylanmış izinlerdir.
func OnayliIzinler(dataDir, eklenti string) []string {
	return loadState(dataDir).Izinler[eklenti]
}

// IzinOnayla, eklenti için onaylanan izinleri (öncekilerin yerine) kaydeder.
func IzinOnayla(dataDir, eklenti string, izinler []string) error {
	if dataDir == "" {
		return nil
	}
	stateMu.Lock()
	defer stateMu.Unlock()
	st, err := loadStateLocked(dataDir)
	if err != nil {
		return err
	}
	if st.Izinler == nil {
		st.Izinler = map[string][]string{}
	}
	st.Izinler[eklenti] = append([]string(nil), izinler...)
	return writeState(dataDir, st)
}

// IzinleriGeriAl, eklentinin izin onayını siler; bir sonraki açılışta
// kullanıcıya yeniden sorulur.
func IzinleriGeriAl(dataDir, eklenti string) error {
	if dataDir == "" {
		return nil
	}
	stateMu.Lock()
	defer stateMu.Unlock()
	st, err := loadStateLocked(dataDir)
	if err != nil {
		return err
	}
	if _, ok := st.Izinler[eklenti]; !ok {
		return nil
	}
	delete(st.Izinler, eklenti)
	return writeState(dataDir, st)
}

// Uyumlu, eklentinin bu AND'ın eklenti API'siyle çalışıp çalışamayacağını
// söyler: manifest'teki min_api, AND'ın APIVersion'ından büyükse eklenti
// daha yeni bir AND ister.
func Uyumlu(p Plugin) error {
	if p.Manifest.MinAPI > pluginapi.APIVersion {
		return errors.New(dil.F("%s daha yeni bir AND istiyor (eklenti API %d, bu AND %d); AND'ı güncelle",
			p.Manifest.GorunenAd(), p.Manifest.MinAPI, pluginapi.APIVersion))
	}
	return nil
}

// yuklenmezMi, diskte eski bir sürümden kalsa da yüklenmemesi gereken adları
// bildirir: artık AND çekirdeğine gömülü olan "forum" ve AND'dan kaldırılan
// eklentiler (bkz. kaldirilanAdlar).
func yuklenmezMi(ad string) bool {
	return ad == "forum" || kaldirilanEklentiMi(ad)
}

// discoverEklentiler her alt dizinde plugin.json + and-plugin-<isim>[.exe] arar.
func discoverEklentiler(eklentilerDir string) []Plugin {
	entries, err := os.ReadDir(eklentilerDir)
	if err != nil {
		return nil
	}

	var plugins []Plugin
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		subDir := filepath.Join(eklentilerDir, e.Name())

		// plugin.json manifest dosyasını oku
		data, err := os.ReadFile(filepath.Join(subDir, "plugin.json"))
		if err != nil {
			continue
		}
		var m pluginapi.Manifest
		if err := json.Unmarshal(data, &m); err != nil || m.Name == "" {
			continue
		}
		sanitizeManifest(&m)
		if yuklenmezMi(m.Name) {
			continue
		}

		// Binary'yi bul: and-plugin-<isim> ya da and-plugin-<isim>.exe
		base := "and-plugin-" + m.Name
		exePath := filepath.Join(subDir, base)
		if _, err := os.Stat(exePath); os.IsNotExist(err) {
			exePath += ".exe"
			if _, err := os.Stat(exePath); os.IsNotExist(err) {
				continue // binary yok; bu eklenti çalıştırılamaz
			}
		}

		plugins = append(plugins, Plugin{Manifest: m, ExePath: exePath, Enabled: true})
	}
	return plugins
}

// discoverAndDir AND binary'si ile aynı dizindeki eski tarz and-plugin-* dosyalarını arar.
func discoverAndDir(dir string) []Plugin {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var plugins []Plugin
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		baseName := strings.TrimSuffix(name, ".exe")
		if !strings.HasPrefix(baseName, "and-plugin-") {
			continue
		}
		exeFile := filepath.Join(dir, name)
		m, err := getManifest(exeFile)
		if err != nil || yuklenmezMi(m.Name) {
			continue
		}
		plugins = append(plugins, Plugin{Manifest: m, ExePath: exeFile, Enabled: true})
	}
	return plugins
}

func loadState(dataDir string) pluginsState {
	stateMu.Lock()
	defer stateMu.Unlock()
	st, err := loadStateLocked(dataDir)
	if err != nil {
		return pluginsState{}
	}
	return st
}

func loadStateLocked(dataDir string) (pluginsState, error) {
	if dataDir == "" {
		return pluginsState{}, nil
	}
	yol := filepath.Join(dataDir, stateFile)
	data, err := os.ReadFile(yol)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return pluginsState{}, nil
		}
		return pluginsState{}, err
	}
	var st pluginsState
	if err := json.Unmarshal(data, &st); err != nil {
		// Bir sonraki SaveState bunun üzerine yazmasın.
		_, _ = dosya.KenaraAl(yol, "bozuk")
		return pluginsState{}, nil
	}
	st.Disabled = slices.Clone(st.Disabled)
	return st, nil
}

// ApplySavedState, veri dizinindeki kayıtlı devre dışı bırakma durumunu
// (plugins_state.json) verilen eklenti listesine uygular. Mobil gibi
// gömülü eklenti kullanan ortamlarda kapatılan eklentilerin yeniden açılmasını
// önler.
func ApplySavedState(plugins []Plugin, dataDir string) {
	if len(plugins) == 0 || dataDir == "" {
		return
	}
	applyState(plugins, loadState(dataDir))
}

func applyState(plugins []Plugin, st pluginsState) {
	disabled := make(map[string]bool, len(st.Disabled))
	for _, name := range st.Disabled {
		disabled[name] = true
	}
	for i := range plugins {
		plugins[i].Enabled = !disabled[plugins[i].Name()]
	}
}

// getManifest, exePath'in yanındaki <isim>.json sidecar manifest dosyasını
// okur.
//
// ÖNCEDEN, sidecar bulunamazsa exePath "--manifest" argümanıyla
// ÇALIŞTIRILARAK bir manifest istenirdi — bu, AND'ın kendi binary dizinine
// (ör. bir arşivden çıkarılmış kötü amaçlı bir dosya, ya da o dizine
// yazabilen başka bir yerel süreç tarafından bırakılmış bir dosya)
// "and-plugin-" önekiyle YERLEŞTİRİLEN herhangi bir dosyanın, kullanıcı onayı
// ya da imza/checksum kontrolü olmadan, AND'ın kendi yetkileriyle
// ÇALIŞTIRILMASINA yol açıyordu — yalnızca AND'ı başlatmak ya da eklenti
// listesini yenilemek yeterliydi. README'nin belgelediği iş akışı zaten
// sidecar JSON'ı yalnızca BİR KEZ, geliştirme sırasında üretmeyi öngörüyor
// (`./and-plugin-x --manifest > and-plugin-x.json`) — bu yüzden çalışma
// zamanında tekrar çalıştırmaya hiç gerek yok. Artık sidecar yoksa bu
// "eklenti" sessizce atlanır (discoverAndDir), asla çalıştırılmaz.
func getManifest(exePath string) (pluginapi.Manifest, error) {
	jsonPath := strings.TrimSuffix(exePath, ".exe") + ".json"
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return pluginapi.Manifest{}, fmt.Errorf("pluginmgr: sidecar manifest yok (%s): %w", jsonPath, err)
	}
	var m pluginapi.Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return pluginapi.Manifest{}, err
	}
	if m.Name == "" {
		return pluginapi.Manifest{}, fmt.Errorf("pluginmgr: manifest name alanı boş")
	}
	sanitizeManifest(&m)
	return m, nil
}

// sanitizeManifest, bir manifest'in TUI'de doğrudan (hiç eklenti
// çalıştırılmadan, yalnızca dosya varlığıyla) görüntülenen alanlarından
// yazdırılamayan kontrol karakterlerini (ESC/ANSI/OSC kaçış dizileri dahil)
// temizler. Bunlar temizlenmezse bir plugin.json — imleç hareketi, ekran
// temizleme, terminal başlığı/pano manipülasyonu (OSC) içeren ya da başka bir
// eklentinin adını taklit eden bir Label ile — AND'ın kendi menüsünü
// yönlendirebilirdi.
func sanitizeManifest(m *pluginapi.Manifest) {
	m.Name = sanitizeManifestText(m.Name)
	m.Label = sanitizeManifestText(m.Label)
	m.Version = sanitizeManifestText(m.Version)
	m.Description = sanitizeManifestText(m.Description)
	m.Author = sanitizeManifestText(m.Author)
	m.Category = sanitizeManifestText(m.Category)
	m.Translations = manifestCevirileriTemizle(m.Translations)
	// Tanınmayan izin adları hiçbir şeye yetki vermez; onay ekranında da
	// gösterilmesinler diye burada atılır.
	m.Permissions = pluginapi.BilinenIzinler(m.Permissions)
	if len(m.Domains) > 0 {
		temiz := make([]string, 0, min(len(m.Domains), 16))
		gorulen := map[string]bool{}
		for _, d := range m.Domains {
			if t, ok := pluginapi.AlanAdiTemizle(d); ok && !gorulen[t] {
				gorulen[t] = true
				temiz = append(temiz, t)
				if len(temiz) >= 16 {
					break
				}
			}
		}
		m.Domains = temiz
	}
	if m.ScheduleSeconds <= 0 {
		m.ScheduleSeconds = 0
	} else if m.ScheduleSeconds < 60 {
		m.ScheduleSeconds = 60
	} else if m.ScheduleSeconds > 86400 {
		m.ScheduleSeconds = 86400
	}
	if m.WebUI != "" {
		if temiz, ok := pluginapi.WebUIYoluTemizle(m.WebUI); ok {
			m.WebUI = temiz
		} else {
			m.WebUI = ""
		}
	}
}

// manifestCevirileriTemizle, manifest'in ad ve açıklama çevirilerini aynı
// kurallarla temizler; tanınmayan dilleri ve boş kalanları atar.
func manifestCevirileriTemizle(ham map[string]pluginapi.ManifestMetni) map[string]pluginapi.ManifestMetni {
	var temiz map[string]pluginapi.ManifestMetni
	for _, d := range dil.Diller {
		m := ham[d.Kod]
		m.Label, m.Description = sanitizeManifestText(m.Label), sanitizeManifestText(m.Description)
		if m == (pluginapi.ManifestMetni{}) {
			continue
		}
		if temiz == nil {
			temiz = map[string]pluginapi.ManifestMetni{}
		}
		temiz[d.Kod] = m
	}
	return temiz
}

func sanitizeManifestText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == 0x1b: // ESC — ANSI/OSC kaçış dizilerinin başlangıcı
			continue
		case r < 0x20: // C0 kontrol karakterleri (yeni satır/tab dahil — tek satırlık alanlar)
			continue
		case r >= 0x7f && r <= 0x9f: // DEL + C1 kontrol karakterleri
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}
