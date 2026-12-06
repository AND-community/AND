<?php
/**
 * Plugin Name:       AND ile Giriş
 * Plugin URI:        https://and-community.github.io/
 * Description:       Sign up and sign in with AND: no password, no e-mail. Each site gets its own identity, and nothing is shared without the visitor's approval.
 * Version:           1.0.0
 * Requires at least: 6.5
 * Requires PHP:      7.4
 * Author:            AND Community
 * Author URI:        https://github.com/AND-community
 * License:           MIT
 * License URI:       https://opensource.org/licenses/MIT
 * Text Domain:       and-giris
 * Domain Path:       /languages
 *
 * Protokol: https://github.com/AND-community/AND/blob/main/giris/PROTOKOL.md
 */

if (!defined('ABSPATH')) {
    exit;
}

const AND_GIRIS_SURUM = '1.0.0';
const AND_GIRIS_SECENEK = 'and_giris';
const AND_GIRIS_META = 'and_giris_sub';
const AND_GIRIS_META_AND = 'and_giris_and_kimligi';
const AND_GIRIS_UCLAR = 'kesif|baslat|istek|yanit|durum|dogrula|saglik';

require_once __DIR__ . '/lib/and-giris.php';

// ── Ayarlar ──

/** Ayar formundan (ya da veritabanından) gelen değeri bilinen değerlere indirger. */
function and_giris_ayar_temizle($girdi): array
{
    $g = is_array($girdi) ? $girdi : [];
    return [
        'and_kimligi' => !empty($g['and_kimligi']),
        'tema' => ($g['tema'] ?? '') === 'acik' ? 'acik' : 'koyu',
        'yalniz_yerel' => !empty($g['yalniz_yerel']),
        'yeni_kayit' => in_array($g['yeni_kayit'] ?? '', ['evet', 'hayir'], true) ? $g['yeni_kayit'] : 'wp',
    ];
}

function and_giris_ayarlar(): array
{
    return and_giris_ayar_temizle(get_option(AND_GIRIS_SECENEK, []));
}

/** Sitenin kökeni: şema://ad[:kapı] (home_url'den). */
function and_giris_koken(): string
{
    $u = parse_url(home_url('/'));
    return strtolower(($u['scheme'] ?? 'https') . '://' . ($u['host'] ?? '')) . (isset($u['port']) ? ':' . $u['port'] : '');
}

/** Ana sayfanın yolu ('' ya da /blog). */
function and_giris_ana_yol(): string
{
    return rtrim((string)parse_url(home_url('/'), PHP_URL_PATH), '/');
}

/** REST uçlarının kökene göre yol kalıbı: /wp-json/and-giris/v1/{uc} ya da /?rest_route=/and-giris/v1/{uc}. */
function and_giris_uc_kalibi(): string
{
    $u = parse_url(rest_url('and-giris/v1/'));
    return ($u['path'] ?? '/') . (isset($u['query']) ? '?' . $u['query'] : '') . '{uc}';
}

function and_giris_depo(): string
{
    if (defined('AND_GIRIS_DEPO')) {
        return (string)AND_GIRIS_DEPO;
    }
    return get_temp_dir() . 'and-giris-' . substr(hash_hmac('sha256', home_url('/'), wp_salt('auth')), 0, 16);
}

/** Site /.well-known/and-giris.json'u sunabildi mi (son denetimin sonucu)? */
function and_giris_well_known(): bool
{
    $d = get_option('and_giris_well_known');
    return is_array($d) && !empty($d['tamam']) && ($d['adres'] ?? '') === home_url('/');
}

/**
 * /.well-known/and-giris.json'un bu siteye ulaşıp ulaşmadığını dener (yalnızca
 * site alan adının kökündeyse ve kalıcı bağlantılar açıksa). Ulaşıyorsa
 * ziyaretçi "Kodla giriş"e yalnızca alan adını yazar.
 */
function and_giris_well_known_denetle(): bool
{
    $tamam = false;
    if (and_giris_ana_yol() === '' && get_option('permalink_structure')) {
        $r = wp_remote_get(home_url('/.well-known/and-giris.json'), ['timeout' => 5, 'redirection' => 0]);
        $j = is_wp_error($r) ? null : json_decode((string)wp_remote_retrieve_body($r), true);
        $tamam = (int)wp_remote_retrieve_response_code($r) === 200 && is_array($j)
            && ($j['istek_adresi'] ?? '') === and_giris_koken() . str_replace('{uc}', 'istek', and_giris_uc_kalibi());
    }
    update_option('and_giris_well_known', ['tamam' => $tamam, 'adres' => home_url('/'), 'zaman' => time()], false);
    return $tamam;
}

/** Kütüphaneyi bu sitenin ayarlarıyla kurar. Başarıda null, yoksa hatanın ayrıntısı. */
function and_giris_kur(): ?string
{
    $a = and_giris_ayarlar();
    $koken = and_giris_koken();
    $host = (string)parse_url($koken, PHP_URL_HOST);
    try {
        AndGiris::ayarla([
            'koken' => $koken,
            'ad' => wp_specialchars_decode((string)get_bloginfo('name'), ENT_QUOTES),
            'istenenler' => $a['and_kimligi'] ? ['ad', 'and_kimligi'] : ['ad'],
            'yalniz_yerel' => $a['yalniz_yerel'],
            'gelistirici' => in_array($host, ['localhost', '127.0.0.1', '[::1]'], true),
            'depo_klasoru' => and_giris_depo(),
            'js' => plugins_url('lib/and-giris.js', __FILE__),
            'uc_adresi' => and_giris_uc_kalibi(),
            'kesif_yolu' => get_option('permalink_structure') ? '' : (string)preg_replace('#^https?://#', '', home_url('/index.php')),
            'well_known' => and_giris_well_known(),
            'giris_yapildi' => 'and_giris_giris_yapildi',
        ]);
    } catch (InvalidArgumentException $e) {
        return $e->getMessage();
    }
    return null;
}

// ── Kullanıcılar ──

function and_giris_kayit_acik(): bool
{
    $k = and_giris_ayarlar()['yeni_kayit'];
    return $k === 'evet' || ($k === 'wp' && (bool)get_option('users_can_register'));
}

/** Kişiyi AND kimliğiyle (sub) bulur. */
function and_giris_sahibi(string $sub): int
{
    $bul = get_users(['meta_key' => AND_GIRIS_META, 'meta_value' => $sub, 'number' => 1, 'fields' => 'ids']);
    return $bul ? (int)$bul[0] : 0;
}

/** Görünen addan kullanıcı adı: Latin harfler ve rakamlar, çakışmada -2, -3 … */
function and_giris_kullanici_adi(string $ad, string $sub): string
{
    $taban = strtolower(trim((string)preg_replace('/[^A-Za-z0-9]+/', '-', remove_accents($ad)), '-'));
    $taban = rtrim(substr($taban, 0, 50), '-');
    if ($taban === '') {
        $taban = 'and-' . strtolower(substr((string)preg_replace('/[^A-Za-z0-9]/', '', $sub), 0, 8));
    }
    $kadi = $taban;
    for ($i = 2; username_exists($kadi); $i++) {
        $kadi = $taban . '-' . $i;
    }
    return $kadi;
}

function and_giris_kimlik_yaz(int $id, array $kul): void
{
    if (!empty($kul['and_kimligi'])) {
        update_user_meta($id, AND_GIRIS_META_AND, (string)$kul['and_kimligi']);
    }
}

/** AND'ın doğruladığı kişinin hesabı: varsa bulunur, yoksa (kayıt açıksa) açılır. */
function and_giris_kullanici(array $kul): int
{
    $sub = (string)$kul['kimlik'];
    $id = and_giris_sahibi($sub);
    if ($id) {
        and_giris_kimlik_yaz($id, $kul);
        return $id;
    }
    if (!and_giris_kayit_acik()) {
        throw new RuntimeException(__('New accounts cannot be created with AND on this site. If you already have an account, sign in with your password and link AND on your profile page.', 'and-giris'));
    }
    $ad = trim((string)($kul['ad'] ?? ''));
    $kadi = and_giris_kullanici_adi($ad, $sub);
    $id = wp_insert_user([
        'user_login' => $kadi,
        'user_pass' => wp_generate_password(32, true, true),
        'user_email' => '',
        'display_name' => $ad !== '' ? $ad : $kadi,
        'nickname' => $ad !== '' ? $ad : $kadi,
    ]);
    if (is_wp_error($id)) {
        throw new RuntimeException($id->get_error_message());
    }
    update_user_meta((int)$id, AND_GIRIS_META, $sub);
    and_giris_kimlik_yaz((int)$id, $kul);
    return (int)$id;
}

/** AND kimliğini var olan bir hesaba bağlar (profil sayfasından). */
function and_giris_bagla(int $id, array $kul): void
{
    $sub = (string)$kul['kimlik'];
    $sahip = and_giris_sahibi($sub);
    if ($sahip && $sahip !== $id) {
        throw new RuntimeException(__('This AND identity is already linked to another account on this site.', 'and-giris'));
    }
    update_user_meta($id, AND_GIRIS_META, $sub);
    and_giris_kimlik_yaz($id, $kul);
}

function and_giris_oturum_ac(int $id): void
{
    $u = get_user_by('id', $id);
    if (!$u) {
        throw new RuntimeException(__('This account no longer exists.', 'and-giris'));
    }
    // Hesabı engelleyen eklentiler (onay bekleyen, yasaklı…) parolalı girişte
    // olduğu gibi burada da söz sahibidir.
    $denetim = apply_filters('wp_authenticate_user', $u, '');
    if (is_wp_error($denetim)) {
        throw new RuntimeException(trim(strip_tags($denetim->get_error_message())));
    }
    wp_set_current_user($id);
    wp_set_auth_cookie($id, false);
    do_action('wp_login', $u->user_login, $u);
}

/** Kütüphanenin giriş geri çağrısı: belge doğrulandıktan sonra çalışır. */
function and_giris_giris_yapildi(array $kul): void
{
    if (($GLOBALS['and_giris_kip'] ?? 'giris') === 'bagla') {
        $id = get_current_user_id();
        if (!$id) {
            throw new RuntimeException(__('Sign in to WordPress first.', 'and-giris'));
        }
        and_giris_bagla($id, $kul);
        return;
    }
    and_giris_oturum_ac(and_giris_kullanici($kul));
}

// ── Uç noktalar ──

function and_giris_rest_kaydet(): void
{
    register_rest_route('and-giris/v1', '/(?P<uc>' . AND_GIRIS_UCLAR . ')', [
        'methods' => ['GET', 'POST'],
        'callback' => 'and_giris_rest',
        'permission_callback' => '__return_true',
    ]);
    // Profilden bağlama: oturum ve REST nonce'u ister (?_wpnonce=…&u=baslat|durum|dogrula).
    register_rest_route('and-giris/v1', '/bagla', [
        'methods' => ['GET', 'POST'],
        'callback' => 'and_giris_rest_bagla',
        'permission_callback' => 'is_user_logged_in',
    ]);
}

function and_giris_rest($istek)
{
    return and_giris_uc((string)$istek['uc'], 'giris');
}

function and_giris_rest_bagla($istek)
{
    $u = (string)$istek->get_param('u');
    if (!in_array($u, ['baslat', 'durum', 'dogrula'], true)) {
        return new WP_Error('and_giris_uc', 'not found', ['status' => 404]);
    }
    return and_giris_uc($u, 'bagla');
}

/** Uç noktayı kütüphaneye işletir; yanıtı kütüphane yazar ve istek burada biter. */
function and_giris_uc(string $uc, string $kip)
{
    if (and_giris_kur() !== null) {
        return new WP_Error('and_giris_ayar', __('Sign-in with AND is not active on this site.', 'and-giris'), ['status' => 503]);
    }
    $GLOBALS['and_giris_kip'] = $kip;
    AndGiris::isle($uc);
    exit;
}

/**
 * Keşif belgesini REST dışındaki iki adreste de sunar: /.well-known/and-giris.json
 * (site alan adının kökündeyse) ve düz bağlantılarda index.php?u=kesif (ziyaretçinin
 * "Kodla giriş"e yazdığı adres).
 */
function and_giris_on_yakala(): void
{
    $yontem = (string)($_SERVER['REQUEST_METHOD'] ?? 'GET');
    if ($yontem !== 'GET' && $yontem !== 'HEAD') {
        return;
    }
    $yol = (string)parse_url((string)($_SERVER['REQUEST_URI'] ?? ''), PHP_URL_PATH);
    $wk = $yol === '/.well-known/and-giris.json' && and_giris_ana_yol() === '';
    $duz = ($_GET['u'] ?? null) === 'kesif' && !get_option('permalink_structure');
    if ((!$wk && !$duz) || and_giris_kur() !== null) {
        return;
    }
    AndGiris::isle('kesif');
    exit;
}

// ── Düğmeler ──

/** Düğme HTML'i (betik sayfanın sonuna eklenir). Site kurulamıyorsa boş. */
function and_giris_dugme_html(string $metin, string $sonra, string $adres = ''): string
{
    if (and_giris_kur() !== null) {
        return '';
    }
    wp_enqueue_script('and-giris', plugins_url('lib/and-giris.js', __FILE__), [], AND_GIRIS_SURUM, ['strategy' => 'defer', 'in_footer' => true]);
    $adres = $adres !== '' ? $adres : substr(and_giris_uc_kalibi(), 0, -4);
    return '<div class="and-giris-dugme" data-and-giris data-adres="' . esc_attr($adres) . '" data-metin="' . esc_attr($metin)
        . '" data-sonra="' . esc_attr($sonra) . '" data-tema="' . esc_attr(and_giris_ayarlar()['tema']) . '"></div>';
}

function and_giris_form_dugmesi(string $metin, string $sonra): void
{
    $d = and_giris_dugme_html($metin, $sonra);
    if ($d === '') {
        return;
    }
    echo '<div class="and-giris-form" style="margin:0 0 16px;text-align:center"><p style="margin:0 0 8px;color:#646970">'
        . esc_html__('or', 'and-giris') . '</p>' . $d . '</div>';
}

function and_giris_giris_formu(): void
{
    $sonra = admin_url();
    if (isset($_REQUEST['redirect_to']) && is_string($_REQUEST['redirect_to'])) {
        $sonra = wp_validate_redirect(wp_unslash($_REQUEST['redirect_to']), admin_url());
    }
    and_giris_form_dugmesi('giris', $sonra);
}

function and_giris_kayit_formu(): void
{
    and_giris_form_dugmesi('kaydol', admin_url());
}

/** [and_giris metin="giris|kaydol" sonra="/hesabim"] — giriş yapmamış ziyaretçiye düğme. */
function and_giris_kisa_kod($oz): string
{
    if (is_user_logged_in()) {
        return '';
    }
    $oz = shortcode_atts(['metin' => 'giris', 'sonra' => ''], $oz, 'and_giris');
    $metin = $oz['metin'] === 'kaydol' ? 'kaydol' : 'giris';
    $sonra = (string)$oz['sonra'] !== '' ? wp_validate_redirect((string)$oz['sonra'], home_url('/')) : (string)add_query_arg([]);
    return and_giris_dugme_html($metin, $sonra);
}

// ── Profil ──

function and_giris_profil($kul): void
{
    $id = (int)$kul->ID;
    $bagli = (string)get_user_meta($id, AND_GIRIS_META, true) !== '';
    echo '<h2>' . esc_html__('Sign in with AND', 'and-giris') . '</h2><table class="form-table" role="presentation"><tr><th>'
        . esc_html__('Status', 'and-giris') . '</th><td>';
    if ($bagli) {
        echo '<p>' . esc_html__('This account is linked to AND and can sign in with it.', 'and-giris') . '</p>';
        if ((string)$kul->user_email !== '') {
            echo '<label><input type="checkbox" name="and_giris_bagi_kaldir" value="1"> '
                . esc_html__('Unlink AND (afterwards this account signs in with its password only)', 'and-giris') . '</label>';
        } else {
            echo '<p class="description">' . esc_html__('To unlink AND, first add an e-mail address so the account can still be recovered.', 'and-giris') . '</p>';
        }
    } elseif ($id === get_current_user_id()) {
        $adres = rest_url('and-giris/v1/bagla');
        $adres .= (strpos($adres, '?') === false ? '?' : '&') . '_wpnonce=' . wp_create_nonce('wp_rest') . '&u=';
        echo and_giris_dugme_html('bagla', admin_url('profile.php'), $adres);
        echo '<p class="description">' . esc_html__('Link AND to this account to sign in with AND instead of your password.', 'and-giris') . '</p>';
    } else {
        echo '<p>' . esc_html__('Not linked to AND.', 'and-giris') . '</p>';
    }
    echo '</td></tr></table>';
}

/** Profil kaydedilirken "bağı kaldır" (WordPress formun nonce'unu önceden denetler). */
function and_giris_profil_kaydet($id): void
{
    $id = (int)$id;
    if (empty($_POST['and_giris_bagi_kaldir']) || !current_user_can('edit_user', $id)) {
        return;
    }
    $u = get_userdata($id);
    if (!$u || (string)$u->user_email === '') {
        return;
    }
    delete_user_meta($id, AND_GIRIS_META);
    delete_user_meta($id, AND_GIRIS_META_AND);
}

// ── Yönetim ──

function and_giris_menu(): void
{
    add_options_page(__('Sign in with AND', 'and-giris'), __('Sign in with AND', 'and-giris'), 'manage_options', 'and-giris', 'and_giris_ayar_sayfasi');
}

function and_giris_ayar_kaydi(): void
{
    register_setting('and_giris', AND_GIRIS_SECENEK, ['type' => 'array', 'sanitize_callback' => 'and_giris_ayar_temizle', 'default' => []]);
}

function and_giris_ayar_baglantisi(array $b): array
{
    array_unshift($b, '<a href="' . esc_url(admin_url('options-general.php?page=and-giris')) . '">' . esc_html__('Settings', 'and-giris') . '</a>');
    return $b;
}

function and_giris_https_uyarisi(): string
{
    return esc_html__('Sign-in with AND is not active: the site address must start with https:// (Settings › General). http://localhost works for testing.', 'and-giris');
}

function and_giris_yonetim_uyarisi(): void
{
    if (($GLOBALS['pagenow'] ?? '') !== 'plugins.php' || !current_user_can('manage_options') || and_giris_kur() === null) {
        return;
    }
    echo '<div class="notice notice-warning"><p>' . and_giris_https_uyarisi() . '</p></div>';
}

function and_giris_ayar_sayfasi(): void
{
    if (!current_user_can('manage_options')) {
        return;
    }
    $wk = get_option('and_giris_well_known');
    if (!is_array($wk) || ($wk['adres'] ?? '') !== home_url('/') || (int)($wk['zaman'] ?? 0) < time() - HOUR_IN_SECONDS || isset($_GET['settings-updated'])) {
        and_giris_well_known_denetle();
    }
    $hata = and_giris_kur();
    $a = and_giris_ayarlar();
    $ad = AND_GIRIS_SECENEK;
    echo '<div class="wrap"><h1>' . esc_html__('Sign in with AND', 'and-giris') . '</h1>';
    echo '<p>' . esc_html__('Visitors sign up and sign in with AND: no password and no e-mail. Each site gets its own identity for them, and nothing is shared without their approval.', 'and-giris') . '</p>';
    echo '<p>' . esc_html__('The button appears on the login and registration pages. To show it anywhere else, use this shortcode:', 'and-giris') . ' <code>[and_giris]</code></p>';
    if ($hata !== null) {
        echo '<div class="notice notice-warning inline"><p>' . and_giris_https_uyarisi() . '</p><p><code>' . esc_html($hata) . '</code></p></div>';
    } else {
        echo '<h2>' . esc_html__('Address for signing in with a code', 'and-giris') . '</h2><p><code>' . esc_html(AndGiris::kesifBilgisi()['kesif_yolu']) . '</code></p>';
        echo '<p class="description">' . esc_html__('Visitors on another device type this address and the code shown on the page into AND. The page shows it too.', 'and-giris') . '</p>';
    }
    echo '<form method="post" action="options.php">';
    settings_fields('and_giris');
    echo '<table class="form-table" role="presentation">';
    echo '<tr><th scope="row">' . esc_html__('Shared information', 'and-giris') . '</th><td><p>' . esc_html__('AND always offers the visitor\'s display name; the visitor can decline.', 'and-giris') . '</p>'
        . '<label><input type="checkbox" name="' . $ad . '[and_kimligi]" value="1"' . checked($a['and_kimligi'], true, false) . '> '
        . esc_html__('Also ask for the visitor\'s AND identity (the same on every site; ask only if you need it)', 'and-giris') . '</label></td></tr>';
    echo '<tr><th scope="row">' . esc_html__('Button style', 'and-giris') . '</th><td>'
        . '<label><input type="radio" name="' . $ad . '[tema]" value="koyu"' . checked($a['tema'], 'koyu', false) . '> ' . esc_html__('Dark', 'and-giris') . '</label><br>'
        . '<label><input type="radio" name="' . $ad . '[tema]" value="acik"' . checked($a['tema'], 'acik', false) . '> ' . esc_html__('Light', 'and-giris') . '</label></td></tr>';
    echo '<tr><th scope="row">' . esc_html__('Connection', 'and-giris') . '</th><td><label><input type="checkbox" name="' . $ad . '[yalniz_yerel]" value="1"' . checked($a['yalniz_yerel'], true, false) . '> '
        . esc_html__('Accept only AND running on the same computer as the browser (safer; visitors cannot use a code or another device)', 'and-giris') . '</label></td></tr>';
    $wp = get_option('users_can_register') ? __('currently on', 'and-giris') : __('currently off', 'and-giris');
    echo '<tr><th scope="row">' . esc_html__('New accounts', 'and-giris') . '</th><td><select name="' . $ad . '[yeni_kayit]">'
        . '<option value="wp"' . selected($a['yeni_kayit'], 'wp', false) . '>' . esc_html(sprintf(__('Follow “Anyone can register” (%s)', 'and-giris'), $wp)) . '</option>'
        . '<option value="evet"' . selected($a['yeni_kayit'], 'evet', false) . '>' . esc_html__('Always allow', 'and-giris') . '</option>'
        . '<option value="hayir"' . selected($a['yeni_kayit'], 'hayir', false) . '>' . esc_html__('Never: only accounts that linked AND on their profile', 'and-giris') . '</option>'
        . '</select><p class="description">' . esc_html__('New accounts get a username made from the display name and no e-mail address.', 'and-giris') . '</p></td></tr>';
    echo '</table>';
    submit_button();
    echo '</form></div>';
}

// ── Çeviriler ──

/** languages/ içindeki PHP çeviri dosyalarını yükler; es_MX gibi yerel ayarlar dilin dosyasını kullanır. */
function and_giris_dil(): void
{
    $dosyalar = ['tr' => 'tr_TR', 'de' => 'de_DE', 'es' => 'es_ES', 'fr' => 'fr_FR', 'ru' => 'ru_RU'];
    $yer = determine_locale();
    $dosya = $dosyalar[substr($yer, 0, 2)] ?? null;
    if ($dosya !== null) {
        load_textdomain('and-giris', __DIR__ . "/languages/and-giris-$dosya.mo", $yer);
    }
}

// ── Kancalar ──

add_action('init', 'and_giris_dil', 0);
add_action('init', 'and_giris_on_yakala', 0);
add_action('rest_api_init', 'and_giris_rest_kaydet');
add_action('login_form', 'and_giris_giris_formu');
add_action('register_form', 'and_giris_kayit_formu');
add_shortcode('and_giris', 'and_giris_kisa_kod');
add_action('show_user_profile', 'and_giris_profil');
add_action('edit_user_profile', 'and_giris_profil');
add_action('personal_options_update', 'and_giris_profil_kaydet');
add_action('edit_user_profile_update', 'and_giris_profil_kaydet');
add_action('admin_menu', 'and_giris_menu');
add_action('admin_init', 'and_giris_ayar_kaydi');
add_action('admin_notices', 'and_giris_yonetim_uyarisi');
add_filter('plugin_action_links_' . plugin_basename(__FILE__), 'and_giris_ayar_baglantisi');
