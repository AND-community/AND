package main

// discord.go — AND açıkken Discord profilinde "İzliyor: AND" kartı (Rich
// Presence; bkz. internal/discord). Kartta AND'ın ne olduğu, bağlı AND eşi
// (ya da P2P ağ düğümü) sayısı, AND'ın ne zamandır açık olduğu ve web sitesine
// ("Uygulamayı İndir") ile GitHub'a giden iki düğme görünür.
//
// Discord'a yalnızca bu dosyadaki sabit metinler, eş/düğüm SAYISI, açılış
// saati ve AND sürümü gider: ad, mesaj, konu, eş kimliği ya da IP adresi
// gitmez. Kart, aynı bilgisayardaki Discord uygulamasına yerel IPC ile
// iletilir; Discord kapalıysa hiçbir şey gönderilmez. AND_DISCORD=0 ile
// tamamen kapatılır; AND_DISCORD_UYGULAMA, başka bir Discord uygulamasının
// kimliğini kullandırır (çatallar ve denemeler için).

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/discord"
	"github.com/lucian95511/and/internal/guvenli"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/internal/updater"
)

// discordUygulamaKimligi, Discord Developer Portal'daki "AND" uygulamasının
// kimliğidir (Application ID). Kartın başlığındaki "AND" adı ve simgesi bu
// uygulamadan gelir. Gizli değildir: her Rich Presence istemcisi kimliği
// Discord'a açıkça gönderir. Boşsa kart gösterilmez.
const discordUygulamaKimligi = "1577799315122815025"

const (
	// discordLogo, kartın büyük görselidir. Discord harici görselleri kendi
	// medya vekili üzerinden gösterir; böylece Developer Portal'a ayrıca
	// görsel yüklemek gerekmez.
	discordLogo       = "https://raw.githubusercontent.com/AND-community/AND/main/internal/masaustu/web/logo.png"
	discordWebSite    = "https://and-community.vercel.app/"
	discordGitHub     = "https://github.com/AND-community/AND"
	discordIlkKontrol = 3 * time.Second  // açılışta DHT/bootstrap bağlantısından hemen sonra
	discordYenile     = 10 * time.Second // ağ düğümü ve dil değişiklikleri için
	discordBirlesik   = 2 * time.Second  // eş gelip gidişleri tek güncellemede birleşir
)

// discordMetinleri, kartın bir dildeki metinleridir.
//
// Bu metinler AND'ın arayüzünde değil, kullanıcının Discord arkadaşlarının
// ekranında görünür; bu yüzden ortak çeviri kataloğunda (dil/ceviriler)
// değil burada, kartla birlikte tutulur.
type discordMetinleri struct {
	Ayrinti string // ilk satır
	EsTek   string // ikinci satır, tek AND eşi
	EsCok   string // ikinci satır, birden çok AND eşi (%d)
	AgTek   string // ikinci satır, henüz AND eşi yok ama P2P/DHT ağına bağlı (1 düğüm)
	AgCok   string // ikinci satır, henüz AND eşi yok ama P2P/DHT ağına bağlı (%d)
	EsYok   string // ikinci satır, hiç eş yokken
	Indir   string // web sitesi düğmesi (en çok 32 karakter)
	Site    string // web sitesinin bu dildeki yolu
}

var discordCevirileri = map[string]discordMetinleri{
	"tr": {
		Ayrinti: "Sunucusuz, eşler arası iletişim",
		EsTek:   "1 AND eşine bağlı",
		EsCok:   "%d AND eşine bağlı",
		AgTek:   "P2P ağına bağlı · 1 düğüm",
		AgCok:   "P2P ağına bağlı · %d düğüm",
		EsYok:   "Eş aranıyor…",
		Indir:   "Uygulamayı İndir",
		Site:    "tr/",
	},
	"en": {
		Ayrinti: "Serverless peer-to-peer communication",
		EsTek:   "Connected to 1 AND peer",
		EsCok:   "Connected to %d AND peers",
		AgTek:   "Connected to P2P · 1 node",
		AgCok:   "Connected to P2P · %d nodes",
		EsYok:   "Looking for peers…",
		Indir:   "Download App",
	},
	"de": {
		Ayrinti: "Serverlose Peer-to-Peer-Kommunikation",
		EsTek:   "Mit 1 AND-Peer verbunden",
		EsCok:   "Mit %d AND-Peers verbunden",
		AgTek:   "Im P2P-Netz · 1 Knoten",
		AgCok:   "Im P2P-Netz · %d Knoten",
		EsYok:   "Suche nach Peers…",
		Indir:   "App herunterladen",
	},
	"es": {
		Ayrinti: "Comunicación P2P sin servidores",
		EsTek:   "Conectado a 1 par de AND",
		EsCok:   "Conectado a %d pares de AND",
		AgTek:   "En red P2P · 1 nodo",
		AgCok:   "En red P2P · %d nodos",
		EsYok:   "Buscando pares…",
		Indir:   "Descargar la app",
	},
	"fr": {
		Ayrinti: "Communication pair-à-pair sans serveur",
		EsTek:   "Connecté à 1 pair AND",
		EsCok:   "Connecté à %d pairs AND",
		AgTek:   "Réseau P2P · 1 nœud",
		AgCok:   "Réseau P2P · %d nœuds",
		EsYok:   "Recherche de pairs…",
		Indir:   "Télécharger l'app",
	},
	"ru": {
		Ayrinti: "P2P-общение без серверов",
		EsTek:   "Подключено AND-узлов: 1",
		EsCok:   "Подключено AND-узлов: %d",
		AgTek:   "В сети P2P · 1 узел",
		AgCok:   "В сети P2P · %d узлов",
		EsYok:   "Поиск узлов…",
		Indir:   "Скачать приложение",
	},
}

// discordEtkinligi, dil kodundaki dilde, andEsSayisi AND eşine (doğrudan +
// röle) ve agEsSayisi genel P2P düğümüne bağlıyken gösterilecek karttır.
// Bilinmeyen dil İngilizce gösterilir (kartı başka dillerden arkadaşlar da görür).
func discordEtkinligi(dilKodu string, andEsSayisi, agEsSayisi int, baslangic time.Time, surum string) discord.Etkinlik {
	m, ok := discordCevirileri[dilKodu]
	if !ok {
		m = discordCevirileri["en"]
	}
	durum := m.EsYok
	switch {
	case andEsSayisi == 1:
		durum = m.EsTek
	case andEsSayisi > 1:
		durum = fmt.Sprintf(m.EsCok, andEsSayisi)
	case agEsSayisi == 1:
		durum = m.AgTek
	case agEsSayisi > 1:
		durum = fmt.Sprintf(m.AgCok, agEsSayisi)
	}
	logoYazisi := "AND"
	if s := strings.TrimSpace(surum); s != "" {
		logoYazisi += " " + s
	}
	return discord.Etkinlik{
		Tur:              discord.Izliyor,
		Ayrinti:          m.Ayrinti,
		Durum:            durum,
		Baslangic:        baslangic,
		BuyukResim:       discordLogo,
		BuyukResimYazisi: logoYazisi,
		Dugmeler: []discord.Dugme{
			{Etiket: m.Indir, URL: discordWebSite + m.Site},
			{Etiket: "GitHub", URL: discordGitHub},
		},
	}
}

// discordUygulamasi, kartın hangi Discord uygulamasıyla gösterileceğidir;
// boşsa kart kapalıdır.
func discordUygulamasi(ortam func(string) string) string {
	if strings.TrimSpace(ortam("AND_DISCORD")) == "0" {
		return ""
	}
	if k := strings.TrimSpace(ortam("AND_DISCORD_UYGULAMA")); k != "" {
		return k
	}
	return discordUygulamaKimligi
}

// discordEsleri, kartın eş olaylarını dinlediği yerdir (*network.EsIzleyici).
type discordEsleri interface {
	Say() int
	Dinle(func(network.EsOlayi))
}

// discordAg, kartın bağlı AND eşlerini (doğrudan + röle) ve genel P2P düğüm
// sayısını okuduğu yerdir (*network.Node).
type discordAg interface {
	Durum() network.Durum
}

// discordKartiniBaslat, kartı arka planda gösterir ve eşler gelip gittikçe
// günceller. ctx bitince kart kaldırılır.
func discordKartiniBaslat(ctx context.Context, arka *guvenli.Grup, ag discordAg, esler discordEsleri) {
	kimlik := discordUygulamasi(os.Getenv)
	if kimlik == "" {
		return
	}
	baslangic := time.Now()
	sayilar := func() (andEs, agEs int) {
		if ag != nil {
			d := ag.Durum()
			return d.ANDEs + d.SinirliEs, d.BagliEs
		}
		if esler != nil {
			return esler.Say(), 0
		}
		return 0, 0
	}
	kart := func() discord.Etkinlik {
		andEs, agEs := sayilar()
		return discordEtkinligi(dil.Etkin(), andEs, agEs, baslangic, updater.Version)
	}

	y := discord.YeniYayinci(kimlik)
	y.Guncelle(kart())
	arka.Git("discord", func() { y.Calistir(ctx) })

	degisti := make(chan struct{}, 1)
	if esler != nil {
		// Dinle'nin çağrısı eş izleyicinin olay döngüsündedir: bloklamaz.
		esler.Dinle(func(network.EsOlayi) {
			select {
			case degisti <- struct{}{}:
			default:
			}
		})
	}
	arka.Git("discord kartı", func() {
		// Açılışta DHT/bootstrap düğümleri birkaç saniyede bağlanır;
		// ilk 10 saniyeyi beklemeden hemen güncelle.
		ilk := time.NewTimer(discordIlkKontrol)
		defer ilk.Stop()
		t := time.NewTicker(discordYenile)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ilk.C:
			case <-t.C:
			case <-degisti:
				// Açılışta eşler art arda bağlanır: kısa bir süre bekleyip
				// hepsini tek güncellemede gönder.
				select {
				case <-ctx.Done():
					return
				case <-time.After(discordBirlesik):
				}
			}
			y.Guncelle(kart())
		}
	})
}
