# Güvenlik Politikası

> **English:** Please don't open a public issue for a vulnerability. Email the address
> [below](#nasıl-bildirirsin) with a subject that starts with `[AND Security]`, and include the version
> (`and --version`), the steps to reproduce it and its impact. English is fine. We aim to confirm within
> 3 working days; fixes go into the newest release only. The
> [organization's policy](https://github.com/AND-community/.github/blob/main/SECURITY.md) has the full
> text in English. The rest of this page describes AND's security model, in Turkish.

## Desteklenen Sürümler

Güvenlik düzeltmeleri yalnızca en güncel kararlı sürüm için yayınlanır.

| Sürüm | Destek Durumu |
|-------|---------------|
| En son `main` | Aktif destek |
| Önceki sürümler | Destek yok |

---

## Güvenlik Açığı Bildirme

AND'da bir güvenlik açığı keşfettiysen lütfen **herkese açık GitHub issue açma**.  
Açık bildirilen güvenlik açıkları düzeltme yayınlanmadan önce kötüye kullanılabilir.

### Nasıl bildirirsin

Güvenlik açıklarını doğrudan aşağıdaki adrese gönder:

**E-posta:** `umut95511@gmail.com`  
**Konu satırı:** `[AND Security] <kısa açıklama>`

### Bildirimde neler olmalı

Raporunu şu başlıklar altında düzenle:

1. **Açığın türü** — ör. imza doğrulama atlaması, path traversal, IPC yetkisiz erişim
2. **Etkilenen bileşen** — hangi paket veya binary (ör. `pluginapi`, `cmd/plugin_admin`)
3. **Sürüm bilgisi** — `./and --version` çıktısı
4. **Yeniden oluşturma adımları** — sırasıyla ve net biçimde
5. **Olası etkisi** — ne tür bir saldırıya kapı açabileceğini açıkla
6. **Varsa öneri** — düzeltme veya hafifletme önerisi

### Yanıt süreci

| Adım | Hedef süre |
|------|------------|
| İlk onay (alındı bildirimi) | 3 iş günü |
| Ön değerlendirme | 7 iş günü |
| Düzeltme geliştirme | Önem derecesine göre 14–30 gün |
| Kamuoyu bildirimi | Düzeltme yayınlandıktan sonra |

Düzeltme yayınlandığında, izin verirsen katkıcılar listesinde adını belirtiriz.

---

## Kapsam Dışı

Aşağıdaki durumlar bu politika kapsamında **değildir**:

- AND'a bağlı olmayan üçüncü taraf kütüphanelerdeki açıklar — ilgili projeye bildir
- Ağ altyapısı saldırıları (DoS, BGP manipülasyonu) — AND sunucusuz bir uygulamadır
- Kullanıcının kendi cihazında kendi `identity.dat` dosyasına erişmesi
- Sosyal mühendislik — kullanıcının kendi onayıyla paylaştığı kurtarma kodu
- Eklenti binary'lerini ve AND binary'sini aynı dizine koyma güveni (aynı kullanıcı erişimi varsayılır)

---

## Güvenlik Modeli

AND'ın güvenlik tasarımını anlayarak değerlendirme yapman için temel bileşenler:

### Kimlik ve imzalama

- Her kullanıcı kimliği BIP-39 anımsatıcısından (128 bit entropi, 12 kelime) türetilen Ed25519 anahtar çiftidir.
- Tüm forum konuları, yanıtları, moderasyon kararları ve onay mesajları Ed25519 ile imzalanır.
- `identity.dat` dosyası AES-256-GCM ile şifrelenir; şifre çözme anahtarı Argon2id ile (3 geçiş, 64 MB bellek, 4 iş parçacığı) kullanıcı parolasından türetilir. Parametreler dosya başlığında saklanır, böylece ileride artırılabilirler.
- Görünen takma ad (`AuthorName`) doğrulanmaz; imzalı `AuthorKey` güvenilir tanımlayıcıdır.

### Ağ güvenliği

- libp2p Noise protokolü ile transport katmanı şifrelemesi sağlanır.
- Banlanan peer'lar birden çok katmanda engellenir: bağlantı düzeyinde
  (`ConnectionGater` — banlı bir peer ile YENİ bir libp2p bağlantısı hiç
  kurulmaz), canlı GossipSub mesajlarında (yeni forum/sohbet içeriği
  reddedilir), senkronizasyon (backfill) akışında (`SyncWithPeer` — banlı
  bir yazarın geçmiş içeriği de senkron sırasında kabul edilmez) ve Özel
  Chat/dosya aktarımı akışlarında (`dmmgr`/`filemgr` — ban öncesi zaten
  kurulmuş bir bağlantı üzerinden gelen DM'ler/dosya istekleri de,
  bağlantı gater'ından bağımsız olarak, alıcı tarafında reddedilir;
  dosya aktarımında kullanıcıya onay isteği bile gösterilmez).
- Kurucunun genel anahtarı her derlemeye gömülüdür ve `founder.key`
  dosyasından önce gelir: eski sürümlerin ilk çalıştıranı kurucu yazdığı bir
  `founder.key` kimseyi kurucu yapmaz.
- Moderatör sertifikaları kurucu tarafından Ed25519 ile imzalanır;
  sertifikasız onay mesajları (moderatör yolu) ağda geçersiz sayılır.
  Kurucu ve moderatörler konuları ve yanıtları imzalı bir silme mesajıyla
  ağ genelinde silebilir.
- Moderatörler kurucunun altındadır ve bu her düğümde denetlenir: kurucunun
  konularını ve yanıtlarını silemez, kurucunun yasağını kaldıramaz ya da
  kendi yasağıyla değiştiremez (ör. kalıcı bir yasağı kısaltamaz).
  Moderatörün kaldırması, kurucunun yasağını sonradan katılan düğümlerde de
  engellemez. Hedefi henüz gelmemiş bir moderatör silmesi, yazar belli olana
  dek bekletilir.
- Açılışta forumdaki silme kayıtları imzalarıyla yeniden doğrulanır; ağın
  kurucusuna dayanmayan bir kurucu silmesi atılır. `founder.key` başka bir
  kurucuyu gösteriyorsa (eski sürümler ilk çalıştıranı kurucu yazıyordu)
  imzasız saklanan yasak, iptal ve atama kayıtları silinir; gerçek kurucunun
  kararları ağdan yeniden gelir.
  Kurucunun kendisi için ayrı, sertifikasız bir doğrudan-imza yolu vardır
  (ban/unban) — kendi anahtarına karşı doğrudan doğrulanır, farklı bir
  imza payload'u kullanır, bu yüzden bir moderatör mesajı kurucu mesajı
  gibi yeniden oynatılamaz (ve tam tersi).
- Bir moderatör sertifikası iptal edildiğinde (`revoke`), sertifikanın
  imzalandığı an iptal anından ÖNCEYSE artık hiçbir işlemde (ban, unban)
  kabul edilmez — süresi henüz dolmamış olsa bile. İptalden SONRA aynı
  kişiye yeniden verilen bir sertifika bundan etkilenmez.
- Ban/unban/iptal/moderatör-atama gibi kendi düğümünden kaynaklanan
  (`Issue*`) her işlem, ağa yayınlanmadan önce kendi kendine kurucunun
  gerçek anahtarına karşı doğrulanır — yanlış bir kimlikle çağrılırsa
  hiçbir yerde geçerli olmayacak bir mesaj sessizce "başarılı" diye
  bildirilmez, hemen hata döner.
- GossipSub mesajları imzasız da yayılabilir; önem taşıyan kararlar (konu, yanıt, ban, unban, sertifika iptali) her zaman imzalıdır.
- Ağdan gelen her akış boyutla sınırlıdır: GossipSub iletileri 64 KB, senkron istek ve yanıtları, DM'ler ve
  dosya aktarımı çerçeveleri ayrı ayrı sınırlıdır; geçmiş senkronizasyonu aynı anda en fazla 4 eşle
  yapılır ve yalnızca AND protokolünü konuşan eşlerle akış açılır (`internal/peersync`). Bir eş geçmişi
  arka arkaya en çok 10 kez, sonra 6 saniyede bir kez isteyebilir (`internal/hizsiniri`).
- **Saklanan içeriğin denetimi:** İmza yalnızca içeriği o anahtarın yazdığını gösterir; anahtar üretmek
  bedava olduğundan imzalı içerik de düşmanca olabilir. Forum ve sohbet içeriği canlı yayında,
  eşitlemede ve (forumda) açılışta aynı denetimden geçer: boyutlar, kategori, tarih (forumda en çok 24
  saat, sohbette 2 dakika ileri; saklama süresinden eski değil) ve kimliğin içerikten türemiş olması.
  Kimse başkasının konusunun kimliğiyle bir konu yayımlayıp gerçeğinin önüne geçemez. Konunun bitişi
  ağdan alınmaz, yazılma zamanından hesaplanır. Silme kayıtları yalnızca bilinen alanlarıyla yeniden
  kodlanarak saklanır.
- **Sayı sınırları:** Saatte ağ genelinde en çok 200 konu ve 2000 yanıt canlı kabul edilir. Eşitleme
  istek ve yanıtları, karşı tarafın okuduğu sınıra sığacak biçimde kurulur: çok büyüyen bir geçmiş
  eşitlemeyi durdurmaz, en yeniler önce gider.
- **Kendi cihazların arasındaki forum eşitlemesi** yerel ağda bir TCP kapısı açar; karşılıklı Ed25519
  kimlik doğrulaması ister, bir adresten en çok 4, toplamda 32 bağlantı işler.
- **Eklentilerin ağ iletileri** (`internal/eklentip2p`): gönderen başına arka arkaya 60, sonra saniyede bir
  ileti kabul edilir.
- **Eş değişimi** (`/and/pex/1.0.0`, `internal/network/degisim.go`): bir AND düğümü yalnızca bağlı
  olduğu AND düğümlerinin, onların kendi imzaladığı libp2p adres kayıtlarını (identify'da alınan
  zarf, aynen) verir. Alan taraf her kaydın imzasını ve imzalayan anahtarın kaydın anlattığı Peer
  ID'ye ait olduğunu doğrular: hiçbir düğüm başka bir düğüm adına adres uyduramaz. Kötü niyetli bir
  düğüm yalnızca kendi ürettiği kimlikler için kayıt verebilir (DHT'deki buluşma kaydıyla aynı
  güven düzeyi); bu da yanıt başına 24 kayıt, kayıt başına 16 adres ve 8 KiB ile sınırlıdır.
  Bağlantı-yerel, belirsiz ve çok noktaya yayın adresleri hiç çevrilmez; özel ağ adresleri yalnızca
  kayıtları veren eşle zaten özel bir ağ üzerinden konuşuluyorsa, loopback adresleri yalnızca o eş
  aynı makinedeyse kabul edilir: internetteki bir eş düğümü yerel ağındaki adresleri taramaya
  yönlendiremez. Bir eşin istekleri 20 saniyede birle, izlenen eş sayısı 1024 ile sınırlıdır;
  istek 512 bayt, yanıt 512 KiB, akış 15 saniyedir. Öğrenilen bir düğüm, ona gerçekten bağlanılıp
  AND protokolünü konuştuğu görülmeden bilinen eşler listesine yazılmaz.
- **Bilinen eşler** (`bilinen_esler.json`): yalnızca identify'ın AND senkron protokollerini
  bildirdiği bağlı düğümler yazılır; en çok 256 düğüm, düğüm başına 8 adres (en çok 2 röle adresi),
  30 gün. Okunamayan dosya kenara alınır.
- **Röle üzerinden sınırlı bağlantılar:** delik açma başarısız olunca iki düğüm arasında yalnızca
  süresi ve veri miktarı sınırlı bir röle bağlantısı kalabilir. Bunun üzerinden yalnızca özel
  mesaj akışı açılır (iki uç arasında şifreli; röle içeriği göremez); forum ve sohbet
  geçmişi senkronu ile dosya aktarımı açılmaz.
- Eşlerin identify'da bildirdiği sürüm metni ekrana basılmadan önce temizlenir ve 48 baytla kırpılır.

### Dosya aktarımı

- Bir dosya ancak kullanıcı onaylarsa alınır; onayı gösterecek bir eklenti çalışmıyorsa aktarım reddedilir.
- Gönderenin bildirdiği dosya adı hem onay penceresinde gösterilmeden hem diske yazılmadan önce temizlenir:
  yalnızca son yol bileşeni kalır, kontrol ve yazı yönü karakterleri (ör. uzantıyı gizleyen U+202E) atılır,
  Windows'ta geçersiz karakterler (`:` dahil — NTFS alternatif veri akışı) değiştirilir, sondaki nokta ve
  boşluklar silinir, aygıt adları (`CON`, `NUL`, `COM1`…) öneklenir.
- Parça düzeni doğrulanır: parça boyutu ve sayısı bildirilen toplam boyutla tutarlı olmalıdır; hiçbir parça
  onaylanan boyutun ötesine yazılamaz ve dosya ancak bütün parçalar gelip boyutu tuttuğunda tamamlanır.
- Onay tek bir aktarım içindir: eklentiye verilen onay kimliğini gönderen değil alıcıdaki AND rastgele üretir.
  Aynı aktarım kimliğiyle ikinci bir dosya başlatan bir eş, birincisi için verilen onayı kullanamaz. Bir eşin
  aynı anda en fazla 16 bekleyen isteği olabilir ve reddedilen aktarım 5 saniye boyunca yeniden sorulmaz.
- Yarım kalmış bir aktarım yalnızca aynı gönderen tarafından, aynı ad ve boyutla sürdürülebilir — başka bir
  eş, bir başkasının yarım aktarımını kendi verisiyle tamamlayamaz. Yarım parçalar ve devam kayıtları alınan
  dosyalardan ayrı, `dosyalar/.yarim` altında durur ve yazılacak yol kayıttan okunmaz: adını gönderenin seçtiği
  bir dosya (ör. `….state`) devam kaydı yerine geçip aktarımı başka bir yola yönlendiremez.
- Devam noktası ancak o noktaya kadarki veri diske işlendikten sonra yazılır; elektrik kesintisinden sonra
  sürdürülen aktarım eksik bir parçayı tamam saymaz.

### Terminal güvenliği

- Ağdan gelen her metin (konu başlıkları, gövdeler, adlar, eklenti çıktıları) ekrana basılmadan önce
  `pluginui.Safe` ile temizlenir: ANSI/OSC kaçış dizileri (pano yazma, bağlantı yönlendirme,
  imleç oynatma), C0/C1 kontrol karakterleri ve yazı yönü karakterleri atılır.
- Kütüphanelerin günlükleri (libp2p, mDNS) tam ekran arayüz açıkken terminale değil veri dizinindeki
  `and.log`'a yazılır.

### Otomatik güncelleme

- Güncellemeler yalnızca HTTPS üzerinden ve GitHub'ın alan adlarından indirilir; indirilen dosya sürümün
  `SHA256SUMS.txt`'sine karşı doğrulanır, doğrulama yapılamazsa güncelleme uygulanmaz.
- Otomatik güncelleme yalnızca sürüm imzalama anahtarı gömülü derlemelerde (resmi sürümler,
  `-X …/updater.UpdateSigningKeyHex=…`) çalışır ve özet dosyasının Ed25519 imzasını (`SHA256SUMS.txt.sig`)
  da doğrular. İmza olmadan, sürüme yazabilen biri binary'yi ve özet dosyasını birlikte değiştirebilirdi.
  Anahtarı gömülü olmayan bir derleme (kaynaktan derlenmiş, ör. `calistir.bat`) GitHub'a hiç sormaz ve
  kendini hiç değiştirmez. Sürüm iş akışı anahtarı kendisi gömer: genel anahtar depoda
  `.github/update-signing-pubkey.hex` dosyasında durur (gizli değildir, herkes denetleyebilir), özel anahtar
  `UPDATE_SIGNING_KEY` sırrındadır. Genel anahtar dosyası varken sır eksikse ya da eşleşmiyorsa sürüm
  yayınlanmaz; böylece imzasız, dolayısıyla güncellenemeyen bir sürüm çıkmaz. Kurulum komutları
  `.github/workflows/release.yml`'deki "Özet dosyasını imzala" adımındadır.
- İmza sürüm numarasını değil dosya özetlerini kapsar. Bu yüzden AND, imzalı özet dosyasında yayın
  etiketinin sürümünü taşıyan paketi (`AND-<etiket>-<os>-<arch>`) de arar; yoksa güncellemeyi reddeder.
  GitHub hesabını ele geçiren ama imza anahtarı olmayan biri, açığı bilinen eski bir sürümü yeni bir
  etiketle yayımlayıp kullanıcıları ona döndüremez.
- **Resmi eklentiler** sürüm arşivine girmez; kullanıcı `and eklenti kur <ad>` ya da Ayarlar ›
  Eklentiler ile kurar. AND yalnızca kendi sürümünün (gömülü sürüm etiketi) yayınından indirir: önce
  `SHA256SUMS.txt`'nin imzasını doğrular, sonra eklentinin bu bilgisayar için derlenmiş dosyasını ve
  manifest'ini o özetlere karşı denetler; tutmayan hiçbir şey diske yazılmaz. Program önce geçici bir
  dosyaya iner, `plugin.json` en son yazılır; yarım kalan bir kurulum eklenti sayılmaz. Kurulabilecek
  adlar koda gömülü bir listeyle (`pluginmgr.ResmiAdlar`) sınırlıdır; masaüstü arayüzü başka bir adı
  ya da yol içeren bir adı reddeder. İmza anahtarı gömülü olmayan (kaynaktan derlenmiş) bir AND resmi
  eklenti indirmez.
- AND güncellenince aynı sürümle yayınlanan eklentiler de güncellenir; her eklenti dosyası ve manifest'i
  aynı (imzası doğrulanmış) `SHA256SUMS.txt`'ye karşı denetlenir. Ayrı depodaki DeltaX de
  sürüm iş akışında derlenip aynı sürüme konur. Sürümde dosyası olmayan eklentilere
  (ör. üçüncü taraf) dokunulmaz; doğrulanamayan bir eklenti eski haliyle kalır. Yeni sürüm yeni bir izin
  isterse kullanıcıya bir sonraki açılışta yeniden sorulur.
- Sürüm imzalama genel anahtarı (Ed25519, hex):
  `40f36782755018ac90475013594691b41886813ab842148d537b4f44fddd89a4`. Bir sürümün
  `SHA256SUMS.txt.sig` dosyasını bu anahtarla kendin de doğrulayabilirsin. Anahtar değişirse bu
  satır ve `.github/update-signing-pubkey.hex` birlikte değişir; biri değişip öteki değişmediyse
  güvenme.
- Android APK'sı hep aynı kalıcı anahtarla imzalanır (sırlar: `ANDROID_KEYSTORE_BASE64`,
  `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`); Android bir güncellemeyi
  ancak aynı anahtarla imzalıysa kurar. Resmî depoda bu sırlar yoksa APK yayınlanmaz ve iş akışı
  imzayı `.github/android-cert-sha256.txt`'deki parmak iziyle karşılaştırır. İmza sertifikası
  (SHA-256): `bfe9dfff3394eec91ed1a22f579cf37b63756f61763da7b345ae79c076c4a3fe`. İndirdiğin APK'yı
  `apksigner verify --print-certs AND-android.apk` ile kendin de denetleyebilirsin.

### Masaüstü arayüzünün yerel sunucusu

`and --masaustu` arayüzü yerel bir HTTP sunucusundan sunar (bkz. `internal/masaustu/sunucu.go`):

- Yalnızca `127.0.0.1`'de, rastgele bir portta dinler. Pencere (ya da tarayıcı) adresteki tek
  kullanımlık, 256 bitlik bir açılış koduyla `HttpOnly`, `SameSite=Strict` bir oturum çerezi alır;
  kod ilk kullanımda silinir. Çerezi olmayan hiçbir istek (sayfanın kendisi dahil) yanıt almaz.
- `Host` başlığı tam olarak `127.0.0.1:<port>` olmalıdır (DNS yeniden bağlama). Durum değiştiren
  her istek özel bir `X-AND` başlığı taşımalıdır; başka bir kökenden gelen bir sayfa bunu CORS ön
  uçuşu olmadan gönderemez ve sunucu hiçbir kökene CORS izni vermez. `Origin` ya da
  `Sec-Fetch-Site` başka bir site gösteriyorsa istek reddedilir. İstek gövdesi 64 KB ile sınırlıdır.
- Sayfalar sıkı bir içerik güvenliği politikasıyla sunulur (`default-src 'none'`, yalnızca
  kendi kökeninden betik ve stil, satır içi betik yok, `frame-ancestors 'none'`). Ağdan gelen
  metinler arayüzde yalnızca metin düğümü olarak yazılır; HTML'i yorumlayan DOM API'lerinin
  kullanılmadığını bir test denetler. İçerikteki bağlantılar kullanıcı onaylayınca ve yalnızca
  `http`/`https` ise varsayılan tarayıcıda açılır.
- Windows'ta pencere, sistemin WebView2 bileşenini saf Go bir yükleyiciyle kullanır (gömülü bir
  DLL yoktur); geliştirici araçları ve web mesajlaşması kapalıdır.

### AND ile Giriş (web sitelerine giriş)

Web sitelerinin "AND ile kaydol" düğmesi (bkz. `internal/webgiris`, `giris/PROTOKOL.md`):

- **Yerel köprü:** Yalnızca `127.0.0.1`'de, 47391–47393 portlarından ilk boş olanda dinler;
  Ayarlar'dan kapatılınca hiç dinlemez. İstekteki köken `Origin` başlığıyla birebir aynı olmalıdır
  ve CORS izni yalnızca o kökene verilir; istek alanı kökenin kamu sonekine göre geçerli bir alan
  adı olmalıdır. Gövde 16 KB ile, köken başına dakikada 10 istekle ve aynı anda en çok 3 bekleyen
  onayla sınırlıdır. Kullanıcı onaylamadan hiçbir yanıtta kimlik ya da ad bulunmaz; ret yalnızca
  "reddedildi" döner. Onay penceresi en çok 3 dakika açık kalır.
- **Siteye özel kimlik:** Giriş belgesi (JWS, EdDSA), AND kimliğinin tohumundan ve sitenin alan
  adından HMAC-SHA256 ile türetilen bir anahtarla imzalanır; siteler kullanıcıyı birbirleriyle
  eşleştiremez. AND kimliği yalnızca kullanıcı seçerse, o siteye bağlı bir imzayla (`and_kanit`)
  paylaşılır. Belge 120 saniye geçerlidir; sitenin tek kullanımlık isteğinin kimliğini, nonce'unu ve
  kökenini taşır. Site kütüphaneleri belgeyi doğrular, isteği bir kez kullanır ve kodu kod başına 5
  denemeyle sınırlar.
- **`and://` ve kodla giriş:** Tarayıcı, şemayı açan sayfayı AND'a söylemez; bu yüzden AND siteyle
  yalnızca bağlantıdaki kökenin keşif belgesi üzerinden HTTPS ile konuşur ve kullanıcıdan sayfadaki
  8 karakterlik kodu karşılaştırmasını ister (kimlik avına karşı); bu yolda "hatırla" yoktur. İstekler
  yalnızca `https` (geliştirici kipinde `http://localhost`), yönlendirmesiz, 64 KB ve 10 saniyeyle
  sınırlıdır; özel, yerel ve link-local ağ adresleri bağlanma anında reddedilir (DNS yeniden
  bağlama).
- **Tek örnek devri:** Tarayıcının açtığı ikinci AND süreci bağlantıyı köprüdeki
  `POST /giris/v1/devir` ucuna, veri dizinindeki `giris_devir.anahtar` dosyasındaki (yalnızca sahibi
  okuyabilir, her açılışta yeni) anahtarla iletir; bu uca `Origin` başlıklı istekler reddedilir.
- **Onay ekranı:** Terminal arayüzünde onay ekranı açıldıktan sonraki ilk 0,7 saniyedeki tuşlar yok
  sayılır; başka bir şey yazarken açılan ekranı yazılan bir harf onaylayamaz ya da reddedemez.
  `enter` hiçbir zaman onaylamaz.

### Eklenti IPC güvenlik sınırları

- AND, eklenti API sunucusunu yalnızca `127.0.0.1` (localhost) üzerinde rastgele bir portta başlatır.
- `AND_API_ADDR`/`AND_API_TOKEN` ortam değişkenleri yalnızca AND tarafından başlatılan alt
  süreçlere iletilir; bu ana dinleyiciye yapılan her istek `X-And-Token` başlığıyla doğrulanır —
  doğru token'ı bilmeyen bir istek reddedilir.
- **İkinci, opt-in bir dinleyici** (Ayarlar › Eklentiler › VS Code bağlantısı ya da
  `AND_ENABLE_EXTERNAL_API=1` ile açılır, varsayılan kapalı; seçim `harici_baglanti.json`'da, 0600;
  bkz. `pluginapi/harici.go`, `pluginapi/externalpipe_windows.go` / `externalpipe_unix.go`) AND'ın kendi başlatmadığı
  süreçlerin (ör. `and-vscode` uzantısı) bağlanabilmesi için vardır. Bu dinleyicide bearer token
  YOKTUR — erişim kararını bir sır değil doğrudan işletim sistemi verir: Windows'ta sahibe özel bir
  security descriptor'lı (`D:P(A;;GA;;;OW)`) named pipe, Unix'te `0600` izinli bir domain socket.
  Yalnızca bu dinleyicide açık şekilde işaretlenmiş (`allowExternal:true`) route'lara erişilebilir —
  varsayılan kapalıdır (bkz. `pluginapi/api.go`'daki `routeTable()`).
- **Eklenti izinleri:** Her eklenti başlatılırken kendi anahtarını alır; anahtar yalnızca eklentinin
  `plugin.json`'da istediği ve kullanıcının ilk açılışta onayladığı izinleri taşır, eklenti kapanınca
  geçersizleşir. İzinler: özel mesajlar (`dm`), dosya aktarımı (`file`), genel sohbete yazma (`chat`),
  forumda konu ve yanıt (`forum`), moderasyon (`moderation`), tema (`theme`).
  Herkese açık içeriği okumak (kimlik, eşler, forum, genel sohbet) izin istemez. Verilmemiş
  bir izni gerektiren istek `403` ile reddedilir. AND'ın kendi tam yetkili anahtarı hiçbir eklentiye
  verilmez. Onaylar `plugins_state.json`'da durur ve Ayarlar › Eklentiler'de `r` ile geri alınır;
  eklenti bir güncellemede yeni bir izin isterse yeniden sorulur. Her uç noktanın hangi izni
  gerektirdiği `routeTable()`'da yazılıdır ve bir test her uç noktanın bilinçli bir izin taşıdığını denetler.
- **Dışarıdan kurulan eklentiler** (`and eklenti kur`, bkz. [EKLENTILER.md](EKLENTILER.md)): paket
  kurulurken hiçbir program çalıştırılmaz; programın platformu dosya başlığından (PE/ELF/Mach-O)
  okunur. Arşivlerde paketin dışına çıkan yollar (`..`, mutlak yollar, sürücü harfleri, Windows aygıt
  adları), sembolik/sabit bağlantılar ve aygıt dosyaları reddedilir; açılmış boyut 512 MB, dosya sayısı
  4000 ile sınırlıdır. Adresten kurulum yalnızca https'tir (yönlendirmeler dahil); `--sha256` verilirse
  arşivin özeti eşleşmelidir. Resmi eklentilerin ve AND'ın klasöründeki eklentilerin adları (harf
  büyüklüğü fark etmeksizin) dışarıdan kullanılamaz. Kurulan eklenti veri dizinindeki `eklentiler/<ad>/`'a gider;
  `eklentiler/kurulumlar.json` programın ve `plugin.json`'ın SHA-256'sını tutar ve AND her başlatmadan
  önce ikisini yeniden denetler: kurulumdan sonra değişen (ya da kaydı olmayan) bir eklenti başlatılmaz.
  İlk kurulum aynı adla daha önce verilmiş izin onaylarını siler; güncelleme korur. AND'ın güncelleyicisi
  dışarıdan kurulan eklentilere dokunmaz. Onay ekranı bu eklentilerin AND geliştiricileri tarafından
  incelenmediğini söyler.
- İzinler yalnızca AND'ın API'sini sınırlar: bir eklenti kullanıcının hesabıyla çalışan sıradan bir
  programdır ve işletim sisteminin ona verdiği her şeye (dosyalar, ağ) erişebilir. Kötü niyetli bir
  eklentinin kullanıcı kurduktan sonra yaptıkları bu politikanın kapsamında değildir; kurulumu
  atlatıp kullanıcının onaylamadığı bir programı çalıştırmak ya da izin denetimini aşmak kapsamdadır.
- Anahtar aramaları ham anahtarın değil SHA-256 özetinin üzerinden yapılır; sunucuların başlık okuma
  süresi ve başlık boyutu sınırlıdır, istek gövdeleri her uç noktada boyutla sınırlıdır ve yazma
  işlemleri hız sınırına tabidir.
- Güven modeli: harici dinleyici için aynı işletim sistemi kullanıcısı = güvenilir (VS Code eklentisi
  AND'ın kendi arayüzüyle eşdeğer erişime sahiptir). AND'ın başlattığı eklentiler ise yalnızca
  onaylanan izinlerle sınırlıdır. Farklı kullanıcı hesaplarının erişemeyeceği yerel iletişimdir; ağa
  açık değildir.

### Yerel depolama

- `identity.dat`, `founder.key`, `bans/` içindeki dosyalar `0o600` izniyle oluşturulur (yalnızca sahibi okuyabilir).
- SQLite veritabanı şifrelenmeden yerel dosya sisteminde saklanır; cihaz güvenliği kullanıcının sorumluluğundadır.
- `taslaklar_*.json` ve `yanit_taslaklari.json` dosyaları düz metin; hassas içerik taslak olarak kaydedilmemelidir.
- `yedek/` dizinindeki veritabanı yedekleri de `forum.db` gibi şifresizdir (günlükler en çok 3, sürüm yükseltmesi öncesindekiler en çok 7 gün tutulur).
- `kimlik_ozeti.json` yalnızca bu cihazda son açılan kimliğin açık anahtarını ve görünen adını (ikisi de zaten herkese açık) tutar; kurtarma kodu girilirken yazım hatasını fark etmek içindir, gizli bilgi içermez.
- Kurtarma koduyla geri yüklemede (giriş ekranında `ctrl+r`) şifresi unutulan `identity.dat` silinmez, `identity.dat.eski-<tarih>` olarak kenara alınır; o dosya eski şifreyle şifreli kalır.
- Aynı veri dizinini aynı anda yalnızca bir AND kullanabilir (`and.kilit`, işletim sistemi kilidi); ikinci bir AND açılmaz. Böylece iki süreç birbirinin kaydettiklerinin üzerine yazamaz.

### Bilinen sınırlamalar

- **İçerik kalıcılığı:** Ağda yayılan içerik geri alınamaz; silme mesajları yalnızca TTL dolmadan önce çalışır ve tüm peer'ların uygulamasına bağlıdır.
- **Bootstrap güveni:** DHT bootstrap node'ları kimlik doğrulaması yapılmadan kullanılır; Sybil saldırısına karşı ek koruma yoktur.
- **AND ile Giriş köprüsü paylaşımı:** Loopback aynı bilgisayardaki bütün işletim sistemi kullanıcılarınca paylaşılır; iki kullanıcı aynı anda AND çalıştırırsa birinin tarayıcısı ötekinin AND'ına ulaşabilir (o kullanıcı onay penceresini görür ve reddedebilir). Aynı bilgisayardaki kötü amaçlı yazılım kapsam dışıdır.
- **DHT sansürü (GO-2024-3218):** go-libp2p-kad-dht'de düzeltmesi olmayan bilinen bir açık, saldırganın DHT'deki sağlayıcı kayıtlarını bastırarak eş keşfini zorlaştırmasına izin verir. İçeriğin kendisi etkilenmez (her ileti imzalıdır); en kötü durumda bazı eşler birbirini DHT üzerinden bulamaz. mDNS ile yerel ağdaki eşler ve zaten bağlı olanlar etkilenmez. govulncheck'in bildirdiği tek açıktır; düzeltme yayınlanınca güncellenecek.
- **DM şifrelemesi:** Özel mesajlar gönderenden alıcıya doğrudan bir libp2p akışıyla gider ve bağlantı iki uç arasında Noise ile şifrelenir: bağlantı bir röle üzerinden kurulsa bile röle yalnızca şifreli veri görür, alıcının kimliği el sıkışmada doğrulanır. Açık metin yalnızca iki uçtaki AND süreçlerinde ve `dm` izni verilmiş eklentilerde bulunur. Kimin kiminle ne zaman konuştuğu (üst veri) röleden ve ağı izleyen birinden gizlenmez.
- **DM geçmişi:** AND son 500 özel mesajı (eklentilerin makine mesajları ayrıca en fazla 300), giden kutusunu ve konuşma başına okundu bilgisini `dm_gecmis.bin`'de saklar. Yer dolunca önce hiç yazmadığın kişilerin mesajları düşer (tür başına en çok 100 kayıt tutarlar), sonra en çok kaydı olan konuşmanın en eskileri: tanımadığın biri art arda mesaj atarak konuşmalarını silemez. Bir eşten arka arkaya en çok 600, sonra dakikada 120 mesaj kabul edilir. Dosya, kimliğin özel anahtarından HKDF ile türetilen bir anahtarla AES-256-GCM şifrelidir; kimlik dosyası parolayla korunduğundan geçmiş de ancak AND'a giriş yapılabildiğinde okunur. Başka bir kimlikle açılan dosyanın üzerine yazılmaz, `.okunamadi-<tarih>` uzantısıyla kenara alınır (önceden kenara alınmış kopyalar ezilmez; dosya kenara alınamazsa geçmiş o oturumda diske hiç yazılmaz). `AND_DM_GECMISI=0` ile geçmiş yalnızca bellekte tutulur. Geçmişi eklenti API'si (`/api/v1/dm/history`) üzerinden yalnızca `dm` izni onaylanmış eklentiler (ve `AND_ENABLE_EXTERNAL_API=1` iken harici süreçler) okuyabilir.
- **Giden kutusu:** Ulaşılamayan bir alıcıya gönderilen özel mesaj (eklenti isterse) şifreli geçmiş dosyasında bekler ve alıcı bağlandığında gönderilir; bir haftada gidemezse "gönderilemedi" olarak işaretlenir.
- **Tek kurucu anahtarı:** Tüm moderasyon yetkisi tek bir kurucu Ed25519 anahtarına dayanır — çoklu imza, yedek kurucu ya da anahtar döndürme (rotation) mekanizması yoktur. Kurucunun `identity.dat`'ı kaybolur/çalınırsa, moderasyon yetkisi kalıcı olarak devredilemez hale gelir; bu, `identity.dat`'ın (ve varsa yedeklerinin) güvenliğini kritik önemli kılar.
- **Moderatör sertifikası dağıtımı:** Kurucunun verdiği sertifika moderasyon kanalında `grant` mesajıyla yayımlanır; her düğüm kurucu imzasını doğrulayıp saklar. Kurucunun düğümü bildiği sertifikaları ve iptalleri, moderatörün düğümü kendi sertifikasını düzenli olarak yeniden yayımlar. Sertifika tek başına yetki vermez: her moderatör işlemi moderatörün kendi özel anahtarıyla da imzalanmalıdır. Bir düğüm, o sırada çevrimiçi olan düğümlerin hiçbiri sertifikayı yayımlamıyorsa onu geç öğrenebilir.
- **Yerel denetim geçmişi tahrif edilebilir:** `mod_history.json` imza doğrulamalı değildir, yalnızca yerel bir kayıt kolaylığıdır; diskine erişimi olan biri bu dosyayı düzenleyebilir/silebilir. Gerçek ban/unban kararlarının kendisi (ağa yayılan `BanMsg`/`UnbanMsg`) her zaman imzalıdır ve bundan etkilenmez.

---

## Teşekkür

Güvenli bir AND topluluğu inşa etmeye katkıda bulunan araştırmacılara teşekkür ederiz.  
Sorumlu açıklama ilkesine uyan tüm güvenlik araştırmacıları projenin SECURITY.md dosyasında adlarıyla anılır.
