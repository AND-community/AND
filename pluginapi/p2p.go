package pluginapi

import (
	"context"
	"encoding/base64"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const enBuyukP2PYuk = 48 << 10

var p2pKanalDeseni = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// AppP2PMessage, uygulama özel P2P kanalından gelen tek bir imzalı iletidir.
type AppP2PMessage struct {
	Seq        uint64    `json:"seq"`
	ID         string    `json:"id"`
	Channel    string    `json:"channel"`
	Direct     bool      `json:"direct,omitempty"`
	FromKey    string    `json:"from_key"`
	FromName   string    `json:"from_name,omitempty"`
	Payload    string    `json:"payload"` // düz UTF-8/JSON (ikili veride Unicode yerine PayloadB64 kullanın)
	PayloadB64 string    `json:"payload_b64,omitempty"`
	SentAt     time.Time `json:"sent_at"`
}

// AppP2PBackend, uygulama özel yalıtılmış P2P kanalı arka ucudur.
type AppP2PBackend interface {
	JoinAppChannel(namespace, channel string) error
	LeaveAppChannel(namespace, channel string) error
	PublishApp(ctx context.Context, namespace, channel string, payload []byte) error
	SendAppDirect(ctx context.Context, namespace, peerID, channel string, payload []byte) error
	PollAppMessages(namespace string, since uint64) ([]AppP2PMessage, uint64)
	AppChannels(namespace string) []string
}

// P2PChannelReq, /api/v1/p2p/join ve /api/v1/p2p/leave gövdesidir.
type P2PChannelReq struct {
	Channel string `json:"channel"`
}

// P2PPublishReq, POST /api/v1/p2p/publish gövdesidir. Payload düz metin/JSON
// ya da PayloadB64 (base64) olabilir.
type P2PPublishReq struct {
	Channel    string `json:"channel"`
	Payload    string `json:"payload,omitempty"`
	PayloadB64 string `json:"payload_b64,omitempty"`
}

// P2PSendReq, POST /api/v1/p2p/send gövdesidir (doğrudan eşe ileti).
type P2PSendReq struct {
	PeerID     string `json:"peer_id"`
	Channel    string `json:"channel"`
	Payload    string `json:"payload,omitempty"`
	PayloadB64 string `json:"payload_b64,omitempty"`
}

// P2PPollResp, GET /api/v1/p2p/poll yanıtıdır.
type P2PPollResp struct {
	Messages []AppP2PMessage `json:"messages"`
	Cursor   uint64          `json:"cursor"`
}

// P2PChannelsResp, GET /api/v1/p2p/channels yanıtıdır.
type P2PChannelsResp struct {
	Channels []string `json:"channels"`
}

// EklentiP2PAyarla, /api/v1/p2p/* uç noktalarının kullanacağı arka ucu bağlar.
func (s *Server) EklentiP2PAyarla(b AppP2PBackend) { s.p2p = b }

func (s *Server) eklentiP2PAlani(r *http.Request) (string, bool) {
	y, ok := r.Context().Value(yetkiAnahtari{}).(yetki)
	if !ok {
		return "", false
	}
	ad := strings.TrimSpace(y.eklenti)
	if ad == "" {
		if !y.tam {
			return "", false
		}
		ad = "harici"
	}
	yayinci := s.eklentiKapsami(ad).yayinci
	if yayinci == "" {
		yayinci = "yerel"
	}
	return yayinci + "/" + ad, true
}

func gecerliP2PKanali(kanal string) bool {
	return p2pKanalDeseni.MatchString(kanal)
}

func p2pYukCoz(duz, b64 string) ([]byte, bool) {
	if b64 != "" {
		veri, err := base64.StdEncoding.DecodeString(b64)
		if err != nil || len(veri) == 0 || len(veri) > enBuyukP2PYuk {
			return nil, false
		}
		return veri, true
	}
	if len(duz) == 0 || len(duz) > enBuyukP2PYuk {
		return nil, false
	}
	return []byte(duz), true
}

func p2pHazirDegil(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	writeJSON(w, errResp{Error: "uygulama P2P kanalı etkin değil"})
}

func (s *Server) postP2PJoin(w http.ResponseWriter, r *http.Request) {
	if s.p2p == nil {
		p2pHazirDegil(w)
		return
	}
	alan, ok := s.eklentiP2PAlani(r)
	if !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	var req P2PChannelReq
	if !decodeBody(w, r, &req) {
		return
	}
	if !gecerliP2PKanali(req.Channel) {
		writeBadRequest(w, "geçersiz P2P kanal adı")
		return
	}
	if err := s.p2p.JoinAppChannel(alan, req.Channel); err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "channel": req.Channel})
}

func (s *Server) postP2PLeave(w http.ResponseWriter, r *http.Request) {
	if s.p2p == nil {
		p2pHazirDegil(w)
		return
	}
	alan, ok := s.eklentiP2PAlani(r)
	if !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	var req P2PChannelReq
	if !decodeBody(w, r, &req) {
		return
	}
	if !gecerliP2PKanali(req.Channel) {
		writeBadRequest(w, "geçersiz P2P kanal adı")
		return
	}
	if err := s.p2p.LeaveAppChannel(alan, req.Channel); err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) postP2PPublish(w http.ResponseWriter, r *http.Request) {
	if s.p2p == nil {
		p2pHazirDegil(w)
		return
	}
	alan, ok := s.eklentiP2PAlani(r)
	if !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	var req P2PPublishReq
	if !decodeBodyN(w, r, &req, int64(enBuyukP2PYuk*2+4096)) {
		return
	}
	if !gecerliP2PKanali(req.Channel) {
		writeBadRequest(w, "geçersiz P2P kanal adı")
		return
	}
	yuk, ok := p2pYukCoz(req.Payload, req.PayloadB64)
	if !ok {
		writeBadRequest(w, "geçersiz ya da çok büyük P2P yükü (en fazla 48 KiB)")
		return
	}
	if err := s.p2p.PublishApp(r.Context(), alan, req.Channel, yuk); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) postP2PSend(w http.ResponseWriter, r *http.Request) {
	if s.p2p == nil {
		p2pHazirDegil(w)
		return
	}
	alan, ok := s.eklentiP2PAlani(r)
	if !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	var req P2PSendReq
	if !decodeBodyN(w, r, &req, int64(enBuyukP2PYuk*2+4096)) {
		return
	}
	if strings.TrimSpace(req.PeerID) == "" || !gecerliP2PKanali(req.Channel) {
		writeBadRequest(w, "peer_id ve geçerli channel gerekli")
		return
	}
	yuk, ok := p2pYukCoz(req.Payload, req.PayloadB64)
	if !ok {
		writeBadRequest(w, "geçersiz ya da çok büyük P2P yükü (en fazla 48 KiB)")
		return
	}
	if err := s.p2p.SendAppDirect(r.Context(), alan, strings.TrimSpace(req.PeerID), req.Channel, yuk); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) getP2PPoll(w http.ResponseWriter, r *http.Request) {
	if s.p2p == nil {
		p2pHazirDegil(w)
		return
	}
	alan, ok := s.eklentiP2PAlani(r)
	if !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	var since uint64
	if raw := strings.TrimSpace(r.URL.Query().Get("since")); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			writeBadRequest(w, "geçersiz since parametresi")
			return
		}
		since = v
	}
	msgs, cursor := s.p2p.PollAppMessages(alan, since)
	if msgs == nil {
		msgs = []AppP2PMessage{}
	}
	writeJSON(w, P2PPollResp{Messages: msgs, Cursor: cursor})
}

func (s *Server) getP2PChannels(w http.ResponseWriter, r *http.Request) {
	if s.p2p == nil {
		p2pHazirDegil(w)
		return
	}
	alan, ok := s.eklentiP2PAlani(r)
	if !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	kanallar := s.p2p.AppChannels(alan)
	if kanallar == nil {
		kanallar = []string{}
	}
	writeJSON(w, P2PChannelsResp{Channels: kanallar})
}

// Veri, iletinin yüküdür: PayloadB64 varsa onun çözülmüşü (ikili veri bozulmadan
// gelir), yoksa Payload.
func (m AppP2PMessage) Veri() []byte {
	if m.PayloadB64 != "" {
		if veri, err := base64.StdEncoding.DecodeString(m.PayloadB64); err == nil {
			return veri
		}
	}
	return []byte(m.Payload)
}

// P2PJoin, eklentinin kendi P2P ad alanındaki bir kanala abone olur ("p2p"
// izni gerekir; AND eskiyse ya da kanal kapalıysa hata döner).
func (c *Client) P2PJoin(channel string) error {
	var bos any
	return c.postJSON("/api/v1/p2p/join", P2PChannelReq{Channel: channel}, &bos)
}

// P2PLeave, eklentinin P2P kanalından ayrılır.
func (c *Client) P2PLeave(channel string) error {
	var bos any
	return c.postJSON("/api/v1/p2p/leave", P2PChannelReq{Channel: channel}, &bos)
}

// P2PPublish, eklentinin kanalına imzalı bir ileti yayınlar. Yük ikili
// olabilir (base64 ile taşınır); en fazla 48 KiB.
func (c *Client) P2PPublish(channel string, payload []byte) error {
	var bos any
	return c.postJSON("/api/v1/p2p/publish", P2PPublishReq{Channel: channel, PayloadB64: base64.StdEncoding.EncodeToString(payload)}, &bos)
}

// P2PSend, bir eşteki aynı eklentiye doğrudan imzalı ileti yollar (bkz.
// P2PPublish).
func (c *Client) P2PSend(peerID, channel string, payload []byte) error {
	var bos any
	return c.postJSON("/api/v1/p2p/send", P2PSendReq{PeerID: peerID, Channel: channel, PayloadB64: base64.StdEncoding.EncodeToString(payload)}, &bos)
}

// P2PPoll, since imlecinden sonra gelen iletileri ve yeni imleci döner.
func (c *Client) P2PPoll(since uint64) ([]AppP2PMessage, uint64, error) {
	var out P2PPollResp
	err := c.get("/api/v1/p2p/poll?since="+strconv.FormatUint(since, 10), &out)
	return out.Messages, out.Cursor, err
}
