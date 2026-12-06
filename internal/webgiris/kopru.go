package webgiris

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/AND-community/AND/giris"
	"github.com/lucian95511/and/internal/dosya"
	"golang.org/x/net/publicsuffix"
)

// devirDosyasi, and:// bağlantısını çalışan AND'a ileten ikinci sürecin
// okuduğu anahtardır (yalnızca bu kullanıcı okuyabilir; web sayfaları
// okuyamaz).
const devirDosyasi = "giris_devir.anahtar"

// dinle, yerel köprüyü sıradaki ilk boş portta açar.
func (s *Servis) dinle() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dinleyici != nil {
		return nil
	}
	var son error
	for _, p := range s.portlar {
		l, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(p))
		if err != nil {
			son = err
			continue
		}
		s.devir = rastgeleKimlik() + rastgeleKimlik()
		if err := dosya.AtomikYaz(filepath.Join(s.dataDir, devirDosyasi), []byte(strconv.Itoa(p)+" "+s.devir), 0o600); err != nil {
			l.Close()
			return err
		}
		s.dinleyici, s.port = l, p
		s.sunucu = &http.Server{Handler: http.HandlerFunc(s.kopru), ReadHeaderTimeout: 10 * time.Second}
		go func(srv *http.Server, l net.Listener) { _ = srv.Serve(l) }(s.sunucu, l)
		return nil
	}
	return fmt.Errorf("yerel köprü portları dolu (%v): %w", s.portlar, son)
}

// durdur, köprüyü kapatır.
func (s *Servis) durdur() {
	s.mu.Lock()
	srv := s.sunucu
	s.sunucu, s.dinleyici, s.port = nil, nil, 0
	s.mu.Unlock()
	if srv != nil {
		_ = srv.Close()
		_ = os.Remove(filepath.Join(s.dataDir, devirDosyasi))
	}
}

func jsonYaz(w http.ResponseWriter, kod int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(kod)
	_ = json.NewEncoder(w).Encode(v)
}

func hataYaz(w http.ResponseWriter, kod int, hata string) {
	jsonYaz(w, kod, map[string]string{"hata": hata})
}

// kokenKabul, tarayıcının bildirdiği kökeni kabul edilebiliyorsa normalleştirir.
func (s *Servis) kokenKabul(origin string) (string, bool) {
	if origin == "" || origin == "null" {
		return "", false
	}
	s.mu.Lock()
	gel := s.ayar.Gelistirici
	s.mu.Unlock()
	k, err := giris.KokenNormalize(origin, gel)
	return k, err == nil
}

// hostYerel, isteğin köprünün kendi adresine (127.0.0.1, localhost ya da
// [::1] ve dinlenen kapı) yapılıp yapılmadığıdır. Başka ad, DNS yeniden
// bağlamayla 127.0.0.1'e çözülen bir sitedir: reddedilir.
func (s *Servis) hostYerel(host string) bool {
	ad, kapi, err := net.SplitHostPort(host)
	if err != nil || kapi != strconv.Itoa(s.Port()) {
		return false
	}
	switch strings.ToLower(ad) {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

// kopru, yerel köprünün HTTP işleyicisidir. Yalnızca tarayıcıdan (Origin
// başlıklı) POST /giris/v1 ve ön kontrolü kabul eder; devir ucu (devir.go)
// da buradan geçer.
func (s *Servis) kopru(w http.ResponseWriter, r *http.Request) {
	if !s.hostYerel(r.Host) {
		hataYaz(w, http.StatusMisdirectedRequest, "host")
		return
	}
	if r.URL.Path == "/giris/v1/devir" {
		s.devirAl(w, r)
		return
	}
	if r.URL.Path != "/giris/v1" {
		http.NotFound(w, r)
		return
	}
	koken, ok := s.kokenKabul(r.Header.Get("Origin"))
	if !ok {
		hataYaz(w, http.StatusBadRequest, "koken")
		return
	}
	h := w.Header()
	h.Set("Access-Control-Allow-Origin", koken)
	h.Set("Vary", "Origin")
	if r.Method == http.MethodOptions {
		h.Set("Access-Control-Allow-Methods", "POST")
		h.Set("Access-Control-Allow-Headers", "Content-Type")
		h.Set("Access-Control-Allow-Private-Network", "true")
		h.Set("Access-Control-Max-Age", "600")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		hataYaz(w, http.StatusMethodNotAllowed, "bicim")
		return
	}
	var ist giris.Istek
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, govdeSiniri)).Decode(&ist); err != nil {
		hataYaz(w, http.StatusBadRequest, "bicim")
		return
	}
	if err := s.istekDenetle(ist, koken); err != nil {
		hataYaz(w, http.StatusBadRequest, err.Error())
		return
	}

	s.mu.Lock()
	if s.kimlik == nil {
		s.mu.Unlock()
		hataYaz(w, http.StatusServiceUnavailable, "kilitli")
		return
	}
	if sec, ok := s.hatirlananSecim(ist); ok {
		s.mu.Unlock()
		belge, err := s.belgeUret(ist, giris.KanalYerel, sec)
		if err != nil {
			hataYaz(w, http.StatusInternalServerError, "genel")
			return
		}
		s.olay(Olay{Bildirim: girisBildirimi(ist.Alan)})
		jsonYaz(w, http.StatusOK, map[string]string{"belge": belge})
		return
	}
	if kod := s.sinirAsildi(koken); kod != "" {
		s.mu.Unlock()
		durum := http.StatusTooManyRequests
		if kod == "bekleyen" {
			durum = http.StatusConflict
		}
		hataYaz(w, durum, kod)
		return
	}
	s.sira++
	_, ilkDegil := s.siteler[ist.Alan]
	b := &bekleyen{koken: koken, karar: make(chan Secim, 1), onay: Onay{ID: rastgeleKimlik(), Istek: ist,
		Kanal: giris.KanalYerel, Ilk: !ilkDegil, Gelistirici: s.ayar.Gelistirici, sira: s.sira}}
	s.bekleyenler[b.onay.ID] = b
	ctx := s.ctx
	s.mu.Unlock()

	// Başlıklar hemen gider (sayfa yol 1'e geçmesin); karar gövdede gelir.
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	onay := b.onay
	s.olay(Olay{Onay: &onay})

	zaman := time.NewTimer(kararSuresi)
	defer zaman.Stop()
	var sec Secim
	select {
	case sec = <-b.karar:
	case <-r.Context().Done():
		s.kapat(b.onay.ID)
		return
	case <-zaman.C:
		s.kapat(b.onay.ID)
		_ = json.NewEncoder(w).Encode(map[string]string{"hata": "suresi_doldu"})
		return
	case <-ctx.Done():
		s.kapat(b.onay.ID)
		return
	}
	if !sec.Onay {
		_ = json.NewEncoder(w).Encode(map[string]string{"hata": "reddedildi"})
		return
	}
	belge, err := s.belgeUret(ist, giris.KanalYerel, sec)
	if err != nil {
		_ = json.NewEncoder(w).Encode(map[string]string{"hata": "genel"})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"belge": belge})
}

// kapat, açık bir onayı kaldırır ve arayüze kapanmasını söyler.
func (s *Servis) kapat(id string) {
	s.mu.Lock()
	_, ok := s.bekleyenler[id]
	delete(s.bekleyenler, id)
	s.mu.Unlock()
	if ok {
		s.olay(Olay{Iptal: id})
	}
}

// istekDenetle, sayfanın gönderdiği isteğin bu kökene ait ve geçerli
// olduğunu denetler (kamu soneki dahil); hata metni yanıtın hata kodudur.
func (s *Servis) istekDenetle(ist giris.Istek, koken string) error {
	s.mu.Lock()
	gel := s.ayar.Gelistirici
	s.mu.Unlock()
	if ist.Surum != giris.Surum || ist.ID == "" || ist.Nonce == "" || len(ist.ID) > 64 || len(ist.Nonce) > 128 {
		return errors.New("bicim")
	}
	k, err := giris.KokenNormalize(ist.Koken, gel)
	if err != nil || k != koken {
		return errors.New("koken")
	}
	if giris.AlanGecerli(koken, ist.Alan) != nil {
		return errors.New("alan")
	}
	for _, i := range ist.Istenenler {
		if i != giris.IstenenAd && i != giris.IstenenAndKimligi {
			return errors.New("bicim")
		}
	}
	for _, z := range ist.Zorunlu {
		if !slices.Contains(ist.Istenenler, z) {
			return errors.New("bicim")
		}
	}
	if len([]rune(ist.Ad)) > giris.AdSiniri {
		return errors.New("bicim")
	}
	return nil
}

// sinirAsildi, s.mu tutulurken çağrılır: aynı siteden açık onay
// ("bekleyen"), toplam açık onay ya da site başına dakikalık istek sınırı
// ("sinir"). Sınır aşılmadıysa isteği sayar ve "" döner. Site, kökenin
// kayıtlı alan adıdır (bkz. siteAnahtari): bir sayfa alt alan adları
// değiştirerek onay pencerelerini çoğaltamaz.
func (s *Servis) sinirAsildi(koken string) string {
	site := siteAnahtari(koken)
	for _, b := range s.bekleyenler {
		if siteAnahtari(b.koken) == site {
			return "bekleyen"
		}
	}
	if len(s.bekleyenler) >= toplamBekleyen {
		return "sinir"
	}
	simdi := s.saat()
	var son []time.Time
	for _, t := range s.siteSayac[site] {
		if simdi.Sub(t) < time.Minute {
			son = append(son, t)
		}
	}
	if len(son) >= siteDakikaSiniri {
		s.siteSayac[site] = son
		return "sinir"
	}
	s.siteSayac[site] = append(son, simdi)
	return ""
}

// siteAnahtari, kökenin kayıtlı alan adıdır (eTLD+1): a.ornek.com ve
// b.ornek.com için ornek.com; kamu soneklerinin altındaki siteler ayrıdır
// (ali.github.io, veli.github.io). localhost ve IP adresleri için ana
// bilgisayarın kendisidir.
func siteAnahtari(koken string) string {
	u, err := url.Parse(koken)
	if err != nil || u.Hostname() == "" {
		return koken
	}
	host := strings.ToLower(u.Hostname())
	if net.ParseIP(host) != nil || !strings.Contains(host, ".") {
		return host
	}
	if site, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
		return site
	}
	return host
}
