package pluginapi

// kendicihaz.go — kendi cihazlar (API sürüm 6): aynı kimliğin aynı yerel
// ağda açık olduğu öbür cihazlarındaki AYNI eklentiye ileti ve dosya
// göndermek.
//
// AND'da Peer ID kimlik anahtarından türer; bilgisayar ve telefon ağda aynı
// eştir ve libp2p kendine bağlanmaz. Bu yüzden P2P kanalı (p2p.go) kendi
// öbür cihazına ulaşamaz. Bu uçlar AND'ın and-cihaz-v1 kanalını kullanır:
// yerel ağda, iki tarafın kimlik anahtarıyla karşılıklı kanıtlanan, uçtan
// uca şifreli bağlantı (bkz. docs/superpowers/specs/2026-12-15-kendi-cihaz-
// esitleme-design.md). Ad alanı P2P kanalınınkiyle aynıdır (yayıncı/eklenti):
// bir eklenti yalnızca öbür cihazdaki aynı eklentiyle konuşur.
//
// Dosya gönderiminde AND yerel bir yolu okumaz: içerik isteğin gövdesidir
// (istemci yöntemi dosyayı eklentinin kendi sürecinde açar). Böylece bir
// eklenti AND'a kendi okuyamayacağı bir dosyayı okutamaz.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// KendiCihazAzamiDosya, kendi cihaza gönderilebilecek en büyük dosyadır.
	KendiCihazAzamiDosya = 1 << 30
	// kendiCihazAzamiAd, dosya adı bilgisinin en uzun hâlidir (bayt).
	kendiCihazAzamiAd = 255
)

// OwnDevice, aynı kimliğin açık olduğu ve bunu kanıtlamış bir cihazdır.
// ID kalıcıdır (cihazın AND kurulumuna bağlı); Online, cihazın son
// saniyelerde yerel ağda görüldüğüdür.
type OwnDevice struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Platform string    `json:"platform,omitempty"`
	Online   bool      `json:"online"`
	LastSeen time.Time `json:"last_seen,omitzero"`
}

// OwnDevicesResp, GET /api/v1/devices yanıtıdır: bu cihaz ve kimliğini
// kanıtlamış öbür cihazlar.
type OwnDevicesResp struct {
	Self    OwnDevice   `json:"self"`
	Devices []OwnDevice `json:"devices"`
}

// OwnDeviceSendReq, POST /api/v1/devices/send gövdesidir. Device boşsa
// ileti çevrimiçi tüm kendi cihazlara gider.
type OwnDeviceSendReq struct {
	Device     string `json:"device,omitempty"`
	Channel    string `json:"channel"`
	Payload    string `json:"payload,omitempty"`
	PayloadB64 string `json:"payload_b64,omitempty"`
}

// OwnDeviceMessage, öbür bir kendi cihazdaki aynı eklentiden gelen ileti ya
// da dosyadır. File doluysa dosya bu cihazda o yoldadır: eklenti onu taşır
// ya da siler; çekilmeyen dosyaları AND kayıt kutudan düşünce ya da bir
// sonraki açılışta siler.
type OwnDeviceMessage struct {
	Seq        uint64    `json:"seq"`
	Device     string    `json:"device"`
	DeviceName string    `json:"device_name,omitempty"`
	Channel    string    `json:"channel"`
	Payload    string    `json:"payload,omitempty"`
	PayloadB64 string    `json:"payload_b64,omitempty"`
	File       string    `json:"file,omitempty"`
	FileName   string    `json:"file_name,omitempty"`
	Size       int64     `json:"size,omitempty"`
	At         time.Time `json:"at"`
}

// Veri, iletinin yüküdür (bkz. AppP2PMessage.Veri).
func (m OwnDeviceMessage) Veri() []byte {
	if m.PayloadB64 != "" {
		if veri, err := base64.StdEncoding.DecodeString(m.PayloadB64); err == nil {
			return veri
		}
	}
	return []byte(m.Payload)
}

// OwnDevicePollResp, GET /api/v1/devices/poll yanıtıdır.
type OwnDevicePollResp struct {
	Messages []OwnDeviceMessage `json:"messages"`
	Cursor   uint64             `json:"cursor"`
}

// OwnDeviceBackend, kendi cihazlar kanalının arka ucudur (AND'da
// internal/kendicihaz).
type OwnDeviceBackend interface {
	OwnDevices() (self OwnDevice, devices []OwnDevice)
	SendOwnDevice(ctx context.Context, namespace, device, channel string, payload []byte) error
	SendOwnDeviceFile(ctx context.Context, namespace, device, channel, name string, r io.Reader, size int64) error
	PollOwnDevice(namespace string, since uint64) ([]OwnDeviceMessage, uint64)
}

// ErrKendiCihazYok, gönderilecek çevrimiçi kendi cihaz olmadığında arka
// ucun döndürdüğü hatadır; HTTP'de 409 olarak taşınır.
var ErrKendiCihazYok = errors.New("aynı ağda çevrimiçi başka bir cihazın yok")

// KendiCihazAyarla, /api/v1/devices* uçlarının arka ucunu bağlar.
func (s *Server) KendiCihazAyarla(b OwnDeviceBackend) { s.kendiCihaz = b }

func kendiCihazHazirDegil(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	writeJSON(w, errResp{Error: "kendi cihazlar kanalı etkin değil"})
}

func kendiCihazHatasi(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrKendiCihazYok) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		writeJSON(w, errResp{Error: err.Error()})
		return
	}
	writeErr(w, err)
}

// gecerliCihazID, kalıcı cihaz kimliğinin biçimidir (boş: hepsi).
func gecerliCihazID(id string) bool {
	if len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// dosyaAdiTemizle, gelen dosya adı bilgisini yalnızca son öğeye indirger;
// ad hiçbir yerde yol olarak kullanılmaz, yalnızca bilgi içindir.
func dosyaAdiTemizle(ad string) string {
	ad = strings.TrimSpace(path.Base(strings.ReplaceAll(ad, "\\", "/")))
	if ad == "." || ad == "/" || !utf8.ValidString(ad) {
		return ""
	}
	if len(ad) > kendiCihazAzamiAd {
		ad = ad[:kendiCihazAzamiAd]
		for !utf8.ValidString(ad) {
			ad = ad[:len(ad)-1]
		}
	}
	return ad
}

func (s *Server) getOwnDevices(w http.ResponseWriter, r *http.Request) {
	if s.kendiCihaz == nil {
		kendiCihazHazirDegil(w)
		return
	}
	if _, ok := s.eklentiP2PAlani(r); !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	self, cihazlar := s.kendiCihaz.OwnDevices()
	if cihazlar == nil {
		cihazlar = []OwnDevice{}
	}
	writeJSON(w, OwnDevicesResp{Self: self, Devices: cihazlar})
}

func (s *Server) postOwnDeviceSend(w http.ResponseWriter, r *http.Request) {
	if s.kendiCihaz == nil {
		kendiCihazHazirDegil(w)
		return
	}
	alan, ok := s.eklentiP2PAlani(r)
	if !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	var req OwnDeviceSendReq
	if !decodeBodyN(w, r, &req, int64(enBuyukP2PYuk*2+4096)) {
		return
	}
	if !gecerliCihazID(req.Device) || !gecerliP2PKanali(req.Channel) {
		writeBadRequest(w, "geçerli device ve channel gerekli")
		return
	}
	yuk, ok := p2pYukCoz(req.Payload, req.PayloadB64)
	if !ok {
		writeBadRequest(w, "geçersiz ya da çok büyük yük (en fazla 48 KiB)")
		return
	}
	if err := s.kendiCihaz.SendOwnDevice(r.Context(), alan, req.Device, req.Channel, yuk); err != nil {
		kendiCihazHatasi(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// postOwnDeviceFile, gövdedeki dosyayı (application/octet-stream) kendi
// cihaza gönderir; cihaz, kanal ve dosya adı sorgu parametreleridir.
func (s *Server) postOwnDeviceFile(w http.ResponseWriter, r *http.Request) {
	if s.kendiCihaz == nil {
		kendiCihazHazirDegil(w)
		return
	}
	alan, ok := s.eklentiP2PAlani(r)
	if !ok {
		writeForbidden(w, "geçersiz eklenti kimliği")
		return
	}
	q := r.URL.Query()
	cihaz, kanal := q.Get("device"), q.Get("channel")
	if !gecerliCihazID(cihaz) || !gecerliP2PKanali(kanal) {
		writeBadRequest(w, "geçerli device ve channel gerekli")
		return
	}
	if r.ContentLength <= 0 || r.ContentLength > KendiCihazAzamiDosya {
		writeBadRequest(w, "dosya boyutu bilinmiyor ya da 1 GiB'ı aşıyor")
		return
	}
	govde := http.MaxBytesReader(w, r.Body, r.ContentLength)
	if err := s.kendiCihaz.SendOwnDeviceFile(r.Context(), alan, cihaz, kanal, dosyaAdiTemizle(q.Get("name")), govde, r.ContentLength); err != nil {
		kendiCihazHatasi(w, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) getOwnDevicePoll(w http.ResponseWriter, r *http.Request) {
	if s.kendiCihaz == nil {
		kendiCihazHazirDegil(w)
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
	msgs, cursor := s.kendiCihaz.PollOwnDevice(alan, since)
	if msgs == nil {
		msgs = []OwnDeviceMessage{}
	}
	writeJSON(w, OwnDevicePollResp{Messages: msgs, Cursor: cursor})
}

// OwnDevices, bu cihazı ve kimliğini kanıtlamış öbür kendi cihazlarını
// döner ("p2p" izni; API sürüm 6). Eski AND'da IsNotFound(err) doğrudur.
func (c *Client) OwnDevices() (self OwnDevice, devices []OwnDevice, err error) {
	var out OwnDevicesResp
	err = c.get("/api/v1/devices", &out)
	return out.Self, out.Devices, err
}

// OwnDeviceSend, kendi cihazdaki aynı eklentiye ileti (en fazla 48 KiB)
// gönderir; device boşsa çevrimiçi tüm kendi cihazlara. Karşı AND iletiyi
// aldığında döner. Çevrimiçi cihaz yoksa IsNoOwnDevice(err) doğrudur.
func (c *Client) OwnDeviceSend(device, channel string, payload []byte) error {
	var bos any
	return c.postJSON("/api/v1/devices/send", OwnDeviceSendReq{Device: device, Channel: channel, PayloadB64: base64.StdEncoding.EncodeToString(payload)}, &bos)
}

// OwnDeviceSendFile, localPath'teki dosyayı (en fazla 1 GiB) kendi cihazdaki
// aynı eklentiye gönderir ("file" izni). Dosyayı AND değil bu süreç okur.
func (c *Client) OwnDeviceSendFile(device, channel, localPath string) error {
	f, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > KendiCihazAzamiDosya {
		return fmt.Errorf("gönderilemez: %s (boş, dosya değil ya da 1 GiB'tan büyük)", filepath.Base(localPath))
	}
	q := url.Values{"device": {device}, "channel": {channel}, "name": {filepath.Base(localPath)}}
	req, err := http.NewRequest(http.MethodPost, c.base+"/api/v1/devices/file?"+q.Encode(), f)
	if err != nil {
		return err
	}
	req.ContentLength = st.Size()
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-And-Token", c.token)
	resp, err := c.hcFile.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e errResp
		json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&e) //nolint:errcheck
		return &APIError{Status: resp.StatusCode, Message: e.Error}
	}
	return nil
}

// OwnDevicePoll, since imlecinden sonra kendi cihazlardan gelen ileti ve
// dosyaları ve yeni imleci döner.
func (c *Client) OwnDevicePoll(since uint64) ([]OwnDeviceMessage, uint64, error) {
	var out OwnDevicePollResp
	err := c.get("/api/v1/devices/poll?since="+strconv.FormatUint(since, 10), &out)
	return out.Messages, out.Cursor, err
}

// IsNoOwnDevice, err'in "çevrimiçi kendi cihaz yok" olduğudur.
func IsNoOwnDevice(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Status == http.StatusConflict
}
