package pluginapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	kvEnBuyukAnahtar = 128
	kvEnBuyukDeger   = 256 << 10
	kvEnFazlaKayit   = 2000
	kvEnBuyukDosya   = 4 << 20
)

type kvKayit struct {
	Deger    string    `json:"deger"`
	GuncelAt time.Time `json:"guncel_at"`
}

type kvDepo struct {
	Surum    int                `json:"surum"`
	Kayitlar map[string]kvKayit `json:"kayitlar"`
}

// KVGetResp, GET /api/v1/kv/get yanıtıdır.
type KVGetResp struct {
	Key       string    `json:"key"`
	Value     string    `json:"value,omitempty"`
	Found     bool      `json:"found"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

// KVSetReq, POST /api/v1/kv/set isteğinin gövdesidir.
type KVSetReq struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// KVSetResp, POST /api/v1/kv/set yanıtıdır.
type KVSetResp struct {
	OK        bool      `json:"ok"`
	UpdatedAt time.Time `json:"updated_at"`
}

// KVDeleteReq, POST /api/v1/kv/delete isteğinin gövdesidir.
type KVDeleteReq struct {
	Key string `json:"key"`
}

// KVDeleteResp, POST /api/v1/kv/delete yanıtıdır.
type KVDeleteResp struct {
	OK      bool `json:"ok"`
	Deleted bool `json:"deleted"`
}

// KVKeyInfo, GET /api/v1/kv/list yanıtındaki tek bir anahtar özetidir.
type KVKeyInfo struct {
	Key       string    `json:"key"`
	Size      int       `json:"size"`
	UpdatedAt time.Time `json:"updated_at"`
}

// KVListResp, GET /api/v1/kv/list yanıtıdır.
type KVListResp struct {
	Keys []KVKeyInfo `json:"keys"`
}

func gecerliKVAnahtari(k string) bool {
	if len(k) == 0 || len(k) > kvEnBuyukAnahtar {
		return false
	}
	for _, r := range k {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func (s *Server) kvDosyaYolu(r *http.Request) (string, bool) {
	if strings.TrimSpace(s.dataDir) == "" {
		return "", false
	}
	y, ok := r.Context().Value(yetkiAnahtari{}).(yetki)
	if !ok {
		return "", false
	}
	ad := strings.TrimSpace(y.eklenti)
	if ad == "" && y.tam {
		ad = "harici"
	}
	if ad == "" || ad != filepath.Base(ad) || strings.ContainsAny(ad, `/\:`) || strings.HasPrefix(ad, ".") {
		return "", false
	}
	return filepath.Join(s.dataDir, "eklentiler-kv", ad, "kv.json"), true
}

func kvOku(yol string) (kvDepo, error) {
	depo := kvDepo{Surum: 1, Kayitlar: map[string]kvKayit{}}
	f, err := os.Open(yol)
	if os.IsNotExist(err) {
		return depo, nil
	}
	if err != nil {
		return depo, err
	}
	sinir := int64(kvEnBuyukDosya + (64 << 10))
	veri, err := io.ReadAll(io.LimitReader(f, sinir+1))
	_ = f.Close()
	if err != nil {
		return depo, err
	}
	if int64(len(veri)) > sinir {
		return kvDepo{Surum: 1, Kayitlar: map[string]kvKayit{}}, errors.New("KV dosyası boyut sınırını aşıyor")
	}
	if err := json.Unmarshal(veri, &depo); err != nil {
		// Bozuk KV dosyası kenara alınır; eklenti kalıcı 500'e takılmaz.
		_ = os.Rename(yol, yol+".bozuk")
		return kvDepo{Surum: 1, Kayitlar: map[string]kvKayit{}}, nil
	}
	if depo.Kayitlar == nil {
		depo.Kayitlar = map[string]kvKayit{}
	}
	return depo, nil
}

func kvAtomikYaz(yol string, veri []byte) error {
	dizin := filepath.Dir(yol)
	if err := os.MkdirAll(dizin, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dizin, ".kv-*")
	if err != nil {
		return err
	}
	tmpYol := tmp.Name()
	if _, err := tmp.Write(veri); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpYol)
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpYol)
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpYol)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpYol)
		return err
	}
	for deneme := 0; deneme < 6; deneme++ {
		err = os.Rename(tmpYol, yol)
		if err == nil || !errors.Is(err, os.ErrPermission) {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if err != nil {
		_ = os.Remove(tmpYol)
		return err
	}
	return nil
}

func (s *Server) getKV(w http.ResponseWriter, r *http.Request) {
	yol, ok := s.kvDosyaYolu(r)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "KV depolama etkin değil"})
		return
	}
	key := r.URL.Query().Get("key")
	if !gecerliKVAnahtari(key) {
		writeBadRequest(w, "geçersiz KV anahtarı")
		return
	}
	s.kvMu.Lock()
	depo, err := kvOku(yol)
	s.kvMu.Unlock()
	if err != nil {
		writeErr(w, err)
		return
	}
	k, varMi := depo.Kayitlar[key]
	writeJSON(w, KVGetResp{
		Key:       key,
		Value:     k.Deger,
		Found:     varMi,
		UpdatedAt: k.GuncelAt,
	})
}

func (s *Server) postKVSet(w http.ResponseWriter, r *http.Request) {
	yol, ok := s.kvDosyaYolu(r)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "KV depolama etkin değil"})
		return
	}
	var req KVSetReq
	if !decodeBodyN(w, r, &req, int64(kvEnBuyukDeger*2+8192)) {
		return
	}
	if !gecerliKVAnahtari(req.Key) {
		writeBadRequest(w, "geçersiz KV anahtarı")
		return
	}
	if len(req.Value) > kvEnBuyukDeger {
		writeBadRequest(w, "KV değeri çok büyük (en fazla 256 KiB)")
		return
	}

	s.kvMu.Lock()
	defer s.kvMu.Unlock()
	depo, err := kvOku(yol)
	if err != nil {
		writeErr(w, err)
		return
	}
	if _, varMi := depo.Kayitlar[req.Key]; !varMi && len(depo.Kayitlar) >= kvEnFazlaKayit {
		writeBadRequest(w, "KV anahtar sayısı sınırı doldu")
		return
	}
	simdi := time.Now().UTC()
	depo.Surum = 1
	depo.Kayitlar[req.Key] = kvKayit{Deger: req.Value, GuncelAt: simdi}
	veri, err := json.Marshal(depo)
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(veri) > kvEnBuyukDosya {
		writeBadRequest(w, "KV toplam depolama kotası doldu (en fazla 4 MiB)")
		return
	}
	if err := kvAtomikYaz(yol, veri); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, KVSetResp{OK: true, UpdatedAt: simdi})
}

func (s *Server) postKVDelete(w http.ResponseWriter, r *http.Request) {
	yol, ok := s.kvDosyaYolu(r)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "KV depolama etkin değil"})
		return
	}
	var req KVDeleteReq
	if !decodeBody(w, r, &req) {
		return
	}
	if !gecerliKVAnahtari(req.Key) {
		writeBadRequest(w, "geçersiz KV anahtarı")
		return
	}

	s.kvMu.Lock()
	defer s.kvMu.Unlock()
	depo, err := kvOku(yol)
	if err != nil {
		writeErr(w, err)
		return
	}
	_, silindi := depo.Kayitlar[req.Key]
	if silindi {
		delete(depo.Kayitlar, req.Key)
		veri, err := json.Marshal(depo)
		if err != nil {
			writeErr(w, err)
			return
		}
		if err := kvAtomikYaz(yol, veri); err != nil {
			writeErr(w, err)
			return
		}
	}
	writeJSON(w, KVDeleteResp{OK: true, Deleted: silindi})
}

func (s *Server) getKVList(w http.ResponseWriter, r *http.Request) {
	yol, ok := s.kvDosyaYolu(r)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "KV depolama etkin değil"})
		return
	}
	prefix := r.URL.Query().Get("prefix")
	s.kvMu.Lock()
	depo, err := kvOku(yol)
	s.kvMu.Unlock()
	if err != nil {
		writeErr(w, err)
		return
	}
	anahtarlar := make([]KVKeyInfo, 0, len(depo.Kayitlar))
	for k, v := range depo.Kayitlar {
		if prefix != "" && !strings.HasPrefix(k, prefix) {
			continue
		}
		anahtarlar = append(anahtarlar, KVKeyInfo{
			Key:       k,
			Size:      len(v.Deger),
			UpdatedAt: v.GuncelAt,
		})
	}
	sort.Slice(anahtarlar, func(i, j int) bool { return anahtarlar[i].Key < anahtarlar[j].Key })
	writeJSON(w, KVListResp{Keys: anahtarlar})
}
