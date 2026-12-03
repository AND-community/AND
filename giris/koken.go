package giris

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// yerelAdMi, geliştirmede http ile izin verilen ana bilgisayarlardır.
func yerelAdMi(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "[::1]" || host == "::1"
}

// KokenNormalize, bir site kökenini ("şema://ana-bilgisayar[:port]")
// karşılaştırılabilir biçime getirir: küçük harf, sonda "/" yok, varsayılan
// port yok. Yalnızca https kabul edilir; gelistirici ise http://localhost ve
// http://127.0.0.1 de kabul edilir. Yol, sorgu ya da kullanıcı bilgisi
// içeren adresler köken değildir.
func KokenNormalize(s string, gelistirici bool) (string, error) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Host == "" || u.Opaque != "" {
		return "", fmt.Errorf("köken bir adres olmalı (ör. https://ornek.com): %q", s)
	}
	if u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("köken yalnızca şema ve ana bilgisayardan oluşur (ör. https://ornek.com): %q", s)
	}
	sema := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	switch {
	case sema == "https":
	case sema == "http" && gelistirici && yerelAdMi(host):
	case sema == "http" && yerelAdMi(host):
		return "", fmt.Errorf("http://%s yalnızca geliştirici kipinde kullanılabilir", host)
	default:
		return "", fmt.Errorf("köken https:// ile başlamalı: %q", s)
	}
	if host == "" {
		return "", fmt.Errorf("köken bir ana bilgisayar içermeli: %q", s)
	}
	if (sema == "https" && port == "443") || (sema == "http" && port == "80") {
		port = ""
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port != "" {
		host += ":" + port
	}
	return sema + "://" + host, nil
}

// AlanGecerli, alanın köken için kullanılabileceğini denetler (WebAuthn'deki
// rpId gibi): alan kökenin ana bilgisayarı ya da onun bir üst alanı olmalı ve
// bir kamu soneki (com, co.uk, github.io…) olmamalıdır.
func AlanGecerli(koken, alan string) error {
	u, err := url.Parse(koken)
	if err != nil || u.Hostname() == "" {
		return fmt.Errorf("geçersiz köken: %q", koken)
	}
	host := strings.ToLower(u.Hostname())
	alan = strings.ToLower(strings.TrimSpace(alan))
	if alan == "" {
		return errors.New("alan boş olamaz")
	}
	if host != alan && !strings.HasSuffix(host, "."+alan) {
		return fmt.Errorf("alan (%s) kökenin ana bilgisayarı (%s) ya da onun üst alanı olmalı", alan, host)
	}
	if yerelAdMi(alan) || net.ParseIP(alan) != nil {
		if host != alan {
			return fmt.Errorf("alan (%s) kökenin ana bilgisayarıyla aynı olmalı", alan)
		}
		return nil
	}
	if sonek, _ := publicsuffix.PublicSuffix(alan); sonek == alan {
		return fmt.Errorf("alan (%s) herkese açık bir sonek; kendi alan adını kullan", alan)
	}
	return nil
}
