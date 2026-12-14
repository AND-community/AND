package network

// yerel.go — Android, Windows, Linux ve macOS'ta ortak çalışan hafif UDP
// yerel ağ keşfi.
//
// Android 11+ SELinux kısıtlaması Go'nun netlink (net.Interfaces) çağrısını
// engellediği için libp2p'nin zeroconf mDNS katmanı Android'de çalışmaz.
// Bu dosya yalnızca standart UDP soketleri kullanır:
//   - Farklı Peer ID'li AND düğümlerini (ör. telefon ↔ bilgisayar) yerel Wi-Fi
//     üzerinde saniyeler içinde birbirine bağlar.
//   - Aynı kimliği (aynı Peer ID) kullanan kullanıcının kendi cihazlarını
//     (ör. kendi telefonu ↔ kendi bilgisayarı) eş cihaz senkronu ve kendi
//     cihazlar kanalı (internal/kendicihaz, ilandaki "kc" portu) için bulur.
//     İlan şifresiz ve sahtelenebilir: iki kanal da karşı tarafın kimliğini
//     ayrıca kanıtlatır.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"
)

// YerelKesifPortu, aynı Wi-Fi/LAN üzerindeki AND düğümlerinin ilan alışverişi
// yaptığı sabit UDP portudur.
const YerelKesifPortu = 41739

const (
	yerelIlanAraligi = 10 * time.Second
	yerelMaxPaket    = 1024
)

type yerelIlan struct {
	V     int    `json:"v"`
	Peer  string `json:"peer"`
	Cihaz string `json:"cihaz"`
	P2P   int    `json:"p2p,omitempty"`
	Es    int    `json:"es,omitempty"`
	// KC, kendi cihazlar kanalının (and-cihaz-v1) TCP portudur; eski sürümler
	// bu alanı göndermez ve yok sayar.
	KC int `json:"kc,omitempty"`
}

// YerelKesifAyar, yerel ağ keşfi başlatma seçenekleridir.
type YerelKesifAyar struct {
	Host        host.Host
	Port        int // 0 ise YerelKesifPortu
	EsCihazPort int // aynı kimlikli cihaz senkron TCP portu (0 ise kapalı)
	OnPeer      func(pi peer.AddrInfo)
	OnEsCihaz   func(adres, cihazID string)
	// KendiCihazPort, kendi cihazlar kanalının TCP portudur (0 ise kapalı);
	// OnKendiCihaz, aynı kimliğin "kc" portlu bir ilanı görülünce çağrılır.
	KendiCihazPort int
	OnKendiCihaz   func(adres string)
}

// YerelKesif, aynı yerel ağdaki AND düğümlerini ve kullanıcının kendi diğer
// cihazlarını UDP yayınıyla bulur.
type YerelKesif struct {
	host        host.Host
	port        int
	esCihazPort int
	cihaz       string
	onPeer      func(peer.AddrInfo)
	onEsCihaz   func(adres, cihazID string)
	kcPort      int
	onKendi     func(adres string)

	conn  net.PacketConn
	durt  chan struct{}
	kapat sync.Once

	mu       sync.Mutex
	yayinlar []string // Android gibi sistemlerden bildirilen ek yayın IP'leri
	gorulen  map[string]time.Time
}

// YerelKesifBaslat, UDP yerel ağ keşfini başlatır. Port açılamazsa hata döner.
func YerelKesifBaslat(ctx context.Context, ayar YerelKesifAyar) (*YerelKesif, error) {
	if ayar.Host == nil {
		return nil, fmt.Errorf("yerel keşif: host nil")
	}
	port := ayar.Port
	if port <= 0 {
		port = YerelKesifPortu
	}
	var rastgele [8]byte
	_, _ = rand.Read(rastgele[:])

	lc := net.ListenConfig{Control: yerelSoketAyarla}
	conn, err := lc.ListenPacket(ctx, "udp4", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("yerel keşif: udp:%d dinlenemedi: %w", port, err)
	}

	y := &YerelKesif{
		host:        ayar.Host,
		port:        port,
		esCihazPort: ayar.EsCihazPort,
		cihaz:       hex.EncodeToString(rastgele[:]),
		onPeer:      ayar.OnPeer,
		onEsCihaz:   ayar.OnEsCihaz,
		kcPort:      ayar.KendiCihazPort,
		onKendi:     ayar.OnKendiCihaz,
		conn:        conn,
		durt:        make(chan struct{}, 1),
		gorulen:     make(map[string]time.Time),
	}
	go y.dinle(ctx)
	go y.yayinlaDongusu(ctx)
	go func() {
		<-ctx.Done()
		y.Close()
	}()
	return y, nil
}

// CihazID, bu çalışma oturumunun rastgele cihaz kimliğidir.
func (y *YerelKesif) CihazID() string { return y.cihaz }

// YayinAdresleriAyarla, Android gibi net.Interfaces() kısıtlı ortamlarda
// sistemden öğrenilen alt ağ yayın IP'lerini (ör. "192.168.1.255") kaydeder.
func (y *YerelKesif) YayinAdresleriAyarla(adresler []string) {
	if y == nil {
		return
	}
	temiz := make([]string, 0, len(adresler))
	for _, a := range adresler {
		a = strings.TrimSpace(a)
		if ip := net.ParseIP(a); ip != nil && ip.To4() != nil {
			temiz = append(temiz, ip.To4().String())
		}
	}
	y.mu.Lock()
	y.yayinlar = temiz
	y.mu.Unlock()
	y.Durt()
}

// Durt, bekleme süresini atlayıp hemen yerel ağa yeni bir ilan gönderir.
func (y *YerelKesif) Durt() {
	if y == nil {
		return
	}
	select {
	case y.durt <- struct{}{}:
	default:
	}
}

// Close, UDP dinleyicisini kapatır.
func (y *YerelKesif) Close() {
	if y == nil {
		return
	}
	y.kapat.Do(func() {
		_ = y.conn.Close()
	})
}

func (y *YerelKesif) paketOlustur() []byte {
	ilan := yerelIlan{
		V:     1,
		Peer:  y.host.ID().String(),
		Cihaz: y.cihaz,
		P2P:   hostTCPPort(y.host),
		Es:    y.esCihazPort,
		KC:    y.kcPort,
	}
	b, _ := json.Marshal(ilan)
	return b
}

func (y *YerelKesif) yayinlaDongusu(ctx context.Context) {
	y.yayinla()
	for _, bekle := range []time.Duration{2 * time.Second, 3 * time.Second} {
		select {
		case <-ctx.Done():
			return
		case <-time.After(bekle):
			y.yayinla()
		case <-y.durt:
			y.yayinla()
		}
	}
	tik := time.NewTicker(yerelIlanAraligi)
	defer tik.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tik.C:
			y.yayinla()
		case <-y.durt:
			y.yayinla()
		}
	}
}

func (y *YerelKesif) yayinla() {
	paket := y.paketOlustur()
	for _, hedef := range y.hedefAdresler() {
		_, _ = y.conn.WriteTo(paket, hedef)
	}
}

func (y *YerelKesif) hedefAdresler() []*net.UDPAddr {
	goruldu := map[string]bool{}
	var hedefler []*net.UDPAddr
	ekle := func(ip net.IP) {
		v4 := ip.To4()
		if v4 == nil {
			return
		}
		k := v4.String()
		if goruldu[k] {
			return
		}
		goruldu[k] = true
		hedefler = append(hedefler, &net.UDPAddr{IP: v4, Port: y.port})
	}

	ekle(net.IPv4bcast)
	y.mu.Lock()
	ek := append([]string(nil), y.yayinlar...)
	y.mu.Unlock()
	for _, s := range ek {
		if ip := net.ParseIP(s); ip != nil {
			ekle(ip)
		}
	}

	if runtime.GOOS != "android" {
		if ifaces, err := net.Interfaces(); err == nil {
			for _, iface := range ifaces {
				if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagBroadcast == 0 {
					continue
				}
				addrs, err := iface.Addrs()
				if err != nil {
					continue
				}
				for _, a := range addrs {
					ipNet, ok := a.(*net.IPNet)
					if !ok {
						continue
					}
					v4 := ipNet.IP.To4()
					if v4 == nil || len(ipNet.Mask) != net.IPv4len {
						continue
					}
					bcast := make(net.IP, net.IPv4len)
					for i := 0; i < net.IPv4len; i++ {
						bcast[i] = v4[i] | ^ipNet.Mask[i]
					}
					ekle(bcast)
				}
			}
		}
	}
	return hedefler
}

func (y *YerelKesif) dinle(ctx context.Context) {
	buf := make([]byte, yerelMaxPaket)
	for {
		n, src, err := y.conn.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			// Soket kapatıldıysa çık.
			if strings.Contains(err.Error(), "closed") {
				return
			}
			log.Printf("yerel keşif: okuma hatası: %v", err)
			return
		}
		udpAddr, ok := src.(*net.UDPAddr)
		if !ok || udpAddr.IP == nil {
			continue
		}
		v4 := udpAddr.IP.To4()
		if v4 == nil || v4.IsUnspecified() {
			continue
		}
		var ilan yerelIlan
		if json.Unmarshal(buf[:n], &ilan) != nil {
			continue
		}
		y.ilanIsle(v4, udpAddr, ilan)
	}
}

func (y *YerelKesif) ilanIsle(srcIP net.IP, srcAddr *net.UDPAddr, ilan yerelIlan) {
	if ilan.V != 1 || ilan.Cihaz == "" || ilan.Cihaz == y.cihaz {
		return
	}
	pid, err := peer.Decode(ilan.Peer)
	if err != nil {
		return
	}

	// Yeni gördüğümüz bir cihaza hemen doğrudan (unicast) yanıt ver ki
	// karşı taraf 10 saniye beklemeden bizi görsün.
	yeniMi := false
	simdi := time.Now()
	y.mu.Lock()
	if son, ok := y.gorulen[ilan.Cihaz]; !ok || simdi.Sub(son) > 30*time.Second {
		y.gorulen[ilan.Cihaz] = simdi
		yeniMi = true
	}
	if len(y.gorulen) > 128 {
		for k, t := range y.gorulen {
			if simdi.Sub(t) > 5*time.Minute {
				delete(y.gorulen, k)
			}
		}
	}
	y.mu.Unlock()
	if yeniMi {
		_, _ = y.conn.WriteTo(y.paketOlustur(), &net.UDPAddr{IP: srcIP, Port: srcAddr.Port})
	}

	if pid == y.host.ID() {
		// Kullanıcının aynı kimlikle çalışan kendi diğer cihazı!
		if ilan.Es > 0 && ilan.Es <= 65535 && y.onEsCihaz != nil {
			y.onEsCihaz(net.JoinHostPort(srcIP.String(), strconv.Itoa(ilan.Es)), ilan.Cihaz)
		}
		if ilan.KC > 0 && ilan.KC <= 65535 && y.onKendi != nil {
			y.onKendi(net.JoinHostPort(srcIP.String(), strconv.Itoa(ilan.KC)))
		}
		return
	}

	if ilan.P2P > 0 && ilan.P2P <= 65535 && y.onPeer != nil {
		addr, err := ma.NewMultiaddr(fmt.Sprintf("/ip4/%s/tcp/%d", srcIP.String(), ilan.P2P))
		if err == nil {
			y.onPeer(peer.AddrInfo{ID: pid, Addrs: []ma.Multiaddr{addr}})
		}
	}
}

func hostTCPPort(h host.Host) int {
	for _, a := range h.Addrs() {
		var ip4 bool
		var tcpPort int
		ma.ForEach(a, func(c ma.Component) bool {
			switch c.Protocol().Code {
			case ma.P_IP4:
				ip4 = true
			case ma.P_TCP:
				if p, err := strconv.Atoi(c.Value()); err == nil {
					tcpPort = p
				}
			}
			return true
		})
		if ip4 && tcpPort > 0 {
			return tcpPort
		}
	}
	return 0
}
