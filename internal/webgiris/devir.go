package webgiris

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Devret, and:// bağlantısını (işletim sisteminin başlattığı ikinci AND
// sürecinden) zaten çalışan AND'a iletir. Çalışan AND yoksa ya da iletim
// başarısızsa false döner; o zaman ikinci süreç normal açılır ve bağlantıyı
// kendisi işler.
func Devret(dataDir, baglanti string) bool {
	icerik, err := os.ReadFile(filepath.Join(dataDir, devirDosyasi))
	if err != nil {
		return false
	}
	alanlar := strings.Fields(string(icerik))
	if len(alanlar) != 2 {
		return false
	}
	govde, _ := json.Marshal(map[string]string{"baglanti": baglanti})
	ctx, iptal := context.WithTimeout(context.Background(), 3*time.Second)
	defer iptal()
	r, err := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:"+alanlar[0]+"/giris/v1/devir", bytes.NewReader(govde))
	if err != nil {
		return false
	}
	r.Header.Set("X-AND-Devir", alanlar[1])
	r.Header.Set("Content-Type", "application/json")
	y, err := (&http.Client{Timeout: 3 * time.Second}).Do(r)
	if err != nil {
		return false
	}
	y.Body.Close()
	return y.StatusCode == http.StatusOK
}

// devirAl, ikinci süreçten gelen bağlantıyı kabul eder. Web sayfaları bu uca
// ulaşamaz: Origin başlıklı istekler reddedilir ve anahtar yalnızca bu
// kullanıcının okuyabildiği dosyadadır.
func (s *Servis) devirAl(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	anahtar, ctx := s.devir, s.ctx
	s.mu.Unlock()
	gelen := r.Header.Get("X-AND-Devir")
	if r.Method != http.MethodPost || r.Header.Get("Origin") != "" || anahtar == "" ||
		subtle.ConstantTimeCompare([]byte(gelen), []byte(anahtar)) != 1 {
		hataYaz(w, http.StatusForbidden, "devir")
		return
	}
	var g struct {
		Baglanti string `json:"baglanti"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, govdeSiniri)).Decode(&g); err != nil || g.Baglanti == "" {
		hataYaz(w, http.StatusBadRequest, "bicim")
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	go func() { _ = s.BaglantiAc(ctx, g.Baglanti) }()
	jsonYaz(w, http.StatusOK, map[string]string{"durum": "tamam"})
}
