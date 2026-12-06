package giris

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Hazır oturum: GirisYapildi verilmeyince Site, ziyaretçiyi imzalı bir
// and_giris_oturum çereziyle 30 gün oturumda tutar. Çerez
// base64url(JSON) "." base64url(HMAC-SHA256(anahtar, "AND-GIRIS/oturum/1" 0x00 köken 0x00 yük))
// biçimindedir; JSON, Kullanici'nın alanları ve "bitis"tir (Unix saniyesi).
const (
	oturumCerezAdi = "and_giris_oturum"
	oturumOmru     = 30 * 24 * 60 * 60 // saniye
	anahtarSiniri  = 32
)

// oturumAnahtariSec, hazır oturumun anahtarını seçer: ayardaki, yoksa
// AND_GIRIS_ANAHTAR, o da yoksa bu sürece özel rastgele bir anahtar.
func oturumAnahtariSec(verilen string) ([]byte, string, error) {
	kaynak, ad := verilen, "OturumAnahtari"
	if kaynak == "" {
		kaynak, ad = os.Getenv("AND_GIRIS_ANAHTAR"), "AND_GIRIS_ANAHTAR"
	}
	if kaynak == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return nil, "", err
		}
		return b, "gecici", nil
	}
	if len(kaynak) < anahtarSiniri {
		return nil, "", fmt.Errorf("%s en az %d karakter olmalı (rastgele bir dize; üretmek için: openssl rand -base64 32)", ad, anahtarSiniri)
	}
	return []byte(kaynak), "kalici", nil
}

type oturumYuku struct {
	Kullanici
	Bitis int64 `json:"bitis"`
}

func (h *Site) oturumImzasi(yuk string) string {
	m := hmac.New(sha256.New, h.anahtar)
	m.Write([]byte("AND-GIRIS/oturum/1\x00" + h.a.Koken + "\x00" + yuk))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (h *Site) oturumCerezi(deger string, omur int) *http.Cookie {
	if omur == 0 {
		omur = -1 // http.Cookie'de MaxAge<0, "Max-Age=0" yazar
	}
	return &http.Cookie{Name: oturumCerezAdi, Value: deger, Path: "/", MaxAge: omur, HttpOnly: true,
		Secure: strings.HasPrefix(h.a.Koken, "https://"), SameSite: http.SameSiteLaxMode}
}

// oturumAc, kullanıcıyı hazır oturuma alır (yanıta çerezi ekler).
func (h *Site) oturumAc(w http.ResponseWriter, k Kullanici) {
	j, _ := json.Marshal(oturumYuku{Kullanici: k, Bitis: h.a.Saat().Unix() + oturumOmru})
	yuk := base64.RawURLEncoding.EncodeToString(j)
	http.SetCookie(w, h.oturumCerezi(yuk+"."+h.oturumImzasi(yuk), oturumOmru))
}

// Kullanicisi, isteğin hazır oturumdaki kullanıcısıdır. Hazır oturum
// kapalıysa, çerez yoksa, değiştirilmişse ya da süresi geçmişse false döner.
func (h *Site) Kullanicisi(r *http.Request) (Kullanici, bool) {
	if h.anahtar == nil {
		return Kullanici{}, false
	}
	c, err := r.Cookie(oturumCerezAdi)
	if err != nil {
		return Kullanici{}, false
	}
	yuk, imza, ok := strings.Cut(c.Value, ".")
	if !ok || yuk == "" || !hmac.Equal([]byte(imza), []byte(h.oturumImzasi(yuk))) {
		return Kullanici{}, false
	}
	j, err := base64.RawURLEncoding.DecodeString(yuk)
	if err != nil {
		return Kullanici{}, false
	}
	var o oturumYuku
	if err := json.Unmarshal(j, &o); err != nil || o.Kimlik == "" || o.Bitis < h.a.Saat().Unix() {
		return Kullanici{}, false
	}
	return o.Kullanici, true
}

// ben, sayfadaki betiğe hazır oturumdaki kullanıcıyı verir.
func (h *Site) ben(w http.ResponseWriter, r *http.Request) {
	var kul *Kullanici
	if k, ok := h.Kullanicisi(r); ok {
		kul = &k
	}
	jsonYaz(w, http.StatusOK, map[string]any{"kullanici": kul})
}

// cikis, hazır oturumu kapatır ve ?sonra'daki yola (bu sitenin bir yolu;
// varsayılan "/") yönlendirir.
func (h *Site) cikis(w http.ResponseWriter, r *http.Request) {
	if o := r.Header.Get("Origin"); o != "" && o != "null" && o != h.a.Koken {
		hataYaz(w, http.StatusForbidden, "koken", "çıkış yalnızca bu sitenin sayfasından istenebilir")
		return
	}
	sonra := r.URL.Query().Get("sonra")
	if !yerelYol(sonra) {
		sonra = "/"
	}
	http.SetCookie(w, h.oturumCerezi("", 0))
	w.Header().Set("Location", sonra)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusSeeOther)
}

// yerelYol, s'nin bu sitenin bir yolu olup olmadığıdır ("/" ile başlar,
// "//" ya da "/\" ile başlamaz, yalnızca yazdırılabilir ASCII).
func yerelYol(s string) bool {
	if !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") || strings.HasPrefix(s, `/\`) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '!' || s[i] > '~' {
			return false
		}
	}
	return true
}
