<?php
// Eklenti silinince ayarlarını kaldırır. Kullanıcıların AND bağları (user meta
// and_giris_sub) kalır: eklenti yeniden kurulursa hesaplar AND'a bağlı kalsın.

if (!defined('WP_UNINSTALL_PLUGIN')) {
    exit;
}

delete_option('and_giris');
delete_option('and_giris_well_known');
