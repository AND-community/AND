<?php
// test.php — PHP kütüphanesinin testleri: ortak vektörler (Go ile aynı sonuç) ve
// PHP'nin yerleşik sunucusunda giriş akışları. Çalıştır: php giris/php/test.php
// Başarıda "TAMAM" yazar ve 0 ile çıkar.

declare(strict_types=1);
require __DIR__ . '/and-giris.php';
require __DIR__ . '/test-yardimci.php';

$v = json_decode(file_get_contents(__DIR__ . '/../testdata/vektorler.json'), true);

// ── Vektörler ──

foreach ($v['uretim'] as $u) {
    esit($u['belge'], belgeUretTest($v['kimlik_tohumu_hex'], $v['peer_id'], $u['ad'], $u['istek'], $u['kanal'], $u['paylasim'], $u['simdi']), 'üretim ' . $u['ad']);
}
foreach ($v['alan_vektorleri'] as $a) {
    esit($a['sub'], b64u(acikAnahtar(siteTohumu(hex2bin($v['kimlik_tohumu_hex']), $a['alan']))), 'site kimliği ' . $a['alan']);
}
foreach ($v['belgeler'] as $b) {
    $sonuc = null;
    $kod = '';
    $be = $b['beklenen'];
    try {
        $sonuc = AndGiris::belgeDogrula($b['belge'], ['koken' => $be['koken'], 'alan' => $be['alan'], 'yalniz_yerel' => $be['yalniz_yerel'], 'zorunlu' => $be['zorunlu']], $b['istek'], $b['simdi']);
    } catch (AndGirisHatasi $e) {
        $kod = $e->kod;
        esit(true, in_array($e->kod, AndGiris::HATA_KODLARI, true), $b['ad'] . ': bilinen kod');
    }
    esit($b['hata'], $kod, $b['ad'] . ': hata kodu');
    $beklenenSonuc = $b['sonuc'] === null ? null : array_filter($b['sonuc'], function ($x) { return $x !== null && $x !== ''; });
    esit($beklenenSonuc, $sonuc, $b['ad'] . ': sonuç');
}
foreach ($v['peer_idler'] as $p) {
    $a = AndGiris::peerAnahtari($p['peer_id']);
    esit($p['acik_anahtar_hex'], $a === null ? null : bin2hex($a), 'peer ' . $p['peer_id']);
}
foreach ($v['kodlar'] as $k) {
    esit($k['normal'], AndGiris::kodNormalize($k['girdi']), 'kod ' . $k['girdi']);
}
esit(1, preg_match('/^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$/', AndGiris::kodUret()), 'kod biçimi');
esit('https://ornek.com', AndGiris::kokenNormalize('https://Ornek.com:443/', false), 'köken normalleştirme');
foreach (['http://ornek.com', 'https://ornek.com/yol', 'ornek.com'] as $kotu) {
    $atti = false;
    try { AndGiris::kokenNormalize($kotu, false); } catch (InvalidArgumentException $e) { $atti = true; }
    esit(true, $atti, 'kötü köken ' . $kotu);
}
esit('http://localhost:3000', AndGiris::kokenNormalize('http://localhost:3000', true), 'geliştirici kökeni');

// Yanlış ayar açık iletiyle reddedilir.
foreach ([
    [['koken' => 'http://ornek.com', 'giris_yapildi' => 'strlen'], 'https'],
    [['koken' => 'https://ornek.com', 'oturum' => false], 'giris_yapildi'],
    [['koken' => 'https://ornek.com', 'giris_yapildi' => 'yok-boyle-bir-islev'], 'giris_yapildi'],
    [['koken' => 'https://ornek.com', 'oturum_anahtari' => 'kisa'], 'oturum_anahtari'],
    [['koken' => 'https://ornek.com', 'alan' => 'baska.com', 'giris_yapildi' => 'strlen'], 'alan'],
    [['koken' => 'https://ornek.com', 'istenenler' => ['eposta'], 'giris_yapildi' => 'strlen'], 'eposta'],
] as [$ayar, $ileti]) {
    $mesaj = '';
    try { AndGiris::ayarla($ayar); } catch (InvalidArgumentException $e) { $mesaj = $e->getMessage(); }
    esit(true, strpos($mesaj, $ileti) !== false, "yanlış ayar ($ileti): $mesaj");
}

// Uç adresi kalıbı (WordPress REST gibi yol biçimli uçlar).
function dugmeHtml(): string
{
    ob_start();
    AndGiris::dugme();
    return (string)ob_get_clean();
}
AndGiris::ayarla(['koken' => 'https://ornek.com', 'giris_yapildi' => 'strlen', 'adres' => '/x/and-giris.php']);
esit(['https://ornek.com/x/and-giris.php?u=kesif', 'ornek.com/x/and-giris.php', '/x/and-giris.php'],
    array_values(AndGiris::kesifBilgisi()), 'varsayılan keşif');
esit(true, strpos(dugmeHtml(), 'data-adres="/x/and-giris.php?u="') !== false, 'varsayılan düğme adresi');
AndGiris::ayarla(['koken' => 'https://ornek.com', 'giris_yapildi' => 'strlen', 'ad' => 'Ö', 'uc_adresi' => '/blog/wp-json/and-giris/v1/{uc}', 'js' => '/j.js']);
esit(['https://ornek.com/blog/wp-json/and-giris/v1/kesif', 'ornek.com/blog/wp-json/and-giris/v1', '/blog/wp-json/and-giris/v1/'],
    array_values(AndGiris::kesifBilgisi()), 'yol biçimli keşif');
esit(['surum' => 1, 'ad' => 'Ö', 'istek_adresi' => 'https://ornek.com/blog/wp-json/and-giris/v1/istek', 'yanit_adresi' => 'https://ornek.com/blog/wp-json/and-giris/v1/yanit'],
    json_decode(AndGiris::kesifBelgesi(), true), 'yol biçimli keşif belgesi');
esit(true, strpos(dugmeHtml(), 'data-adres="/blog/wp-json/and-giris/v1/"') !== false, 'yol biçimli düğme adresi');
AndGiris::ayarla(['koken' => 'https://ornek.com', 'giris_yapildi' => 'strlen', 'uc_adresi' => '/?rest_route=/and-giris/v1/{uc}', 'kesif_yolu' => 'ornek.com/index.php']);
esit(['https://ornek.com/?rest_route=/and-giris/v1/kesif', 'ornek.com/index.php', '/'], array_values(AndGiris::kesifBilgisi()), 'sorgu biçimli keşif');
esit(true, strpos(dugmeHtml(), 'data-adres="/?rest_route=/and-giris/v1/"') !== false, 'sorgu biçimli düğme adresi');
AndGiris::ayarla(['koken' => 'https://ornek.com', 'giris_yapildi' => 'strlen', 'uc_adresi' => '/wp-json/and-giris/v1/{uc}', 'well_known' => true]);
esit(['https://ornek.com/.well-known/and-giris.json', 'ornek.com', '/wp-json/and-giris/v1/'], array_values(AndGiris::kesifBilgisi()), 'well-known keşif');
foreach (['/wp-json/and-giris/v1/', '/{uc}/x', 'wp-json/{uc}'] as $yanlis) {
    $mesaj = '';
    try { AndGiris::ayarla(['koken' => 'https://ornek.com', 'giris_yapildi' => 'strlen', 'uc_adresi' => $yanlis]); } catch (InvalidArgumentException $e) { $mesaj = $e->getMessage(); }
    esit(true, strpos($mesaj, 'uc_adresi') !== false, "yanlış uc_adresi $yanlis: $mesaj");
}

// Çıkış adresi (form'un action'ı).
AndGiris::ayarla(['koken' => 'https://ornek.com', 'adres' => '/x/and-giris.php', 'oturum_anahtari' => str_repeat('k', 32)]);
esit('/x/and-giris.php?u=cikis&sonra=%2Fhesap%3Fa%3D1', AndGiris::cikisAdresi('/hesap?a=1'), 'çıkış adresi');
AndGiris::ayarla(['koken' => 'https://ornek.com', 'uc_adresi' => '/wp-json/and-giris/v1/{uc}', 'oturum_anahtari' => str_repeat('k', 32)]);
esit('/wp-json/and-giris/v1/cikis?sonra=%2F', AndGiris::cikisAdresi(), 'yol biçimli çıkış adresi');

// Varsayılan depo klasörü (ortak geçici klasörde) başkalarına açıksa kullanılmaz
// (POSIX; Windows'ta izin bitleri yok). CI bunu Linux'ta çalıştırır.
if (DIRECTORY_SEPARATOR === '/' && getenv('AND_GIRIS_ANAHTAR') === false) {
    $koken = 'https://depo-' . bin2hex(random_bytes(4)) . '.ornek.com';
    $d = sys_get_temp_dir() . '/and-giris-' . substr(sha1($koken), 0, 12);
    mkdir($d);
    chmod($d, 0777);
    AndGiris::ayarla(['koken' => $koken]);
    $_COOKIE['and_giris_oturum'] = 'a.b';
    $mesaj = '';
    try { AndGiris::kullanici(); } catch (RuntimeException $e) { $mesaj = $e->getMessage(); }
    esit(true, strpos($mesaj, 'depo_klasoru') !== false, 'herkese açık depo klasörü reddedilir: ' . $mesaj);
    chmod($d, 0700);
    AndGiris::ayarla(['koken' => $koken]);
    esit(null, AndGiris::kullanici(), 'özel depo klasörü kullanılır');
    esit(true, is_file("$d/oturum-anahtari") && (fileperms("$d/oturum-anahtari") & 0077) === 0, 'anahtar dosyası özel');
    unset($_COOKIE['and_giris_oturum']);
    array_map('unlink', glob("$d/*"));
    rmdir($d);
}

// ── Akışlar: PHP'nin yerleşik sunucusu ──

$T0 = 1764756000;
const ANAHTAR = 'test-anahtari-test-anahtari-test-anahtari';
$kokler = [];

/** Bir test sitesi kurar ($ayar, and-giris-ayar.php'deki ek ayar satırlarıdır) ve PHP'nin sunucusunu başlatır. */
function siteKur(string $ayar): array
{
    global $T0, $kokler;
    $kok = sys_get_temp_dir() . DIRECTORY_SEPARATOR . 'and-giris-php-test-' . bin2hex(random_bytes(4));
    mkdir($kok);
    $kokler[] = $kok;
    copy(__DIR__ . '/and-giris.php', "$kok/and-giris.php");
    file_put_contents("$kok/saat.txt", (string)$T0);
    file_put_contents("$kok/and-giris-ayar.php", '<?php
AndGiris::ayarla([
    "koken" => "https://ornek.com",
    "ad" => "Örnek",
    "istenenler" => ["ad"],
    "depo_klasoru" => __DIR__ . "/depo",
    "saat" => function () { return (int) file_get_contents(__DIR__ . "/saat.txt"); },
' . $ayar . '
]);
');
    // Sitenin bir sayfası: hazır oturumdaki kullanıcıyı yazar.
    file_put_contents("$kok/hesap.php", '<?php require __DIR__ . "/and-giris.php"; echo json_encode(AndGiris::kullanici(), JSON_UNESCAPED_UNICODE);');
    for ($deneme = 0; $deneme < 5; $deneme++) {
        $port = random_int(20000, 60000);
        $sunucu = proc_open([PHP_BINARY, '-c', php_ini_loaded_file() ?: '', '-S', "127.0.0.1:$port", '-t', $kok],
            [0 => ['pipe', 'r'], 1 => ['file', "$kok/sunucu.log", 'a'], 2 => ['file', "$kok/sunucu.log", 'a']], $borular);
        for ($i = 0; $i < 50; $i++) {
            usleep(100000);
            if (@fsockopen('127.0.0.1', $port) !== false) {
                return [$sunucu, $port, $kok];
            }
        }
        proc_terminate($sunucu);
    }
    fwrite(STDERR, "PHP sunucusu başlamadı\n");
    exit(1);
}

[$sunucu, $port, $kok] = siteKur('    "giris_yapildi" => function (array $k) {
        file_put_contents(__DIR__ . "/girisler.txt", json_encode($k, JSON_UNESCAPED_UNICODE) . "\n", FILE_APPEND);
        setcookie("oturum", "acik");
    },');
$sunucular = [$sunucu];

function iste(string $yontem, string $u, array $s = []): array
{
    global $port;
    $basliklar = [];
    if (!empty($s['cerez'])) {
        $basliklar[] = 'Cookie: and_giris=' . $s['cerez'];
    }
    foreach ($s['basliklar'] ?? [] as $k => $d) {
        $basliklar[] = "$k: $d";
    }
    $govde = null;
    if (array_key_exists('govde', $s)) {
        $govde = json_encode($s['govde']);
        $basliklar[] = 'Content-Type: application/json';
    }
    $ctx = stream_context_create(['http' => ['method' => $yontem, 'header' => implode("\r\n", $basliklar), 'content' => $govde ?? '', 'ignore_errors' => true, 'timeout' => 20, 'follow_location' => 0]]);
    $yol = $s['sayfa'] ?? "and-giris.php?u=$u";
    $metin = file_get_contents("http://127.0.0.1:$port/$yol", false, $ctx);
    $kod = 0;
    $cerezler = [];
    $acao = null;
    $konum = null;
    $onbellek = null;
    $nosniff = null;
    foreach ($http_response_header as $h) {
        if (preg_match('#^HTTP/\S+ (\d+)#', $h, $m)) { $kod = (int)$m[1]; }
        if (stripos($h, 'Set-Cookie:') === 0) { $cerezler[] = trim(substr($h, 11)); }
        if (stripos($h, 'Access-Control-Allow-Origin:') === 0) { $acao = trim(substr($h, 28)); }
        if (stripos($h, 'Location:') === 0) { $konum = trim(substr($h, 9)); }
        if (stripos($h, 'Cache-Control:') === 0) { $onbellek = trim(substr($h, 14)); }
        if (stripos($h, 'X-Content-Type-Options:') === 0) { $nosniff = trim(substr($h, 23)); }
    }
    return ['kod' => $kod, 'json' => json_decode((string)$metin, true), 'metin' => $metin, 'cerezler' => $cerezler, 'acao' => $acao, 'konum' => $konum,
        'onbellek' => $onbellek, 'nosniff' => $nosniff];
}

function baslat(?string $cerez = null, array $basliklar = []): array
{
    $r = iste('POST', 'baslat', ['govde' => new stdClass(), 'cerez' => $cerez, 'basliklar' => $basliklar]);
    esit(200, $r['kod'], 'baslat: ' . $r['metin']);
    $deger = null;
    foreach ($r['cerezler'] as $c) {
        if (strpos($c, 'and_giris=') === 0) {
            $deger = explode('=', explode(';', $c)[0], 2)[1];
            esit(true, stripos($c, 'HttpOnly') !== false && stripos($c, 'SameSite=Lax') !== false && stripos($c, 'Secure') !== false, 'çerez özellikleri: ' . $c);
        }
    }
    esit(true, $deger !== null, 'and_giris çerezi');
    return [$r['json']['istek'], $deger ?? '', $r['json']];
}

function girisSayisi(): int
{
    global $kok;
    return is_file("$kok/girisler.txt") ? count(file("$kok/girisler.txt")) : 0;
}

$TOHUM = $v['kimlik_tohumu_hex'];
$PEER = $v['peer_id'];
$belge = function (array $istek, string $kanal, ?int $simdi = null) use ($TOHUM, $PEER, $T0) {
    return belgeUretTest($TOHUM, $PEER, 'Umut', $istek, $kanal, ['ad' => true], $simdi ?? $T0);
};

try {
    // Yerel köprü.
    [$istek, $cerez] = baslat();
    $b = $belge($istek, 'yerel');
    $r = iste('POST', 'dogrula', ['govde' => ['belge' => $b]]);
    esit([403, 'cerez'], [$r['kod'], $r['json']['hata'] ?? null], 'çerezsiz doğrulama');
    $r = iste('POST', 'dogrula', ['govde' => ['belge' => $b], 'cerez' => $cerez]);
    esit(200, $r['kod'], 'doğrulama: ' . $r['metin']);
    esit(['kimlik' => $v['alan_vektorleri'][0]['sub'], 'ad' => 'Umut', 'kanal' => 'yerel'], $r['json']['kullanici'] ?? null, 'kullanıcı');
    esit(1, girisSayisi(), 'giriş sayısı');
    esit(true, (bool)preg_grep('/^oturum=acik/', $r['cerezler']), 'site çerezi');
    $r = iste('POST', 'dogrula', ['govde' => ['belge' => $b], 'cerez' => $cerez]);
    esit([400, 'istek'], [$r['kod'], $r['json']['hata'] ?? null], 'tekrar oynatma');

    // and:// ve kod.
    [$istek, $cerez] = baslat();
    $r = iste('GET', 'istek&kod=' . urlencode(strtolower($istek['kod'])));
    esit(200, $r['kod'], 'istek?kod: ' . $r['metin']);
    esit($istek['id'], $r['json']['istek']['id'] ?? null, 'alınan istek');
    esit('bekliyor', iste('GET', 'durum&id=' . $istek['id'], ['cerez' => $cerez])['json']['durum'] ?? null, 'onaydan önce durum');
    $r = iste('POST', 'yanit', ['govde' => ['belge' => $belge($istek, 'baglanti')]]);
    esit(200, $r['kod'], 'yanit: ' . $r['metin']);
    esit(1, girisSayisi(), 'AND isteğinde giriş yapılmaz');
    esit(403, iste('GET', 'durum&id=' . $istek['id'], ['cerez' => str_repeat('b', 43)])['kod'], 'başka tarayıcı');
    $r = iste('GET', 'durum&id=' . $istek['id'], ['cerez' => $cerez]);
    esit('tamam', $r['json']['durum'] ?? null, 'durum tamam: ' . $r['metin']);
    esit(2, girisSayisi(), 'durumda giriş');
    esit(404, iste('GET', 'istek&kod=' . $istek['kod'])['kod'], 'kullanılmış kod');
    [$istek2, $cerez2] = baslat();
    file_put_contents("$kok/saat.txt", (string)($T0 + 12 * 60));
    esit('suresi_doldu', iste('GET', 'durum&id=' . $istek2['id'], ['cerez' => $cerez2])['json']['durum'] ?? null, 'süresi dolan');
    file_put_contents("$kok/saat.txt", (string)$T0);

    // Kod deneme sınırı.
    [$istek] = baslat();
    for ($i = 1; $i <= 6; $i++) {
        esit($i <= 5 ? 200 : 429, iste('GET', 'istek&kod=' . $istek['kod'])['kod'], "$i. getirme");
    }

    // Keşif ve sağlık.
    $r = iste('GET', 'kesif');
    esit('*', $r['acao'], 'keşif CORS');
    esit(['surum' => 1, 'ad' => 'Örnek', 'istek_adresi' => 'https://ornek.com/and-giris.php?u=istek', 'yanit_adresi' => 'https://ornek.com/and-giris.php?u=yanit'], $r['json'], 'keşif');
    $r = iste('GET', 'saglik');
    esit('*', $r['acao'], 'sağlık CORS');
    esit(['surum' => 1, 'koken' => 'https://ornek.com', 'alan' => 'ornek.com', 'saat' => $T0, 'kesif' => true, 'oturum' => 'yok', 'sodium' => true], $r['json'], 'sağlık');
    esit(404, iste('GET', 'ben')['kod'], 'hazır oturum kapalıyken ben');
    esit(404, iste('POST', 'cikis')['kod'], 'hazır oturum kapalıyken cikis');
    [, , $y] = baslat();
    esit(['https://ornek.com/and-giris.php?u=kesif', 'ornek.com/and-giris.php'], [$y['kesif'], $y['kesif_yolu']], 'baslat keşif');
    esit(404, iste('GET', 'baska')['kod'], 'bilinmeyen uç');

    // Host başlığı yok sayılır.
    [$istek, $cerez] = baslat(null, ['X-Forwarded-Host' => 'kotu.com']);
    esit('https://ornek.com', $istek['koken'], 'köken ayardan');

    // Saat kayması.
    [$istek, $cerez] = baslat();
    $r = iste('POST', 'dogrula', ['govde' => ['belge' => $belge($istek, 'yerel', $T0 - 300)], 'cerez' => $cerez]);
    esit([400, 'saat'], [$r['kod'], $r['json']['hata'] ?? null], 'saat kayması');

    // İki sekme aynı çerezi paylaşır.
    [$i1, $c1] = baslat();
    [$i2, $c2] = baslat($c1);
    esit($c1, $c2, 'iki sekme çerezi');
    foreach ([$i1, $i2] as $ist) {
        esit(200, iste('POST', 'dogrula', ['govde' => ['belge' => $belge($ist, 'yerel')], 'cerez' => $c1])['kod'], 'sekme doğrulaması');
    }

    // ── Hazır oturum: giris_yapildi yok, anahtar ayarda ──
    $ilkPort = $port;
    [$sunucu2, $port, $kok2] = siteKur('    "oturum_anahtari" => "' . ANAHTAR . '",');
    $sunucular[] = $sunucu2;
    [$istek, $cerez] = baslat();
    $r = iste('POST', 'dogrula', ['govde' => ['belge' => $belge($istek, 'yerel')], 'cerez' => $cerez]);
    esit(200, $r['kod'], 'hazır oturum doğrulama: ' . $r['metin']);
    $oc = array_values(preg_grep('/^and_giris_oturum=/', $r['cerezler']));
    esit(1, count($oc), 'and_giris_oturum çerezi');
    $oc = $oc[0] ?? '';
    esit(1, preg_match('/^and_giris_oturum=[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+;/', $oc), 'and_giris_oturum biçimi: ' . $oc);
    foreach (['Max-Age=2592000', 'path=/', 'secure', 'HttpOnly', 'SameSite=Lax'] as $n) {
        esit(true, stripos($oc, $n) !== false, "and_giris_oturum $n: $oc");
    }
    $deger = explode('=', explode(';', $oc)[0], 2)[1];
    $beklenen = ['kimlik' => $v['alan_vektorleri'][0]['sub'], 'ad' => 'Umut', 'kanal' => 'yerel'];
    $r = iste('GET', 'ben', ['basliklar' => ['Cookie' => 'x=1; and_giris_oturum=' . $deger]]);
    esit([200, ['kullanici' => $beklenen], null, 'no-store'], [$r['kod'], $r['json'], $r['acao'], $r['onbellek']], 'ben');
    esit($beklenen, iste('GET', '', ['sayfa' => 'hesap.php', 'basliklar' => ['Cookie' => 'and_giris_oturum=' . $deger]])['json'], 'sayfada AndGiris::kullanici()');
    $r = iste('GET', 'saglik');
    esit('kalici', $r['json']['oturum'] ?? null, 'sağlık: anahtar ayarda');

    // Aynı kökenle ve anahtarla CLI'de: değiştirilmiş ya da süresi geçmiş çerez kimseyi tanıtmaz.
    $simdi = $T0;
    AndGiris::ayarla(['koken' => 'https://ornek.com', 'oturum_anahtari' => ANAHTAR, 'saat' => function () use (&$simdi) { return $simdi; }]);
    $_COOKIE['and_giris_oturum'] = $deger;
    esit($beklenen, AndGiris::kullanici(), 'CLI kullanici()');
    [$yuk, $imza] = explode('.', $deger);
    $sahteYuk = json_decode(base64_decode(strtr($yuk, '-_', '+/')), true);
    $sahteYuk['kimlik'] = str_repeat('A', 43);
    $sahte = b64u(json_encode($sahteYuk)) . '.' . $imza;
    foreach ([$sahte, $yuk, $yuk . '.', 'bozuk', ''] as $c) {
        $_COOKIE['and_giris_oturum'] = $c;
        esit(null, AndGiris::kullanici(), "geçersiz çerez $c");
    }
    unset($_COOKIE['and_giris_oturum']);
    esit(null, AndGiris::kullanici(), 'çerezsiz');
    $_COOKIE['and_giris_oturum'] = $deger;
    $simdi = $T0 + 30 * 86400 - 1;
    esit(true, AndGiris::kullanici() !== null, '30 günden önce geçerli');
    $simdi = $T0 + 30 * 86400 + 1;
    esit(null, AndGiris::kullanici(), '30 gün sonra geçersiz');
    AndGiris::ayarla(['koken' => 'https://baska.com', 'oturum_anahtari' => ANAHTAR, 'saat' => function () use ($T0) { return $T0; }]);
    esit(null, AndGiris::kullanici(), 'anahtar başka kökende geçmez');
    unset($_COOKIE['and_giris_oturum']);
    esit(['kullanici' => null], iste('GET', 'ben', ['basliklar' => ['Cookie' => 'and_giris_oturum=' . $sahte]])['json'], 'sahte çerezle ben');

    // Çıkış.
    esit(405, iste('GET', 'cikis')['kod'], 'GET cikis');
    $r = iste('POST', 'cikis', ['basliklar' => ['Origin' => 'https://kotu.com', 'Cookie' => 'and_giris_oturum=' . $deger]]);
    esit([403, []], [$r['kod'], array_values(preg_grep('/^and_giris_oturum=/', $r['cerezler']))], 'başka kökenden çıkış');
    $r = iste('POST', 'cikis&sonra=' . urlencode('/hesap?a=1'), ['basliklar' => ['Origin' => 'https://ornek.com']]);
    esit([303, '/hesap?a=1'], [$r['kod'], $r['konum']], 'çıkış');
    $silinen = array_values(preg_grep('/^and_giris_oturum=/', $r['cerezler']))[0] ?? '';
    esit(true, stripos($silinen, 'Max-Age=0') !== false && stripos($silinen, 'path=/') !== false, 'çıkış çerezi siler: ' . $silinen);
    foreach (['//kotu.com', '/\\kotu.com', 'https://kotu.com', 'hesap', "/a\r\nX: y"] as $sonra) {
        $r = iste('POST', 'cikis&sonra=' . urlencode($sonra));
        esit([303, '/'], [$r['kod'], $r['konum']], 'çıkış sonra=' . json_encode($sonra));
    }

    // Kodla girişte oturum çerezi tarayıcının durum isteğinde verilir.
    [$istek, $cerez] = baslat();
    $r = iste('POST', 'yanit', ['govde' => ['belge' => $belge($istek, 'baglanti')]]);
    esit([200, []], [$r['kod'], array_values(preg_grep('/^and_giris_oturum=/', $r['cerezler']))], "AND'ın isteğine oturum çerezi verilmez");
    $r = iste('GET', 'durum&id=' . $istek['id'], ['cerez' => $cerez]);
    esit(1, count(preg_grep('/^and_giris_oturum=/', $r['cerezler'])), 'durumda oturum çerezi');

    // ── Hazır oturum: anahtar yok → depo klasöründe saklanır, istekler arasında aynı kalır ──
    [$sunucu3, $port, $kok3] = siteKur('');
    $sunucular[] = $sunucu3;
    [$istek, $cerez] = baslat();
    $r = iste('POST', 'dogrula', ['govde' => ['belge' => $belge($istek, 'yerel')], 'cerez' => $cerez]);
    $oc = array_values(preg_grep('/^and_giris_oturum=/', $r['cerezler']))[0] ?? '';
    $deger = explode('=', explode(';', $oc)[0], 2)[1] ?? '';
    esit($beklenen, iste('GET', 'ben', ['basliklar' => ['Cookie' => 'and_giris_oturum=' . $deger]])['json']['kullanici'] ?? null, 'dosyadaki anahtarla ben');
    esit('kalici', iste('GET', 'saglik')['json']['oturum'] ?? null, 'sağlık: anahtar dosyada');
    esit(true, is_file("$kok3/depo/oturum-anahtari"), 'anahtar dosyası');
    $port = $ilkPort;

    // ── Sertleştirmeler: depo sınırı, eski dosyalar, köken, iç hata, nosniff ──
    [$sunucu4, $port, $kok4] = siteKur('    "depo_siniri" => 5,
    "saat" => function () {
        if (is_file(__DIR__ . "/patlat")) {
            throw new RuntimeException("C:/gizli/yol parola=gizli123");
        }
        return (int) file_get_contents(__DIR__ . "/saat.txt");
    },');
    $sunucular[] = $sunucu4;
    mkdir("$kok4/depo", 0700);
    file_put_contents("$kok4/depo/ip-eski.json", '[]');
    touch("$kok4/depo/ip-eski.json", time() - 300);
    file_put_contents("$kok4/depo/i-eskiKayit123.json", '{"istek":{"id":"eskiKayit123","kod":"AAAA-AAAA"}}');
    touch("$kok4/depo/i-eskiKayit123.json", time() - 3 * 600);
    $son = $sonCerez = null;
    for ($i = 0; $i < 7; $i++) {
        [$son, $sonCerez] = baslat();
    }
    esit(false, is_file("$kok4/depo/ip-eski.json"), 'eski IP sayaç dosyası silinir');
    esit(false, is_file("$kok4/depo/i-eskiKayit123.json"), 'süresi geçmiş kayıt silinir');
    esit(true, count(glob("$kok4/depo/i-*.json")) <= 5, 'depo sınırı: ' . count(glob("$kok4/depo/i-*.json")));
    esit(true, count(glob("$kok4/depo/k-*.txt")) <= 5, 'kod dosyaları da sınırlı: ' . count(glob("$kok4/depo/k-*.txt")));
    esit('bekliyor', iste('GET', 'durum&id=' . $son['id'], ['cerez' => $sonCerez])['json']['durum'] ?? 'yok', 'en yeni kayıt kalır');
    $r = iste('POST', 'baslat', ['govde' => new stdClass(), 'basliklar' => ['Origin' => 'https://kotu.com']]);
    esit([403, 'koken'], [$r['kod'], $r['json']['hata'] ?? null], 'başka kökenden baslat');
    baslat(null, ['Origin' => 'https://ornek.com']);
    baslat(null, ['Origin' => 'null']);
    [$istek, $cerez] = baslat();
    $b = $belge($istek, 'yerel');
    $r = iste('POST', 'dogrula', ['govde' => ['belge' => $b], 'cerez' => $cerez, 'basliklar' => ['Origin' => 'https://kotu.com']]);
    esit([403, 'koken'], [$r['kod'], $r['json']['hata'] ?? null], 'başka kökenden dogrula');
    $r = iste('POST', 'dogrula', ['govde' => ['belge' => $b], 'cerez' => $cerez, 'basliklar' => ['Origin' => 'https://ornek.com']]);
    esit(200, $r['kod'], 'aynı kökenden dogrula: ' . $r['metin']);
    foreach (['saglik', 'kesif', 'durum&id=yok'] as $u) {
        esit('nosniff', iste('GET', $u)['nosniff'], "nosniff ($u)");
    }
    touch("$kok4/patlat");
    $r = iste('POST', 'baslat', ['govde' => new stdClass()]);
    unlink("$kok4/patlat");
    esit([500, false], [$r['kod'], strpos((string)$r['metin'], 'gizli123') !== false || strpos((string)$r['metin'], 'gizli/yol') !== false], 'iç hata ayrıntısı yanıtta yok: ' . $r['metin']);
    esit(true, strpos((string)@file_get_contents("$kok4/sunucu.log"), 'gizli123') !== false, 'iç hata sunucu günlüğünde');
    $port = $ilkPort;

    // IPv6 adresleri /64 ağına göre sayılır.
    $ipm = new ReflectionMethod('AndGiris', 'ipAnahtari');
    $ipm->setAccessible(true);
    esit(['2001:db8:1:2::/64', '2001:db8:1:2::/64', '127.0.0.1', '203.0.113.7'],
        [$ipm->invoke(null, '2001:db8:1:2::a'), $ipm->invoke(null, '2001:0db8:0001:0002:ffff:0:0:1'), $ipm->invoke(null, '::ffff:127.0.0.1'), $ipm->invoke(null, '203.0.113.7')], 'IP anahtarı');

    // IP sınırı (en sonda: bu IP'nin dakikalık hakkını bitirir).
    $kodlar = [];
    for ($i = 1; $i <= 31; $i++) {
        $kodlar[] = iste('GET', 'istek&kod=0000-0000')['kod'];
    }
    esit(429, end($kodlar), '31. yanlış kod');
} finally {
    foreach ($sunucular as $s) {
        proc_terminate($s);
    }
    if ($hatalar) {
        foreach ($kokler as $k) {
            fwrite(STDERR, "sunucu günlüğü ($k):\n" . @file_get_contents("$k/sunucu.log"));
        }
    }
}

if ($hatalar) {
    fwrite(STDERR, "$hatalar / $sayac denetim başarısız\n");
    exit(1);
}
echo "TAMAM ($sayac denetim, PHP " . PHP_VERSION . ")\n";
