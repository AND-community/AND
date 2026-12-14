# Kendi cihazlar arası eşitleme (and-cihaz-v1) — tasarım

Tarih: 2026-12-15. Bağlam: DeltaX Faz E (telefonda DeltaX). E1 DeltaX'i telefonda AND'ın süreci
içinde çalıştırdı, E2 zengin sayfayı telefona uydurdu. Kullanıcının yönergesi: "kararları kendin ver,
güvenlik, kolay kullanım ve profesyonelliği ön planda tut". Bu belge E3'tür: aynı hesabın
cihazlarının (bilgisayar ↔ telefon, bilgisayar ↔ bilgisayar) eklenti verisini birbirine aktarması.

## Neden

"Cihaz ekle" ile bağlanan telefon yalnızca kimliği (şifreli kimlik dosyası, ad) alır. Eklenti verisi
gelmez: telefonda DeltaX boş açılır. Gruplar (grup sırrıyla), projeler, sorunlar ve istekler
bilgisayarda kalır. Kullanıcı yalnız çalıştığı bir grupta (en yaygın durum) telefonda projesini hiç
göremez: grubun başka üyesi olmadığı için DeltaX'in üyeler arası eşitlemesi de yardım etmez.

Neden kendiliğinden olmuyor:

- AND'da Peer ID kimlik anahtarından türer: bilgisayar ve telefon ağda **aynı eştir**. libp2p kendine
  bağlanmayı reddeder (`ErrDialToSelf`); `dm/1.1.0` alıcının her cihazına gider ama gönderenin kendi
  öbür cihazlarına gitmez. Eklentinin libp2p üzerinden kendi öbür cihazına ulaşmasının yolu yok.
- Forumun eş cihaz senkronu (`internal/forum/escihaz.go`) yerel ağda kimliği doğrular ama el
  sıkışmadan sonra **şifresiz** JSON taşır. Herkese açık forum verisi için yeterli; DeltaX grup
  sırları için değil.

## Hedefler

1. **AND çekirdeğinde güvenli kendi-cihaz kanalı.** Aynı yerel ağdaki, aynı kimliğin açık olduğu
   cihazlar birbirini bulur, kimliği karşılıklı kanıtlar ve uçtan uca şifreli konuşur.
2. **Eklentilere açık, yalıtılmış API (eklenti API sürüm 6).** Bir eklenti kendi cihazlarını
   listeler, onlara ileti ve dosya gönderir, gelenleri alır. Her eklenti yalnızca kendi alanını görür.
3. **DeltaX eşitlemesi.** Telefon aynı ağda açıldığında bilgisayardaki gruplar (sırlarıyla),
   projeler, dallar, sorunlar ve istekler gelir; değişiklikler iki yönde yakınsar.
4. **Kolay kullanım.** Kod, onay, ayar yok: aynı hesap + aynı ağ yeterli. DeltaX'te "Cihazlarım"
   durumu ve "Şimdi eşitle" düğmesi.

Hedef dışı (bu fazda): farklı ağlar arası (internet üzerinden) eşitleme; AND'ın kendi verisinin
(DM geçmişi, ayarlar) eşitlenmesi; ayrışmış dalların kendiliğinden birleştirilmesi (kullanıcı
DeltaX'in var olan birleştirme akışıyla birleştirir); silinen grup/projelerin öbür cihazdan da
silinmesi (E3'te yayılmaz; ilerisi için not).

Karşı-hedefler (çalışsa da başarısızlık sayılır): grup sırrının kimliği kanıtlanmamış bir uca ya da
şifresiz bir kanala çıkması; bir eklentinin başka bir eklentinin alanına ileti sokabilmesi; ağdaki
herhangi birinin sahte ilanla cihaz listesine girebilmesi; eski AND/DeltaX sürümlerinin bozulması.

## Yaklaşımlar

- **A. AND çekirdeğinde kimlik bağlı şifreli yerel kanal + eklenti API'si (seçilen).** Kanal
  `internal/esle`'nin zaten denetlenmiş X25519 + HKDF + AES-256-GCM el sıkışmasını ve `and-kimlik-v1`'in
  rol etiketli kimlik imzalarını yeniden kullanır. Eklentiler AND'ın izin modeli ve ad alanı
  yalıtımı içinde kalır; Windows'ta yeni bir güvenlik duvarı sorusu çıkmaz (AND zaten dinliyor).
- B. DeltaX'in kendi yerel soketlerini açması. Eklentinin AND'ın izin modelini aşması, her eklentinin
  aynı kriptoyu yeniden yazması ve masaüstünde ayrı bir güvenlik duvarı sorusu demek. Reddedildi.
- C. Elle aktarım (şifreli dışa/içe aktarım dosyası). Telefonda dosya taşımak zahmetli, sürekli
  eşitleme yok. Reddedildi.
- D. Forumun eş cihaz kanalını şifrelemek ve eklentileri ona bindirmek. Forum protokolünü değiştirir
  (eski sürümlerle uyum riski), iki ayrı işi tek protokolde karıştırır. Reddedildi.

## Tasarım

### 1. Protokol: `and-cihaz-v1` (`internal/kendicihaz`)

**Kalıcı cihaz kimliği.** Her kurulum bir kez rastgele 16 baytlık kimlik üretir ve AND veri
klasöründe `cihaz_kimligi` dosyasına (0600) yazar. Oturumluk keşif kimliğinden (`yerelIlan.cihaz`,
her açılışta değişir) ayrıdır; eklentiler kayıtlarını buna bağlar.

**Keşif.** Yerel keşif ilanına (`internal/network/yerel.go`, UDP 41739) isteğe bağlı yeni bir alan
eklenir: `"kc": <TCP portu>`. Eski sürümler bilinmeyen alanı yok sayar. Aynı Peer ID'li bir ilanda
`kc` varsa servis o adresi **doğrulamak** için bağlanır (aşağıdaki el sıkışma + `tanis`). İlan
şifresiz ve sahtelenebilir olduğu için ilan tek başına hiçbir şey kazandırmaz: cihaz listesine
yalnızca kimliğini kanıtlayan uç girer. Bir adrese doğrulama denemesi en sık 30 saniyede birdir.
Gelen bir bağlantının kanıtlanmış kimliği ve bildirdiği port da cihazı kaydeder (UDP yayını tek
yönde çalışan ağlar için).

**El sıkışma.** TCP, rastgele port, uzunluk önekli çerçeveler (şifreli çerçeve en çok 64 KiB).

1. `esle` kanalı: X25519 geçici anahtarlar, taahhüt, HKDF-SHA256 → yön başına AES-256-GCM anahtarı
   (sayaç nonce) ve kanala özgü 32 baytlık bağlam değeri `bag`. (6 haneli kod kullanılmaz.)
2. İstemci → sunucu: `{anahtar, imza: Ed25519(kimlik, "and-cihaz-v1 istemci " ‖ bag), cihaz}`.
   Sunucu anahtarın kendi kimliği olduğunu ve imzayı denetler; tutmazsa bağlantıyı kapatır.
3. Sunucu → istemci: `{imza: Ed25519(kimlik, "and-cihaz-v1 sunucu " ‖ bag), cihaz}`. İstemci
   denetler; tutmazsa **hiçbir veri göndermeden** kapatır.
4. `cihaz = {id (kalıcı), ad (hesap.CihazAdi), platform (GOOS), port (dinlenen TCP portu)}`.

Bağlantı başına tek iş (istek → onay → kapan); uzun oturum tutulmaz. Yerel ağda el sıkışma birkaç
milisaniyedir; bağlantı başına iş, oturum durumu, yeniden bağlanma ve çifte bağlantı yarışlarını
ortadan kaldırır.

**İstekler** (el sıkışmadan sonra, istemci → sunucu, tek mesaj):

| Tür | İçerik | Sunucu |
|---|---|---|
| `tanis` | — | cihazı kaydeder, `tamam` |
| `ileti` | `alan, kanal, boyut`, ardından yükü taşıyan tek bir ham şifreli çerçeve (≤ 48 KiB) | alanın kutusuna koyar, `tamam` |
| `dosya` | `alan, kanal, ad, boyut (≤ 1 GiB), ozet (SHA-256)` | yer varsa `tamam` (hazır); ardından istemci toplamı `boyut` olan ham şifreli çerçeveler (her biri ≤ 60 KiB) gönderir; boyut ve özet tutunca dosya gelen kutusuna girer, `tamam` |

Hata yanıtı `{hata: "dolu" | "buyuk" | "gecersiz"}`; gönderen tarafa anlamlı bir hata olarak döner.
Okuma süreleri: el sıkışma 10 sn; dosyada her parça için 30 sn boşta kalma sınırı.

**Gelen kutusu.** İleti ve dosyalar ad alanı başına sıra numaralı bir halkada (en çok 500 kayıt)
tutulur; eklenti `since` ile çeker (P2P kanalının `P2PPoll` düzeni). Dosyalar
`<veri klasörü>/kendi-cihaz/gelen/` altına rastgele adla yazılır; halkadan düşen kaydın dosyası
silinir, AND her açılışta bu klasörü boşaltır. Dosyayı çeken eklenti onu taşır ya da siler. Gelen
kutusunun toplamı en çok 2 GiB; aşılırsa yeni dosya `dolu` ile reddedilir. Bellekteki ileti
yüklerinin toplamı en çok 32 MiB'tır; aşılınca hangi ad alanında olursa olsun en eski kayıtlar düşer
(yeni gelen her zaman yer bulur; çalışmayan bir eklentinin kutusu ötekileri tıkamaz).

**Sınırlar.** Aynı anda en çok 4 gelen bağlantı; ileti ≤ 48 KiB; dosya ≤ 1 GiB; kanal adı
`[A-Za-z0-9._-]{1,64}`; dosya adı yalnızca bilgi içindir (yol olarak kullanılmaz).

### 2. Eklenti API'si (sürüm 6)

| Uç | İzin | Açıklama |
|---|---|---|
| `GET /api/v1/devices` | `p2p` | `{self, devices: [{id, name, platform, online, last_seen}]}` — yalnızca kimliği kanıtlanmış cihazlar |
| `POST /api/v1/devices/send` | `p2p` | `{device (boş: çevrimiçi hepsi), channel, payload \| payload_b64}` |
| `POST /api/v1/devices/file?device=&channel=&name=` | `file` | Gövde dosyanın kendisidir (`Content-Length` zorunlu, ≤ 1 GiB). AND bir eklenti adına hiçbir yolu okumaz: `OwnDeviceSendFile(cihaz, kanal, yol)` dosyayı eklentinin kendi sürecinde açar. Böylece `file/send`'in yol kısıtlarına (ör. Linux'ta `/tmp`) takılmaz ve korumalı bir eklenti AND'a okuyamayacağı bir dosyayı okutamaz |
| `GET /api/v1/devices/poll?since=` | `p2p` | `{messages: [{seq, device, device_name, channel, payload…, file, file_name, size, at}], cursor}` |

İstemci yöntemleri: `OwnDevices`, `OwnDeviceSend`, `OwnDeviceSendFile`, `OwnDevicePoll`. Ad alanı
P2P kanalıyla aynıdır (`yayıncı/eklenti`): bir eklenti yalnızca öbür cihazdaki **aynı** eklentiyle
konuşur. Gönderim, karşı AND iletiyi/dosyayı kutusuna aldığında başarılı döner; çevrimiçi cihaz
yoksa `kendi cihaz yok` hatası. Eski AND (sürüm < 6) uçları tanımaz: eklenti `APIVersion()` ile
anlar ve özelliği gizler. `pluginapi` hiçbir `internal/*` paketini içe aktarmaz; arka uç bir arayüzdür.

### 3. DeltaX eşitlemesi (E3.2)

Kanal: `deltax-cihaz`. Mesajlar JSON, sürüm alanlı.

- **Özet** (`ozet`): grupların `{id, surum}` listesi, projelerin `{id, grup, dallar, olay_sayisi}`
  listesi. Bir cihaz çevrimiçi göründüğünde, sonra 5 dakikada bir ve "Şimdi eşitle"de gönderilir.
- **Grup** (`grup`): tam grup kaydı, **sırrıyla**. Yalnızca bu kanaldan gider (kimlik kanıtlı,
  şifreli). Alan tarafta grup yoksa oluşur; varsa `surum` (değişiklik zamanı) büyük olan kazanır.
- **Proje**: karşıda olmayan nesneler DeltaX'in var olan paket biçimiyle (grup sırrıyla şifreli
  tar.gz, delta destekli) `OwnDeviceSendFile` ile gider; ardından dal uçları. Alan taraf dal
  ucunu ileri sarar; ayrışmışsa ucu "<cihaz adı>/<dal>" uzak dalı olarak kaydeder ve kullanıcı var
  olan birleştirme ekranıyla birleştirir. Sorun/istek olayları içerik adreslidir; birleşim alınır.
- Kayıt defteri: projede `Gonderilen`/`GonderilenOlay` anahtarı `cihaz:<kalıcı id>` olur; üye
  anahtarlarıyla (Peer ID) karışmaz.

### 4. Arayüz (E3.3)

DeltaX gruplar ekranında "Cihazlarım" satırı: "Telefon (Pixel 8) · çevrimiçi · son eşitleme 2 dk
önce" ve **Şimdi eşitle**. Eşitleme kendiliğindendir (cihaz görünür görünmez); düğme yalnızca
hızlandırır. Eski AND'da satır görünmez. Tüm metinler 5 dile çevrilir.

### 5. Uygulamada netleşenler (DeltaX 2.16.0)

Yukarıdaki taslaktan ayrılan ya da onu ayrıntılandıran kararlar:

- **Çekme temelli.** Özet (`ozet`) yalnızca ne olduğunu söyler; alan taraf eksiğini `iste` ile
  ister, gönderen grubu (`grup`, sığmazsa `dxg-*.json` dosyası) ve proje paketini
  (`dxc-<grup>-<proje>-<zaman>.pack`, manifestinde proje kaydı) yollar. Özet sayfalıdır (40 KiB).
- **Döngüsüz yanıt.** Özet, göndereninin hâlinin özetini (`iz`) ve karşıdan son aldığı özeti
  (`bildigi`) taşır; alan yalnızca karşı taraf onun son hâlini bilmiyorsa kendi özetiyle yanıtlar.
  Açılıştan 2 dakika önceki özet/istekler yok sayılır; gönderimler sıralıdır (eski hâl yenisini ezmez).
- **Dallar uzak izleme dalı gibi.** Her cihaz için son görülen uçlar `Proje.CihazUclari`'nda
  tutulur. Geride kalan dal ileri sarılır (etkin dalda çalışma klasörüyle birlikte; kaydedilmemiş
  değişiklik, imza kuralı, dal koruması ya da süren işlem varsa sarılmaz); ayrışan ya da sarılamayan
  uç `cihaz:<id>/<dal>` uzak dalı olur. Karşıda açılan dal burada açılır; burada silinen dal geri
  gelmez (karşıda ilerlediyse uzak dal olarak görünür); karşıda silinen dal burada ilerlemediyse
  silinir (etkin ya da korumalı dal hariç).
- **Grup silme yayılır** (hedef-dışı nottan ayrılış): gruptan çıkış `silinen_gruplar.json`'a
  180 gün tutulan bir silinme kaydı yazar. Silinme kaydı grubu yener; yalnızca kayıttan sonra
  yeniden katılınan (`katildi`) grup kalır. Proje silme yayılmaz.
- **Grup çatışması:** son değişen (`guncelleme`) kazanır; eşitlikte içerik özeti büyük olan.
- **Hız sınırları:** `devices/send` dakikada 120, `devices/file` dakikada 60; `p2p/*` ve
  `file/send` bütçelerinden ayrıdır. DeltaX 429/409'u geçici sayar, hata göstermez, sonraki turda
  (10 sn) yeniden dener. 404/403/503'te özellik o oturumda kapanır.

## Güvenlik değerlendirmesi

- **Ortadaki adam:** iki ayrı kanalın `bag` değerleri farklıdır; imzalar kanala bağlıdır, taşınamaz.
  İmzayı yalnızca kimliğin özel anahtarı üretir.
- **Yansıtma:** iki taraf aynı anahtarı taşır; rol etiketleri (`istemci`/`sunucu`) ayrı olduğundan
  bir tarafın imzası öbürününkinin yerine geçmez.
- **Tekrar oynatma:** `bag` her bağlantıda geçici anahtarlar ve rastgele sayılardan yeniden türer.
- **Alanlar arası karışma:** tetikleyici ve kutu ad alanı başınadır; `esle`/`and-kimlik-v1`
  imzalarıyla etiket ayrıdır (`and-cihaz-v1 …`), protokoller arası imza taşınamaz.
- **Sahte ilan:** listeye girmek kanıt ister; doğrulama denemesi adres başına 30 sn'de bir.
- **Kaynak tüketme:** bağlantı, çerçeve, ileti, dosya, kutu ve bellek sınırları; süre sınırları.
- **Kimliği çalınmış cihaz:** kimlik anahtarına sahip olan zaten hesabın kendisidir; bu kanal ona
  yeni bir yetki vermez.

## Geriye uyum

İlan alanı isteğe bağlı; yeni protokol ayrı portta; eklenti API'si yalnızca ekleme (sürüm 6). Eski
AND'lar `kc`'yi yok sayar ve kanal kurulmaz; DeltaX eski AND'da özelliği göstermez. Eski DeltaX yeni
AND'da hiçbir şey fark etmez.

## Uygulama sırası

- **E3.1 (AND):** `esle` kanalını dışa açma (davranış aynı), `internal/kendicihaz` servisi ve
  testleri, keşif alanı, eklenti API'si v6 ve testleri, masaüstü/terminal ve mobil bağlama.
- **E3.2 (DeltaX):** eşitleme protokolü ve testleri (iki model, sahte kendi-cihaz arka ucu).
- **E3.3 (DeltaX):** "Cihazlarım" arayüzü, çeviriler, belgeler.

Kurucunun (benim) kararları: kalıcı cihaz kimliği dosyası; bağlantı başına iş; sınır değerleri
(500 kayıt, 32 MiB bellek, 48 KiB, 1 GiB, 2 GiB, 4 bağlantı); `devices/file`'ın gövdeyle yükleme olması ve `file` izni istemesi, öbürlerinin
`p2p`; grup çatışmasında "son değişiklik kazanır".
