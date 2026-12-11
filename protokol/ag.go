package protokol

// GossipSub konuları. Bir konunun adı değişirse eski ve yeni sürümler
// birbirinin iletilerini hiç görmez: değiştirmek yerine yeni bir sürüm ekle.
const (
	ForumKonusu      = "github.com/lucian95511/and/forum"
	SohbetKonusu     = "github.com/lucian95511/and/chat"
	SiteKonusu       = "github.com/lucian95511/and/site/1.0.0"
	ProfilKonusu     = "github.com/lucian95511/and/profile/1.0.0"
	ModerasyonKonusu = "github.com/lucian95511/and/moderation/1.0.0"
	VitrinKonusu     = "github.com/lucian95511/and/vitrin/1.0.0"
)

// Eşler arası doğrudan akış (stream) protokolleri.
const (
	ForumSenkronProtokolu  = "/and/sync/1.0.0"
	SohbetSenkronProtokolu = "/and/chatsync/1.0.0"
	SiteSenkronProtokolu   = "/and/sitesync/1.0.0"
	DMProtokolu            = "/and/dm/1.0.0"
	// DMCokluCihazProtokolu, DMProtokolu ile aynı paketi taşır; paket bir
	// kimlik ("id") içerir ve alıcı aynı göndericiden aynı kimlikle gelen
	// ikinci paketi atar. Aynı hesap birden çok cihazda açık olabilir (Peer
	// ID kimlik anahtarından türer): gönderen, bu protokolü konuşan her
	// bağlantıdan gönderir ki mesaj her cihaza ulaşsın. Yalnızca 1.0.0'ı
	// bilen alıcıya mesaj tek bağlantıdan gider.
	DMCokluCihazProtokolu = "/and/dm/1.1.0"
	DosyaProtokolu        = "/and/file/2.0.0"
	// AramaProtokolu, arama motorlarının birbirine sorgu ilettiği protokoldür;
	// AND düğümleri konuşmaz.
	AramaProtokolu = "/and-arama-motoru/1.0.0"
	// EsDegisimProtokolu, AND düğümlerinin birbirine bağlı olduğu öteki AND
	// düğümlerinin imzalı adres kayıtlarını verdiği protokoldür (eş değişimi):
	// tek bir AND düğümüne ulaşan, ötekileri DHT'ye gerek kalmadan bulur.
	// Konuşmayan eski düğümler yok sayılır.
	EsDegisimProtokolu = "/and/pex/1.0.0"
	// EklentiP2PProtokolu, .and ve harici eklentilerin kendi ad alanlarında
	// eşler arası doğrudan imzalı ileti göndermesi içindir.
	EklentiP2PProtokolu = "/and/app-p2p/1.0.0"
	// VitrinSenkronProtokolu, merkeziyetsiz uygulama vitrini kayıtlarını eşler
	// arasında eşitlemek için kullanılır.
	VitrinSenkronProtokolu = "/and/vitrin-sync/1.0.0"
)

// Eş keşfi: DHT'deki buluşma anahtarı ve yerel ağdaki mDNS servis etiketi.
const (
	Rendezvous  = "and-community/1.0.0"
	MDNSEtiketi = "and-community-mdns"
)
