# AND ile Giriş (AND ile kaydol / giriş yap) — Tasarım

Tarih: 2026-12-03.

## Amaç

Kullanıcının isteği: "web sitelerinin kolayca kendi sistemine ekleyebileceği bir **AND ile kayıt ol**
sistemi tasarla, profesyonel olsun." Herhangi bir web sitesi birkaç satırla bir **"AND ile kaydol / giriş
yap"** düğmesi ekler; ziyaretçi parola, e-posta ya da form olmadan, AND kimliğiyle tek tıkla hesap açar ve
giriş yapar. Site, karşısındakinin gerçekten o kimlik olduğunu kriptografik olarak doğrular. "Google ile
giriş" gibi, ama merkezi bir sunucu olmadan ve gizliliği öne alarak.

Neden AND ile giriş: kullanıcı için parola yok, form yok, tek tık; hesapların anahtarı AND kimliği olduğu
için AND'ın kurtarma kodu (32 hane ya da 12 kelime) bütün site hesaplarını da geri getirir. Site için
parola saklama ve sıfırlama derdi yok, doğrulanabilir kimlik var, entegrasyon birkaç satır.

## Kararlar (konuşmada verildi)

- **E-posta yok.** Kullanıcı "e-postaya gerek yok" dedi. AND e-posta toplamaz, saklamaz, siteye
  vermez (AND'ın `GIZLILIK.md`'deki "e-posta ya da telefon istenmez" sözü korunur). Siteye giden: bir
  kullanıcı kimliği ve kullanıcı izin verirse görünen ad. E-posta isteyen site onu kendisi sorar; bu
  protokolün dışındadır.
- **Kimlik: varsayılan siteye özel, isteğe bağlı gerçek AND kimliği** ("karışık" yol). Her siteye ayrı
  ama sabit bir kimlik verilir (Apple/Facebook/Microsoft gibi; siteler kullanıcıyı birbirleriyle
  eşleştiremez). Bir site gerçek AND kimliğini (Peer ID) isterse kullanıcı bunu onay penceresinde açıkça
  görür ve kendisi karar verir (GitHub gibi).
- **Tarayıcı ↔ AND köprüsü: yol 1 + yol 2**, tarayıcı eklentisi yok:
  - Yol 2 — **yerel köprü**: sayfa, bilgisayardaki AND'a `127.0.0.1` üzerinden doğrudan bağlanır.
  - Yol 1 — **`and://` bağlantısı + eşleşme kodu**: AND'ı açar/başlatır; AND imzalı yanıtı sitenin
    sunucusuna kendisi yollar; aynı kod başka cihazdan (telefon) gelen giriş için de kullanılır.

## Hedefler

- Bir site, belgelere bakarak **15 dakikada** entegre edebilir: bir `<script>`, bir düğme öğesi ve
  sunucuda hazır kütüphaneden birkaç satır.
- Hazır sunucu kütüphaneleri: **Go, Node.js, PHP, Python** (tek dosya, kopyalanıp kullanılabilir).
- Ziyaretçi deneyimi: düğme → AND'da onay penceresi → sayfa kendiliğinden giriş yapar. Yeni sekme, kod
  yazma ya da form yok (aynı cihazda).
- Telefondaki ziyaretçi, ekrandaki kodu bilgisayarındaki AND'a yazarak giriş yapabilir.
- Siteler arası takip yok (varsayılan siteye özel kimlik).
- Yerel köprüde oltalamaya dayanıklılık: imza, tarayıcının bildirdiği gerçek sayfa kökenine bağlıdır.
- AND'da **Bağlı siteler** listesi: kullanıcı hangi sitelere ne paylaştığını görür, hatırlamayı kaldırır.
- Profesyonel bitiş: biçimi belirli protokol belgesi, test vektörleri, iki dilli (TR/EN) geliştirici
  rehberi, çalışan örnek site, AND'ın 6 dilinde düğme ve onay metinleri.

## Hedef dışı

- E-posta, telefon, doğrulanmış e-posta servisi.
- Tarayıcı eklentisi (yol 3). Protokol, ileride eklenebilecek biçimde taşıyıcıdan bağımsızdır.
- macOS'ta `and://` kaydı (`.app` paketi gerektirir); macOS'ta yerel köprü ve kodla giriş çalışır.
- npm/Packagist/PyPI'ya ve wordpress.org'a paket yayını, canlı demo sunucusu (sonraki adımlar; yayın
  kullanıcının hesaplarını ister). WordPress eklentisi bu projede zip olarak yapılır.
- Sitenin kullanıcıyı AND ağına (forum, sohbet) bağlaması; site yalnızca kimliği alır.
- OAuth/OpenID Connect sağlayıcısı olmak (merkezi sunucu gerektirir).

## Olmaması gerekenler

- AND kimliğinin gizli anahtarının ya da kurtarma kodunun bilgisayardan çıkması.
- Kullanıcının onayı olmadan herhangi bir siteye bilgi gitmesi; bir sitenin kullanıcıdan habersiz giriş
  yaptırabilmesi.
- Siteye özel kimliğin AND kimliğine ya da başka bir sitedeki kimliğe bağlanabilmesi (kullanıcı gerçek
  kimliğini paylaşmayı seçmedikçe).
- AND'ın kendi imzaladığı bir şeyin (forum gönderisi, sohbet, eklenti imzası) bir giriş belgesi yerine
  geçebilmesi ya da tersi.
- Herhangi bir web sayfasının, kullanıcı hiçbir şey yapmadan "AND kurulu mu, kim" bilgisini öğrenmesi.
- Entegrasyonun bir siteye zor gelmesi (yapılandırma dosyaları, anahtar kaydı, hesap açma).

## Kısıtlar

- AND yalnızca masaüstünde çalışır (Windows, Linux; macOS tarayıcı penceresiyle). Merkezi sunucu yok.
- Tarayıcılar sayfanın bilgisayardaki uygulamalarla konuşmasını kısıtlar: Chrome 142'den beri genel bir
  sitenin `127.0.0.1`'e isteği, site başına bir kez **"loopback-network" izin sorusu** çıkarır (izin
  verilmezse istek başarısız olur). Eski Chrome'lar "Private Network Access" ön kontrolü ister
  (`Access-Control-Allow-Private-Network: true`).
- Özel URL şeması (`and://`) ile açılan uygulamaya tarayıcı, bağlantıyı hangi sayfanın açtığını söylemez;
  bu yüzden yol 1 oltalamaya karşı tam korumalı değildir (TV'lerdeki "kodla giriş" gibi).
- AND kimliği Ed25519'dur; Peer ID açık anahtarı içerir (`12D3KooW…`, identity multihash + protobuf).
  Kimliğin gizli anahtarı `internal/crypto.Identity.PrivateKey()`'tedir; kurtarma koduyla geri yüklenir.
- AND her yeni kullanıcı metnini `dil.T` ile ve 5 çeviriyle (en, de, es, fr, ru) taşır; README.md (EN) ve
  README.tr.md (TR) birlikte güncellenir; yerelde saklanan her yeni veri `GIZLILIK.md` tablosuna yazılır.
- AND deposunda başka bir oturumun commit'lenmemiş **bildirim** çalışması var (`cmd/and`,
  `internal/masaustu`, `pluginapi`, `dil/ceviriler/tui.json`); bu iş aynı dosyalara dokunur (bkz.
  Uygulama sırası).

## Yaklaşımlar

Tarayıcının bilgisayardaki AND'a ulaşması için üç yol düşünüldü:

1. **`and://` bağlantısı + eşleşme kodu.** Düğme `and://giris?…` açar; işletim sistemi AND'ı açar ya da
   öne getirir; AND onay sorar ve imzalı yanıtı sitenin sunucusuna HTTPS ile kendisi yollar; sayfa sunucuyu
   yoklayıp giriş yapar. Her tarayıcıda çalışır, AND kapalıyken de açar, kodla başka cihazdan da kullanılır.
   Zayıf yanı: sahte bir site gerçek bir isteği aktarabilir (yalnızca arayüzle zorlaştırılır).
2. **Yerel köprü.** Sayfa `http://127.0.0.1:<port>`'taki AND'a doğrudan istek yapar; tarayıcı `Origin`
   başlığıyla sayfanın gerçek kökenini bildirir; AND imzayı o kökene bağlar. En akıcı ve oltalamaya
   dayanıklı yol; ama Chrome site başına bir kez izin sorar ve AND'ın açık olması gerekir.
3. **Tarayıcı eklentisi + native messaging.** En güvenli ve akıcı; ama her kullanıcıya her tarayıcıda
   eklenti kurdurmak ve mağaza yayını gerekir.

**Seçilen: 1 ve 2 birlikte** (kullanıcının kararı). Tarayıcı kodu önce yerel köprüyü dener; AND kapalıysa
ya da izin verilmezse `and://`'ye geçer. İkisi aynı imzalı belgeyi üretir; site tek bir doğrulama
çağrısıyla ikisini de kabul eder. Belge biçimi taşıyıcıdan bağımsız olduğu için yol 3 ileride sitelere
dokunmadan eklenebilir.

## Genel görünüm

```
 Tarayıcı (site sayfası)                AND (kullanıcının bilgisayarı)          Site sunucusu
 ───────────────────────                ─────────────────────────────          ─────────────
 and-giris.js  ──(1) baslat ───────────────────────────────────────────────▶  kütüphane: istek üret
               ◀───────────── istek (id, nonce, kod) ──────────────────────
 Yol 2: ──POST istek──▶ yerel köprü ── onay penceresi ── imzalı belge ──▶ sayfa ──dogrula──▶ kütüphane
 Yol 1: ──and://giris?site&kod──▶ AND ── keşif + istek getir (HTTPS) ──────────▶ kütüphane
                                     ── onay penceresi ── imzalı belge (HTTPS POST) ──▶ kütüphane
        sayfa ──durum yokla──────────────────────────────────────────────────▶ "tamam" → oturum
```

Bileşenler:

- **AND çekirdeği:** yerel köprü sunucusu, `and://` şeması kaydı ve tek örnek devri, siteye özel anahtar
  türetme ve imzalama, onay penceresi (masaüstü + terminal), kodla giriş, Bağlı siteler, ayarlar.
- **`giris` paketi (Go, herkese açık):** protokol türleri, belge üretimi (AND kullanır) ve doğrulama
  (Go siteleri kullanır), Peer ID'den anahtar çıkarma, test vektörleri.
- **Tarayıcı kitaplığı `and-giris.js`:** düğme, akış, bekleme paneli, kod gösterimi, 6 dil.
- **Sunucu kütüphaneleri:** Go, Node.js, PHP, Python — aynı uç noktalar ve aynı doğrulama kuralları.
- **Örnek site + geliştirici rehberi** (TR/EN) ve AND web sitesinde bir geliştirici sayfası.

## Protokol (sürüm 1)

### Kavramlar

- **Köken (origin):** sitenin `şema://ana-bilgisayar[:port]`'u, ör. `https://ornek.com`. Yalnızca `https`;
  geliştirme için `http://localhost` ve `http://127.0.0.1` (AND'da "geliştirici kipi" açıksa).
- **Alan:** kimliğin bağlı olduğu ad, WebAuthn'deki rpId gibi. Varsayılan kökenin ana bilgisayarıdır;
  site üst alan adını seçebilir (`giris.ornek.com` → `ornek.com`), ama alan kökenin ana bilgisayarı ya da
  onun bir üst alanı olmalı ve bir kamu soneki (`com`, `co.uk`, `github.io`…) olmamalıdır
  (`golang.org/x/net/publicsuffix`). Aynı alanı kullanan alt alan adları aynı kullanıcı kimliğini görür.
- **İstek:** sitenin sunucusunun ürettiği, tek kullanımlık giriş isteği.
- **Giriş belgesi:** AND'ın imzaladığı, kullanıcıyı tanıtan kısa ömürlü belge (JWS, aşağıda).

### Keşif belgesi (yalnızca yol 1 için)

`GET https://<köken>/.well-known/and-giris.json`

```json
{
  "surum": 1,
  "ad": "Örnek Mağaza",
  "istek_adresi": "https://ornek.com/and-giris/istek",
  "yanit_adresi": "https://ornek.com/and-giris/yanit"
}
```

AND iki adresin de keşif belgesiyle aynı kökende olduğunu denetler. `ad` yalnızca bilgi içindir; onay
penceresinde her zaman **alan adı** büyük gösterilir (ad sahte olabilir).

### İstek

Site sunucusu üretir (kütüphanenin `baslat` işlevi), tarayıcıya ve gerekirse AND'a verir:

```json
{
  "surum": 1,
  "id": "q3Jt9…",                     // 128 bit rastgele, base64url
  "nonce": "Zk1x…",                   // 256 bit rastgele, base64url
  "koken": "https://ornek.com",
  "alan": "ornek.com",
  "ad": "Örnek Mağaza",
  "istenenler": ["ad"],               // "ad" ve/veya "and_kimligi"; boş olabilir
  "zorunlu": [],                      // istenenlerden zorunlu olanlar
  "kod": "K7Q4-M2XD",                 // yol 1 için eşleşme kodu
  "bitis": "2026-12-03T10:05:00Z"     // en çok 10 dakika
}
```

- **Eşleşme kodu:** Crockford base32 alfabesinden 8 karakter (40 bit), `XXXX-XXXX` biçiminde gösterilir;
  büyük/küçük harf ve `O/0`, `I/1/L` karışıklığına dayanıklı okunur. Sayfada ve AND'ın onay penceresinde
  aynı kod görünür.

### Siteye özel anahtar

```
tohum  = HMAC-SHA256(anahtar = kimliğin Ed25519 tohumu (32 bayt),
                     ileti   = "AND-GIRIS/site-anahtari/1" || 0x00 || alan)
anahtar = Ed25519.NewKeyFromSeed(tohum)
kullanıcı kimliği (sub) = base64url(açık anahtar)   // 43 karakter, dolgusuz
```

- Sabittir: aynı AND kimliği + aynı alan → her zaman aynı kimlik; kurtarma koduyla geri yüklenen kimlik
  bütün site kimliklerini geri getirir.
- Bağlanamaz: farklı alanların anahtarları birbirinden ya da AND kimliğinden çıkarılamaz (HMAC bir PRF).
- Bu anahtar yalnızca giriş belgesi imzalar; başka hiçbir şey imzalamaz.

### Giriş belgesi (JWS Compact, EdDSA)

Standart JWT kütüphaneleri doğrulayabilsin diye JWS Compact (`başlık.yük.imza`) kullanılır.

Başlık: `{"alg":"EdDSA","typ":"and-giris+jwt"}`

Yük:

```json
{
  "surum": 1,
  "iss": "and",
  "sub": "<siteye özel açık anahtar, base64url>",
  "aud": "https://ornek.com",
  "alan": "ornek.com",
  "istek": "<istek id>",
  "nonce": "<istek nonce>",
  "kanal": "yerel",                    // "yerel" = köken tarayıcıdan doğrulandı; "baglanti" = and:// / kod
  "iat": 1764756000,
  "exp": 1764756120,                   // iat + 120 sn
  "name": "Umut",                      // yalnızca kullanıcı paylaştıysa
  "and_id": "12D3KooW…",               // yalnızca site istediyse ve kullanıcı paylaştıysa
  "and_kanit": "<base64url imza>"      // and_id varsa
}
```

İmza, siteye özel anahtarla `ASCII(başlık.yük)` üzerinedir (JWS kuralı).

**Gerçek AND kimliği kanıtı (`and_kanit`):** AND kimliğinin kendi anahtarıyla

```
imzalanan = "AND-GIRIS-KIMLIK/1" || 0x00 || alan || 0x00 || sub
```

imzalanır. Alan ayırıcı, AND'ın kendi imzaladığı hiçbir şeyin (forum, sohbet, `AND-EKLENTI-IMZA/1`
eklenti imzaları, libp2p) bu önekle başlamadığını garanti eder. Kanıt "bu AND kimliği, bu alandaki bu site
kimliğinin sahibidir" der; site Peer ID'den açık anahtarı çıkarıp doğrular (DeltaX'in
`ed25519PeerAnahtari` yöntemiyle: base58btc, önek `00 24 08 01 12 20`, 32 bayt anahtar).

### Sitenin doğrulama kuralları (bütün kütüphaneler aynı)

1. JWS'i ayrıştır; `alg` = `EdDSA`, `typ` = `and-giris+jwt`; `sub`'u 32 baytlık açık anahtar olarak çöz ve
   imzayı onunla doğrula.
2. `iss` = `and`, `surum` = 1, `aud` = sitenin kendi kökeni, `alan` = sitenin yapılandırdığı alan.
3. `istek` ve `nonce`, saklanan açık bir istekle eşleşir; istek süresi geçmemiş ve kullanılmamış;
   eşleşince istek **kullanıldı** işaretlenir (tekrar oynatma koruması).
4. `iat` ≤ şimdi + 60 sn ve `exp` ≥ şimdi − 60 sn (saat kayması payı).
5. Site `yalnizYerel` istediyse `kanal` = `yerel`.
6. `and_id` varsa: Peer ID'den anahtar çıkar, `and_kanit`'ı doğrula; olmuyorsa belgeyi reddet.
7. Zorunlu istenenler yoksa reddet.

Sonuç: `{ kimlik: sub, ad?, andKimligi?, kanal }`. Site hesabı `sub` (ya da kendi seçimiyle `and_id`)
üzerinden bulur ya da açar.

## Akışlar

### Yol 2 — yerel köprü (önce denenir)

1. Kullanıcı düğmeye basar. `and-giris.js` sunucudan istek alır: `POST /and-giris/baslat`.
2. `and-giris.js`, `POST http://127.0.0.1:<port>/giris/v1` (gövde: istek) yapar; portlar sırayla denenir.
   Chrome ilk seferde bu site için "loopback-network" izni sorar.
3. AND, `Origin` başlığını isteğin `koken`'iyle karşılaştırır (eşit değilse reddeder), alanı denetler,
   onay penceresini açar. Yanıt, kullanıcı karar verene dek bekletilir (en çok 3 dakika).
4. Onaylanınca AND giriş belgesini (`kanal: "yerel"`) yanıt olarak döner; reddedilince `{"hata":"reddedildi"}`.
5. `and-giris.js` belgeyi `POST /and-giris/dogrula` ile sunucuya verir; kütüphane doğrular, sitenin
   `girisYapildi` işlevini çağırır (oturum açma sitenin işidir), sayfa yönlendirilir.

Bağlantı reddedilirse (AND kapalı, izin yok) ya da 1,5 saniyede yanıt başlamazsa yol 1'e geçilir.

### Yol 1 — `and://` + kod

1. Aynı istek. `and-giris.js` bekleme panelini açar (kodu gösterir) ve
   `and://giris?site=<köken>&kod=<kod>&kesif=<keşif adresi>` açar. Tarayıcı ilk seferde "AND açılsın mı?" sorar ("her zaman izin ver" kutusuyla).
2. AND (açık değilse başlar; açıksa devralır): keşif belgesini getirir, `GET <istek_adresi>?kod=<kod>`
   ile isteği alır, köken ve alanı denetler, onay penceresini açar.
3. Onaylanınca giriş belgesini (`kanal: "baglanti"`) `POST <yanit_adresi>` ile sunucuya yollar ve
   sonucu gösterir: "Giriş tamamlandı, tarayıcına dönebilirsin" ya da sitenin döndüğü hata.
4. Sayfa `GET /and-giris/durum?id=<id>` yoklar (1 sn aralıkla; uzun yoklama da olabilir); kütüphane
   belgeyi doğrulayıp oturumu **isteği başlatan tarayıcıya** açar (durum çağrısı, istekle aynı tarayıcı
   oturumuna bağlıdır).

**Başka cihazdan:** bekleme panelinde "Bilgisayarındaki AND'da **Siteye giriş** › `ornek.com` ·
`K7Q4-M2XD`" yazar. Kullanıcı AND'da alan adını ve kodu girer; 2. adımdan devam edilir. (QR yok:
masaüstü uygulaması QR okuyamaz.)

**AND kurulu değilse:** `and://` açılınca odak 2,5 saniyede değişmezse panel "AND kurulu değil mi?
İndir" bağlantısını (AND web sitesi) gösterir.

## AND tarafı

### Yerel köprü sunucusu

- `127.0.0.1` üzerinde, sırayla denenen sabit portlar: **47391, 47392, 47393** (ilk boş olan). Yalnızca
  loopback; dış ağdan erişilemez.
- Uç nokta: `POST /giris/v1` (istek) ve `OPTIONS` (ön kontrol). Başka uç nokta yanıtlamaz (404, gövdesiz).
- CORS: yalnızca `Origin` başlığı olan ve `https://` (ya da geliştirici kipinde `http://localhost`)
  kökenlere `Access-Control-Allow-Origin: <origin>`; ön kontrolde
  `Access-Control-Allow-Private-Network: true`.
- Kullanıcı karar vermeden yanıt dönmez; geçersiz istekler tek tip kısa hatayla reddedilir. Kimlik ya da
  ad, onay olmadan hiçbir yanıtta yer almaz. Sayfa kapanır ya da bağlantı koparsa açık onay penceresi
  kendiliğinden kapanır.
- Köprü, AND masaüstünde de terminal kipinde de çalışır.
- Sınırlar: gövde ≤ 16 KB; köken başına aynı anda 1 bekleyen istek, dakikada 10; toplamda aynı anda en
  çok 3 bekleyen onay (fazlası `429`).
- Ayarlar'dan kapatılabilir ("Web siteleriyle giriş" anahtarı; varsayılan açık). Kapalıyken port
  dinlenmez ve `and://` istekleri "kapalı" bildirimiyle reddedilir.
- **Geliştirici kipi** (aynı ayar sayfasında, varsayılan kapalı): `http://localhost` ve
  `http://127.0.0.1` kökenlerine ve AND'ın bu adreslere ağ isteği yapmasına izin verir; örnek site ve
  yerel geliştirme için. Açıkken onay penceresinde "geliştirici kipi" etiketi görünür.
- Bilinen sınır: loopback aynı bilgisayardaki bütün işletim sistemi kullanıcılarınca paylaşılır; iki
  kullanıcı aynı anda AND çalıştırırsa bir kullanıcının tarayıcısı ötekinin AND'ına ulaşabilir (o
  kullanıcı onay penceresini görür ve reddedebilir). Aynı bilgisayardaki kötü amaçlı yazılım kapsam
  dışıdır.

### `and://` şeması ve tek örnek devri

- **Windows:** her açılışta `HKCU\Software\Classes\and` altına `URL Protocol` ve
  `shell\open\command = "<and.exe yolu>" --giris "%1"` yazılır (yol değişirse güncellenir; yönetici
  izni gerekmez). Ayardan kapatılınca kayıt silinir.
- **Linux:** `~/.local/share/applications/and-giris.desktop` (`MimeType=x-scheme-handler/and;`) ve
  `xdg-mime default`.
- **macOS:** yok (kodla giriş ve yerel köprü çalışır).
- `and --giris <bağlantı>`: AND açık değilse normal başlar (masaüstü) ve bağlantıyı açılıştan sonra
  işler. AND zaten açıksa (veri dizini kilitli), bağlantıyı yerel köprüdeki **devir** uç noktasına
  (`POST /giris/v1/devir`) iletir ve çıkar. Devir, veri dizinindeki `giris_devir.anahtar` dosyasındaki
  (0600, her açılışta yeni) rastgele değeri başlıkta ister; web sayfaları bu dosyayı okuyamaz ve bu uç
  noktaya `Origin` başlıklı istekler reddedilir.

### Onay penceresi

Masaüstünde AND penceresi öne gelir ve bir diyalog açılır; terminal kipinde aynı içerik bir ekran olarak
gösterilir (`y`/`n`).

```
┌ ornek.com hesap açmak istiyor ───────────────────────┐
│  Örnek Mağaza                         Kod: K7Q4-M2XD  │
│  ✓ Tarayıcın bu isteğin ornek.com'dan geldiğini       │
│    doğruladı                    (yalnızca yerel kanal) │
│  Paylaşılacaklar:                                      │
│   ☑ Görünen ad      Umut                               │
│   ☐ AND kimliğin    12D3…kQ   (site istiyor)           │
│   · Bu siteye özel kimlik (siteler seni eşleştiremez)  │
│  ☐ Bu siteyi hatırla                                   │
│                              [Vazgeç]   [Kaydol]       │
└────────────────────────────────────────────────────────┘
```

- Başlık "hesap açmak istiyor" (ilk kez) ya da "giriş yapmak istiyor" (Bağlı siteler'de varsa).
- `baglanti` kanalında bir uyarı satırı: "Bu isteği tarayıcında ornek.com'da sen başlattıysan ve sayfadaki
  kod bununla aynıysa onayla."
- Zorunlu istenenlerin kutusu kaldırılamaz; kullanıcı vazgeçebilir.
- **Hatırlama:** yalnızca `yerel` kanalda geçerlidir. Hatırlanan siteye sonraki girişlerde, istenenler
  geçen seferkinin içindeyse pencere açılmaz ve aynı bilgiler paylaşılır (site daha fazlasını isterse
  yine sorulur); AND kısa bir bildirim gösterir ("ornek.com'a giriş yapıldı · Geri al" — geri al, Bağlı
  siteler'den hatırlamayı kaldırır). `baglanti` kanalında her zaman sorulur.

### Bağlı siteler ve kodla giriş

- Ayarlar › **Bağlı siteler** (masaüstü + terminal): alan, ilk ve son giriş, paylaşılanlar, hatırlama;
  "Unut" (yerel kaydı ve hatırlamayı siler; sitedeki hesabı silemez — bunu belirten metin).
- Aynı sayfada **Kodla giriş**: alan adı + kod alanı → yol 1'in 2. adımı. Ctrl+K komutu olarak da.
- Yerel kayıt: veri dizininde `giris_siteler.json` (`dosya.AtomikYaz`); `GIZLILIK.md` tablosuna eklenir.

### AND'ın yaptığı ağ istekleri

Yalnızca yol 1'de ve yalnızca kullanıcının başlattığı/onayladığı iş için: keşif belgesi, istek ve yanıt.
Yalnızca `https` (geliştirici kipinde `http://localhost`/`127.0.0.1`), yönlendirme izlenmez, 10 sn zaman
aşımı, yanıt gövdesi ≤ 64 KB, `User-Agent: AND/<sürüm>`. Özel ağ adreslerine (RFC 1918, link-local)
çözülen adlara istek yapılmaz (geliştirici kipi hariç loopback).

### Gizlilik

- AND hiçbir sunucuya "kim giriş yaptı" bildirmez; tek ağ trafiği kullanıcının girdiği siteyle olur.
- Site, kullanıcının IP adresini zaten bilir (siteyi ziyaret ediyor).
- Bilinen sınır: bir sayfa yerel köprü portunu yoklayıp AND'ın kurulu ve açık olduğunu sezebilir; Chrome'un
  izin sorusu bunu kısıtlar ve AND onaysız hiçbir kimlik bilgisi vermez. `GIZLILIK.md`'ye yazılır.

## Site tarafı

### Tarayıcı kitaplığı `and-giris.js`

- Bağımlılıksız, tek dosya, sıkıştırılmış ≤ 15 KB. Site kendi sunucusundan sunar ya da jsDelivr
  üzerinden GitHub'dan alır (`cdn.jsdelivr.net/gh/AND-community/AND@<sürüm>/giris/js/and-giris.js`,
  sürüm sabitlenmiş ve SRI özetiyle).
- En kolay kullanım:

```html
<script src="/and-giris.js" defer></script>
<div data-and-giris data-adres="/and-giris" data-sonra="/hesabim"></div>
```

- Programla: `ANDGiris.dugme(öğe, seçenekler)`, `ANDGiris.basla(seçenekler) → Promise<kullanıcı>`.
  Seçenekler: `adres`, `sonra` (yönlendirme), `metin` (`kaydol` | `giris`), `tema` (`acik` | `koyu` |
  `otomatik`), `boyut`, `dil` (6 dil; varsayılan sayfanın dili), `yontem` (`otomatik` | `yerel` |
  `baglanti`).
- Düğme: AND logosu + "AND ile kaydol" / "AND ile giriş yap"; AND'ın mavi-mor rengi, açık/koyu, erişilebilir
  (klavye, odak halkası, `aria`), kendi stilini gölge DOM'da tutar (sitenin CSS'i bozmaz).
- Bekleme paneli: "AND'da onayla", kod (kopyalanabilir), "Başka cihazdasın? Bilgisayarındaki AND'a bu kodu
  yaz", iptal, hata ve "AND'ı indir" durumları.

### Sunucu kütüphaneleri

Her dilde aynı davranış ve aynı uç noktalar (önek yapılandırılabilir, varsayılan `/and-giris`):

| Uç nokta | Kim çağırır | İş |
|---|---|---|
| `GET /.well-known/and-giris.json` | AND (yol 1) | keşif belgesi |
| `POST /and-giris/baslat` | sayfa | istek üret, tarayıcı oturumuna bağla |
| `GET /and-giris/istek?kod=` | AND (yol 1) | koda göre isteği ver (kod başına deneme sınırı) |
| `POST /and-giris/yanit` | AND (yol 1) | belgeyi doğrula, isteği "tamam" yap |
| `GET /and-giris/durum?id=` | sayfa (yol 1) | bekliyor / tamam / süresi doldu; tamamsa giriş |
| `POST /and-giris/dogrula` | sayfa (yol 2) | belgeyi doğrula, giriş |

- Yapılandırma: `koken`, `alan` (varsayılan kökenin ana bilgisayarı), `ad`, `istenenler`, `zorunlu`,
  `yalnizYerel`, `girisYapildi(kullanıcı, istek, yanıt)` işlevi (oturumu site açar), `depo`.
- **Tarayıcıya bağlama:** `baslat`, rastgele bir değerle `and_giris` çerezini koyar (HttpOnly, Secure —
  localhost'ta değil —, SameSite=Lax, 10 dk) ve değerin özetini istekle saklar. `dogrula` ve `durum` bu
  çerezi ister; başka tarayıcı isteği tamamlayamaz.
- **`girisYapildi` her zaman kullanıcının tarayıcısından gelen bir istekte çağrılır** (`dogrula` ya da
  `durum`), böylece site kendi oturum çerezini koyabilir. `yanit` (AND'ın isteği) yalnızca belgeyi
  doğrular ve isteğe "tamam + kullanıcı" yazar.
- Alan kuralları (kamu soneki) AND'da denetlenir; kütüphaneler yalnızca belgedeki `alan`'ın
  yapılandırılanla aynı olduğuna bakar (kamu soneki listesi gerekmez).
- **Depo:** istekleri saklar (`kaydet`, `idIle`, `kodIle`, `kullanildi`). Varsayılan: Go/Node/Python'da
  bellek içi (tek süreç), PHP'de geçici klasörde dosyalar. Çok sunuculu siteler için arayüz belgelenir
  (Redis/veritabanı örneği).
- Diller ve gereksinimler:
  - **Go:** `github.com/lucian95511/and/giris` paketi; yalnızca standart kütüphane + `x/net/publicsuffix`.
  - **Node.js 18+:** tek dosya, yalnızca `node:crypto` (Ed25519); Express ara yazılımı ve çerçevesiz kullanım.
  - **PHP 7.4+:** tek dosya, `sodium` (PHP 7.2+'da yerleşik); çerçevesiz, `$_SESSION` ile.
  - **Python 3.9+:** tek dosya, `cryptography` paketi; Flask ve Django örnekleri.
- Hepsi aynı **test vektörleriyle** (`giris/test-vektorleri.json`) sınanır: geçerli belgeler, her kuralın
  çiğnendiği belgeler, Peer ID örnekleri, alan kuralları.

### Site sahibi için kolay kurulum

Kullanıcının ek isteği (onayla birlikte): "web sitesinin sahibinin de kurulumunu kolaylaştır".

- **Hedef:** en çok üç adım; hesap açma, anahtar üretme, yapılandırma dosyası yok. Tek zorunlu ayar sitenin
  adresi (`koken`). Kütüphaneler yanlış yapılandırmayı açık iletiyle söyler ("koken https:// ile
  başlamalı", "sunucu saati 3 dakika kaymış", "PHP'de sodium eklentisi kapalı" gibi).
- **Her ortam için tek dosya, tek satır:**
  - **PHP (paylaşımlı barındırma dahil):** `and-giris.php` hem kütüphane hem uç nokta. Sayfaya
    `<?php require 'and-giris.php'; AndGiris::dugme(); ?>`; uç noktalar aynı dosyadan
    (`/and-giris.php?u=baslat`) çalışır, sunucuda yönlendirme ayarı gerekmez. Yalnızca kodla başka
    cihazdan giriş için `.well-known/and-giris.json` dosyası gerekir; yoksa panel, AND'a yazılacak adresi
    tam olarak gösterir (bkz. aşağıda `kesif`).
  - **Node.js:** `app.use(andGiris({ koken, girisYapildi }))` (Express) ya da çerçevesiz `http`
    işleyicisi; `.well-known` kendiliğinden sunulur.
  - **Python:** bağımlılıksız (Ed25519 doğrulaması saf Python; `cryptography` kuruluysa onu kullanır).
    Flask için tek satırlık blueprint, Django için `urls` eklentisi, genel WSGI uygulaması.
  - **Go:** `giris.Isleyici(ayar)` bir `http.Handler`'dır.
  - **WordPress:** `and-giris` eklentisi (zip). Yükle → etkinleştir → giriş ve kayıt sayfalarında
    düğme belirir. AND kullanıcısını WordPress kullanıcısına bağlar (yoksa açar; kullanıcı adı görünen
    addan türetilir, rol sitenin varsayılan rolü). Ayarlar › AND ile giriş sayfası: istenenler, düğme
    teması, "yalnızca yerel kanal", yeni kayda izin. Kullanıcının profil sayfasında "AND bağla / bağı
    kaldır". PHP kütüphanesinin üstünde ince bir katman.
- **Keşif adresi bağlantıda:** `and://giris?site=<köken>&kod=<kod>&kesif=<keşif adresi>`; AND,
  `.well-known` yerine bu adresi kullanır (aynı kökende olmalı). Yalnızca kodu elle yazan (başka cihaz)
  kullanıcı için AND önce `https://<alan>/.well-known/and-giris.json`'a bakar; kütüphane `.well-known`
  sunmuyorsa panel "AND'da şunu yaz: `ornek.com/and-giris.php` · `K7Q4-M2XD`" der ve AND bu adresi keşif
  adresi olarak dener.
- **Sağlık uç noktası:** `GET …/saglik` → `{surum, koken, alan, saat, kesif}`. Bu uç ve keşif belgesi
  `Access-Control-Allow-Origin: *` ile sunulur (herkese açık bilgi), böylece web'deki denetleyici okuyabilir.
- **Kurulum sihirbazı ve denetleyici** (AND web sitesi › Geliştiriciler › AND ile giriş, TR/EN): platform
  seç (WordPress, PHP, Node.js, Python, Go), site adresini yaz → kopyalanacak hazır kod ve adımlar.
  **Kurulumu denetle** düğmesi sitenin sağlık uç noktasını ve keşif belgesini yoklar; saat kayması, yanlış
  köken, https eksikliği gibi sorunları anlaşılır dille ve çözümüyle gösterir.

### Örnek site ve belgeler

- `giris/ornek/`: Node.js ile en küçük çalışan site (kaydol, giriş, hesabım, çıkış); README'de 3 komutla
  çalıştırma. Uçtan uca testler de bunu kullanır.
- `giris/README.md` (EN) + `giris/README.tr.md`: 15 dakikada entegrasyon, protokol özeti, güvenlik
  notları, SSS (e-posta neden yok, telefonla nasıl, kimlik neden siteye özel, alan nasıl seçilir).
- `giris/PROTOKOL.md`: bu belgedeki protokolün sitelere yönelik tam tanımı.
- AND web sitesine "Geliştiriciler › AND ile giriş" sayfası (TR/EN); AND README'lerine kısa bölüm.

## Güvenlik modeli

| Tehdit | Önlem |
|---|---|
| Sahte site gerçek isteği aktarır (yol 1) | Onay penceresinde alan adı büyük, eşleşme kodu, uyarı satırı, 10 dk süre; `kanal: baglanti` damgası; yüksek güvenlik isteyen site `yalnizYerel` |
| Sahte site yol 2'yi kullanır | AND `Origin`'i isteğin kökeniyle karşılaştırır; belge kökene bağlıdır (`aud`); site `aud`'u denetler |
| Belge tekrar oynatma | tek kullanımlık `nonce`/`istek`, 120 sn ömür, "kullanıldı" işareti |
| Kod tahmini (yol 1) | 40 bit kod, 10 dk ömür, kod başına ve IP başına deneme sınırı; başkasının isteğine kendi belgesini bağlayan saldırgan, sayfada "X olarak giriş yapılıyor" adıyla görünür |
| Başka tarayıcının oturumu kapması | `durum`, isteği başlatan tarayıcı oturumuna bağlıdır |
| Siteler arası takip | siteye özel anahtar; gerçek kimlik yalnızca açık onayla |
| Alan kötüye kullanımı (ortak sonek) | kamu soneki listesi; alan kökenin ana bilgisayarı ya da üst alanı |
| AND'ın imzasının başka iş için kullanılması | ayrı alan ayırıcılar (`AND-GIRIS-KIMLIK/1`); site anahtarı yalnızca belge imzalar |
| Onay penceresi seli | köken başına/toplam bekleyen sınırı, dakikalık sınır |
| SSRF (AND'ın isteği iç ağa) | yalnızca https, yönlendirme yok, özel adres yok, boyut ve süre sınırı |
| Yerel köprüden kimlik sızması | onaysız yanıtta hiçbir kişisel bilgi yok; devir uç noktası dosyadaki anahtarla |

## Test stratejisi

- `giris` paketi: anahtar türetme (sabit test vektörleri), belge üretme/doğrulama, her doğrulama kuralının
  ret durumu, alan kuralları, Peer ID kanıtı. Aynı vektörler Node/PHP/Python testlerinde de koşar.
- AND çekirdeği: yerel köprü (Origin eşleşmesi, CORS, sınırlar, onaysız yanıt yok), devir uç noktası,
  `and://` ayrıştırma, onay penceresi akışı (masaüstü `arayuztest` benzeri + TUI), Bağlı siteler kaydı.
- Uçtan uca: örnek site + gerçek AND (önizleme düzeneği) + başsız Edge (CDP): yol 2 (izin önceden verilmiş
  profil), yol 1 (kod ile, `and://` yerine kodla giriş ekranı), reddetme, süre dolması.
- Kütüphaneler: her dilin kendi test koşucusu (Go `testing`, Node `node:test`, PHP saf betik, Python
  `unittest`). Bu bilgisayarda PHP ve Python kurulu değil: testleri için resmi taşınabilir PHP ve Python
  geçici klasöre indirilir (sistem kurulumu yok); ayrıca AND'ın GitHub Actions'ına bu dillerin işleri eklenir.
- WordPress eklentisi: PHP sözdizimi denetimi, WordPress işlevleri taklit edilerek birim testleri;
  gerçek bir WordPress'te deneme (taşınabilir PHP + SQLite eklentisi) yapılabilirse yapılır, yapılamazsa
  belirtilir.
- Kurulum denetleyicisi: örnek siteye karşı başsız Edge ile.

## Uygulama sırası

1. `giris` paketi + protokol belgesi + test vektörleri (AND'ın başka koduna dokunmaz).
2. Sunucu kütüphaneleri (Node, PHP, Python) + örnek site.
3. `and-giris.js`.
4. AND çekirdeği: yerel köprü, şema kaydı, devir, onay penceresi, Bağlı siteler, ayarlar, çeviriler.
5. WordPress eklentisi.
6. Uçtan uca testler, belgeler, web sitesi sayfası (kurulum sihirbazı + denetleyici).

1–3, 5 ve 6. adımların çoğu AND çekirdeğine dokunmaz ve hemen başlayabilir. 4. adım, başka oturumun commit'lenmemiş
bildirim çalışmasının değiştirdiği dosyalara (`cmd/and`, `internal/masaustu`, `dil/ceviriler/tui.json`)
dokunur: o iş commit'lendikten sonra yapılır ya da ayrı bir dalda (git worktree) yapılıp sonra
birleştirilir.

## Tasarımcının kendi verdiği kararlar (kullanıcı onaylarken gözden geçirsin)

- Kod AND deposunda, yeni `giris/` klasöründe (Go paketi, `js/`, `node/`, `php/`, `python/`, `ornek/`,
  test vektörleri, belgeler). Go paketi AND'ın kendisi tarafından da kullanıldığı için tek kaynak.
- Şema adı `and://`, yerel köprü portları 47391–47393.
- Belge biçimi JWS/EdDSA (standart JWT kütüphaneleri de doğrulayabilsin); ömür 120 sn; istek ömrü 10 dk.
- Hatırlama yalnızca yerel kanalda; `and://`/kod kanalında her zaman sorulur.
- Sunucu kütüphanesi dilleri: Go, Node.js, PHP, Python; tarayıcı kitaplığı jsDelivr'den de alınabilir.
- QR kodu yok (masaüstü AND okuyamaz); başka cihaz için kod yazılır.

## Uygulayıcıya bırakılanlar

- Masaüstü onay diyaloğunun ve Bağlı siteler sayfasının ayrıntılı görünümü (AND'ın mevcut diyalog ve
  ayarlar desenleriyle; varsayılan mavi-mor tema).
- Port çakışmasında hangi portun seçildiğinin gösterimi; yoklama yerine uzun yoklama.
- Kütüphanelerin dile özgü API adları (Türkçe kavramlar korunarak; ör. Node'da `andGiris({ ... })`).
- Depo arayüzünün Redis/veritabanı örneklerinin hangi dillerde verileceği.
- Kod başına/IP başına deneme sınırlarının kesin değerleri (öneri: kod başına 5, IP başına dakikada 30).

## Sonraki adımlar (bu projenin dışında)

- npm, Packagist, PyPI ve wordpress.org yayını (kullanıcının hesaplarıyla).
- Canlı demo (AND web sitesinin Vercel'inde sunucusuz işlevlerle).
- Tarayıcı eklentisi (yol 3) ve macOS `and://` kaydı.
