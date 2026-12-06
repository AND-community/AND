# AND ile Giriş — site sahipleri için

[English](README.md)

Sitene bir **"AND ile kaydol"** düğmesi ekle. [AND](https://and-community.vercel.app/tr/) kullanan
ziyaretçiler tek tıkla ve cihazlarındaki AND'da bir onayla hesap açar ya da giriş yapar: parola yok,
e-posta adresi yok, doğrulama postası yok, arada üçüncü taraf bir giriş sunucusu yok.

- **Sen** sitene özel, kalıcı bir kimlik, ziyaretçi paylaşırsa görünen adını ve — yalnızca sen istersen ve
  ziyaretçi kabul ederse — gerçek AND kimliğini alırsın. Her giriş, sunucunun kendisinin doğruladığı bir
  Ed25519 imzasıdır.
- **Ziyaretçi** gizliliğini korur: AND her siteye farklı bir kimlik verir; siteler kullanıcılarını
  birbirleriyle eşleştiremez. Ziyaretçi AND'da onaylamadan hiçbir şey gönderilmez.
- **Siteden başka çalıştıracağın bir şey yok:** arada bir AND sunucusu yoktur. Ziyaretçinin tarayıcısı
  ziyaretçinin kendi cihazındaki AND'la, AND da doğrudan sitenle konuşur.

Gerekenler: siten `https://` ile sunulur (geliştirirken `http://localhost` da olur) ve ziyaretçilerinin
bilgisayarında (Windows, Linux ya da macOS) ya da Android telefonunda AND vardır. Başka bir cihazdan
(ör. iPhone'dan) gelen ziyaretçi, sitenin adresini ve sayfadaki kodu AND'a yazarak girer.

**İçindekiler:** [Kurulum](#kurulum) · [Düğme](#düğme) · [Ne alırsın](#ne-alırsın) ·
[Oturumdaki ziyaretçi](#oturumdaki-ziyaretçi) · [Kendi hesapların](#kendi-hesapların) ·
[Ayarlar](#ayarlar) · [Alan seçimi](#alan-seçimi-alan) ·
[Yalnızca yerel giriş](#yalnızca-yerel-giriş-yalnizyerel) · [Birden çok sunucu](#birden-çok-sunucu) ·
[Güvenlik notları](#güvenlik-notları) · [Kendi bilgisayarında denemek](#kendi-bilgisayarında-denemek) ·
[SSS](#sss)

## Kurulum

Platformunu seç. Her kütüphane tek, bağımlılıksız bir dosyadır, MIT lisanslıdır ve girişleri aynı yolla
doğrular (dördü de [`testdata/vektorler.json`](testdata/vektorler.json)'daki test vektörlerinden geçer).

Aşağıdaki adımlar hesap kodu yazmadan eksiksiz bir kurulumdur: kütüphane ziyaretçiyi 30 gün oturumda
tutar ve sayfalarına kim olduğunu söyler ([Oturumdaki ziyaretçi](#oturumdaki-ziyaretçi)). Sitenin zaten
kullanıcı hesapları varsa hesabı bulan ya da açan tek bir işlev ekle ([Kendi hesapların](#kendi-hesapların)).

[Kurulum sayfası](https://and-community.vercel.app/tr/gelistiriciler/and-ile-giris/) bu adımları adresin
ve seçeneklerin yerleştirilmiş olarak yazar, çalışan bir kurulumu da tarayıcından denetler.

### WordPress

1. [and-giris-1.0.0.zip](https://and-community.vercel.app/assets/indir/and-giris-1.0.0.zip)'i indir
   (ya da kendin oluştur: `node giris/wordpress/paketle.js`, `giris/wordpress/dist/and-giris.zip`'e bayt
   bayt aynı dosyayı yazar).
2. WordPress'te: Eklentiler › Yeni eklenti ekle › Eklenti yükle › zip › Şimdi kur › Etkinleştir.

Hepsi bu: düğme giriş ve kayıt sayfalarındadır. Yeni hesaplar WordPress'in "Herkes kayıt olabilir"
ayarına uyar; var olan kullanıcılar AND'ı profil sayfalarından bağlar. Ayarlar › AND ile giriş'te birkaç
seçenek vardır; `[and_giris]` kısa kodu düğmeyi istediğin sayfaya koyar. WordPress 6.5+ ve PHP 7.4+;
ayrıntılar eklentinin [readme.txt](wordpress/and-giris/readme.txt) dosyasında.

### PHP (her sunucu, Composer gerekmez)

1. [`php/and-giris.php`](php/and-giris.php) ve [`js/and-giris.js`](js/and-giris.js) dosyalarını sitenin
   kök klasörüne kopyala.
2. Yanlarına [`php/and-giris-ayar.ornek.php`](php/and-giris-ayar.ornek.php)'den adresin ve adınla
   `and-giris-ayar.php` oluştur:

   ```php
   <?php
   AndGiris::ayarla([
       'koken' => 'https://ornek.com',
       'ad' => 'Örnek Mağaza',
   ]);
   ```

3. Giriş sayfana:

   ```php
   <?php require 'and-giris.php'; AndGiris::dugme(['sonra' => '/hesabim.php']); ?>
   ```

4. Ziyaretçiyi bilmesi gereken sayfalara:

   ```php
   <?php
   require 'and-giris.php';
   $kullanici = AndGiris::kullanici(); // null ya da ['kimlik' => …, 'ad' => …, 'kanal' => …]
   ?>
   <form method="post" action="<?= htmlspecialchars(AndGiris::cikisAdresi('/')) ?>"><button>Çıkış yap</button></form>
   ```

[Kurulum sayfası](https://and-community.vercel.app/tr/gelistiriciler/and-ile-giris/) bunların hepsini
doldurulmuş olarak tek bir zip'te de verir: iki dosya, `and-giris-ayar.php`'n ve düğmeyi, ziyaretçinin
adını ve bir çıkış düğmesini gösteren hazır bir `hesabim.php` sayfası. Sunucu ayarı gerekmez: `and-giris.php` hem kütüphane hem uç
noktadır (`and-giris.php?u=baslat` …). PHP 7.4+ ve `sodium` eklentisi (PHP 7.2'den beri yerleşik).
Bekleyen girişler 10 dakika boyunca sistemin geçici klasöründe, oturum çerezini imzalayan anahtarın
yanında dosya olarak tutulur; `depo_klasoru` başka bir klasör seçer (asla web'den erişilebilen bir klasör
değil).

### Node.js

[`node/and-giris.js`](node/and-giris.js)'i projene kopyala (Node.js 18+). Express ile:

```js
const { andGiris } = require('./and-giris');

const giris = andGiris({ koken: 'https://ornek.com', ad: 'Örnek Mağaza' });
app.use(giris);

app.get('/hesabim', (req, res) => {
  const kullanici = giris.kullanici(req); // null ya da { kimlik, ad, kanal }
  if (!kullanici) return res.redirect('/');
  // … kullanici.kimlik'in hesabı
});
```

Express olmadan aynı işlevi `http` işleyicinden çağır: `giris(req, res, next)`,
`/.well-known/and-giris.json` ve `/and-giris/*` isteklerini yanıtlar, ötekiler için `next()`'i çağırır.
Çıkış: `<form method="post" action="/and-giris/cikis">`. Yayındaki sitede `AND_GIRIS_ANAHTAR`'ı ayarla
(bkz. [Oturumdaki ziyaretçi](#oturumdaki-ziyaretçi)). Eksiksiz bir örnek site [`ornek/`](ornek/)'tedir
(`node giris/ornek/sunucu.js`).

### Python

[`python/and_giris.py`](python/and_giris.py)'yi projene kopyala (Python 3.9+, bağımlılık yok; kuruluysa
hız için `cryptography`'yi kullanır).

```python
from and_giris import AndGiris

giris = AndGiris(koken='https://ornek.com', ad='Örnek Mağaza')
```

- **Flask:** `app.register_blueprint(giris.flask_blueprint())`; bir görünümde
  `giris.kullanici(flask.request)`, `None` ya da `{'kimlik': …, 'ad': …, 'kanal': …}`'dır.
- **Django:** `urlpatterns = [*giris.django_urlpatterns(), ...]`; bir görünümde `giris.kullanici(request)`.
- **Herhangi bir WSGI uygulaması:** `application = giris.wsgi_sarmala(application)`;
  `giris.kullanici(environ)`.

Çıkış: `<form method="post" action="/and-giris/cikis">`. Yayındaki sitede `AND_GIRIS_ANAHTAR`'ı ayarla
(bkz. [Oturumdaki ziyaretçi](#oturumdaki-ziyaretçi)).

### Go

```sh
go get github.com/AND-community/AND/giris
```

```go
import "github.com/AND-community/AND/giris"

site, err := giris.Isleyici(giris.Ayar{Koken: "https://ornek.com", Ad: "Örnek Mağaza"})
if err != nil {
	log.Fatal(err)
}
mux.Handle("/.well-known/and-giris.json", site)
mux.Handle("/and-giris/", site)
mux.HandleFunc("/hesabim", func(w http.ResponseWriter, r *http.Request) {
	k, ok := site.Kullanicisi(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	_ = k // … k.Kimlik'in hesabı
})
```

Go 1.25+. Modül MIT lisanslıdır ve yalnızca `golang.org/x/net`'e (kamu sonekleri listesi için)
bağlıdır. Çıkış: `<form method="post" action="/and-giris/cikis">`. Yayındaki sitede
`AND_GIRIS_ANAHTAR`'ı ayarla (bkz. [Oturumdaki ziyaretçi](#oturumdaki-ziyaretçi)).

## Düğme

PHP (`AndGiris::dugme`) ve WordPress düğmeyi kendileri ekler. Node.js, Python ya da Go'da betiği ve
düğmenin görüneceği öğeyi sayfaya koy:

```html
<script src="https://cdn.jsdelivr.net/gh/AND-community/AND@giris-v1.0.0/giris/js/and-giris.js" integrity="sha384-AwN4Jj7QwFMVYg14MlOo53nd35vk5X2kaquWYt8921cPjuDXyf/SsjxRB/kmvVFO" crossorigin="anonymous" defer></script>
<div data-and-giris data-sonra="/hesabim"></div>
```

Adres bir sürüme sabittir; `integrity` özeti tarayıcının başka bir dosyayı çalıştırmasını engeller.
[`js/and-giris.js`](js/and-giris.js)'i kendi sitenden de sunabilirsin (`<script src="/and-giris.js"
defer>`). Düğme ve paneli bir gölge kökte (shadow root) durur; sayfanın CSS'i onları değiştirmez.

| Nitelik | Değerler | Varsayılan |
|---|---|---|
| `data-adres` | Uç noktaların yolu | `/and-giris` |
| `data-sonra` | Girişten sonra gidilecek adres | sayfada kalır |
| `data-metin` | `kaydol` (AND ile kaydol), `giris` (AND ile giriş yap), `bagla` (AND'ı bu hesaba bağla) | `kaydol` |
| `data-tema` | `acik` (açık renk düğme ve panel), `koyu` (koyu panel) | renk geçişli düğme, panel sistemi izler |
| `data-boyut` | `kucuk`, `buyuk` | orta |
| `data-dil` | `tr`, `en`, `de`, `es`, `fr`, `ru` | sayfanın `<html lang>`'ı |
| `data-yontem` | `yerel` (yalnızca yerel köprü), `baglanti` (yalnızca `and://` bağlantısı ve kod) | önce köprü, sonra bağlantı |

Giriş olunca öğe `and-giris:tamam` olayını yayar (kabarcıklanır; `event.detail` sunucunun kabul ettiği
kullanıcıdır). Betikten: `ANDGiris.dugme(oge, {adres, sonra, metin, ...})` ya da `ANDGiris.basla({...})`
(düğmesiz, bir Promise).

## Ne alırsın

Oturumdaki bir ziyaretçiyi bu alanlar anlatır: `kullanici(req)` (PHP'de `AndGiris::kullanici()`, Go'da
`Kullanicisi(r)`) bunları döndürür, [kendi hesapların](#kendi-hesapların) için yazdığın giriş işlevi de
bunları alır:

| Alan | Anlamı |
|---|---|
| `kimlik` | Ziyaretçinin sitendeki kimliği: 43 karakter, kalıcı, alanına özel. **Hesap anahtarı olarak bunu kullan.** |
| `ad` | Görünen ad (en çok 64 karakter); istersen (`istenenler`, varsayılan olarak açık) ve ziyaretçi paylaşırsa. Benzersiz değildir, doğrulanmamıştır: göster ama kimlik olarak kullanma. |
| `and_kimligi` | Ziyaretçinin gerçek AND kimliği (Peer ID, `12D3KooW…`); yalnızca `and_kimligi`'ni istersen ve ziyaretçi kabul ederse. Onu kanıtlayan imzayı kütüphane zaten doğrulamıştır. |
| `kanal` | `yerel` (tarayıcı sitenin kökenini AND'a doğruladı) ya da `baglanti` (`and://` bağlantısı ya da yazılan kod; ziyaretçi kodu karşılaştırdı). |

Node.js'te AND kimliği alanı `andKimligi`'dir (Go'da `AndKimligi`).

## Oturumdaki ziyaretçi

Giriş işlevi verilmezse kütüphane ziyaretçiyi kendisi oturumda tutar:

- Girişten sonra `and_giris_oturum` çerezini koyar: `HttpOnly`, `SameSite=Lax`, `https://`'te `Secure`,
  30 gün geçerli. İçinde yukarıdaki alanlar vardır ve HMAC-SHA256 ile imzalıdır; değiştirilemez, başka
  bir siteye taşınamaz.
- `kullanici(req)` onu her sayfada okur. Sayfadaki betikler `GET /and-giris/ben`'e (PHP:
  `and-giris.php?u=ben`) sorabilir; yanıt `{"kullanici": {…}}` ya da `{"kullanici": null}`'dır.
- `/and-giris/cikis`'e gönderilen bir form çıkış yapar (PHP: `AndGiris::cikisAdresi('/')`). Ziyaretçinin
  sonra nereye gideceğini `?sonra=/sayfa` seçer (yalnızca sitenin yolları). Başka sitelerden gelen
  istekler reddedilir.

**Anahtar.** Çerez `oturumAnahtari` (PHP ve Python'da `oturum_anahtari`, Go'da `OturumAnahtari`) ile,
o yoksa `AND_GIRIS_ANAHTAR` ortam değişkeniyle imzalanır: en az 32 rastgele karakter, ör.
`openssl rand -base64 32`'den. Gizli tut; değişirse herkes çıkış yapmış olur. Anahtar yoksa PHP depo
klasöründe bir tane oluşturur; Node.js, Python ve Go ise sunucu her başladığında yenisini üretir: çalışır,
ama ziyaretçiler her yeniden başlatmada çıkış yapmış olur ve birden çok süreç anahtarı paylaşmaz; bu
yüzden yayındaki sitede değişkeni ayarla. `GET /and-giris/saglik` hangisinin geçerli olduğunu bildirir
(`"oturum": "kalici"`, `"gecici"` ya da kendi hesaplarınla `"yok"`); kurulum sayfası `gecici` için uyarır.

Çıkış yalnızca o tarayıcıdaki oturumu kapatır ve sunucuda hiçbir şey saklanmaz. Bir ziyaretçinin her
yerdeki oturumlarını kapatabilmen gerekiyorsa [kendi hesaplarını](#kendi-hesapların) kullan.

## Kendi hesapların

Sitenin kullanıcı hesapları varsa kütüphaneye bir giriş işlevi ver. İmza doğrulandıktan sonra
ziyaretçinin kendi isteğinde çalışır, yukarıdaki alanları alır, hesabı bulur ya da açar ve sitenin kendi
oturumunu başlatır:

| | |
|---|---|
| PHP | `'giris_yapildi' => function (array $kullanici) { session_start(); $_SESSION['kullanici'] = $kullanici['kimlik']; }` |
| Node.js | `girisYapildi: async (kullanici, req, res) => { req.session.kullanici = kullanici.kimlik; }` (`express-session` ile) |
| Python | `giris_yapildi=lambda kullanici, istek: …`: `istek`, `flask.request` (`flask.session` çalışır), Django'nun `HttpRequest`'i (`django.contrib.auth.login(istek, kullanici)` çalışır) ya da WSGI `environ`'udur (yanıta eklenecek `Set-Cookie` gibi `(başlık, değer)` çiftlerinin listesini döndür) |
| Go | `GirisYapildi: func(w http.ResponseWriter, r *http.Request, k giris.Kullanici) error { … oturum çerezini w'ye koy … }` |

Giriş işlevi verilince hazır oturum kapanır (`oturum: true` ikisini birden tutar). Hata fırlatmak (Go'da
hata döndürmek) girişi reddeder; iletisi ziyaretçiye gösterilir, bu yüzden kısa tut ve iç ayrıntı yazma
("Bu sitede yeni hesap açılamıyor.").

## Ayarlar

| Anlamı | PHP | Node.js | Python | Go |
|---|---|---|---|---|
| Sitenin kökeni (zorunlu) | `koken` | `koken` | `koken` | `Koken` |
| Giriş işlevi ([kendi hesapların](#kendi-hesapların)) | `giris_yapildi` | `girisYapildi` | `giris_yapildi` | `GirisYapildi` |
| Hazır oturum (varsayılan: giriş işlevi yoksa açık) | `oturum` | `oturum` | `oturum` | `Oturum` |
| Hazır oturumun anahtarı (ya da `AND_GIRIS_ANAHTAR`) | `oturum_anahtari` | `oturumAnahtari` | `oturum_anahtari` | `OturumAnahtari` |
| AND'ın onay penceresindeki ad | `ad` | `ad` | `ad` | `Ad` |
| Kimlik alanı | `alan` | `alan` | `alan` | `Alan` |
| İstenenler: `ad`, `and_kimligi` | `istenenler` | `istenenler` | `istenenler` | `Istenenler` |
| Bunlardan zorunlu olanlar | `zorunlu` | `zorunlu` | `zorunlu` | `Zorunlu` |
| Yalnızca yerel köprü | `yalniz_yerel` | `yalnizYerel` | `yalniz_yerel` | `YalnizYerel` |
| Uç noktaların öneki (`/and-giris`) | — (`adres`, `uc_adresi`) | `onek` | `onek` | `Onek` |
| Bekleyen girişlerin deposu | `depo_klasoru` | `depo` | `depo` | `Depo` |
| En çok bekleyen giriş (10 000; önce en eskisi düşer) | `depo_siniri` | — | — | — |
| `http://localhost`'a izin | `gelistirici` | `gelistirici` | `gelistirici` | `Gelistirici` |

`istenenler`'in varsayılanı `['ad']`'dır. Yalnızca gerekeni iste: ziyaretçi listeyi görür.

## Alan seçimi (`alan`)

Ziyaretçi kimlikleri, WebAuthn'deki rpId gibi alandan türetilir. Varsayılanı kökenin ana bilgisayarıdır
(`www.ornek.com`). Bir kez, ilk kullanıcıların kaydolmasından önce seç: **alan değişirse bütün
kullanıcıların kimliği değişir** ve yeni hesaplar açılır.

- Birden çok alt alan adı aynı kullanıcıları görmeliyse (`www.ornek.com`, `uygulama.ornek.com`) hepsinde
  `alan: 'ornek.com'` kullan. Ana bilgisayarın bir üst alanı olur; bir kamu soneki (`com`, `co.uk`,
  `github.io`) olmaz.
- İki sitenin kullanıcılarını birbiriyle eşleştirememesi gerekiyorsa onlara farklı alanlar ver.

## Yalnızca yerel giriş (`yalnizYerel`)

Varsayılan olarak iki yol da kabul edilir: tarayıcının hangi sitenin sorduğunu AND'a bildirdiği yerel
köprü (`kanal: 'yerel'`) ve ziyaretçinin sayfadaki kodu AND'dakiyle karşılaştırarak onayladığı `and://`
bağlantısı / yazılan kod (`kanal: 'baglanti'`). `yalnizYerel: true` ile yalnızca yerel köprü kabul
edilir. Bu, ziyaretçinin benzer görünen bir siteden kod yazmaya kandırılmasını önler; ama ziyaretçi o
zaman yalnızca AND'ın çalıştığı cihazdaki bir tarayıcıdan (iPhone'dan değil) ve tarayıcısı sayfanın
`127.0.0.1`'e ulaşmasına izin verirse girebilir. Bu takas sana uyuyorsa kullan: para ya da hassas
hesaplarla çalışan siteler ve yönetim bölümleri için önerilen ayar budur.

Bu ayar kapalıyken de AND yardım eder: ziyaretçi sitene bir kez yerel köprüden girdiyse, aynı site için
sonradan `and://` bağlantısıyla ya da yazılan kodla gelen istekte AND sert bir uyarı gösterir ("bu kez
adres doğrulanamadı") ve ziyaretçi "Tarayıcımın adres çubuğunda <siten> yazıyor" kutusunu işaretlemeden
giriş yapmaz.

## Birden çok sunucu

Bekleyen girişler 10 dakika yaşar. Varsayılan depo sürecin belleğidir (Node.js, Python, Go) ya da bir
dosya klasörü (PHP). İstekler farklı süreçlere ya da sunuculara gidebiliyorsa hepsine aynı depoyu ver:
veritabanın ya da Redis üzerinde dört yöntemli bir nesne — Node.js'te (Promise dönebilir) ve Python'da
`kaydet`, `id`, `kod`, `guncelle`, Go'da `giris.Depo` arayüzü. Her kayıt JSON'a çevrilebilen küçük bir
nesnedir; `kod`, kaydı normalleştirilmiş koduyla bulur: kaydederken `istek.kod`'u kütüphanenin kendi
işleviyle normalleştirip sakla (Node.js'te `kodNormalize`, Python'da `kod_normalize`, Go'da
`giris.KodNormalize`). PHP'yi birden çok sunucuda çalıştırıyorsan `depo_klasoru`'nu ortak bir klasöre
yönelt. Hazır oturumda hepsine aynı anahtarı da ver (`AND_GIRIS_ANAHTAR`).

Bir süreçte bir girişin adımları sırayla işler; tarayıcı aynı anda iki kez yoklasa da istek tam bir kez
kullanılır. Sunucular arasında bir yarışın en kötü sonucu aynı tarayıcının iki kez giriş yapmasıdır,
çünkü her adım o tarayıcının çerezini ister. Hazır depolar en çok 10 000 bekleyen giriş tutar ve önce en
eskisini düşürür; sahte başlatma seli belleği ya da diski dolduramaz.

## Güvenlik notları

- **Köken sabittir.** Sitenin adresinin tek kaynağı `koken`'dir; `Host` başlığı hiç kullanılmaz, yani ters
  vekil bir şey değiştirmez.
- **Denetlenenler:** Ed25519 imzası, kökenin ve alanın, tek kullanımlık istek ve nonce'u, isteği başlatan
  tarayıcı (`HttpOnly` bir çerez), belgenin ömrü (120 sn, ±60 sn saat payı) ve istendiyse AND kimliğinin
  kanıtı. Bir istek bir kez kullanılabilir.
- **Sınırlar:** kod sorguları kod başına (5) ve IP başına (dakikada 30) sınırlıdır; IPv6 adresleri /64
  ağına göre sayılır. IP bağlantının adresidir (Node.js'te varsa Express'in `req.ip`'si; vekil arkasında
  `app.set('trust proxy', …)` ayarla); ters vekil arkasında sunucunu bunun ziyaretçinin adresi olacağı
  biçimde ayarla (nginx `real_ip`, Apache `mod_remoteip`, Werkzeug `ProxyFix`, Go'da `RemoteAddr`'ı
  yeniden yazmak); yoksa sınır bütün ziyaretçilere birlikte uygulanır.
- **Başka siteler uçları kullanamaz.** Sayfadan girişi başlatmak ve tamamlamak (`baslat`, `dogrula`) ve
  çıkış, `Origin`'i başka bir site olan tarayıcı isteklerini reddeder. `Origin`'siz istekler (AND'ın
  kendisi, tarayıcı dışı istemciler) ve `Origin: null` (`Referrer-Policy: no-referrer` olan sayfalar onu
  kendi sitelerinde de yollar) kabul edilir; tarayıcı çerezi yine gerekir.
- **Hatalar sunucuda kalır.** Beklenmeyen bir hata (çalışmayan depo, yazılamayan klasör) ayrıntısız
  `{"hata": "sunucu"}` ya da `"depo"` ile yanıtlanır; Node.js, PHP ve Go ayrıntıyı sunucu günlüğüne yazar
  (`console.error`, `error_log`, `log.Printf`), Python onu çerçevene bırakır. JSON yanıtları
  `X-Content-Type-Options: nosniff` ve `Cache-Control: no-store` taşır.
- **İçerik Güvenliği Politikası (CSP):** düğme ziyaretçinin bilgisayarındaki AND'la konuşur; CSP'si olan
  bir site `connect-src 'self' http://127.0.0.1:47391 http://127.0.0.1:47392 http://127.0.0.1:47393` ve
  `script-src`'de betiğin kökenini (`https://cdn.jsdelivr.net` ya da `'self'`) ister. `style-src`'ye bir şey
  gerekmez: düğme gölge kökünü CSP'nin engellemediği kurulabilir bir stil sayfasıyla biçimlendirir
  (2023'ten eski tarayıcılar `<style>` öğesine düşer, onu sıkı bir `style-src` engeller).
  [`ornek/`](ornek/)'teki örnek site böyle bir politikayla çalışır.
- **Hazır oturumun** çerezi imzalıdır, şifreli değildir: ziyaretçinin kendi kimliğini ve adını taşır;
  `HttpOnly` sayfadaki betiklerin onu okumasını engeller. Çıkış yalnızca `POST` kabul eder.
- **Saklanacak bir şey yok.** Kütüphaneler giriş belgesini günlüğe yazmaz ve doğruladıktan sonra
  tutmaz; bekleyen kayıtların süresi kendiliğinden dolar.

## Kendi bilgisayarında denemek

1. AND'da: Ayarlar › Web siteleriyle giriş'te **Geliştirici kipi**'ni aç (`http://localhost`'a izin verir).
2. `koken: 'http://localhost:3000'` (kendi portun) ve `gelistirici: true` kullan.
3. `GET /and-giris/saglik`, `{surum, koken, alan, saat, kesif, oturum}` döndürür: kökenin ve saatin
   doğru olduğuna bak.

Örnek site bunların hepsini hazır oturumla yapar: `node giris/ornek/sunucu.js`, sonra
<http://localhost:3000>'i aç.

## SSS

**Yeni bir şey saklamam gerekiyor mu?** Hazır oturumda hayır. Kendi hesaplarınla yalnızca `kimlik`'ten
kendi kullanıcına bir eşleme (bir sütun ya da bir tablo).

**Var olan kullanıcılar AND'ı bağlayabilir mi?** Evet. Hesap sayfalarında `data-metin="bagla"` olan bir
düğme göster; giriş işlevinde yeni hesap açmak yerine `kimlik`'i zaten oturum açmış kullanıcıya bağla.

**Ziyaretçi AND kimliğini kaybederse?** Her AND kimliğinin, onu yeni bir bilgisayarda geri getiren bir
kurtarma kodu vardır; ziyaretçi sitende de aynı kimliği korur. Bir kimlik tamamen kaybolursa sitenin kendi
kurtarma yolu geçerlidir: hesaplarında değerli bir şey varsa başka bir giriş yolu (ya da kullanıcının
sonradan ekleyebileceği bir e-posta adresi) bulundur.

**Tarayıcı izin istedi.** Bazı tarayıcılar, bir sitenin ziyaretçinin kendi bilgisayarındaki uygulamalara
(`127.0.0.1`) bağlanmasından önce izin ister. Ziyaretçi izin vermezse düğme `and://` bağlantısına ve koda
geçer.

**Ziyaretçi bir saat iletisi görüyor.** Belgenin zamanı ±60 sn payın dışındaydı; neredeyse her zaman
ziyaretçinin (ya da sunucunun) saati yanlıştır.

**Kurulumumu denetleyebilir miyim?** `GET /and-giris/saglik` (PHP: `and-giris.php?u=saglik`) ve keşif
belgesi (`/.well-known/and-giris.json`; PHP: `and-giris.php?u=kesif`) oturum açmadan `https://` üzerinden
yanıt vermelidir.

**Tam olarak nasıl çalışıyor?** Protokolün tamamı [PROTOKOL.md](PROTOKOL.md)'dedir; kendi kütüphaneni
ondan yazabilir ve `testdata/vektorler.json` ile sınayabilirsin.

## Lisans

`giris/` içindeki her şey [MIT lisansı](LICENSE) altındadır; açık ya da kapalı her sitede kullanabilirsin.
