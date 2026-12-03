# AND ile Giriş — Uygulama Planı

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Web sitelerinin birkaç satırla ekleyebildiği, e-postasız, siteye özel kimlikli "AND ile kaydol / giriş yap" sistemi: protokol paketi, dört dilde sunucu kütüphanesi, tarayıcı kitaplığı, AND çekirdeğinde köprü ve onay, WordPress eklentisi, belgeler ve web sitesinde kurulum sihirbazı.

**Architecture:** Protokolün tek kaynağı Go paketi `giris/` (belge üretme + doğrulama + sunucu işleyicisi); Node/PHP/Python kütüphaneleri aynı kuralları aynı test vektörleriyle uygular. AND çekirdeğinde yeni `internal/webgiris` servisi yerel köprüyü (127.0.0.1) ve `and://` akışını yürütür, onayları masaüstü ve terminal arayüzüne olay olarak verir. Site tarafında `and-giris.js` önce yerel köprüyü, olmazsa `and://` + kodu dener.

**Tech Stack:** Go (stdlib + `golang.org/x/net/publicsuffix`), Node.js 18+ (yalnızca `node:` modülleri), PHP 7.4+ (`sodium`), Python 3.9+ (bağımlılıksız), vanilla JS (tarayıcı), WordPress eklenti API'si.

**Spec:** `docs/superpowers/specs/2026-12-03-and-ile-giris-design.md`

## Global Constraints

- Protokol sürümü `1`; `iss` = `and`; JWS başlığı `{"alg":"EdDSA","typ":"and-giris+jwt"}`; base64url dolgusuz.
- Siteye özel anahtar: `tohum = HMAC-SHA256(kimlik tohumu, "AND-GIRIS/site-anahtari/1" || 0x00 || alan)`, `sub = base64url(açık anahtar)`.
- Kimlik kanıtı: Ed25519 imzası `"AND-GIRIS-KIMLIK/1" || 0x00 || alan || 0x00 || sub` üzerine, AND kimlik anahtarıyla.
- Belge ömrü 120 sn (`exp = iat + 120`); istek ömrü en çok 10 dk; saat payı 60 sn.
- Kod: Crockford base32, 8 karakter, `XXXX-XXXX` gösterim; okurken `O→0`, `I/L→1`, tire/boşluk/küçük harf yok sayılır.
- Kanal değerleri: `yerel`, `baglanti`. İstenen değerleri: `ad`, `and_kimligi`.
- Yerel köprü: `127.0.0.1`, portlar `47391, 47392, 47393` (ilk boş olan); uç `POST /giris/v1`, devir `POST /giris/v1/devir` (başlık `X-AND-Devir`); gövde ≤ 16 KB; köken başına 1 bekleyen, köken başına dakikada 10, toplam 3 bekleyen; karar bekleme en çok 3 dk.
- `and://giris?site=<köken>&kod=<kod>&kesif=<keşif adresi>`.
- AND ağ istekleri (yol 1): yalnızca `https` (geliştirici kipinde `http://localhost|127.0.0.1`), yönlendirme yok, 10 sn, gövde ≤ 64 KB, özel/link-local adres yok, `User-Agent: AND/<sürüm>`.
- Site uç noktaları (önek varsayılan `/and-giris`): `GET /.well-known/and-giris.json`, `POST baslat`, `GET istek?kod=`, `POST yanit`, `GET durum?id=`, `POST dogrula`, `GET saglik`. Keşif ve sağlık `Access-Control-Allow-Origin: *`.
- Tarayıcı bağlama çerezi `and_giris`: HttpOnly, SameSite=Lax, Secure (köken https ise), 10 dk; istekte değerin SHA-256 özeti saklanır.
- Deneme sınırları: kod başına 5 yanlış/getirme denemesi, IP başına dakikada 30 `istek?kod=` çağrısı.
- Kütüphaneler bağımlılıksız; tek dosya. Node 18+, PHP 7.4+ (`sodium`), Python 3.9+ (`cryptography` varsa kullanılır).
- AND'ın her yeni kullanıcı metni `dil.T` + en/de/es/fr/ru çevirisi; masaüstü ve terminal yardım kutuları 80 sütuna sığar. `and-giris.js` metinleri tr/en/de/es/fr/ru.
- Yerel yeni veri dosyaları (`web_giris.json`, `giris_siteler.json`, `giris_devir.anahtar`) `dosya.AtomikYaz` ile yazılır ve `GIZLILIK.md` tablosuna eklenir.
- README.md (EN) ve README.tr.md (TR) birlikte güncellenir. Commit mesajları Türkçe, `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>` ile biter. Push yalnızca kullanıcı isteyince.
- AND çekirdeği görevleri (Görev 9–13) başka oturumun commit'lenmemiş bildirim çalışmasıyla aynı dosyalara dokunur: `superpowers:using-git-worktrees` ile `web-giris` dalında yapılır; birleştirme o çalışma commit'lendikten sonra.

## Review Focus

1. **Kullanıcının bilgisayar saati kaymış** (> 60 sn): giriş "imza geçersiz" gibi değil, "bilgisayarının saati yanlış" diye anlaşılır biçimde başarısız olmalı → Görev 1 (`ErrSaat`), Görev 4/5/6 (kütüphane hata kodu `saat`), Görev 7 (SDK iletisi).
2. **Köken yazım farkları ve ters vekil** (`https://Ornek.com/`, `:443`, sitenin `Host` başlığı farklı): yapılandırılan köken normalleştirilip yalnızca o kullanılır; istek `Host`'u hiç kullanılmaz → Görev 1 (`KokenNormalize`), Görev 2/4/5/6 (farklı `Host` ile doğrulama testi).
3. **Çift tıklama / iki sekme** aynı anda giriş başlatır: köprü ikinci isteği `409 bekleyen` ile reddeder; SDK sessizce düşmez, "AND'da bekleyen bir onay var" der → Görev 9 (köprü testi), Görev 7 (SDK testi).
4. **Türkçe karakterli ve emojili adlar** (`Ümit Çağrı 🎉`, 64 karakterden uzun ad kırpılır): bütün kütüphaneler aynı UTF-8 sonucu verir → Görev 1 (vektörlere eklenir), Görev 4/5/6 vektörleri koşar.
5. **Kullanıcı sayfayı kapatır ya da vazgeçer** (yol 2 sırasında): AND'daki onay penceresi kapanır; SDK iptalde bekleme panelini kapatır ve düğme yeniden kullanılabilir → Görev 9 (bağlam iptali testi), Görev 7.

---

## Aşama A — Protokol (Go)

### Görev 1: `giris` paketi — belge, anahtar, kanıt, kod, köken/alan

**Files:**
- Create: `giris/doc.go`, `giris/belge.go`, `giris/anahtar.go`, `giris/kod.go`, `giris/koken.go`, `giris/peer.go`
- Create: `giris/belge_test.go`, `giris/kod_test.go`, `giris/koken_test.go`, `giris/vektor_test.go`
- Create: `giris/testdata/vektorler.json`, `giris/PROTOKOL.md` (sitelere yönelik protokol tanımı; spec'in Protokol bölümü + doğrulama kuralları)

**Interfaces:**
- Produces (paket `giris`, import `github.com/lucian95511/and/giris`):
  - `const Surum = 1; KanalYerel = "yerel"; KanalBaglanti = "baglanti"; IstenenAd = "ad"; IstenenAndKimligi = "and_kimligi"`
  - `type Istek struct { Surum int "surum"; ID "id"; Nonce "nonce"; Koken "koken"; Alan "alan"; Ad "ad,omitempty"; Istenenler []string "istenenler"; Zorunlu []string "zorunlu"; Kod "kod,omitempty"; Bitis time.Time "bitis" }` (json etiketleri tırnak içindeki adlar)
  - `type Yuk struct { Surum, Iss, Sub, Aud, Alan, Istek, Nonce, Kanal, Iat int64, Exp int64, Name "name,omitempty", AndID "and_id,omitempty", AndKanit "and_kanit,omitempty" }` (json adları spec'teki gibi)
  - `type Paylasim struct { Ad string; AndKimligi bool }`
  - `type Kullanici struct { Kimlik string "kimlik"; Ad string "ad,omitempty"; AndKimligi string "and_kimligi,omitempty"; Kanal string "kanal" }`
  - `type Beklenen struct { Koken, Alan string; YalnizYerel bool; Zorunlu []string }`
  - `func IstekUret(koken, alan, ad string, istenenler, zorunlu []string, simdi time.Time) (Istek, error)`
  - `func SiteAnahtari(kimlik ed25519.PrivateKey, alan string) ed25519.PrivateKey`
  - `func BelgeUret(kimlik ed25519.PrivateKey, peerID, ad string, ist Istek, kanal string, p Paylasim, simdi time.Time) (string, error)`
  - `func Ayristir(belge string) (Yuk, error)` — biçim + `sub` anahtarıyla imza
  - `func Dogrula(belge string, b Beklenen, ist Istek, simdi time.Time) (Kullanici, error)` — spec'in 7 kuralı (istek "kullanıldı" işaretini çağıran yapar)
  - Hata değerleri: `ErrBicim, ErrImza, ErrKoken, ErrAlan, ErrIstek, ErrSaat, ErrKanal, ErrEksik, ErrKanit` ve `func HataKodu(err error) string` → `bicim|imza|koken|alan|istek|saat|kanal|eksik|kanit`
  - `func KanitUret(kimlik ed25519.PrivateKey, alan, sub string) string`, `func KanitDogrula(peerID, alan, sub, kanit string) error`
  - `func PeerAnahtari(peerID string) (ed25519.PublicKey, error)` (base58btc, önek `00 24 08 01 12 20`; DeltaX `ed25519PeerAnahtari` ile aynı)
  - `func KodUret() string` (`XXXX-XXXX`), `func KodNormalize(s string) (string, bool)` (8 karakter, tiresiz)
  - `func KokenNormalize(s string, gelistirici bool) (string, error)` (küçük harf, sondaki `/` yok, varsayılan port yok; https zorunlu, geliştiricide `http://localhost|127.0.0.1[:port]`)
  - `func AlanGecerli(koken, alan string) error` (alan = ana bilgisayar ya da üst alanı; `publicsuffix.PublicSuffix(alan) != alan`)
  - `const AdSiniri = 64` (rune; `name` kırpılır)

- [ ] **Step 1: Testleri yaz** — `belge_test.go`:
  - `TestBelge_GidisDonus`: sabit tohumlu kimlik, `IstekUret` + `BelgeUret(..., KanalYerel, Paylasim{Ad:true}, t0)` → `Dogrula(..., t0+30s)` `Kullanici{Kimlik: sub, Ad: "Umut", Kanal: "yerel"}`.
  - `TestBelge_Kurallar`: tablo; her satırda tek bir şey bozulur ve beklenen hata: başka kökene `ErrKoken`; başka alan `ErrAlan`; başka nonce/id `ErrIstek`; `t0+10m` `ErrSaat`; `t0-5m` (gelecekten) `ErrSaat`; `YalnizYerel` + `baglanti` `ErrKanal`; `Zorunlu: ["ad"]` + ad paylaşılmamış `ErrEksik`; bozuk `and_kanit` `ErrKanit`; yükte tek bayt değişmiş `ErrImza`; `typ` farklı `ErrBicim`.
  - `TestSiteAnahtari_SabitVeAyri`: aynı alan → aynı `sub`; `ornek.com` ≠ `baska.com`; `sub` 43 karakter.
  - `TestKanit`: `KanitUret` → `KanitDogrula(peerID…)` nil; başka alan ya da başka `sub` → hata.
  - `TestAd_UTF8VeKirpma`: `Ümit Çağrı 🎉` aynen döner; 100 rune'luk ad 64 rune'a kırpılır.
  - `kod_test.go`: `KodUret` biçimi `^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$`; `KodNormalize("k7q4 m2xd")` = `K7Q4M2XD, true`; `"O0I1-L000"` → `00111000`; 7 ya da 9 karakter → `false`.
  - `koken_test.go`: `KokenNormalize("https://Ornek.com:443/")` = `https://ornek.com`; `http://ornek.com` hata; `http://localhost:3000` geliştiricide kabul, değilse hata. `AlanGecerli`: (`https://giris.ornek.com`, `ornek.com`) nil; (`https://ornek.com`, `baska.com`) hata; (`https://a.github.io`, `github.io`) hata; (`https://ornek.co.uk`, `co.uk`) hata.
- [ ] **Step 2: Koş, derlenmediğini/başarısızlığı gör** — `go test ./giris/` → FAIL (tanımsız).
- [ ] **Step 3: Paketi yaz.** JWS: `başlık.yük` ASCII'si siteye özel anahtarla imzalanır; yük alanları
  şu sırayla ve HTML kaçışı kapalı (`json.Encoder.SetEscapeHTML(false)`, sondaki satır sonu atılır)
  yazılır: `surum, iss, sub, aud, alan, istek, nonce, kanal, iat, exp, name, and_id, and_kanit` (Ed25519
  belirlenimli olduğundan diğer diller test yardımcılarında aynı belgeyi bayt bayt üretebilir); `Ayristir` yalnızca `alg=EdDSA`, `typ=and-giris+jwt` kabul eder, `sub` 32 bayta çözülmezse `ErrBicim`. `IstekUret`: `id` 16, `nonce` 32 rastgele bayt (crypto/rand), `Kod: KodUret()`, `Bitis: simdi+10dk`, istenenler yalnızca bilinen değerler, zorunlu ⊆ istenenler. `Dogrula`, zaman denetiminde `iat > simdi+60s` ya da `exp < simdi-60s` → `ErrSaat`.
- [ ] **Step 4: Test vektörleri.** `vektor_test.go`: `-guncelle` bayrağıyla `testdata/vektorler.json`'u üretir, bayraksız okuyup doğrular. Biçim: `{"kimlik_tohumu_hex", "peer_id", "alan_vektorleri":[{"alan","sub"}], "belgeler":[{"ad","belge","beklenen":{koken,alan,yalniz_yerel,zorunlu},"istek":{…},"simdi":<unix>,"sonuc":{kimlik,ad,and_kimligi,kanal}|null,"hata":"<HataKodu>|"}], "peer_idler":[{"peer_id","acik_anahtar_hex"|null}], "kodlar":[{"girdi","normal"|null}], "uretim":[{"istek":{…},"kanal","paylasim":{ad,and_kimligi},"ad","simdi","belge"}]}` (`uretim`: aynı tohumla `BelgeUret`'in birebir çıktısı; diğer dillerin test yardımcıları bunu yeniden üretir). Belgeler: geçerli yerel, geçerli bağlantı + and_id, Review Focus 4 adı, her `HataKodu` için birer bozuk örnek. `go test ./giris/ -run Vektor -guncelle` sonra bayraksız koş.
- [ ] **Step 5: Koş** — `go test ./giris/` → PASS; `go vet ./giris/`.
- [ ] **Step 6: Commit** — `git add giris/ && git commit` ("giris: AND ile giriş protokol paketi ve test vektörleri").

### Görev 2: Go sunucu işleyicisi `giris.Isleyici`

**Files:**
- Create: `giris/sunucu.go`, `giris/depo.go`, `giris/sunucu_test.go`

**Interfaces:**
- Consumes: Görev 1.
- Produces:
  - `type Ayar struct { Koken, Alan, Ad string; Istenenler, Zorunlu []string; YalnizYerel bool; Onek string; Depo Depo; GirisYapildi func(w http.ResponseWriter, r *http.Request, k Kullanici) error; Saat func() time.Time; Gelistirici bool }`
  - `type Kayit struct { Istek Istek; TarayiciOzeti string; Durum string /* "bekliyor"|"tamam"|"kullanildi" */; Kullanici *Kullanici; Denemeler int }`
  - `type Depo interface { Kaydet(Kayit) error; ID(string) (Kayit, bool); Kod(string) (Kayit, bool); Guncelle(Kayit) error }`; `func BellekDepo() Depo` (süresi geçenleri ayıklar)
  - `func Isleyici(a Ayar) (http.Handler, error)` — kök `/`'e bağlanır; `/.well-known/and-giris.json` ve `Onek+"/…"` uçlarını sunar.
  - JSON yanıtları: `baslat` → `{"istek":Istek,"kesif":"<url>","kesif_yolu":"<alan ya da tam adres>"}`; hata → `{"hata":"<HataKodu|sinir|bulunamadi|cerez>","ileti":"…"}`; `durum` → `{"durum":"bekliyor"|"tamam"|"suresi_doldu","kullanici"?}`; `dogrula` → `{"kullanici":Kullanici}`; `saglik` → `{"surum":1,"koken","alan","saat":<unix>,"kesif":true}`.

- [ ] **Step 1: Testleri yaz** (`httptest`, AND tarafını `BelgeUret` ile taklit eder):
  - `TestIsleyici_Yerel`: `baslat` çerez koyar → belge üret → `dogrula` (aynı çerezle) 200 ve `GirisYapildi` bir kez çağrıldı; aynı belge ikinci kez → `istek`; çerezsiz → 403 `cerez`.
  - `TestIsleyici_Baglanti`: `baslat` → `GET istek?kod=<kod>` (çerezsiz, AND gibi) istek döner → `POST yanit` 200 → `durum?id=` (çerezle) `tamam` ve `GirisYapildi` burada çağrılır; başka çerezle `durum` → 403.
  - `TestIsleyici_KodSiniri`: aynı kod için 6. yanlış/getirme → 429 `sinir`.
  - `TestIsleyici_KesifVeSaglik`: iki uç da `Access-Control-Allow-Origin: *`; keşifte `yanit_adresi` kökenle başlar.
  - `TestIsleyici_HostYokSayilir` (Review Focus 2): `Host: baska.com` başlıklı istekle akış yine `Ayar.Koken` ile doğrulanır.
  - `TestIsleyici_YanlisAyar`: `Koken: "http://ornek.com"` → `Isleyici` hata döner, ileti "https" içerir.
- [ ] **Step 2: Koş** → FAIL.
- [ ] **Step 3: Yaz.** Çerez değeri 32 rastgele bayt base64url; depoda SHA-256 özeti. `yanit` belgeyi doğrular, `Kayit.Durum="tamam"`, `Kullanici` yazar; `durum` çerez eşleşirse `GirisYapildi`'yi çağırıp `kullanildi` yapar. IP sınırı için bellek içi kayan pencere (IP = `RemoteAddr`; `X-Forwarded-For` yok sayılır, belgede yazılır).
- [ ] **Step 4: Koş** → PASS; `go vet ./giris/`.
- [ ] **Step 5: Commit** ("giris: Go sunucu işleyicisi (baslat/istek/yanit/durum/dogrula/saglik)").

## Aşama B — Site tarafı kütüphaneleri

### Görev 3: Taşınabilir PHP ve Python (yalnızca test için)

**Files:** yok (scratchpad).

- [ ] **Step 1:** Resmi taşınabilir PHP 8.3 NTS x64 zip'ini (windows.php.net) ve Python 3.12 embeddable zip'ini (python.org) scratchpad'de ayrı boş klasörlere indir; sha256'yı sitenin yayımladığıyla karşılaştır. PHP için `php.ini`'de `extension_dir="ext"` ve `extension=sodium`, `extension=openssl`.
- [ ] **Step 2:** `php -r "var_dump(function_exists('sodium_crypto_sign_verify_detached'));"` → `bool(true)`; `python -c "import hashlib, hmac; print('tamam')"` → `tamam`.

### Görev 4: Node.js kütüphanesi

**Files:**
- Create: `giris/node/and-giris.js`, `giris/node/test.js`, `giris/node/package.json` (`"name":"and-giris"`, `"main":"and-giris.js"`, `"engines":{"node":">=18"}`, bağımlılık yok)

**Interfaces:**
- Consumes: `giris/testdata/vektorler.json`, Görev 2'deki uç noktalar ve JSON biçimleri (aynısı).
- Produces: `module.exports = { andGiris, belgeDogrula, bellekDepo, HATA_KODLARI }`
  - `andGiris({ koken, alan?, ad?, istenenler=['ad'], zorunlu=[], yalnizYerel=false, onek='/and-giris', depo=bellekDepo(), girisYapildi: async (kullanici, req, res) => {}, gelistirici=false })` → `(req, res, next?) => void` (Express ara yazılımı ve çıplak `http` işleyicisi; eşleşmeyen yolda `next()` ya da 404)
  - `belgeDogrula(belge, { koken, alan, yalnizYerel, zorunlu }, istek, simdi = Date.now()/1000)` → `{ kimlik, ad?, andKimligi?, kanal }`; hata: `Error` ve `.kod` (`HATA_KODLARI` içinden).
- [ ] **Step 1: Testleri yaz** (`node:test`): bütün vektörler (`sonuc`/`hata` eşleşir); testteki `belgeUretTest(tohumHex, peerID, ad, istek, kanal, paylasim, simdi)` yardımcısı (yalnızca test dosyasında; HMAC türetme + `crypto.sign(null, …)` Ed25519, JWK `d` ile) önce `uretim` vektörlerini bayt bayt yeniden üretir, sonra Görev 2'deki altı akış testinde AND'ın yerine geçer (gerçek `http.createServer` üzerinde).
- [ ] **Step 2:** `node --test giris/node/test.js` → FAIL.
- [ ] **Step 3: Yaz.** Ed25519 doğrulama: `crypto.createPublicKey({ key: { kty:'OKP', crv:'Ed25519', x: sub }, format:'jwk' })` + `crypto.verify(null, veri, anahtar, imza)`; Peer ID base58 çözümü BigInt ile; HMAC/SHA-256 `node:crypto`.
- [ ] **Step 4:** `node --test giris/node/test.js` → PASS.
- [ ] **Step 5: Commit** ("giris/node: Node.js kütüphanesi").

### Görev 5: Python kütüphanesi

**Files:**
- Create: `giris/python/and_giris.py`, `giris/python/test_and_giris.py`

**Interfaces:**
- Produces: `class AndGiris(koken, alan=None, ad='', istenenler=('ad',), zorunlu=(), yalniz_yerel=False, onek='/and-giris', depo=None, giris_yapildi=None, gelistirici=False)`; `.wsgi(environ, start_response)` (WSGI uygulaması; `giris_yapildi(kullanici, environ) -> list[tuple[str,str]]` ek yanıt başlıkları — ör. `Set-Cookie` — döner); `.flask_blueprint()`; `.django_urlpatterns()`; modül düzeyi `belge_dogrula(belge, beklenen: dict, istek: dict, simdi=None) -> dict`, `class GirisHatasi(Exception)` (`.kod`), `bellek_depo()`.
- [ ] **Step 1: Testleri yaz** (`unittest`): bütün vektörler; test dosyasındaki `belge_uret_test(...)` yardımcısı (saf Ed25519 imzalama, RFC 8032) `uretim` vektörlerini bayt bayt yeniden üretir ve WSGI üzerinden Görev 2'deki akış testlerinde AND'ın yerine geçer (`wsgiref.util.setup_testing_defaults`); `cryptography` olmadan saf Ed25519 yolunun seçildiğini doğrulayan test.
- [ ] **Step 2:** `<taşınabilir python> -m unittest giris/python/test_and_giris.py` → FAIL.
- [ ] **Step 3: Yaz.** Saf Ed25519 doğrulaması RFC 8032'nin başvuru algoritmasıyla (nokta çözme + `[S]B = R + [k]A` denetimi, `S < L`); `cryptography` içe aktarılabiliyorsa onu kullanır. RFC 8032 test vektörleri (TEST 1–3) de teste eklenir.
- [ ] **Step 4:** aynı komut → PASS.
- [ ] **Step 5: Commit** ("giris/python: bağımlılıksız Python kütüphanesi").

### Görev 6: PHP kütüphanesi (yönlendirmesiz tek dosya)

**Files:**
- Create: `giris/php/and-giris.php`, `giris/php/and-giris-ayar.ornek.php`, `giris/php/test.php`

**Interfaces:**
- Produces: `final class AndGiris` — `static ayarla(array $a)` (anahtarlar: `koken, alan, ad, istenenler, zorunlu, yalniz_yerel, depo_klasoru, giris_yapildi(callable(array $kullanici)), gelistirici`), `static dugme(array $secenekler = []): void` (script + `div[data-and-giris]` yazar, `data-adres` dosyanın kendi adresi + `?u=`), `static isle(): void` (ön denetleyici), `static belgeDogrula(string $belge, array $beklenen, array $istek, ?int $simdi = null): array`, `class AndGirisHatasi extends Exception` (`->kod`).
  - `and-giris.php` doğrudan istenince (`?u=baslat|istek|yanit|durum|dogrula|saglik|kesif`) yanındaki `and-giris-ayar.php`'yi yükler ve `isle()` çalıştırır; `require` edilince yalnızca sınıfı tanımlar (ve ayar dosyası varsa yükler).
  - Depo: `depo_klasoru` (varsayılan `sys_get_temp_dir()/and-giris`) içinde istek başına JSON dosyası + kod dizini dosyası; `flock`.
  - `sodium` yoksa `isle()` 500 ve "PHP'de sodium eklentisi kapalı" iletisi; `saglik` bunu `"sodium":false` ile bildirir.
- [ ] **Step 1: Testleri yaz** (`test.php`, saf PHP, çıkış kodu): bütün vektörler; `belgeUretTest(...)` yardımcısı (`sodium_crypto_sign_seed_keypair` + `sodium_crypto_sign_detached`) `uretim` vektörlerini bayt bayt yeniden üretir; PHP yerleşik sunucusuyla (`php -S`) Görev 2'deki akışlar (test betiği sunucuyu başlatır, `file_get_contents` + akış bağlamıyla çağırır).
- [ ] **Step 2:** `<php> giris/php/test.php` → FAIL.
- [ ] **Step 3: Yaz** (Peer ID base58'i bignum'suz bayt dizisi aritmetiğiyle).
- [ ] **Step 4:** aynı komut → `TAMAM` ve çıkış 0; `<php> -l giris/php/and-giris.php`.
- [ ] **Step 5: Commit** ("giris/php: yönlendirmesiz tek dosya PHP kütüphanesi").

### Görev 7: Tarayıcı kitaplığı `and-giris.js`

**Files:**
- Create: `giris/js/and-giris.js`, `giris/js/test.js`, `giris/js/logo.svg` (AND logosunun tek renkli SVG'si; dosyaya gömülür)

**Interfaces:**
- Consumes: site uç noktaları ve yanıt biçimleri (Görev 2); köprü yanıtları: `200 {belge}`, `403 {hata:"reddedildi"}`, `409 {hata:"bekleyen"}`, `429`, `503 {hata:"kilitli"}`.
- Produces: `window.ANDGiris = { dugme(el, secenekler), basla(secenekler) → Promise<{kimlik, ad?, andKimligi?, kanal}>, surum }`; otomatik başlatma: `[data-and-giris]` öğeleri (`data-adres`, `data-sonra`, `data-metin` kaydol|giris, `data-tema` acik|koyu|otomatik, `data-boyut` kucuk|orta|buyuk, `data-dil`, `data-yontem` otomatik|yerel|baglanti). Başarıda `and-giris:tamam` olayı yayar, `sonra` verilmişse oraya gider. Node'da `module.exports = { _ic }` ile saf işlevler: `ucAdresi(adres, ad)`, `dilSec(sayfaDili, verilen)`, `kodGoster(kod)`, `akis(bagimliliklar)` (fetch/aç/zaman enjekte edilir).
- [ ] **Step 1: Testleri yaz** (`node:test`, sahte `fetch`/`ac`):
  - `ucAdresi('/and-giris','baslat')` = `/and-giris/baslat`; `ucAdresi('/and-giris.php?u=','baslat')` = `/and-giris.php?u=baslat`.
  - akış: köprü 200 → `dogrula` çağrılır, `and://` açılmaz; köprü bağlantı hatası → `and://giris?site=…&kod=…&kesif=…` açılır ve `durum` yoklanır; köprü 403 → "reddedildi" hatası, yol 1'e geçilmez; köprü 409 → "AND'da bekleyen bir onay var" (Review Focus 3); `dogrula` `{hata:"saat"}` → "Bilgisayarının saati yanlış" iletisi (Review Focus 1); iptal → bekleme durur, düğme yeniden etkin (Review Focus 5).
  - 6 dilin her birinde bütün metin anahtarları var.
- [ ] **Step 2:** `node --test giris/js/test.js` → FAIL.
- [ ] **Step 3: Yaz.** Düğme ve panel gölge DOM'da; renkler AND'ın Klasik teması (mavi-mor); `prefers-color-scheme`; klavye ve `aria-live` durum metni; panelde kod kopyalama, "Başka cihazdasın?" metni (`kesif_yolu` + kod), 2,5 sn odak değişmezse "AND'ı indir" bağlantısı (`https://and-community.vercel.app/`). Köprü portları sırayla, her biri 1,5 sn bağlantı zaman aşımıyla.
- [ ] **Step 4:** `node --test giris/js/test.js` → PASS; dosya boyutu gzip ≤ 15 KB (`node -e` ile ölç).
- [ ] **Step 5: Commit** ("giris/js: tarayıcı kitaplığı (düğme, yerel köprü, and:// + kod)").

### Görev 8: Örnek site

**Files:**
- Create: `giris/ornek/sunucu.js`, `giris/ornek/sayfalar/` (giris.html, hesabim.html), `giris/ornek/README.md`

**Interfaces:**
- Consumes: Görev 4 (`andGiris`), Görev 7 (`and-giris.js`).
- Produces: `node giris/ornek/sunucu.js [--port 3000]` → `http://localhost:3000`: giriş sayfası (düğme), `/hesabim` (kimlik, ad, kanal; çıkış). Oturum: bellek içi çerez. `gelistirici: true`.
- [ ] **Step 1:** Duman testi `giris/ornek/test.js`: sunucuyu başlat, `GET /` 200 ve `data-and-giris` içerir; `GET /.well-known/and-giris.json` 200; `GET /and-giris/saglik` `surum:1`.
- [ ] **Step 2:** `node --test giris/ornek/test.js` → önce FAIL, yazınca PASS.
- [ ] **Step 3: Commit** ("giris/ornek: üç komutla çalışan örnek site").

## Aşama C — AND çekirdeği (`web-giris` dalında, git worktree)

### Görev 9: `internal/webgiris` servisi ve yerel köprü

**Files:**
- Create: `internal/webgiris/servis.go`, `kopru.go`, `kayit.go`, `ayar.go`, `servis_test.go`, `kopru_test.go`

**Interfaces:**
- Consumes: `giris` paketi; `internal/crypto.Identity` (`PrivateKey()`, `Name()`); `internal/dosya.AtomikYaz`.
- Produces:
  - `type Ayarlar struct { Acik bool "acik"; Gelistirici bool "gelistirici" }` — `web_giris.json`, varsayılan `{Acik:true}`.
  - `type SiteKaydi struct { Alan, Koken, Ad string; Ilk, Son time.Time; Paylasilanlar []string; Hatirla bool }` — `giris_siteler.json`.
  - `type Onay struct { ID string; Istek giris.Istek; Kanal string; Ilk bool; Gelistirici bool }`
  - `type Secim struct { Onay, Ad, AndKimligi, Hatirla bool }`
  - `type Olay struct { Onay *Onay; Iptal string; Bildirim string; Hata bool }`
  - `func Yeni(dataDir, surum string) (*Servis, error)`; `(*Servis) KimlikAyarla(id *crypto.Identity)`; `Baslat(ctx) error` (köprüyü açar, `giris_devir.anahtar` yazar); `Olaylar() <-chan Olay`; `Karar(id string, s Secim) error`; `Ayarlar() Ayarlar`; `AyarlarKaydet(Ayarlar) error`; `Siteler() []SiteKaydi`; `Unut(alan string) error`; `Port() int`.
- [ ] **Step 1: Testleri yaz:**
  - `TestKopru_OriginBaglama`: `Origin: https://kotu.com` + `istek.koken=https://ornek.com` → 400, olay yok.
  - `TestKopru_Onay`: geçerli istek → `Olaylar()`'dan `Onay` gelir → `Karar(onay, Ad:true)` → yanıt 200 `{belge}` ve `giris.Dogrula` ile `kanal=yerel`, `name` var; `giris_siteler.json` yazıldı.
  - `TestKopru_Ret`: `Karar(Onay:false)` → 403 `reddedildi`.
  - `TestKopru_BekleyenVeSinir` (Review Focus 3): aynı kökenden ikinci istek → 409 `bekleyen`; 4. farklı köken bekleyen → 429.
  - `TestKopru_Iptal` (Review Focus 5): istemci bağlamı iptal → `Olay{Iptal: id}`.
  - `TestKopru_Kilitli`: kimlik ayarlanmamışken → 503 `kilitli`.
  - `TestKopru_Hatirla`: `Hatirla:true` yerel onaydan sonra aynı istenenlerle ikinci istek olay üretmeden 200 döner ve `Olay{Bildirim}` gelir; fazladan `and_kimligi` istenince yine `Onay` gelir.
  - `TestKopru_CORS`: `OPTIONS` → `Access-Control-Allow-Origin: https://ornek.com`, `Access-Control-Allow-Private-Network: true`; `http://ornek.com` kökeni reddedilir; geliştirici kipinde `http://localhost:3000` kabul.
  - `TestKopru_PortCakismasi`: 47391 doluyken 47392'yi açar.
  - `TestAyar_Kapali`: `Acik:false` → köprü dinlemez.
- [ ] **Step 2:** `go test ./internal/webgiris/` → FAIL.
- [ ] **Step 3: Yaz.** Gövde ≤ 16 KB; köprü yalnızca `127.0.0.1`; onay olmadan kişisel bilgi dönmez.
- [ ] **Step 4:** → PASS; `go vet`.
- [ ] **Step 5: Commit** ("webgiris: yerel köprü ve onay servisi").

### Görev 10: `and://` bağlantısı, kodla giriş, devir, şema kaydı

**Files:**
- Create: `internal/webgiris/baglanti.go`, `istemci.go`, `devir.go`, `sema_windows.go`, `sema_linux.go`, `sema_diger.go`, `baglanti_test.go`

**Interfaces:**
- Consumes: Görev 9.
- Produces: `(*Servis) BaglantiAc(ctx, baglanti string) error` (`and://giris?…` ayrıştırır, keşif → istek → onay → `yanit` POST; sonuç `Olay{Bildirim}` ya da `Olay{Bildirim, Hata:true}`); `(*Servis) KodlaGiris(ctx, adres, kod string) error` (adres `ornek.com` ise `https://ornek.com/.well-known/and-giris.json`, `ornek.com/and-giris.php` gibi yol içeriyorsa `https://…?u=kesif`); `func Devret(dataDir, baglanti string) bool`; `func SemaKaydet(exe string) error`; `func SemaSil() error`.
- [ ] **Step 1: Testleri yaz** (`httptest.NewTLSServer` + servise test istemcisi enjekte edilir):
  - `TestBaglanti_Akis`: sahte site (Görev 2'nin `giris.Isleyici`'si TLS sunucuda) → `BaglantiAc` → `Onay` → `Karar` → sitede `durum` `tamam`.
  - `TestBaglanti_Kurallar`: `kesif` başka kökende → hata; `http://` site (geliştirici kapalı) → hata; yönlendirme yapan keşif → hata; 65 KB yanıt → hata; özel adrese (`10.0.0.1`) çözülen ad → hata.
  - `TestBaglanti_Ayristirma`: eksik `kod` / bozuk `site` → hata; `KodNormalize` kullanılır.
  - `TestDevir`: çalışan servise `Devret` → `BaglantiAc` tetiklenir; yanlış anahtarla devir 403; `Origin` başlıklı devir 403.
  - `TestSema_Windows` (yalnızca Windows, geçici `HKCU\Software\Classes\and-test` altına yazıp okur; gerçek `and` anahtarına dokunmaz — şema adı test için değiştirilebilir değişkendir).
- [ ] **Step 2:** → FAIL. **Step 3:** yaz. **Step 4:** → PASS.
- [ ] **Step 5: Commit** ("webgiris: and:// bağlantısı, kodla giriş, devir ve şema kaydı").

### Görev 11: Masaüstü arayüzü

**Files:**
- Modify: `internal/masaustu/cekirdek.go` (`Cekirdek.WebGiris *webgiris.Servis`), `internal/masaustu/api.go` (yollar), `internal/masaustu/metinler.go`, `internal/masaustu/web/uygulama.js`, `internal/masaustu/web/uygulama.css`, `internal/masaustu/pencere_windows.go` (öne getirme)
- Create: `internal/masaustu/webgiris.go`, `internal/masaustu/webgiris_test.go`

**Interfaces:**
- Consumes: Görev 9–10.
- Produces: SSE olayı `webgiris` (`{tur:"onay"|"iptal"|"bildirim", onay?, id?, metin?, hata?}`); API: `POST /api/webgiris/karar {id,onay,ad,and_kimligi,hatirla}`, `GET|POST /api/webgiris/ayar`, `GET /api/webgiris/siteler`, `POST /api/webgiris/unut {alan}`, `POST /api/webgiris/kod {adres,kod}`.
- [ ] **Step 1: Testleri yaz** (`webgiris_test.go`, mevcut `masaustu_test.go` sürücüsüyle): onay olayı SSE'de görünür; `karar` servise iletilir; `siteler`/`unut`; ayar kaydı; oturum çerezi olmadan 401.
- [ ] **Step 2:** → FAIL. **Step 3:** yaz: onay diyaloğu (spec'teki çizim; `baglanti` kanalında uyarı satırı; geliştirici etiketi; zorunlu kutular kilitli), Ayarlar'da "Web siteleriyle giriş" kartı (aç/kapat, geliştirici kipi, Bağlı siteler listesi + Unut, Kodla giriş), Ctrl+K "Siteye kodla giriş"; onay gelince pencere öne gelir. Bütün metinler `metinler.go` + 5 çeviri.
- [ ] **Step 4:** → PASS; önizlemede (ONIZLEME) başsız Edge ile diyalog ve ayar kartının ekran görüntüsü, sayfa hatası yok.
- [ ] **Step 5: Commit** ("masaustu: AND ile giriş onayı ve Bağlı siteler").

### Görev 12: Terminal arayüzü

**Files:**
- Create: `internal/tui/webgiris.go`, `internal/tui/webgiris_test.go`
- Modify: `internal/tui/app.go` (olay aboneliği, katman ekranı, Ayarlar girişi), `dil/ceviriler/tui.json`

**Interfaces:**
- Consumes: Görev 9–10 (`tui.WebGiris *webgiris.Servis` paket değişkeni, `HariciBaglanti` deseni).
- [ ] **Step 1: Testleri yaz:** onay ekranı açılır (alan, kod, paylaşılacaklar), `y` → `Karar(Onay:true)`, `n` → ret, `boşluk` kutuları değiştirir; Ayarlar'da Bağlı siteler ve Kodla giriş; 80×24'te taşma yok.
- [ ] **Step 2:** → FAIL. **Step 3:** yaz (çeviriler `tui.json`'a yalnızca ekleyerek). **Step 4:** → PASS.
- [ ] **Step 5: Commit** ("tui: AND ile giriş onayı ve Bağlı siteler").

### Görev 13: `cmd/and` bağlantısı, belgeler, gizlilik

**Files:**
- Modify: `cmd/and/main.go` (`--giris <bağlantı>`: kilitten önce `webgiris.Devret`; başarısızsa normal açılış ve bağlantı kimlik açılınca işlenir; servis kurulumu, `KimlikAyarla`, `SemaKaydet(os.Executable())`), `cmd/and/komut.go` (`--giris` bayrağı yardımda), `GIZLILIK.md`, `README.md`, `README.tr.md`, `SECURITY.md` (köprü ve tehdit özeti)
- Test: `cmd/and/komut_test.go`

- [ ] **Step 1: Test:** `masaustuSecilsin([]string{"--giris","and://giris?..."})` masaüstünü seçer; `--giris` bağlantısı ayrıştırılır.
- [ ] **Step 2–4:** yaz, `go test ./cmd/and/ ./internal/webgiris/ ./internal/masaustu/ ./internal/tui/` → PASS. `GIZLILIK.md` tablosuna üç dosya; README'lere "AND ile giriş" bölümü (kullanıcı için: onay, Bağlı siteler, kodla giriş).
- [ ] **Step 5: Commit** ("and: AND ile giriş bağlantısı, belgeler").

## Aşama D — Kolay kurulum, WordPress, uçtan uca, yayın

### Görev 14: WordPress eklentisi

**Files:**
- Create: `giris/wordpress/and-giris/and-giris.php` (eklenti başlığı: Plugin Name "AND ile Giriş", Requires PHP 7.4, Text Domain `and-giris`), `giris/wordpress/and-giris/readme.txt`, `giris/wordpress/and-giris/languages/` (tr/en … .po/.mo yerine PHP dizileri), `giris/wordpress/test.php`, `giris/wordpress/paketle.js` (kütüphane dosyalarını kopyalayıp `and-giris.zip` üretir)

**Interfaces:**
- Consumes: Görev 6 (`AndGiris`), Görev 7 (`and-giris.js`).
- Produces: `login_form` ve `register_form` kancalarında düğme; `rest_api_init` altında `/wp-json/and-giris/v1/<uç>` (keşif `kesif` ucu; `.well-known` yoksa panel tam adresi gösterir); kullanıcı eşleme `user_meta and_giris_sub`; yoksa ve kayıt açıksa `wp_insert_user` (kullanıcı adı addan, çakışmada sayı eki; e-posta boş); `wp_set_auth_cookie`; Ayarlar › AND ile giriş (istenenler, tema, yalnızca yerel, yeni kayda izin); profil sayfasında "AND bağla / bağı kaldır".
- [ ] **Step 1: Testleri yaz** (`test.php`, WordPress işlevleri taklit edilir: `add_action`, `get_user_meta`, `wp_insert_user`…): mevcut kullanıcı `sub` ile bulunur; yeni kullanıcı açılır; kayıt kapalıysa açılmaz ve hata; kullanıcı adı çakışması `umut-2`.
- [ ] **Step 2–4:** `<php> giris/wordpress/test.php` FAIL → yaz → PASS; `<php> -l` bütün dosyalar; `node giris/wordpress/paketle.js` zip üretir.
- [ ] **Step 5:** Mümkünse taşınabilir PHP + WordPress + SQLite Database Integration eklentisiyle gerçek kurulumda giriş denenir; yapılamazsa rapor edilir.
- [ ] **Step 6: Commit** ("giris/wordpress: WordPress eklentisi").

### Görev 15: Uçtan uca test

**Files:**
- Create: `giris/e2e/calistir.js` (örnek siteyi ve AND önizlemesini başlatır, başsız Edge'i CDP ile sürer), `giris/e2e/README.md`

- [ ] **Step 1:** Senaryolar: (a) yol 2 — örnek site `http://localhost:3000` (geliştirici kipi; loopback→loopback, izin sorusu yok), düğme → AND önizlemesinde onay (API ile `karar`) → `/hesabim`'da kimlik ve ad; (b) yol 1 — köprü kapalı, `/api/webgiris/kod` ile kodla giriş → sayfa giriş yapar; (c) ret → panel "reddedildi"; (d) saat kayması (AND tarafına `Saat` enjekte) → "saat" iletisi.
- [ ] **Step 2:** `node giris/e2e/calistir.js` → 4 senaryo `TAMAM`, sayfa hatası yok; ekran görüntüleri scratchpad'e.
- [ ] **Step 3: Commit** ("giris/e2e: uçtan uca testler").

### Görev 16: Belgeler ve CI

**Files:**
- Create: `giris/README.md`, `giris/README.tr.md` (15 dakikada kurulum: WordPress, PHP, Node, Python, Go; SSS; güvenlik notları; `yalnizYerel`; alan seçimi)
- Modify: `.github/workflows/ci.yml` (işler: `go test ./giris/...`; `node --test giris/node giris/js giris/ornek`; `shivammathur/setup-php` + `php giris/php/test.php` + `php giris/wordpress/test.php`; `actions/setup-python` + `python -m unittest`), `README.md`/`README.tr.md` (geliştirici bağlantısı)
- [ ] **Step 1:** README'lerdeki her kod parçası örnek siteyle ya da testlerle aynı API adlarını kullanır (`grep` ile `andGiris(`, `AndGiris::`, `AndGiris(`, `giris.Isleyici(` denetimi).
- [ ] **Step 2:** CI'daki her komut yerelde bir kez elle çalıştırılır (PHP/Python taşınabilir sürümlerle) ve geçer; işlerin GitHub'daki ilk koşusu push'tan sonradır (push kullanıcı onayıyla). README'lere jsDelivr adresi sabit sürümle ve SRI özetiyle yazılır.
- [ ] **Step 3: Commit** ("giris: belgeler ve CI işleri").

### Görev 17: Web sitesi — geliştirici sayfası, kurulum sihirbazı, denetleyici (AND web sitesi deposu)

**Files (AND web sitesi):**
- Modify: `tools/olustur.js` (yeni sayfa çifti `gelistiriciler/and-ile-giris/` EN + `tr/gelistiriciler/and-ile-giris/` TR; bu sayfa için CSP `connect-src https:`), `tools/denetle.js` (EN/TR eşliği), `assets/css/site.css`
- Create: `assets/js/giris-sihirbaz.js`

**Interfaces:**
- Consumes: `giris/README*.md` içeriği, uç noktaların sağlık/keşif biçimi.
- Produces: platform seçimi (WordPress, PHP, Node.js, Python, Go) + site adresi → kopyalanacak kod ve adımlar; **Kurulumu denetle**: `GET <köken>/.well-known/and-giris.json` ve sağlık ucu; sonuçlar: ulaşılamıyor / https yok / köken uyuşmuyor / saat kayması (> 60 sn) / sodium kapalı / keşif yok (yalnızca başka cihaz etkilenir) — her biri çözümüyle.
- [ ] **Step 1:** `node tools/olustur.js && node tools/denetle.js` → hatasız.
- [ ] **Step 2:** Başsız Edge ile sayfa: sihirbaz kod üretir; denetleyici örnek siteye (`http://localhost:3000`, yalnızca yerel deneme için izinli) karşı "tamam" der.
- [ ] **Step 3: Commit** (web sitesi deposunda) ("Geliştiriciler: AND ile giriş, kurulum sihirbazı ve denetleyici").

## Bitiş

- [ ] Bütün testler: `go test ./giris/... ./internal/webgiris/ ./internal/masaustu/ ./internal/tui/ ./cmd/and/`, Node/PHP/Python testleri, e2e.
- [ ] `web-giris` dalı, bildirim çalışması commit'lendikten sonra `main`'e birleştirilir; çakışmalar çözülür, testler yeniden.
- [ ] Push ve `and.exe` yeniden derlemesi kullanıcıya sorulur.
