package pluginapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

const (
	agIstekGovdeSiniri = 256 << 10
	agYanitGovdeSiniri = 1 << 20
	agZamanAsimi       = 15 * time.Second
)

// NetFetchReq, /api/v1/net/fetch isteğinin gövdesidir.
type NetFetchReq struct {
	Method  string            `json:"method,omitempty"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

// NetFetchResp, /api/v1/net/fetch yanıtının gövdesidir.
type NetFetchResp struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body"`
}

var ozelAgBloklari = func() []netip.Prefix {
	cidrlar := []string{
		"0.0.0.0/8",          // "this host on this network"
		"10.0.0.0/8",         // RFC 1918
		"100.64.0.0/10",      // CGNAT (RFC 6598)
		"127.0.0.0/8",        // IPv4 loopback
		"169.254.0.0/16",     // IPv4 link-local / cloud metadata
		"172.16.0.0/12",      // RFC 1918
		"192.0.0.0/24",       // IETF protocol assignments
		"192.0.2.0/24",       // TEST-NET-1
		"192.168.0.0/16",     // RFC 1918
		"198.18.0.0/15",      // benchmarking
		"198.51.100.0/24",    // TEST-NET-2
		"203.0.113.0/24",     // TEST-NET-3
		"224.0.0.0/4",        // multicast
		"240.0.0.0/4",        // reserved
		"255.255.255.255/32", // broadcast
		"::/128",             // unspecified
		"::1/128",            // IPv6 loopback
		"64:ff9b::/96",       // NAT64
		"64:ff9b:1::/48",     // NAT64 local-use
		"100::/64",           // discard-only
		"2001::/32",          // Teredo
		"2001:db8::/32",      // documentation
		"2002::/16",          // 6to4
		"fc00::/7",           // unique local
		"fe80::/10",          // link-local
		"ff00::/8",           // multicast
	}
	out := make([]netip.Prefix, 0, len(cidrlar))
	for _, s := range cidrlar {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}()

// OzelIPMi, ip adresinin özel, yerel, loopback, link-local, CGNAT, NAT64,
// 6to4, Teredo veya ayrılmış bir blokta olup olmadığını döndürür.
func OzelIPMi(ip net.IP) bool {
	if ip == nil {
		return true
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsInterfaceLocalMulticast() ||
		addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, p := range ozelAgBloklari {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

func ozelIPMi(ip net.IP) bool { return OzelIPMi(ip) }

func (s *Server) alanAdiIzinliMi(eklenti, host string) bool {
	temiz, ok := AlanAdiTemizle(host)
	if !ok {
		return false
	}
	kapsam := s.eklentiKapsami(eklenti)
	return len(kapsam.alanAdlari) > 0 && kapsam.alanAdlari[temiz]
}

func gecerliHTTPSPortMu(port string) bool {
	return port == "" || port == "443"
}

func yonlendirmeBaslikTemizle(req *http.Request, via []*http.Request) {
	if len(via) == 0 {
		return
	}
	onceki := via[len(via)-1]
	if onceki == nil || onceki.URL == nil || req.URL == nil {
		return
	}
	if !strings.EqualFold(onceki.URL.Host, req.URL.Host) {
		req.Header.Del("Authorization")
		req.Header.Del("X-Api-Key")
		req.Header.Del("X-Auth-Token")
		req.Header.Del("Cookie")
		req.Header.Del("Proxy-Authorization")
	}
}

func (s *Server) agIstemcisi(eklenti string, tamYetki bool) (*http.Client, func()) {
	kontrol := s.netIPKontrol
	if kontrol == nil {
		kontrol = OzelIPMi
	}
	yonlendirmeDenetle := func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("çok fazla yönlendirme")
		}
		if !strings.EqualFold(req.URL.Scheme, "https") || req.URL.User != nil {
			return errors.New("izin verilmeyen yönlendirme hedefi")
		}
		if s.netClient == nil && !gecerliHTTPSPortMu(req.URL.Port()) {
			return errors.New("izin verilmeyen yönlendirme portu")
		}
		if !tamYetki && !s.alanAdiIzinliMi(eklenti, req.URL.Hostname()) {
			return errors.New("izin verilmeyen yönlendirme hedefi")
		}
		yonlendirmeBaslikTemizle(req, via)
		return nil
	}
	if s.netClient != nil {
		cl := *s.netClient
		cl.Timeout = agZamanAsimi
		cl.CheckRedirect = yonlendirmeDenetle
		return &cl, func() {}
	}
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	tr := &http.Transport{
		Proxy:             nil,  // Sistem proxy'si yerel SSRF kontrolünü atlayamasın
		DisableKeepAlives: true, // İstek sonrası boşta soket/goroutine sızıntısını önle
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ipler, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			gecerliler := make([]net.IP, 0, len(ipler))
			for _, ipAddr := range ipler {
				if kontrol(ipAddr.IP) {
					return nil, fmt.Errorf("özel/yerel IP adresine erişim engellendi (%s)", ipAddr.IP.String())
				}
				gecerliler = append(gecerliler, ipAddr.IP)
			}
			if len(gecerliler) == 0 {
				return nil, errors.New("geçerli dış IP bulunamadı")
			}
			var sonErr error
			for _, ip := range gecerliler {
				conn, derr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if derr == nil {
					return conn, nil
				}
				sonErr = derr
			}
			return nil, sonErr
		},
	}
	cl := &http.Client{
		Timeout:       agZamanAsimi,
		Transport:     tr,
		CheckRedirect: yonlendirmeDenetle,
	}
	return cl, tr.CloseIdleConnections
}

func yasakIstekBasligi(ad string) bool {
	switch strings.ToLower(strings.TrimSpace(ad)) {
	case "", "host", "cookie", "x-and-token", "connection", "proxy-authorization", "content-length", "transfer-encoding":
		return true
	}
	return strings.ContainsAny(ad, "\r\n:")
}

func (s *Server) postNetFetch(w http.ResponseWriter, r *http.Request) {
	y, _ := r.Context().Value(yetkiAnahtari{}).(yetki)
	if !y.tam && strings.TrimSpace(y.eklenti) == "" {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}

	var req NetFetchReq
	if !decodeBodyN(w, r, &req, int64(agIstekGovdeSiniri+8192)) {
		return
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodHead:
	default:
		writeBadRequest(w, "desteklenmeyen HTTP yöntemi")
		return
	}
	if len(req.Body) > agIstekGovdeSiniri {
		writeBadRequest(w, "istek gövdesi çok büyük")
		return
	}
	u, err := url.Parse(strings.TrimSpace(req.URL))
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil || u.Hostname() == "" {
		writeBadRequest(w, "yalnızca geçerli HTTPS adreslerine izin verilir")
		return
	}
	if s.netClient == nil && !gecerliHTTPSPortMu(u.Port()) {
		writeBadRequest(w, "yalnızca 443 numaralı HTTPS portuna izin verilir")
		return
	}
	if !y.tam && !s.alanAdiIzinliMi(y.eklenti, u.Hostname()) {
		writeForbidden(w, fmt.Sprintf("%q alan adı eklentinin manifestindeki domains listesinde yok", u.Hostname()))
		return
	}

	var govde io.Reader
	if req.Body != "" && method != http.MethodGet && method != http.MethodHead {
		govde = strings.NewReader(req.Body)
	}
	outReq, err := http.NewRequestWithContext(r.Context(), method, u.String(), govde)
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	outReq.Header.Set("User-Agent", "AND-Plugin/1.0")
	for k, v := range req.Headers {
		if yasakIstekBasligi(k) || strings.ContainsAny(v, "\r\n") {
			continue
		}
		outReq.Header.Set(k, v)
	}

	cl, kapat := s.agIstemcisi(y.eklenti, y.tam)
	defer kapat()
	resp, err := cl.Do(outReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		writeJSON(w, errResp{Error: err.Error()})
		return
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, agYanitGovdeSiniri+1))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		writeJSON(w, errResp{Error: err.Error()})
		return
	}
	if len(rawBody) > agYanitGovdeSiniri {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		writeJSON(w, errResp{Error: "yanıt gövdesi 1 MiB sınırını aşıyor"})
		return
	}

	headers := make(map[string]string, min(len(resp.Header), 32))
	sayac := 0
	for k, vals := range resp.Header {
		if sayac >= 32 || len(vals) == 0 {
			continue
		}
		headers[k] = vals[0]
		sayac++
	}
	writeJSON(w, NetFetchResp{
		Status:  resp.StatusCode,
		Headers: headers,
		Body:    string(rawBody),
	})
}
