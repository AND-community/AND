# AND ile Giriş — Protokol 1

Bu belge, bir sitenin "AND ile Giriş"i kendi kütüphanesiyle uygulaması için gereken her şeyi tanımlar.
Hazır kütüphaneler (Go, Node.js, PHP, Python) bunu zaten uygular; kendi kütüphaneni yazıyorsan
`testdata/vektorler.json` bütün kuralları sınar.

## Taraflar ve kavramlar

- **Site:** kullanıcıyı tanımak isteyen web sitesi (sunucusu ve sayfası).
- **AND:** kullanıcının bilgisayarındaki AND uygulaması. Kullanıcının kimliği (Ed25519 anahtarı) oradadır.
- **Köken:** sitenin `şema://ana-bilgisayar[:port]`'u, küçük harfle, varsayılan port ve sondaki `/`
  olmadan (`https://ornek.com`). Yalnızca `https`; geliştirmede `http://localhost` ve `http://127.0.0.1`.
- **Alan:** kullanıcı kimliğinin bağlı olduğu ad (WebAuthn'deki rpId gibi). Varsayılanı kökenin ana
  bilgisayarıdır; kökenin bir üst alanı da olabilir (`giris.ornek.com` → `ornek.com`) ama bir kamu
  soneki (`com`, `co.uk`, `github.io`) olamaz. Aynı alanı kullanan alt alan adları aynı kimliği görür.
  Alan değişirse kullanıcı kimlikleri de değişir; bu yüzden kalıcı bir alan seç.

## Akış

1. Site sunucusu bir **istek** üretir ve sayfaya verir (sayfayı başlatan tarayıcıya bir çerezle bağlar).
2. İstek AND'a iki yoldan biriyle ulaşır:
   - **Yerel köprü:** sayfa isteği `http://127.0.0.1:47391` (ya da 47392, 47393) adresine `POST
     /giris/v1` ile gönderir. Tarayıcı `Origin` başlığıyla sayfanın gerçek kökenini bildirir; AND bunu
     isteğin kökeniyle karşılaştırır. AND isteği kabul edince `200` başlıklarını hemen gönderir, kullanıcının
     kararını gövdede bildirir: `{"belge": "…"}` ya da `{"hata": "reddedildi"}`. Kabul edilmeyen istek
     hemen yanıtlanır: `409 {"hata":"bekleyen"}` (aynı sitenin, yani kökenin kayıtlı alan adının (ör.
     `a.ornek.com` ve `b.ornek.com` için `ornek.com`), açık onayı var), `429` (sınır: aynı anda en çok 3
     açık onay, site başına dakikada 10 istek), `503
     {"hata":"kilitli"}` (AND kilitli), `400` (geçersiz). `409` ve `429`'da AND çalışıyordur: sayfa başka
     port ya da `and://` denemez, kullanıcıya söyler (önce açık onayı bitir; biraz sonra yeniden dene);
     `503`'te `and://` yoluyla sürer. Belge sayfaya döner; sayfa onu sunucusuna verir.
   - **`and://` bağlantısı / kod:** sayfa `and://giris?site=<köken>&kod=<kod>&kesif=<keşif adresi>`
     açar ya da kullanıcı kodu AND'a yazar. AND keşif belgesini ve isteği siteden alır, belgeyi sitenin
     `yanit_adresi`ne gönderir; sayfa sunucusunu yoklar.
3. AND kullanıcıya sorar; onaylanırsa **giriş belgesi** imzalar.
4. Site belgeyi doğrular ve kullanıcıyı belgedeki kimlikle tanır (yoksa hesap açar).

## Keşif belgesi

`GET <köken>/.well-known/and-giris.json` (ya da sitenin bağlantıda verdiği `kesif` adresi), aynı kökende:

```json
{"surum": 1, "ad": "Örnek Mağaza",
 "istek_adresi": "https://ornek.com/and-giris/istek",
 "yanit_adresi": "https://ornek.com/and-giris/yanit"}
```

`Access-Control-Allow-Origin: *` ile sunulur. AND, iki adresin de keşif belgesiyle aynı kökende olduğunu
denetler ve yönlendirme izlemez.

## İstek

```json
{"surum": 1,
 "id": "<16 rastgele bayt, base64url>",
 "nonce": "<32 rastgele bayt, base64url>",
 "koken": "https://ornek.com",
 "alan": "ornek.com",
 "ad": "Örnek Mağaza",
 "istenenler": ["ad"],
 "zorunlu": [],
 "kod": "K7Q4-M2XD",
 "bitis": "2026-12-03T10:10:00Z"}
```

- `istenenler`: `ad` (görünen ad) ve/veya `and_kimligi` (gerçek AND kimliği, Peer ID). Kullanıcı her
  birini onay penceresinde paylaşmayabilir; `zorunlu` olanlar paylaşılmazsa site belgeyi reddeder.
- `kod`: Crockford base32 alfabesinden (`0-9 A-Z`, `I L O U` hariç) 8 karakter, `XXXX-XXXX`. Okurken
  büyük harfe çevrilir, tire ve boşluk atılır, `O→0`, `I→1`, `L→1`.
- `bitis`: en çok 10 dakika sonrası.
- Yol 2'de AND isteği `GET <istek_adresi>?kod=<kod>` ile alır; site kod başına ve IP başına deneme sınırı
  koyar.

## Giriş belgesi

JWS Compact: `base64url(başlık) "." base64url(yük) "." base64url(imza)` (dolgusuz base64url).

Başlık tam olarak: `{"alg":"EdDSA","typ":"and-giris+jwt"}`

Yük (alanlar bu sırayla; AND, HTML kaçışı olmadan yazar):

| Alan | Değer |
|---|---|
| `surum` | `1` |
| `iss` | `"and"` |
| `sub` | Kullanıcının bu alana özel kimliği: siteye özel Ed25519 açık anahtarının base64url'i (43 karakter) |
| `aud` | Sitenin kökeni |
| `alan` | İsteğin alanı |
| `istek`, `nonce` | İsteğin `id`'si ve `nonce`'u |
| `kanal` | `"yerel"` (köken tarayıcıdan doğrulandı) ya da `"baglanti"` (`and://` / kod) |
| `iat`, `exp` | Unix saniyesi; `exp = iat + 120` |
| `name` | Görünen ad (en çok 64 karakter), yalnızca istendiyse ve paylaşıldıysa |
| `and_id`, `and_kanit` | Gerçek AND kimliği ve kanıtı, yalnızca istendiyse ve paylaşıldıysa |

İmza, `sub`'daki açık anahtarla `ASCII(base64url(başlık) "." base64url(yük))` üzerine Ed25519'dur.

### Siteye özel anahtar (AND'ın işi; site yalnızca bilir)

```
tohum   = HMAC-SHA256(kimliğin Ed25519 tohumu, "AND-GIRIS/site-anahtari/1" 0x00 alan)
anahtar = Ed25519 anahtar çifti (tohumdan)
sub     = base64url(açık anahtar)
```

Aynı kimlik ve alan için her zaman aynıdır; farklı alanların kimlikleri birbirine bağlanamaz.

### Gerçek AND kimliği kanıtı

`and_kanit`, AND kimliğinin kendi anahtarıyla şu baytların imzasıdır (base64url):

```
"AND-GIRIS-KIMLIK/1" 0x00 alan 0x00 sub
```

Açık anahtar `and_id`'den (libp2p Peer ID, `12D3KooW…`) çıkarılır: base58btc (Bitcoin alfabesi) çöz;
sonuç 38 bayt olmalı ve `00 24 08 01 12 20` ile başlamalı; kalan 32 bayt Ed25519 açık anahtarıdır.

## Doğrulama kuralları

Bir belge ancak bunların hepsi tutarsa kabul edilir; tutmayan ilk kuralın kodu döner:

| Sıra | Kural | Kod |
|---|---|---|
| 1 | Üç parça; başlık `alg=EdDSA`, `typ=and-giris+jwt`; yük JSON; `sub` 32 bayt; imza 64 bayt | `bicim` |
| 2 | İmza `sub` anahtarıyla doğrulanır | `imza` |
| 3 | `iss="and"`, `surum=1`, `kanal` bilinen bir değer, `0 ≤ exp-iat ≤ 120` | `bicim` |
| 4 | `aud` = sitenin kökeni | `koken` |
| 5 | `alan` = sitenin alanı | `alan` |
| 6 | `istek` ve `nonce` sitenin sakladığı açık bir istekle eşleşir | `istek` |
| 7 | `iat ≤ şimdi + 60` ve `exp ≥ şimdi − 60` | `saat` |
| 8 | İsteğin `bitis`'i + 60 sn geçmemiş | `istek` |
| 9 | Site yalnızca yerel kanal istiyorsa `kanal="yerel"` | `kanal` |
| 10 | `and_id` ya da `and_kanit` varsa kanıt doğrulanır | `kanit` |
| 11 | Zorunlu istenenler (`ad` → `name`, `and_kimligi` → `and_id`) var | `eksik` |

Kabul edilen belgenin isteği hemen **kullanıldı** işaretlenir; aynı istekle ikinci belge reddedilir.
Sonuç: `{kimlik: sub, ad?: name, and_kimligi?: and_id, kanal}`.

`saat` hatası çoğunlukla kullanıcının bilgisayar saatinin yanlış olduğunu gösterir; kullanıcıya böyle
söylenmelidir.

## Sitenin uç noktaları (hazır kütüphanelerin sunduğu)

| Uç | Kim | İş |
|---|---|---|
| `GET /.well-known/and-giris.json` | AND | Keşif belgesi |
| `POST <önek>/baslat` | Sayfa | İstek üret, `and_giris` çereziyle tarayıcıya bağla; yanıt `{istek, kesif, kesif_yolu}`; başka kökenden gelen istek `403` |
| `GET <önek>/istek?kod=` | AND | Koda göre açık isteği ver: `{istek}` (kod başına 5, IP başına dakikada 30 deneme) |
| `POST <önek>/yanit` | AND | Belgeyi doğrula (`{belge}`), isteği "tamam" yap |
| `GET <önek>/durum?id=` | Sayfa | `bekliyor` / `tamam` / `suresi_doldu`; `tamam`'da giriş yapılır |
| `POST <önek>/dogrula` | Sayfa | Yerel köprüden gelen belgeyi doğrula (`{belge}`), giriş yap; başka kökenden gelen istek `403` |
| `GET <önek>/saglik` | Herkes | `{surum, koken, alan, saat, kesif, oturum}`; kurulum denetleyicisi için (`oturum`: `kalici`, `gecici` ya da `yok`) |
| `GET <önek>/ben` | Sayfa | Hazır oturumdaki kullanıcı: `{kullanici}` ya da `{kullanici: null}` (yalnızca hazır oturumda) |
| `POST <önek>/cikis?sonra=` | Sayfa | Hazır oturumu kapatır, `sonra`'daki yola (`303`) gider; başka kökenden gelen istek `403` (yalnızca hazır oturumda) |

Hazır oturum protokolün parçası değildir, kütüphanelerin kolaylığıdır: site kendi hesaplarını
kullanmıyorsa kütüphane girişten sonra imzalı bir `and_giris_oturum` çerezi (30 gün) koyar.

Hata yanıtları `{"hata": "<kod>", "ileti": "…"}` biçimindedir; kodlar yukarıdakilere ek olarak `sinir`
(deneme sınırı), `bulunamadi`, `cerez` (istek bu tarayıcıda başlatılmamış), `sunucu` / `depo` (beklenmeyen
sunucu hatası; ayrıntı yanıtta değil sunucu günlüğündedir) ve `site` (belge geçerli ama
site girişi reddetti: kütüphanelerde `giris_yapildi`'nin fırlattığı hata). `site`'nin iletisi düğmede
ziyaretçiye olduğu gibi gösterilir (ör. "Bu sitede yeni hesap açılamıyor."); bu yüzden iç ayrıntı
içermemelidir. Öteki kodların iletisi gösterilmez, düğme kendi metnini kullanır.

"Başka köken": `Origin` başlığı var, `null` değil ve sitenin kökeninden farklı. `Origin`'siz istekler
(AND, tarayıcı dışı istemciler) ve `Origin: null` (`Referrer-Policy: no-referrer` olan sayfalar onu kendi
sitelerinde de yollar) kabul edilir; tarayıcı uçları ayrıca `and_giris` çerezini ister.
