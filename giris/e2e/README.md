# AND ile Giriş — uçtan uca test

Gerçek parçaları birlikte çalıştırır: örnek site ([`giris/ornek`](../ornek)), AND'ın masaüstü
önizlemesi (gerçek `internal/webgiris` servisi ve masaüstü API'si, örnek verilerle) ve başsız
Edge/Chrome. Tarayıcı DevTools protokolüyle sürülür; AND'daki onay, masaüstü arayüzünün
kullandığı API'yle verilir.

```sh
node giris/e2e/calistir.js
```

Gerekenler: Go, Node.js 22+ ve Edge ya da Chrome (`TARAYICI=<yol>` ile seçilebilir). Ekran
görüntüleri geçici klasördeki `and-giris-e2e/`'ye yazılır (`E2E_CIKTI=<klasör>`).

| Senaryo | Ne olur | Beklenen |
|---|---|---|
| (a) yol 2 — yerel köprü | Düğme → AND'ın 127.0.0.1 köprüsü → onay | Sayfadaki kod AND'dakiyle aynı; `/hesabim`'da ad ve siteye özel kimlik; AND siteyi kaydeder |
| (b) yol 1 — kodla giriş | Köprüye ulaşılamaz; sayfadaki adres ve kod AND'ın Kodla giriş'ine yazılır | `/hesabim`, giriş yolu "and:// bağlantısı ya da kod" |
| (c) ret | AND'da reddedilir | Panelde "Giriş AND'da reddedildi.", giriş yok |
| (d) saat kayması | AND'ın saati 5 dk geri | Site belgeyi reddeder; panelde saat iletisi, giriş yok |
| (e) AND onay penceresi | Masaüstü arayüzündeki onay penceresi | Hemen basılan Enter/Boşluk bir şey yapmaz; onay düğmesi kısa bir süre kilitli; tıklanınca `/hesabim` |
| (f) erişilebilirlik | Panel açıkken Tab, Shift+Tab, Esc | Panel adlı bir iletişim kutusu; odak panelin içinde döner; Esc kapatır, odak düğmeye döner |
| (g) taklit site uyarısı | (a)'da yerel köprüden girilen siteye bu kez kodla istek | AND'ın penceresi uyarır; "adres çubuğunda … yazıyor" işaretlenene kadar onay düğmesi kapalı; işaretlenince giriş tamamlanır |

Her senaryoda sayfada yakalanmamış hata ya da `console.error` olmamalı.

Önizleme senaryo grubuna göre üç kez başlar: (a)+(c)+(e)+(f)+(g) köprüyü gerçek portlarda dinletir
(`ONIZLEME_WEBGIRIS_PORTLAR=standart`), (b) dinletmez, (d) ayrıca AND'ın saatini kaydırır
(`ONIZLEME_SAAT_KAYMASI=-5m`).

**Güvenlik:** köprü portları (47391-47393) doluysa, yani bu bilgisayarda AND açıksa, test gerçek
AND'a istek göndermemek için hiç başlamaz. Tarayıcı her seferinde yeni ve boş bir profille açılır;
böylece (b)'de sayfanın açtığı `and://` bağlantısı onaysız bir uygulama başlatamaz.
