# Bilgisayardan bağla, hesap güvenliği ve telefon sekmesi — tasarım

Tarih: 2026-12-06. Kullanıcı isteği: "mobildeki o sekmeyi mobil için optimize et ve var olan hesaba kod
ile girerken isim girme kısmını kaldır, bilgisayardaki aynı isimle girsin; şifrede isteyen ayrı şifre
koysun, istemeyen bilgisayardaki şifresini mobilde kullansın, bunun için seçenek ekle ve bu hesap
güvenliğini iyileştir". Seçimler: "Bilgisayardan bağla (Önerilen)"; güvenlik: "Şifre değiştirme",
"Deneme bekletmesi + güçlü şifre", "Bağlı cihazlar listesi" (uygulama kilidi seçilmedi).

## Neden

Telefonda var olan hesaba girmenin tek yolu 32 haneli kurtarma kodu; ardından ad ve yeni şifre
yazılıyor. Kurtarma kodu yalnızca anahtarı taşır: ad kimlik dosyasında (şifreli) durur, şifre hiçbir
yere gönderilmez. Telefon bu yüzden bilgisayardaki adı da şifreyi de bilemez. Kullanıcı, telefonun
hesabı bilgisayardan "aynı adla" almasını ve şifre için seçim yapabilmesini istiyor.

## Hedefler

1. **Bilgisayardan bağla.** Yeni cihaz (telefon ya da başka bir bilgisayar), hesabı aynı ağdaki
   cihazdan alır. Ad kendiliğinden gelir. Şifre için seçenek: bilgisayardakiyle aynı şifre ya da bu
   cihaza ayrı şifre. Uzun kurtarma kodu gerekmez.
2. **Bağlı cihazlar.** Ayarlar › Hesap'ta bu hesabın bu cihazdan bağlandığı cihazlar listelenir; yeni
   bir cihaz bağlanınca bildirim gelir.
3. **Şifre değiştirme.** Ayarlar › Hesap'ta eski şifreyle yeni şifre.
4. **Deneme bekletmesi.** Art arda yanlış şifrede giderek uzayan bekleme (yeniden başlatınca sıfırlanmaz).
5. **Güçlü şifre.** Yeni belirlenen her şifre çok zayıf ya da yaygın olamaz.
6. **Telefon sekmesi.** Ayarlar › Web siteleriyle giriş telefonda rahat kullanılır.

Hedef dışı: uygulama kilidi / parmak izi (seçilmedi); başka cihazdaki hesabı uzaktan kapatma (AND'da
anahtar cihazdadır, geri alınamaz); internet üzerinden (farklı ağlar arası) bağlama; terminal
arayüzünde bağlama ekranları (aşağıda).

## Yaklaşımlar

- **A. Şifreli kimlik dosyasını yerel ağda, onaylı ve uçtan uca şifreli kanalla aktar (seçilen).**
  Bilgisayar "Cihaz ekle"yi açar; yeni cihaz aynı ağda onu bulur; iki ekranda aynı 6 haneli kod çıkar,
  kullanıcı bilgisayarda onaylar; bilgisayar kimlik dosyasını (şifreyle kilitli hâliyle) gönderir;
  yeni cihazda bilgisayardaki şifre bir kez yazılınca dosya açılır (şifre böylece doğrulanır), ad
  içinden gelir; kullanıcı aynı şifreyi tutar ya da yenisini koyar.
- B. Kurtarma kodu akışını sadeleştirmek (adı ağdaki mesajlardan bulmak). Ad her zaman bulunamaz,
  "bilgisayardaki şifre" seçeneği doğrulanamaz. Kullanıcı seçmedi.
- C. Bağlamayı libp2p üzerinden yapmak. Yeni cihazın henüz kimliği yok; aynı Peer ID'li iki düğüm
  birbirine bağlanamaz (forum/escihaz.go). Yerel ağ yeterli; reddedildi.

## Tasarım

### Bağlama protokolü (`internal/esle`, "and-esle-v1")

- **Keşif:** Bilgisayardaki oturum açıkken UDP 41740'ı dinler (yalnızca oturum süresince). Yeni cihaz
  bu porta yayın sorusu gönderir (255.255.255.255 ve ağ yayın adresleri; Android'de AndService'in
  bildirdiği yayın adresleri); bilgisayar tek noktaya yanıt verir: cihaz adı, TCP portu. Bulunamazsa
  bilgisayarın ekranındaki adres (ör. `192.168.1.150:53211`) yeni cihaza elle yazılır.
- **Kanal:** TCP, rastgele port, uzunluk önekli çerçeveler (en çok 64 KiB). İki taraf X25519 geçici
  anahtar değiştirir; HKDF-SHA256 (bağlam: protokol adı + iki tarafın merhaba mesajları) iki yönlü
  AES-256-GCM anahtarları ve **6 haneli karşılaştırma kodu** üretir. Ortadaki biri iki tarafla ayrı
  anahtar kurarsa kodlar farklı çıkar (tutturma şansı milyonda bir, her deneme bilgisayarda görünür).
- **Onay:** Bilgisayarda "Pixel 8 bağlanmak istiyor · kod 123 456 — telefonundaki kod aynıysa onayla"
  [Reddet] [Onayla]. Aynı anda tek bekleyen istek; oturum 5 dakika; bir oturumda en çok 3 bağlantı;
  ret oturumu kapatır.
- **Aktarılan:** kimlik dosyasının baytları (kendi şifresiyle kilitli), kısa Peer ID, gönderen cihazın
  adı. Ad dosyanın içinde; yeni cihaz şifre yazılınca okur.
- **Bitiş:** yeni cihaz kaydettikten sonra "tamam" + kendi cihaz adını gönderir; bilgisayar listeye
  ekler ve bildirim gösterir. Kanal kapanır.

### Bilgisayar tarafı ("Cihaz ekle")

Ayarlar › Hesap › Cihazlar › **Cihaz ekle** → önce bu cihazdaki şifre istenir (masa başındaki kişinin
sahibi olduğunu doğrular; deneme bekletmesi geçerli) → pencere: "Telefonda AND'ı aç, 'Bilgisayarımdaki
hesapla gir'e dokun" + elle yazmak için adres(ler) → istek gelince kod ve Onayla/Reddet → "Pixel 8
bağlandı". Pencere kapanınca oturum biter.

### Yeni cihaz tarafı ("Bilgisayarımdaki hesapla gir")

Kimlik yokken açılış ekranı üç yol sunar; en üstte **Bilgisayarımdaki hesapla gir**, sonra "Yeni
kimlik oluştur", "Kurtarma koduyla geri yükle". Kimlik varken kilit ekranında "Başka bir cihazdaki
hesabı bu cihaza al" bağlantısı (var olan dosya silinmez, kurtarma kodundaki gibi kenara alınır; farklı
kimlik uyarısı aynen).

Akış: arama (birkaç saniye, yeniden ara) → bulunan cihazlar + elle adres → bağlan → "Bilgisayarında da
bu kodu görmelisin: 123 456" → onay beklenir → "Hesap: Umut · 12D3KooW…" + **bilgisayardaki AND
şifren** (deneme bekletmesi) → seçenek: **Aynı şifreyi kullan** (varsayılan) / **Bu cihaz için yeni
şifre** (yeni + tekrar, güçlü şifre kuralı) → kaydet → AND açılır.

### Kurtarma koduyla geri yüklemede ad (kullanıcının ekran görüntüsündeki ekran)

Kullanıcı ekran görüntüsüyle bu ekranı gösterdi: "Yeni şifre belirle" formundaki **Görünen ad alanı
kalkar**. Ad şöyle bulunur:

1. Bu cihazda aynı kimlik daha önce açıldıysa kimlik özetindeki ad (bugün yalnızca ön-doldurma).
2. Yoksa kimlik adsız kaydedilir; AND açılınca ad **ağdan öğrenilir**: eşitlenen forumdaki kendi en yeni
   gönderinin ya da yanıtının yazar adı ("anonymous" sayılmaz). Kendi cihazların arasındaki yerel ağ
   eşitlemesi de bunları getirir. Bulununca bu oturumda hemen kullanılır ve kimlik özetine yazılır.
3. Şifreli dosyaya, bir sonraki kilit açışta (şifre o an elde) sessizce yazılır; ad sorulmaz.
4. Hiç bulunamazsa (hiç gönderi yoksa) bir sonraki açılışta bugünkü "Görünen adını belirle" ekranı
   çıkar ("şimdilik atla" ile).

Şifre: bu yolda telefon bilgisayardaki şifreyi doğrulayamaz; alanın notu "bilgisayardakiyle aynı da
olabilir" der. Gerçek "aynı şifre" seçeneği Bilgisayardan bağla yolundadır.

**Güncelleme (2026-12-07, kullanıcının isteği ve seçimi "Bilgisayardan otomatik al"):** kod kabul
edilince telefon aynı ağda hesabın açık olduğu cihazı arka planda arar (and-kimlik-v1, UDP 41741;
sorgu yalnızca genel anahtardan türetilen etiketi taşır). Bağlantı eşleme kanalının aynısıdır; iki
taraf kanal bağına (`kanal.bag`) Ed25519 imzası atarak aynı hesabın anahtarını taşıdığını kanıtlar,
bilgisayar onay sormadan şifreli kimlik dosyasını ve adı gönderir. Ad oradan gelir (1–4 yalnızca
bulunamazsa geçerlidir). Şifre için iki seçenek: **İki cihazda aynı şifre** (bilgisayar bulunduysa
gelen dosyayla gerçekten denetlenir, tekrar sorulmaz, yanlış denemeler bekletme sayacına sayılır;
bulunamadıysa eski davranış: en az 8 karakter + tekrar) ve **İki cihazda farklı şifre** (güçlü şifre
kuralı). Bilgisayar bulununca "aynı şifre" kendiliğinden seçilir. Yanıtlayıcı masaüstünde
(`masaustu.Calistir`) ve terminal arayüzünde çalışır.

### Bağlı cihazlar

Veri dizininde `cihazlar.json`: bu cihazdan bağlanan cihazlar (ad, tarih) ve bu cihaz bir başkasından
bağlandıysa onun adı ve tarihi. Ayarlar › Hesap › Cihazlar listeler; "Listeden kaldır" yalnızca kaydı
siler ve bunu açıkça söyler ("o cihazdaki hesap açık kalır; kapatmak için o cihazda kimliği sil").
Cihaz adı: masaüstünde bilgisayar adı, Android'de model (`getprop ro.product.model`).

### Şifre değiştirme

Ayarlar › Hesap › Şifre: eski şifre (deneme bekletmesi), yeni, tekrar (güçlü şifre kuralı). Dosya
atomik yazılır (yarıda kesilirse eskisi kalır). Terminal arayüzünde de (Ayarlar).

### Deneme bekletmesi

Veri dizininde `giris_denemeleri.json`: art arda yanlış şifre sayısı ve son zaman. İlk 3 yanlış serbest;
sonra 30 sn, 1 dk, 2 dk … en çok 15 dk; doğru şifre sıfırlar. Kilit açma (masaüstü, telefon, terminal),
şifre değiştirmede eski şifre, Cihaz ekle'de şifre ve bağlamada bilgisayardaki şifre aynı sayacı
kullanır. Arayüz kalan süreyi gösterir, düğme o süre kapalıdır. Belgede açıkça: dosyayı kopyalayan biri
çevrimdışı deneyebilir; bekletme ekrana erişen birine karşıdır (asıl koruma Argon2id + güçlü şifre).

### Güçlü şifre

Yeni belirlenen her şifrede (kayıt, kurtarma koduyla geri yükleme, şifre değiştirme, bağlamada yeni
şifre): en az 8 karakter (bugünkü kural), güç en az "orta" (12+ karakter ya da 3 karakter türü),
gömülü yaygın şifre listesinde değil, görünen adı içermiyor. Var olan şifreyle açmak etkilenmez.

### Telefon sekmesi (Web siteleriyle giriş)

Dar ekranda Kodla giriş kutuları alt alta ve tam genişlik, düğme tam genişlik; adres kutusu URL
klavyesi, kod kutusu büyük harf; sayfanın gösterdiği "adres · KOD" satırı yapıştırılınca iki kutuya
bölünür; metinler cihazdan bağımsız ("bu cihaz", "başka bir cihazdaki"). Yeni Hesap sekmesi de telefon
öncelikli tasarlanır.

### Terminal arayüzü

Şifre değiştirme, deneme bekletmesi ve güçlü şifre kuralı terminalde de. Cihaz ekle / Bilgisayarımdaki
hesapla gir ekranları bu sürümde yalnızca masaüstü ve telefon arayüzünde; terminal kullanıcısı kurtarma
koduyla devam eder (README'de yazılı).

## Güvenlik

- Kanal: X25519 + HKDF + AES-GCM; 6 haneli kod karşılaştırması ortadaki saldırıya karşı; her deneme
  bilgisayarda görünür, ret oturumu kapatır.
- Aktarılan dosya zaten Argon2id + şifreyle kilitli: kanal aşılsa bile şifre gerekir. Bilgisayarda
  Cihaz ekle için şifre istenmesi, kilidi açık bırakılmış bir bilgisayardan dosyanın kaçırılmasını önler.
- Oturum yalnızca pencere açıkken, en çok 5 dakika; UDP yalnızca oturumda dinlenir.
- Güçlü şifre kuralı dosyanın çevrimdışı kırılmasını zorlaştırır.

## Deneme

Go testleri: protokol (keşif, kanal, kod eşitliği, ortadaki saldırgan farklı kod üretir, ret, zaman
aşımı, boyut sınırı), masaustu uçları (iki gömülü uygulama loopback'te uçtan uca bağlanır), bekletme,
kurallar, şifre değiştirme, terminal. Arayüz: önizlemede telefon boyutunda ekran görüntüleri. Telefonla
gerçek deneme: yeni APK + aynı Wi-Fi.

## Builder'a bırakılanlar

Çerçeve biçimi ayrıntıları, yaygın şifre listesinin boyutu (birkaç bin), metinlerin son hâli (5 dil),
ikonlar, Android yayın adreslerinin masaustu'ya nasıl verildiği.
