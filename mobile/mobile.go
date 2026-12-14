// Package mobile, AND'ın Android ve iOS uygulamaları için gomobile bind
// uyumlu Go köprüsüdür.
//
// Kullanım (Android Kotlin / iOS Swift):
//  1. dugum := mobile.Baslat(veriDizini, bildirimDinleyici, durumDinleyici)
//  2. WebView / WKWebView içinde dugum.AcilisAdresi() adresini aç.
//  3. Kullanıcı arayüzden kimliğini açtığında P2P ağı, genel sohbet ve
//     bildirim merkezi aynı süreçte başlar; kurulu eklenti yoksa yalnızca
//     AND çekirdek özellikleri görünür.
//  4. Yeni bildirimler BildirimDinleyici.BildirimGoster üzerinden doğrudan
//     telefonun yerel bildirim sistemine (Android NotificationManager / iOS
//     UNUserNotificationCenter) iletilir.
//  5. Kapanışta dugum.Kapat() çağrılır.
//
// Bu paketin dışa aktarılan tüm imzaları yalnızca temel tipleri ve basit
// arayüzleri kullanır; bu yüzden "gomobile bind" ile doğrudan Android (.aar)
// ve iOS (.xcframework) kütüphanesine derlenebilir.
package mobile

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	libp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/dmmgr"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/eklentip2p"
	"github.com/lucian95511/and/internal/filemgr"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/guvenli"
	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/kendicihaz"
	"github.com/lucian95511/and/internal/masaustu"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/internal/peersync"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/profile"
	"github.com/lucian95511/and/internal/site"
	"github.com/lucian95511/and/internal/tui"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/vitrin"
	"github.com/lucian95511/and/internal/webgiris"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/protokol"
)

// BildirimDinleyici, Android (NotificationManager) veya iOS
// (UNUserNotificationCenter) tarafının gerçek telefon bildirimi göstermek için
// uyguladığı geri çağrı arayüzüdür.
type BildirimDinleyici interface {
	BildirimGoster(id, kaynak, kaynakEtiket, baslik, metin, tur, hedef string, sayac int)
}

// DurumDinleyici, Android Foreground Service bildirimi gibi yerlerde ağ ve
// okunmamış bildirim durumunu canlı göstermek için kullanılır.
type DurumDinleyici interface {
	DurumDegisti(asama string, esSayisi int, okunmamisBildirim int)
}

// Dugum, telefonda çalışan tek bir AND örneğini yönetir.
type Dugum struct {
	dir    string
	ctx    context.Context
	iptal  context.CancelFunc
	ui     *masaustu.Uygulama
	bitti  chan struct{}
	kapatO sync.Once

	bildirimDinleyici BildirimDinleyici
	durumDinleyici    DurumDinleyici

	asama atomic.Value // string: "giris" | "uygulama" | "hata" | "kapandi"
	esler atomic.Int64
	okunm atomic.Int64

	kesifMu    sync.Mutex
	kesif      *network.Discovery
	yerel      *network.YerelKesif
	yerelYayin []string
	dnsMu      sync.RWMutex
	dnsListe   []string

	// webGiris, AND ile Giriş servisidir (kurulamazsa nil; AND onsuz açılır).
	webGiris *webgiris.Servis
}

// webGirisPortlari, AND ile Giriş köprüsünün denediği portlardır; boşsa
// varsayılan portlar (testler kendi portlarını verir).
var webGirisPortlari []int

// Baslat, AND'ın yerel arayüz sunucusunu başlatır ve kullanıcı kimliğini
// açtığında tam P2P düğümünü arka planda ayağa kaldırır.
func Baslat(veriDizini string, bildirimDinleyici BildirimDinleyici, durumDinleyici DurumDinleyici) (*Dugum, error) {
	if veriDizini == "" {
		return nil, errors.New("mobile: veri dizini boş olamaz")
	}
	if err := os.MkdirAll(veriDizini, 0o700); err != nil {
		return nil, fmt.Errorf("mobile: veri dizini oluşturulamadı: %w", err)
	}
	if runtime.GOOS == "android" {
		androidKlasorleriniKur(veriDizini)
	}
	dosya.ArtiklariTemizle(veriDizini)
	dil.Baslat(veriDizini)

	kimlikDosyasi := filepath.Join(veriDizini, "identity.dat")
	u, err := masaustu.BaslatGomulu(veriDizini, kimlikDosyasi)
	if err != nil {
		return nil, fmt.Errorf("mobile: arayüz sunucusu başlatılamadı: %w", err)
	}

	ctx, iptal := context.WithCancel(context.Background())
	d := &Dugum{
		dir:               veriDizini,
		ctx:               ctx,
		iptal:             iptal,
		ui:                u,
		bitti:             make(chan struct{}),
		bildirimDinleyici: bildirimDinleyici,
		durumDinleyici:    durumDinleyici,
	}
	d.asama.Store("giris")
	d.durumBildir()
	if runtime.GOOS == "android" {
		d.androidDNSKur()
	}
	d.webGiris = webGirisKur(ctx, veriDizini)

	go d.calistir()
	return d, nil
}

// androidKlasorleriniKur, Go'nun ev ve geçici klasörlerini uygulamanın kendi
// alanına çeker. Android uygulamaya HOME vermez (Go ev klasörünü /sdcard
// sayar) ve TMPDIR yokken os.TempDir /data/local/tmp'dir (uygulama oraya
// yazamaz). Eklenti API'si yalnızca ev klasöründeki ve AND veri dizini
// dışındaki dosyaların gönderilmesine izin verir (bkz. pluginapi
// forbiddenSendPath): ev uygulamanın files klasörü (veri dizininin üstü,
// AndService: files/and_veri), geçici klasör onun and_gecici'si olunca
// süreç-içi eklentilerin geçici dosyaları (ör. DeltaX'in paketleri) yazılır
// ve gönderilebilir; veri dizini (kimlik dahil) yine gönderilemez.
func androidKlasorleriniKur(veriDizini string) {
	veri := filepath.Clean(veriDizini)
	ev := filepath.Dir(veri)
	if !filepath.IsAbs(veri) || ev == veri || ev == string(filepath.Separator) {
		return
	}
	_ = os.Setenv("HOME", ev)
	gecici := filepath.Join(ev, "and_gecici")
	if err := os.MkdirAll(gecici, 0o700); err == nil {
		_ = os.Setenv("TMPDIR", gecici)
	}
}

// DnsAyarla, Android ConnectivityManager'dan alınan aktif DNS sunucularını
// (virgülle ayrılmış IP listesi, ör. "1.1.1.1,8.8.8.8") kaydeder. Android'de
// /etc/resolv.conf bulunmadığı için /dnsaddr/ bootstrap çözümlemesi bunu kullanır.
func (d *Dugum) DnsAyarla(sunucular string) {
	if d == nil {
		return
	}
	var temiz []string
	for _, parca := range strings.Split(sunucular, ",") {
		p := strings.TrimSpace(parca)
		if p == "" {
			continue
		}
		if _, _, err := net.SplitHostPort(p); err != nil {
			p = net.JoinHostPort(p, "53")
		}
		temiz = append(temiz, p)
	}
	d.dnsMu.Lock()
	d.dnsListe = temiz
	d.dnsMu.Unlock()
}

// YerelYayinAyarla, Android ConnectivityManager'dan hesaplanan yerel Wi-Fi
// alt ağ yayın adreslerini (virgülle ayrılmış IPv4, ör. "192.168.1.255")
// UDP yerel keşfine bildirir.
func (d *Dugum) YerelYayinAyarla(adresler string) {
	if d == nil {
		return
	}
	var temiz []string
	for _, parca := range strings.Split(adresler, ",") {
		p := strings.TrimSpace(parca)
		if p != "" {
			temiz = append(temiz, p)
		}
	}
	d.kesifMu.Lock()
	d.yerelYayin = temiz
	y := d.yerel
	d.kesifMu.Unlock()
	if y != nil {
		y.YayinAdresleriAyarla(temiz)
	}
	// "Bilgisayardan bağla" araması da (giriş ekranında, düğüm kurulmadan
	// önce) aynı adreslere sorar.
	d.ui.YayinAdresleriAyarla(temiz)
}

// AgDegisti, telefonun ağı değiştiğinde (Wi-Fi ↔ hücresel veri) keşif ve
// bootstrap döngülerini beklemeden uyandırır.
func (d *Dugum) AgDegisti() {
	if d == nil {
		return
	}
	d.kesifMu.Lock()
	k := d.kesif
	y := d.yerel
	d.kesifMu.Unlock()
	if k != nil {
		k.AgDegisti()
	}
	if y != nil {
		y.Durt()
	}
}

func (d *Dugum) androidDNSKur() {
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, ag, _ string) (net.Conn, error) {
			d.dnsMu.RLock()
			liste := append([]string(nil), d.dnsListe...)
			d.dnsMu.RUnlock()
			if len(liste) == 0 {
				liste = []string{"1.1.1.1:53", "8.8.8.8:53"}
			}
			dialer := &net.Dialer{Timeout: 4 * time.Second}
			var sonHata error
			for _, sunucu := range liste {
				c, err := dialer.DialContext(ctx, ag, sunucu)
				if err == nil {
					return c, nil
				}
				sonHata = err
			}
			return nil, sonHata
		},
	}
}

// AcilisAdresi, WebView veya WKWebView içinde açılacak tek kullanımlık oturum
// adresidir (http://127.0.0.1:<port>/ac?kod=...).
func (d *Dugum) AcilisAdresi() string {
	if d == nil || d.ui == nil {
		return ""
	}
	return d.ui.AcilisAdresi()
}

// Adres, yerel arayüz sunucusunun 127.0.0.1:<port> adresidir.
func (d *Dugum) Adres() string {
	if d == nil || d.ui == nil {
		return ""
	}
	return d.ui.Adres()
}

// DurumJSON, düğümün anlık özetini JSON olarak döndürür.
func (d *Dugum) DurumJSON() string {
	asama, _ := d.asama.Load().(string)
	b, _ := json.Marshal(map[string]any{
		"asama":             asama,
		"esler":             d.esler.Load(),
		"okunmamisBildirim": d.okunm.Load(),
	})
	return string(b)
}

// Kapat, düğümü, arka plan ağ işlerini, veritabanını ve arayüz sunucusunu
// güvenli biçimde kapatır.
func (d *Dugum) Kapat() {
	if d == nil {
		return
	}
	d.kapatO.Do(func() {
		d.iptal()
		if d.ui != nil {
			d.ui.Kapat()
		}
		select {
		case <-d.bitti:
		case <-time.After(4 * time.Second):
		}
		d.asama.Store("kapandi")
		d.durumBildir()
	})
}

func (d *Dugum) durumBildir() {
	if d.durumDinleyici == nil {
		return
	}
	asama, _ := d.asama.Load().(string)
	d.durumDinleyici.DurumDegisti(asama, int(d.esler.Load()), int(d.okunm.Load()))
}

func (d *Dugum) calistir() {
	defer close(d.bitti)
	defer func() {
		if r := recover(); r != nil {
			hata := fmt.Sprintf("panik: %v", r)
			log.Printf("mobile: çekirdek paniği: %s", hata)
			d.asama.Store("hata")
			d.durumBildir()
			if d.ui != nil {
				d.ui.BaslangicHatasi(hata)
			}
		}
	}()

	id, err := d.ui.Giris()
	if err != nil {
		return
	}
	if d.ctx.Err() != nil {
		return
	}
	if d.webGiris != nil {
		d.webGiris.KimlikAyarla(id)
	}

	if err := d.cekirdegiCalistir(id); err != nil && d.ctx.Err() == nil {
		log.Printf("mobile: çekirdek hatası: %v", err)
		d.asama.Store("hata")
		d.durumBildir()
		if d.ui != nil {
			d.ui.BaslangicHatasi(err.Error())
		}
		return
	}
	// Temiz çıkış (ör. arayüzdeki /api/kapat): servisin de kapanabilmesi için bildir.
	d.asama.Store("kapandi")
	d.durumBildir()
}

func (d *Dugum) adimBildir(adim string) {
	if d.ui != nil {
		d.ui.BaslangicAdimi(adim)
	}
}

func (d *Dugum) cekirdegiCalistir(id *stdcrypto.Identity) error {
	var arka guvenli.Grup
	arka.Olumcul(func(ad string, r any) {
		log.Printf("mobile: arka plan görevi panikledi (%s): %v", ad, r)
	})
	d.adimBildir("1/5 · Moderasyon")
	myPubHex := hex.EncodeToString(id.PublicKey())
	isFounder, err := moderation.LoadFounderKey(d.dir, myPubHex)
	if err != nil {
		return err
	}
	founderPeerID := kurucuPeerID(moderation.FounderPubKeyHex)
	mod, err := moderation.New(d.dir, founderPeerID)
	if err != nil {
		return err
	}
	mod.SetSelfKey(myPubHex)

	d.adimBildir("2/5 · P2P ağı")
	node, err := network.Yeni(id, network.Secenekler{Gater: mod, VeriDizini: d.dir, Surum: updater.Version})
	if err != nil {
		// Bazı mobil operatör/Wi-Fi ağlarında IPv6 soketi açılamayabilir;
		// yalnızca IPv4 dinleme adresleriyle yeniden dene.
		node, err = network.Yeni(id, network.Secenekler{
			Gater:            mod,
			VeriDizini:       d.dir,
			Surum:            updater.Version,
			DinlemeAdresleri: []string{"/ip4/0.0.0.0/tcp/0", "/ip4/0.0.0.0/udp/0/quic-v1"},
		})
	}
	if err != nil {
		return err
	}
	defer node.Close()

	d.adimBildir("3/5 · Kanallar")
	ps, err := network.NewPubSub(d.ctx, node.Host)
	if err != nil {
		return err
	}
	forumTopic, err := network.JoinTopic(ps, node.Host, network.ForumTopic)
	if err != nil {
		return err
	}
	defer forumTopic.Close()

	modTopic, err := network.JoinTopic(ps, node.Host, moderation.ModerationTopic)
	if err == nil {
		mod.Start(d.ctx, modTopic)
		defer modTopic.Close()
	}

	d.adimBildir("4/5 · Veritabanı")
	forumStore, err := forum.New(id, forumTopic, filepath.Join(d.dir, "forum.db"))
	if err != nil {
		return err
	}
	// Tüm erken hata dönüşlerinde önce arka plan görevlerini durdur, sonra
	// SQLite veritabanını kapat — açık goroutine'lerin altından DB kapanmasın.
	defer func() {
		d.iptal()
		_ = arka.Bekle(2 * time.Second)
		_ = forumStore.Close()
	}()
	forumStore.SetModerator(mod)
	arka.Git("forum", func() { forumStore.Run(d.ctx) })
	forumStore.RegisterSync(node.Host)

	esCihaz, esErr := forumStore.EsCihazSenkronBaslat(d.ctx)
	if esErr != nil {
		log.Printf("mobile: eş cihaz senkronu başlatılamadı: %v", esErr)
	} else {
		defer esCihaz.Close()
	}
	// Kendi cihazlar kanalı (and-cihaz-v1; bkz. internal/kendicihaz).
	var kcPort int
	var kcGor func(string)
	kendiCihaz, kcErr := kendicihaz.VeriKlasorundeBaslat(id.PrivateKey(), d.dir, hesap.CihazAdi())
	if kcErr != nil {
		log.Printf("mobile: kendi cihazlar kanalı başlatılamadı: %v", kcErr)
	} else {
		defer kendiCihaz.Kapat()
		kcPort, kcGor = kendiCihaz.Port(), kendiCihaz.Goruldu
	}
	yerelKesif, yerelErr := network.YerelKesifBaslat(d.ctx, network.YerelKesifAyar{
		Host:           node.Host,
		EsCihazPort:    esCihaz.Port(),
		KendiCihazPort: kcPort,
		OnKendiCihaz:   kcGor,
		OnPeer: func(pi peer.AddrInfo) {
			d.kesifMu.Lock()
			k := d.kesif
			d.kesifMu.Unlock()
			if k != nil {
				k.YerelEsBulundu(d.ctx, pi)
				return
			}
			go func() {
				cctx, iptal := context.WithTimeout(d.ctx, 10*time.Second)
				defer iptal()
				_ = node.Host.Connect(cctx, pi)
			}()
		},
		OnEsCihaz: func(adres, cihazID string) {
			esCihaz.EsCihazGor(d.ctx, adres, cihazID)
		},
	})
	if yerelErr != nil {
		log.Printf("mobile: yerel UDP keşfi başlatılamadı: %v", yerelErr)
	} else {
		d.kesifMu.Lock()
		d.yerel = yerelKesif
		yayinlar := append([]string(nil), d.yerelYayin...)
		d.kesifMu.Unlock()
		if len(yayinlar) > 0 {
			yerelKesif.YayinAdresleriAyarla(yayinlar)
		}
		defer func() {
			d.kesifMu.Lock()
			d.yerel = nil
			d.kesifMu.Unlock()
			yerelKesif.Close()
		}()
	}
	forumStore.YerelDegisimDinle(func() {
		esCihaz.DegisiklikleriEsle(d.ctx)
		yerelKesif.Durt()
	})

	profileTopic, err := network.JoinTopic(ps, node.Host, profile.ProfileTopic)
	if err != nil {
		profileTopic = nil
	} else {
		defer profileTopic.Close()
	}
	profileStore, err := profile.New(id, profileTopic, forumStore.DB(), mod)
	if err != nil {
		return err
	}
	arka.Git("profil", func() { profileStore.Run(d.ctx) })

	vitrinTopic, err := network.JoinTopic(ps, node.Host, protokol.VitrinKonusu)
	if err != nil {
		vitrinTopic = nil
	} else {
		defer vitrinTopic.Close()
	}
	vitrinMagaza, err := vitrin.Yeni(id, vitrinTopic, node.Host, forumStore.DB(), mod)
	if err != nil {
		return err
	}
	arka.Git("vitrin", func() { vitrinMagaza.Calistir(d.ctx) })
	arka.Git("profil yayını", func() {
		select {
		case <-d.ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
		if existing := profileStore.Get(myPubHex); existing != nil {
			_ = profileStore.PublishOwn(d.ctx, profile.OwnUpdate{
				Bio: existing.Bio, Status: existing.Status, Tags: existing.Tags,
				Link: existing.Link, GitHubUser: existing.GitHubUser,
			})
		}
	})

	siteTopic, err := network.JoinTopic(ps, node.Host, site.SiteTopic)
	if err != nil {
		siteTopic = nil
	} else {
		defer siteTopic.Close()
	}
	siteStore, err := site.New(id, siteTopic, forumStore.DB())
	if err != nil {
		return err
	}
	arka.Git("site", func() { siteStore.Run(d.ctx) })
	siteStore.RegisterSync(node.Host)

	senkron := peersync.New(peersync.Config{
		Sync: func(ctx context.Context, pid peer.ID) error {
			ferr := forumStore.SyncWithPeer(ctx, node.Host, pid)
			serr := siteStore.SyncWithPeer(ctx, node.Host, pid)
			_ = vitrinMagaza.EsleSenkronla(ctx, pid)
			if ferr != nil && serr != nil {
				return errors.Join(ferr, serr)
			}
			return nil
		},
		Connected: func() []peer.ID {
			esler := node.Esler.Esler()
			out := make([]peer.ID, 0, len(esler))
			for _, e := range esler {
				out = append(out, e.ID)
			}
			return out
		},
		Supports: func(pid peer.ID) peersync.Support {
			return peersync.ProtocolSupport(node.Host.Peerstore(), pid, tui.ANDSyncProtocols()...)
		},
		Interval: 2 * time.Minute,
	})
	// Eş keşfi (DHT + bilinen eşler) arayüzün açılmasını engellemeden arka
	// planda başlar; geçici hata olursa üstel beklemeyle yeniden denenir.
	arka.Git("keşif", func() {
		bekle := 5 * time.Second
		for d.ctx.Err() == nil {
			discovery, err := network.StartDiscovery(d.ctx, node, nil)
			if err != nil {
				log.Printf("mobile: eş keşfi başlatılamadı (yeniden denenecek): %v", err)
				select {
				case <-d.ctx.Done():
					return
				case <-time.After(bekle):
					bekle = min(bekle*2, time.Minute)
				}
				continue
			}
			d.kesifMu.Lock()
			d.kesif = discovery
			d.kesifMu.Unlock()
			defer func() {
				d.kesifMu.Lock()
				d.kesif = nil
				d.kesifMu.Unlock()
				discovery.Close()
			}()
			senkron.Run(d.ctx, discovery.PeerConnectedCh())
			return
		}
	})

	d.adimBildir("5/5 · Servisler")

	dmBroker := dmmgr.New(node)
	dmBroker.SetModerator(mod)
	if anahtar, err := dmmgr.GecmisAnahtari(id.PrivateKey()); err == nil {
		_ = dmBroker.KaliciAc(filepath.Join(d.dir, "dm_gecmis.bin"), anahtar)
	}
	arka.Git("giden kutusu", func() { dmBroker.GidenKutusunuIsle(d.ctx) })

	dosyalarDir := filepath.Join(d.dir, "dosyalar")
	_ = os.MkdirAll(dosyalarDir, 0o700)
	fileBroker := filemgr.New(node, dosyalarDir)
	fileBroker.SetModerator(mod)

	bildirimMerkezi := bildirim.Yeni(d.dir)
	if d.bildirimDinleyici != nil {
		bildirimMerkezi.SistemGondericiAyarla(d.ctx, func(_ context.Context, b bildirim.Bildirim) error {
			if d.ui != nil && !d.ui.BildirimKaynagiGecerli(b.Kaynak) {
				return nil
			}
			d.bildirimDinleyici.BildirimGoster(b.ID, b.Kaynak, b.KaynakEtiket, b.Baslik, b.Metin, b.Tur, b.Hedef, b.Sayac)
			return nil
		})
	}
	arka.Git("mobil bildirimler", func() { d.dmBildirimleriniDinle(bildirimMerkezi, dmBroker) })

	eklentiler, katalog, fabrikalar := mobilGomuluEklentiler(d.dir)
	modAdaptor := &mobilMod{
		mod: mod, modTopic: modTopic, forum: forumStore,
		identity: id, dir: d.dir, isFounder: isFounder, myPubHex: myPubHex,
	}
	apiSrv := pluginapi.NewServer(
		&mobilKimlik{id: id, node: node, isFounder: isFounder, dir: d.dir, mod: mod},
		&mobilForum{store: forumStore, profile: profileStore, mod: mod, dir: d.dir, isFounder: isFounder, myPubHex: myPubHex},
		&mobilSite{store: siteStore, id: id},
		dmBroker,
		fileBroker,
		nil,
		modAdaptor,
		d.dir,
		nil,
	)
	apiSrv.HariciKapat()
	apiSrv.ImzalayiciAyarla(func(veri []byte) []byte { return ed25519.Sign(id.PrivateKey(), veri) })
	eklentiP2P := eklentip2p.Yeni(d.ctx, node.Host, ps, id)
	defer eklentiP2P.Close()
	apiSrv.EklentiP2PAyarla(eklentiP2P)
	if kendiCihaz != nil {
		apiSrv.KendiCihazAyarla(kendiCihaz)
	}
	kurulumlar := pluginmgr.Kurulumlar(d.dir)
	for _, p := range eklentiler {
		yayinci := "resmi"
		if p.Harici {
			yayinci = ""
			if k, ok := kurulumlar[p.Name()]; ok && k.YayinciAnahtari != "" {
				yayinci = pluginmgr.AnahtarParmakIzi(k.YayinciAnahtari)
			}
		}
		apiSrv.EklentiKapsamiAyarla(p.Name(), yayinci, p.Manifest.Domains)
	}
	apiSrv.BildirimMerkeziAyarla(&mobilBildirim{
		merkez:     bildirimMerkezi,
		eklentiler: katalog,
		izinli: func(kaynak string) bool {
			return d.ui == nil || d.ui.BildirimKaynagiGecerli(kaynak)
		},
	})
	apiAddr, _, err := apiSrv.Start(d.ctx)
	if err != nil {
		return err
	}

	d.asama.Store("uygulama")
	arka.Git("durum izleyici", func() { d.durumuIzle(node) })

	mobilGuncelleme := d.mobilGuncellemeKur()
	arka.Git("güncelleme", func() { d.mobilGuncellemeDongusu(mobilGuncelleme) })

	return d.ui.Calistir(d.ctx, masaustu.Cekirdek{
		Kimlik:            id,
		Dugum:             node,
		Forum:             forumStore,
		Profil:            profileStore,
		Vitrin:            vitrinMagaza,
		Bildirim:          bildirimMerkezi,
		Eklentiler:        eklentiler,
		ResmiGomulu:       katalog,
		APIAdresi:         apiAddr,
		EklentiAnahtari:   apiSrv.EklentiAnahtari,
		EklentiKapsami:    apiSrv.EklentiKapsamiAyarla,
		EklentiKapsamiSil: apiSrv.EklentiKapsamiSil,
		Senkron:           senkron.Status,
		OkunmamisDM:       dmBroker.OkunmamisSayisi,
		Kurucu:            isFounder,
		Moderasyon:        masaustu.YeniModerasyon(d.dir, mod, modTopic, id, isFounder, forumStore),
		GomuluEklentiler:  fabrikalar,
		WebGiris:          d.webGiris,
		GuncellemeDenetim: mobilGuncelleme,
	})
}

func (d *Dugum) mobilGuncellemeKur() *masaustu.GuncellemeYoneticisi {
	guncellemeDizini := filepath.Join(d.dir, "guncelleme")
	d.eskiAPKTemizle(guncellemeDizini)
	derleme := updater.DerlemeKodu()
	destekli := updater.UpdateSigningKeyHex != "" || (derleme != "" && !strings.HasSuffix(derleme, "+"))
	return masaustu.YeniGuncellemeYoneticisi(masaustu.GuncellemeAyari{
		Ctx:      d.ctx,
		Dir:      d.dir,
		Destekli: destekli,
		Mobil:    true,
		DenetleFn: func(ctx context.Context) (string, any, error) {
			g, err := updater.MobilKontrol(ctx)
			if err != nil || g == nil {
				return "", nil, err
			}
			return g.Surum, g, nil
		},
		UygulaFn: func(ctx context.Context, hedef any) (string, string, error) {
			g, _ := hedef.(*updater.MobilGuncelleme)
			if g == nil {
				return "", "", nil
			}
			apkYolu := filepath.Join(guncellemeDizini, updater.AndroidAPKAsset)
			if err := updater.MobilIndir(ctx, g, apkYolu); err != nil {
				return "", "", err
			}
			_ = os.WriteFile(filepath.Join(guncellemeDizini, "surum.txt"), []byte(g.Surum+"|"+g.Derleme), 0o600)
			return dil.F("AND %s yüklenmeye hazır", g.Surum), apkYolu, nil
		},
		BilgiFn: func(ctx context.Context) (string, error) {
			info, err := updater.BilgiSor(ctx)
			if err != nil || info == nil {
				return "", err
			}
			return info.TagName, nil
		},
	})
}

func (d *Dugum) eskiAPKTemizle(dizini string) {
	apk := filepath.Join(dizini, updater.AndroidAPKAsset)
	_ = os.Remove(apk + ".part")
	if b, err := os.ReadFile(filepath.Join(dizini, "surum.txt")); err == nil {
		parcalar := strings.SplitN(strings.TrimSpace(string(b)), "|", 2)
		mevcut := updater.Version
		kod := updater.DerlemeKodu()
		if len(parcalar) == 2 && (parcalar[0] == mevcut || (kod != "" && strings.EqualFold(parcalar[1], kod))) {
			_ = os.RemoveAll(dizini)
		}
	}
}

func (d *Dugum) mobilGuncellemeDongusu(y *masaustu.GuncellemeYoneticisi) {
	if y == nil {
		return
	}
	bekle := 30 * time.Second
	for {
		t := time.NewTimer(bekle)
		select {
		case <-d.ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		durum, err := y.ArkaPlanDenetle()
		if durum {
			return
		}
		if err != nil {
			log.Printf("mobile: güncelleme denetimi: %v", err)
			bekle = 15 * time.Minute
		} else {
			bekle = 6 * time.Hour
		}
	}
}

// webGirisKur, AND ile Giriş servisini kurar ve yerel köprüyü kimlik
// açılmadan başlatır (kilitliyken tarayıcı "kilitli" yanıtı alır). Köprü
// portları doluysa yalnızca tarayıcıdan doğrudan giriş çalışmaz; and:// ve
// Kodla giriş çalışır. Servis kurulamazsa nil döner; AND onsuz açılır.
func webGirisKur(ctx context.Context, dir string) *webgiris.Servis {
	s, err := webgiris.Yeni(dir, updater.Version, webGirisPortlari...)
	if err != nil {
		log.Printf("mobile: AND ile Giriş kurulamadı: %v", err)
		return nil
	}
	if err := s.Baslat(ctx); err != nil {
		log.Printf("mobile: AND ile Giriş köprüsü açılamadı: %v", err)
	}
	return s
}

// GirisBaglantisi, Android'in açtığı and://giris bağlantısını AND ile
// Giriş'e verir. Kimlik açılmadan gelirse sıraya girer, açılınca işlenir.
func (d *Dugum) GirisBaglantisi(baglanti string) {
	if d == nil || d.webGiris == nil || d.ctx == nil || baglanti == "" {
		return
	}
	go func() { _ = d.webGiris.BaglantiAc(d.ctx, baglanti) }()
}

// EklentiPaketiAc, telefondan açılan yerel .and paketini doğrulayıp
// kullanıcıya kurulum onayı sunar.
func (d *Dugum) EklentiPaketiAc(yol string) error {
	if d == nil || d.ui == nil || strings.TrimSpace(yol) == "" {
		return errors.New("mobile: eklenti paketi açılamıyor")
	}
	return d.ui.EklentiPaketiAc(yol)
}

func (d *Dugum) durumuIzle(node *network.Node) {
	tik := time.NewTicker(4 * time.Second)
	defer tik.Stop()
	var (
		sonAsama string
		sonEs    int64 = -1
		sonOkunm int64 = -1
	)
	guncelle := func() {
		asama, _ := d.asama.Load().(string)
		var es, okunm int64
		if node != nil {
			es = int64(node.Durum().BagliEs)
		}
		if d.ui != nil {
			okunm = int64(d.ui.GecerliOkunmamisSayisi())
		}
		d.esler.Store(es)
		d.okunm.Store(okunm)
		if asama == sonAsama && es == sonEs && okunm == sonOkunm {
			return
		}
		sonAsama, sonEs, sonOkunm = asama, es, okunm
		d.durumBildir()
	}
	guncelle()
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-tik.C:
			guncelle()
		}
	}
}

func (d *Dugum) dmBildirimleriniDinle(merkez *bildirim.Merkez, dm *dmmgr.Broker) {
	dmCh := dm.Subscribe()
	defer dm.Unsubscribe(dmCh)
	for {
		select {
		case <-d.ctx.Done():
			return
		case m, ok := <-dmCh:
			if !ok {
				return
			}
			if protokol.MakineIletisiMi(m.Text) {
				continue
			}
			if d.ui != nil && !d.ui.BildirimKaynagiGecerli("ozel_chat") {
				continue
			}
			kimden := m.From
			if kimden == "" {
				kimden = m.VerifiedPeerID
			}
			_, _, _ = merkez.Ekle(bildirim.Girdi{
				Kaynak:       "ozel_chat",
				KaynakEtiket: dil.T("Özel Chat"),
				Baslik:       kimden,
				Metin:        m.Text,
				Tur:          bildirim.TurBilgi,
				Hedef:        "peer:" + m.VerifiedPeerID,
				Grup:         "dm:" + m.VerifiedPeerID,
			})
		}
	}
}

func kurucuPeerID(pubHex string) peer.ID {
	raw, err := hex.DecodeString(pubHex)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return ""
	}
	pub, err := libp2pcrypto.UnmarshalEd25519PublicKey(raw)
	if err != nil {
		return ""
	}
	pid, err := peer.IDFromPublicKey(pub)
	if err != nil {
		return ""
	}
	return pid
}
