# AND eklentileri: kurma ve yazma

English: [PLUGINS.md](PLUGINS.md)

Bir AND eklentisi kendi terminal arayüzü olan ayrı bir programdır. AND onu Eklentiler menüsünden
başlatır, eklenti AND'la yalnızca bilgisayarın içindeki bir HTTP API'si üzerinden konuşur ve
kapanınca AND kaldığı yerden devam eder. Eklenti eklemek için AND'ı yeniden derlemek ya da çatallamak
gerekmez.

- [Eklenti kurmak](#eklenti-kurmak)
- [İlk eklentini yazmak](#i̇lk-eklentini-yazmak)
- [plugin.json](#pluginjson)
- [Çalışma ortamı](#çalışma-ortamı)
- [İzinler](#i̇zinler)
- [SDK paketleri](#sdk-paketleri)
- [API uç noktaları](#api-uç-noktaları)
- [Görünüm](#görünüm)
- [Dil desteği](#dil-desteği)
- [Test etmek](#test-etmek)
- [Paketleme ve dağıtım](#paketleme-ve-dağıtım)
- [Güvenlik kuralları](#güvenlik-kuralları)
- [Go dışındaki diller](#go-dışındaki-diller)
- [Lisans](#lisans)

## Eklenti kurmak

```sh
and eklenti kur gazetez                             # AND'ın resmi bir eklentisi, adıyla
and eklenti kur ./hava                              # bir klasörden
and eklenti kur hava-1.0.0.zip                      # bir .zip ya da .tar.gz arşivinden
and eklenti kur https://ornek.org/hava-1.0.0.zip --sha256 <yazarın-yayımladığı-özet>
and eklenti liste                                   # kurulu ve kurulabilecek eklentiler
and eklenti dogrula hava-1.0.0.zip                  # kurmadan denetle
and eklenti kaldir hava
```

Komutların İngilizce adları da çalışır: `and plugin install|list|check|remove|new`.

Kurmadan önce AND paketi açar ve denetler, sonra sana eklentiyi, yazarını, programın platformunu,
SHA-256 özetlerini ve istediği izinleri gösterip onay ister (`-e`/`--evet` sormadan kurar):

- `plugin.json` kökte ya da arşivdeki tek bir klasörün içinde olmalı; eklentinin adı harf ya da rakamla
  başlar, yalnızca harf, rakam, `_` ve `-` içerir.
- Bu bilgisayar için bir program bulunmalı: `and-plugin-<ad>[.exe]` ya da çok platformlu paketlerde
  `and-plugin-<ad>_<işletim>_<mimari>[.exe]`. Programın hangi işletim sistemi ve mimari için derlendiği
  dosya başlığından okunur; **kurarken hiçbir şey çalıştırılmaz.**
- Arşivdeki yollar paketin dışına çıkamaz; bağlantılar, aygıt dosyaları ve 512 MB'ı aşan paketler
  reddedilir. https dışındaki adreslerden indirilmez.
- Resmi bir eklentinin (`admin`, `DeltaX`, `gazetez`, `ozel_chat`) ya da AND'ın
  klasöründeki bir eklentinin adını taşıyan paket kurulmaz (ör. sahte bir `gazetez`). `site` adı da
  ayrılmış kalır: AND'ın kişisel site eklentisi kaldırıldı, eski bir AND'dan kalan kopyası yüklenmez.

Eklenti veri dizinindeki `eklentiler/<ad>/` klasörüne kurulur (Windows'ta `%APPDATA%\and\eklentiler`,
Linux'ta `~/.config/and/eklentiler`, macOS'ta `~/Library/Application Support/and/eklentiler`); AND
programının klasörüne yazma izni gerekmez. `eklentiler/kurulumlar.json`, programın ve `plugin.json`'ın
SHA-256'sını tutar. AND, kurulduktan sonra dosyaları değişen bir eklentiyi başlatmaz; kaydı olmayan bir
klasörü eklenti saymaz. AND açıkken kurduğun eklenti bir sonraki açılışta menüde görünür.

İlk açılışta eklentinin istediği izinler sorulur; dışarıdan kurulan eklentilerde onay ekranı, eklentinin
AND'la gelmediğini ve AND geliştiricilerinin onu incelemediğini de söyler. Aynı eklentiyi yeni bir
paketle yeniden kurmak onu günceller: verdiğin izinler korunur, yeni bir izin istenirse yeniden sorulur.
AND'ın otomatik güncellemesi dışarıdan kurulan eklentilere dokunmaz.

`and eklenti kaldir` klasörü, kaydı, açık/kapalı durumunu ve verilen izinleri siler. Eklentinin veri
dizinine kendi yazdığı dosyalar silinmez; AND hangileri olduğunu bilemez.

> Bir eklenti senin bilgisayarında, senin kullanıcı hesabınla çalışan bir programdır. İzinler yalnızca
> AND'ın API'sini sınırlar; dosyalarına erişimini sınırlamaz. Yalnızca güvendiğin kaynaklardan kur.

## İlk eklentini yazmak

Gerekenler: Go (AND'ın `go.mod`'undaki sürüm ya da daha yenisi) ve AND.

```sh
and eklenti yeni hava                # ./hava klasörüne çalışan bir eklenti projesi
cd hava
go mod tidy                          # AND'ın SDK'sını ve bağımlılıklarını indirir
go run . --deneme                    # AND'ı açmadan, sahte verili bir AND'la dene
go test ./...
go build -o and-plugin-hava.exe .    # Linux/macOS'ta: -o and-plugin-hava
and eklenti kur .
```

Seçenekler: `--modul github.com/sen/hava` (Go modül yolu; varsayılan `example.com/<ad>`),
`--yazar`, `--etiket` (menüde görünen ad) ve `--and <klasör>`. Sonuncusu, `go.mod`'a AND'ın yerel bir
kopyasını gösteren bir `replace` satırı yazar: henüz yayımlanmamış bir AND değişikliğine karşı geliştirmek
için.

Oluşan proje:

| Dosya | Ne işe yarar |
|---|---|
| `plugin.json` | Manifest; AND onu programı çalıştırmadan okur |
| `main.go` | `--manifest` (gömülü `plugin.json`'ı yazar), `--deneme`, dil, tema ve Bubble Tea programı |
| `model.go` | Ekran: kimliği, bağlı AND düğümlerini ve son sohbet mesajlarını tam ekran bir `ui.Page`'de gösterir |
| `model_test.go` | Sahte AND'la ekran ve manifest testleri |
| `ceviri.json`, `ceviri.go`, `ceviri_test.go` | Arayüz metinlerinin 5 dile çevirisi ve eksiksizlik testi |
| `README.md`, `README.tr.md` | Derleme, kurma ve dağıtma notları |

Eklenti ayrı bir Go modülüdür ve AND'ı `github.com/lucian95511/and` modül yolundan içe aktarır (depo
`github.com/AND-community/AND`'dadır; eski yol oraya yönlenir).

Eklentiyi değiştirdikten sonra yeniden derle ve `and eklenti kur .` komutunu yine çalıştır: AND, kurulu
kopyanın özetiyle tutmayan bir programı başlatmaz.

## plugin.json

```json
{
  "name": "hava",
  "label": "Hava Durumu",
  "version": "1.0.0",
  "description": "Forum için hava durumu",
  "author": "Ayşe Yılmaz",
  "category": "tools",
  "permissions": ["forum"],
  "min_api": 2
}
```

| Alan | Zorunlu | Açıklama |
|---|---|---|
| `name` | Evet | Eklentinin adı; programın adı `and-plugin-<name>[.exe]` olur. Harf ya da rakamla başlar; harf, rakam, `_`, `-`; en fazla 48 karakter |
| `label` | Hayır | Menüde görünen ad. Boşsa eklenti menüde görünmez |
| `version` | Hayır | Sürüm; menüde ve `and eklenti liste`'de görünür |
| `description` | Hayır | Menüdeki kısa açıklama |
| `author` | Hayır | Yazar |
| `category` | Hayır | Menüdeki bölümü: `communication` (İletişim), `content` (İçerik), `moderation` (Yönetim), `development` (Geliştirme), `tools` (Araçlar), `theme` (Görünüm). Boş ya da tanınmayan değer "Diğer" bölümüne düşer. `theme` eklentileri menüde görünmez, Ayarlar › Tema'da seçilir |
| `permissions` | Hayır | İstenen izinler ([İzinler](#i̇zinler)); yoksa yalnızca herkese açık okumalar |
| `min_api` | Hayır | Gereken en düşük eklenti API sürümü; AND daha eskiyse eklenti kurulmaz ve başlatılmaz |
| `translations` | Hayır | `label` ve `description`'ın başka dillerdeki karşılıkları ([Dil desteği](#dil-desteği)); AND listelerinde ve menüsünde kullanıcının dilindekini gösterir |

Metin alanlarındaki kontrol karakterleri ve terminal kaçış dizileri AND tarafından silinir; tanınmayan
izinler yok sayılır.

## Çalışma ortamı

AND eklentiyi kendi klasöründe (`plugin.json`'ın yanında) başlatır. Terminal arayüzünde (`and --terminal`)
eklenti aynı terminalde açılır ve çıkana kadar ekran onundur. Masaüstü arayüzünde eklenti AND'ın
penceresinin içinde, bir sözde terminalde (Windows'ta ConPTY) çalışır: sol menüde kendi bölümünde
görünür, başka ekrana geçince kapanmaz, AND kapanınca kapanır. Kullanıcı eklentinin izinlerini bir kez
onayladıysa masaüstü arayüzü onu AND açılınca arka planda da başlatır (sol menüde yeşil nokta); yani
eklentin kimse ona bakmadan bir süre çalışabilir: açılışı "kullanıcı ekranda" diye yorumlama (ör.
kullanıcı açmadan mesajları okundu sayma). Hiç izin istemeyen ya da izinleri henüz onaylanmamış bir
eklenti yalnızca kullanıcı açınca başlar. Sözde terminal yoksa (eski Windows, Linux, macOS) ya da
kullanıcı "Ayrı pencerede aç" derse kendi konsol penceresinde açılır. Eklenti arayüz kipini destekliyorsa (`"ui": 1`) masaüstünde terminal yerine AND'ın kendi bileşenleriyle
çizilir, her platformda çalışır ve ayrı pencerede açılmaz (bkz. [Arayüz](#arayüz-masaüstünde-terminal-yerine-andın-bileşenleri)). Ortam
değişkenleri:

| Değişken | Anlamı | SDK |
|---|---|---|
| `AND_API_ADDR` | AND'ın API adresi (`127.0.0.1:<port>`) | `pluginapi.NewClientFromEnv()` |
| `AND_API_TOKEN` | Bu açılışa özel API anahtarı; eklenti kapanınca geçersizleşir, hiçbir dosyaya yazılmaz | `pluginapi.NewClientFromEnv()` |
| `AND_DATA_DIR` | AND'ın veri dizini | `pluginapi.DataDir()` |
| `AND_DIL` | Arayüz dili (`tr`, `en`, `de`, `es`, `fr`, `ru`) | `dil.OrtamdanAyarla()` |
| `AND_GOMULU` | `1`: eklenti AND'ın masaüstü penceresinin içinde çalışıyor. Başlık ve kenar AND'ındır; `ui.Page` çerçevesini çizmez (içerik aynı yerde kalır) | `ui.Gomulu` |
| `AND_ARAYUZ_PROTOKOLU` | Masaüstü eklentiyi arayüz kipinde başlattı (`"ui"` ≥ 1); değeri AND'ın konuştuğu en yüksek protokol sürümü (bkz. [Arayüz](#arayüz-masaüstünde-terminal-yerine-andın-bileşenleri)) | `arayuz.Etkin()` |

Veri dizinine yazacağın dosyaların adına eklentinin adını önek yap (`hava_ayarlar.json`); kimlik ya da
anahtar saklama.

## Arayüz (masaüstünde terminal yerine AND'ın bileşenleri)

Masaüstü arayüzünde eklentin terminal ekranı olarak değil, AND'ın kendi bileşenleriyle (listeler,
formlar, düğmeler, sekmeler, diyaloglar) görünebilir. Eklenti ekranını bir bileşen ağacı olarak anlatır,
AND onu kendi tasarımıyla ve kullanıcının temasıyla çizer; tıklamalar ve form gönderimleri eklentiye
olay olarak döner. Eklenti renk, yazı tipi ya da HTML seçemez; yalnızca anlamsal varyant seçer
(birincil, tehlikeli, soluk…). Böylece her eklenti AND'ın geri kalanıyla aynı görünür.

1. `plugin.json`'a `"ui": 1` yaz (ve `manifest` değişkenine `UI: 1`).
2. Modeline `View`'in yanında `Arayuz() arayuz.Ekran` ekle; aynı model, aynı `Update` ve aynı komutlar iki
   kipte de çalışır.
3. `main`'de kipi seç:

```go
if arayuz.Etkin() {
	err = arayuz.Calistir(m) // masaüstü: AND'ın bileşenleri
} else {
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run() // terminal
}
```

Küçük bir örnek:

```go
func (m model) Arayuz() arayuz.Ekran {
	return arayuz.Ekran{
		Baslik: "Sayaç",
		Govde: new(arayuz.Yigin(
			arayuz.Metin(strconv.Itoa(m.n)),
			arayuz.Dugme("arti", dil.T("Arttır"), arayuz.Birincil, arayuz.IleKisayol("ctrl+enter")),
		)),
	}
}

// Update'te:
case arayuz.Olay:
	if msg.Olay == arayuz.OlayTikla && msg.ID == "arti" {
		m.n++
	}
```

AND eklentiyi bu kipte konsolsuz, standart girdi/çıktısı borularla AND'a bağlı başlatır; protokol UTF-8
JSON Lines'tır ve `arayuz.Calistir` onu senin yerine konuşur. Standart çıktı protokole ayrılmıştır:
`Calistir` `os.Stdout`'u standart hataya yönlendirir; standart hata AND'ın günlüğüne gider. Terminal
arayüzü (`and --terminal`) ve `ui` alanını tanımayan eski AND sürümleri eklentiyi her zaman terminal
kipinde açar.

**Olaylar** (`arayuz.Olay`, modele `tea.Msg` olarak gelir): `tikla` (düğme, kırıntı, bağlantı; liste ya da
tablo satırındaki düğmede `Deger` satırın kimliğidir), `sec` ve `ac` (listede seçim; çift tıklama ya da
Enter), `gonder` (form; `Degerler` bütün alanları taşır, onay kutusu `"1"`/`"0"`), `degisti` (`Canli`
girdi 250 ms, `Canli` metin alanı 600 ms susunca; `Aninda` seçim), `sekme`, `diyalogKapat` (Esc ya da ×), `geri` (diyalog yokken Esc
ya da Alt+←). Formun içindeki bir düğmenin `tikla`sı, `geri` ve diyaloğun `diyalogKapat`ı, ekrandaki (ya da diyalogdaki)
formun o anki değerlerini `Degerler`de taşır (ör. "Taslak olarak sakla" ya da kaydedilmemiş değişiklik uyarısı için); bu
alanlar kullanıcının yazdığı olarak kalır. Ayrıca `arayuz.Merhaba{Surum, Dil}` ilk mesajdır; `arayuz.DilDegisti{Dil}` kullanıcı AND'ın
dilini eklenti açıkken değiştirince gelir (bkz. [Dil desteği](#dil-desteği)); `arayuz.Gorunurluk{Gorunur}` kullanıcı
ekranına geçince/ayrılınca gelir (başlangıçta görünmez sayılır). `arayuz.Bildir(metin, durum)` AND'ın
köşe bildirimini gösterir.

**Bileşenler** (`arayuz` paketindeki kurucular): yerleşim `Yigin`, `SatirOge`, `Bolunmus` (solda dar,
sağda geniş bölme), `Bolum`, `Kart`, `SekmeCubugu`, `Ayrac`; içerik `Metin`, `Zengin`, `Baslik`,
`RozetOge`, `AnahtarDeger`, `Bos`, `Kod`, `Fark`, `Ilerleme`, `Baglanti`; etkileşim `Dugme`, `Liste`,
`Tablo`, `Form`, `Girdi`, `MetinAlani`, `Secim`, `OnayKutusu`, `MesajAkisi`. Ekranın kökü `Ekran`'dır:
`Baslik`, `Yol` (kırıntılar), `Araclar` (araç çubuğundaki düğme ve seçimler), `Govde`, `Diyalog`,
`Durum` (alt satır), `Mesgul`. İkonlar `arayuz.Ikonlar`'daki adlardır.

AND, kullanıcının bir alana yazdığını eklenti o alanın değerini değiştirmedikçe korur; ekranı istediğin
sıklıkta gönderebilirsin (aynı ekran yeniden yazılmaz, AND pencereye en çok 50 ms'de bir iletir).

**Sınırlar:** satır ≤ 4 MiB, ağaç derinliği ≤ 24, öğe ≤ 5000, liste/tablo ≤ 2000 satır, düz metin
≤ 64 KiB, `Kod`/`MetinAlani`/`Fark` içerikleri toplam ≤ 3 MiB, kimlik ≤ 512 karakter. Sınırı aşan ekran
gösterilmez (eklentinin ekranında hata çıkar); büyük listeleri sayfala, büyük farkları kısalt. Metinler
AND'da temizlenir (kaçış dizileri, yön değiştiren karakterler).

**Protokol sürüm 5** (`arayuz.Surum`; AND bunu `Merhaba.Surum`'da bildirir). Manifest'teki `ui`,
eklentinin gereksindiği en düşük sürümdür: sürüm 2'yi isteğe bağlı kullanan eklenti yine `1` yazar ve
`Merhaba.Surum`'a bakar. AND tanımadığı mesaj türünü yok sayar (oturum sürer).

- `Gonderi(id, yazar, govde, …)`: forum konusu ya da yanıtı gibi bir yazı. `IleBaslik`, `IleYazarAlt`
  (ör. kısa anahtar), `IleZaman` (RFC 3339), `IleRozetler` (ör. rol), `Muhurlu` (imza doğrulandı),
  `YanitGonderisi` (iplikteki yanıt; ardışık yanıtlar tek bir izlek çizgisiyle bağlanır),
  `KendiGonderisi`, `IleAraclar` (düğmeler). Gövde yalnızca `Metin`/`Zengin` ve `Kod` olabilir; düz
  metindeki bağlantılar tıklanabilir, kod blokları kopyalanabilir (`Kod`'un `IleBaslik`'i dil etiketidir).
  Sürüm 1 AND bunu gösteremez: orada `Kart` + `Zengin` kullan.
- `arayuz.Menu([]MenuOgesi{{ID, Etiket, Ikon, Sayi}})` komutu: AND öğeleri kenar çubuğunda eklentinin
  altında ve Ctrl+K'de gösterir (en çok 50; boş liste menüyü kaldırır). Menüyü `Merhaba` geldikten sonra
  gönder; sürüm 1 AND'a hiç yazılmaz.
- `arayuz.Git{Hedef}` mesajı: kullanıcı bir menü öğesine tıkladı ya da AND bir bağlantıyı eklentiye
  yönlendirdi. `Hedef` menü öğesinin `ID`'sidir; tanımadığın hedefi yok say.
- Sürüm 3 — Web UI: manifest'teki `web_ui` (ör. `"index.html"`), eklenti dosyasının yanındaki
  `assets/ui/` klasöründen izole bir sayfa açar; masaüstünde gövdenin yerine çizilir (araç çubuğu eklentinin
  ekranından gelir). Sayfa `_and/sdk.js`'i yükler ve `AND.send`/`AND.onMessage` ile konuşur; eklenti
  sayfanın mesajını `arayuz.WebMesaj` olarak alır, sayfaya `arayuz.WebGonder(veri)` komutuyla yazar
  (mesaj ≤ 1 MiB).
- Sürüm 4: `Ekran.WebGizle` iken o ekranın gövdesi Web UI yerine bileşenlerle çizilir (Web UI yalnızca
  seçtiğin ekranlarda görünür; ekranın `Diyalog`'u Web UI'nin üstünde de açılır). `assets/ui` oturum
  başlarken yoksa (ör. eklenti gömülü sayfasını açılışta kendisi çıkarıyor) AND onu eklentinin sonraki
  ekranında yeniden arar. Korumalı sayfanın pano izni yoktur: `AND.copy(metin)` ile panoya AND yazar
  (yalnızca bir kullanıcı tıklamasının hemen ardından, en çok 64 KiB; bildirimi AND gösterir).
- Sürüm 5: kullanıcı AND'ın dilini değiştirince çalışan eklentiye `{"tur":"dil","dil":"en"}` gider
  (`arayuz.DilDegisti`). Yeni dile geçen eklenti, yeni ekranından sonra aynı satırı geri yazar;
  `arayuz.Calistir` bunu senin yerine yapar. Birkaç saniye içinde onaylamayan eklentiyi AND kullanıcıya
  "yeniden başlatılınca geçecek" diye söyler.

**Test:** `arayuz/arayuztest` modeli AND olmadan sürer (`s.Git(hedef)`, `s.DilDegistir("en")`, `s.Menu()`, `s.Web(veri)`, `s.WebMesajlari()`):

```go
s := arayuztest.Yeni(yeniModel())
s.Yurut(s.Tikla("arti"), 3)
if s.Ekran().Govde.Cocuklar[0].Metin != "1" { t.Fatal("sayaç artmadı") }
arayuztest.Denetle(t, s.Ekran()) // AND'ın kabul edeceği bir ekran mı?
```

## İzinler

Eklentiye verilen anahtar yalnızca `plugin.json`'da istenen **ve** kullanıcının onayladığı izinleri taşır.
Kimlik, roller, eşler, forum konuları, genel sohbet ve tema her eklenti tarafından izinsiz
okunabilir. Verilmemiş bir izni gerektiren istek `403` döner (`pluginapi.IsForbidden(err)`).

| İzin | Açtıkları |
|---|---|
| `dm` | Özel mesaj göndermek, almak, geçmişi ve okundu bilgisi (`/api/v1/dm/*`) |
| `file` | Dosya göndermek, gelen dosya isteklerini görmek ve yanıtlamak (`/api/v1/file/*`) |
| `chat` | Genel sohbete yazmak (`POST /api/v1/chat/send`) |
| `forum` | Konu açmak, yanıt yazmak ve kendi konusunu silmek (`POST /api/v1/forum/post`, `/forum/reply`, `/forum/delete-own`) |
| `moderation` | Kurucu ya da moderatörün yetkisiyle konu silmek, ban kaldırmak, moderatör atamak (`/api/v1/forum/delete`, `/api/v1/mod/*`) |
| `theme` | AND'ın temasını değiştirmek (`POST /api/v1/theme`) |
| `sign` | Eklentinin kendi verisini kullanıcının AND kimliğiyle imzalatmak (`POST /api/v1/sign`); bkz. İmza |
| `notify` | AND'ın bildirim merkezine bildirim göndermek ve kendi bildirimlerini yönetmek (`POST /api/v1/notify`, `/notifications/*`) |
| `p2p` | Öbür eşlerdeki aynı eklentiyle imzalı ileti ve oda yayını (`/api/v1/p2p/*`), kullanıcının kendi öbür cihazlarındaki aynı eklentiye ileti (`/api/v1/devices*`); bkz. Kendi cihazlar |

Yalnızca gerçekten kullandığın izinleri iste; kullanıcı her birini onay ekranında görür. Bir
güncellemede yeni bir izin istersen AND kullanıcıya yeniden sorar.

`pluginapi.APIVersion` eklenti API'sinin sürümüdür (şu an 6; 6 kendi cihazları (`/api/v1/devices*`), 5 `p2p`, `network` ve `background` izinlerini ve yalıtılmış anahtar-değer deposunu, 4 `notify` iznini ve bildirim uç noktalarını, 3 `sign` iznini ve `POST /api/v1/sign`'ı ekledi). API yalnızca geriye dönük uyumlu biçimde
büyür; yeni bir uç noktaya dayanıyorsan `min_api` yaz. Bağlı AND'ın sürümü `client.APIVersion()` ile
okunur; eski bir AND'da olmayan bir uç nokta `404` döner (`pluginapi.IsNotFound(err)`).

## SDK paketleri

AND deposunun dışından içe aktarılabilen paketler:

| Paket | Ne için |
|---|---|
| `github.com/lucian95511/and/pluginapi` | İstemci (`Client`), JSON tipleri, `Manifest`, izin sabitleri (`IzinForum`…), `APIVersion` |
| `github.com/lucian95511/and/pluginapi/pluginapitest` | Testlerde ve `--deneme`'de kullanılan sahte AND |
| `github.com/lucian95511/and/ui` | AND'ın görsel dili: tema, tam ekran sayfa, başlık, liste satırı, tuş ipuçları |
| `github.com/lucian95511/and/pluginui` | `Safe`: ağdan gelen metni ekrana basmadan önce temizler |
| `github.com/lucian95511/and/dil`, `dil/diltest` | Arayüzü AND'ın dilinde açmak ve çevirilerin eksiksizliğini test etmek |
| `github.com/lucian95511/and/protokol` | Ağ sabitleri; ör. forum kategorileri `protokol.Kategoriler` |

`internal/` altındaki paketler AND'ın iç ayrıntısıdır ve dışarıdan içe aktarılamaz.

## API uç noktaları

Tüm istekler `X-And-Token: <AND_API_TOKEN>` başlığını taşır; hatalar `{"error": "açıklama"}` döner
(geçersiz istek 400, izin yok 403, bulunamadı 404, hız sınırı 429). Go'da her uç noktanın bir `Client`
yöntemi vardır.

| Yöntem ve yol | İzin | `Client` |
|---|---|---|
| `GET /api/v1/version` | — | `APIVersion` |
| `GET /api/v1/identity`, `/role`, `/peers` | — | `Identity`, `Role`, `Peers` (`AND: true` olan eşler AND düğümüdür) |
| `GET /api/v1/forum/post?id=` | — | `GetPost` |
| `GET /api/v1/forum/all-posts` | — (yalnızca kurucu ya da moderatör) | `AllPosts` |
| `GET /api/v1/forum/posts` | — (herkese açık; özetlerde `created_at`, `last_activity`, `reply_count`, `author_role`) | `ForumPosts` |
| `GET /api/v1/forum/changes?since=` | — (uzun yoklama, en çok ~25 sn; `{surum, konular, hepsi}`) | `ForumChanges` |
| `POST /api/v1/forum/delete-own` | `forum` (yalnızca kendi konusu; başkasınınki 403) | `DeleteOwnPost` |
| `GET /api/v1/profile?key=` | — (terminaldeki yazar profilinin gösterdikleri) | `Profile` |
| `POST /api/v1/forum/post`, `/forum/reply` | `forum` | `CreatePost(kategori, başlık, gövde)`, `CreateReply` |
| `POST /api/v1/forum/delete` | `moderation` | `DeletePost` |
| `GET /api/v1/chat/all`, `/chat/poll` | — | `AllChat`, `PollChat` |
| `POST /api/v1/chat/send` | `chat` | `SendChat` |
| `POST /api/v1/dm/send` | `dm` | `SendDM`, `SendDMQueued` (alıcı çevrimdışıysa giden kutusuna) |
| `GET /api/v1/dm/history?from=`, `/dm/poll` | `dm` | `DMHistory`, `DMHistoryFrom`, `PollDM` |
| `GET` `POST /api/v1/dm/read` | `dm` | `DMReadMarks`, `MarkDMRead` |
| `POST /api/v1/file/send`, `/file/consent`; `GET /file/poll`, `/file/consent-poll` | `file` | `SendFile`, `RespondConsent`, `PollFile`, `PollConsent` |
| `GET /api/v1/mod/bans`, `/mod/history`, `/mod/grants`; `POST /mod/ban`, `/mod/unban`, `/mod/grant`, `/mod/revoke` | `moderation` | `AllBans`, `ModHistory`, `GrantedMods`, `Ban`, `Unban`, `GrantModerator`, `RevokeModerator` |
| `GET /api/v1/theme` | — | `GetTheme` |
| `POST /api/v1/theme` | `theme` | `SetTheme` |
| `POST /api/v1/sign` | `sign` | `Sign(veri)` → `ImzaYaniti{Imza, PeerID, AcikAnahtar}` |
| `POST /api/v1/notify`; `GET /notifications`; `POST /notifications/read`, `/notifications/dismiss` | `notify` | `Notify`, `Notifications`, `MarkNotificationRead`, `DismissNotification` |
| `GET /api/v1/devices`, `/devices/poll?since=`; `POST /devices/send` | `p2p` | `OwnDevices`, `OwnDevicePoll`, `OwnDeviceSend` |
| `POST /api/v1/devices/file?device=&channel=&name=` (gövde dosyanın kendisi) | `file` | `OwnDeviceSendFile(cihaz, kanal, yerelYol)` |

`poll` uçları 5 saniyeye kadar bekleyen uzun yoklamalardır ve yalnızca istek açıkken geleni verir;
kaçırmamak için `dm/history?from=<son kimlik>` kullan. İçerik yayımlayan uçlar yerel olarak hız
sınırlıdır (`pluginapi/ratelimit.go`); insan temposunda hiç görülmez.

Dosya uçları farklıdır: `file/poll` ve `file/consent-poll` iki yoklaman arasında (en çok 45 sn) geleni de
saklar ve her yanıtta bir tane verir; almaya devam etmek için hemen yeniden sor. Yanıtlanmış ya da 30
saniyelik süresi dolmuş onay istekleri verilmez. `transfer_id` yalnızca o isteği yanıtlamak içindir ve her
istekte değişir; aynı dosyayı tanımak için kullanma. `SendFile` hatasız dönerse alıcı dosyayı diske yazmıştır.

### Kendi cihazlar

Bir AND kimliği ağda tek eştir: kullanıcının bilgisayarı ve telefonu aynı Peer ID'yi taşır ve libp2p
kendine bağlanmaz; bu yüzden `p2p/send` kullanıcının öbür cihazına ulaşamaz. `/api/v1/devices*` uçları
(API sürüm 6) ulaşır. AND'ın kendi cihaz kanalı (`and-cihaz-v1`) yerel ağda çalışır: iki cihaz, her
bağlantıda yeniden kurulan X25519 + AES-256-GCM kanalı üzerinden aynı kimlik anahtarını kanıtlamadan
hiçbir şey gönderilmez; bir cihaz listeye ancak kanıtladıktan sonra girer. Ad alanı `p2p`'ninkiyle
aynıdır: bir eklenti yalnızca öbür cihazdaki aynı eklentiyle konuşur.

- `OwnDevices()` bu cihazı ve kullanıcının öbür cihazlarını döner (kalıcı `ID`, `Name`, `Platform`,
  `Online`).
- `OwnDeviceSend(cihaz, kanal, yük)` en çok 48 KiB gönderir; boş `cihaz` çevrimiçi tüm cihazlar demektir.
  Öbür AND iletiyi kutusuna aldığında döner; çevrimiçi cihaz yoksa `pluginapi.IsNoOwnDevice(err)` doğrudur.
- `OwnDeviceSendFile(cihaz, kanal, yerelYol)` en çok 1 GiB'lık bir dosya gönderir. Dosyayı eklentinin
  kendi süreci okur ve isteğin gövdesi olarak gönderir; AND bir eklenti adına hiçbir yolu okumaz.
- `OwnDevicePoll(since)` imleçten sonra geleni döner. Dosyada `File` bu cihazdaki yoludur: taşı ya da
  sil. Kimsenin almadığı dosyaları AND kutudan düşünce (eklenti başına 500 kayıt, toplam 32 MiB ileti) ve bir sonraki açılışta siler.

Kendi cihaz iletileri (dakikada 120) ve dosyaları (dakikada 60) `p2p/*` ve `file/send`'den ayrı hız
sınırına sahiptir; 429 alırsan bir sonraki turda yeniden dene.

Geleni her girdi gibi denetle; yalnızca aynı kullanıcının cihazları gönderebilse de.

### İmza

`POST /api/v1/sign` (`sign` izni) veriyi kullanıcının AND kimliğinin Ed25519 anahtarıyla imzalar. AND
veriyi olduğu gibi değil, `pluginapi.EklentiImzaVerisi(eklentiAdı, veri)` biçiminde — sabit bir alan
ayırıcı (`AND-EKLENTI-IMZA/1`), eklentinin adı ve NUL'dan sonra veri — imzalar. Böylece bir eklenti
imzası AND'ın kendi imzaladığı hiçbir mesajın (forum, sohbet, moderasyon) yerine geçemez ve bir
eklentinin imzası başka bir eklentininki sayılamaz; eklentinin adı API anahtarından gelir. Doğrulayan
aynı baytları kurar ve açık anahtarı imzalayanın Peer ID'sinden çıkarabilir (kimlik anahtarı Peer
ID'nin içindedir). Harici dinleyicideki tam yetkili bir araç adı kendisi verir (`SignFor`).

`pluginapi.NewHariciClient(veriDizini)`, AND'ın başlatmadığı güvenilir yerel araçların (ör. bir
komut satırı aracı) harici dinleyiciye bağlanan, tam yetkili istemcisidir; harici bağlantı Ayarlar'dan
kapalıysa ya da AND çalışmıyorsa istekler bağlantı hatası verir.

## Görünüm

Renkleri ve kutuları kendin yazma; `ui` paketini kullan. Paket AND'ın etkin temasıyla boyanır ve bütün
yerleşik eklentiler onu kullanır.

```go
if tema, err := istemci.GetTheme(); err == nil {
    ui.Apply(ui.Theme(tema))
}

func (m model) View() string {
    w := ui.ContentWidth(m.width)
    govde := ui.Header(w, []string{"Hava", "İstanbul"}, ui.S.Muted.Render("güncel")) + "\n\n"
    for i, s := range m.satirlar {
        govde += ui.Row(w, i == m.secili, ui.T(s.ad), ui.M("  "+s.aciklama)) + "\n"
    }
    alt := ui.Divider(w) + "\n" + ui.KeyHints(w, ui.H("↑↓", "seç"), ui.H("q", "çıkış"))
    return ui.Page(m.width, m.height, govde, alt)
}
```

| Bileşen | Ne için |
|---|---|
| `ui.Page`, `ui.ContentWidth`, `ui.ContentHeight` | Terminali kaplayan çerçeve; gövde üstte, alt bilgi en altta |
| `ui.Header`, `ui.Section`, `ui.Divider` | Konum izli başlık, bölüm başlığı, ayraç |
| `ui.Row`, `ui.T`, `ui.M`, `ui.C` | Seçilebilir liste satırı; taşan metin `…` ile kırpılır |
| `ui.KeyHints`, `ui.H` | Alttaki tuş ipuçları; sığmayan ipucu alt satıra geçer |
| `ui.Notice` | Tek satır bildirim (`KindSuccess`, `KindError`, `KindWarning`, `KindPending`) |
| `ui.Tabs`, `ui.KV`, `ui.Bar`, `ui.Spread`, `ui.Block`, `ui.VLine` | Sekmeler, hizalı etiket–değer, doluluk çubuğu, yan yana paneller |
| `ui.Measure`, `ui.Wrap`, `ui.Truncate` | Okuma genişliği (en çok 100 sütun), sarma, kırpma |
| `ui.S.*`, `ui.P.*` | Hazır stiller ve palet renkleri |

## Dil desteği

`main`'de `dil.OrtamdanAyarla()` çağır, metinleri `dil.T("…")` ve `dil.F("%d konu", n)` ile yaz ve
çevirilerini `ceviri.json`'a koy. Kaynak dil Türkçedir; her metnin `en`, `de`, `es`, `fr`, `ru`
karşılığı olmalı. Çoğul biçimler `|` ile ayrılır (Rusçada üç biçim); bu yüzden metnin kendisinde `|`
kullanma. `diltest.Kapsam` eksik, fazla ya da biçim fiilleri tutmayan çevirileri yakalar;
`DIL_ISKELET=eksik.json go test` eksikleri bir dosyaya döker.

**Dil eklenti açıkken değişirse.** Eklentiler AND'la birlikte arka planda çalışır; kullanıcı dili
değiştirince eklentin de yeniden başlamadan geçmelidir:

- `arayuz.Calistir` kullanan eklentide `dil.T` kendiliğinden yeni dile geçer ve ekran yeniden çizilir;
  metinleri çizerken çeviriyorsan yapacak bir şey yoktur. Modelde çevrilmiş olarak sakladığın metinler
  (bildirimler gibi) ve `arayuz.Menu` ile gönderdiğin menü eski dilde kalır: `arayuz.DilDegisti` gelince
  bildirimi temizle, menüyü yeniden gönder.

  ```go
  case arayuz.DilDegisti:
      m.bildirim = ""
      return m, m.menuCmd()
  ```

- Taşınabilir (`wasmsdk`) eklenti `DilDegisti(o *wasmsdk.Oturum, kod string)` yöntemini ekler ve ekranını
  orada yeniden gönderir. Uygulamazsa AND, eklentinin yeniden başlatılması gerektiğini söyler.
- Web UI sayfası dili `AND.lang()` ile okur, `AND.onLang(fn)` ile izler: `fn(kod)` dil bilinince ve her
  değişince çağrılır. AND 1.3.10 ve öncesinde `onLang` yoktur; orada `AND.onTheme`'in verdiği `dil` alanı
  aynı işi görür.
- Terminalde çalışan eklenti dili yalnızca açılışta (`AND_DIL`) alır.

**Ad ve açıklama.** `plugin.json`'daki `translations`, eklentinin AND'ın listelerinde görünen adını ve
açıklamasını çevirir. Verilmeyen dil ya da alan için `label` ve `description` gösterilir:

```json
"label": "Hava Durumu",
"description": "Forum için hava durumu",
"translations": {
  "en": { "label": "Weather", "description": "Weather for the forum" },
  "de": { "label": "Wetter" }
}
```

`and eklenti yeni` ile kurulan iskeletler (Go, WebAssembly, Rust, TypeScript, C ve Web UI) dil değişimini
hazır işler.

## Test etmek

`pluginapitest` AND'ın gerçek API sunucusunu bellekteki verilerle çalıştırır. Uç noktalar, girdi
doğrulaması, hız sınırları ve izin denetimi gerçek AND'daki gibidir.

```go
func TestKonuAcar(t *testing.T) {
    and := pluginapitest.Yeni().Ornek()                 // örnek eşler, konular, mesajlar
    istemci := and.Test(t, manifestOku().Permissions...) // yalnızca manifest'teki izinler
    if err := konuAc(istemci, "Genel", "Merhaba"); err != nil {
        t.Fatal(err)
    }
    if len(and.Konular()) != 3 {
        t.Fatal("konu açılmadı")
    }
}
```

- `and.Test(t, izinler...)` ortam değişkenlerini de ayarlar; `pluginapi.NewClientFromEnv()` kullanan
  kod da sahte AND'a bağlanır.
- Hazırlık: `KimlikAyarla`, `EsEkle`, `KonuEkle`, `YanitEkle`, `SohbetEkle`, `DMGelsin`,
  `DosyaGelsin`.
- Sonuç: `Konular`, `SohbetGecmisi`, `GidenDMler`, `SiteSayfalari`, `GidenDosyalar`, `OnayYaniti`,
  `TemaIstekleri`.
- Bilinmeyen bir forum kategorisi gerçek ağdaki gibi reddedilir.
- `Baslat(dizin, izinler...)` testler dışında da çalışır; iskeletin `--deneme` bayrağı onu kullanır.

## Paketleme ve dağıtım

Tek bir `.zip` ya da `.tar.gz` yayımla: `plugin.json` ve program kökte ya da tek bir klasörün içinde.
Programlar AND'ın kendi sürüm dosyaları gibi adlandırılırsa tek arşiv her platforma yeter; kurulum
kullanıcının bilgisayarına uyanı seçer, ötekileri kurmaz.

```
hava-1.0.0/
  plugin.json
  README.md
  LICENSE
  and-plugin-hava_windows_amd64.exe
  and-plugin-hava_linux_amd64
  and-plugin-hava_darwin_arm64
```

```sh
GOOS=windows GOARCH=amd64 go build -o dist/and-plugin-hava_windows_amd64.exe .
GOOS=linux   GOARCH=amd64 go build -o dist/and-plugin-hava_linux_amd64 .
GOOS=darwin  GOARCH=arm64 go build -o dist/and-plugin-hava_darwin_arm64 .
```

Arşivin SHA-256'sını da yayımla (`sha256sum hava-1.0.0.zip`); kullanıcılar
`and eklenti kur <adres> --sha256 <özet>` ile indirdiklerinin seninkiyle aynı olduğunu doğrular. GitHub
sürüm dosyalarının adresleri doğrudan kullanılabilir.

## Güvenlik kuralları

- Ağdan gelen her metni (adlar, başlıklar, mesajlar, dosya adları) ekrana basmadan önce
  `pluginui.Safe`'ten geçir: terminal kaçış dizileri panoya yazabilir, ekranı bozabilir.
- Bir mesajın kimden geldiğine `DMMsg.VerifiedPeerID` ya da `DMRecord.PeerID` ile karar ver; mesajın
  içinde ya da `From`'da yazan ad doğrulanmamıştır.
- Durum dosyalarını önce geçici bir dosyaya yazıp yeniden adlandırarak kaydet; yarıda kalan bir yazma
  eski dosyayı bozmasın.
- `AND_API_TOKEN`'ı günlüğe, dosyaya ya da başka bir sürece verme.

## Go dışındaki diller

Protokol HTTP ve JSON'dur; eklenti herhangi bir dilde yazılabilir. İki koşul var: kurulumda kabul edilen
program **yerel bir çalıştırılabilir dosyadır** (Windows'ta PE, Linux'ta ELF, macOS'ta Mach-O; betik
dosyaları değil) ve istekler `AND_API_ADDR`'a `X-And-Token` başlığıyla gider. JSON alanları
`pluginapi/api.go`'daki tiplerle aynıdır; [and-vscode](and-vscode/README.md) aynı API'yi TypeScript'ten
kullanır. Arayüz kipindeki eklenti `{"tur":"dil","dil":"en"}` satırını alınca ekranını yeni dilde yazar ve
aynı satırı onay olarak geri gönderir.

## Lisans

AND ve eklentilerin içe aktardığı SDK paketleri GNU AGPL-3.0 lisanslıdır. Bu paketleri programına
bağlayan bir eklenti genel kabule göre AND'a dayanan bir çalışmadır: dağıtırken kaynak koduyla birlikte
AGPL-3.0 (ya da onunla uyumlu bir lisans) altında yayımla. AND'ın paketlerini içe aktarmayan, API'yi
yalnızca HTTP üzerinden kullanan bir program ayrı bir çalışma olarak değerlendirilebilir; emin
değilsen bir hukukçuya danış.

## AND deposundaki eklentiler

Bu depodaki eklentiler (`Eklentiler/`) AND'ın resmi eklentileridir: her sürümle tek tek yayımlanır,
kullanıcı istediğini `and eklenti kur <ad>` ya da Ayarlar › Eklentiler ile kurar ve kurulanlar AND'ın
sürümleriyle güncellenir.
Kaynaktan derlerken her biri kendi klasörüne, `plugin.json`'ın yanına derlenir (bkz.
[README.tr.md](README.tr.md#kaynaktan-derleme)). [Eklentiler/ornek](Eklentiler/ornek/) AND'ın iç
paketlerini de kullanan daha ayrıntılı bir örnektir; yeni bir eklentiye `and eklenti yeni` ile başla.
