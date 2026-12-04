package pluginapi

// bildirim.go — eklentilerin AND bildirim merkezine bildirim göndermesi ve
// kendi bildirimlerini okuması/yönetmesi (IzinBildirim / "notify").
//
// Eklentinin kaynağı (Source) API anahtarından gelir; bir eklenti başka bir
// eklentinin ya da AND'ın adına bildirim gönderemez ve başka bir eklentinin
// bildirimlerini okuyamaz/silemez. Yalnızca tam yetkili istemci (harici araç)
// Source alanını kendisi belirleyebilir.

import (
	"net/http"
	"strings"
	"time"
)

// Bildirim türleri (NotifyReq.Kind, NotificationInfo.Kind).
const (
	BildirimBilgi = "info"
	BildirimIyi   = "success"
	BildirimUyari = "warning"
	BildirimHata  = "error"
)

// NotifyReq, POST /api/v1/notify isteğinin gövdesidir.
type NotifyReq struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	// Kind: "info" (varsayılan), "success", "warning", "error" (Türkçe
	// karşılıkları "bilgi", "iyi", "uyari", "hata" da kabul edilir).
	Kind string `json:"kind,omitempty"`
	// Target, kullanıcı bildirime tıkladığında eklentiye arayuz.Git{Hedef}
	// olarak iletilecek isteğe bağlı hedeftir (ör. "konu:abc123", "peer:...").
	Target string `json:"target,omitempty"`
	// Group, aynı olayın yinelemelerini tek bildirimde birleştiren anahtardır
	// (ör. "dm:<peerID>"). Boşsa her çağrı ayrı bir bildirim oluşturur.
	Group string `json:"group,omitempty"`
	// Source yalnızca tam yetkili istemcide (harici araç) dikkate alınır;
	// eklentiler için kaynak API anahtarından gelir.
	Source string `json:"source,omitempty"`
}

// NotifyResp, POST /api/v1/notify yanıtıdır.
type NotifyResp struct {
	ID    string `json:"id"`
	Shown bool   `json:"shown"`
}

// NotificationInfo, GET /api/v1/notifications yanıtındaki tek bir bildirimdir.
type NotificationInfo struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceLabel string    `json:"source_label,omitempty"`
	Title       string    `json:"title"`
	Body        string    `json:"body,omitempty"`
	Kind        string    `json:"kind"`
	Target      string    `json:"target,omitempty"`
	Group       string    `json:"group,omitempty"`
	Count       int       `json:"count"`
	CreatedAt   time.Time `json:"created_at"`
	Read        bool      `json:"read,omitempty"`
}

// NotificationMarkReq, /api/v1/notifications/read ve /dismiss gövdesidir.
// ID ya da Group'tan biri verilmelidir.
type NotificationMarkReq struct {
	ID    string `json:"id,omitempty"`
	Group string `json:"group,omitempty"`
}

// NotificationBackend, Server'ın bildirim uç noktalarını bağladığı arka uçtur.
type NotificationBackend interface {
	AddNotification(source string, req NotifyReq) (NotifyResp, error)
	ListNotifications(source string) []NotificationInfo
	MarkNotificationRead(source, id, group string) bool
	DismissNotification(source, id, group string) bool
}

// BildirimMerkeziAyarla, bildirim uç noktalarının kullanacağı arka ucu
// bağlar (AND başlarken çağırır). Verilmezse bildirim uç noktaları 503 döner.
func (s *Server) BildirimMerkeziAyarla(b NotificationBackend) { s.bildirim = b }

func (s *Server) bildirimKaynagi(r *http.Request, istekKaynagi string) string {
	y, _ := r.Context().Value(yetkiAnahtari{}).(yetki)
	if !y.tam {
		return y.eklenti
	}
	if src := strings.TrimSpace(istekKaynagi); src != "" {
		return src
	}
	return ""
}

func (s *Server) postNotify(w http.ResponseWriter, r *http.Request) {
	var req NotifyReq
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeBadRequest(w, "bildirim başlığı boş olamaz")
		return
	}
	if s.bildirim == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "bildirim sistemi etkin değil"})
		return
	}
	y, _ := r.Context().Value(yetkiAnahtari{}).(yetki)
	kaynak := y.eklenti
	if y.tam {
		kaynak = strings.TrimSpace(req.Source)
		if kaynak == "" {
			kaynak = "harici"
		}
	}
	if strings.TrimSpace(kaynak) == "" {
		writeBadRequest(w, "geçerli bir bildirim kaynağı gerekli")
		return
	}
	resp, err := s.bildirim.AddNotification(kaynak, req)
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	writeJSON(w, resp)
}

func (s *Server) getNotifications(w http.ResponseWriter, r *http.Request) {
	if s.bildirim == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "bildirim sistemi etkin değil"})
		return
	}
	kaynak := s.bildirimKaynagi(r, r.URL.Query().Get("source"))
	writeJSON(w, nonNilSlice(s.bildirim.ListNotifications(kaynak)))
}

func (s *Server) postNotificationRead(w http.ResponseWriter, r *http.Request) {
	var req NotificationMarkReq
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.ID) == "" && strings.TrimSpace(req.Group) == "" {
		writeBadRequest(w, "id ya da group gerekli")
		return
	}
	if s.bildirim == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "bildirim sistemi etkin değil"})
		return
	}
	kaynak := s.bildirimKaynagi(r, "")
	ok := s.bildirim.MarkNotificationRead(kaynak, strings.TrimSpace(req.ID), strings.TrimSpace(req.Group))
	writeJSON(w, map[string]bool{"ok": ok})
}

func (s *Server) postNotificationDismiss(w http.ResponseWriter, r *http.Request) {
	var req NotificationMarkReq
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.ID) == "" && strings.TrimSpace(req.Group) == "" {
		writeBadRequest(w, "id ya da group gerekli")
		return
	}
	if s.bildirim == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "bildirim sistemi etkin değil"})
		return
	}
	kaynak := s.bildirimKaynagi(r, "")
	ok := s.bildirim.DismissNotification(kaynak, strings.TrimSpace(req.ID), strings.TrimSpace(req.Group))
	writeJSON(w, map[string]bool{"ok": ok})
}

// Notify, AND'ın bildirim merkezine bir bildirim gönderir (IzinBildirim gerekir).
func (c *Client) Notify(req NotifyReq) (NotifyResp, error) {
	var resp NotifyResp
	return resp, c.postJSON("/api/v1/notify", req, &resp)
}

// Notifications, bu eklentinin gönderdiği bildirimleri (tam yetkili istemcide
// tüm bildirimleri) döndürür (IzinBildirim gerekir).
func (c *Client) Notifications() ([]NotificationInfo, error) {
	var list []NotificationInfo
	return list, c.get("/api/v1/notifications", &list)
}

// MarkNotificationRead, eklentinin kendi bildirimini kimliği ya da grubuyla
// okundu işaretler (IzinBildirim gerekir).
func (c *Client) MarkNotificationRead(id, group string) error {
	var yanit struct {
		OK bool `json:"ok"`
	}
	return c.postJSON("/api/v1/notifications/read", NotificationMarkReq{ID: id, Group: group}, &yanit)
}

// DismissNotification, eklentinin kendi bildirimini kimliği ya da grubuyla
// kaldırır (IzinBildirim gerekir).
func (c *Client) DismissNotification(id, group string) error {
	var yanit struct {
		OK bool `json:"ok"`
	}
	return c.postJSON("/api/v1/notifications/dismiss", NotificationMarkReq{ID: id, Group: group}, &yanit)
}
