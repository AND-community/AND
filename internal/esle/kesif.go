package esle

// kesif.go — bağlama oturumunu aynı ağda bulmak. Yeni cihaz UDP yayınıyla
// "ara" sorar; oturumu açık olan cihaz kendi adı ve TCP portuyla tek
// noktaya yanıt verir. Oturum kapalıyken dinleyen yoktur. Sahte bir yanıt
// en fazla kullanıcıyı başka bir adrese yönlendirir; orada da iki ekrandaki
// kodlar tutmaz.

import (
	"context"
	"encoding/json"
	"net"
	"runtime"
	"strconv"
	"time"
)

type kesifMesaji struct {
	P    string `json:"p"`
	S    string `json:"s,omitempty"` // "ara"
	E    string `json:"e,omitempty"` // and-kimlik-v1: aranan kimliğin etiketi
	Ad   string `json:"ad,omitempty"`
	Port int    `json:"port,omitempty"`
}

// Bulunan, keşifte yanıt veren bir oturumdur.
type Bulunan struct {
	Ad    string `json:"ad"`
	Adres string `json:"adres"` // ip:port
}

func (s *Sunucu) kesifDinle() {
	buf := make([]byte, 512)
	for {
		n, kaynak, err := s.udp.ReadFrom(buf)
		if err != nil {
			return
		}
		var m kesifMesaji
		if json.Unmarshal(buf[:n], &m) != nil || m.P != Protokol || m.S != "ara" {
			continue
		}
		cevap, err := json.Marshal(kesifMesaji{P: Protokol, Ad: s.ayar.CihazAdi, Port: s.Port()})
		if err == nil {
			_, _ = s.udp.WriteTo(cevap, kaynak)
		}
	}
}

// varsayilanYayinlar, Ara'nın 255.255.255.255'e ve arayüzlerin alt ağ yayın
// adreslerine de sorup sormadığıdır (testlerde kapatılır).
var varsayilanYayinlar = true

// araDinle, Ara'nın yanıtları dinlediği adrestir (testlerde 127.0.0.1).
var araDinle = ":0"

func hedefler(ek []string) []net.IP {
	goruldu := map[string]bool{}
	var out []net.IP
	ekle := func(ip net.IP) {
		if v4 := ip.To4(); v4 != nil && !goruldu[v4.String()] {
			goruldu[v4.String()] = true
			out = append(out, v4)
		}
	}
	if varsayilanYayinlar {
		ekle(net.IPv4bcast)
	}
	for _, s := range ek {
		if ip := net.ParseIP(s); ip != nil {
			ekle(ip)
		}
	}
	if varsayilanYayinlar && runtime.GOOS != "android" {
		ifaces, _ := net.Interfaces()
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagBroadcast == 0 {
				continue
			}
			addrs, _ := iface.Addrs()
			for _, a := range addrs {
				n, ok := a.(*net.IPNet)
				if !ok || n.IP.To4() == nil || len(n.Mask) != net.IPv4len {
					continue
				}
				v4, yayin := n.IP.To4(), make(net.IP, net.IPv4len)
				for i := range net.IPv4len {
					yayin[i] = v4[i] | ^n.Mask[i]
				}
				ekle(yayin)
			}
		}
	}
	return out
}

// Ara, aynı ağdaki açık bağlama oturumlarını sure boyunca arar. ek, sistemin
// bildirdiği ek yayın adresleridir (Android'de Wi-Fi alt ağının yayını);
// port 0 ise KesifPortu.
func Ara(ctx context.Context, ek []string, port int, sure time.Duration) []Bulunan {
	if port == 0 {
		port = KesifPortu
	}
	return arastir(ctx, ek, port, sure, kesifMesaji{P: Protokol, S: "ara"})
}

// arastir, soruyu yayınlar ve sure boyunca aynı protokolden gelen
// yanıtları toplar (Ara ve KimlikAl ortak kullanır).
func arastir(ctx context.Context, ek []string, port int, sure time.Duration, soruMesaji kesifMesaji) []Bulunan {
	conn, err := net.ListenPacket("udp4", araDinle)
	if err != nil {
		return nil
	}
	defer conn.Close()
	dur := context.AfterFunc(ctx, func() { _ = conn.SetReadDeadline(time.Unix(1, 0)) })
	defer dur()

	soru, _ := json.Marshal(soruMesaji)
	// Hedefler bir kez hesaplanır: tekrar soran zamanlayıcı paket
	// değişkenlerini (varsayilanYayinlar) ayrı bir goroutine'den okumaz.
	ipler := hedefler(ek)
	sor := func() {
		for _, ip := range ipler {
			_, _ = conn.WriteTo(soru, &net.UDPAddr{IP: ip, Port: port})
		}
	}
	sor()
	// UDP kaybolabilir: yarı yolda bir kez daha sorulur.
	tekrar := time.AfterFunc(sure/2, sor)
	defer tekrar.Stop()

	_ = conn.SetReadDeadline(time.Now().Add(sure))
	var out []Bulunan
	goruldu := map[string]bool{}
	buf := make([]byte, 512)
	for {
		n, kaynak, err := conn.ReadFrom(buf)
		if err != nil {
			return out
		}
		u, ok := kaynak.(*net.UDPAddr)
		var m kesifMesaji
		if !ok || json.Unmarshal(buf[:n], &m) != nil || m.P != soruMesaji.P || m.S != "" || m.Port <= 0 || m.Port > 65535 {
			continue
		}
		adres := net.JoinHostPort(u.IP.String(), strconv.Itoa(m.Port))
		if goruldu[adres] {
			continue
		}
		goruldu[adres] = true
		out = append(out, Bulunan{Ad: temizAd(m.Ad), Adres: adres})
	}
}
