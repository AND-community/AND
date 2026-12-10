// Package wasmsdk, taşınabilir (.and / WebAssembly) AND eklentileri için
// sıfır dış bağımlılıklı yazılım geliştirme kitidir. Hem wasip1/wasm içinde
// host köprüsü üzerinden hem de yerel birim testlerinde (net/http üzerinden)
// aynı kodla çalışır.
package wasmsdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

// Client, izin kısıtlı AND eklenti API istemcisidir.
type Client struct {
	cagir func(method, path string, body []byte) (int, []byte, error)
}

// NewClient, varsayılan host köprüsünü kullanan bir API istemcisi döndürür.
func NewClient() *Client {
	return &Client{cagir: cagirHost}
}

// DataDir, eklentinin izole okuma-yazma veri klasörüdür (WASM içinde "/data").
func DataDir() string { return os.Getenv("AND_DATA_DIR") }

// AssetsDir, paketin salt-okunur varlık klasörüdür (WASM içinde "/assets").
func AssetsDir() string { return os.Getenv("AND_ASSETS_DIR") }

// DataQuota, /data klasörü için izin verilen azami bayt kotasını döner
// (sınırsızsa 0).
func DataQuota() int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(os.Getenv("AND_DATA_QUOTA_BYTES")), 10, 64)
	if n < 0 {
		return 0
	}
	return n
}

func guvenliSanalYol(kok string, parcalar ...string) (string, error) {
	if kok == "" {
		return "", errors.New("wasmsdk: sanal klasör tanımlı değil")
	}
	birlesik := path.Clean(strings.ReplaceAll(path.Join(parcalar...), "\\", "/"))
	if birlesik == "." {
		return kok, nil
	}
	if strings.HasPrefix(birlesik, "/") || birlesik == ".." || strings.HasPrefix(birlesik, "../") {
		return "", errors.New("wasmsdk: geçersiz göreli yol")
	}
	return path.Join(kok, birlesik), nil
}

// DataPath, /data içindeki bir alt dosya yolunu güvenli biçimde birleştirir.
func DataPath(parcalar ...string) (string, error) {
	return guvenliSanalYol(DataDir(), parcalar...)
}

// AssetPath, /assets içindeki bir alt dosya yolunu güvenli biçimde birleştirir.
func AssetPath(parcalar ...string) (string, error) {
	return guvenliSanalYol(AssetsDir(), parcalar...)
}

// ReadAsset, .and paketinin içinde gelen salt-okunur bir dosyayı okur.
func ReadAsset(goreli string) ([]byte, error) {
	yol, err := AssetPath(goreli)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(yol)
}

// Lang, AND'ın etkin arayüz dil kodudur (ör. "tr", "en").
func Lang() string { return os.Getenv("AND_DIL") }

// APIError, AND API'sinin 2xx dışı yanıtıdır.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("api: http %d", e.Status)
	}
	return "api: " + e.Message
}

// IsForbidden, err'in izin eksikliği nedeniyle 403 olup olmadığını döner.
func IsForbidden(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Status == http.StatusForbidden
}

// IsNotFound, err'in 404 olup olmadığını döner.
func IsNotFound(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Status == http.StatusNotFound
}

type errResp struct {
	Error string `json:"error"`
}

func (c *Client) iste(method, path string, reqBody, out any) error {
	var rawReq []byte
	if reqBody != nil {
		var err error
		rawReq, err = json.Marshal(reqBody)
		if err != nil {
			return err
		}
	}
	fn := cagirHost
	if c != nil && c.cagir != nil {
		fn = c.cagir
	}
	status, rawResp, err := fn(method, path, rawReq)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		var er errResp
		_ = json.Unmarshal(rawResp, &er)
		return &APIError{Status: status, Message: er.Error}
	}
	if out == nil || status == http.StatusNoContent || len(rawResp) == 0 {
		return nil
	}
	return json.Unmarshal(rawResp, out)
}

// Get, path ucundan JSON okuyup out içine çözer.
func (c *Client) Get(path string, out any) error {
	return c.iste(http.MethodGet, path, nil, out)
}

// Post, path ucuna JSON body gönderir ve varsa out içine çözer.
func (c *Client) Post(path string, body, out any) error {
	return c.iste(http.MethodPost, path, body, out)
}

// ── Veri yapıları (pluginapi sözleşmesiyle birebir uyumlu) ──────────────────

type IdentityInfo struct {
	Name   string `json:"name"`
	PubKey string `json:"pub_key"`
	PeerID string `json:"peer_id"`
}

type RoleInfo struct {
	IsFounder   bool `json:"is_founder"`
	IsModerator bool `json:"is_moderator"`
}

type PeerInfo struct {
	PeerID string   `json:"peer_id"`
	Addrs  []string `json:"addrs"`
	AND    bool     `json:"and,omitempty"`
}

type PostSummary struct {
	ID           string    `json:"id"`
	Category     string    `json:"category"`
	Title        string    `json:"title"`
	AuthorName   string    `json:"author_name"`
	AuthorKey    string    `json:"author_key"`
	CreatedAt    time.Time `json:"created_at,omitzero"`
	LastActivity time.Time `json:"last_activity,omitzero"`
	ReplyCount   int       `json:"reply_count,omitempty"`
	AuthorRole   string    `json:"author_role,omitempty"`
}

type ReplyInfo struct {
	ID         string    `json:"id"`
	AuthorName string    `json:"author_name"`
	AuthorKey  string    `json:"author_key"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	AuthorRole string    `json:"author_role,omitempty"`
}

type PostDetail struct {
	ID         string      `json:"id"`
	Category   string      `json:"category"`
	AuthorName string      `json:"author_name"`
	AuthorKey  string      `json:"author_key"`
	Title      string      `json:"title"`
	Body       string      `json:"body"`
	CreatedAt  time.Time   `json:"created_at"`
	Replies    []ReplyInfo `json:"replies"`
	AuthorRole string      `json:"author_role,omitempty"`
}

type ChatMsg struct {
	ID     string    `json:"id,omitempty"`
	From   string    `json:"from"`
	Text   string    `json:"text"`
	SentAt time.Time `json:"sent_at"`
}

type DMRecord struct {
	PeerID   string    `json:"peer_id"`
	Name     string    `json:"name,omitempty"`
	Text     string    `json:"text"`
	At       time.Time `json:"at"`
	Outgoing bool      `json:"outgoing,omitempty"`
	ID       string    `json:"id,omitempty"`
	Pending  bool      `json:"pending,omitempty"`
	Failed   bool      `json:"failed,omitempty"`
}

type SitePageInfo struct {
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NotifyReq struct {
	Title  string `json:"title"`
	Body   string `json:"body,omitempty"`
	Kind   string `json:"kind,omitempty"`
	Target string `json:"target,omitempty"`
	Group  string `json:"group,omitempty"`
}

type NotifyResp struct {
	ID    string `json:"id"`
	Shown bool   `json:"shown"`
}

// ── Yardımcı istemci yöntemleri ──────────────────────────────────────────────

func (c *Client) Identity() (IdentityInfo, error) {
	var v IdentityInfo
	return v, c.Get("/api/v1/identity", &v)
}

func (c *Client) Role() (RoleInfo, error) {
	var v RoleInfo
	return v, c.Get("/api/v1/role", &v)
}

func (c *Client) Peers() ([]PeerInfo, error) {
	var v []PeerInfo
	return v, c.Get("/api/v1/peers", &v)
}

func (c *Client) ForumPosts() ([]PostSummary, error) {
	var v []PostSummary
	return v, c.Get("/api/v1/forum/posts", &v)
}

func (c *Client) GetPost(id string) (*PostDetail, error) {
	var v PostDetail
	return &v, c.Get("/api/v1/forum/post?id="+url.QueryEscape(id), &v)
}

func (c *Client) CreatePost(category, title, body string) error {
	return c.Post("/api/v1/forum/post", map[string]string{
		"category": category,
		"title":    title,
		"body":     body,
	}, nil)
}

func (c *Client) CreateReply(postID, body string) error {
	return c.Post("/api/v1/forum/reply", map[string]string{
		"post_id": postID,
		"body":    body,
	}, nil)
}

func (c *Client) AllChat() ([]ChatMsg, error) {
	var v []ChatMsg
	return v, c.Get("/api/v1/chat/all", &v)
}

func (c *Client) SendChat(message string) error {
	return c.Post("/api/v1/chat/send", map[string]string{"message": message}, nil)
}

func (c *Client) DMHistory() ([]DMRecord, error) {
	var v []DMRecord
	return v, c.Get("/api/v1/dm/history", &v)
}

func (c *Client) SendDM(peerID, message string) error {
	return c.Post("/api/v1/dm/send", map[string]any{
		"peer_id":          peerID,
		"message":          message,
		"queue_if_offline": true,
	}, nil)
}

func (c *Client) SitePages() ([]SitePageInfo, error) {
	var v []SitePageInfo
	return v, c.Get("/api/v1/site/pages", &v)
}

func (c *Client) PublishSitePage(slug, title, body string) error {
	return c.Post("/api/v1/site/publish", map[string]string{
		"slug":  slug,
		"title": title,
		"body":  body,
	}, nil)
}

func (c *Client) Notify(req NotifyReq) (NotifyResp, error) {
	var resp NotifyResp
	return resp, c.Post("/api/v1/notify", req, &resp)
}
