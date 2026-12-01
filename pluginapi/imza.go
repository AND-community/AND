package pluginapi

// imza.go — eklentilerin AND kimliğiyle imzalatması (POST /api/v1/sign,
// IzinImza) ve harici araçların AND'a bağlanan istemcisi (NewHariciClient).
//
// AND, eklentinin verdiği veriyi olduğu gibi değil, önüne sabit bir alan
// ayırıcı ve eklentinin adını koyarak imzalar (bkz. EklentiImzaVerisi). AND'ın
// kendi imzaladığı hiçbir şey (forum gönderisi ve yanıtı, sohbet mesajı,
// moderasyon kararları, libp2p el sıkışması) bu önekle başlamadığı için bir
// eklenti bu uçla onlardan birini taklit edemez; ad da önekte olduğundan bir
// eklentinin imzası başka bir eklentininkinin yerine geçmez. Eklentinin adı
// API anahtarından gelir; yalnızca tam yetkili istemci (AND'ın kendisi ya da
// harici dinleyicideki güvenilir araç) adı isteğinde verir.
//
// İmza, AND kimliğinin Ed25519 anahtarıyladır. Kimliğin libp2p Peer ID'si
// aynı anahtardan türetildiği için doğrulayan, açık anahtarı Peer ID'den
// çıkarabilir; ayrıca anahtar dağıtmak gerekmez.

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"
)

// eklentiImzaOneki, eklenti imzalarının alan ayırıcısıdır.
const eklentiImzaOneki = "AND-EKLENTI-IMZA/1\x00"

// maxImzaVerisi, bir imza isteğindeki verinin en büyük boyutudur.
const maxImzaVerisi = 1 << 20

// EklentiImzaVerisi, eklenti adına imzalanan baytlardır: alan ayırıcı,
// eklentinin adı, NUL ve veri. Doğrulayan aynı baytları kurar.
func EklentiImzaVerisi(eklenti string, veri []byte) []byte {
	out := make([]byte, 0, len(eklentiImzaOneki)+len(eklenti)+1+len(veri))
	out = append(out, eklentiImzaOneki...)
	out = append(out, eklenti...)
	out = append(out, 0)
	return append(out, veri...)
}

// ImzaIstegi, POST /api/v1/sign'ın gövdesidir. Eklenti yalnızca tam yetkili
// istemcide dikkate alınır; eklentiler için ad API anahtarından gelir.
type ImzaIstegi struct {
	Veri    []byte `json:"veri"`
	Eklenti string `json:"eklenti,omitempty"`
}

// ImzaYaniti, imzayla birlikte imzalayan kimliğin Peer ID'si ve açık
// anahtarıdır (onaltılık).
type ImzaYaniti struct {
	Imza        []byte `json:"imza"`
	PeerID      string `json:"peer_id"`
	AcikAnahtar string `json:"acik_anahtar"`
}

// ImzalayiciAyarla, AND kimliğinin imzalama işlevini verir (AND başlarken
// çağırır). Verilmezse imza uç noktası 503 döner.
func (s *Server) ImzalayiciAyarla(f func(veri []byte) []byte) { s.imzalayici = f }

func (s *Server) postSign(w http.ResponseWriter, r *http.Request) {
	var req ImzaIstegi
	if !decodeBodyN(w, r, &req, maxImzaVerisi*2) {
		return
	}
	y, _ := r.Context().Value(yetkiAnahtari{}).(yetki)
	eklenti := y.eklenti
	if y.tam {
		eklenti = req.Eklenti
	}
	if strings.TrimSpace(eklenti) == "" || strings.ContainsRune(eklenti, 0) {
		writeBadRequest(w, "imza için geçerli bir eklenti adı gerekli")
		return
	}
	if len(req.Veri) > maxImzaVerisi {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		writeJSON(w, errResp{Error: "imzalanacak veri çok büyük"})
		return
	}
	if s.imzalayici == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		writeJSON(w, errResp{Error: "bu AND imzalayamıyor"})
		return
	}
	writeJSON(w, ImzaYaniti{
		Imza:        s.imzalayici(EklentiImzaVerisi(eklenti, req.Veri)),
		PeerID:      s.id.PeerIDStr(),
		AcikAnahtar: s.id.PubKeyHex(),
	})
}

// Sign, veriyi AND kimliğiyle bu eklentinin adına imzalatır (IzinImza
// gerekir). Doğrulama için EklentiImzaVerisi(eklentiAdı, veri) kullanılır.
func (c *Client) Sign(veri []byte) (ImzaYaniti, error) {
	var y ImzaYaniti
	return y, c.postJSON("/api/v1/sign", ImzaIstegi{Veri: veri}, &y)
}

// SignFor, tam yetkili bir istemcinin (harici araç) veriyi eklenti adına
// imzalatmasıdır. Bir eklentinin anahtarıyla çağrılırsa ad yok sayılır ve
// eklentinin kendi adı kullanılır.
func (c *Client) SignFor(eklenti string, veri []byte) (ImzaYaniti, error) {
	var y ImzaYaniti
	return y, c.postJSON("/api/v1/sign", ImzaIstegi{Veri: veri, Eklenti: eklenti}, &y)
}

// NewHariciClient, dataDir'i kullanan çalışan AND'ın harici dinleyicisine
// (Ayarlar'daki harici bağlantı ya da AND_ENABLE_EXTERNAL_API; yalnızca aynı
// işletim sistemi kullanıcısı bağlanabilir) bağlanan, tam yetkili bir
// istemcidir. Komut satırı araçları gibi AND'ın başlatmadığı güvenilir yerel
// araçlar içindir. AND kapalıysa ya da harici bağlantı kapalıysa istekler
// bağlantı hatası verir.
func NewHariciClient(dataDir string) *Client {
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialExternal(ctx, dataDir)
		},
	}
	return &Client{
		base:   "http://and-harici",
		hc:     &http.Client{Timeout: 35 * time.Second, Transport: tr},
		hcFile: &http.Client{Transport: tr},
	}
}
