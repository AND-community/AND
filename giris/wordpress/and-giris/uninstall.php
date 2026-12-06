<?php
// Eklenti silinince ayarlarını kaldırır. Kullanıcıların AND bağları (user meta
// and_giris_sub) kalır: eklenti yeniden kurulursa hesaplar AND'a bağlı kalsın.

if (!defined('WP_UNINSTALL_PLUGIN')) {
    exit;
}

delete_option('and_giris');
delete_option('and_giris_well_known');

// Bekleyen girişlerin geçici deposu (and_giris_depo() ile aynı yol; kaldırılırken
// eklentinin ana dosyası yüklenmez). Yalnızca kütüphanenin dosyaları silinir;
// klasör ancak boş kalırsa kaldırılır.
$and_giris_depo = rtrim(defined('AND_GIRIS_DEPO') ? (string)AND_GIRIS_DEPO
    : get_temp_dir() . 'and-giris-' . substr(hash_hmac('sha256', home_url('/'), wp_salt('auth')), 0, 16), '/\\');
if ($and_giris_depo !== '' && is_dir($and_giris_depo)) {
    foreach (['i-*.json', 'k-*.txt', 'ip-*.json', 'kilit', 'ayiklandi', 'oturum-anahtari'] as $kalip) {
        foreach (glob($and_giris_depo . DIRECTORY_SEPARATOR . $kalip) ?: [] as $dosya) {
            @unlink($dosya);
        }
    }
    @rmdir($and_giris_depo);
}
