package wasmsdk

import (
	"net/url"
	"strconv"
	"time"
)

// KVGetResp, KVGet yanıtıdır.
type KVGetResp struct {
	Key       string    `json:"key"`
	Value     string    `json:"value,omitempty"`
	Found     bool      `json:"found"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

// KVKeyInfo, KVList içindeki anahtar özetidir.
type KVKeyInfo struct {
	Key       string    `json:"key"`
	Size      int       `json:"size"`
	UpdatedAt time.Time `json:"updated_at"`
}

// KVGet, eklentiye ayrılmış izole KV deposundan key değerini okur.
func (c *Client) KVGet(key string) (KVGetResp, error) {
	var out KVGetResp
	err := c.Get("/api/v1/kv/get?key="+url.QueryEscape(key), &out)
	return out, err
}

// KVSet, eklentiye ayrılmış izole KV deposuna key=value kaydeder.
func (c *Client) KVSet(key, value string) error {
	return c.Post("/api/v1/kv/set", map[string]string{
		"key":   key,
		"value": value,
	}, nil)
}

// KVDelete, eklentinin KV deposundan key kaydını siler.
func (c *Client) KVDelete(key string) (bool, error) {
	var out struct {
		Deleted bool `json:"deleted"`
	}
	err := c.Post("/api/v1/kv/delete", map[string]string{"key": key}, &out)
	return out.Deleted, err
}

// KVList, eklentinin KV deposundaki anahtarları (isteğe bağlı önek ile) listeler.
func (c *Client) KVList(prefix string) ([]KVKeyInfo, error) {
	u := "/api/v1/kv/list"
	if prefix != "" {
		u += "?prefix=" + url.QueryEscape(prefix)
	}
	var out struct {
		Keys []KVKeyInfo `json:"keys"`
	}
	err := c.Get(u, &out)
	return out.Keys, err
}

// AppP2PMessage, uygulama özel P2P kanalından gelen imzalı iletidir.
type AppP2PMessage struct {
	Seq      uint64    `json:"seq"`
	ID       string    `json:"id"`
	Channel  string    `json:"channel"`
	Direct   bool      `json:"direct,omitempty"`
	FromKey  string    `json:"from_key"`
	FromName string    `json:"from_name,omitempty"`
	Payload  string    `json:"payload"`
	SentAt   time.Time `json:"sent_at"`
}

// P2PJoin, uygulamanın kendi P2P alanındaki bir odaya abone olur ("p2p" izni gerekir).
func (c *Client) P2PJoin(channel string) error {
	return c.Post("/api/v1/p2p/join", map[string]string{"channel": channel}, nil)
}

// P2PLeave, uygulamanın P2P odasından ayrılır.
func (c *Client) P2PLeave(channel string) error {
	return c.Post("/api/v1/p2p/leave", map[string]string{"channel": channel}, nil)
}

// P2PPublish, uygulamanın kendi P2P odasına imzalı bir ileti yayınlar.
func (c *Client) P2PPublish(channel, payload string) error {
	return c.Post("/api/v1/p2p/publish", map[string]string{
		"channel": channel,
		"payload": payload,
	}, nil)
}

// P2PSend, belirtilen PeerID'ye yalnızca bu uygulamaya ait şifreli doğrudan ileti yollar.
func (c *Client) P2PSend(peerID, channel, payload string) error {
	return c.Post("/api/v1/p2p/send", map[string]string{
		"peer_id": peerID,
		"channel": channel,
		"payload": payload,
	}, nil)
}

// P2PPoll, since işaretçisinden sonra gelen uygulama P2P iletilerini ve yeni işaretçiyi döner.
func (c *Client) P2PPoll(since uint64) ([]AppP2PMessage, uint64, error) {
	var out struct {
		Messages []AppP2PMessage `json:"messages"`
		Cursor   uint64          `json:"cursor"`
	}
	err := c.Get("/api/v1/p2p/poll?since="+strconv.FormatUint(since, 10), &out)
	return out.Messages, out.Cursor, err
}

// P2PChannels, uygulamanın şu an abone olduğu P2P kanallarını listeler.
func (c *Client) P2PChannels() ([]string, error) {
	var out struct {
		Channels []string `json:"channels"`
	}
	err := c.Get("/api/v1/p2p/channels", &out)
	return out.Channels, err
}

// NetFetchReq, NetFetch isteğidir.
type NetFetchReq struct {
	Method  string            `json:"method,omitempty"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

// NetFetchResp, NetFetch yanıtıdır.
type NetFetchResp struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body"`
}

// NetFetch, yalnızca manifestin domains listesinde onaylanan alan adlarına
// güvenli HTTPS isteği gönderir ("network" izni gerekir).
func (c *Client) NetFetch(req NetFetchReq) (NetFetchResp, error) {
	var out NetFetchResp
	err := c.Post("/api/v1/net/fetch", req, &out)
	return out, err
}

// NotificationInfo, ListNotifications içindeki bildirim kaydıdır.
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

// ListNotifications, eklentinin kendi bildirimlerini listeler.
func (c *Client) ListNotifications() ([]NotificationInfo, error) {
	var out []NotificationInfo
	err := c.Get("/api/v1/notifications", &out)
	return out, err
}

// MarkNotificationRead, eklentinin bildirimini okundu olarak işaretler.
func (c *Client) MarkNotificationRead(id, group string) error {
	return c.Post("/api/v1/notifications/read", map[string]string{
		"id":    id,
		"group": group,
	}, nil)
}

// DismissNotification, eklentinin bildirimini kapatır/siler.
func (c *Client) DismissNotification(id, group string) error {
	return c.Post("/api/v1/notifications/dismiss", map[string]string{
		"id":    id,
		"group": group,
	}, nil)
}
