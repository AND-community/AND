package esle

// kimlik.go — and-kimlik-v1: kurtarma koduyla geri yüklenen bir kimliğin
// adını ve şifreli kimlik dosyasını, aynı ağda bu kimliğin açık olduğu
// cihazdan onaysız almak.
//
// Kurtarma kodu yalnızca kimliğin anahtarını üretir; görünen ad ve diğer
// cihazdaki şifre kimlik dosyasındadır. AND açıkken (kilit açıldıktan
// sonra) her cihaz küçük bir yanıtlayıcı çalıştırır:
//
//   - Keşif (UDP 41741): yeni cihaz {p, s:"ara", e: etiket} yayınlar;
//     etiket, kimliğin genel anahtarının özetidir. Yanıtlayıcı yalnızca
//     kendi etiketine {p, ad, port} ile yanıt verir, başka kimlik arayanlara
//     sessiz kalır.
//   - Aktarım (TCP, rastgele port): Bilgisayardan bağla'nın el sıkışması ve
//     şifreli kanalı (bkz. kanal.go). Ardından iki taraf kanalın bağlam
//     değerini (kanal.bag; kanala özgü, iki uçta aynı) kimliğin Ed25519
//     anahtarıyla imzalar: önce yeni cihaz (kanıt), sonra yanıtlayıcı
//     (paketle birlikte). Bu imzalar yalnızca kimliğin özel anahtarıyla —
//     kurtarma koduyla ya da açık kimlik dosyasıyla — üretilebilir; bağlam
//     her kanala özgü olduğundan ortadaki biri imzayı başka bir kanala
//     taşıyamaz. Bu yüzden onay sorulmaz: kanıtı üreten hesabın sahibidir.
//
// Paket, Bilgisayardan bağla'nınkiyle aynıdır: şifreli kimlik dosyası
// (yeni cihazda diğer cihazdaki şifreyle açılır), görünen ad ve cihaz adı.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net"
	"strconv"
	"sync"
	"time"
)

const (
	// KimlikProtokol, keşif mesajlarının ve imzaların protokol adıdır.
	KimlikProtokol = "and-kimlik-v1"
	// KimlikKesifPortu, yanıtlayıcının keşif için dinlediği UDP portudur.
	KimlikKesifPortu = 41741
	// azamiKimlikBaglantisi, aynı anda karşılanan bağlantı sayısıdır.
	azamiKimlikBaglantisi = 4
	// varsayilanKimlikArama, keşfin varsayılan süresidir.
	varsayilanKimlikArama = 2 * time.Second
)

var (
	// ErrKimlikYok: aynı ağda bu kimliğin açık olduğu bir cihaz bulunamadı.
	ErrKimlikYok = errors.New("esle: bu kimliğin açık olduğu bir cihaz bulunamadı")
	// ErrKimlikKaniti: karşı taraf aynı kimliği kanıtlayamadı.
	ErrKimlikKaniti = errors.New("esle: karşı cihaz aynı kimliği kanıtlayamadı")
)

type kimlikKaniti struct {
	Anahtar []byte `json:"anahtar"`
	Imza    []byte `json:"imza"`
}

type kimlikYaniti struct {
	Paket *Paket `json:"paket,omitempty"`
	Imza  []byte `json:"imza,omitempty"`
	Hata  bool   `json:"hata,omitempty"`
}

// kimlikEtiketi, keşifte aranan kimliğin etiketidir.
func kimlikEtiketi(pub ed25519.PublicKey) string {
	h := sha256.Sum256(append([]byte(KimlikProtokol+" etiket "), pub...))
	return hex.EncodeToString(h[:16])
}

// kimlikImzaMetni, rolün (istemci|sunucu) kanal bağlamı üzerindeki imza
// metnidir; roller ayrı olduğundan bir imza karşı tarafınki yerine geçmez.
func kimlikImzaMetni(rol string, bag []byte) []byte {
	return append([]byte(KimlikProtokol+" "+rol+" "), bag...)
}

// KimlikAyar, kimlik yanıtlayıcısının ayarlarıdır.
type KimlikAyar struct {
	Anahtar  ed25519.PrivateKey    // bu cihazda açık kimliğin anahtarı
	CihazAdi string                // keşifte ve pakette görünen cihaz adı
	Paket    func() (Paket, error) // kanıttan sonra gönderilecek paket
	Dinle    string                // dinlenecek IPv4 adresi; boşsa tüm arayüzler
	UDPPort  int                   // keşif portu; 0: KimlikKesifPortu, <0: keşif yok
}

// KimlikYanitlayici, AND açıkken aynı kimliği kanıtlayan yeni cihaza adı ve
// şifreli kimlik dosyasını veren sunucudur.
type KimlikYanitlayici struct {
	ayar   KimlikAyar
	pub    ed25519.PublicKey
	etiket string
	ln     net.Listener
	udp    net.PacketConn
	yer    chan struct{}

	mu          sync.Mutex
	kapandi     bool
	baglantilar map[net.Conn]struct{}
}

// KimlikYanitlayiciBaslat, yanıtlayıcıyı açar. Keşif portu tutulamazsa (ör.
// aynı bilgisayarda başka bir AND açık) yanıtlayıcı keşifsiz çalışır.
func KimlikYanitlayiciBaslat(ayar KimlikAyar) (*KimlikYanitlayici, error) {
	if len(ayar.Anahtar) != ed25519.PrivateKeySize || ayar.Paket == nil {
		return nil, errors.New("esle: kimlik yanıtlayıcısı için anahtar ve paket gerekli")
	}
	ln, err := net.Listen("tcp4", net.JoinHostPort(ayar.Dinle, "0"))
	if err != nil {
		return nil, err
	}
	pub := ayar.Anahtar.Public().(ed25519.PublicKey)
	y := &KimlikYanitlayici{ayar: ayar, pub: pub, etiket: kimlikEtiketi(pub), ln: ln,
		yer: make(chan struct{}, azamiKimlikBaglantisi), baglantilar: map[net.Conn]struct{}{}}
	if ayar.UDPPort >= 0 {
		port := ayar.UDPPort
		if port == 0 {
			port = KimlikKesifPortu
		}
		if u, err := net.ListenPacket("udp4", net.JoinHostPort(ayar.Dinle, strconv.Itoa(port))); err != nil {
			log.Printf("esle: kimlik keşif portu %d açılamadı: %v", port, err)
		} else {
			y.udp = u
			go y.kesifDinle()
		}
	}
	go y.kabulEt()
	return y, nil
}

// Port, yanıtlayıcının TCP portudur.
func (y *KimlikYanitlayici) Port() int { return y.ln.Addr().(*net.TCPAddr).Port }

// Kapat, dinlemeyi ve açık bağlantıları kapatır; birden çok kez çağrılabilir.
func (y *KimlikYanitlayici) Kapat() {
	y.mu.Lock()
	if y.kapandi {
		y.mu.Unlock()
		return
	}
	y.kapandi = true
	for c := range y.baglantilar {
		_ = c.Close()
	}
	y.mu.Unlock()
	_ = y.ln.Close()
	if y.udp != nil {
		_ = y.udp.Close()
	}
}

func (y *KimlikYanitlayici) kesifDinle() {
	buf := make([]byte, 512)
	for {
		n, kaynak, err := y.udp.ReadFrom(buf)
		if err != nil {
			return
		}
		var m kesifMesaji
		if json.Unmarshal(buf[:n], &m) != nil || m.P != KimlikProtokol || m.S != "ara" || m.E != y.etiket {
			continue
		}
		cevap, err := json.Marshal(kesifMesaji{P: KimlikProtokol, Ad: y.ayar.CihazAdi, Port: y.Port()})
		if err == nil {
			_, _ = y.udp.WriteTo(cevap, kaynak)
		}
	}
}

func (y *KimlikYanitlayici) kabulEt() {
	for {
		c, err := y.ln.Accept()
		if err != nil {
			return
		}
		select {
		case y.yer <- struct{}{}:
		default:
			_ = c.Close() // aynı anda çok bağlantı: yenisi kapatılır
			continue
		}
		y.mu.Lock()
		if y.kapandi {
			y.mu.Unlock()
			_ = c.Close()
			<-y.yer
			return
		}
		y.baglantilar[c] = struct{}{}
		y.mu.Unlock()
		go func() {
			defer func() {
				y.mu.Lock()
				delete(y.baglantilar, c)
				y.mu.Unlock()
				_ = c.Close()
				<-y.yer
			}()
			y.karsila(c)
		}()
	}
}

func (y *KimlikYanitlayici) karsila(c net.Conn) {
	_ = c.SetDeadline(time.Now().Add(elSuresi))
	ilk, err := merhabaOku(c)
	if err != nil {
		return
	}
	k, _, err := sunucuEl(c, ilk)
	if err != nil {
		return
	}
	var kanit kimlikKaniti
	if k.oku(&kanit) != nil {
		return
	}
	if !bytes.Equal(kanit.Anahtar, y.pub) || !ed25519.Verify(y.pub, kimlikImzaMetni("istemci", k.bag), kanit.Imza) {
		_ = k.yaz(kimlikYaniti{Hata: true})
		return
	}
	p, err := y.ayar.Paket()
	if err != nil {
		log.Printf("esle: kimlik paketi hazırlanamadı: %v", err)
		_ = k.yaz(kimlikYaniti{Hata: true})
		return
	}
	_ = k.yaz(kimlikYaniti{Paket: &p, Imza: ed25519.Sign(y.ayar.Anahtar, kimlikImzaMetni("sunucu", k.bag))})
}

// KimlikArama, KimlikAl'ın keşif ayarlarıdır; sıfır değeri gerçek ağ içindir.
type KimlikArama struct {
	Ek   []string      // ek yayın ya da tek noktaya sorulacak adresler
	Port int           // keşif portu; 0: KimlikKesifPortu
	Sure time.Duration // keşif süresi; 0: 2 sn
}

// KimlikAl, aynı ağda anahtar'ın kimliğinin açık olduğu bir cihazı bulur,
// aynı kimliği kanıtlar ve ondan paketi alır. Hiçbir cihaz bulunamazsa
// ErrKimlikYok döner.
func KimlikAl(ctx context.Context, anahtar ed25519.PrivateKey, arama KimlikArama) (Paket, error) {
	if len(anahtar) != ed25519.PrivateKeySize {
		return Paket{}, errors.New("esle: geçersiz kimlik anahtarı")
	}
	if arama.Port == 0 {
		arama.Port = KimlikKesifPortu
	}
	if arama.Sure <= 0 {
		arama.Sure = varsayilanKimlikArama
	}
	pub := anahtar.Public().(ed25519.PublicKey)
	bulunanlar := arastir(ctx, arama.Ek, arama.Port, arama.Sure, kesifMesaji{P: KimlikProtokol, S: "ara", E: kimlikEtiketi(pub)})
	sonHata := ErrKimlikYok
	for _, b := range bulunanlar {
		p, err := kimlikIste(ctx, b.Adres, anahtar)
		if err == nil {
			return p, nil
		}
		sonHata = err
		if ctx.Err() != nil {
			break
		}
	}
	return Paket{}, sonHata
}

// KimlikIsteAdres, keşifsiz olarak bilinen bir adresteki yanıtlayıcıdan
// paketi alır (bkz. kimlikIste).
func KimlikIsteAdres(ctx context.Context, adres string, anahtar ed25519.PrivateKey) (Paket, error) {
	if len(anahtar) != ed25519.PrivateKeySize {
		return Paket{}, errors.New("esle: geçersiz kimlik anahtarı")
	}
	return kimlikIste(ctx, adres, anahtar)
}

// kimlikIste, adresteki yanıtlayıcıya bağlanır, kimliği kanıtlar ve paketi
// alır; yanıtlayıcı aynı kimliği kanıtlayamazsa ErrKimlikKaniti döner.
func kimlikIste(ctx context.Context, adres string, anahtar ed25519.PrivateKey) (Paket, error) {
	d := net.Dialer{Timeout: elSuresi}
	c, err := d.DialContext(ctx, "tcp4", adres)
	if err != nil {
		return Paket{}, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(elSuresi))
	dur := context.AfterFunc(ctx, func() { _ = c.SetDeadline(time.Unix(1, 0)) })
	defer dur()
	k, _, err := istemciEl(c)
	if err != nil {
		return Paket{}, err
	}
	pub := anahtar.Public().(ed25519.PublicKey)
	if err := k.yaz(kimlikKaniti{Anahtar: pub, Imza: ed25519.Sign(anahtar, kimlikImzaMetni("istemci", k.bag))}); err != nil {
		return Paket{}, err
	}
	var yanit kimlikYaniti
	if err := k.oku(&yanit); err != nil {
		return Paket{}, err
	}
	if yanit.Hata || yanit.Paket == nil || !ed25519.Verify(pub, kimlikImzaMetni("sunucu", k.bag), yanit.Imza) {
		return Paket{}, ErrKimlikKaniti
	}
	return paketTemizle(*yanit.Paket), nil
}
