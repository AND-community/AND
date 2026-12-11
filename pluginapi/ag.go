package pluginapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	agIstekGovdeSiniri = 256 << 10
	agYanitGovdeSiniri = 1 << 20
	agZamanAsimi       = 15 * time.Second
)

var cgnatBlok = func() *net.IPNet {
	_, ipn, _ := net.ParseCIDR("100.64.0.0/10")
	return ipn
}()

// NetFetchReq, POST /api/v1/net/fetch isteğinin gövdesidir.
type NetFetchReq struct {
	Method  string            `json:"method,omitempty"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

// NetFetchResp, POST /api/v1/net/fetch yanıtıdır.
type NetFetchResp struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body"`
}

func ozelIPMi(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if ip.To4() != nil && cgnatBlok != nil && cgnatBlok.Contains(ip) {
		return true
	}
	return false
}

func (s *Server) alanAdiIzinliMi(eklenti, host string) bool {
	temiz, ok := AlanAdiTemizle(host)
	if !ok {
		return false
	}
	kapsam := s.eklentiKapsami(eklenti)
	return len(kapsam.alanAdlari) > 0 && kapsam.alanAdlari[temiz]
}

func (s *Server) agIstemcisi(eklenti string) *http.Client {
	kontrol := s.netIPKontrol
	if kontrol == nil {
		kontrol = ozelIPMi
	}
	if s.netClient != nil {
		cl := *s.netClient
		cl.Timeout = agZamanAsimi
		cl.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("çok fazla yönlendirme")
			}
			if req.URL.Scheme != "https" || req.URL.User != nil || !s.alanAdiIzinliMi(eklenti, req.URL.Hostname()) {
				return errors.New("izin verilmeyen yönlendirme hedefi")
			}
			return nil
		}
		return &cl
	}
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	tr := &http.Transport{
		Proxy: nil, // Sistem proxy'si yerel SSRF kontrolünü atlayamasın
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ipler, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			var secilen net.IP
			for _, ipAddr := range ipler {
				if kontrol(ipAddr.IP) {
					return nil, fmt.Errorf("özel/yerel IP adresine erişim engellendi (%s)", ipAddr.IP.String())
				}
				if secilen == nil {
					secilen = ipAddr.IP
				}
			}
			if secilen == nil {
				return nil, errors.New("geçerli dış IP bulunamadı")
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(secilen.String(), port))
		},
	}
	return &http.Client{
		Timeout:   agZamanAsimi,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("çok fazla yönlendirme")
			}
			if req.URL.Scheme != "https" || req.URL.User != nil || !s.alanAdiIzinliMi(eklenti, req.URL.Hostname()) {
				return errors.New("izin verilmeyen yönlendirme hedefi")
			}
			return nil
		},
	}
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

	resp, err := s.agIstemcisi(y.eklenti).Do(outReq)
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
