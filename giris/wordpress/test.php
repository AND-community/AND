<?php
// test.php — WordPress eklentisinin testleri. Önce sahte WordPress
// (sahte-wp.php) üstünde kullanıcı eşleme, kayıt, bağlama, düğmeler, ayarlar
// ve çeviriler; sonra PHP'nin yerleşik sunucusunda (sahte-site.php) REST
// uçlarıyla uçtan uca giriş akışları.
// Çalıştır: php giris/wordpress/test.php — başarıda "TAMAM" yazar ve 0 ile çıkar.

declare(strict_types=1);
require __DIR__ . '/../php/test-yardimci.php';
require __DIR__ . '/sahte-wp.php';

$v = json_decode((string)file_get_contents(__DIR__ . '/../testdata/vektorler.json'), true);
$TOHUM = $v['kimlik_tohumu_hex'];
$PEER = $v['peer_id'];

function kopyala(string $kaynak, string $hedef): void
{
    @mkdir($hedef, 0777, true);
    foreach (scandir($kaynak) as $a) {
        if ($a === '.' || $a === '..') {
            continue;
        }
        is_dir("$kaynak/$a") ? kopyala("$kaynak/$a", "$hedef/$a") : copy("$kaynak/$a", "$hedef/$a");
    }
}

/** Eklentiyi paketteki düzeniyle kurar (paketle.js'in yaptığı gibi: kütüphane lib/'e). */
function eklentiKur(string $kok): string
{
    $hedef = "$kok/wp-content/plugins/and-giris";
    kopyala(__DIR__ . '/and-giris', $hedef);
    @mkdir("$hedef/lib", 0777, true);
    copy(__DIR__ . '/../php/and-giris.php', "$hedef/lib/and-giris.php");
    copy(__DIR__ . '/../js/and-giris.js', "$hedef/lib/and-giris.js");
    return $hedef;
}

function hataIletisi(callable $f): string
{
    try {
        $f();
    } catch (RuntimeException $e) {
        return $e->getMessage();
    }
    return '';
}

function cikti(callable $f): string
{
    ob_start();
    $f();
    return (string)ob_get_clean();
}

function kullaniciSayisi(): int
{
    return count(sahte_db()['kullanicilar']);
}

function yeniKayit(string $kip, string $wp): void
{
    update_option('and_giris', ['yeni_kayit' => $kip]);
    update_option('users_can_register', $wp);
}

$kok = sys_get_temp_dir() . DIRECTORY_SEPARATOR . 'and-giris-wp-test-' . bin2hex(random_bytes(4));
mkdir("$kok/gecici", 0777, true);
$eklenti = eklentiKur($kok);
$GLOBALS['sahte_ayar']['gecici'] = "$kok/gecici";
require "$eklenti/and-giris.php";
do_action('plugins_loaded');
do_action('init');

// ── Kullanıcı eşleme ve kayıt ──

$mevcut = sahte_kullanici_ekle('kitapsever');
update_user_meta($mevcut, 'and_giris_sub', 'SUB-MEVCUT');
$once = kullaniciSayisi();
esit($mevcut, and_giris_kullanici(['kimlik' => 'SUB-MEVCUT', 'ad' => 'Baska Ad', 'kanal' => 'yerel']), 'mevcut kullanıcı sub ile bulunur');
esit($once, kullaniciSayisi(), 'mevcut kullanıcı için hesap açılmaz');

yeniKayit('wp', '0');
$ileti = hataIletisi(function () { and_giris_kullanici(['kimlik' => 'SUB-YENI', 'ad' => 'Umut', 'kanal' => 'yerel']); });
esit(true, strpos($ileti, 'New accounts cannot be created with AND on this site') === 0, "kayıt kapalı (WordPress'e uyar): $ileti");
yeniKayit('hayir', '1');
$ileti = hataIletisi(function () { and_giris_kullanici(['kimlik' => 'SUB-YENI', 'ad' => 'Umut', 'kanal' => 'yerel']); });
esit(true, strpos($ileti, 'New accounts cannot be created') === 0, "kayıt kapalı (hiçbir zaman): $ileti");
esit($once, kullaniciSayisi(), 'kayıt kapalıyken hesap açılmaz');

yeniKayit('wp', '1');
$id = and_giris_kullanici(['kimlik' => 'SUB-UMUT', 'ad' => 'Umut', 'kanal' => 'baglanti']);
$k = get_userdata($id);
esit(['umut', '', 'Umut', 'subscriber'], [$k->user_login, $k->user_email, $k->display_name, sahte_db()['kullanicilar'][(string)$id]['role']], 'yeni kullanıcı (e-postasız)');
esit('SUB-UMUT', get_user_meta($id, 'and_giris_sub', true), 'yeni kullanıcının AND kimliği');
$umut = $id;

yeniKayit('evet', '0');
esit('umut-2', get_userdata(and_giris_kullanici(['kimlik' => 'SUB-UMUT2', 'ad' => 'Umut', 'kanal' => 'yerel']))->user_login, 'kullanıcı adı çakışması');
esit('umut-3', get_userdata(and_giris_kullanici(['kimlik' => 'SUB-UMUT3', 'ad' => ' umut ', 'kanal' => 'yerel']))->user_login, 'ikinci çakışma');
esit('umit-cagri-oz', and_giris_kullanici_adi('Ümit Çağrı Öz!', 'X'), 'Türkçe ad');
esit('and-qwerty12', and_giris_kullanici_adi('Привет', 'QW_er-ty12345'), 'Latin olmayan ad');
$id = and_giris_kullanici(['kimlik' => 'Ab_9-xYz123456', 'kanal' => 'yerel']);
esit(['and-ab9xyz12', 'and-ab9xyz12'], [get_userdata($id)->user_login, get_userdata($id)->display_name], 'ad paylaşılmadıysa');
esit(50, strlen(and_giris_kullanici_adi(str_repeat('a', 80), 'X')), 'uzun ad kısaltılır (ek için yer kalır)');
$id = and_giris_kullanici(['kimlik' => 'SUB-KODCU', 'ad' => 'Kodcu', 'and_kimligi' => '12D3KooWExample', 'kanal' => 'yerel']);
esit('12D3KooWExample', get_user_meta($id, 'and_giris_and_kimligi', true), 'paylaşılan AND kimliği saklanır');

// ── Bağlama ve giriş ──

$yazar = sahte_kullanici_ekle('yazar', ['user_email' => 'yazar@ornek.com']);
and_giris_bagla($yazar, ['kimlik' => 'SUB-YAZAR', 'kanal' => 'yerel']);
esit('SUB-YAZAR', get_user_meta($yazar, 'and_giris_sub', true), 'bağlama');
$ileti = hataIletisi(function () use ($yazar) { and_giris_bagla($yazar, ['kimlik' => 'SUB-MEVCUT', 'kanal' => 'yerel']); });
esit(true, strpos($ileti, 'already linked to another account') !== false, "başkasının AND'ı bağlanamaz: $ileti");
esit('SUB-YAZAR', get_user_meta($yazar, 'and_giris_sub', true), 'reddedilen bağlama eskisini bozmaz');

$girisler = [];
add_action('wp_login', function ($login) use (&$girisler) { $girisler[] = $login; });
and_giris_giris_yapildi(['kimlik' => 'SUB-MEVCUT', 'kanal' => 'yerel']);
esit([$mevcut, [$mevcut], ['kitapsever']], [get_current_user_id(), $GLOBALS['sahte_wp']['cerezler'], $girisler], 'giriş: oturum çerezi ve wp_login');
wp_set_current_user(0);

// Kullanıcıyı engelleyen eklentiler (onay bekleyen, yasaklı hesap…) wp_authenticate_user
// süzgecini kullanır; AND ile giriş de ondan geçer.
$GLOBALS['engelle'] = true;
add_filter('wp_authenticate_user', function ($u) {
    return !empty($GLOBALS['engelle']) && $u instanceof WP_User && $u->user_login === 'kitapsever'
        ? new WP_Error('beklemede', '<strong>Hata</strong>: Hesabınız onay bekliyor.') : $u;
}, 10, 2);
$GLOBALS['sahte_wp']['cerezler'] = [];
$girisler = [];
$ileti = hataIletisi(function () { and_giris_giris_yapildi(['kimlik' => 'SUB-MEVCUT', 'kanal' => 'yerel']); });
esit(['Hata: Hesabınız onay bekliyor.', [], 0, []], [$ileti, $GLOBALS['sahte_wp']['cerezler'], get_current_user_id(), $girisler], 'engelleyen eklenti AND girişini de durdurur');
$GLOBALS['engelle'] = false;

// ── Ayarlar, uç kalıbı, keşif ──

esit(['and_kimligi' => false, 'tema' => 'koyu', 'yalniz_yerel' => false, 'yeni_kayit' => 'wp'],
    and_giris_ayar_temizle(['tema' => 'mor', 'yeni_kayit' => 'belki', 'fazla' => 1]), 'ayar temizleme: varsayılanlar');
esit(['and_kimligi' => true, 'tema' => 'acik', 'yalniz_yerel' => true, 'yeni_kayit' => 'hayir'],
    and_giris_ayar_temizle(['and_kimligi' => '1', 'tema' => 'acik', 'yalniz_yerel' => '1', 'yeni_kayit' => 'hayir']), 'ayar temizleme');

esit('/wp-json/and-giris/v1/{uc}', and_giris_uc_kalibi(), 'uç kalıbı (kalıcı bağlantılar)');
esit(null, and_giris_kur(), 'kurulum');
esit(['https://ornek.com/wp-json/and-giris/v1/kesif', 'ornek.com/wp-json/and-giris/v1'], array_slice(array_values(AndGiris::kesifBilgisi()), 0, 2), 'keşif ve kodla giriş adresi');
update_option('permalink_structure', '');
esit('/?rest_route=/and-giris/v1/{uc}', and_giris_uc_kalibi(), 'uç kalıbı (düz bağlantılar)');
and_giris_kur();
esit(['https://ornek.com/?rest_route=/and-giris/v1/kesif', 'ornek.com/index.php'], array_slice(array_values(AndGiris::kesifBilgisi()), 0, 2), 'düz bağlantılarda keşif');
update_option('permalink_structure', '/%postname%/');
$GLOBALS['sahte_ayar']['home'] = 'https://ornek.com/blog';
and_giris_kur();
esit(['/blog/wp-json/and-giris/v1/{uc}', 'ornek.com/blog/wp-json/and-giris/v1'], [and_giris_uc_kalibi(), AndGiris::kesifBilgisi()['kesif_yolu']], 'alt klasördeki site');
$GLOBALS['sahte_ayar']['home'] = 'http://ornek.com';
esit(true, is_string(and_giris_kur()), 'https olmayan site kurulmaz');
esit('', and_giris_dugme_html('giris', '/'), 'https olmadan düğme yok');
$GLOBALS['pagenow'] = 'plugins.php';
wp_set_current_user(sahte_kullanici_ekle('yonetici', ['role' => 'administrator']));
esit(true, strpos(cikti(function () { do_action('admin_notices'); }), 'https://') !== false, 'https uyarısı eklentiler sayfasında');
$GLOBALS['sahte_ayar']['home'] = 'https://ornek.com';
esit('', cikti(function () { do_action('admin_notices'); }), 'kurulu sitede uyarı yok');
wp_set_current_user(0);
$GLOBALS['sahte_ayar']['home'] = 'http://localhost:8080';
esit(null, and_giris_kur(), 'localhost geliştirici kipinde çalışır');
$GLOBALS['sahte_ayar']['home'] = 'https://ornek.com';

$GLOBALS['sahte_wp']['uzak'] = function ($adres) {
    return $adres === 'https://ornek.com/.well-known/and-giris.json' ? [200, AndGiris::kesifBelgesi()] : null;
};
and_giris_kur();
esit(true, and_giris_well_known_denetle(), '.well-known denetimi');
and_giris_kur();
esit(['https://ornek.com/.well-known/and-giris.json', 'ornek.com'], array_slice(array_values(AndGiris::kesifBilgisi()), 0, 2), '.well-known çalışınca kısa adres');
$GLOBALS['sahte_wp']['uzak'] = function () { return [404, '<html>']; };
esit(false, and_giris_well_known_denetle(), '.well-known yok');
and_giris_kur();
esit('ornek.com/wp-json/and-giris/v1', AndGiris::kesifBilgisi()['kesif_yolu'], '.well-known yokken tam adres');

// ── Düğmeler ──

$h = cikti(function () { do_action('login_form'); });
esit(true, strpos($h, 'data-adres="/wp-json/and-giris/v1/"') !== false && strpos($h, 'data-metin="giris"') !== false
    && strpos($h, 'data-sonra="https://ornek.com/wp-admin/"') !== false && strpos($h, 'data-tema="koyu"') !== false, "giriş formu düğmesi: $h");
esit('https://ornek.com/wp-content/plugins/and-giris/lib/and-giris.js', $GLOBALS['sahte_wp']['betikler']['and-giris']['kaynak'] ?? null, 'betik kuyrukta');
esit(true, strpos(cikti(function () { do_action('register_form'); }), 'data-metin="kaydol"') !== false, 'kayıt formu düğmesi');
$_REQUEST['redirect_to'] = 'https://kotu.com/';
esit(true, strpos(cikti(function () { do_action('login_form'); }), 'data-sonra="https://ornek.com/wp-admin/"') !== false, 'yabancı yönlendirme reddedilir');
$_REQUEST['redirect_to'] = 'https://ornek.com/hesabim/';
esit(true, strpos(cikti(function () { do_action('login_form'); }), 'data-sonra="https://ornek.com/hesabim/"') !== false, 'redirect_to korunur');
unset($_REQUEST['redirect_to']);
update_option('and_giris', ['tema' => 'acik']);
esit(true, strpos(cikti(function () { do_action('login_form'); }), 'data-tema="acik"') !== false, 'açık tema');
$_SERVER['REQUEST_URI'] = '/kitaplar/?sira=yeni';
esit(true, strpos(do_shortcode_sahte('and_giris', ['metin' => 'kaydol']), 'data-sonra="/kitaplar/?sira=yeni"') !== false, 'kısa kod: sonra bu sayfa');
wp_set_current_user($mevcut);
esit('', do_shortcode_sahte('and_giris'), 'giriş yapmış ziyaretçiye kısa kod boş');

// ── Profil ──

$okur = sahte_kullanici_ekle('okur', ['user_email' => 'okur@ornek.com']);
wp_set_current_user($okur);
$h = cikti(function () use ($okur) { do_action('show_user_profile', get_userdata($okur)); });
esit(true, strpos($h, 'data-metin="bagla"') !== false
    && strpos($h, 'data-adres="https://ornek.com/wp-json/and-giris/v1/bagla?_wpnonce=' . wp_create_nonce('wp_rest') . '&amp;u="') !== false, "profilde bağla düğmesi: $h");
wp_set_current_user($yazar);
$h = cikti(function () use ($yazar) { do_action('show_user_profile', get_userdata($yazar)); });
esit(true, strpos($h, 'name="and_giris_bagi_kaldir"') !== false && strpos($h, 'data-and-giris') === false, 'bağlı profilde bağı kaldır');
$_POST['and_giris_bagi_kaldir'] = '1';
do_action('personal_options_update', $yazar);
esit('', get_user_meta($yazar, 'and_giris_sub', true), 'bağı kaldır');
wp_set_current_user($umut);
$h = cikti(function () use ($umut) { do_action('show_user_profile', get_userdata($umut)); });
esit(true, strpos($h, 'name="and_giris_bagi_kaldir"') === false, 'e-postasız hesapta bağı kaldır yok');
do_action('personal_options_update', $umut);
esit('SUB-UMUT', get_user_meta($umut, 'and_giris_sub', true), 'e-postasız hesabın bağı kaldırılmaz (girilemez olurdu)');
wp_set_current_user($okur);
do_action('edit_user_profile_update', $umut);
esit('SUB-UMUT', get_user_meta($umut, 'and_giris_sub', true), 'başkasının bağı yetkisiz kaldırılmaz');
unset($_POST['and_giris_bagi_kaldir']);
wp_set_current_user(0);

// ── REST rotaları, ayar sayfası ──

do_action('rest_api_init');
$rotalar = [];
foreach ($GLOBALS['sahte_wp']['rotalar'] as $r) {
    $rotalar[$r['ad'] . $r['rota']] = $r['permission_callback'];
}
esit(['and-giris/v1/(?P<uc>kesif|baslat|istek|yanit|durum|dogrula|saglik)' => '__return_true', 'and-giris/v1/bagla' => 'is_user_logged_in'], $rotalar, 'REST rotaları');
do_action('admin_menu');
do_action('admin_init');
esit('manage_options', $GLOBALS['sahte_wp']['sayfalar']['and-giris']['yetki'] ?? null, 'ayar sayfası');
esit('and_giris_ayar_temizle', $GLOBALS['sahte_wp']['ayar_kayitlari']['and_giris']['sanitize_callback'] ?? null, 'ayar kaydı temizlenir');
wp_set_current_user(sahte_kullanici_ekle('yonetici2', ['role' => 'administrator']));
$h = cikti($GLOBALS['sahte_wp']['sayfalar']['and-giris']['islev']);
foreach (['name="and_giris[and_kimligi]"', 'name="and_giris[tema]"', 'name="and_giris[yalniz_yerel]"', 'name="and_giris[yeni_kayit]"', 'ornek.com/wp-json/and-giris/v1', '[and_giris]'] as $parca) {
    esit(true, strpos($h, $parca) !== false, "ayar sayfasında $parca");
}
wp_set_current_user(0);

// ── Çeviriler ──

$kaynak = (string)file_get_contents(__DIR__ . '/and-giris/and-giris.php');
preg_match_all("/(?:__|esc_html__|esc_attr__|esc_html_e)\\('((?:[^'\\\\]|\\\\.)*)', 'and-giris'\\)/", $kaynak, $m);
$metinler = array_unique(array_map('stripslashes', $m[1]));
esit(true, count($metinler) > 20, 'eklentideki metinler bulundu: ' . count($metinler));
foreach (['tr_TR', 'de_DE', 'es_ES', 'fr_FR', 'ru_RU'] as $yer) {
    $t = include __DIR__ . "/and-giris/languages/and-giris-$yer.l10n.php";
    esit(['and-giris', $yer], [$t['domain'] ?? null, $t['language'] ?? null], "$yer çeviri başlığı");
    $eksik = array_values(array_filter($metinler, function ($s) use ($t) { return trim((string)($t['messages'][$s] ?? '')) === ''; }));
    esit([], $eksik, "$yer eksik çeviriler");
    esit([], array_values(array_diff(array_keys($t['messages']), $metinler, ['AND ile Giriş', 'Sign up and sign in with AND: no password, no e-mail. Each site gets its own identity, and nothing is shared without the visitor\'s approval.'])), "$yer fazla çeviriler");
}
$GLOBALS['sahte_ayar']['locale'] = 'tr_TR';
and_giris_dil();
esit('AND ile giriş', __('Sign in with AND', 'and-giris'), 'Türkçe çeviri yüklenir');
$GLOBALS['sahte_ayar']['locale'] = 'es_MX';
and_giris_dil();
esit(true, __('Sign in with AND', 'and-giris') !== 'AND ile giriş', 'es_MX İspanyolca çeviriyi kullanır');
$GLOBALS['sahte_ayar']['locale'] = 'en_US';
$GLOBALS['sahte_wp']['ceviri'] = [];

// ── Kaldırma ──

update_option('and_giris_well_known', ['tamam' => true]);
// Geçici depo (bekleyen girişler, IP sayaçları) da silinir; başka dosyalara dokunulmaz.
$depo = rtrim(and_giris_depo(), '/\\');
@mkdir($depo, 0700, true);
foreach (['i-abcdefgh.json', 'k-AAAAAAAA.txt', 'ip-0123.json', 'kilit', 'ayiklandi', 'oturum-anahtari'] as $f) {
    file_put_contents("$depo/$f", 'x');
}
$yabanci = sys_get_temp_dir() . DIRECTORY_SEPARATOR . 'and-giris-yabanci-' . bin2hex(random_bytes(4)) . '.txt';
file_put_contents($yabanci, 'x');
define('WP_UNINSTALL_PLUGIN', 'and-giris/and-giris.php');
include "$eklenti/uninstall.php";
esit([false, false, 'SUB-UMUT'], [get_option('and_giris'), get_option('and_giris_well_known'), get_user_meta($umut, 'and_giris_sub', true)], 'kaldırma: ayarlar silinir, bağlar kalır');
esit([false, true], [is_dir($depo), is_file($yabanci)], 'kaldırma: geçici depo silinir, başka dosya kalır');
@unlink($yabanci);

// ── Akışlar: yerleşik sunucuda sahte WordPress ──

file_put_contents("$kok/ayar.json", json_encode(['home' => 'https://ornek.com', 'locale' => 'en_US', 'gecici' => "$kok/gecici-sunucu"]));
mkdir("$kok/gecici-sunucu");
$db = sahte_db_bos();
$db['secenekler']['users_can_register'] = '1';
file_put_contents("$kok/db.json", json_encode($db));

$port = 0;
$sunucu = null;
for ($deneme = 0; $deneme < 5 && $sunucu === null; $deneme++) {
    $port = random_int(20000, 60000);
    $sunucu = proc_open([PHP_BINARY, '-c', php_ini_loaded_file() ?: '', '-S', "127.0.0.1:$port", __DIR__ . '/sahte-site.php'],
        [0 => ['pipe', 'r'], 1 => ['file', "$kok/sunucu.log", 'a'], 2 => ['file', "$kok/sunucu.log", 'a']], $borular, $kok,
        array_merge(getenv(), ['SAHTE_WP_KOK' => $kok]));
    $hazir = false;
    for ($i = 0; $i < 50 && !$hazir; $i++) {
        usleep(100000);
        $hazir = @fsockopen('127.0.0.1', $port) !== false;
    }
    if (!$hazir) {
        proc_terminate($sunucu);
        $sunucu = null;
    }
}
if ($sunucu === null) {
    fwrite(STDERR, "PHP sunucusu başlamadı\n");
    exit(1);
}

function iste(string $yontem, string $yol, array $s = []): array
{
    global $port;
    $basliklar = [];
    $cerezler = [];
    foreach ($s['cerezler'] ?? [] as $a => $d) {
        $cerezler[] = "$a=$d";
    }
    if ($cerezler) {
        $basliklar[] = 'Cookie: ' . implode('; ', $cerezler);
    }
    $govde = '';
    if (array_key_exists('govde', $s)) {
        $govde = (string)json_encode($s['govde']);
        $basliklar[] = 'Content-Type: application/json';
    }
    $ctx = stream_context_create(['http' => ['method' => $yontem, 'header' => implode("\r\n", $basliklar), 'content' => $govde,
        'ignore_errors' => true, 'timeout' => 20, 'follow_location' => 0]]);
    $metin = (string)file_get_contents("http://127.0.0.1:$port$yol", false, $ctx);
    $kod = 0;
    $yeni = [];
    foreach ($http_response_header as $h) {
        if (preg_match('#^HTTP/\S+ (\d+)#', $h, $m)) {
            $kod = (int)$m[1];
        }
        if (stripos($h, 'Set-Cookie:') === 0) {
            $c = trim(substr($h, 11));
            [$ad, $deger] = explode('=', explode(';', $c)[0], 2);
            $yeni[$ad] = ['deger' => urldecode($deger), 'tam' => $c];
        }
    }
    return ['kod' => $kod, 'json' => json_decode($metin, true), 'metin' => $metin, 'cerezler' => $yeni];
}

function dbOku(): array
{
    global $kok;
    return json_decode((string)file_get_contents("$kok/db.json"), true);
}

function dbYaz(callable $f): void
{
    global $kok;
    $db = dbOku();
    $f($db);
    file_put_contents("$kok/db.json", json_encode($db));
}

function subBul(string $sub): ?int
{
    foreach (dbOku()['meta'] as $id => $m) {
        if (($m['and_giris_sub'] ?? null) === $sub) {
            return (int)$id;
        }
    }
    return null;
}

function siteSub(string $tohumHex): string
{
    return b64u(acikAnahtar(siteTohumu(hex2bin($tohumHex), 'ornek.com')));
}

$UC = '/wp-json/and-giris/v1/';
$baslat = function (string $adres = '', array $cerezler = []) use ($UC): array {
    $r = iste('POST', $adres !== '' ? $adres : $UC . 'baslat', ['govde' => new stdClass(), 'cerezler' => $cerezler]);
    esit(200, $r['kod'], 'baslat: ' . $r['metin']);
    return [$r['json']['istek'] ?? [], $r['cerezler']['and_giris'] ?? ['deger' => '', 'tam' => ''], $r['json']];
};
$belge = function (array $istek, string $kanal, string $tohum = '', string $ad = 'Umut') use ($TOHUM, $PEER): string {
    return belgeUretTest($tohum !== '' ? $tohum : $TOHUM, $PEER, $ad, $istek, $kanal, ['ad' => true], time());
};

try {
    // Yerel köprü: ilk kez gelen ziyaretçiye hesap açılır, oturum çerezi verilir.
    [$istek, $cerez, $j] = $baslat();
    esit(true, strpos($cerez['tam'], 'path=/wp-json/and-giris/v1/') !== false, 'çerez yolu REST önekidir: ' . $cerez['tam']);
    esit(['https://ornek.com/wp-json/and-giris/v1/kesif', 'ornek.com/wp-json/and-giris/v1'], [$j['kesif'] ?? null, $j['kesif_yolu'] ?? null], 'baslat keşif');
    $r = iste('POST', $UC . 'dogrula', ['govde' => ['belge' => $belge($istek, 'yerel')], 'cerezler' => ['and_giris' => $cerez['deger']]]);
    esit(200, $r['kod'], 'dogrula: ' . $r['metin']);
    $id = subBul(siteSub($TOHUM));
    esit('umut', $id ? dbOku()['kullanicilar'][(string)$id]['user_login'] : null, 'yeni hesap açıldı');
    esit(sahte_cerez_degeri((int)$id), $r['cerezler']['wordpress_logged_in_sahte']['deger'] ?? null, 'WordPress oturum çerezi');
    $sayi = count(dbOku()['kullanicilar']);

    // and:// / kod yolu: aynı kişi yeniden gelir, aynı hesaba girer.
    [$istek, $cerez] = $baslat();
    $r = iste('GET', $UC . 'istek?kod=' . urlencode($istek['kod']));
    esit($istek['id'], $r['json']['istek']['id'] ?? null, 'istek?kod: ' . $r['metin']);
    esit(200, iste('POST', $UC . 'yanit', ['govde' => ['belge' => $belge($istek, 'baglanti')]])['kod'], 'yanit');
    $r = iste('GET', $UC . 'durum?id=' . $istek['id'], ['cerezler' => ['and_giris' => $cerez['deger']]]);
    esit('tamam', $r['json']['durum'] ?? null, 'durum: ' . $r['metin']);
    esit(sahte_cerez_degeri((int)$id), $r['cerezler']['wordpress_logged_in_sahte']['deger'] ?? null, 'aynı hesaba giriş');
    esit($sayi, count(dbOku()['kullanicilar']), 'ikinci girişte hesap açılmaz');

    // Kayıt kapalı: yeni kişi reddedilir, ileti ziyaretçiye gider.
    dbYaz(function (array &$db) { $db['secenekler']['users_can_register'] = '0'; });
    $tohum2 = bin2hex(random_bytes(32));
    [$istek, $cerez] = $baslat();
    $r = iste('POST', $UC . 'dogrula', ['govde' => ['belge' => $belge($istek, 'yerel', $tohum2, 'Umut')], 'cerezler' => ['and_giris' => $cerez['deger']]]);
    esit([403, 'site'], [$r['kod'], $r['json']['hata'] ?? null], 'kayıt kapalı: ' . $r['metin']);
    esit(true, strpos((string)($r['json']['ileti'] ?? ''), 'New accounts cannot be created') === 0, 'kayıt kapalı iletisi');
    esit(false, isset($r['cerezler']['wordpress_logged_in_sahte']), 'kayıt kapalıyken oturum yok');
    esit($sayi, count(dbOku()['kullanicilar']), 'kayıt kapalıyken hesap yok');

    // Profilden bağlama: oturum + nonce ister; yeni hesap açmaz, var olana bağlar.
    dbYaz(function (array &$db) { $db['kullanicilar']['50'] = ['ID' => 50, 'user_login' => 'yazar', 'user_email' => 'y@ornek.com', 'display_name' => 'Yazar', 'role' => 'author']; });
    $oturum = ['wordpress_logged_in_sahte' => sahte_cerez_degeri(50)];
    wp_set_current_user(50);
    $nonce = wp_create_nonce('wp_rest');
    wp_set_current_user(0);
    esit(401, iste('POST', $UC . 'bagla?u=baslat', ['govde' => new stdClass(), 'cerezler' => $oturum])['kod'], 'nonce olmadan bağlama yok');
    esit(401, iste('POST', $UC . 'bagla?_wpnonce=' . $nonce . '&u=baslat', ['govde' => new stdClass()])['kod'], 'oturum olmadan bağlama yok');
    esit(404, iste('GET', $UC . 'bagla?_wpnonce=' . $nonce . '&u=istek', ['cerezler' => $oturum])['kod'], 'bağla yalnızca sayfa uçları');
    [$istek, $cerez] = $baslat($UC . 'bagla?_wpnonce=' . $nonce . '&u=baslat', $oturum);
    $r = iste('POST', $UC . 'bagla?_wpnonce=' . $nonce . '&u=dogrula', ['govde' => ['belge' => $belge($istek, 'yerel', $tohum2)],
        'cerezler' => $oturum + ['and_giris' => $cerez['deger']]]);
    esit(200, $r['kod'], 'bağlama: ' . $r['metin']);
    esit(50, subBul(siteSub($tohum2)), 'AND hesaba bağlandı');
    esit($sayi + 1, count(dbOku()['kullanicilar']), 'bağlamada hesap açılmaz');
    [$istek, $cerez] = $baslat();
    $r = iste('POST', $UC . 'dogrula', ['govde' => ['belge' => $belge($istek, 'yerel', $tohum2)], 'cerezler' => ['and_giris' => $cerez['deger']]]);
    esit(sahte_cerez_degeri(50), $r['cerezler']['wordpress_logged_in_sahte']['deger'] ?? null, 'bağlanan AND ile giriş');

    // Keşif: REST, .well-known ve düz bağlantılar.
    $kesif = ['surum' => 1, 'ad' => 'Kitap Evi', 'istek_adresi' => 'https://ornek.com/wp-json/and-giris/v1/istek', 'yanit_adresi' => 'https://ornek.com/wp-json/and-giris/v1/yanit'];
    esit($kesif, iste('GET', $UC . 'kesif')['json'], 'REST keşif');
    esit($kesif, iste('GET', '/.well-known/and-giris.json')['json'], '.well-known keşif');
    dbYaz(function (array &$db) { $db['secenekler']['permalink_structure'] = ''; });
    $duz = ['surum' => 1, 'ad' => 'Kitap Evi', 'istek_adresi' => 'https://ornek.com/?rest_route=/and-giris/v1/istek', 'yanit_adresi' => 'https://ornek.com/?rest_route=/and-giris/v1/yanit'];
    esit($duz, iste('GET', '/?rest_route=/and-giris/v1/kesif')['json'], 'düz bağlantılarda REST keşif');
    esit($duz, iste('GET', '/index.php?u=kesif')['json'], 'düz bağlantılarda kodla giriş adresi (index.php?u=kesif)');
    [, $cerez, $j] = $baslat('/?rest_route=/and-giris/v1/baslat');
    esit(true, strpos($cerez['tam'], 'path=/;') !== false || substr($cerez['tam'], -7) === 'path=/', 'düz bağlantılarda çerez yolu /: ' . $cerez['tam']);
    esit('ornek.com/index.php', $j['kesif_yolu'] ?? null, 'düz bağlantılarda kodla giriş adresi');
    esit(404, iste('GET', '/?u=baska')['kod'], 'başka u değerleri WordPress\'e kalır');

    // Giriş sayfası.
    esit(true, strpos(iste('GET', '/wp-login.php')['metin'], 'data-and-giris') !== false, 'giriş sayfasında düğme');
} finally {
    proc_terminate($sunucu);
    if ($hatalar) {
        fwrite(STDERR, "sunucu günlüğü:\n" . @file_get_contents("$kok/sunucu.log"));
    }
}

if ($hatalar) {
    fwrite(STDERR, "$hatalar / $sayac denetim başarısız\n");
    exit(1);
}
echo "TAMAM ($sayac denetim, PHP " . PHP_VERSION . ")\n";
