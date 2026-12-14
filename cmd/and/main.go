package main

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	"github.com/lucian95511/and/internal/chatlog"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/dmmgr"
	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/eklentip2p"
	"github.com/lucian95511/and/internal/filemgr"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/guvenli"
	"github.com/lucian95511/and/internal/hesap"
	pkgmasaustu "github.com/lucian95511/and/internal/masaustu"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/internal/peersync"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/profile"
	"github.com/lucian95511/and/internal/site"
	"github.com/lucian95511/and/internal/storage"
	"github.com/lucian95511/and/internal/tui"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/vitrin"
	"github.com/lucian95511/and/internal/webgiris"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/protokol"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
)

func main() {
	updater.KullaniciKatmaninaGec()
	if err := run(); err != nil {
		if konsolGizlendi {
			// Çift tıklamayla açılan masaüstü kipinde konsol yoktur.
			hataKutusu("AND: " + err.Error())
		} else {
			fmt.Fprintln(os.Stderr, "and:", err)
		}
		os.Exit(1)
	}
}

// konsolGizlendi, AND'ın çift tıklamayla açılıp konsol penceresini
// gizlediğidir (bkz. konsoluGizle).
var konsolGizlendi bool

// kutuphaneGunlugu, kütüphane günlüklerinin (ve guvenli'nin panik
// kayıtlarının) yazılacağı dosyayı ekleme kipinde açar. Dosya 5 MB'ı aşınca
// and.log.1'e döner — yalnızca açılışta değil, çalışırken de: uzun bir
// oturumda gürültülü bir kütüphane diski dolduramaz. Açılamazsa satırlar
// atılır; hiçbir durumda terminale gitmezler. Dosya süreç boyunca açık kalır.
func kutuphaneGunlugu(yol string) io.Writer {
	g, err := dosya.GunlukAc(yol, 5<<20)
	if err != nil {
		return io.Discard
	}
	return g
}

// veriDiziniYolu, AND'ın veri dizininin yoludur; dizini oluşturmaz.
func veriDiziniYolu() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find config dir: %w", err)
	}
	return filepath.Join(base, "and"), nil
}

func appDir() (string, error) {
	dir, err := veriDiziniYolu()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create app dir: %w", err)
	}

	// Taşınabilir kurulum (ör. USB'den çalıştırma) için exe yanında/CWD'de
	// duran bir identity.dat'i AND'ın gerçek yapılandırma dizinine kopyalar.
	// Yalnızca AND_PORTABLE=1 açıkça ayarlandığında çalışır: varsayılan
	// olarak AÇIK olması, kullanıcının çalıştırdığı klasöre "identity.dat"
	// adlı bir dosya bırakan biri tarafından gerçek kimliğin sessizce ele
	// geçirilebilmesi (kimlik taklidi) anlamına gelirdi.
	if os.Getenv("AND_PORTABLE") == "1" {
		appDataID := filepath.Join(dir, "identity.dat")
		if _, err := os.Stat(appDataID); os.IsNotExist(err) {
			candidates := []string{}
			if exe, err2 := os.Executable(); err2 == nil {
				candidates = append(candidates, filepath.Join(filepath.Dir(exe), "identity.dat"))
			}
			if cwd, err2 := os.Getwd(); err2 == nil {
				candidates = append(candidates, filepath.Join(cwd, "identity.dat"))
			}
			for _, c := range candidates {
				if data, err2 := os.ReadFile(c); err2 == nil {
					_ = dosya.AtomikYaz(appDataID, data, 0o600)
					break
				}
			}
		}
	}

	return dir, nil
}

func deriveFounderPeerID(pubHex string) peer.ID {
	pid, err := moderation.AuthorKeyToPeerID(pubHex)
	if err != nil {
		return peer.ID("")
	}
	return pid
}

func loadExtraBootstrap(dataDir string) []peer.AddrInfo {
	path := filepath.Join(dataDir, "bootstrap.txt")
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bootstrap: open:", err)
		return nil
	}
	defer f.Close()

	var peers []peer.AddrInfo
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ma, err := multiaddr.NewMultiaddr(line)
		if err != nil {
			fmt.Fprintln(os.Stderr, "bootstrap: bad multiaddr:", line)
			continue
		}
		pi, err := peer.AddrInfoFromP2pAddr(ma)
		if err != nil {
			fmt.Fprintln(os.Stderr, "bootstrap: no peer ID in:", line)
			continue
		}
		peers = append(peers, *pi)
	}
	return peers
}

func run() error {
	if len(os.Args) > 1 && !masaustuBayragi(os.Args[1]) && !terminalBayragi(os.Args[1]) {
		// --version, --lisans gibi bayraklar arayüz açılmadan yanıtlanır ve
		// seçili dile uyar; dil.json yalnızca okunur, veri dizini oluşturulmaz.
		if yol, err := veriDiziniYolu(); err == nil {
			dil.Baslat(yol)
		}
		if bitti, err := komutSatiri(os.Args[1:], os.Stdin, os.Stdout); bitti || err != nil {
			return err
		}
	}
	// AND varsayılan olarak kendi penceresinde, masaüstü arayüzüyle açılır
	// (bkz. internal/masaustu); --terminal tam ekran terminal arayüzünü
	// açar. Güncelleyici yeniden başlatırken argümanları aynen geçirdiği
	// için seçilen arayüz korunur.
	masaustuKipi := masaustuSecilsin(os.Args[1:], os.Getenv, runtime.GOOS)
	if masaustuKipi {
		// Çift tıklamayla açıldıysa konsol penceresi yoktur (eski
		// Windows'ta gizlenir); bir terminalden açıldıysa terminale
		// dokunulmaz.
		konsolGizlendi = konsoluGizle()
	} else if kod, oldu := konsoldaYenidenBaslat(); oldu {
		// Terminal arayüzü konsolsuz istendi (Windows'ta "--terminal"
		// bayraklı bir kısayol): AND yeni bir konsolda yeniden başladı
		// ve bitti.
		os.Exit(kod)
	}

	dir, err := appDir()
	if err != nil {
		return err
	}
	// Tarayıcı bir sitenin and:// giriş bağlantısını açtıysa ve AND zaten
	// açıksa bağlantı ona devredilir; bu süreç arayüz açmadan biter.
	girisBag := girisBaglantisi(os.Args[1:])
	if girisBag != "" && webgiris.Devret(dir, girisBag) {
		return nil
	}
	// Çift tıklanan bir .and paketi varsa ve AND zaten açıksa ona devredilir.
	paketYolu := eklentiPaketiArgumani(os.Args[1:])
	if paketYolu != "" && pkgmasaustu.EklentiDevret(dir, paketYolu) {
		return nil
	}
	// Aynı veri dizininde ikinci bir AND açılmaz: iki süreç aynı dosyalara
	// yazınca biri diğerinin kaydettiklerini (DM geçmişi, giden kutusu,
	// yasak listeleri…) sessizce ezerdi. Masaüstünde zaten açık (ör. sistem
	// tepsisinde gizli) bir pencere varsa onu öne çıkarıp sessizce döner.
	kilit, err := veriDiziniKilidiSec(dir, 5*time.Second, masaustuKipi)
	if err != nil {
		if errors.Is(err, errMevcutPencereAcildi) {
			return nil
		}
		return err
	}
	defer kilit.Birak()
	identityFile := filepath.Join(dir, "identity.dat")
	// Önceki bir çalıştırmada yazma yarıda kaldıysa (çökme, elektrik
	// kesilmesi) geriye kalan geçici dosyalar silinir; asıl dosyalar
	// dosya.AtomikYaz sayesinde sağlamdır.
	dosya.ArtiklariTemizle(dir)

	// Arayüz dili: AND_DIL, yoksa Ayarlar'da (ya da giriş ekranında) seçilen,
	// yoksa Türkçe.
	dil.Baslat(dir)

	// AND ile Giriş (web sitelerine AND kimliğiyle giriş): köprü kimlik
	// açılmadan dinler; and:// bağlantısı kimlik açılınca işlenir.
	webGirisCtx, webGirisIptal := context.WithCancel(context.Background())
	defer webGirisIptal()
	webGiris := webGirisKur(webGirisCtx, dir, girisBag)
	if webGiris != nil {
		webGirisSema(webGiris.Ayarlar().Acik)
	}

	var (
		id       *stdcrypto.Identity
		masaustu *masaustuArayuzu
	)
	if masaustuKipi {
		eklentiUzantiKaydet()
		// Masaüstünde konsol yoktur: günlükler en baştan and.log'a gider.
		log.SetOutput(kutuphaneGunlugu(filepath.Join(dir, "and.log")))
		ma, err := masaustuAc(dir, identityFile)
		if err != nil {
			return err
		}
		defer ma.Kapat()
		masaustu = ma
		if paketYolu != "" {
			_ = ma.EklentiPaketiAc(paketYolu)
		}
		if id, err = ma.Giris(); err != nil {
			if masaustuKapatildi(err) {
				return nil // kullanıcı girişten önce pencereyi kapattı
			}
			return err
		}
	} else if id, err = tui.Login(identityFile, dir); err != nil {
		return err
	}
	if webGiris != nil {
		webGiris.KimlikAyarla(id)
		tui.WebGiris, tui.WebGirisSema = webGiris, webGirisSema
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Uzun ömürlü arka plan işleri arka ile başlatılır: biri panik yaparsa
	// AND tamamen çökmez (terminal ham kipte kalır, hata kaybolurdu); arayüz
	// düzgün kapanır ve hata gösterilir. Kapanışta veritabanı, işler
	// bittikten sonra kapatılır.
	var arka guvenli.Grup
	var olumcul atomic.Pointer[string]
	arka.Olumcul(func(ad string, deger any) {
		mesaj := fmt.Sprintf("%s: %v", ad, deger)
		olumcul.CompareAndSwap(nil, &mesaj)
		cancel()
	})

	myPubHex := hex.EncodeToString(id.PublicKey())
	isFounder, err := moderation.LoadFounderKey(dir, myPubHex)
	if err != nil {
		return fmt.Errorf("load founder key: %w", err)
	}
	if isFounder {
		fmt.Fprintln(os.Stderr, dil.T("[AND] Bu düğüm kurucu kimliğiyle çalışıyor."))
	}

	founderPeerID := deriveFounderPeerID(moderation.FounderPubKeyHex)

	mod, err := moderation.New(dir, founderPeerID)
	if err != nil {
		return fmt.Errorf("init moderation: %w", err)
	}
	mod.SetSelfKey(myPubHex)

	// Düğüm, veri dizininde kalıcı bir dinleme portu (ag.json) ve daha önce
	// bağlanılan AND düğümlerinin listesini (bilinen_esler.json) tutar; öteki
	// düğümlere AND sürümünü bildirir.
	node, err := network.Yeni(id, network.Secenekler{Gater: mod, VeriDizini: dir, Surum: updater.Version})
	if err != nil {
		return fmt.Errorf("start network node: %w", err)
	}
	defer zamanliKapat("ağ düğümü", 2*time.Second, node.Close)

	extraBootstrap := loadExtraBootstrap(dir)

	discovery, err := network.StartDiscovery(ctx, node, extraBootstrap)
	if err != nil {
		return fmt.Errorf("start discovery: %w", err)
	}
	defer zamanliKapat("keşif", 1500*time.Millisecond, discovery.Close)

	ps, err := network.NewPubSub(ctx, node.Host)
	if err != nil {
		return fmt.Errorf("start pubsub: %w", err)
	}

	forumTopic, err := network.JoinTopic(ps, node.Host, network.ForumTopic)
	if err != nil {
		return fmt.Errorf("join forum topic: %w", err)
	}
	defer zamanliKapat("forum konusu", 500*time.Millisecond, func() error { forumTopic.Close(); return nil })

	chatTopic, err := network.JoinTopic(ps, node.Host, network.ChatTopic)
	if err != nil {
		return fmt.Errorf("join chat topic: %w", err)
	}
	defer zamanliKapat("sohbet konusu", 500*time.Millisecond, func() error { chatTopic.Close(); return nil })

	modTopic, err := network.JoinTopic(ps, node.Host, moderation.ModerationTopic)
	if err != nil {
		fmt.Fprintln(os.Stderr, "moderation topic:", err)
	} else {
		mod.Start(ctx, modTopic)
		defer zamanliKapat("moderasyon konusu", 500*time.Millisecond, func() error { modTopic.Close(); return nil })
		arka.Git("kayıtlı banlar", func() {
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
			mod.PublishSavedBans(ctx, modTopic, dir)
		})
	}

	forumStore, err := forum.New(id, forumTopic, filepath.Join(dir, "forum.db"))
	if err != nil {
		return fmt.Errorf("init forum: %w", err)
	}
	forumStore.SetModerator(mod)

	arka.Git("forum", func() { forumStore.Run(ctx) })
	arka.Git("veritabanı yedeği", func() { gunlukYedekDongusu(ctx, forumStore.DB()) })

	forumStore.RegisterSync(node.Host)

	esCihaz, esErr := forumStore.EsCihazSenkronBaslat(ctx)
	if esErr != nil {
		log.Printf("forum: eş cihaz senkronu başlatılamadı: %v", esErr)
	} else {
		defer esCihaz.Close()
	}
	// Kendi cihazlar kanalı (and-cihaz-v1): aynı hesabın yerel ağdaki öbür
	// cihazlarındaki eklentilerle kimlik kanıtlı, şifreli aktarım.
	kendiCihaz, kcPort, kcGor := kendiCihazBaslat(id.PrivateKey(), dir)
	if kendiCihaz != nil {
		defer kendiCihaz.Kapat()
	}
	yerelKesif, yerelErr := network.YerelKesifBaslat(ctx, network.YerelKesifAyar{
		Host:        node.Host,
		EsCihazPort: esCihaz.Port(),
		OnPeer: func(pi peer.AddrInfo) {
			discovery.YerelEsBulundu(ctx, pi)
		},
		OnEsCihaz: func(adres, cihazID string) {
			esCihaz.EsCihazGor(ctx, adres, cihazID)
		},
		KendiCihazPort: kcPort,
		OnKendiCihaz:   kcGor,
	})
	if yerelErr != nil {
		log.Printf("ağ: yerel UDP keşfi başlatılamadı: %v", yerelErr)
	} else {
		defer yerelKesif.Close()
	}
	forumStore.YerelDegisimDinle(func() {
		esCihaz.DegisiklikleriEsle(ctx)
		yerelKesif.Durt()
	})

	chatStore, err := chatlog.New(id, chatTopic, forumStore.DB(), dir)
	if err != nil {
		return fmt.Errorf("init chatlog: %w", err)
	}
	chatStore.SetModerator(mod)
	arka.Git("sohbet", func() { chatStore.Run(ctx) })
	chatStore.RegisterSync(node.Host)

	profileTopic, err := network.JoinTopic(ps, node.Host, profile.ProfileTopic)
	if err != nil {
		fmt.Fprintln(os.Stderr, "profile topic:", err)
		profileTopic = nil
	} else {
		defer zamanliKapat("profil konusu", 500*time.Millisecond, func() error { profileTopic.Close(); return nil })
	}
	profileStore, err := profile.New(id, profileTopic, forumStore.DB(), mod)
	if err != nil {
		return fmt.Errorf("init profile: %w", err)
	}
	arka.Git("profil", func() { profileStore.Run(ctx) })

	vitrinTopic, err := network.JoinTopic(ps, node.Host, protokol.VitrinKonusu)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vitrin topic:", err)
		vitrinTopic = nil
	} else {
		defer zamanliKapat("vitrin konusu", 500*time.Millisecond, func() error { vitrinTopic.Close(); return nil })
	}
	vitrinMagaza, err := vitrin.Yeni(id, vitrinTopic, node.Host, forumStore.DB(), mod)
	if err != nil {
		return fmt.Errorf("init vitrin: %w", err)
	}
	arka.Git("vitrin", func() { vitrinMagaza.Calistir(ctx) })

	// Kendi profilimizi (varsa) her başlangıçta bir kez yeniden yayınla —
	// profil güncellemelerinin forum konuları gibi bir sync protokolü yoktur,
	// bu yüzden yeni bağlanan bir peer'ın bunu görebilmesi ancak canlı bir
	// gossip yayınıyla mümkündür (bkz. publishSavedBans'teki aynı desen).
	arka.Git("profil yayını", func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
		myKey := hex.EncodeToString(id.PublicKey())
		if existing := profileStore.Get(myKey); existing != nil {
			_ = profileStore.PublishOwn(ctx, profile.OwnUpdate{
				Bio: existing.Bio, Status: existing.Status, Tags: existing.Tags, Link: existing.Link,
				GitHubUser: existing.GitHubUser,
			})
		}
	})

	siteTopic, err := network.JoinTopic(ps, node.Host, site.SiteTopic)
	if err != nil {
		fmt.Fprintln(os.Stderr, "site topic:", err)
		siteTopic = nil
	} else {
		defer zamanliKapat("site konusu", 500*time.Millisecond, func() error { siteTopic.Close(); return nil })
	}
	siteStore, err := site.New(id, siteTopic, forumStore.DB())
	if err != nil {
		return fmt.Errorf("init site: %w", err)
	}
	arka.Git("site", func() { siteStore.Run(ctx) })
	siteStore.RegisterSync(node.Host)

	// Geçmiş senkronizasyonu: yeni bağlanan, uzun aradan sonra yeniden
	// bağlanan ve periyodik olarak en uzun süredir senkronlanmamış AND
	// eşleriyle forum/sohbet/site geçmişi alışverişi (bkz. internal/peersync).
	// Yalnızca AND protokolünü konuşan eşlerle akış açılır; genel DHT
	// düğümleri atlanır.
	senkron := peersync.New(peersync.Config{
		Sync: func(ctx context.Context, pid peer.ID) error {
			ferr := forumStore.SyncWithPeer(ctx, node.Host, pid)
			cerr := chatStore.SyncWithPeer(ctx, node.Host, pid)
			serr := siteStore.SyncWithPeer(ctx, node.Host, pid)
			_ = vitrinMagaza.EsleSenkronla(ctx, pid)
			if ferr != nil && cerr != nil && serr != nil {
				return errors.Join(ferr, cerr, serr)
			}
			return nil
		},
		// Periyodik turlar doğrudan ve röle (Limited) üzerinden bağlı tüm AND
		// düğümlerini kapsar; mobil CGNAT arkasında delik açılamasa da forum
		// senkronu küçük paketlerle akar.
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
	arka.Git("geçmiş senkronu", func() { senkron.Run(ctx, discovery.PeerConnectedCh()) })
	tui.SyncStatus = senkron.Status

	dmBroker := dmmgr.New(node)
	dmBroker.SetModerator(mod)
	// DM geçmişi, giden kutusu ve okundu bilgisi kimlikten türetilen
	// anahtarla şifreli olarak dm_gecmis.bin'de saklanır; AND_DM_GECMISI=0
	// ile yalnızca bellekte tutulur (eski davranış).
	if os.Getenv("AND_DM_GECMISI") != "0" {
		if anahtar, err := dmmgr.GecmisAnahtari(id.PrivateKey()); err != nil {
			log.Printf("dm geçmişi: %v", err)
		} else if err := dmBroker.KaliciAc(filepath.Join(dir, "dm_gecmis.bin"), anahtar); err != nil {
			log.Printf("dm geçmişi: %v", err)
		}
	}
	tui.OkunmamisDM = dmBroker.OkunmamisSayisi
	// Giden kutusunda bekleyen mesajların alıcıları aralıklarla aranır;
	// yalnızca alıcının kendiliğinden bağlanması beklenmez.
	arka.Git("giden kutusu", func() { dmBroker.GidenKutusunuIsle(ctx) })
	dosyalarDir := filepath.Join(dir, "dosyalar")
	_ = os.MkdirAll(dosyalarDir, 0o700)
	fileBroker := filemgr.New(node, dosyalarDir)
	fileBroker.SetModerator(mod)

	// Ayrı bir chat topic aboneliği oluştur: plugin API ile TUI aynı
	// subscription'ı paylaşmaz. network.ChatTopic zaten yukarıda (chatTopic)
	// join edilmiş durumda — aynı adı ikinci kez JoinTopic ile join etmeye
	// çalışmak go-libp2p-pubsub'da her zaman "topic already exists" hatası
	// döner; bunun yerine aynı join edilmiş topic üzerinde BAĞIMSIZ bir
	// ikinci abonelik açıyoruz (bkz. Topic.NewSubscriber'ın doc yorumu).
	pluginChatTopic, err := chatTopic.NewSubscriber(node.Host)
	if err != nil {
		fmt.Fprintln(os.Stderr, "plugin chat topic:", err)
		pluginChatTopic = nil
	} else {
		defer zamanliKapat("eklenti sohbet konusu", 500*time.Millisecond, func() error { pluginChatTopic.Close(); return nil })
	}

	idBackend := &identityAdapter{
		id:        id,
		node:      node,
		isFounder: isFounder,
		dir:       dir,
		mod:       mod,
	}
	fBackend := &forumAdapter{
		store:     forumStore,
		dir:       dir,
		mod:       mod,
		isFounder: isFounder,
		myPubHex:  myPubHex,
		profile:   profileStore,
		chat:      chatStore,
		site:      siteStore,
	}
	siteBackend := &siteAdapter{store: siteStore, id: id}
	mBackend := &modAdapter{
		mod:       mod,
		modTopic:  modTopic,
		chat:      chatStore,
		identity:  id,
		dir:       dir,
		isFounder: isFounder,
		myPubHex:  myPubHex,
	}

	var chatBackend pluginapi.ChatBackend
	if pluginChatTopic != nil {
		chatBackend = newChatAdapter(ctx, pluginChatTopic, chatStore, id.Name())
	}

	themeCh := make(chan pluginapi.ThemeReq, 1)
	apiSrv := pluginapi.NewServer(idBackend, fBackend, siteBackend, dmBroker, fileBroker, chatBackend, mBackend, dir, themeCh)
	// Eklenti imzaları (IzinImza): pluginapi veriyi alan ayırıcıyla sarar,
	// bu yüzden AND'ın kendi imzalı mesajlarıyla karışmaz (bkz. imza.go).
	apiSrv.ImzalayiciAyarla(func(veri []byte) []byte { return ed25519.Sign(id.PrivateKey(), veri) })
	eklentiP2P := eklentip2p.Yeni(ctx, node.Host, ps, id)
	defer zamanliKapat("eklenti p2p", 500*time.Millisecond, func() error { eklentiP2P.Close(); return nil })
	apiSrv.EklentiP2PAyarla(eklentiP2P)
	if kendiCihaz != nil {
		apiSrv.KendiCihazAyarla(kendiCihaz)
	}
	// Start'ın döndürdüğü tam yetkili ana anahtar eklentilere verilmez: her
	// eklenti başlatılırken yalnızca kullanıcının onayladığı izinleri taşıyan
	// kendi anahtarını alır (bkz. tui.EklentiAnahtari).
	apiAddr, _, err := apiSrv.Start(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, dil.T("plugin API sunucusu başlatılamadı:"), err)
		apiAddr = ""
	} else {
		tui.EklentiAnahtari = apiSrv.EklentiAnahtari
		// Ayarlar › Eklentiler'deki "VS Code bağlantısı" (harici dinleyici).
		tui.HariciBaglanti = apiSrv
	}

	plugins := pluginmgr.DiscoverWithState(dir)
	kurulumlar := pluginmgr.Kurulumlar(dir)
	for _, p := range plugins {
		yayinci := "resmi"
		if p.Harici {
			yayinci = ""
			if k, ok := kurulumlar[p.Name()]; ok && k.YayinciAnahtari != "" {
				yayinci = pluginmgr.AnahtarParmakIzi(k.YayinciAnahtari)
			}
		}
		apiSrv.EklentiKapsamiAyarla(p.Name(), yayinci, p.Manifest.Domains)
	}
	hedefler := eklentiHedefleri(plugins)
	updater.EskiyiTemizle(hedefler)
	bildirimMerkezi := bildirim.Yeni(dir)
	bildirimKaynakIzinli := func(kaynak string) bool {
		if kaynak == "" || kaynak == bildirim.KaynakAND || kaynak == bildirim.KaynakForum {
			return true
		}
		if masaustu != nil {
			return masaustu.BildirimKaynagiGecerli(kaynak)
		}
		for _, p := range plugins {
			if p.Enabled && p.Name() == kaynak &&
				p.Manifest.Category != pluginapi.KategoriTema &&
				slices.Contains(p.Manifest.Permissions, pluginapi.IzinBildirim) {
				return true
			}
		}
		return false
	}
	if os.Getenv("AND_SISTEM_BILDIRIM") != "0" {
		gonderici := bildirim.SistemGondericiOlustur(bildirim.SistemSecenekleri{
			UygulamaAdi: "AND",
			LogoYolu:    bildirimLogosuHazirla(dir),
		})
		bildirimMerkezi.SistemGondericiAyarla(ctx, func(sctx context.Context, b bildirim.Bildirim) error {
			if !bildirimKaynakIzinli(b.Kaynak) {
				return nil
			}
			return gonderici(sctx, b)
		})
	}
	apiSrv.BildirimMerkeziAyarla(&bildirimAdapter{
		merkez:    bildirimMerkezi,
		etiketler: eklentiEtiketleri(plugins),
		izinli:    bildirimKaynakIzinli,
	})
	arka.Git("bildirimler", func() {
		bildirimleriDinle(ctx, bildirimMerkezi, dmBroker, fileBroker, bildirimKaynakIzinli)
	})

	// Discord açıksa profilde "İzliyor: AND" kartı gösterilir (bkz. discord.go);
	// AND_DISCORD=0 ile kapatılır.
	discordKartiniBaslat(ctx, &arka, node, node.Esler)

	updateCh := make(chan tui.UpdateReadyMsg, 1)
	restartCh := make(chan struct{}, 1)
	guncellemeYonetimi := pkgmasaustu.YeniGuncellemeYoneticisi(pkgmasaustu.GuncellemeAyari{
		Ctx:         ctx,
		Dir:         dir,
		Destekli:    updater.UpdateSigningKeyHex != "",
		OrtamKapali: os.Getenv("AND_AUTO_UPDATE") == "0",
		DenetleFn: func(dctx context.Context) (string, any, error) {
			info, err := updater.Check(dctx)
			if err != nil {
				return "", nil, err
			}
			if info == nil {
				return "", nil, nil
			}
			return info.TagName, info, nil
		},
		UygulaFn: func(uctx context.Context, hedef any) (string, string, error) {
			info, _ := hedef.(*updater.ReleaseInfo)
			if info == nil {
				return "", "", nil
			}
			if err := updater.Apply(uctx, info); err != nil {
				return "", "", err
			}
			guncellenen, hatalar := updater.ApplyPlugins(uctx, info, hedefler)
			for _, e := range hatalar {
				log.Printf("updater: eklenti: %v", e)
			}
			select {
			case updateCh <- tui.UpdateReadyMsg{Version: info.TagName, Eklentiler: len(guncellenen)}:
			default:
			}
			select {
			case restartCh <- struct{}{}:
			default:
			}
			metin := dil.F("%s indirildi — çıkışta otomatik yenilenir", info.TagName)
			if len(guncellenen) > 0 {
				metin = dil.F("%s ve %d eklenti indirildi — çıkışta otomatik yenilenir", info.TagName, len(guncellenen))
			}
			return metin, "", nil
		},
		BilgiFn: func(bctx context.Context) (string, error) {
			info, err := updater.BilgiSor(bctx)
			if err != nil || info == nil {
				return "", err
			}
			return info.TagName, nil
		},
	})
	// AND_AUTO_UPDATE=0 ile kapatılabilir; varsayılan (tanımsız/başka değer) açıktır
	// (kullanıcı Ayarlar › Sistem'den de açıp kapatabilir).
	if os.Getenv("AND_AUTO_UPDATE") != "0" {
		arka.Git("güncelleme", func() {
			guncellemeDongusu(ctx, varsayilanGuncellemeZamanlari, func(context.Context) (bool, error) {
				return guncellemeYonetimi.ArkaPlanDenetle()
			})
		})
	}

	// Tam ekran TUI açıkken terminale yazılan her satır ekranı bozar:
	// kütüphane günlükleri (mDNS uyarıları, libp2p hataları) bu süre boyunca
	// veri dizinindeki and.log'a gider.
	gunlukYolu := filepath.Join(dir, "and.log")
	network.RedirectLibraryLogs(kutuphaneGunlugu(gunlukYolu))

	// Veritabanı açılışta bozuk bulunup onarıldıysa (bkz. storage.Open)
	// ayrıntılar and.log'a yazılır, kullanıcıya ana ekranda söylenir.
	if k := forumStore.DB().Kurtarma(); k != nil {
		log.Printf("veritabanı bozuk çıktı (%s); bozuk dosya silinmedi: %s; geri yüklenen yedek: %q; bozuk dosyadan kurtarılan kayıt: %d",
			k.Sebep, k.BozukDosya, k.Yedek, k.Kurtarilan)
		tui.BaslangicUyarisi = kurtarmaUyarisi(k)
	}
	var eklentiAnahtari func(string, []string) (string, func(), error)
	if apiAddr != "" {
		eklentiAnahtari = apiSrv.EklentiAnahtari
	}

	// Kapanış sırası: önce arka plan işleri durur, sonra paylaşılan
	// veritabanı kapanır (WAL dosyası ana dosyaya işlenir), güncelleme
	// indirildiyse yeni sürüm ancak bundan sonra başlatılır; konular ve düğüm
	// daha önce kaydedilmiş defer'lerle en son kapanır.
	yenidenBaslat := false
	defer func() {
		if yenidenBaslat {
			// Yeni sürüm veri dizinini devralmadan önce ağ kapanır ve kilit
			// bırakılır: eski sürecin geç gelen bir DM'yi diske yazması yeni
			// sürecin kayıtlarını ezebilirdi.
			zamanliKapat("ağ düğümü", 2*time.Second, node.Close)
			webGirisIptal() // köprü portları yeni sürüme kalsın
			_ = kilit.Birak()
			fmt.Fprintln(os.Stderr, dil.T("Yeni sürüm yeniden başlatılıyor..."))
			_ = updater.SelfRestart()
		}
	}()
	defer func() {
		cancel()
		if !arka.Bekle(3 * time.Second) {
			log.Printf("kapanış: arka plan işleri 3 sn içinde durmadı")
		}
		if err := forumStore.Close(); err != nil {
			log.Printf("kapanış: veritabanı kapatılamadı: %v", err)
		}
	}()

	if masaustu != nil {
		err = masaustu.Calistir(ctx, masaustuCekirdegi{
			Kimlik: id, Dugum: node, Forum: forumStore, Profil: profileStore, Vitrin: vitrinMagaza,
			Bildirim:   bildirimMerkezi,
			Eklentiler: plugins, APIAdresi: apiAddr, EklentiAnahtari: eklentiAnahtari, EklentiKapsami: apiSrv.EklentiKapsamiAyarla, EklentiKapsamiSil: apiSrv.EklentiKapsamiSil,
			Senkron: senkron.Status, OkunmamisDM: dmBroker.OkunmamisSayisi,
			Uyari: tui.BaslangicUyarisi, Kurucu: isFounder, Guncelleme: updateCh, GuncellemeDenetim: guncellemeYonetimi, Tema: themeCh,
			Harici: tui.HariciBaglanti, WebGiris: webGiris, WebGirisSema: webGirisSema,
			Moderasyon: masaustuModerasyonu(dir, mod, modTopic, id, isFounder, forumStore),
		})
		masaustu.PencereyiKapat()
	} else {
		// Kurtarma koduyla adsız geri yüklenen kimliğin adı, forum eşlendikçe
		// kendi konu ve yanıtlarından öğrenilir (masaüstünde de böyle; bkz.
		// masaustu.adOgren). Dosyaya bir sonraki kilit açmada yazılır.
		if id.Name() == "" {
			anahtar := hex.EncodeToString(id.PublicKey())
			arka.Git("ad öğrenme", func() {
				adaylar := func() []hesap.AdAdayi { return hesap.ForumAdlari(forumStore, anahtar) }
				if hesap.AdOgren(ctx, id, adaylar, 15*time.Second) != "" {
					tui.KimlikOzetiYaz(dir, id)
				}
			})
		}
		// Kimliğini kurtarma koduyla geri yükleyen yeni bir cihaz (ör. telefon)
		// görünen adı ve şifreli kimlik dosyasını aynı ağdaki bu cihazdan alır
		// (masaüstünde de; bkz. hesap.KimlikYanitlayici).
		if y, err := hesap.KimlikYanitlayici(id, identityFile, nil); err != nil {
			log.Printf("kimlik yanıtlayıcısı açılamadı: %v", err)
		} else {
			defer y.Kapat()
		}
		err = tui.Run(ctx, id, node, plugins, apiAddr, forumStore, profileStore, siteStore, dir, mod, modTopic, updateCh, themeCh)
	}
	if m := olumcul.Load(); m != nil {
		// Arayüz, bir arka plan işi panik yaptığı için kapatıldı.
		return fmt.Errorf(dil.T("beklenmeyen bir hata nedeniyle kapandı (%s); ayrıntılar: %s"), *m, gunlukYolu)
	}
	if err != nil {
		return err
	}

	select {
	case <-restartCh:
		yenidenBaslat = true
	default:
	}
	return nil
}

func zamanliKapat(ad string, sure time.Duration, fn func() error) {
	if fn == nil {
		return
	}
	sonuc := make(chan error, 1)
	go func() { sonuc <- fn() }()
	select {
	case err := <-sonuc:
		if err != nil {
			log.Printf("kapanış: %s: %v", ad, err)
		}
	case <-time.After(sure):
		log.Printf("kapanış: %s %v içinde durmadı", ad, sure)
	}
}

var errMevcutPencereAcildi = errors.New("mevcut masaüstü penceresi öne çıkarıldı")

// veriDiziniKilidi, veri dizinini bu sürece ayırır (bkz. dosya.Kilit).
// Kilit başka bir AND'daysa ve masaüstü kipinde mevcut bir pencere (ör. sistem
// tepsisinde gizli) varsa onu öne çıkarıp errMevcutPencereAcildi döner.
// Yoksa (ör. güncellemeden sonra eski süreç kapanırken) en çok bekle kadar
// bekler. Kilit dosya sistemi yüzünden hiç alınamıyorsa nil döner.
func veriDiziniKilidi(dir string, bekle time.Duration) (*dosya.Kilit, error) {
	return veriDiziniKilidiSec(dir, bekle, false)
}

func veriDiziniKilidiSec(dir string, bekle time.Duration, pencereyiAc bool) (*dosya.Kilit, error) {
	son := time.Now().Add(bekle)
	for {
		k, err := dosya.KilitAl(dir)
		if err == nil {
			return k, nil
		}
		if !errors.Is(err, dosya.ErrKilitli) {
			log.Printf("veri dizini kilitlenemedi, kilitsiz devam ediliyor: %v", err)
			return nil, nil
		}
		if pencereyiAc && mevcutPencereyiGoster() {
			return nil, errMevcutPencereAcildi
		}
		if time.Now().After(son) {
			return nil, errors.New(dil.F("AND zaten çalışıyor: %s başka bir AND tarafından kullanılıyor. İki AND aynı anda çalışırsa biri diğerinin kaydettiklerinin üzerine yazar; önce açık olanı kapat.", dir))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// gunlukYedekDongusu, veritabanının günlük yedeğini alır (bkz.
// storage.DB.GunlukYedek): açılıştan bir dakika sonra, sonra altı saatte bir
// bakar; yedek yalnızca en yenisi bir günden eskiyse alınır.
func gunlukYedekDongusu(ctx context.Context, db *storage.DB) {
	bekle := time.Minute
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(bekle):
		}
		if yol, err := db.GunlukYedek(); err != nil {
			log.Printf("veritabanı yedeği alınamadı: %v", err)
		} else if yol != "" {
			log.Printf("veritabanı yedeği alındı: %s", yol)
		}
		bekle = 6 * time.Hour
	}
}

// kurtarmaUyarisi, açılışta onarılan veritabanını kullanıcıya anlatır.
func kurtarmaUyarisi(k *storage.KurtarmaRaporu) string {
	if k.Yedek != "" {
		return dil.F("Bozuk veritabanı onarıldı: en yeni yedek geri yüklendi, bozuk dosyadan %d kayıt kurtarıldı. Ayrıntılar and.log'da.", k.Kurtarilan)
	}
	return dil.F("Bozuk veritabanı onarıldı: yedek yoktu, bozuk dosyadan %d kayıt kurtarıldı; eksikler eşlerden senkronlanacak. Ayrıntılar and.log'da.", k.Kurtarilan)
}

// eklentiHedefleri, otomatik güncellemenin AND ile birlikte güncelleyeceği
// kurulu eklentilerdir. Dışarıdan kurulanlar AND'ın sürümünde yoktur ve
// kurulum kaydındaki özetleri bozulmasın diye hiç denenmez: kullanıcı onları
// "and eklenti kur" ile günceller.
func eklentiHedefleri(plugins []pluginmgr.Plugin) []updater.EklentiHedefi {
	out := make([]updater.EklentiHedefi, 0, len(plugins))
	for _, p := range plugins {
		if p.Harici {
			continue
		}
		out = append(out, updater.EklentiHedefi{Ad: p.Name(), ExeYolu: p.ExePath})
	}
	return out
}

// guncellemeZamanlari, otomatik güncellemenin ne zaman baktığıdır.
type guncellemeZamanlari struct {
	ilk         time.Duration // açılıştan sonra ilk bakış
	duzenli     time.Duration // yeni sürüm yokken bir sonraki bakış
	hataSonrasi time.Duration // denetim ya da indirme başarısız olunca yeniden deneme
}

// AND masaüstünde günlerce tepside açık kalabilir: güncellemeye yalnızca
// açılışta bakmak, o arada çıkan sürümü kapatılıp açılana dek görmemek
// demekti; tek bir başarısız indirme de güncellemeyi bir sonraki açılışa
// bırakıyordu.
var varsayilanGuncellemeZamanlari = guncellemeZamanlari{
	ilk:         30 * time.Second,
	duzenli:     6 * time.Hour,
	hataSonrasi: 15 * time.Minute,
}

// guncellemeUygulamaSiniri, bir güncellemenin (AND ve eklentileri) indirilip
// uygulanması için üst sınırdır. Asıl koruma indirmedeki durma bekçisidir
// (bkz. updater): bu yalnızca sonsuza dek sürmesini önler.
const guncellemeUygulamaSiniri = 30 * time.Minute

// guncellemeDongusu, dene'yi z.ilk sonra ve ardından düzenli aralıklarla
// çağırır; dene hata döndürürse z.hataSonrasi sonra yeniden dener. dene bir
// güncelleme uyguladığını söyleyince ya da ctx bitince durur: yeni exe
// diskte, yeniden başlatılmayı bekliyordur.
func guncellemeDongusu(ctx context.Context, z guncellemeZamanlari, dene func(context.Context) (bool, error)) {
	bekle := z.ilk
	for {
		t := time.NewTimer(bekle)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		uygulandi, err := dene(ctx)
		if uygulandi {
			return
		}
		bekle = z.duzenli
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("updater: %v (%s sonra yeniden denenecek)", err, z.hataSonrasi)
			bekle = z.hataSonrasi
		}
	}
}

type identityAdapter struct {
	id interface {
		Name() string
		PublicKey() ed25519.PublicKey
	}
	node      *network.Node
	isFounder bool
	dir       string
	mod       *moderation.Moderator
}

func (a *identityAdapter) Name() string      { return a.id.Name() }
func (a *identityAdapter) PubKeyHex() string { return hex.EncodeToString(a.id.PublicKey()) }
func (a *identityAdapter) PeerIDStr() string {
	if a.node == nil {
		return ""
	}
	return a.node.Host.ID().String()
}
func (a *identityAdapter) IsFounder() bool { return a.isFounder }

// IsModerator reports whether this identity has founder or currently-valid
// (bkz. resolveOwnModAuthority'nin iptal kontrolü) moderator authority.
func (a *identityAdapter) IsModerator() bool {
	canAct, _ := resolveOwnModAuthority(a.dir, a.mod, a.isFounder, hex.EncodeToString(a.id.PublicKey()))
	return canAct
}
func (a *identityAdapter) ConnectedPeers() []pluginapi.PeerInfo {
	if a.node == nil {
		return nil
	}
	peers := a.node.Host.Network().Peers()
	out := make([]pluginapi.PeerInfo, 0, len(peers))
	ps, protos := a.node.Host.Peerstore(), tui.ANDSyncProtocols()
	for _, pid := range peers {
		info := ps.PeerInfo(pid)
		addrs := make([]string, len(info.Addrs))
		for i, ma := range info.Addrs {
			addrs[i] = ma.String()
		}
		out = append(out, pluginapi.PeerInfo{
			PeerID: pid.String(),
			Addrs:  addrs,
			AND:    peersync.ProtocolSupport(ps, pid, protos...) == peersync.SupportYes,
		})
	}
	return out
}

// resolveOwnModAuthority reports whether THIS node may act with founder or
// moderator authority (delete a post, ban/unban, grant/revoke another
// moderator) and, if the latter, the currently-valid (bkz.
// VerifyModeratorCert, iptal durumu dahil) cert to sign with. Shared by
// every adapter that needs to know "can I act as a moderator right now",
// so the FindModCert-existence-only mistake (fixed once already in
// identityAdapter.IsModerator) can't quietly reappear in a new call site.
func resolveOwnModAuthority(dir string, mod *moderation.Moderator, isFounder bool, myPubHex string) (canAct bool, cert *moderation.ModeratorCert) {
	return moderation.ResolveAuthority(dir, mod, isFounder, myPubHex)
}

type forumAdapter struct {
	store     *forum.Forum
	dir       string
	mod       *moderation.Moderator
	isFounder bool
	myPubHex  string
	// profile, chat ve site yalnızca rolleri ve yazar profilini (forum
	// eklentisi) doldurmak için; nil olabilirler.
	profile *profile.Store
	chat    *chatlog.Store
	site    *site.Store
}

// rol, yazarın eklentiye giden rol kodudur (pluginapi.RolKurucu/RolModerator,
// üye için boş).
func (a *forumAdapter) rol(key string) string {
	switch {
	case profile.IsFounder(key):
		return pluginapi.RolKurucu
	case a.profile != nil && a.profile.RoleOf(key) == profile.RoleModerator:
		return pluginapi.RolModerator
	}
	return ""
}

// DeletePost resolves the local identity's moderation authority and, if
// any, issues a real network-wide, tombstoned deletion via IssueModDelete.
// Kurucu/moderatör olmayan bir kimlik zaten buraya ulaşamaz (bkz.
// pluginapi.Server.enforceModeratorRole), ama resolveOwnModAuthority'nin
// iptal kontrolü olmadan iptal edilmiş bir moderatör hâlâ silme yapabilirdi.
func (a *forumAdapter) DeletePost(ctx context.Context, postID, reason string) error {
	canAct, cert := resolveOwnModAuthority(a.dir, a.mod, a.isFounder, a.myPubHex)
	if !canAct {
		return errors.New(dil.T("forum: moderatör yetkisi bulunamadı"))
	}
	return a.store.IssueModDelete(ctx, postID, reason, a.isFounder, cert)
}

func (a *forumAdapter) AllPosts() ([]pluginapi.PostSummary, error) {
	posts := a.store.AllInMemoryPosts()
	out := make([]pluginapi.PostSummary, 0, len(posts))
	for _, p := range posts {
		yanitlar := a.store.Replies(p.ID)
		son := p.CreatedAt
		for _, r := range yanitlar {
			if r.CreatedAt.After(son) {
				son = r.CreatedAt
			}
		}
		out = append(out, pluginapi.PostSummary{
			ID:           p.ID,
			Category:     p.Category,
			Title:        p.Title,
			AuthorName:   p.AuthorName,
			AuthorKey:    p.AuthorKey,
			CreatedAt:    p.CreatedAt,
			LastActivity: son,
			ReplyCount:   len(yanitlar),
			AuthorRole:   a.rol(p.AuthorKey),
		})
	}
	return out, nil
}

func (a *forumAdapter) CreatePost(ctx context.Context, category, title, body string) error {
	_, err := a.store.CreatePost(ctx, category, title, body)
	return err
}

func (a *forumAdapter) GetPost(id string) (*pluginapi.PostDetail, error) {
	p := a.store.PostByID(id)
	if p == nil {
		return nil, nil
	}
	replies := a.store.Replies(id)
	replyInfos := make([]pluginapi.ReplyInfo, len(replies))
	for i, r := range replies {
		replyInfos[i] = pluginapi.ReplyInfo{
			ID:         r.ID,
			AuthorName: r.AuthorName,
			AuthorKey:  r.AuthorKey,
			Body:       r.Body,
			CreatedAt:  r.CreatedAt,
			AuthorRole: a.rol(r.AuthorKey),
		}
	}
	return &pluginapi.PostDetail{
		ID:         p.ID,
		Category:   p.Category,
		AuthorName: p.AuthorName,
		AuthorKey:  p.AuthorKey,
		Title:      p.Title,
		Body:       p.Body,
		CreatedAt:  p.CreatedAt,
		Replies:    replyInfos,
		AuthorRole: a.rol(p.AuthorKey),
	}, nil
}

// ForumChanges, forum eklentisinin uzun yoklamasıdır (bkz. forum.Bekle).
func (a *forumAdapter) ForumChanges(ctx context.Context, since uint64) (pluginapi.ForumChanges, error) {
	surum, konular, hepsi := a.store.Bekle(ctx, since)
	return pluginapi.ForumChanges{Surum: surum, Konular: konular, Hepsi: hepsi}, nil
}

// DeleteOwnPost, kullanıcının kendi konusunu ağ genelinde siler; konu yoksa
// ErrBulunamadi, başkasınınsa ErrYetkisiz (forum.DeleteOwnPost da denetler).
func (a *forumAdapter) DeleteOwnPost(ctx context.Context, postID string) error {
	p := a.store.PostByID(postID)
	switch {
	case p == nil:
		return fmt.Errorf("%w: %s", pluginapi.ErrBulunamadi, dil.T("Konu bulunamadı."))
	case !strings.EqualFold(p.AuthorKey, a.myPubHex):
		return fmt.Errorf("%w: %s", pluginapi.ErrYetkisiz, dil.T("Yalnızca kendi konunu silebilirsin."))
	}
	return a.store.DeleteOwnPost(ctx, postID)
}

// profilSohbetSiniri, profilde gösterilen son sohbet mesajı sayısıdır
// (terminaldeki profil ekranıyla aynı).
const profilSohbetSiniri = 5

// Profile, terminaldeki yazar profili ekranının gösterdiklerini döner. Hiç
// izi olmayan bir anahtar ErrBulunamadi.
func (a *forumAdapter) Profile(key string) (*pluginapi.ProfileInfo, error) {
	key = strings.ToLower(key)
	p := &pluginapi.ProfileInfo{Key: key, Role: a.rol(key)}
	p.PostCount, p.ReplyCount, p.FirstSeen = a.store.AuthorStats(key)
	bilinen := p.Role != "" || p.PostCount+p.ReplyCount > 0
	for _, post := range a.store.AllInMemoryPosts() {
		if post.AuthorKey == key {
			p.Name = post.AuthorName
			break
		}
	}
	if a.chat != nil {
		for _, m := range a.chat.ByAuthor(key, profilSohbetSiniri) {
			p.RecentChat = append(p.RecentChat, pluginapi.ChatMsg{ID: m.ID, From: m.AuthorName, Text: m.Text, SentAt: m.SentAt})
			if p.Name == "" {
				p.Name = m.AuthorName
			}
			bilinen = true
		}
	}
	if a.mod != nil {
		if info, ok := a.mod.AuthorBanInfo(key); ok {
			p.Ban = &pluginapi.ProfileBan{Permanent: info.Permanent, ExpiresAt: info.ExpiresAt, Reason: info.Reason}
			bilinen = true
		}
	}
	if a.profile != nil {
		if pr := a.profile.Get(key); pr != nil {
			p.Status, p.Tags, p.Link, p.GitHubUser, p.Bio = pr.Status, pr.Tags, pr.Link, pr.GitHubUser, pr.Bio
			bilinen = true
		}
	}
	if a.site != nil {
		for _, sp := range a.site.PagesByAuthor(key) {
			p.SitePages = append(p.SitePages, pluginapi.SitePageInfo{Slug: sp.Slug, Title: sp.Title, Body: sp.Body, UpdatedAt: sp.UpdatedAt})
			bilinen = true
		}
	}
	if !bilinen {
		return nil, fmt.Errorf("%w: %s", pluginapi.ErrBulunamadi, dil.T("Bu yazar hakkında bilgi yok."))
	}
	return p, nil
}

func (a *forumAdapter) CreateReply(ctx context.Context, postID, body string) error {
	_, err := a.store.CreateReply(ctx, postID, body)
	return err
}

// siteAdapter implements pluginapi.SiteBackend by calling into the real
// site.Store — mirrors modAdapter's "thin delegation" pattern (bkz. onun
// doc yorumu). Every method is implicitly scoped to a.id's own public
// key, exactly as site.Store.PublishPage/DeletePage/PagesByAuthor already
// are — there is no separate ownership check to add here.
type siteAdapter struct {
	store *site.Store
	id    *stdcrypto.Identity
}

func (a *siteAdapter) MyPages() ([]pluginapi.SitePageInfo, error) {
	myKey := hex.EncodeToString(a.id.PublicKey())
	pages := a.store.PagesByAuthor(myKey)
	out := make([]pluginapi.SitePageInfo, 0, len(pages))
	for _, p := range pages {
		out = append(out, pluginapi.SitePageInfo{
			Slug: p.Slug, Title: p.Title, Body: p.Body, UpdatedAt: p.UpdatedAt,
		})
	}
	return out, nil
}

func (a *siteAdapter) PublishPage(ctx context.Context, slug, title, body string) error {
	return a.store.PublishPage(ctx, slug, title, body)
}

func (a *siteAdapter) DeletePage(ctx context.Context, slug string) error {
	return a.store.DeletePage(ctx, slug)
}

// modAdapter implements pluginapi.ModerationBackend for the admin plugin's
// Banlar/Geçmiş/Moderatörler sekmeleri — bkz. Eklentiler/admin. Signing
// happens here (server-side, with the real private key); the plugin only
// ever sees structured requests/responses over the local HTTP API, never
// key material.
type modAdapter struct {
	mod       *moderation.Moderator
	modTopic  *network.Topic
	chat      *chatlog.Store
	identity  *stdcrypto.Identity
	dir       string
	isFounder bool
	myPubHex  string
}

func (a *modAdapter) AllBans() ([]pluginapi.BanEntryInfo, error) {
	entries := a.mod.AllBans()
	founderHex := moderation.FounderPubKeyHex
	out := make([]pluginapi.BanEntryInfo, 0, len(entries))
	for _, e := range entries {
		info := pluginapi.BanEntryInfo{
			PeerID: e.PeerID, AuthorKey: e.AuthorKey,
			ExpiresAt: e.ExpiresAt, Permanent: e.Permanent,
			ModeratorKey: e.ModeratorKey, Reason: e.Reason,
			IsFounderMod: strings.EqualFold(e.ModeratorKey, founderHex),
		}
		if a.chat != nil && e.AuthorKey != "" {
			if msgs := a.chat.ByAuthor(e.AuthorKey, 1); len(msgs) > 0 {
				info.DisplayName = msgs[0].AuthorName
			}
		}
		out = append(out, info)
	}
	return out, nil
}

func (a *modAdapter) Unban(ctx context.Context, authorKey string) error {
	canAct, cert := resolveOwnModAuthority(a.dir, a.mod, a.isFounder, a.myPubHex)
	if !canAct {
		return errors.New(dil.T("moderasyon: yetkiniz yok"))
	}
	return moderation.IssueUnbanFor(ctx, a.mod, a.modTopic, a.identity.PrivateKey(), authorKey, a.isFounder, cert)
}

// Ban, eklentinin (Yönetici Paneli) yasaklamasıdır: terminaldeki profil
// ekranıyla aynı yetki kuralı (moderation.ResolveBanAuthority) ve aynı
// yayın (moderation.IssueBanFor).
func (a *modAdapter) Ban(ctx context.Context, authorKey string, d time.Duration, permanent bool, reason string) error {
	canBan, isFounder, cert := moderation.ResolveBanAuthority(a.dir, a.mod, a.myPubHex, authorKey)
	if !canBan {
		return fmt.Errorf("%w: %s", pluginapi.ErrYetkisiz, dil.T("moderasyon: yetkiniz yok"))
	}
	var bitis time.Time
	if !permanent {
		bitis = time.Now().UTC().Add(d)
	}
	return moderation.IssueBanFor(ctx, a.mod, a.modTopic, a.identity.PrivateKey(), authorKey, isFounder, cert, reason, bitis, permanent)
}

func (a *modAdapter) History() ([]pluginapi.HistoryEntryInfo, error) {
	entries := a.mod.History()
	founderHex := moderation.FounderPubKeyHex
	out := make([]pluginapi.HistoryEntryInfo, 0, len(entries))
	for _, e := range entries {
		out = append(out, pluginapi.HistoryEntryInfo{
			Action: string(e.Action), PeerID: e.PeerID, Reason: e.Reason,
			ModeratorKey: e.ModeratorKey, IsFounderMod: strings.EqualFold(e.ModeratorKey, founderHex),
			At: e.At, ExpiresAt: e.ExpiresAt, Permanent: e.Permanent,
		})
	}
	return out, nil
}

func (a *modAdapter) GrantedMods() ([]pluginapi.GrantedModInfo, error) {
	grants := a.mod.GrantedMods()
	out := make([]pluginapi.GrantedModInfo, 0, len(grants))
	for _, g := range grants {
		out = append(out, pluginapi.GrantedModInfo{
			Key: g.Key, GrantedAt: g.GrantedAt, ExpiresAt: g.ExpiresAt,
			Permanent: g.Permanent, Revoked: g.Revoked, RevokedAt: g.RevokedAt,
		})
	}
	return out, nil
}

func (a *modAdapter) Grant(ctx context.Context, targetKeyHex string, duration time.Duration, permanent bool) (string, error) {
	if !a.isFounder {
		return "", errors.New(dil.T("moderasyon: yalnızca kurucu moderatör atayabilir"))
	}
	var expires time.Time
	if !permanent {
		expires = time.Now().UTC().Add(duration)
	}
	// Sertifika ağda yayımlanır; kişiye elle iletmek gerekmez. Yayım
	// başarısız olsa da sertifika kaydedilmiştir ve düzenli yeniden yayımla
	// ulaşır (bkz. moderation.GrantAndPublish).
	_, certPath, err := a.mod.GrantAndPublish(ctx, a.modTopic, a.identity.PrivateKey(), targetKeyHex, expires, permanent)
	if err != nil && certPath != "" {
		return certPath, nil
	}
	return certPath, err
}

func (a *modAdapter) Revoke(ctx context.Context, targetKeyHex string) error {
	if !a.isFounder {
		return errors.New(dil.T("moderasyon: yalnızca kurucu moderatör yetkisini iptal edebilir"))
	}
	rev := moderation.SignRevoke(a.identity.PrivateKey(), targetKeyHex)
	return a.mod.IssueRevoke(ctx, a.modTopic, rev)
}

// chatAdapter fans out chat topic messages to plugin subscribers. It fans
// out over its own gossipsub subscription (a separate one from the TUI's,
// see the call site's comment) but delegates AllChat to the TUI's real
// chatlog.Store, which is the only component that actually persists chat
// history to disk — the adapter's own live fan-out has no memory of
// anything before this process started.
type chatAdapter struct {
	ctx   context.Context
	topic interface {
		Publish(ctx context.Context, data []byte) error
		Messages(ctx context.Context) <-chan []byte
	}
	store *chatlog.Store
	name  string
	mu    sync.Mutex
	subs  []chan pluginapi.ChatMsg
}

func newChatAdapter(ctx context.Context, topic interface {
	Publish(ctx context.Context, data []byte) error
	Messages(ctx context.Context) <-chan []byte
}, store *chatlog.Store, senderName string) *chatAdapter {
	a := &chatAdapter{ctx: ctx, topic: topic, store: store, name: senderName}
	go a.fanOut()
	return a
}

func (a *chatAdapter) AllChat() []pluginapi.ChatMsg {
	if a.store == nil {
		return nil
	}
	all := a.store.All()
	out := make([]pluginapi.ChatMsg, len(all))
	for i, m := range all {
		out[i] = pluginapi.ChatMsg{ID: m.ID, From: m.AuthorName, Text: m.Text, SentAt: m.SentAt}
	}
	return out
}

func (a *chatAdapter) fanOut() {
	ch := a.topic.Messages(a.ctx)
	for data := range ch {
		var pkt struct {
			N string    `json:"n"`
			T string    `json:"t"`
			A time.Time `json:"a"`
		}
		if json.Unmarshal(data, &pkt) != nil || pkt.T == "" {
			continue
		}
		msg := pluginapi.ChatMsg{From: pkt.N, Text: pkt.T, SentAt: pkt.A}
		a.mu.Lock()
		for _, ch := range a.subs {
			select {
			case ch <- msg:
			default:
			}
		}
		a.mu.Unlock()
	}
}

func (a *chatAdapter) Subscribe() chan pluginapi.ChatMsg {
	ch := make(chan pluginapi.ChatMsg, 32)
	a.mu.Lock()
	a.subs = append(a.subs, ch)
	a.mu.Unlock()
	return ch
}

func (a *chatAdapter) Unsubscribe(ch chan pluginapi.ChatMsg) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, c := range a.subs {
		if c == ch {
			a.subs = append(a.subs[:i], a.subs[i+1:]...)
			close(ch)
			return
		}
	}
}

func (a *chatAdapter) SendChat(ctx context.Context, senderName, message string) error {
	pkt := struct {
		N string    `json:"n"`
		T string    `json:"t"`
		A time.Time `json:"a"`
	}{N: senderName, T: message, A: time.Now().UTC()}
	data, err := json.Marshal(pkt)
	if err != nil {
		return err
	}
	return a.topic.Publish(ctx, data)
}
