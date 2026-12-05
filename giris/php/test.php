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
    [['koken' => 'https://ornek.com'], 'giris_yapildi'],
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

// ── Akışlar: PHP'nin yerleşik sunucusu ──

$T0 = 1764756000;
$kok = sys_get_temp_dir() . DIRECTORY_SEPARATOR . 'and-giris-php-test-' . bin2hex(random_bytes(4));
mkdir($kok);
copy(__DIR__ . '/and-giris.php', "$kok/and-giris.php");
file_put_contents("$kok/saat.txt", (string)$T0);
file_put_contents("$kok/and-giris-ayar.php", '<?php
AndGiris::ayarla([
    "koken" => "https://ornek.com",
    "ad" => "Örnek",
    "istenenler" => ["ad"],
    "depo_klasoru" => __DIR__ . "/depo",
    "saat" => function () { return (int) file_get_contents(__DIR__ . "/saat.txt"); },
    "giris_yapildi" => function (array $k) {
        file_put_contents(__DIR__ . "/girisler.txt", json_encode($k, JSON_UNESCAPED_UNICODE) . "\n", FILE_APPEND);
        setcookie("oturum", "acik");
    },
]);
');
$port = 0;
$sunucu = null;
for ($deneme = 0; $deneme < 5 && $sunucu === null; $deneme++) {
    $port = random_int(20000, 60000);
    $sunucu = proc_open([PHP_BINARY, '-c', php_ini_loaded_file() ?: '', '-S', "127.0.0.1:$port", '-t', $kok],
        [0 => ['pipe', 'r'], 1 => ['file', "$kok/sunucu.log", 'a'], 2 => ['file', "$kok/sunucu.log", 'a']], $borular);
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
    $ctx = stream_context_create(['http' => ['method' => $yontem, 'header' => implode("\r\n", $basliklar), 'content' => $govde ?? '', 'ignore_errors' => true, 'timeout' => 20]]);
    $metin = file_get_contents("http://127.0.0.1:$port/and-giris.php?u=$u", false, $ctx);
    $kod = 0;
    $cerezler = [];
    $acao = null;
    foreach ($http_response_header as $h) {
        if (preg_match('#^HTTP/\S+ (\d+)#', $h, $m)) { $kod = (int)$m[1]; }
        if (stripos($h, 'Set-Cookie:') === 0) { $cerezler[] = trim(substr($h, 11)); }
        if (stripos($h, 'Access-Control-Allow-Origin:') === 0) { $acao = trim(substr($h, 28)); }
    }
    return ['kod' => $kod, 'json' => json_decode((string)$metin, true), 'metin' => $metin, 'cerezler' => $cerezler, 'acao' => $acao];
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
    esit(['surum' => 1, 'koken' => 'https://ornek.com', 'alan' => 'ornek.com', 'saat' => $T0, 'kesif' => true, 'sodium' => true], $r['json'], 'sağlık');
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

    // IP sınırı (en sonda: bu IP'nin dakikalık hakkını bitirir).
    $kodlar = [];
    for ($i = 1; $i <= 31; $i++) {
        $kodlar[] = iste('GET', 'istek&kod=0000-0000')['kod'];
    }
    esit(429, end($kodlar), '31. yanlış kod');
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
