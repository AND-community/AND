<?php
// and-giris-ayar.php — AND ile Giriş'in bu sitedeki ayarları.
// Bu dosyayı and-giris-ayar.php adıyla, and-giris.php'nin yanına kopyala ve
// yalnızca "koken" ile "giris_yapildi"yı kendi sitene göre değiştir.

AndGiris::ayarla([
    // Sitenin adresi (https ile, sonda / olmadan).
    'koken' => 'https://ornek.com',

    // AND'ın onay penceresinde görünen ad.
    'ad' => 'Örnek Mağaza',

    // Kullanıcı AND ile giriş yapınca çağrılır. $kullanici:
    //   ['kimlik' => 'bu siteye özel, kalıcı kimlik', 'ad' => 'görünen ad (paylaşıldıysa)',
    //    'and_kimligi' => 'gerçek AND kimliği (istendiyse ve paylaşıldıysa)', 'kanal' => 'yerel' | 'baglanti']
    // Kullanıcıyı 'kimlik' ile bul; yoksa hesap aç. Sonra oturumu aç.
    // Girişi reddetmek için hata fırlat: iletisi ziyaretçiye gösterilir
    // (ör. throw new RuntimeException('Bu sitede yeni hesap açılamıyor.')).
    'giris_yapildi' => function (array $kullanici) {
        if (session_status() !== PHP_SESSION_ACTIVE) {
            session_start();
        }
        $_SESSION['and_kimlik'] = $kullanici['kimlik'];
        $_SESSION['ad'] = $kullanici['ad'] ?? 'AND kullanıcısı';
    },

    // İsteğe bağlı:
    // 'istenenler'   => ['ad'],              // ya da ['ad', 'and_kimligi']
    // 'zorunlu'      => [],                  // ör. ['ad']
    // 'yalniz_yerel' => false,               // true: yalnızca tarayıcının doğruladığı yerel bağlantı
    // 'depo_klasoru' => __DIR__ . '/../and-giris-depo',  // web'den erişilemeyen bir klasör olmalı
    // 'well_known'   => false,               // /.well-known/and-giris.json'u sunuyorsan true
]);
