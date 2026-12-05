<?php
// sahte-site.php — test.php'nin PHP'nin yerleşik sunucusunda çalıştırdığı sahte
// WordPress sitesi (yönlendirici betik). SAHTE_WP_KOK: db.json, ayar.json ve
// wp-content/plugins/and-giris/ içeren klasör.

declare(strict_types=1);

$kok = (string)getenv('SAHTE_WP_KOK');
require __DIR__ . '/sahte-wp.php';
sahte_wp_baslat($kok);
register_shutdown_function('sahte_db_kaydet');
require $kok . '/wp-content/plugins/and-giris/and-giris.php';
do_action('plugins_loaded');

$yol = (string)parse_url((string)$_SERVER['REQUEST_URI'], PHP_URL_PATH);
$rest = null;
if (strpos($yol, '/wp-json/') === 0) {
    $rest = substr($yol, 8);
} elseif (isset($_GET['rest_route'])) {
    $rest = (string)$_GET['rest_route'];
}
sahte_oturum($rest !== null);
do_action('init');

if ($rest !== null) {
    sahte_rest($rest);
} elseif ($yol === '/wp-login.php') {
    echo '<form>';
    do_action('login_form');
    echo '</form>';
} else {
    http_response_code(404);
    echo 'yok';
}
