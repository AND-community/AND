package webgiris

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"syscall"
	"time"

	"github.com/lucian95511/and/dil"
)

// Ağ sınırları: AND'ın sitelere yaptığı istekler (yalnızca and:// ve kodla
// girişte, yalnızca kullanıcının başlattığı iş için).
const (
	agZamanAsimi = 10 * time.Second
	yanitSiniri  = 64 << 10
)

var (
	errYonlendirme = errors.New("yönlendirme")
	errOzelAdres   = errors.New("özel ağ adresi")
	errBuyukYanit  = errors.New("büyük yanıt")
)

// adresIzinli, bağlanılacak IP'nin izinli olup olmadığıdır: özel ağ,
// link-local, paylaşılan (CGNAT), ayrılmış ve belirtilmemiş adreslere hiç;
// loopback'e yalnızca geliştirici kipinde bağlanılır. IPv6 içine gömülü
// IPv4 adresleri (NAT64, 6to4) gömülü adresin kuralına uyar.
func adresIzinli(ip net.IP, gelistirici bool) bool {
	if ip == nil || ip.IsUnspecified() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsInterfaceLocalMulticast() {
		return false
	}
	for _, a := range yasakAraliklar {
		if a.Contains(ip) {
			return false
		}
	}
	if ip.To4() == nil {
		b := ip.To16()
		switch {
		case nat64.Contains(ip):
			return adresIzinli(net.IP(b[12:16]), gelistirici)
		case altiDortu.Contains(ip):
			return adresIzinli(net.IP(b[2:6]), gelistirici)
		}
	}
	if ip.IsLoopback() {
		return gelistirici
	}
	return true
}

func araliklar(a ...string) []*net.IPNet {
	var out []*net.IPNet
	for _, s := range a {
		_, n, err := net.ParseCIDR(s)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}

var (
	// "Bu ağ", paylaşılan adres alanı (CGNAT), IETF protokol atamaları,
	// kıyaslama ağı, ayrılmış/yayın; eski site-local; yerel NAT64.
	yasakAraliklar = araliklar("0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "198.18.0.0/15", "240.0.0.0/4",
		"fec0::/10", "64:ff9b:1::/48")
	nat64     = araliklar("64:ff9b::/96")[0]
	altiDortu = araliklar("2002::/16")[0]
)

// agIstemcisi, sitelere istek yapan HTTP istemcisidir: adres denetimi
// bağlantı anında (DNS çözümünden sonra) yapılır, yönlendirme izlenmez.
func (s *Servis) agIstemcisi() *http.Client {
	s.mu.Lock()
	gel := s.ayar.Gelistirici
	tlsAyar := s.tlsAyar
	s.mu.Unlock()
	d := &net.Dialer{Timeout: agZamanAsimi, Control: func(_, adres string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(adres)
		if err != nil || !adresIzinli(net.ParseIP(host), gel) {
			return errOzelAdres
		}
		return nil
	}}
	return &http.Client{
		Timeout:       agZamanAsimi,
		CheckRedirect: func(*http.Request, []*http.Request) error { return errYonlendirme },
		Transport:     &http.Transport{DialContext: d.DialContext, TLSClientConfig: tlsAyar, ForceAttemptHTTP2: true, Proxy: nil},
	}
}

// agHatasi, ağ hatasını kullanıcıya gösterilecek metne çevirir.
func agHatasi(err error) error {
	switch {
	case errors.Is(err, errYonlendirme):
		return errors.New(dil.T("site yönlendirme yaptı; güvenlik için izlenmez"))
	case errors.Is(err, errOzelAdres):
		return errors.New(dil.T("özel ağ adreslerine bağlanılmaz"))
	case errors.Is(err, errBuyukYanit):
		return errors.New(dil.T("siteden gelen yanıt çok büyük"))
	}
	return fmt.Errorf(dil.T("siteye ulaşılamadı: %v"), err)
}

// jsonAl, adresten JSON okur (200 değilse sitenin hata iletisiyle hata).
func (s *Servis) jsonAl(ctx context.Context, yontem, adres string, govde, hedef any) error {
	var g io.Reader
	if govde != nil {
		b, _ := json.Marshal(govde)
		g = bytes.NewReader(b)
	}
	r, err := http.NewRequestWithContext(ctx, yontem, adres, g)
	if err != nil {
		return agHatasi(err)
	}
	r.Header.Set("User-Agent", "AND/"+s.surum)
	r.Header.Set("Accept", "application/json")
	if govde != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	y, err := s.agIstemcisi().Do(r)
	if err != nil {
		return agHatasi(err)
	}
	defer y.Body.Close()
	veri, err := io.ReadAll(io.LimitReader(y.Body, yanitSiniri+1))
	if err != nil {
		return agHatasi(err)
	}
	if len(veri) > yanitSiniri {
		return agHatasi(errBuyukYanit)
	}
	if y.StatusCode != http.StatusOK {
		var h struct {
			Hata  string `json:"hata"`
			Ileti string `json:"ileti"`
		}
		_ = json.Unmarshal(veri, &h)
		return &siteHatasi{kod: y.StatusCode, hata: h.Hata, ileti: h.Ileti}
	}
	if hedef != nil && json.Unmarshal(veri, hedef) != nil {
		return errors.New(dil.T("site anlaşılmayan bir yanıt verdi"))
	}
	return nil
}

// siteHatasi, sitenin 200 dışı yanıtıdır.
type siteHatasi struct {
	kod         int
	hata, ileti string
}

func (h *siteHatasi) Error() string {
	if h.ileti != "" {
		return h.ileti
	}
	if h.hata != "" {
		return h.hata
	}
	return http.StatusText(h.kod)
}
