# Telefondaki AND'da AND ile Giriş — tasarım

Tarih: 2026-12-06. Kullanıcı onayı: "3" (iki yol birden), "Evet, başla" (deneme APK'ları android-latest'e).

## Neden

Kullanıcı test sitesine telefonundan girmeyi denedi ve telefondaki AND'da "AND ile Giriş bu AND'da yok"
gördü. AND ile Giriş (internal/webgiris) yalnızca masaüstü AND'da kuruluydu; Android uygulaması aynı
arayüzü (internal/masaustu, BaslatGomulu) gösterir ama servisi başlatmaz (`Cekirdek.WebGiris` nil).

## Hedefler

1. **Telefonun tarayıcısındaki girişi telefondaki AND onaylar.** Düğme önce yerel köprüyü
   (127.0.0.1:47391-47393, tarayıcı kökeni doğrular), olmazsa `and://` bağlantısını dener.
2. **Başka cihazdaki girişi telefondaki AND onaylar.** Ayarlar › Web siteleriyle giriş › Kodla giriş
   telefonda da çalışır.

Hedef dışı: iOS uygulaması (yok; iPhone/iPad'de düğme kod yolunu gösterir — düğme dalı `web-giris`).
Protokol değişmez; site kütüphaneleri değişmez.

## Yaklaşımlar

- **A. Masaüstüyle aynı: köprü + `and://` (seçilen).** Köken tarayıcıca doğrulanır; "yalnızca yerel"
  siteler (para, hassas hesaplar) telefonda da çalışır; taklit site uyarısı aynı kalır. Bedeli: Chrome
  yerel ağ izni sorabilir; köprü isteği AND arka plandayken gelir, kullanıcıya bildirimle ulaşılır.
- B. Yalnızca `and://`. Daha basit, AND doğrudan öne gelir; ama köken doğrulanmaz, "yalnızca yerel"
  siteler telefonda hiç çalışmaz. Reddedildi.

## Tasarım

**Go (mobile):** `Baslat` webgiris servisini kurar ve köprüyü kimlik açılmadan başlatır (masaüstündeki
`webGirisKur` gibi; kilitliyken köprü 503 döner). Kimlik açılınca `KimlikAyarla`. `Cekirdek.WebGiris`
verilir; `WebGirisSema` nil (Android'de şema manifestte). Yeni dışa açık yöntem
`(*Dugum).GirisBaglantisi(baglanti string)`: `BaglantiAc`'ı arka planda çağırır (kilitliyken sıraya
girer). `Kapat` bağlamı iptal eder; köprü kapanır.

**Go (masaustu):** pencere yoksa (gömülü/mobil kip, `u.pen == nil`) ve onay **yerel köprüden** geldiyse
AND'ın bildirim merkezine bildirim eklenir: başlık "Giriş onayı", metin "<site> AND ile giriş yapmak
istiyor", hedef `ayarlar/webgiris`. Android bu bildirimi zaten sisteme iletir; dokununca uygulama açılır,
arayüz bekleyen onayı gösterir. Onay kararlaşınca ya da kapanınca bildirim merkezden silinir.
`and://` ve Kodla giriş AND'ı zaten öne getirdiği için bildirim yalnızca yerel kanalda.

**Android:** manifestte MainActivity'ye `and://giris` için VIEW/BROWSABLE intent-filter.
MainActivity bağlantıyı okuyup servise (`AndService.girisBaglantisi` → `dugum.girisBaglantisi`) iletir;
servis henüz bağlı değilse bağlanınca iletir. Etkinlik bir giriş için açıldıysa (`and://` ya da
`ayarlar/webgiris` hedefli bildirim), arayüz karardan sonra `AndKopru.girisTamam()` çağırır ve uygulama
`moveTaskToBack(true)` ile arka plana geçer: kullanıcı tarayıcıya döner.

**Arayüz (uygulama.js):** onay kararı gönderildikten sonra `AndKopru.girisTamam` varsa çağrılır.

**Metinler:** yeni iki dize dil.T/dil.F + tui.json'da 5 dil.

## Güvenlik

Telefondaki başka uygulamalar da 127.0.0.1 köprüsüne bağlanabilir ve Origin uydurabilir — masaüstündeki
yerel süreçlerle aynı tehdit modeli: her giriş kullanıcı onayı ister, onay penceresi siteyi ve eşleşme
kodunu gösterir. `and://` bağlantısını herhangi bir uygulama açabilir — masaüstündeki gibi kanal
"baglanti" (köken doğrulanmamış) uyarısıyla sorulur.

## Deneme

Android derleme araçları bu bilgisayarda yok: APK, ana dala gönderince android.yml'de derlenir ve
android-latest'e yüklenir (kullanıcı onayladı). Yerel test sitesi telefondan sınanamaz: AND http'ye
yalnızca geliştirici kipinde ve yalnızca localhost için izin verir; telefondaki AND'ın "localhost"u
telefonun kendisidir. Telefon denemesi için https bir site gerekir (ayrıca konuşulacak).

## Builder'a bırakılanlar

Bildirim metninde site adı (istek.ad yoksa alan), kimliklerin eşlenmesi (onay → bildirim), Kotlin'de
alan adları.
