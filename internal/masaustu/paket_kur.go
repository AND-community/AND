package masaustu

// paket_kur.go — dışarıdan yüklenen / çift tıklanan / https bağlantısıyla
// gelen topluluk eklenti paketlerinin (.and / .zip / .tar.gz) masaüstü ve
// mobil arayüzden önizlenip kurulması.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/pluginui"
)

const (
	eklentiDevirDosyasi = "eklenti_devir"
	enFazlaYuklemeBayt  = 32 << 20
)

type paketOnizleme struct {
	ID               string                 `json:"id"`
	Ad               string                 `json:"ad"`
	Etiket           string                 `json:"etiket"`
	Aciklama         string                 `json:"aciklama,omitempty"`
	Surum            string                 `json:"surum,omitempty"`
	Yazar            string                 `json:"yazar,omitempty"`
	Kategori         string                 `json:"kategori"`
	KategoriKodu     string                 `json:"kategoriKodu"`
	Wasm             bool                   `json:"wasm"`
	Platform         string                 `json:"platform"`
	Boyut            int64                  `json:"boyut"`
	DosyaSayisi      int                    `json:"dosyaSayisi"`
	Ozet             string                 `json:"ozet"`
	ArsivOzeti       string                 `json:"arsivOzeti,omitempty"`
	Imzali           bool                   `json:"imzali,omitempty"`
	YayinciParmakIzi string                 `json:"yayinciParmakIzi,omitempty"`
	Simge            string                 `json:"simge,omitempty"`
	TOFUUyari        string                 `json:"tofuUyari,omitempty"`
	Dosyalar         []pluginmgr.PaketDosya `json:"dosyalar,omitempty"`
	Izinler          []izinOzeti            `json:"izinler,omitempty"`
	YeniIzinler      []izinOzeti            `json:"yeniIzinler,omitempty"`
	Uyarilar         []string               `json:"uyarilar,omitempty"`
	Guncelleme       bool                   `json:"guncelleme,omitempty"`
	EskiSurum        string                 `json:"eskiSurum,omitempty"`
	Kaynak           string                 `json:"kaynak,omitempty"`
}

type paketYonetimi struct {
	mu          sync.Mutex
	bekleyenYol string
	aktif       *paketAday
}

type paketAday struct {
	id       string
	paket    *pluginmgr.Paket
	onizleme paketOnizleme
}

func yeniPaketYonetimi() *paketYonetimi {
	return &paketYonetimi{}
}

func (y *paketYonetimi) kapat() {
	if y == nil {
		return
	}
	y.mu.Lock()
	a := y.aktif
	y.aktif = nil
	y.bekleyenYol = ""
	y.mu.Unlock()
	if a != nil && a.paket != nil {
		_ = a.paket.Kapat()
	}
}

func (y *paketYonetimi) yerlestir(a *paketAday) {
	y.mu.Lock()
	eski := y.aktif
	y.aktif = a
	y.mu.Unlock()
	if eski != nil && eski.paket != nil && (a == nil || eski.paket != a.paket) {
		_ = eski.paket.Kapat()
	}
}

func (y *paketYonetimi) al(id string) (*paketAday, bool) {
	y.mu.Lock()
	defer y.mu.Unlock()
	if y.aktif == nil || y.aktif.id != id {
		return nil, false
	}
	a := y.aktif
	y.aktif = nil
	return a, true
}

func (u *Uygulama) yeniAdayOlustur(p *pluginmgr.Paket) *paketAday {
	var b [8]byte
	_, _ = rand.Read(b[:])
	id := hex.EncodeToString(b[:])

	m := p.Manifest
	etiket := pluginui.Safe(m.Label)
	if etiket == "" {
		etiket = m.Name
	}
	k, _ := pluginapi.EklentiKategorisiBul(m.Category)
	eski, guncelleme := pluginmgr.Kurulumlar(u.dir)[m.Name]
	var yeniIzinKodlari []string
	if guncelleme && len(m.Permissions) > 0 {
		onayli := map[string]bool{}
		for _, iz := range pluginmgr.OnayliIzinler(u.dir, m.Name) {
			onayli[iz] = true
		}
		for _, iz := range m.Permissions {
			if !onayli[iz] {
				yeniIzinKodlari = append(yeniIzinKodlari, iz)
			}
		}
	}

	onizleme := paketOnizleme{
		ID:               id,
		Ad:               m.Name,
		Etiket:           etiket,
		Aciklama:         pluginui.Safe(m.Description),
		Surum:            pluginui.Safe(m.Version),
		Yazar:            pluginui.Safe(m.Author),
		Kategori:         dil.T(k.Baslik),
		KategoriKodu:     m.Category,
		Wasm:             p.Wasm,
		Platform:         p.Platform,
		Boyut:            p.Boyut,
		DosyaSayisi:      p.DosyaSayisi,
		Ozet:             p.Ozet,
		ArsivOzeti:       p.ArsivOzeti,
		Imzali:           p.Imzali,
		YayinciParmakIzi: p.ParmakIzi,
		Simge:            p.Simge,
		TOFUUyari:        pluginmgr.TOFUHatasi(u.dir, p),
		Dosyalar:         append([]pluginmgr.PaketDosya(nil), p.Dosyalar...),
		Izinler:          izinOzetleri(m.Permissions),
		YeniIzinler:      izinOzetleri(yeniIzinKodlari),
		Uyarilar:         append([]string(nil), p.Uyarilar...),
		Guncelleme:       guncelleme,
		EskiSurum:        strings.TrimPrefix(eski.Surum, "v"),
		Kaynak:           filepath.Base(p.Kaynak),
	}
	return &paketAday{id: id, paket: p, onizleme: onizleme}
}

// EklentiPaketiAc, yerel bir .and / arşiv paketini açıp doğrular, mevcutsa
// masaüstü penceresini öne getirir ve arayüze onay diyaloğu gönderir.
// Çekirdek henüz başlamadıysa paket beklemeye alınır.
func (u *Uygulama) EklentiPaketiAc(yol string) error {
	if u == nil || strings.TrimSpace(yol) == "" {
		return errors.New(dil.T("kurulacak paket verilmedi"))
	}
	if u.cek.Load() == nil {
		u.paketler.mu.Lock()
		u.paketler.bekleyenYol = yol
		u.paketler.mu.Unlock()
		if u.pen != nil {
			u.pen.oneGetir()
		}
		return nil
	}
	p, err := pluginmgr.Hazirla(yol, pluginmgr.KullaniciDizini(u.dir), "")
	if err != nil {
		if u.pen != nil {
			u.pen.oneGetir()
		}
		u.yayin.gonder("eklenti-paket-hata", err.Error())
		return err
	}
	aday := u.yeniAdayOlustur(p)
	u.paketler.yerlestir(aday)
	if u.pen != nil {
		u.pen.oneGetir()
	}
	u.yayin.gonder("eklenti-paket", aday.onizleme)
	return nil
}

func (u *Uygulama) bekleyenPaketiHazirla(d *cekirdek) {
	if d == nil {
		return
	}
	u.paketler.mu.Lock()
	yol := u.paketler.bekleyenYol
	u.paketler.bekleyenYol = ""
	u.paketler.mu.Unlock()
	if yol == "" {
		return
	}
	_ = u.EklentiPaketiAc(yol)
}

func (u *Uygulama) paketYukle(w http.ResponseWriter, r *http.Request, _ *cekirdek) {
	if err := r.ParseMultipartForm(enFazlaYuklemeBayt); err != nil {
		hataYaz(w, http.StatusBadRequest, dil.T("Paket okunamadı."))
		return
	}
	f, header, err := r.FormFile("dosya")
	if err != nil {
		hataYaz(w, http.StatusBadRequest, dil.T("Kurulacak paket dosyası seçilmedi."))
		return
	}
	defer f.Close()

	p, err := pluginmgr.HazirlaOkuyucu(f, header.Filename, pluginmgr.KullaniciDizini(u.dir), "")
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	aday := u.yeniAdayOlustur(p)
	u.paketler.yerlestir(aday)
	jsonYaz(w, map[string]any{"paket": aday.onizleme})
}

func (u *Uygulama) paketAdres(w http.ResponseWriter, r *http.Request, _ *cekirdek) {
	var istek struct {
		Adres  string `json:"adres"`
		SHA256 string `json:"sha256"`
	}
	if jsonOku(r, &istek) != nil || strings.TrimSpace(istek.Adres) == "" {
		hataYaz(w, http.StatusBadRequest, dil.T("Geçerli bir HTTPS adresi gir."))
		return
	}
	p, err := pluginmgr.Hazirla(strings.TrimSpace(istek.Adres), pluginmgr.KullaniciDizini(u.dir), istek.SHA256)
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	aday := u.yeniAdayOlustur(p)
	u.paketler.yerlestir(aday)
	jsonYaz(w, map[string]any{"paket": aday.onizleme})
}

func (u *Uygulama) eklentiGuncelleDenetle(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Ad string `json:"ad"`
	}
	if jsonOku(r, &istek) != nil || strings.TrimSpace(istek.Ad) == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	kb, ok := pluginmgr.Kurulumlar(u.dir)[istek.Ad]
	if !ok {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	if strings.TrimSpace(kb.UpdateURL) == "" {
		hataYaz(w, http.StatusBadRequest, dil.T("Bu eklenti için güncelleme adresi (update_url) tanımlı değil."))
		return
	}

	p, err := pluginmgr.Hazirla(kb.UpdateURL, pluginmgr.KullaniciDizini(u.dir), "")
	if err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}
	if p.Manifest.Name != kb.Ad {
		_ = p.Kapat()
		hataYaz(w, http.StatusBadRequest, dil.F("Güncelleme paketindeki eklenti adı eşleşmiyor (%s).", p.Manifest.Name))
		return
	}
	etiket := p.Manifest.Label
	if etiket == "" {
		etiket = kb.Ad
	}
	if p.Ozet == kb.Ozet && p.Manifest.Version == kb.Surum && (kb.ArsivOzeti == "" || p.ArsivOzeti == kb.ArsivOzeti) {
		_ = p.Kapat()
		jsonYaz(w, map[string]any{
			"guncel": true,
			"mesaj":  dil.F("%s zaten güncel (v%s).", pluginui.Safe(etiket), strings.TrimPrefix(kb.Surum, "v")),
		})
		return
	}
	aday := u.yeniAdayOlustur(p)
	u.paketler.yerlestir(aday)
	jsonYaz(w, map[string]any{
		"guncel": false,
		"paket":  aday.onizleme,
	})
}

func (u *Uygulama) paketBekleyen(w http.ResponseWriter, _ *http.Request, _ *cekirdek) {
	u.paketler.mu.Lock()
	var oz *paketOnizleme
	if u.paketler.aktif != nil {
		o := u.paketler.aktif.onizleme
		oz = &o
	}
	u.paketler.mu.Unlock()
	if oz == nil {
		jsonYaz(w, map[string]any{"paket": nil})
		return
	}
	jsonYaz(w, map[string]any{"paket": oz})
}

func (u *Uygulama) paketOnayla(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		ID                  string `json:"id"`
		Onay                bool   `json:"onay"`
		AnahtarDegisimiOnay bool   `json:"anahtarDegisimiOnay"`
	}
	if jsonOku(r, &istek) != nil || strings.TrimSpace(istek.ID) == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	aday, ok := u.paketler.al(istek.ID)
	if !ok {
		hataYaz(w, http.StatusNotFound, dil.T("Bu paket isteği artık açık değil."))
		return
	}
	defer aday.paket.Kapat()
	if !istek.Onay {
		jsonYaz(w, map[string]any{"kuruldu": false})
		return
	}
	if !u.resmi.isMu.TryLock() {
		hataYaz(w, http.StatusConflict, dil.T("Başka bir eklenti kuruluyor ya da kaldırılıyor; bitince yeniden dene."))
		return
	}
	defer u.resmi.isMu.Unlock()

	ad := aday.paket.Manifest.Name
	aday.paket.AnahtarDegisimiIzinli = istek.AnahtarDegisimiOnay
	// Güncellemede eski sürüm çalışıyorsa önce durdurulur.
	u.eklentiDurdurBekle(ad)

	k, guncelleme, err := pluginmgr.Kur(u.dir, aday.paket)
	if err != nil {
		hataYaz(w, http.StatusConflict, err.Error())
		return
	}

	var yeni *pluginmgr.Plugin
	for _, p := range pluginmgr.DiscoverHarici(u.dir, nil) {
		if p.Name() == k.Ad {
			cp := p
			yeni = &cp
			break
		}
	}
	if yeni == nil {
		hataYaz(w, http.StatusInternalServerError, dil.F("%s kuruldu ama AND onu bulamadı; AND'ı yeniden başlat.", k.Ad))
		return
	}
	yeni.Enabled = true

	d.mu.Lock()
	d.eklentiler = slices.DeleteFunc(d.eklentiler, func(p pluginmgr.Plugin) bool { return p.Harici && p.Name() == k.Ad })
	d.eklentiler = append(d.eklentiler, *yeni)
	_ = pluginmgr.SaveState(d.eklentiler, u.dir)
	d.mu.Unlock()
	if d.EklentiKapsami != nil {
		d.EklentiKapsami(yeni.Name(), pluginmgr.AnahtarParmakIzi(k.YayinciAnahtari), yeni.Manifest.Domains)
	}

	menu := d.menuEklentileri()
	u.yayin.gonder("menu", menu)
	if d.Bildirim != nil {
		u.yayin.gonder("bildirim", bildirim.Olay{
			Tur:       bildirim.OlayAyarlar,
			Okunmamis: d.gecerliOkunmamisSayisi(),
			Ayarlar:   d.Bildirim.Ayarlar(),
		})
	}
	mesaj := dil.F("%s kuruldu.", etiketi(*yeni))
	if guncelleme {
		mesaj = dil.F("%s güncellendi.", etiketi(*yeni))
	}
	jsonYaz(w, map[string]any{
		"kuruldu": true,
		"ad":      yeni.Name(),
		"menu":    menu,
		"mesaj":   mesaj,
		"izinli":  len(yeni.Manifest.Permissions) == 0 || pluginmgr.IzinOnayli(u.dir, k.Ad, yeni.Manifest.Permissions),
	})
}

// ── İkinci süreçten .and paketi devretme ─────────────────────────────────────

func (u *Uygulama) eklentiDevirBaslat() {
	if u.dir == "" || u.sv == nil || u.sv.devirAnahtari == "" {
		return
	}
	_, port, _ := strings.Cut(u.sv.adres, ":")
	if port == "" {
		return
	}
	_ = dosya.AtomikYaz(filepath.Join(u.dir, eklentiDevirDosyasi), []byte(port+" "+u.sv.devirAnahtari+"\n"), 0o600)
}

func (u *Uygulama) eklentiDevirKapat() {
	if u.dir == "" {
		return
	}
	_ = os.Remove(filepath.Join(u.dir, eklentiDevirDosyasi))
}

// EklentiDevret, çift tıklamayla başlatılan ikinci AND sürecinden gelen
// yerel .and paketi yolunu zaten açık olan AND penceresine iletir.
func EklentiDevret(dataDir, yol string) bool {
	if dataDir == "" || strings.TrimSpace(yol) == "" {
		return false
	}
	icerik, err := os.ReadFile(filepath.Join(dataDir, eklentiDevirDosyasi))
	if err != nil {
		return false
	}
	alanlar := strings.Fields(string(icerik))
	if len(alanlar) != 2 {
		return false
	}
	govde, _ := json.Marshal(map[string]string{"yol": yol})
	ctx, iptal := context.WithTimeout(context.Background(), 3*time.Second)
	defer iptal()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://127.0.0.1:"+alanlar[0]+"/devir/eklenti", bytes.NewReader(govde))
	if err != nil {
		return false
	}
	req.Header.Set("X-AND-Devir", alanlar[1])
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (u *Uygulama) eklentiDevirAl(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "" || u.sv == nil ||
		subtle.ConstantTimeCompare([]byte(r.Header.Get("X-AND-Devir")), []byte(u.sv.devirAnahtari)) != 1 {
		http.Error(w, "", http.StatusForbidden)
		return
	}
	var istek struct {
		Yol string `json:"yol"`
	}
	if jsonOku(r, &istek) != nil || strings.TrimSpace(istek.Yol) == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	go func() { _ = u.EklentiPaketiAc(istek.Yol) }()
	jsonYaz(w, map[string]bool{"tamam": true})
}

// MevcutPencereyiGosterDizinde, önce yerel pencereyi öne getirmeyi dener
// (Windows'ta Win32 FindWindowW); yoksa veri dizinindeki yerel devir
// dosyası üzerinden zaten çalışan AND sürecine /devir/one-getir isteği
// gönderir (Linux/macOS tek örnek odaklama).
func MevcutPencereyiGosterDizinde(dataDir string) bool {
	if MevcutPencereyiGoster() {
		return true
	}
	return pencereOneGetirDevret(dataDir)
}

func pencereOneGetirDevret(dataDir string) bool {
	if dataDir == "" {
		return false
	}
	icerik, err := os.ReadFile(filepath.Join(dataDir, eklentiDevirDosyasi))
	if err != nil {
		return false
	}
	alanlar := strings.Fields(string(icerik))
	if len(alanlar) != 2 {
		return false
	}
	ctx, iptal := context.WithTimeout(context.Background(), 2*time.Second)
	defer iptal()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://127.0.0.1:"+alanlar[0]+"/devir/one-getir", bytes.NewReader([]byte("{}")))
	if err != nil {
		return false
	}
	req.Header.Set("X-AND-Devir", alanlar[1])
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (u *Uygulama) pencereOneGetirDevirAl(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "" || u.sv == nil ||
		subtle.ConstantTimeCompare([]byte(r.Header.Get("X-AND-Devir")), []byte(u.sv.devirAnahtari)) != 1 {
		http.Error(w, "", http.StatusForbidden)
		return
	}
	if u.pen != nil {
		u.pen.oneGetir()
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}
