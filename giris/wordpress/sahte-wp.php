<?php
// sahte-wp.php — WordPress'in eklentinin kullandığı işlevlerinin küçük taklidi
// (yalnızca testler için; pakete girmez). Kullanıcılar, meta ve seçenekler
// $GLOBALS['sahte_db']'dedir; sahte_wp_baslat($kok) ile $kok/db.json'a yazılır,
// böylece yerleşik sunucudaki her istek aynı "veritabanını" görür.

declare(strict_types=1);

define('ABSPATH', __DIR__ . '/');
define('HOUR_IN_SECONDS', 3600);

$GLOBALS['sahte_wp'] = ['kancalar' => [], 'rotalar' => [], 'kisa_kodlar' => [], 'betikler' => [], 'ceviri' => [],
    'kullanici' => 0, 'cerezler' => [], 'uzak' => null, 'ayar_kayitlari' => [], 'sayfalar' => []];
$GLOBALS['sahte_ayar'] = ['home' => 'https://ornek.com', 'locale' => 'en_US', 'gecici' => sys_get_temp_dir()];
$GLOBALS['sahte_db'] = null;
$GLOBALS['sahte_db_dosyasi'] = null;

function sahte_db_bos(): array
{
    return ['secenekler' => ['permalink_structure' => '/%postname%/', 'users_can_register' => '0', 'default_role' => 'subscriber',
        'blogname' => 'Kitap Evi'], 'kullanicilar' => [], 'meta' => [], 'sonraki' => 1];
}

function &sahte_db(): array
{
    if ($GLOBALS['sahte_db'] === null) {
        $f = $GLOBALS['sahte_db_dosyasi'];
        $GLOBALS['sahte_db'] = ($f && is_file($f)) ? json_decode((string)file_get_contents($f), true) : sahte_db_bos();
    }
    return $GLOBALS['sahte_db'];
}

function sahte_db_kaydet(): void
{
    if ($GLOBALS['sahte_db_dosyasi'] && $GLOBALS['sahte_db'] !== null) {
        file_put_contents($GLOBALS['sahte_db_dosyasi'], json_encode($GLOBALS['sahte_db'], JSON_UNESCAPED_UNICODE | JSON_PRETTY_PRINT), LOCK_EX);
    }
}

/** Sunucu kipi: $kok/db.json ve $kok/ayar.json kullanılır. */
function sahte_wp_baslat(string $kok): void
{
    $GLOBALS['sahte_db_dosyasi'] = $kok . '/db.json';
    if (is_file($kok . '/ayar.json')) {
        $GLOBALS['sahte_ayar'] = array_merge($GLOBALS['sahte_ayar'], json_decode((string)file_get_contents($kok . '/ayar.json'), true));
    }
    $GLOBALS['sahte_db'] = null;
}

// ── Kancalar ──

function add_action(string $ad, $islev, int $oncelik = 10, int $argSayisi = 1): bool
{
    $GLOBALS['sahte_wp']['kancalar'][$ad][] = [$oncelik, count($GLOBALS['sahte_wp']['kancalar'][$ad] ?? []), $islev];
    return true;
}

function add_filter(string $ad, $islev, int $oncelik = 10, int $argSayisi = 1): bool
{
    return add_action($ad, $islev, $oncelik, $argSayisi);
}

function sahte_kancalar(string $ad): array
{
    $k = $GLOBALS['sahte_wp']['kancalar'][$ad] ?? [];
    usort($k, function ($a, $b) { return [$a[0], $a[1]] <=> [$b[0], $b[1]]; });
    return array_column($k, 2);
}

function do_action(string $ad, ...$arglar): void
{
    foreach (sahte_kancalar($ad) as $f) {
        $f(...$arglar);
    }
}

function apply_filters(string $ad, $deger, ...$arglar)
{
    foreach (sahte_kancalar($ad) as $f) {
        $deger = $f($deger, ...$arglar);
    }
    return $deger;
}

function __return_true(): bool { return true; }

function add_shortcode(string $ad, $islev): void { $GLOBALS['sahte_wp']['kisa_kodlar'][$ad] = $islev; }

function do_shortcode_sahte(string $ad, array $oz = []): string { return (string)$GLOBALS['sahte_wp']['kisa_kodlar'][$ad]($oz); }

function shortcode_atts(array $varsayilan, $oz, string $kisaKod = ''): array
{
    $oz = (array)$oz;
    $s = [];
    foreach ($varsayilan as $k => $v) {
        $s[$k] = array_key_exists($k, $oz) ? $oz[$k] : $v;
    }
    return $s;
}

// ── Seçenekler ──

function get_option(string $ad, $varsayilan = false)
{
    $db = &sahte_db();
    return array_key_exists($ad, $db['secenekler']) ? $db['secenekler'][$ad] : $varsayilan;
}

function update_option(string $ad, $deger, $otomatik = null): bool
{
    $db = &sahte_db();
    $db['secenekler'][$ad] = $deger;
    return true;
}

function delete_option(string $ad): bool
{
    $db = &sahte_db();
    unset($db['secenekler'][$ad]);
    return true;
}

function register_setting(string $grup, string $ad, array $s = []): void { $GLOBALS['sahte_wp']['ayar_kayitlari'][$ad] = $s; }

function add_options_page(string $baslik, string $menu, string $yetki, string $kisa, $islev): string
{
    $GLOBALS['sahte_wp']['sayfalar'][$kisa] = ['baslik' => $baslik, 'menu' => $menu, 'yetki' => $yetki, 'islev' => $islev];
    return 'settings_page_' . $kisa;
}

function settings_fields(string $grup): void { echo '<input type="hidden" name="option_page" value="' . esc_attr($grup) . '">'; }

function submit_button(): void { echo '<p class="submit"><input type="submit" class="button button-primary"></p>'; }

function checked($a, $b = true, bool $yaz = true): string
{
    $s = (string)$a === (string)$b ? ' checked="checked"' : '';
    if ($yaz) {
        echo $s;
    }
    return $s;
}

function selected($a, $b = true, bool $yaz = true): string
{
    $s = (string)$a === (string)$b ? ' selected="selected"' : '';
    if ($yaz) {
        echo $s;
    }
    return $s;
}

// ── Metin ──

function esc_html($s): string { return htmlspecialchars((string)$s, ENT_QUOTES, 'UTF-8'); }
function esc_attr($s): string { return htmlspecialchars((string)$s, ENT_QUOTES, 'UTF-8'); }
function esc_url($s): string { return htmlspecialchars((string)$s, ENT_QUOTES, 'UTF-8'); }
function __($m, string $alan = 'default'): string { return $GLOBALS['sahte_wp']['ceviri'][$alan][$m] ?? (string)$m; }
function esc_html__($m, string $alan = 'default'): string { return esc_html(__($m, $alan)); }
function esc_attr__($m, string $alan = 'default'): string { return esc_attr(__($m, $alan)); }
function esc_html_e($m, string $alan = 'default'): void { echo esc_html__($m, $alan); }
function wp_specialchars_decode($s, $q = ENT_NOQUOTES): string { return htmlspecialchars_decode((string)$s, ENT_QUOTES); }
function wp_unslash($s) { return is_string($s) ? stripslashes($s) : $s; }

function remove_accents(string $s): string
{
    return strtr($s, ['ç' => 'c', 'Ç' => 'C', 'ğ' => 'g', 'Ğ' => 'G', 'ı' => 'i', 'İ' => 'I', 'ö' => 'o', 'Ö' => 'O', 'ş' => 's', 'Ş' => 'S',
        'ü' => 'u', 'Ü' => 'U', 'é' => 'e', 'É' => 'E', 'è' => 'e', 'â' => 'a', 'ä' => 'a', 'ß' => 'ss']);
}

function determine_locale(): string { return $GLOBALS['sahte_ayar']['locale']; }

function load_textdomain(string $alan, string $mo, $yer = null): bool
{
    $php = substr($mo, 0, -3) . '.l10n.php';
    if (!is_file($php)) {
        return false;
    }
    $t = include $php;
    $GLOBALS['sahte_wp']['ceviri'][$alan] = array_merge($GLOBALS['sahte_wp']['ceviri'][$alan] ?? [], $t['messages']);
    return true;
}

function get_bloginfo(string $ne = ''): string { return $ne === 'name' ? (string)get_option('blogname') : ''; }

// ── Adresler ──

function home_url(string $yol = ''): string
{
    $h = rtrim($GLOBALS['sahte_ayar']['home'], '/');
    return $yol === '' ? $h : $h . '/' . ltrim($yol, '/');
}

function rest_url(string $yol = ''): string
{
    return get_option('permalink_structure') ? home_url('/wp-json/' . ltrim($yol, '/')) : home_url('/') . '?rest_route=/' . ltrim($yol, '/');
}

function plugins_url(string $yol = '', string $dosya = ''): string { return home_url('/wp-content/plugins/and-giris/' . ltrim($yol, '/')); }
function admin_url(string $yol = ''): string { return home_url('/wp-admin/' . ltrim($yol, '/')); }
function plugin_basename(string $dosya): string { return 'and-giris/' . basename($dosya); }
function is_ssl(): bool { return false; }
function add_query_arg(...$a): string { return (string)($_SERVER['REQUEST_URI'] ?? '/'); }

function wp_validate_redirect($yer, $varsayilan = ''): string
{
    $yer = (string)$yer;
    $host = parse_url($yer, PHP_URL_HOST);
    return ($host === null || $host === parse_url(home_url('/'), PHP_URL_HOST)) && $yer !== '' ? $yer : (string)$varsayilan;
}

function get_temp_dir(): string { return rtrim($GLOBALS['sahte_ayar']['gecici'], '/\\') . '/'; }
function wp_salt(string $s = 'auth'): string { return 'sahte-tuz-' . $s; }

function wp_enqueue_script(string $ad, string $kaynak = '', array $bag = [], $surum = false, $arg = []): void
{
    $GLOBALS['sahte_wp']['betikler'][$ad] = ['kaynak' => $kaynak, 'surum' => $surum, 'arg' => $arg];
}

// ── Uzak istek (sahte_wp['uzak'] = function ($adres) { return [kod, govde] | null }) ──

function wp_remote_get(string $adres, array $s = [])
{
    $f = $GLOBALS['sahte_wp']['uzak'];
    $r = $f ? $f($adres, $s) : null;
    return $r === null ? new WP_Error('http_request_failed', 'bağlanılamadı') : ['response' => ['code' => $r[0]], 'body' => $r[1]];
}

function wp_remote_retrieve_body($r): string { return is_array($r) ? (string)$r['body'] : ''; }
function wp_remote_retrieve_response_code($r) { return is_array($r) ? (int)$r['response']['code'] : ''; }

// ── Hatalar ──

class WP_Error
{
    public $kod;
    public $ileti;
    public $veri;

    public function __construct(string $kod = '', string $ileti = '', $veri = '')
    {
        $this->kod = $kod;
        $this->ileti = $ileti;
        $this->veri = $veri;
    }

    public function get_error_code(): string { return $this->kod; }
    public function get_error_message(): string { return $this->ileti; }
    public function get_error_data() { return $this->veri; }
}

function is_wp_error($x): bool { return $x instanceof WP_Error; }

// ── Kullanıcılar ──

class WP_User
{
    public $ID = 0;
    public $user_login = '';
    public $user_email = '';
    public $display_name = '';

    public function __construct(array $k = [])
    {
        foreach ($k as $a => $d) {
            if (property_exists($this, $a)) {
                $this->$a = $d;
            }
        }
    }
}

function sahte_kullanici_ekle(string $login, array $ek = []): int
{
    $db = &sahte_db();
    $id = $db['sonraki']++;
    $db['kullanicilar'][(string)$id] = array_merge(['ID' => $id, 'user_login' => $login, 'user_email' => '', 'display_name' => $login,
        'nickname' => $login, 'user_pass' => '', 'role' => (string)get_option('default_role')], $ek);
    return $id;
}

function username_exists(string $login)
{
    foreach (sahte_db()['kullanicilar'] as $k) {
        if (strcasecmp($k['user_login'], $login) === 0) {
            return (int)$k['ID'];
        }
    }
    return false;
}

function wp_insert_user(array $v)
{
    $login = (string)($v['user_login'] ?? '');
    if ($login === '' || preg_match('/[^a-z0-9 _.\-@]/i', $login)) {
        return new WP_Error('empty_user_login', 'Cannot create a user with an empty login name.');
    }
    if (strlen($login) > 60) {
        return new WP_Error('user_login_too_long', 'Username may not be longer than 60 characters.');
    }
    if (username_exists($login)) {
        return new WP_Error('existing_user_login', 'Sorry, that username already exists!');
    }
    unset($v['user_login']);
    return sahte_kullanici_ekle($login, $v);
}

function get_user_by(string $alan, $deger)
{
    $k = $alan === 'id' ? (sahte_db()['kullanicilar'][(string)(int)$deger] ?? null) : null;
    return $k ? new WP_User($k) : false;
}

function get_userdata($id) { return get_user_by('id', $id); }

function get_users(array $s = []): array
{
    $sonuc = [];
    foreach (sahte_db()['kullanicilar'] as $id => $k) {
        if (isset($s['meta_key']) && (string)(sahte_db()['meta'][$id][$s['meta_key']] ?? "\0") !== (string)$s['meta_value']) {
            continue;
        }
        $sonuc[] = ($s['fields'] ?? '') === 'ids' ? (string)$id : new WP_User($k);
    }
    return isset($s['number']) && $s['number'] > 0 ? array_slice($sonuc, 0, (int)$s['number']) : $sonuc;
}

function get_user_meta(int $id, string $anahtar = '', bool $tek = false)
{
    $d = sahte_db()['meta'][(string)$id][$anahtar] ?? null;
    return $tek ? ($d ?? '') : ($d === null ? [] : [$d]);
}

function update_user_meta(int $id, string $anahtar, $deger): bool
{
    $db = &sahte_db();
    $db['meta'][(string)$id][$anahtar] = $deger;
    return true;
}

function delete_user_meta(int $id, string $anahtar): bool
{
    $db = &sahte_db();
    unset($db['meta'][(string)$id][$anahtar]);
    return true;
}

function wp_generate_password(int $uzunluk = 12, bool $ozel = true, bool $cokOzel = false): string { return bin2hex(random_bytes(intdiv($uzunluk, 2))); }
function wp_set_current_user(int $id): void { $GLOBALS['sahte_wp']['kullanici'] = $id; }
function get_current_user_id(): int { return (int)$GLOBALS['sahte_wp']['kullanici']; }
function is_user_logged_in(): bool { return get_current_user_id() > 0; }

function current_user_can(string $yetki, ...$arg): bool
{
    $k = get_userdata(get_current_user_id());
    if (!$k) {
        return false;
    }
    $rol = sahte_db()['kullanicilar'][(string)$k->ID]['role'] ?? '';
    return $rol === 'administrator' || ($yetki === 'edit_user' && (int)($arg[0] ?? 0) === $k->ID);
}

function sahte_cerez_degeri(int $id): string { return $id . '|' . hash_hmac('sha256', (string)$id, 'sahte'); }

function wp_set_auth_cookie(int $id, bool $hatirla = false, $guvenli = ''): void
{
    $GLOBALS['sahte_wp']['cerezler'][] = $id;
    if (!headers_sent() && PHP_SAPI !== 'cli') {
        setcookie('wordpress_logged_in_sahte', sahte_cerez_degeri($id), ['path' => '/', 'httponly' => true]);
    }
}

function wp_create_nonce(string $eylem = '-1'): string { return substr(hash('sha256', $eylem . '|' . get_current_user_id() . '|sahte'), 0, 10); }

// ── REST ──

class WP_REST_Request implements ArrayAccess
{
    private $p;
    private $yontem;

    public function __construct(string $yontem, array $p)
    {
        $this->yontem = $yontem;
        $this->p = $p;
    }

    public function get_param(string $k) { return $this->p[$k] ?? null; }
    public function get_method(): string { return $this->yontem; }
    #[\ReturnTypeWillChange]
    public function offsetExists($k) { return isset($this->p[$k]); }
    #[\ReturnTypeWillChange]
    public function offsetGet($k) { return $this->p[$k] ?? null; }
    #[\ReturnTypeWillChange]
    public function offsetSet($k, $v) { $this->p[$k] = $v; }
    #[\ReturnTypeWillChange]
    public function offsetUnset($k) { unset($this->p[$k]); }
}

function register_rest_route(string $ad, string $rota, array $s): bool
{
    $GLOBALS['sahte_wp']['rotalar'][] = ['ad' => $ad, 'rota' => $rota] + $s;
    return true;
}

/** Yerleşik sunucu kipi: oturum çerezini okur; REST'te WordPress gibi nonce ister. */
function sahte_oturum(bool $rest): void
{
    $c = (string)($_COOKIE['wordpress_logged_in_sahte'] ?? '');
    $id = (int)explode('|', $c)[0];
    if ($id <= 0 || !hash_equals(sahte_cerez_degeri($id), $c)) {
        return;
    }
    wp_set_current_user($id);
    if ($rest) {
        $nonce = (string)($_REQUEST['_wpnonce'] ?? ($_SERVER['HTTP_X_WP_NONCE'] ?? ''));
        if (!hash_equals(wp_create_nonce('wp_rest'), $nonce)) {
            wp_set_current_user(0);
        }
    }
}

function sahte_json(int $kod, $v): void
{
    http_response_code($kod);
    header('Content-Type: application/json; charset=UTF-8');
    echo json_encode($v);
}

/** Yerleşik sunucu kipi: REST isteğini kayıtlı rotaya gönderir. */
function sahte_rest(string $yol): void
{
    do_action('rest_api_init');
    $yontem = (string)($_SERVER['REQUEST_METHOD'] ?? 'GET');
    foreach ($GLOBALS['sahte_wp']['rotalar'] as $r) {
        if (!preg_match('#^/' . preg_quote($r['ad'], '#') . $r['rota'] . '$#', $yol, $m)) {
            continue;
        }
        $yontemler = (array)$r['methods'];
        if (!in_array($yontem === 'HEAD' ? 'GET' : $yontem, $yontemler, true)) {
            sahte_json(404, ['code' => 'rest_no_route']);
            return;
        }
        $ist = new WP_REST_Request($yontem, array_merge($_GET, array_filter($m, 'is_string', ARRAY_FILTER_USE_KEY)));
        if (!$r['permission_callback']($ist)) {
            sahte_json(401, ['code' => 'rest_forbidden']);
            return;
        }
        $s = $r['callback']($ist);
        if ($s instanceof WP_Error) {
            sahte_json((int)($s->get_error_data()['status'] ?? 500), ['code' => $s->get_error_code(), 'message' => $s->get_error_message()]);
            return;
        }
        sahte_json(200, $s);
        return;
    }
    sahte_json(404, ['code' => 'rest_no_route']);
}
