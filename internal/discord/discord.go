// Package discord, AND açıkken kullanıcının Discord profilinde "Oynuyor: AND"
// kartını (Rich Presence) gösterir.
//
// Discord masaüstü uygulaması aynı makinedeki programlarla yerel bir IPC
// kanalı üzerinden konuşur: Windows'ta \\.\pipe\discord-ipc-N adlı named
// pipe, Linux ve macOS'ta $XDG_RUNTIME_DIR (yoksa TMPDIR, /tmp) altındaki
// discord-ipc-N unix soketi (N = 0..9). Her ileti 8 baytlık bir başlıkla
// gider — küçük-endian uint32 işlem kodu ve uint32 uzunluk — ardından JSON
// gövde gelir. Bağlantı bir el sıkışmayla (Discord Developer Portal'daki
// uygulamanın kimliği) açılır, sonra SET_ACTIVITY komutlarıyla kart
// güncellenir. Bağlantı kapanınca Discord kartı kendiliğinden kaldırır.
//
// Paket internete çıkmaz ve Discord'a kendiliğinden hiçbir şey göndermez:
// yalnızca çağıranın verdiği Etkinlik'i iletir. Discord kapalıysa ya da
// kurulu değilse Yayinci sessizce bekler, Discord açıldığında bağlanır.
package discord

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// islemKodu, IPC çerçevesinin türüdür.
type islemKodu uint32

const (
	opElSikis islemKodu = 0 // ilk ileti: {"v":1,"client_id":"..."}
	opCerceve islemKodu = 1 // komutlar ve yanıtları
	opKapat   islemKodu = 2 // Discord bağlantıyı kapatıyor: {"code":..,"message":..}
	opPing    islemKodu = 3
	opPong    islemKodu = 4
)

// enFazlaGovde, Discord'dan okunacak bir çerçevenin en büyük gövdesidir.
// READY yanıtı kullanıcı bilgisini taşıdığı için birkaç KB'dir; bundan büyük
// bir uzunluk bozuk (ya da Discord olmayan) bir karşı taraf demektir.
const enFazlaGovde = 1 << 20

// yanitSuresi, Discord'un bir komuta yanıt vermesi için beklenen en uzun
// süredir. Yanıt gelmezse bağlantı askıda sayılır.
const yanitSuresi = 5 * time.Second

var (
	// ErrDiscordYok: Discord açık değil (ya da kurulu değil).
	ErrDiscordYok = errors.New("discord: Discord açık değil")
	// ErrUygulamaKimligi: uygulama kimliği bir Discord kimliği (snowflake)
	// değil.
	ErrUygulamaKimligi = errors.New("discord: geçersiz uygulama kimliği")
	// ErrKapali: bağlantı kapandı.
	ErrKapali = errors.New("discord: bağlantı kapalı")
	// ErrZamanAsimi: Discord zamanında yanıt vermedi.
	ErrZamanAsimi = errors.New("discord: yanıt zaman aşımına uğradı")
)

// KapanisHatasi, Discord'un bağlantıyı kapatırken bildirdiği nedendir
// (ör. 4000 "Invalid Client ID").
type KapanisHatasi struct {
	Kod   int
	Mesaj string
}

func (h *KapanisHatasi) Error() string {
	return fmt.Sprintf("discord: bağlantıyı kapattı (%d): %s", h.Kod, h.Mesaj)
}

// Kalici, aynı kimlikle yeniden denemenin işe yaramayacağıdır: Discord
// uygulama kimliğini tanımıyor.
func (h *KapanisHatasi) Kalici() bool { return h.Kod == 4000 }

// KomutHatasi, Discord'un bir komutu reddetmesidir (ör. kartta geçersiz bir
// alan). Bağlantı açık kalır.
type KomutHatasi struct {
	Kod   int
	Mesaj string
}

func (h *KomutHatasi) Error() string {
	return fmt.Sprintf("discord: komut reddedildi (%d): %s", h.Kod, h.Mesaj)
}

// Tur, kartın başlığıdır: Discord "Oynuyor", "Dinliyor", "İzliyor" ya da
// "Yarışıyor" yazar.
type Tur int

const (
	Oynuyor   Tur = 0
	Dinliyor  Tur = 2
	Izliyor   Tur = 3
	Yarisiyor Tur = 5
)

// Dugme, kartın altındaki bağlantı düğmesidir. Düğmeleri kartı görenler
// tıklayabilir (Discord kişinin kendi kartındaki düğmeleri tıklatmaz).
type Dugme struct {
	Etiket string // en çok 32 karakter
	URL    string // http(s), en çok 512 karakter
}

// Etkinlik, Discord'da gösterilen karttır. Boş alanlar gösterilmez.
type Etkinlik struct {
	Tur Tur
	// Ayrinti, uygulama adının altındaki ilk satırdır (details).
	Ayrinti string
	// Durum, ikinci satırdır (state).
	Durum string
	// Baslangic sıfır değilse Discord "geçen süre" sayacını gösterir.
	Baslangic time.Time
	// BuyukResim, Developer Portal'a yüklenmiş bir görselin adı ya da bir
	// https adresidir; BuyukResimYazisi üzerine gelince görünür.
	BuyukResim       string
	BuyukResimYazisi string
	// KucukResim, büyük resmin köşesindeki küçük rozettir.
	KucukResim       string
	KucukResimYazisi string
	// Dugmeler en çok iki tanedir; fazlası atılır.
	Dugmeler []Dugme
}

// Discord'un alan sınırları. Metin alanları 2–128 karakter olmalıdır: tek
// karakterlik bir metin bütün komutu reddettirir.
const (
	metinEnAz     = 2
	metinEnFazla  = 128
	resimEnFazla  = 256
	dugmeEnFazla  = 2
	etiketEnFazla = 32
	urlEnFazla    = 512
)

// temiz, e'nin Discord'un kabul edeceği biçimidir: metinler kırpılır ve
// sınıra sığdırılır, kısa metinler ve geçersiz düğmeler atılır, başlangıç
// saniyeye yuvarlanır (iki kartın karşılaştırılabilmesi için).
func (e Etkinlik) temiz() Etkinlik {
	t := Etkinlik{
		Tur:              e.Tur,
		Ayrinti:          metinSigdir(e.Ayrinti, metinEnFazla),
		Durum:            metinSigdir(e.Durum, metinEnFazla),
		BuyukResim:       resimSigdir(e.BuyukResim),
		BuyukResimYazisi: metinSigdir(e.BuyukResimYazisi, metinEnFazla),
		KucukResim:       resimSigdir(e.KucukResim),
		KucukResimYazisi: metinSigdir(e.KucukResimYazisi, metinEnFazla),
	}
	switch t.Tur {
	case Oynuyor, Dinliyor, Izliyor, Yarisiyor:
	default:
		t.Tur = Oynuyor
	}
	if !e.Baslangic.IsZero() {
		t.Baslangic = time.Unix(e.Baslangic.Unix(), 0)
	}
	for _, d := range e.Dugmeler {
		if len(t.Dugmeler) == dugmeEnFazla {
			break
		}
		etiket := metinSigdir(d.Etiket, etiketEnFazla)
		url := strings.TrimSpace(d.URL)
		if etiket == "" || utf8.RuneCountInString(url) > urlEnFazla ||
			!(strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://")) {
			continue
		}
		t.Dugmeler = append(t.Dugmeler, Dugme{Etiket: etiket, URL: url})
	}
	return t
}

// metinSigdir, s'yi kırpar ve en çok n karaktere indirir (sonuna "…"
// koyarak); metinEnAz'dan kısa kalan metin boş döner.
func metinSigdir(s string, n int) string {
	s = strings.TrimSpace(s)
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	if utf8.RuneCountInString(s) > n {
		r := []rune(s)
		s = strings.TrimSpace(string(r[:n-1])) + "…"
	}
	if utf8.RuneCountInString(s) < metinEnAz {
		return ""
	}
	return s
}

// resimSigdir: görsel adı ya da adresi kesilirse bozulur; sığmayan atılır.
func resimSigdir(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > resimEnFazla {
		return ""
	}
	return s
}

// Esit, iki kartın Discord'da aynı göründüğüdür.
func (e Etkinlik) Esit(o Etkinlik) bool {
	a, b := e.temiz(), o.temiz()
	if a.Tur != b.Tur || a.Ayrinti != b.Ayrinti || a.Durum != b.Durum ||
		!a.Baslangic.Equal(b.Baslangic) ||
		a.BuyukResim != b.BuyukResim || a.BuyukResimYazisi != b.BuyukResimYazisi ||
		a.KucukResim != b.KucukResim || a.KucukResimYazisi != b.KucukResimYazisi ||
		len(a.Dugmeler) != len(b.Dugmeler) {
		return false
	}
	for i := range a.Dugmeler {
		if a.Dugmeler[i] != b.Dugmeler[i] {
			return false
		}
	}
	return true
}

// Discord'a giden JSON.
type (
	aktiviteJSON struct {
		Type       int         `json:"type"`
		Details    string      `json:"details,omitempty"`
		State      string      `json:"state,omitempty"`
		Timestamps *zamanJSON  `json:"timestamps,omitempty"`
		Assets     *varlikJSON `json:"assets,omitempty"`
		Buttons    []dugmeJSON `json:"buttons,omitempty"`
		Instance   bool        `json:"instance"`
	}
	zamanJSON struct {
		Start int64 `json:"start"`
	}
	varlikJSON struct {
		LargeImage string `json:"large_image,omitempty"`
		LargeText  string `json:"large_text,omitempty"`
		SmallImage string `json:"small_image,omitempty"`
		SmallText  string `json:"small_text,omitempty"`
	}
	dugmeJSON struct {
		Label string `json:"label"`
		URL   string `json:"url"`
	}
	ayarlaArgs struct {
		PID      int           `json:"pid"`
		Activity *aktiviteJSON `json:"activity,omitempty"`
	}
	komutJSON struct {
		Cmd   string `json:"cmd"`
		Args  any    `json:"args"`
		Nonce string `json:"nonce"`
	}
	yanitJSON struct {
		Cmd   string          `json:"cmd"`
		Evt   string          `json:"evt"`
		Nonce string          `json:"nonce"`
		Data  json.RawMessage `json:"data"`
	}
	hataJSON struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
)

func (e Etkinlik) json() *aktiviteJSON {
	t := e.temiz()
	a := &aktiviteJSON{Type: int(t.Tur), Details: t.Ayrinti, State: t.Durum}
	if !t.Baslangic.IsZero() {
		// Discord'un RPC belgesindeki gibi Unix saniyesi.
		a.Timestamps = &zamanJSON{Start: t.Baslangic.Unix()}
	}
	v := varlikJSON{
		LargeImage: t.BuyukResim, LargeText: t.BuyukResimYazisi,
		SmallImage: t.KucukResim, SmallText: t.KucukResimYazisi,
	}
	if v != (varlikJSON{}) {
		a.Assets = &v
	}
	for _, d := range t.Dugmeler {
		a.Buttons = append(a.Buttons, dugmeJSON{Label: d.Etiket, URL: d.URL})
	}
	return a
}

// cerceveYaz, bir çerçeveyi tek bir Write ile yazar: başlık ile gövde ayrı
// yazılırsa ve araya başka bir yazma girerse akış bozulur.
func cerceveYaz(w io.Writer, op islemKodu, govde []byte) error {
	buf := make([]byte, 8+len(govde))
	binary.LittleEndian.PutUint32(buf[0:4], uint32(op))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(len(govde)))
	copy(buf[8:], govde)
	_, err := w.Write(buf)
	return err
}

func cerceveOku(r io.Reader) (islemKodu, []byte, error) {
	var bas [8]byte
	if _, err := io.ReadFull(r, bas[:]); err != nil {
		return 0, nil, err
	}
	op := islemKodu(binary.LittleEndian.Uint32(bas[0:4]))
	n := binary.LittleEndian.Uint32(bas[4:8])
	if n > enFazlaGovde {
		return 0, nil, fmt.Errorf("discord: çerçeve çok büyük (%d bayt)", n)
	}
	govde := make([]byte, n)
	if _, err := io.ReadFull(r, govde); err != nil {
		return 0, nil, err
	}
	return op, govde, nil
}

func kapanisHatasi(govde []byte) *KapanisHatasi {
	var h hataJSON
	_ = json.Unmarshal(govde, &h)
	if h.Message == "" {
		h.Message = "neden bildirilmedi"
	}
	return &KapanisHatasi{Kod: h.Code, Mesaj: h.Message}
}

// gecerliKimlik, s'nin bir Discord kimliği (snowflake: 17–20 basamak)
// olduğudur.
func gecerliKimlik(s string) bool {
	if len(s) < 17 || len(s) > 20 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// Istemci, Discord'a açılmış tek bir IPC bağlantısıdır. Yöntemleri eşzamanlı
// çağrılabilir. Bağlantı koptuğunda Bitti kapanır; yeniden bağlanmak
// çağıranın işidir (bkz. Yayinci).
type Istemci struct {
	conn net.Conn
	pid  int

	yazMu sync.Mutex // çerceveler birbirine karışmasın

	bekleyenMu sync.Mutex
	bekleyen   map[string]chan yanitJSON

	sayac atomic.Uint64

	bitti     chan struct{}
	kapatOnce sync.Once
	hata      error // bitti kapandıktan sonra okunur
}

// Baglan, Discord'u bulur ve uygulamaKimligi ile el sıkışır. Discord açık
// değilse ErrDiscordYok, kimliği tanımıyorsa Kalici() olan bir
// *KapanisHatasi döner.
func Baglan(ctx context.Context, uygulamaKimligi string) (*Istemci, error) {
	if !gecerliKimlik(uygulamaKimligi) {
		return nil, ErrUygulamaKimligi
	}
	conn, err := ipcBaglan(ctx)
	if err != nil {
		return nil, err
	}
	return elSikis(ctx, conn, uygulamaKimligi, os.Getpid())
}

// elSikis, açık bir bağlantı üzerinde el sıkışır ve okuma döngüsünü başlatır.
// Hata olursa conn kapatılır.
func elSikis(ctx context.Context, conn net.Conn, uygulamaKimligi string, pid int) (*Istemci, error) {
	son := time.Now().Add(yanitSuresi)
	if d, ok := ctx.Deadline(); ok && d.Before(son) {
		son = d
	}
	_ = conn.SetDeadline(son)
	// ctx iptal edilirse bekleyen okuma/yazma hemen biter.
	durdur := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Unix(1, 0)) })
	basarisiz := func(err error) (*Istemci, error) {
		durdur()
		_ = conn.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}

	govde, _ := json.Marshal(map[string]any{"v": 1, "client_id": uygulamaKimligi})
	if err := cerceveYaz(conn, opElSikis, govde); err != nil {
		return basarisiz(fmt.Errorf("discord: el sıkışma yazılamadı: %w", err))
	}
	for {
		op, govde, err := cerceveOku(conn)
		if err != nil {
			return basarisiz(fmt.Errorf("discord: el sıkışma yanıtı okunamadı: %w", err))
		}
		switch op {
		case opKapat:
			return basarisiz(kapanisHatasi(govde))
		case opPing:
			if err := cerceveYaz(conn, opPong, govde); err != nil {
				return basarisiz(err)
			}
			continue
		case opCerceve:
			var y yanitJSON
			if err := json.Unmarshal(govde, &y); err != nil {
				return basarisiz(fmt.Errorf("discord: el sıkışma yanıtı çözülemedi: %w", err))
			}
			if y.Cmd == "DISPATCH" && y.Evt == "READY" {
				if !durdur() {
					// ctx tam bu anda iptal edildi.
					return basarisiz(ctx.Err())
				}
				_ = conn.SetDeadline(time.Time{})
				i := &Istemci{
					conn:     conn,
					pid:      pid,
					bekleyen: map[string]chan yanitJSON{},
					bitti:    make(chan struct{}),
				}
				go i.oku()
				return i, nil
			}
			return basarisiz(fmt.Errorf("discord: beklenmeyen el sıkışma yanıtı: %s/%s", y.Cmd, y.Evt))
		default:
			return basarisiz(fmt.Errorf("discord: beklenmeyen işlem kodu %d", op))
		}
	}
}

// oku, bağlantı kapanana kadar Discord'dan gelenleri okur: ping'lere yanıt
// verir, komut yanıtlarını bekleyen çağrılara iletir.
func (i *Istemci) oku() {
	for {
		op, govde, err := cerceveOku(i.conn)
		if err != nil {
			i.kapat(fmt.Errorf("%w: %v", ErrKapali, err))
			return
		}
		switch op {
		case opPing:
			if err := i.yaz(opPong, govde); err != nil {
				i.kapat(fmt.Errorf("%w: %v", ErrKapali, err))
				return
			}
		case opKapat:
			i.kapat(kapanisHatasi(govde))
			return
		case opCerceve:
			var y yanitJSON
			if json.Unmarshal(govde, &y) != nil || y.Nonce == "" {
				continue // olaylar (DISPATCH) ve çözülemeyenler yok sayılır
			}
			i.bekleyenMu.Lock()
			ch := i.bekleyen[y.Nonce]
			delete(i.bekleyen, y.Nonce)
			i.bekleyenMu.Unlock()
			if ch != nil {
				ch <- y // tamponlu, tek yanıt
			}
		}
	}
}

func (i *Istemci) yaz(op islemKodu, govde []byte) error {
	i.yazMu.Lock()
	defer i.yazMu.Unlock()
	_ = i.conn.SetWriteDeadline(time.Now().Add(yanitSuresi))
	return cerceveYaz(i.conn, op, govde)
}

func (i *Istemci) kapat(err error) {
	i.kapatOnce.Do(func() {
		i.hata = err
		_ = i.conn.Close()
		close(i.bitti)
	})
}

// Bitti, bağlantı kapandığında kapanır.
func (i *Istemci) Bitti() <-chan struct{} { return i.bitti }

// Hata, bağlantının neden kapandığıdır (Bitti kapanmadan önce nil).
func (i *Istemci) Hata() error {
	select {
	case <-i.bitti:
		return i.hata
	default:
		return nil
	}
}

// Kapat, bağlantıyı kapatır; Discord kartı kaldırır.
func (i *Istemci) Kapat() error {
	i.kapat(ErrKapali)
	return nil
}

// Ayarla, kartı e yapar; e nil ise kartı kaldırır. Discord'un yanıtını
// bekler: kart reddedilirse *KomutHatasi döner (bağlantı açık kalır).
func (i *Istemci) Ayarla(ctx context.Context, e *Etkinlik) error {
	args := ayarlaArgs{PID: i.pid}
	if e != nil {
		args.Activity = e.json()
	}
	nonce := strconv.FormatUint(i.sayac.Add(1), 10)
	govde, err := json.Marshal(komutJSON{Cmd: "SET_ACTIVITY", Args: args, Nonce: nonce})
	if err != nil {
		return err
	}
	ch := make(chan yanitJSON, 1)
	i.bekleyenMu.Lock()
	i.bekleyen[nonce] = ch
	i.bekleyenMu.Unlock()
	defer func() {
		i.bekleyenMu.Lock()
		delete(i.bekleyen, nonce)
		i.bekleyenMu.Unlock()
	}()

	if err := i.yaz(opCerceve, govde); err != nil {
		i.kapat(fmt.Errorf("%w: %v", ErrKapali, err))
		return i.Hata()
	}
	zaman := time.NewTimer(yanitSuresi)
	defer zaman.Stop()
	select {
	case y := <-ch:
		if y.Evt == "ERROR" {
			var h hataJSON
			_ = json.Unmarshal(y.Data, &h)
			return &KomutHatasi{Kod: h.Code, Mesaj: h.Message}
		}
		return nil
	case <-i.bitti:
		return i.Hata()
	case <-ctx.Done():
		return ctx.Err()
	case <-zaman.C:
		return ErrZamanAsimi
	}
}
