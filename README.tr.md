# AND

<img src=".github/logo.png" alt="AND logosu" width="120" align="right">

[English](README.md) · **Türkçe**

**AND** — sunucusuz, eşten eşe (P2P) bir platform; masaüstü uygulaması, Android uygulaması ve terminal arayüzüyle.  
Hesap yok, kayıt yok, merkezi sunucu yok. Kimliğin tek bir kurtarma kodundan ibarettir.

Web sitesi: **[and-community.vercel.app](https://and-community.vercel.app/tr/)**

Instagram: **[@andcomunity.tr](https://www.instagram.com/andcomunity.tr/)** · [@andcomunity.en](https://www.instagram.com/andcomunity.en/) (İngilizce)

---

## İçindekiler

- [Genel Bakış](#genel-bakış)
- [Özellikler](#özellikler)
- [Mimari](#mimari)
- [Kurulum](#kurulum)
- [Kullanım](#kullanım)
- [Moderasyon](#moderasyon)
- [Eklenti Sistemi](#eklenti-sistemi)
- [Ekosistem](#ekosistem)
- [Yapılandırma](#yapılandırma)
- [Katkı](#katkı)
- [Güvenlik](#güvenlik)
- [Gizlilik ve kullanım koşulları](#gizlilik-ve-kullanım-koşulları)
- [Lisans](#lisans)

---

## Genel Bakış

AND, merkezi bir sunucuya ihtiyaç duymadan çalışan eşten eşe bir platformdur. Kendi masaüstü penceresinde, Android'de ya da terminalde tam ekran açılır.  
Her düğüm hem istemci hem sunucu işlevi görür; mesajlar [libp2p](https://libp2p.io/) GossipSub protokolü üzerinden yayılır, veriler yalnızca yerel SQLite veritabanında saklanır.

Kullanıcı kimliği bir BIP-39 anımsatıcısından (12 sözcük) türetilen Ed25519 anahtar çiftiyle temsil edilir. Bu anahtar çifti hem uygulama kimliği hem libp2p düğüm kimliği olarak kullanılır; tek bir kurtarma ifadesi her şeyi geri getirir.

---

## Özellikler

| Özellik | Açıklama |
|---------|----------|
| Sunucusuz | Merkezi altyapı yoktur; ağ eşler arası çalışır |
| BIP-39 kimlik | 128 bit entropi (12 kelimelik BIP-39 anımsatıcısına eşdeğer; ekranda 32 karakterlik kurtarma kodu olarak gösterilir) → Ed25519 anahtar → libp2p kimliği |
| Ed25519 imzalı içerik | Her konu, yanıt ve moderasyon kararı imzalanır |
| SQLite yerel depo | WAL modunda yüksek eşzamanlılık, şema versiyonlama |
| Forum kategorileri | Python, Rust, Go, Siber Güvenlik, Yapay Zeka ve daha fazlası |
| Kişisel site | Her kullanıcı, birbirinden bağımsız çok sayılı sayfa (slug ile adreslenen) yayınlayabileceği kendi "kişisel site"sini oluşturabilir — imzalı, GossipSub'la yayılan, geriye dönük senkronize edilen (bir sayfanın düzenlenmiş hali dahil) |
| Özel mesajlaşma | libp2p stream (`/and/dm/1.1.0`; eski sürümler `/and/dm/1.0.0`) üzerinden P2P doğrudan mesaj |
| Dosya aktarımı | Yeniden başlatılabilir parçalı aktarım (`/and/file/2.0.0`); onay isteği dialog'u |
| Moderasyon sistemi | Esnek süreli (1 saat–ömür boyu) ban/unban, devredilebilir/iptal edilebilir moderatör sertifikaları, Yönetici Paneli eklentisi + denetim geçmişi |
| Dinamik eklenti sistemi | Kendi izinleriyle çalışan bağımsız programlar ve yalıtılmış `.and` (WebAssembly/WASI) paketleri; resmi eklentiler isteğe bağlıdır, Ayarlar › Eklentiler'den tek tıkla ya da `and eklenti kur <ad>` ile kurulur (`admin`, `DeltaX`, `gazetez`, `ozel_chat`, `site`). Diğerleri Vitrin'den ya da `and eklenti kur` ile (klasör, arşiv ya da https adresi) kurulur — bkz. [EKLENTILER.md](EKLENTILER.md) |
| Otomatik güncelleme | Resmi sürümler GitHub Releases'tan, kurduğun resmi eklentilerle birlikte, yalnızca sürümün imzası doğrulanırsa arka planda güncellenir (terminalde `and guncelle` de resmi eklentileri günceller); kaynaktan derlenenler kendini hiç değiştirmez. AND açılıştan 30 saniye sonra, ardından 6 saatte bir bakar (başarısız bir denemeden 15 dakika sonra yeniden dener; indirme ancak 60 saniye hiç veri gelmezse bırakılır). Yeni sürüm AND tamamen kapanınca başlar: masaüstü uygulamasında pencereyi kapatmak onu yalnızca tepsiye gizler; güncelleme şeridindeki **Şimdi yeniden başlat** düğmesini ya da Çıkış'ı kullan |
| Masaüstü arayüzü | Varsayılan: AND kendi penceresinde açılır (Windows'ta WebView2 + sistem tepsisi, Linux'ta CGo'suz GTK3/WebKit2GTK + gömülü PTY + isteğe bağlı AppIndicator3 tepsisi, macOS'ta `AND.app` / Chromium `--app`), destekleyen eklentileri kendi bileşenleriyle çizer ve gelişmiş bildirim merkezi sunar — bkz. [Masaüstü arayüzü](#masaüstü-arayüzü) |
| Terminal arayüzü | [Bubbletea](https://github.com/charmbracelet/bubbletea) tabanlı, tam ekran TUI (`and --terminal`); AND, eklentiler ve AND Arama Motoru aynı tasarım sistemini paylaşır (`ui`) |
| Temalar | 10 yerleşik tema (Klasik, Turkuaz, Gece Moru, Kehribar, Orman, Gül, Okyanus, Gün Batımı, Lavanta, Mono), masaüstü arayüzünde özel vurgu rengi + tema eklentileri; seçilen tema eklentilere ve VS Code paneline de yansır |
| Arayüz dilleri | Türkçe (varsayılan), English, Deutsch, Español, Français, Русский; Ayarlar → Dil ya da giriş ekranında `ctrl+l` ile anında değişir — bkz. [Arayüz dili](#arayüz-dili) |
| AND ile giriş | Web siteleri "AND ile kaydol" düğmesi ekleyebilir: e-posta ya da parola olmadan, her siteye ayrı bir kimlikle ve yalnızca senin onayınla giriş — bkz. [AND ile giriş](#and-ile-giriş) |
| Discord kartı | AND açıkken Discord profilinde **İzliyor: AND** kartı görünür: bağlı AND eşi (ya da P2P ağ düğümü) sayısı, AND'ın ne zamandır açık olduğu ve web sitesine ("Uygulamayı İndir") ile GitHub'a giden düğmeler. Kart aynı bilgisayardaki Discord'a yerel olarak iletilir; ad, mesaj ya da eş kimliği gitmez. `AND_DISCORD=0` ile kapatılır |

---

## Mimari

```
cmd/
  and/              — ana uygulama giriş noktası
  andmod/           — moderasyon CLI aracı (andmod grant, ban)

Eklentiler/
  admin/            — yönetici paneli eklentisi (bağımsız binary)
  ozel_chat/        — özel mesajlaşma + dosya aktarımı eklentisi
  site/             — kişisel site oluşturma/düzenleme eklentisi
  ornek/            — API'nin çoğunu kullanan örnek eklenti
  DeltaX/           — ayrı depo; derlemek için buraya klonlanır (bkz. Kaynaktan derleme)

pluginapi/          — HERKESE AÇIK eklenti SDK'sı: eklenti HTTP API istemcisi ve sunucusu, tipler, manifest, izinler
  pluginapitest/    — eklenti testleri ve "go run . --deneme" için sahte AND
ui/                 — HERKESE AÇIK ortak tasarım sistemi: tema/palet, stiller, tam ekran sayfa iskeleti, bileşenler
pluginui/           — HERKESE AÇIK eklenti/uzak içerik için ANSI/kontrol karakteri temizliği
dil/                — HERKESE AÇIK arayüz dilleri (kataloglar, çoğul biçimler, kapsam testleri)
protokol/           — HERKESE AÇIK, arama motoru ve eklentilerle paylaşılan ağ sabitleri

internal/
  crypto/           — BIP-39 → Ed25519 kimlik, AES-GCM şifreli depolama
  network/          — libp2p düğümü, GossipSub, keşif (bilinen eşler, mDNS, DHT buluşma noktası,
                       eş değişimi), röleler, AND eşlerinin izlenmesi, ağ durumu
  forum/            — konu/yanıt yönetimi, imza doğrulama, TTL, tombstone senkronu
  chatlog/          — genel P2P sohbet kanalı (imzalı mesaj, hız sınırı, senkron)
  moderation/       — kurucu/moderatör sertifikası, esnek süreli ban/unban, denetim
                       geçmişi, ConnectionGater
  profile/          — kullanıcı profili (bio/durum/link/etiket), rol rozetleri
  site/             — çok sayfalı kişisel site (imzalı sayfa yayını/silme, kendi senkron protokolü)
  peersync/         — geçmiş senkronizasyonunun zamanlaması: hangi eşle, ne zaman (bkz. aşağıda)
  storage/          — SQLite WAL, şema versiyonlama
  pluginmgr/        — eklenti keşfi, başlatma, dışarıdan eklenti kurulumu ve bütünlük denetimi
  eklentisablon/    — "and eklenti yeni"nin kurduğu proje şablonu
  dmmgr/            — libp2p DM stream handler + ozel_chat'e long-poll proxy
  filemgr/          — parçalı dosya gönderme/alma; onay (consent) mekanizması
  githubverify/     — GitHub OAuth Device Flow ile hesap doğrulama
  bbcode/           — forum gövdesi için basit BBCode → terminal render
  tui/              — Bubbletea TUI (menü, yerleşik forum, profil, moderasyon, ayarlar)
  updater/          — GitHub Releases kontrolü ve uygulama güncelleme
```

### Veri akışı — forum konusu

```
Kullanıcı → Yeni konu (masaüstü/mobil arayüz veya terminalde n tuşu)
                ↓  yerleşik Forum
            AND → Forum.CreatePost()
                ↓  Ed25519 imzala
            GossipSub yayını (libp2p)
                ↓
        Tüm peer'lar → imza doğrula → SQLite
```

### Veri akışı — özel mesaj (DM)

```
and-plugin-ozel_chat  →  POST /api/v1/dm/send  →  AND (dmmgr.Broker)
                                                         ↓  libp2p stream
                                                     Hedef peer

Hedef peer  →  /and/dm/1.0.0 stream handler  →  dmmgr.Broker.Deliver()
                                                         ↓  şifreli geçmiş + long-poll
                                              and-plugin-ozel_chat (görünür)
```

AND, gelen ve giden özel mesajları bu bilgisayarda şifreli saklar (`dm_gecmis.bin`) ve
`GET /api/v1/dm/history` ile verir. Böylece Özel Chat kapalıyken gelen bir mesaj kaybolmaz;
ekran açıldığında konuşma listesinde okunmamış olarak görünür. İnsanlar arası mesajlardan en
fazla 500, eklentilerin makine mesajlarından (ör. DeltaX'in `AND-PROJEAG/…` grup protokolü;
bkz. `protokol.MakineIletisiMi`) ayrıca en fazla 300 tutulur; makine mesajları okunmamış
sayısına katılmaz ve Özel Chat'te görünmez.

### Veri akışı — dosya aktarımı

```
Gönderen: and-plugin-ozel_chat  →  POST /api/v1/file/send  →  AND (filemgr.Broker)
                                                                      ↓  /and/file/2.0.0 stream
                                                                  Hedef peer

Hedef peer  →  /and/file/2.0.0 stream handler  →  consent isteği bekle (30 sn)
                       ↓  GET /api/v1/file/consent-poll (long-poll)
               and-plugin-ozel_chat → dialog göster → POST /api/v1/file/consent
                       ↓  kabul edilirse
               Parçalı aktarım → disk → GET /api/v1/file/poll ile bildirim
```

- Gönderim ancak alıcı dosyayı diske yazınca başarılı sayılır.
- Kesilen aktarım, dosya değişmediyse kaldığı yerden sürer. Yarım aktarımlar `dosyalar/.yarim` altında
  bekler ve 14 gün ilerlemezse silinir.
- Röleler bir bağlantıdan az miktarda veri geçirir (varsayılan 128 KiB). Daha büyük bir dosya doğrudan
  bağlantı ister: AND bunu kurmayı dener, kuramazsa alıcıya sormadan durumu bildirir.

### Geçmiş senkronizasyonu

GossipSub yalnızca o an bağlı olanlara ulaşır. Çevrimdışıyken yayınlanan konuları, sohbet
mesajlarını ve site sayfalarını AND, eşlerle ayrıca konuştuğu senkron protokolleriyle
(`/and/sync/1.0.0`, `/and/chatsync/1.0.0`, `/and/sitesync/1.0.0`) geriye dönük toplar.
Ne zaman ve kimle senkron yapılacağına `internal/peersync` karar verir:

| Durum | Davranış |
|---|---|
| Yeni bir eş bağlandı | Kısa bir beklemeden sonra (identify protokolleri öğrensin diye) senkron yapılır |
| Eş AND protokolünü konuşmuyor | Atlanır. Bağlı eşlerin çoğu genel IPFS/DHT düğümüdür; onlarla akış açmak boşa gider |
| Eş kopup yeniden bağlandı | Son başarılı senkrondan 2 dakika geçtiyse tekrar senkron yapılır (aradaki içerik gelir) |
| Senkron başarısız oldu | 1 dakika sonra yeniden denenir |
| Her 10 dakikada bir | Bağlı AND eşlerinden en uzun süredir senkronlanmamış 3'üyle senkron yapılır; bağlantı hiç kopmasa da kaybolan gossip mesajları zamanla gelir |

Aynı anda en fazla 4 senkron çalışır ve aynı eşle iki senkron asla eşzamanlı açılmaz. Açılışta
yüzlerce eş birden bağlansa da yüzlerce akış birden açılmaz. Ana menünün üst bölümü kaç
bağlı eşin AND düğümü olduğunu ve son senkronun ne zaman yapıldığını gösterir.

### Ağ: öteki düğümleri bulmak ve onlara ulaşmak

AND'ın sunucusu yoktur. Bir düğüm öteki AND düğümlerini dört yoldan, hepsi aynı anda çalışarak bulur:

| Kaynak | Nasıl çalışır |
|---|---|
| Bilinen eşler | Daha önce bağlandığın AND düğümleri `bilinen_esler.json`'da tutulur (yalnızca AND konuştuğu doğrulanan düğümler; en çok 256; 30 gün görülmeyen silinir). AND açılınca DHT'yi beklemeden önce bunları çevirir; hiç AND eşi yokken, internetteki DHT'ye ulaşılamasa da, onları denemeyi sürdürür |
| Yerel ağ | Aynı ağdaki düğümler birbirini mDNS ile bulur |
| Buluşma noktası | Her düğüm genel libp2p DHT'sinde AND'ın anahtarı altında kendini duyurur ve orada arar. Arama, DHT ilk eşlerini tanır tanımaz başlar ve duyurunun bitmesini beklemez; hiç AND eşin yokken sık (yalnızsan 30 sn'den 5 dk'ya kadar katlanarak), yeterince eşin varken seyrek yapılır. Duyuru 15 dakikada bir, açık ya da röle adreslerin değişince de hemen yenilenir |
| Eş değişimi (`/and/pex/1.0.0`) | Her AND düğümü, kendisine bağlananlara bağlı olduğu öteki AND düğümlerini söyler. Tek bir AND düğümüne ulaşmak, DHT olmadan ötekileri bulmaya yeter. Her adres, anlattığı düğümün kendi imzaladığı kayıtla gelir: kimse başka düğümler adına adres uyduramaz; özel ağ adresleri yalnızca aynı özel ağdaki bir eşten kabul edilir |

Evlerdeki bilgisayarların çoğu NAT arkasındadır ve internetten doğrudan ulaşılamaz. AND bunu üç adımda
çözer:

- **Sabit port.** AND ilk açılışta bir port seçer ve onu korur (`ag.json`; `AND_PORT` ortam değişkeni
  onu geçersiz kılar, `AND_PORT=0` rastgele demektir). Bu portu (TCP ve UDP) modeminde bilgisayarına
  yönlendirirsen öteki düğümler sana doğrudan bağlanabilir.
- **Röleler.** NAT arkasındaki düğüm, bağlı olduğu eşlerden seçilen iki rölede yer ayırtır; röle
  hizmeti sunan her genel libp2p düğümü olabilir, önce AND düğümleri denenir. Öteki düğümler ona röle
  üzerinden ulaşır. Bu sürümden önce yalnızca AND düğümleri röle adayıydı: internetten doğrudan
  erişilebilen bir AND düğümü olmayan küçük bir ağda, NAT arkasındaki hiç kimseye ulaşılamıyordu.
- **Delik açma.** Röle üzerindeki bağlantıdan iki taraf doğrudan bir bağlantı açmayı dener. Bu
  başarısız olursa (simetrik NAT, mobil ağlarda yaygın) yalnızca sınırlı röle bağlantısı kalır:
  birkaç dakika sürer ve az veri taşır; forum ve sohbet geçmişi bundan akmaz ama özel mesajlar (küçük
  ve uçtan uca şifreli) gider.

AND düğümleri bağlantı yöneticisinde etiketlenir: bağlantı sınırı aşılınca önce genel DHT düğümleri
düşürülür. **Ayarlar → Ağ** bunların hepsini gösterir: sana ulaşılıp ulaşılamadığı, NAT türün, port,
röleler, bağlı her AND düğümü (adres, taşıyıcı, gecikme, sürüm) ve keşfin en son ne zaman çalıştığı.

### Dayanıklılık

AND ağdan gelen her şeyi güvenilmez kabul eder ve tek bir hatanın bütün düğümü düşürmemesine
çalışır:

| Önlem | Ne sağlar |
|---|---|
| Atomik dosya yazımı (`internal/dosya`) | `identity.dat`, yasaklar, moderasyon geçmişi, eklenti izinleri, tema ve DM geçmişi önce geçici dosyaya yazılır, diske işlenir, sonra yerine taşınır. Yazma sırasında çökme ya da elektrik kesilmesi eski dosyayı bozmaz; yarım kalan geçici dosyalar açılışta silinir |
| Panik koruması (`internal/guvenli`) | Bir gossip iletisini ya da eşin açtığı akışı işleyen kodda beklenmedik bir hata yalnızca o girdiyi düşürür (yığın izi `and.log`'a yazılır); düğüm çalışmaya devam eder. Arka plan döngülerinden biri durursa arayüz düzgün kapanır ve hata gösterilir — terminal bozuk kalmaz |
| Fuzz testleri | Forum, sohbet, profil, site ve moderasyon iletileri ile dosya aktarımı çerçeveleri bozuk, rastgele ve saldırganın kendi anahtarıyla geçerli imzalanmış uç değerlerle denenir (`go test -fuzz`) |
| SQLite ayarları | `busy_timeout` (5 sn), WAL ve `synchronous=NORMAL` her bağlantıda uygulanır; dosyayı aynı anda kullanan başka bir süreç (ör. `andmod`) hemen "database is locked" almaz. Kapanışta önce arka plan işleri durur, sonra veritabanı kapatılır |
| Yeniden bağlanma | Uykudan uyanma ya da ağ değişikliğiyle bütün eşler düşerse bootstrap düğümlerine ve bilinen AND eşlerine 15 sn içinde, sonuçsuz kaldıkça katlanan aralıklarla (en çok 5 dk) yeniden bağlanılır; bağlantı gelince ya da son AND eşi ayrılınca beklemeden aranır. Giden kutusunda bekleyen özel mesajlar için alıcı 2 dakikada bir bilinen adresinden çevrilir; alıcının kendiliğinden bağlanması beklenmez |
| Günlük sınırı | `and.log` çalışırken de 5 MB'ta `and.log.1`'e döner; gürültülü bir kütüphane diski dolduramaz |
| Tek AND, tek veri dizini | Veri dizinini aynı anda yalnızca bir AND kullanabilir (`and.kilit`, işletim sistemi kilidi; çökmede kendiliğinden bırakılır). İki AND aynı dosyalara yazıp birbirinin DM geçmişini, giden kutusunu ya da yasak listelerini ezemez; güncellemeden sonra yeniden başlayan sürüm eskisinin kapanmasını bekler |
| Veritabanı yedeği ve kurtarma | `forum.db`'nin günde bir yedeği `yedek/` dizinine alınır (en yeni üçü, en çok 3 gün); var olan bir veritabanı yükseltilmeden önce de yedeklenir (en çok 7 gün). Migrasyonların her adımı kendi işleminde uygulanır. Açılışta `PRAGMA quick_check` çalışır: dosya bozuksa AND yine açılır: bozuk dosya silinmeden kenara alınır, en yeni sağlam yedek geri yüklenir, bozuk dosyadan okunabilen kayıtlar aktarılır ve ana ekranda bildirilir |
| Okunamayan dosyalar ezilmez | Çözülemeyen bir durum dosyası (moderasyon geçmişi, verilen moderatörlükler, yasaklar, eklenti ayarları, DM geçmişi, yanıt taslakları) boş başlanıp bir sonraki kayıtta ezilmek yerine `<dosya>.bozuk-<tarih>` olarak kenara alınır |
| Yazı taslakları | Forumda yazılan yanıt esc, ctrl+c, gönderim hatası ya da AND'ın kapanmasıyla kaybolmaz: konu başına taslak olarak saklanır (`yanit_taslaklari.json`) ve `r` ile geri gelir; yalnızca başarılı gönderim siler. Sohbette gönderilemeyen mesaj kutuda kalır |

---

## Kurulum

### Hazır sürümden

[Releases](https://github.com/AND-community/AND/releases) sayfasındaki her sürümde hazır kurulum paketleri ve arşivler bulunur:

- **Windows:** tek tıkla kurulum dosyası `AND-<sürüm>-windows-amd64-kurulum.exe` (Başlat Menüsü/Masaüstü kısayolu, sistem tepsisi ve Ayarlar'dan kaldırma) ya da taşınabilir `AND-<sürüm>-windows-amd64.zip`
- **Linux:** `.deb` paketleri (`AND-<sürüm>-linux-amd64.deb`, `AND-<sürüm>-linux-arm64.deb`), taşınabilir `.tar.gz` arşivleri veya tek komutla kurulum/güncelleme: `wget -qO- https://and-community.vercel.app/kur.sh | sh`
- **macOS:** `AND-<sürüm>-darwin-arm64.tar.gz` / `amd64.tar.gz` (`AND.app` içinde)
- **Mobil:** `AND-android.apk` (Android) ve imzasız `AND-ios-unsigned.ipa` (iOS, AltStore/SideStore/Sideloadly/Xcode ile)

Taşınabilir arşivi herhangi bir yere açıp `and`'ı (Windows'ta `and.exe`) çalıştırabilirsin; moderasyon aracı `andmod` da yanındadır. Arşivde eklenti yoktur: istediklerini **Ayarlar › Eklentiler › Resmi eklentiler** bölümünden ya da `and eklenti kur <ad>` ile kur (`admin`, `DeltaX`, `gazetez`, `ozel_chat`, `site`). AND eklentinin bu bilgisayar için derlenmiş hâlini kendi sürümünün yayınından indirir, imzalı `SHA256SUMS.txt`'ye karşı doğrular ve `and`'ın yanındaki `Eklentiler/<ad>/` klasörüne koyar; Linux'ta `.deb` gibi salt-okunur sistem kurulumlarında (`/usr/bin/and`) otomatik olarak `~/.local/share/and/` kullanıcı katmanını kullanır. İndirdiğin dosyayı sürümün `SHA256SUMS.txt`'sine, o dosyanın imzasını (`SHA256SUMS.txt.sig`) da [SECURITY.md](SECURITY.md)'deki genel anahtara karşı denetleyebilirsin. Hazır bir sürüm kendini ve kurduğun resmi eklentileri otomatik olarak güncel tutar.

> [!NOTE]
> **Windows SmartScreen uyarısı:** AND, ücretli EV/OV kod imzalama sertifikası olmayan bağımsız ve açık kaynaklı bir proje olduğu için kurulum `.exe` dosyasını açarken Windows *"Windows bilgisayarınızı korudu"* uyarısı gösterebilir. Kurulumu sürdürmek için **Ek bilgi → Yine de çalıştır** adımlarını izleyebilir; istersen dosyanın bütünlüğünü yukarıdaki `SHA256SUMS.txt` ve `SHA256SUMS.txt.sig` dosyalarıyla [SECURITY.md](SECURITY.md)'deki anahtara karşı doğrulayabilirsin.

### Gereksinimler

Kaynaktan derlemek için gerekenler:

- Go 1.26.4 veya üzeri (Go 1.21 ve sonrası, `go.mod`'daki araç zinciri sürümünü gerekirse kendisi indirir)
- Windows, Linux veya macOS (amd64 / arm64)

### Kaynaktan derleme

```bash
git clone https://github.com/AND-community/AND.git
cd AND

# Ana binary ve yönetim aracı
go build -o and     ./cmd/and
go build -o andmod  ./cmd/andmod

# Eklentiler: her biri kendi klasörüne, plugin.json'ın yanına and-plugin-<ad>
# olarak derlenir (<ad>, plugin.json'daki "name" alanıdır)
go build -o Eklentiler/admin/and-plugin-admin          ./Eklentiler/admin
go build -o Eklentiler/ozel_chat/and-plugin-ozel_chat  ./Eklentiler/ozel_chat
go build -o Eklentiler/site/and-plugin-site            ./Eklentiler/site

# DeltaX ayrı bir depodur; önce Eklentiler/ altına klonla
git clone https://github.com/AND-community/DeltaX.git   Eklentiler/DeltaX
go build -o Eklentiler/DeltaX/and-plugin-DeltaX    ./Eklentiler/DeltaX
```

Windows'ta her binary adına `.exe` uzantısı ekle. Forum doğrudan AND'a gömülüdür (masaüstü, mobil ve terminal); ayrı eklenti gerekmez.

### ldflags — versiyon ve repo bilgisi

Otomatik güncelleme yalnızca sürüm imzalama anahtarı (`UpdateSigningKeyHex`) gömülü derlemelerde çalışır;
her güncelleme, sürümün özet dosyasının imzası doğrulandıktan sonra uygulanır. Anahtarı gömülü olmayan,
kaynaktan derlenmiş bir derleme (ör. `calistir.bat`) güncelleme aramaz ve kendini hiç değiştirmez.
`calistir.bat` sürümü `git describe`'tan alır (ör. `v1.1.2-2-gb689759-dirty`: v1.1.2'den iki commit sonrası,
kaydedilmemiş değişikliklerle); böylece hangi kodun çalıştığı görünür. Sürüm
iş akışı anahtarı `.github/update-signing-pubkey.hex`'ten alıp sürüm numarasıyla birlikte gömer. Aynı tür
bir derlemeyi elle yapmak için (`GitHubRepo` verilmezse `AND-community/AND` kullanılır;
`github.com/lucian95511/and` Go modülünün yoludur, depo adı değildir):

```bash
go build \
  -ldflags "-X github.com/lucian95511/and/internal/updater.Version=v1.0.0 \
            -X github.com/lucian95511/and/internal/updater.GitHubRepo=AND-community/AND \
            -X github.com/lucian95511/and/internal/updater.UpdateSigningKeyHex=$(cat .github/update-signing-pubkey.hex)" \
  -o and ./cmd/and
```

### Kurucu anahtarı

AND ağının tek bir kurucusu vardır. Kurucunun Ed25519 public key'i kaynak koda
(`internal/moderation`) gömülüdür; bu yüzden her derlemede bulunur: hazır
sürümlerde, Android uygulamasında ve kaynaktan derlenenlerde. Bu ağda yalnızca
kurucunun kimliği kurucudur. `founder.key` dosyası gömülü anahtarın bir
kopyasıdır; farklıysa düzeltilir.

Kurucu, moderatörleri masaüstü uygulamasından atar: forumda birinin adına
tıklayıp **Moderatör yap** (ya da **Moderatörlüğü al**) seçer. Sertifika
kurucu tarafından imzalanır ve ağda yayımlanır; kişiye kendiliğinden ulaşır.
Kurucu ve moderatörler her konuda ve yanıtta bir **Sil** düğmesi görür. Silme
imzalıdır ve bütün cihazlara yayılır. Moderatörler kurucunun yazdıklarını
silemez.

Kendi kurucunla ayrı bir ağ kurmak istersen kendi public key'ini göm:

```bash
# Public key'ini öğren
./andmod pubkey

# Binary'yi kurucu public key'inle derle
go build \
  -ldflags "-X github.com/lucian95511/and/internal/moderation.FounderPubKeyHex=<64-karakter-hex>" \
  -o and ./cmd/and
```

### GitHub hesap doğrulamasını etkinleştirmek

Ayarlar'daki "GitHub hesabını doğrula" (v) özelliği, GitHub'ın OAuth Device
Flow'unu kullanır ve bir Client ID gerektirir:

1. https://github.com/settings/developers → **New OAuth App**.
2. Authorization callback URL alanına herhangi bir değer yazılabilir (Device
   Flow bunu kullanmaz), ör. `https://example.com`.
3. Uygulama ayarlarında **Enable Device Flow**'u işaretle.
4. Oluşan **Client ID**'yi al (Client Secret'a ihtiyaç YOK — Device Flow
   secret gerektirmeyen "public client" akışıdır).

```bash
go build \
  -ldflags "-X github.com/lucian95511/and/internal/githubverify.ClientID=<client-id>" \
  -o and ./cmd/and
```

Client ID ayarlanmazsa özellik sessizce devre dışı kalmaz — kullanıcı "v"ye
bastığında açık bir hata gösterilir ("ClientID yapılandırılmamış").

---

## Kullanım

### Dizin yapısı (çalıştırma)

Eklentiler `and`'ın yanındaki `Eklentiler/` klasöründe, her biri kendi klasöründe durur:

```
/herhangi/bir/dizin/
  and[.exe]
  andmod[.exe]
  Eklentiler/
    admin/      plugin.json  and-plugin-admin[.exe]
    ozel_chat/  plugin.json  and-plugin-ozel_chat[.exe]
    …
```

AND başlangıçta kendi binary'sinin yanındaki `Eklentiler/*/` klasörlerinde `plugin.json` ile
`and-plugin-<ad>` çiftini bulur (`<ad>`, plugin.json'daki `name` alanı). `and`'ın yanına
doğrudan konan bir `and-plugin-*` binary'si yalnızca yanında aynı adlı bir manifest varsa
(`and-plugin-x.json`) yüklenir; manifesti olmayan bir dosya güvenlik gereği hiç çalıştırılmaz.
Ayarlar › Eklentiler'den ya da `and eklenti kur <ad>` ile kurulan resmi eklentiler bu `Eklentiler/`
klasörüne, `and eklenti kur` ile kurduğun diğer eklentiler ise veri dizinindeki `eklentiler/`
klasörüne gider (bkz. [Eklenti kurmak](#eklenti-kurmak)).

### İlk çalıştırma

```bash
./and
```

İlk açılışta yeni kimlik oluşturulur:

1. Bir takma ad seç (görünüm amaçlıdır; imzaları etkilemez)
2. Kimliğini korumak için güçlü bir parola gir
3. **Kurtarma kodunu güvenli bir yere yaz** (`XXXXXXXX-XXXXXXXX-XXXXXXXX-XXXXXXXX`, 32 karakter) — parolanı unutursan ya da başka bir bilgisayara geçersen kimliğini geri getirmenin tek yolu budur. Kod, yazdığını doğrulamak için bir kez daha sorulur

Sonraki açılışlarda yalnızca parolanı girmen yeterlidir.  
Parolanı unuttuysan ya da başka bir bilgisayara geçtiysen giriş ekranında `ctrl+r` ile kurtarma kodunu
yaz (tire ve boşluk önemsiz; eski sürümlerin 12 kelimelik kodu da olur): kimliğin geri üretilir ve yeni
bir parolayla (istersen diğer cihazındaki parolayla) kaydedilir; görünen ad sorulmaz (bkz. [Hesap güvenliği](#hesap-güvenliği)). Şifresi unutulan eski kimlik dosyası silinmez, `identity.dat.eski-<tarih>` olarak
kenara alınır. Kodun sağlama toplamı olmadığından yanlış yazılmış bir hane başka bir kimlik üretir; AND bu
cihazda son açılan kimliği (`kimlik_ozeti.json`) hatırlar ve kod ondan farklı bir kimlik üretirse uyarır.  
Kimlik dosyası: `%APPDATA%\and\identity.dat` (Linux: `~/.config/and/identity.dat`, macOS:
`~/Library/Application Support/and/identity.dat`)

Kimlik hazır olunca AND, [Gizlilik Bildirimi](GIZLILIK.md) ile
[Kullanım Koşulları](KULLANIM_KOSULLARI.md)'nın özetini bir kez onaya sunar. Onay veri dizinindeki
`kurallar_onayi.json`'a yazılır; metinlerde kullanıcıyı etkileyen bir değişiklik olunca (sürüm
numarası artınca) bir sonraki açılışta yeniden sorulur. Kurallar küçük bir terminalde ekrana
sığmıyorsa kabul, metnin sonuna kadar kaydırıldıktan sonra geçerli olur.

### Komut satırı

Bayrak verilmezse AND kendi penceresinde, masaüstü arayüzüyle açılır (bkz. [Masaüstü
arayüzü](#masaüstü-arayüzü)); tam ekran terminal arayüzü `and --terminal` ile açılır. SSH
oturumunda ya da ekranı olmayan bir Linux'ta AND kendiliğinden terminal arayüzünü seçer;
`AND_ARAYUZ=terminal` ya da `AND_ARAYUZ=masaustu` bu seçimi kalıcı olarak değiştirir. Şu bayraklar
arayüzü açmadan yanıt verir ve seçili arayüz diline uyar:

| Bayrak | Ne yazar |
|---|---|
| `-v`, `--version` | Sürüm, Go sürümü ve platform, telif bildirimi, lisans ve kaynak kodu adresi |
| `--lisans`, `--license` | AND'ın lisansının (GNU AGPL-3.0) tam metni |
| `--ucuncu-taraf`, `--third-party` | AND'a giren üçüncü taraf bileşenlerin lisans bildirimleri |
| `-h`, `--help` | Bayrakların listesi |
| `--terminal`, `--tui` | Arayüzü açar, ama kendi penceresi yerine tam ekran terminalde |
| `--masaustu`, `--desktop` | Masaüstü arayüzünü açar (varsayılan; SSH'ta bile) |
| `--giris <bağlantı>` | Bir web sitesinin `and://` giriş bağlantısını açar (tarayıcı kullanır; AND zaten açıksa bağlantıyı ona iletip çıkar) |
| `eklenti …` / `plugin …` | Eklenti komutları: `liste`, `kur`, `kaldir`, `dogrula`, `yeni` (bkz. [Eklenti kurmak](#eklenti-kurmak)); `and eklenti yardim` hepsini listeler |

Hata bildirirken `and --version` çıktısını ekle.

Giriş ekranında `ctrl+l` (ya da `F2`) arayüz dilini değiştirir; seçim kaydedilir ve sonraki
açılışlarda da kullanılır (bkz. [Arayüz dili](#arayüz-dili)). `ctrl+r` kurtarma koduyla kimliği geri yükler
(bkz. [İlk çalıştırma](#i̇lk-çalıştırma)).

### Masaüstü arayüzü

AND varsayılan olarak terminal yerine kendi penceresinde, fareyle kullanılan bir arayüzle açılır.
`and.exe`'ye çift tıklayınca açılan boş konsol penceresi hemen gizlenir; hiç görünmemesi için
Windows kurulum paketindeki `and-masaustu.exe` kullanılabilir. Çekirdek aynıdır: kimlik, ağ, forum,
profil, temalar, dil ve eklentiler iki arayüzde de aynı veri dizinini kullanır; birinde
yapılan değişiklik ötekinde de görünür. Aynı veri dizininde aynı anda yalnızca bir AND açık olabilir.

- **Ekranlar:** giriş, kayıt (kurtarma kodu ve doğrulamasıyla), kurtarma koduyla geri yükleme,
  diğer cihazdaki hesabı alma (bkz. [Hesabı başka bir cihaza almak](#hesabı-başka-bir-cihaza-almak)),
  kurallar onayı, sisteme gömülü **Forum** (kategoriler, arama, konu ve yanıtlar, `[code]` blokları,
  yeni konu, taslaklar, kendi konusunu silme, yazar profilleri), **Bildirimler** (süreli Rahatsız Etme,
  uygulama içi/sistem bildirim sesi kontrolü, canlı arama, tarih gruplama ve masaüstü bildirimleri),
  Ayarlar (profil, hesap, görünüm, dil, eklentiler, web siteleriyle giriş, ağ ve sistem tepsisi ayarları),
  AND hakkında ve eklentiler. Ctrl+K hızlı erişim paleti her ekrana, kategoriye, eklentiye ve konuya
  atlar.
- **Eklentiler** AND'ın penceresinin içinde çalışır; kenar çubuğunda kategorilerine göre
  gruplanır. Manifestinde `"ui"` bildiren bir eklenti (Özel Chat, Site, Yönetici Paneli, Gazetez ve
  DeltaX öyle) ekranlarını AND'a gönderir; AND onları denetleyip kendi bileşenleriyle çizer, böylece
  her sistemde uygulamanın geri kalanı gibi görünürler. Taşınabilir `.and` (WebAssembly/WASI) eklentileri
  tüm platformlarda yalıtılmış sanal alanda çalışır. Öteki eklentiler terminal programlarıdır:
  Windows'ta (ConPTY) ve Linux'ta (saf Go PTY) pencerenin içindeki gömülü terminalde çalışırlar;
  macOS'ta terminal arayüzünden açılırlar. "Ayrı pencerede aç" çalışan bir
  eklentiyi kendi terminal penceresine taşır. İzinleri onaylanmış açık eklentiler AND'la birlikte
  başlar; çalışan eklentinin yanında yeşil bir nokta durur. İzin onayı terminal arayüzündekiyle
  aynıdır (bkz. [EKLENTILER.md](EKLENTILER.md)).
- **Pencere:** Windows'ta AND'ın kendi penceresi, Windows 10/11 ile gelen WebView2 bileşeniyle
  açılır (C derleyicisi gerekmez) ve `X` ile kapatıldığında varsayılan olarak sistem tepsisinde
  arka planda çalışmayı sürdürür (**Ayarlar › Sistem**'den kapatılabilir). Linux'ta CGo gerektirmeyen
  yerli GTK3/WebKit2GTK penceresi açılır (koyu tema, minimum `860×560` boyut, dış `http`/`https`
  bağlantılarını sistem tarayıcısında açma, tek örnek pencere odaklama ve `AppIndicator3` kuruluysa
  sistem tepsisi; yoksa yalıtılmış Chromium `--app` penceresi ya da varsayılan tarayıcı kullanılır).
  macOS'ta (`AND.app`) kurulu Chromium `--app` penceresi ya da varsayılan tarayıcı açılır.
- **Güvenlik:** Arayüzü yalnızca `127.0.0.1`'de, rastgele bir portta dinleyen yerel bir sunucu
  sunar. Pencere tek kullanımlık bir açılış koduyla oturum çerezi alır; çerezsiz, başka bir
  Host'tan ya da başka bir siteden gelen istekler reddedilir. Sayfalar sıkı bir içerik güvenliği
  politikasıyla sunulur ve ağdan gelen içerik hiçbir zaman HTML olarak işlenmez.
- Masaüstünde konsol olmadığından günlükler veri dizinindeki `and.log`'a yazılır.

### Hesabı başka bir cihaza almak

Aynı Wi-Fi'daki iki cihaz arasında (ör. bilgisayardan telefona) hesap, kurtarma kodu yazmadan
taşınabilir:

1. Hesabın olduğu cihazda **Ayarlar › Hesap › Cihaz ekle**'yi aç ve şifreni doğrula. AND 5
   dakika boyunca aynı ağdan bağlantı bekler ve adresini gösterir.
2. Yeni cihazda giriş ya da kayıt ekranında **"Diğer cihazımdaki hesapla gir"**e dokun. Aynı
   ağdaki cihazlar kendiliğinden bulunur; bulunamazsa gösterilen adres elle yazılır.
3. İki ekranda aynı 6 haneli kod görünür. Kodlar aynıysa ilk cihazda **Onayla**'ya dokun;
   farklıysa (ya da isteği sen başlatmadıysan) reddet.
4. Yeni cihazda diğer cihazdaki şifreni yaz ve seç: **aynı şifreyi kullan** ya da **bu cihaz
   için yeni şifre belirle** (diğer cihazdaki şifre değişmez). Görünen ad da gelir, sorulmaz.

Bağlantı X25519 anahtar değişimi ve AES-256-GCM ile şifrelenir. 6 haneli kod iki tarafın
anahtarlarından türetilir; araya giren biri iki ekranda farklı kod üretir, ve istemci kendi
anahtarını önceden taahhüt ettiğinden kod deneme yanılmayla eşlenemez. Aktarılan şey şifreli
kimlik dosyasıdır; şifre ağdan geçmez ve yeni cihazda çözülür. Oturum tek bekleyen istek, en çok
3 bağlantı ve 5 dakikayla sınırlıdır; reddedilen ya da tamamlanan bağlama kapanır. Keşif UDP
41740 portunu, aktarım rastgele bir TCP portunu kullanır. Yeni cihazda bir kimlik dosyası varsa
silinmez, yanına yedek olarak alınır. Terminal arayüzünde bu ekranlar yoktur (orada Ayarlar ›
Hesap bağlı cihazları gösterir ve masaüstü arayüzüne yönlendirir).

**Hesabı aynı anda birden çok cihazda kullanmak:** ağda cihazların aynı eştir, çünkü Peer ID
hesap anahtarından türer. Bu yüzden başka bir AND özel mesajı cihazlarından bağlı olduğu her
birine gönderir (`/and/dm/1.1.0`; iki kez ulaşan mesajın cihaz bir kopyasını tutar), dosyayı
ise cihazlarından onu ilk kabul edene, ör. DeltaX'in açık olduğu cihaza. Mesaj gönderildiğinde
kapalı olan cihaz onu sonradan almaz: cihazların arasında (aynı ağda) yalnızca forum eşitlenir,
özel mesajlar eşitlenmez. Eski bir AND cihazlarından yalnızca birine, genellikle en son bağlanana
gönderir.

**Eklenti verisi kendi cihazların arasında:** eklentiler kendi verilerini aynı ağdaki öbür
cihazlarındaki aynı eklentiye aktarabilir (eklenti API 6, `/api/v1/devices*`). AND'ın kendi cihaz
kanalı (and-cihaz-v1) yerel keşifte (UDP 41739) duyurulan rastgele bir TCP portunu dinler. Hiçbir
şey gönderilmeden önce iki cihaz, her bağlantıda yeniden kurulan X25519 + AES-256-GCM kanalına ve
rollerine bağlı Ed25519 imzalarıyla aynı hesap anahtarını taşıdıklarını kanıtlar; bir ilan tek
başına hiçbir cihazı listeye sokmaz. Her eklenti yalnızca öbür cihazdaki aynı eklentiye ulaşır.

### Hesap güvenliği

- **Güçlü şifre:** yeni bir şifre (kayıt, geri yüklemede yeni şifre, şifre değiştirme, Cihaz ekle'de
  ayrı şifre) en az 8 karakter ve en az "orta" güçte olmalı. Çok yaygın şifreler (harf yerine rakam ya
  da simge konmuş biçimleri de), klavye ve alfabe dizileri, tekrarlar ve görünen adı içeren
  şifreler reddedilir.
- **Deneme bekletmesi:** kilit açma, şifre değiştirme, kurtarma kodunu gösterme ve Cihaz ekle'de
  ilk 3 yanlış denemeden sonra bekleme 30 saniyeden başlayıp her yanlışta ikiye katlanır (en çok
  15 dakika); düğme geri sayım gösterir. Sayaç veri dizinindeki `giris_denemeleri.json`'dadır:
  AND yeniden başlatılınca sıfırlanmaz, doğru şifreyle sıfırlanır. Masaüstü ve terminal arayüzü
  aynı sayacı kullanır.
- **Şifre değiştirme:** Ayarlar › Hesap'ta (iki arayüzde de). Şifre yalnızca bu cihazdaki
  kimlik dosyasını korur; diğer cihazlardaki şifreler değişmez.
- **Bağlı cihazlar:** Ayarlar › Hesap, hesabın verildiği ve alındığı cihazları listeler
  (`cihazlar.json`). Listeden kaldırmak o cihazdaki hesabı kapatmaz.
- **Geri yüklemede ad ve şifre diğer cihazdan:** kurtarma kodu yalnızca anahtarı üretir; ad ve
  diğer cihazdaki şifre oradaki kimlik dosyasındadır. Kod kabul edilince AND, aynı ağda bu
  hesabın açık olduğu cihazı (ör. bilgisayarındaki AND) arka planda arar ve oradan kimlik
  dosyasını (şifreli hâliyle) ve adı alır; onay sorulmaz. Ekranda "Adın ve hesabın … cihazından
  alındı" yazar; ad hiçbir zaman "adsız" kalmaz.
  - Arama UDP 41741'den yalnızca bu hesabın genel anahtarından türetilen bir etiketle yapılır;
    etiketi tanıyan cihaz yanıt verir. Aktarım [eşleme](#hesabı-başka-bir-cihaza-almak) ile aynı
    şifreli kanaldan (and-kimlik-v1) gider ve iki taraf, kanala bağlı birer Ed25519 imzasıyla
    aynı hesabın anahtarını taşıdığını kanıtlar: kurtarma kodu olmayan biri dosyayı alamaz,
    sahte bir cihaz da kendini o hesap gibi gösteremez. Dosya ağda yine şifrenle şifreli kalır.
  - Aranırken şifre sorulmaz. Diğer cihaz bulunamazsa (kapalı, eski sürüm ya da başka ağda)
    şifre yerine bir uyarı çıkar: neyin kontrol edileceği (AND açık mı, aynı Wi-Fi mı, güncel
    mi, güvenlik duvarı) ve **Yeniden ara**. Bilgisayar elinde değilse (ör. kayboldu) **Bilgisayar
    olmadan devam et** ile şifre adımına geçilir; o zaman ad bu cihazda daha önce açılan kimliğin
    özetinden ya da AND açılınca ağdaki kendi konu ve yanıtlarından öğrenilir ve bir sonraki
    kilit açmada kimlik dosyasına yazılır.
- **Geri yüklemede şifre seçimi:** kurtarma koduyla geri yüklerken (masaüstü, mobil ve terminal
  arayüzünde) iki seçenek vardır:
  - **İki cihazda aynı şifre:** diğer cihazda AND'ı açtığın şifreyi yazarsın. Diğer cihaz
    bulunduysa şifre oradan gelen kimlik dosyasıyla denetlenir: yanlışı kabul edilmez (yanlış
    denemeler giriş ekranındaki bekletme sayacına sayılır), tekrarı sorulmaz ve bu cihaz
    "Bağlı cihazlar"a eklenir. Bulunamadıysa şifre denetlenemez; güç kuralı gelmeden belirlenmiş
    olabileceğinden yalnızca en az 8 karakter ve tekrarının aynı olması aranır.
  - **İki cihazda farklı şifre:** bu cihaz için yukarıdaki güç kuralına uyan yeni bir şifre
    belirlersin; diğer cihazdaki şifren değişmez.

  Diğer cihaz bulununca "İki cihazda aynı şifre" kendiliğinden seçilir (seçime dokunmadıysan);
  bulunamazsa varsayılan "İki cihazda farklı şifre"dir. Terminal arayüzünde uyarıda ctrl+r
  yeniden arar, enter bilgisayar olmadan devam eder. Yanıt veren cihazdaki AND bu sürüm (ya da sonrası) olmalıdır.

### AND ile giriş

"AND ile kaydol" düğmesi olan web sitelerine e-posta ya da parola vermeden, AND kimliğinle
girebilirsin. **Site sahipleri:** [giris/README.tr.md](giris/README.tr.md) düğmeyi yaklaşık 15 dakikada ekletir
(WordPress eklentisi, PHP, Node.js, Python, Go); protokol [giris/PROTOKOL.md](giris/PROTOKOL.md)'dedir.

- **Onay:** Düğmeye basınca AND, hangi sitenin ne istediğini sorar: masaüstünde pencere öne gelir
  ve bir onay penceresi açılır, terminal arayüzünde bir onay ekranı (`space` işaretler, `e` onaylar,
  `esc` vazgeçer). Sayfadaki 8 karakterlik kod AND'da gösterilenle aynı olmalıdır. Sen onaylamadan
  siteye hiçbir şey gitmez; reddedersen site yalnızca reddedildiğini öğrenir.
- **Ne paylaşılır:** Her site yalnızca kendisine özel bir kimlik alır (anahtarı AND kimliğinden ve
  sitenin alan adından türetilir); siteler seni birbirleriyle eşleştiremez. Site isterse görünen
  adını, ayrıca istersen AND kimliğini (Peer ID ve onu kanıtlayan, o siteye bağlı bir imza)
  paylaşabilirsin. Site birini zorunlu tutuyorsa onay penceresi bunu söyler.
- **İki yol:** Tarayıcı AND'a bu bilgisayardaki yerel köprüden (`127.0.0.1`, 47391–47393 portları)
  ulaşır; isteğin hangi siteden geldiğini tarayıcı doğrular ve "bu siteyi hatırla" seçilebilir
  (bir dahaki sefere sormadan giriş). Tarayıcı izin vermezse ya da köprüye ulaşamazsa düğme bir
  `and://` bağlantısı açar; o zaman AND siteye HTTPS ile kendisi bağlanır ve sayfadaki kodu
  karşılaştırmanı ister. Bu yolda hatırlama yoktur, her seferinde sorulur.
- **Kodla giriş:** Başka bir cihazdaki (ör. iPhone'daki) sayfada AND ile giriş yapıyorsan sayfanın
  gösterdiği adresi ve kodu Ayarlar › Web siteleriyle giriş › Kodla giriş'e yaz.
- **Bağlı siteler:** AND ile giriş yaptığın siteler aynı sekmede listelenir. "Unut" bu bilgisayardaki
  kaydı ve hatırlamayı siler; sitedeki hesabın silinmez. Sekmedeki anahtar AND ile Giriş'i tamamen
  kapatır: köprü dinlemez, `and://` bağlantıları reddedilir. **Geliştirici kipi** `http://localhost`
  sitelerine de izin verir; yalnızca kendi bilgisayarında site geliştirirken aç.
- `and://` şeması her açılışta bu AND'a kaydedilir: Windows'ta `HKCU\Software\Classes\and`
  (yönetici izni gerekmez), Linux'ta `~/.local/share/applications/and-giris.desktop`. macOS'ta şema
  kaydı yoktur; yerel köprü ve kodla giriş çalışır.
- **Android'de:** AND uygulaması da aynı biçimde çalışır. Telefonun tarayıcısındaki sayfa AND'a
  yerel köprüden ya da `and://` bağlantısıyla ulaşır; Kodla giriş başka cihazlarda başlatılan
  girişleri onaylar. AND arka plandayken bir site köprüden sorarsa "Giriş onayı" bildirimi onay
  penceresini açar. AND bir giriş için açıldıysa karar verince tarayıcıya döner.

### Ana menü

AND terminalin tamamını kullanır. Ana menünün üstünde amblem, kimliğin ve kısa sayılar yer alır.
Altında solda menü ağacı, sağda seçili öğenin ayrıntısı bulunur: Forum için son konular ve
kategori dağılımı, eklentiler için açıklama, sürüm
ve durum. Çok geniş terminallerde ayrıntının yanına ikinci bir sütun gelir. Dar ya da kısa
terminallerde ayrıntı paneli ve büyük amblem kendiliğinden gizlenir.

```
╭─  AND  ─────────────────────────────────────────────────────────────────── Klasik teması · v0.1.0 ─╮
│                                                                                                    │
│   █████╗ ███╗   ██╗██████╗                                                                         │
│  ██╔══██╗████╗  ██║██╔══██╗      umut                                             Forum  142 konu  │
│  ███████║██╔██╗ ██║██║  ██║      12D3KooW9r…dWngf13xEF                      Eklentiler  3 / 4 açık │
│  ██╔══██║██║╚██╗██║██║  ██║      ● 4 eş bağlı                                                      │
│  ██║  ██║██║ ╚████║██████╔╝                                                                        │
│  ╚═╝  ╚═╝╚═╝  ╚═══╝╚═════╝                                                                         │
│                                                                                                    │
│  ────────────────────────────────────────────────────────────────────────────────────────────────  │
│                                                                                                    │
│  ▾ Topluluk                    │  Forum                                              34 kategori   │
│  ▌ └── Forum                   │  Kategorilere ayrılmış konular. Bir konu yayınlandığı anda        │
│                                │  eşlere yayılır ve 5 gün sonra kendiliğinden silinir.             │
│  ▾ İletişim                    │                                                                   │
│    └── Özel Chat               │  Son konular                                                      │
│                                │                                                                   │
│  ▾ İçerik                      │  ▸ libp2p ile NAT arkasından bağlantı nasıl kurulur?              │
│    └── Site                    │    Go  ·  zeynep  ·  2 sa önce  ·  3 yanıt                        │
│                                │                                                                   │
│  ▾ Yönetim                     │  ▸ Ed25519 imzalarında sık yapılan hatalar                        │
│    └── Yönetici Paneli         │    Siber Güvenlik  ·  mehmet  ·  5 sa önce                        │
│                                │                                                                   │
│  ▾ Geliştirme                  │                                                                   │
│    └── DeltaX                  │                                                                   │
│                                │                                                                   │
│  ▾ Sistem                      │                                                                   │
│    ├── Ayarlar                 │                                                                   │
│    ├── AND hakkında            │                                                                   │
│    └── Çıkış                   │                                                                   │
│  ────────────────────────────────────────────────────────────────────────────────────────────────  │
│  ↑↓ gezin · enter aç · q çıkış                                                                     │
│                                                                                                    │
╰────────────────────────────────────────────────────────────────────────────────────────────────────╯
```

> Yüklü eklenti binary'leri (`and-plugin-*`) otomatik keşfedilir ve kategorilerinin grubuna eklenir
> (İletişim, İçerik, Yönetim, Geliştirme, Araçlar; bilinen bir kategorisi olmayan eklenti "Diğer"e
> düşer, tema eklentileri menüde görünmez).
> Seçili eklentide `space` eklentiyi kapatır/açar; kapalı eklentinin yanında "kapalı" yazar.
> `Label: ""` olan eklentiler menüde görünmez. Forum doğrudan AND'a gömülüdür ve Topluluk dalında yer alır.
> "Yönetici Paneli" girişi yalnızca kurucuya ya da geçerli (iptal edilmemiş) bir moderatör
> sertifikası taşıyanlara görünür — başka hiçbir kullanıcı bu girişi hiç görmez.

### Ayarlar ekranı

Yedi sekmesi vardır; `←`/`→` (ya da `tab`) ile geçilir, `esc` ana menüye döner.

| Sekme | İçerik |
|---|---|
| Bilgi | Sürüm, platform, veri dizini; kimlik (ad, genel anahtar, rol, aktivite), kurtarma kodu (`m` ile göster/gizle) ve profil alanları (`b` bio, `s` durum, `w` bağlantı, `t` etiketler, `v` GitHub doğrulama) |
| Eklentiler | Yüklü eklentilerin adı, sürümü, durumu ve açıklaması; `space` ile aç/kapat |
| Temalar | Yerleşik temalar (renk örnekleriyle) ve tema eklentileri; `enter` seçili temayı anında uygular |
| Dil | Arayüz dili; `enter` seçili dili anında uygular ve kaydeder |
| Ağ | Öteki düğümlerin sana ulaşıp ulaşamadığı (doğrudan, röle üzerinden ya da hiç), NAT türü, sabit port, bağlı AND düğümleri (adres, taşıyıcı, gecikme, sürüm), bilinen eşler ve keşfin son çalışmaları; 5 saniyede bir yenilenir (bkz. [Ağ](#ağ-öteki-düğümleri-bulmak-ve-onlara-ulaşmak)) |
| Web siteleriyle giriş | AND ile Giriş'i ve geliştirici kipini aç/kapat (`space`), Kodla giriş (`enter`) ve Bağlı siteler (`u` ile unut) — bkz. [AND ile giriş](#and-ile-giriş) |
| Hesap | Görünen ad, kimlik ve bu cihaz; şifre değiştirme (`enter`) ve bağlı cihazlar (`u` ile listeden kaldır). Cihaz ekleme ekranı yalnızca masaüstü ve mobil arayüzdedir — bkz. [Hesabı başka bir cihaza almak](#hesabı-başka-bir-cihaza-almak) |

### Görünüm ve temalar

AND'ın tüm ekranları ve eklentileri aynı görsel dili kullanır. Her ekran terminalin tamamını kaplayan
bir çerçevenin içindedir. Çerçevenin üst kenarında solda `AND` rozeti, sağda etkin tema ve sürüm
yazar; ekranın başında "Forum › Go › Konu" biçiminde bir başlık yolu, en altında da "tuş açıklama"
biçiminde kısayol satırı bulunur. Seçili satır tam genişlikte boyanır ve solunda `▌` vurgu çubuğu
olur; bildirimler tek satırlık `✓`/`✗` biçimindedir. Konu gövdesi gibi uzun yazılar, satırlar göz
yormasın diye en fazla 100 sütunda sarılır. Bu dil `ui` paketinde tanımlıdır (palet,
stiller, tam ekran sayfa iskeleti ve bileşenler); eklentiler de aynı paketi kullanır.
AND Arama Motoru ayrı bir Go modülü olduğu için aynı paleti
kendi içinde birebir tekrarlar.

Yerleşik temalar:

| Tema | Vurgu | Kullanım |
|---|---|---|
| Klasik (varsayılan) | mavi-mor | AND'ın ilk günden beri kullandığı görünüm |
| Turkuaz | turkuaz | Daha serin, yeşilimsi mavi |
| Gece Moru | mor | Daha sıcak, mor ağırlıklı |
| Kehribar | kehribar | Sarı/turuncu vurgu; eski fosfor ekranları andırır |
| Orman | yeşil | Yeşil vurgu, toprak tonlu adlar |
| Gül | pembe | Pembe vurgu, şeftali tonlu adlar |
| Okyanus | gök mavisi | Parlak mavi vurgu, nane yeşili adlar |
| Gün Batımı | mercan | Turuncu-kırmızı vurgu, altın sarısı adlar |
| Lavanta | lila | Yumuşak lila vurgu, soluk turkuaz adlar |
| Mono | beyaz/gri | Renksiz; ekran görüntüsü ve sunum için |

Masaüstü arayüzünde Ayarlar › Görünüm özel bir vurgu rengi de alır: AND öteki renkleri ondan,
yazılar okunur kalacak biçimde türetir.

Her temada seçili satır metni ve ikincil metin koyu bir terminal zemininde en az 4.5:1 kontrast
verir (WCAG AA). Yalnızca kalın başlıklarda, tuşlarda, amblemde ve çerçevede kullanılan vurgu
rengi için alt sınır 3:1'dir. Bunlar `ui` testlerinde doğrulanır.

Seçilen tema veri dizinindeki `theme.json` dosyasına yazılır ve eklentilere
`GET /api/v1/theme` ile ulaşır: her eklenti açılışta temayı okuyup kendini aynı renklerle boyar,
[and-vscode](and-vscode/README.md)'nin Canlı Paneli de vurgusunu buradan alır. Tema eklentileri
`POST /api/v1/theme` ile kendi renklerini uygulayabilir. Eski
sürümler mavi-mor varsayılanı yanlışlıkla "Turkuaz" adıyla kaydediyordu; böyle bir `theme.json`
otomatik olarak Klasik temaya taşınır.

### Arayüz dili

AND'ın arayüzü altı dildedir: Türkçe (varsayılan), English, Deutsch, Español, Français ve
Русский. Dil, Ayarlar → Dil sekmesinden ya da giriş ekranında `ctrl+l` (`F2`) ile seçilir; ekran
hemen yeni dilde çizilir ve seçim veri dizinindeki `dil.json` dosyasına yazılır. `AND_DIL`
ortam değişkeni (ör. `AND_DIL=en ./and`) kayıtlı seçimi geçersiz kılar. Tarihler (ay adları),
binlik ayırıcılar ve sayıya bağlı tekil/çoğul biçimler de (Rusçadaki üç biçim dahil) seçilen
dile göre yazılır.

Yalnızca arayüz çevrilir: forum konuları, kategori değerleri ve sohbet mesajları ağda her zaman
aynıdır. Örneğin kategori ağda "Yapay Zeka" olarak taşınır, İngilizce arayüzde "Artificial
Intelligence" diye gösterilir — farklı dillerdeki eşler aynı konuları görür.

Çeviriler `dil` paketinde (yalnızca standart kütüphaneyi kullanır) ve `dil/ceviriler/*.json`
dosyalarındadır. Türkçe kaynak metin anahtardır; çevirisi olmayan bir metin Türkçe gösterilir.
Kodda metinler `dil.T("…")`, biçimli olanlar `dil.F("%d konu", n)`, paket düzeyindeki tablolar
`dil.K("…")` ile işaretlenir. `dil` testleri, kaynaklardaki her işaretli metnin, her forum
kategorisinin ve resmi eklentilerin ad/açıklamalarının bütün dillerde çevrildiğini ve
çevirilerin aynı biçim fiillerini (`%s`, `%d`) taşıdığını denetler; `internal/tui` testleri de
ekranları her dilde çizip tam ekran düzeninin bozulmadığını ve Türkçe metin kalmadığını
doğrular. Yeni bir metnin eksik çevirilerinin iskeleti şöyle alınır:

```bash
DIL_ISKELET=eksik.json go test ./dil -run Kapsam
```

Forum ve AND'ın kendi eklentilerinin hepsi (DeltaX, Özel Chat, Site, Yönetici Paneli,
Örnek Eklenti) AND'ın diliyle açılır: AND etkin dili başlattığı eklentiye `AND_DIL` ile iletir,
eklenti açılışta `dil.OrtamdanAyarla()` çağırır. Her eklentinin kendi kataloğu kendi klasöründedir:

| Dosya | Görevi |
|---|---|
| `ceviri.json` | Eklentiye özgü metinlerin çevirileri (`dil/ceviriler` ile aynı biçim). AND'ın kataloğunda olan metinler ("vazgeç", "Peer ID" …) yazılmaz, oradan gelir |
| `ceviri.go` | Kataloğu `//go:embed` ile gömer ve `init`'te `dil.Ekle` ile katar |
| `ceviri_test.go` | `diltest.Kapsam(t, "ceviri.json", ceviriVerisi, diltest.Tara(t, "."))` — eksik ya da kullanılmayan çeviriyi, biçim fiili ve baş/son boşluk farkını yakalar |

`dil.Ekle` bütün sürecin paylaştığı kataloğa katar. AND'ın kendi sürecinde de (telefonda) çalışan
bir eklenti kataloğunu bunun yerine `dil.YeniSozluk` ile yükler ve sözlüğün `T`/`F`/`N`'siyle çevirir;
böylece iki eklentinin (ya da AND'ın) aynı Türkçe metni farklı çevirmesi birbirininkini değiştirmez,
sözlükte olmayan metinler yine AND'ın kataloğundan gelir. DeltaX bunu `dil.T` çağrılarını değiştirmeyen
`internal/dil` paketiyle yapar.

Eklentilerin ekran testleri de `diltest.HerDilde` ve `diltest.YeniDenetci` ile her dilde çizilip
çevrilmemiş metin aranarak yapılır. Ağa giden değerler (kategori, dal adı, protokol alanları) ve
`switch` içinde karşılaştırılan menü kimlikleri Türkçe kalır; bunlar `dil.K` ile işaretlenir ve
yalnızca gösterilirken `dil.T` ile çevrilir. Yeni bir eklentinin eksik çevirilerinin iskeleti:

```bash
DIL_ISKELET=eksik.json go test ./Eklentiler/<isim> -run CeviriKapsami
```

### Klavye kısayolları — forum

| Tuş | İşlev |
|-----|-------|
| `↑` / `↓` ya da `j` / `k` | konu seç |
| `enter` | konuyu aç |
| `n` | yeni konu aç (kategori başına taslaklarla) |
| `tab` | kategori değiştir |
| `esc` | ana menüye dön |

### Kişisel site

Kendi çok sayfalı kişisel siteni oluşturmak/düzenlemek artık **Site**
eklentisiyle yapılır (bkz. [Eklentiler/site/README.md](Eklentiler/site/README.md)
— klavye kısayolları, doğrulama kuralları) — orada görülen ve düzenlenen
yalnızca KENDİ sayfalarındır; başka bir kullanıcının sitesi, onun profil
ekranında (bkz. aşağıdaki profil kısayolları) "Site" bölümü altında
salt-okunur olarak görünür.

Bir sayfa en fazla 8000 bayt, bir yazarın en fazla 20 sayfası olabilir.

### Klavye kısayolları — profil ekranı (forum + sohbet)

Forumda bir konudaki yazarın adına git, ya da sohbette `ctrl+p` ile
seçili mesajın yazarının profilini aç:

| Tuş | İşlev |
|-----|-------|
| `b` | banla (yalnızca kurucu/geçerli sertifikalı moderatör görür) |
| `u` | banı kaldır (yalnızca hedef zaten banlıysa ve yetkiniz varsa görünür) |
| `esc` | önceki ekrana dön |

### Peer ID'ni öğrenmek

Ana menüde kimlik bilgisi ekranında kendi Peer ID'in görünür.  
Başka bir kullanıcıyla özel mesajlaşmak için bu ID'yi paylaşabilirsin.

### Özel bootstrap node'ları

Bilinen AND düğümlerine hızlı bağlanmak için `%APPDATA%\and\bootstrap.txt` dosyasına multiaddr satırları ekle:

```
/ip4/1.2.3.4/tcp/4001/p2p/12D3KooW...
# bu satır yorum — yoksayılır
/dns4/and-node.example.com/tcp/4001/p2p/12D3KooW...
```

---

## Moderasyon

AND'ın moderasyon sistemi kurucu merkezli ve sertifika tabanlıdır; hem
uygulama içinden (TUI) hem `andmod` CLI'dan yönetilebilir.

Forumda konu onay sistemi yoktur: bir konu yazıldığı anda ağda yayılır ve
her türlü konu, kim tarafından yazılırsa yazılsın, oluşturulduktan **5 gün**
sonra otomatik olarak silinir. Moderatörlerin/kurucunun rolü, süresini
beklemeden istenmeyen bir konuyu erken silebilmek (bkz.
[Yönetici Paneli](#yerleşik-eklentiler)) ve peer banlayabilmektir.

### Roller

| Rol | Yetki | Nasıl elde edilir |
|-----|-------|-------------------|
| **Normal kullanıcı** | Konu yaz, yanıt ver, sohbet et | Kimlik oluştur |
| **Moderatör** | Herhangi bir konuyu sil, peer banla/banını kaldır | Kurucudan sertifika al (en fazla 7 gün geçerli; kalıcı da olabilir) |
| **Kurucu** | Yukarıdakilerin hepsi + moderatör ata/iptal et, kendi banını da kaldırabilir | Binary'ye gömülü public key'e sahip olmak |

Bir moderatör sertifikası iptal edilirse (`revoke`), o andan itibaren
hâlâ süresi dolmamış olsa bile geçersiz sayılır — hem ban atma hem ban
kaldırma yetkisini anında kaybeder.

### Ban süresi

Bir peer banlanırken süre esnektir: **1 saat**, **1 gün**, **7 gün**,
**30 gün** ya da **ömür boyu (kalıcı)**. Bir ban tek bir "kapsam"a
(chat/forum ayrı ayrı) bölünmez — ağ genelinde birleşik bir yasaktır ve
hem forum/chat mesajlarını hem de banlı peer'ın diğer düğümlere doğrudan
bağlanmasını (transport katmanında, `ConnectionGater` ile) engeller.

Bir ban hatalıysa ya da süresi dolmadan kaldırılması gerekiyorsa, banı
veren moderatörden bağımsız olarak **herhangi bir** geçerli moderatör ya
da kurucu banı kaldırabilir (unban).

### Uygulama içinden (TUI)

Ban/unban aksiyonları CLI'a inmeden, doğrudan uygulama içinden yapılabilir:

- **Profil ekranından** (forumda bir konudaki yazarın profiline gir, ya
  da sohbette `ctrl+p` ile bir mesajın yazarının profilini aç): kurucu
  veya geçerli sertifikalı bir moderatör iseniz `b` ile banlayabilir,
  hedef zaten banlıysa `u` ile banını kaldırabilirsiniz. Profilde ayrıca
  hedefin güncel ban durumu (⛔ Banlı, kalan süre/ömür boyu, sebep)
  görünür.
- **Yönetici Paneli eklentisi** (ana menüde yalnızca kurucuya/moderatöre
  görünen "Yönetici Paneli" girişi, bkz. [Eklentiler/admin/README.md](Eklentiler/admin/README.md)):
  Konular sekmesine ek olarak üç sekme —
  - *Banlar* — tüm aktif banları tek listede gösterir, `u` ile oradan
    da kaldırılabilir.
  - *Geçmiş* — kalıcı bir denetim kaydı: kim kimi ne zaman neden
    banladı/banını kaldırdı (süresi dolmuş/kaldırılmış kayıtlar dahil,
    hiç silinmez).
  - *Moderatörler* (yalnızca kurucu) — `g` ile yeni moderatör ata (süre
    seçenekleriyle), `r` ile mevcut birinin sertifikasını iptal et.

### andmod CLI

Uygulama açık değilken ya da otomasyon/betik içinden moderasyon yapmak
için:

```bash
# Kendi public key'ini yazdır
./andmod pubkey

# Moderatör yetkisi ver (7 gün — üst sınır)
./andmod grant <hedef_pubkey_hex> --days 7

# Süresiz moderatör yetkisi ver
./andmod grant <hedef_pubkey_hex> --permanent

# Moderatör olarak peer banla (esnek süre)
./andmod ban <peer_id> "sebep" --cert bans/mod_<kisa>.json --duration 1h
./andmod ban <peer_id> "sebep" --cert bans/mod_<kisa>.json --permanent

# Kurucu kimliğiyle doğrudan banla (sertifika gerekmez)
./andmod ban <peer_id> "sebep" --as-founder --duration 24h

# Bir banı geri al (moderatör sertifikasıyla ya da kurucu olarak)
./andmod unban <peer_id> --cert bans/mod_<kisa>.json
./andmod unban <peer_id> --as-founder

# Bir moderatörün yetkisini iptal et (yalnızca kurucu)
./andmod revoke <moderatör_pubkey_hex>
```

Oluşturulan `.json` dosyaları `%APPDATA%\and\bans\` dizinine yazılır.
AND yalnızca **açılışta bir kez** (5 saniye sonra) bu dizini tarayıp
ağda yayınlar — uygulama zaten çalışırken CLI ile bir işlem yaparsan,
AND yeniden başlatılana kadar etkisiz kalır. Anında etkili olması
gereken işlemler için TUI'nin Yönetici Paneli eklentisini tercih et.

---

## Eklenti Sistemi

AND eklentileri **bağımsız yürütülebilir programlardır**. Her eklenti ayrı bir program olarak derlenir ve AND'dan bağımsız dağıtılabilir; tam rehber: [EKLENTILER.md](EKLENTILER.md).

### Nasıl çalışır

1. AND başlangıçta kendi binary'sinin yanındaki `Eklentiler/*/` klasörlerinde `plugin.json` ile `and-plugin-<isim>` binary'sini arar. `and`'ın yanına doğrudan konan bir `and-plugin-*` binary'si yalnızca yanında `and-plugin-<isim>.json` manifesti varsa yüklenir. `and eklenti kur` ile kurulan eklentiler veri dizinindeki `eklentiler/` klasöründe bulunur.
2. Kullanıcı bir eklentiyi ilk kez açtığında `plugin.json`'daki izinler sorulur.
3. AND eklenti binary'sini şu ortam değişkenleriyle başlatır. Terminal arayüzünde eklenti terminali devralır; masaüstü uygulamasında AND'ın penceresinin içinde çalışır (bkz. [Masaüstü arayüzü](#masaüstü-arayüzü)):

   | Değişken | Açıklama |
   |----------|----------|
   | `AND_API_ADDR` | AND'ın localhost HTTP API adresi (ör. `127.0.0.1:48291`) |
   | `AND_API_TOKEN` | Eklentinin API anahtarı; açılışta eklenti başına üretilir, hiçbir dosyaya yazılmaz |
   | `AND_DATA_DIR` | AND veri dizini (taslak dosyaları için) |
   | `AND_DIL` | Etkin arayüz dili (`tr`, `en`, `de`, `es`, `fr`, `ru`; bkz. [Arayüz dili](#arayüz-dili)) |

4. Eklenti, `AND_API_ADDR` üzerinden AND'a HTTP istekleri göndererek kimlik, forum, DM ve dosya işlemlerini gerçekleştirir.
5. Terminal arayüzünde eklenti TUI'sı kapandığında AND terminali geri alır.

> Özel Chat, Site, Yönetici Paneli ve DeltaX masaüstü uygulamasında AND'ın kendi arayüzüyle
> açılır (arayüz kipi, bkz. EKLENTILER.md).

### Bağımsız harici araçlar (ör. VS Code eklentisi)

Yukarıdaki `AND_API_ADDR`/`AND_API_TOKEN` mekanizması yalnızca AND'ın **kendisinin başlattığı**
eklenti alt süreçlerine ulaşır — bağımsız başlatılmış bir süreç (ör. bir editör eklentisi) bu
ortam değişkenlerini hiçbir zaman göremez, çünkü rastgele port + rastgele token her açılışta
yalnızca bellekte tutulur ve hiçbir dosyaya yazılmaz.

Bunu güvenli bir şekilde çözmek için **opt-in ve varsayılan kapalı** ikinci bir dinleyici vardır.
**Ayarlar › Eklentiler › VS Code bağlantısı**'ndan açılır (masaüstü uygulaması; terminalde
Eklentiler sekmesinde `v`); seçim veri dizinindeki `harici_baglanti.json`'a kaydedilir ve AND'ı
yeniden başlatmadan hemen geçerli olur. `AND_ENABLE_EXTERNAL_API=1` ortam değişkeni de çalışmaya
devam eder ve dinleyiciyi açık tutar (`pluginapi/harici.go`, `pluginapi/externalpipe_windows.go` /
`externalpipe_unix.go`):

- **Windows:** yalnızca dinleyiciyi açan kullanıcıya erişim izni veren bir security
  descriptor'lı (`D:P(A;;GA;;;<kullanıcı SID'i>)`; SID alınamazsa `OW`) **named pipe**.
- **Linux/macOS:** `AND_DATA_DIR/api.sock` yolunda `0600` izinli bir **Unix domain socket**.

Bu ikinci dinleyicide bearer token **yoktur** — erişim bir sırla değil doğrudan işletim sistemi
tarafından (yalnızca aynı kullanıcı) kısıtlanır; pipe/socket adı `AND_DATA_DIR`'den türetilir ve
gizli değildir (bkz. `and-vscode/src/live/liveAddr.ts` — aynı formülle bağımsızca hesaplar).
Ayar kapalıysa ve `AND_ENABLE_EXTERNAL_API` ayarlanmadıysa bu dinleyici hiç açılmaz ve mevcut
davranış hiçbir şekilde değişmez. Kullanım örneği: [and-vscode](and-vscode/README.md)'deki canlı Forum/DM/Sohbet/Ağ/Site paneli ve kişisel site sayfalarının VS Code editöründe düzenlenip yayınlanması.

İçerik yayınlayan/gönderen uç noktalar (forum, site, sohbet, DM, dosya) ayrıca yerel bir hız
sınırına tabidir (`pluginapi/ratelimit.go`) — token'lı dinleyicideki HERHANGİ bir
eklenti ya da harici API'deki herhangi bir yerel süreç, düğümün kendi geçerli imzasıyla ağı
hızlıca doldurabilir; bu katman olmadan böyle bir hata/kötüye kullanım fark edilmeden ağa
yayılırdı. AND'ın kendi TUI'sini hiç etkilemez, yalnızca dakikada onlarca çağrıyı aşan
otomatik/hatalı bir kullanımda devreye girip `429 Too Many Requests` döner.

### Yerleşik eklentiler

| Binary | Menü Etiketi | Açıklama |
|--------|-------------|----------|
| `and-plugin-admin` | Yönetici Paneli | Konular/Banlar/Geçmiş sekmeleri (kurucu/moderatör) + Moderatörler sekmesi (yalnızca kurucu) — bkz. [Eklentiler/admin/README.md](Eklentiler/admin/README.md) |
| `and-plugin-ozel_chat` | Özel Chat | Doğrudan P2P mesajlaşma: konuşma listesi ve okunmamış sayıları, oturum geçmişi, dosya gönderme ve gelen dosya onayı (bkz. [Eklentiler/ozel_chat/README.md](Eklentiler/ozel_chat/README.md)) |
| `and-plugin-DeltaX` | DeltaX | Özel gruplar + kendi sürüm kontrol sistemi; P2P uçtan uca şifreli senkronizasyon (ayrı depo: [AND-community/DeltaX](https://github.com/AND-community/DeltaX)) |
| `and-plugin-site` | Site | Kendi çok sayfalı kişisel siteni oluştur/düzenle/sil — rol kısıtlaması yok (bkz. [Eklentiler/site/README.md](Eklentiler/site/README.md)) |

### Eklenti kurmak

AND'ın resmi eklentileri (`admin`, `DeltaX`, `ozel_chat`, `site`) isteğe bağlıdır ve sürüm arşivinde
gelmez. İstediklerini Ayarlar › Eklentiler › Resmi eklentiler altındaki **Kur** düğmesiyle ya da komut
satırından kur:

```bash
and eklenti kur site        # resmi bir eklenti, adıyla
and eklenti kaldir site
```

AND eklentiyi çalışan AND sürümünün yayınından indirir, sürümün imzalı `SHA256SUMS.txt`'sine karşı
doğrular ve `and`'ın yanındaki `Eklentiler/<ad>/` klasörüne kurar; eklenti bundan sonra AND'la birlikte
güncellenir. Yavaş bir bağlantıda indirme yalnızca uzun sürer (düğme ne kadarının indiğini gösterir);
ancak 60 saniye hiç veri gelmezse bırakılır. Kaldırmak yalnızca programı siler; eklentinin kendi
kaydettiği dosyalar kalır. Kaynaktan derlenen AND resmi eklentileri bu yolla kuramaz; onları
[Kaynaktan derleme](#kaynaktan-derleme)'deki gibi derle.

Diğer eklentiler bir klasörden, `.zip`/`.tar.gz` arşivinden ya da bir https adresinden kurulur:

```bash
and eklenti kur hava-1.0.0.zip
and eklenti kur https://ornek.org/hava-1.0.0.zip --sha256 <yazarın yayımladığı özet>
and eklenti liste
and eklenti kaldir hava
```

(İngilizce adları da çalışır: `and plugin install`, `list`, `remove`.) AND paketi hiçbir şey
çalıştırmadan denetler: manifest, bu bilgisayar için derlenmiş bir program (dosya başlığından okunur),
paketin dışına çıkmayan yollar ve resmi bir eklentiyi taklit etmeyen bir ad. Sonra eklentiyi,
yazarını, SHA-256 özetlerini ve istediği izinleri gösterip onay ister. Kurulan eklentiler veri
dizinindeki `eklentiler/<ad>/` klasöründedir, bu yüzden AND'ın kendi klasörüne yazma izni gerekmez. AND
programın ve `plugin.json`'ın özetlerini kaydeder; kurulduktan sonra dosyaları değişen bir eklentiyi
başlatmaz. Otomatik güncelleme bu eklentilere dokunmaz; daha yeni bir paketi kurmak eklentiyi günceller
ve verilmiş izinleri korur. Dışarıdan kurulan bir eklentinin onay ekranı, onun AND geliştiricileri
tarafından incelenmediğini söyler.

### Yeni eklenti yazmak

Eklentilerin bu depoda olması gerekmez. SDK paketleri (`pluginapi`, `ui`, `pluginui`, `dil`,
`protokol`) herkese açıktır ve `and eklenti yeni` kendi Go modülünde çalışan bir eklenti projesi kurar:

```bash
and eklenti yeni hava
cd hava
go mod tidy
go run . --deneme      # AND'ı açmadan, sahte verili bir AND'la dene
go test ./...          # testler aynı sahte AND'la, yalnızca manifest'teki izinlerle çalışır
go build -o and-plugin-hava.exe .
and eklenti kur .
```

Manifest, izinler, tüm API uç noktaları, `ui` bileşenleri, çeviriler, `pluginapitest` ile test, çok
platformlu paketleme ve lisans için tam rehber: [EKLENTILER.md](EKLENTILER.md) (English:
[PLUGINS.md](PLUGINS.md)). [Eklentiler/ornek](Eklentiler/ornek/README.md) bu depodaki daha büyük bir
örnektir.

---

## Ekosistem

**[AND Arama Motoru](https://github.com/AND-community/and-arama-motoru)** (kendi deposunda duran ayrı bir sistem; derlemek için AND ile yan yana klonlanır), AND'ın P2P ağına kendi kimliğiyle katılıp forum/sohbet içeriğini yerel bir SQLite FTS5 indeksinde arattıran bağımsız bir eş. AND'ın iç paketlerini kullanmaz, AND'ı bir alt-süreç olarak çalıştırmaz ve AND kapalıyken de çalışabilir — **aynı ağı** (aynı GossipSub konuları, aynı Ed25519 imza biçimi, aynı senkronizasyon protokolleri) konuşan iki ayrı program. Konu adları ve protokol kimlikleri iki programın da kullandığı `protokol/` paketinden gelir (arama motoru onu yan klasördeki AND'dan alır); AND'ın gerçek koduyla üretilen örnek iletiler (`protokol/testdata/`) arama motorunun testlerinde doğrulanır, böylece ileti biçimi bir tarafta değişirse testler kırılır.

Aynı aileden olduklarını gösteren ortak noktalar:
- Aynı ANSI 256 renk paleti (vurgu/hata/başarı/soluk tonları — bkz. `ui`) ve aynı "AND" blok-harf logosu.
- Kimlik türetme şeması bire bir aynı (BIP-39 mnemonic → Ed25519), ama iki program birbirinden TAMAMEN bağımsız kimliklere sahiptir.
- Forum/sohbet/kişisel-site protokollerinin imza payload biçimleri ve GossipSub konu adları bire bir aynı — bu yüzden Arama Motoru, AND'ın ürettiği içeriği doğrulayıp indeksleyebilir. Bu, `protokol/testdata/`'daki örneklerle her test çalışmasında sınanır.

Ayrıntılar için arama motorunun kendi README'sine bak: [AND-community/and-arama-motoru](https://github.com/AND-community/and-arama-motoru).

---

## Yapılandırma

Tüm veriler `%APPDATA%\and\` (Windows), `~/.config/and/` (Linux) ya da
`~/Library/Application Support/and/` (macOS) altında saklanır. Hangi verinin kimlere görünür
olduğu [GIZLILIK.md](GIZLILIK.md)'de anlatılır.

| Dosya / Dizin | Açıklama |
|---|---|
| `identity.dat` | AES-256-GCM şifreli Ed25519 kimlik (parola korumalı) |
| `founder.key` | Kurucunun Ed25519 public key'i (binary'e gömülüden türetilir) |
| `forum.db` | SQLite forum + sohbet veritabanı (WAL modu) |
| `bans/` | Moderasyon kararları (ban/unban/revoke/sertifika JSON'ları — `andmod` ve TUI'nin Moderatörler sekmesi tarafından yazılır) |
| `active_bans.json` | Şu an etkili banların anlık görüntüsü (yeniden başlatmada geri yüklenir) |
| `active_revocations.json` | İptal edilmiş moderatör sertifikalarının listesi |
| `mod_history.json` | Moderasyon denetim geçmişi (Yönetici Paneli eklentisinin "Geçmiş" sekmesi) |
| `granted_mods.json` | Bu düğümün (kurucuysa) verdiği moderatör sertifikalarının yerel defteri |
| `mod_rates.json` | Moderatör başına saatlik ban/unban/revoke hız sınırı sayaçları |
| `dosyalar/` | Alınan dosyalar |
| `bootstrap.txt` | Ek bootstrap node multiaddr'ları (isteğe bağlı) |
| `bilinen_esler.json` | Daha önce bağlandığın AND düğümleri (Peer ID, adresler, son görülme; en çok 256, 30 gün sonra silinir); açılışta önce bunlar çevrilir |
| `ag.json` | Sabit dinleme portu (TCP ve UDP); `AND_PORT` ortam değişkeni onu geçersiz kılar |
| `taslaklar_<kategori>.json` | Konu taslakları (forum eklentisi, yerel — gitignored) |
| `theme.json` | Seçili tema (Ayarlar → Temalar ya da bir tema eklentisi yazar; yoksa Klasik kullanılır) |
| `dil.json` | Seçili arayüz dili (Ayarlar → Dil ya da giriş ekranında `ctrl+l`; yoksa Türkçe; `AND_DIL` ortam değişkeni geçersiz kılar) |
| `kurallar_onayi.json` | Gizlilik özeti ve topluluk kurallarının hangi sürümünün ne zaman onaylandığı |
| `dm_gecmis.bin` | Özel mesaj geçmişi, giden kutusu ve okundu bilgisi; kimlikten türetilen anahtarla AES-256-GCM şifreli (`AND_DM_GECMISI=0` ile yalnızca bellekte tutulur) |
| `yedek/` | `forum.db`'nin günlük (en çok 3 gün) ve sürüm yükseltmesi öncesi (en çok 7 gün) yedekleri |
| `yanit_taslaklari.json` | Gönderilmemiş forum yanıtları (konu başına; gönderilince ya da 30 günde silinir) |
| `kimlik_ozeti.json` | Bu cihazda son açılan kimliğin açık anahtarı ve görünen adı — kurtarma kodu yanlış yazılırsa uyarmak için |
| `and.kilit` | Veri dizinini kullanan AND'ın işletim sistemi kilidi (ikinci bir AND'ın açılmasını engeller) |
| `web_giris.json` | AND ile Giriş'in açık olup olmadığı ve geliştirici kipi (Ayarlar › Web siteleriyle giriş) |
| `giris_siteler.json` | AND ile giriş yaptığın siteler: adres, ad, ilk ve son giriş, sitenin istedikleri ve senin paylaştıkların, hatırlama (Bağlı siteler; "Unut" siler) |
| `giris_devir.anahtar` | Yerel köprünün portu ve her açılışta yenilenen rastgele bir anahtar; tarayıcının açtığı `and://` bağlantısını açık AND'a iletmek için (yalnızca sahibi okuyabilir) |
| `*.bozuk-<tarih>`, `*.okunamadi-<tarih>`, `identity.dat.eski-<tarih>` | Okunamadığı ya da yerine yenisi yazıldığı için kenara alınan dosyalar; AND bunları silmez |
| `and.log` | Arayüz açıkken kütüphanelerin (libp2p, mDNS) yazdığı uyarı ve hatalar; tam ekran arayüzü bozmasınlar diye terminal yerine buraya gider; beklenmedik hataların yığın izleri de buradadır. 5 MB'ı aşınca (çalışırken de) `and.log.1`'e döner |

> `identity.dat`, `founder.key` ve `bans/` içeriği asla başkalarıyla paylaşılmamalı, git'e eklenmemeli.

---

## Katkı

Katkıda bulunmak için [CONTRIBUTING.md](CONTRIBUTING.md) dosyasını oku.

Haberler ve kısa videolar için AND'ı Instagram'da takip et: [@andcomunity.tr](https://www.instagram.com/andcomunity.tr/) (Türkçe) ve [@andcomunity.en](https://www.instagram.com/andcomunity.en/) (İngilizce).

---

## Güvenlik

Güvenlik açığı bildirmek için [SECURITY.md](SECURITY.md) dosyasını oku.  
Açıkları herkese açık issue olarak bildirme; doğrudan e-posta ile iletişime geç.

---

## Gizlilik ve kullanım koşulları

- [GIZLILIK.md](GIZLILIK.md): AND'ın hangi verileri nerede tuttuğu, kimlerin görebileceği,
  ağda kimlere bağlanıldığı ve verilerin nasıl silineceği. AND telemetri toplamaz.
- [KULLANIM_KOSULLARI.md](KULLANIM_KOSULLARI.md): yasalara uygunluk, topluluk kuralları,
  sorumluluk ve moderasyon.

İkisinin özeti uygulamada **AND hakkında** ekranının Gizlilik ve Kurallar sekmelerindedir ve ilk
açılışta onaya sunulur. Kullanıcıyı etkileyen bir değişiklikte belgelerdeki sürüm numarası ile
`internal/tui/hakkinda.go`'daki `kurallarSurumu` birlikte artırılır; herkes yeni sürümü bir sonraki
açılışta yeniden onaylar.

---

## Lisans

Telif hakkı (C) 2026 AND katkıcıları.

AND, GNU Affero Genel Kamu Lisansı'nın 3. sürümüyle (AGPL-3.0) lisanslıdır; tam metin
[LICENSE](LICENSE) dosyasındadır. Yazılım yasaların izin verdiği ölçüde hiçbir garanti olmadan
sunulur. AND'ı değiştirip ağ üzerinden başkalarının kullanımına sunarsan, lisansın 13. maddesi
gereği değiştirdiğin sürümün kaynak kodunu da onlara sunman gerekir.

Lisans bildirimleri programın içinde de bulunur: ana menüdeki **AND hakkında** ekranı, `and --lisans`
ve `and --ucuncu-taraf`.

### Üçüncü taraf bileşenler

AND'ın ve eklentilerin ikili dosyaları 140'ı aşkın açık kaynak bileşen içerir (libp2p, Bubble Tea,
modernc SQLite, Go standart kütüphanesi …). Bileşenlerin hepsi AGPL-3.0 ile birlikte dağıtılabilen
lisanslardadır: MIT, BSD-2/3-Clause, Apache-2.0, ISC ve MPL-2.0. Her bileşenin sürümü ve tam
lisans metni [internal/lisans/ucuncu_taraf.txt](internal/lisans/ucuncu_taraf.txt) dosyasındadır;
bu dosya sürümlerde `THIRD_PARTY_NOTICES.txt` adıyla ikili dosyaların yanında yayımlanır.

Bildirim `go.mod`'dan üretilir:

```bash
go generate ./internal/lisans
```

`internal/lisans` testleri, bildirimin `go.mod` ile aynı modülleri ve sürümleri taşıdığını ve her
bağımlılığın lisansının AGPL-3.0 ile uyumlu olduğunu denetler; CI, üretilen dosyaların güncel
olduğunu ayrıca doğrular.
