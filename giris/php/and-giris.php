<?php
/**
 * and-giris.php — AND ile Giriş, PHP kütüphanesi (protokol 1).
 *
 * Tek dosya, PHP 7.4+ (sodium eklentisi; PHP 7.2'den beri yerleşik). Sunucuda
 * yönlendirme ayarı gerekmez: bu dosya hem kütüphane hem uç noktadır
 * (and-giris.php?u=baslat …).
 *
 * Kurulum:
 *   1. and-giris.php ve and-giris.js'i sitenin köküne koy.
 *   2. Yanına and-giris-ayar.php yaz (and-giris-ayar.ornek.php'den kopyala):
 *        AndGiris::ayarla(['koken' => 'https://ornek.com', 'ad' => 'Örnek Mağaza']);
 *   3. Giriş sayfana:  <?php require 'and-giris.php'; AndGiris::dugme(['sonra' => '/hesabim.php']); ?>
 *   4. Sayfalarında:   $kullanici = AndGiris::kullanici();  // null ya da ['kimlik' => …, 'ad' => …]
 *      Çıkış formu:    <form method="post" action="<?= htmlspecialchars(AndGiris::cikisAdresi('/')) ?>">
 *
 * Sitenin kendi hesapları varsa 'giris_yapildi' => function (array $kullanici)
 * hesabı bulur ya da açar (o zaman hazır oturum kapanır).
 *
 * Protokol: https://github.com/AND-community/AND/blob/main/giris/PROTOKOL.md
 * Lisans: MIT (giris/LICENSE).
 */

declare(strict_types=1);

if (!class_exists('AndGirisHatasi', false)) {

/** Doğrulama hatası; $kod AndGiris::HATA_KODLARI'ndan biridir. */
class AndGirisHatasi extends Exception
{
    /** @var string */
    public $kod;

    public function __construct(string $kod, string $ek = '')
    {
        parent::__construct(AndGiris::ILETILER[$kod] . ($ek !== '' ? ': ' . $ek : ''));
        $this->kod = $kod;
    }
}

final class AndGiris
{
    const SURUM = 1;
    const HATA_KODLARI = ['bicim', 'imza', 'koken', 'alan', 'istek', 'saat', 'kanal', 'eksik', 'kanit'];
    const ILETILER = [
        'bicim' => 'belge biçimi geçersiz',
        'imza' => 'belgenin imzası geçersiz',
        'koken' => 'belge bu site için değil',
        'alan' => 'belgenin alanı bu sitenin alanı değil',
        'istek' => 'belge bu giriş isteğine ait değil ya da istek geçersiz',
        'saat' => 'belgenin zamanı geçersiz: bilgisayarın saati yanlış olabilir',
        'kanal' => 'bu site yalnızca yerel bağlantıyla girişe izin veriyor',
        'eksik' => 'sitenin zorunlu tuttuğu bilgi paylaşılmadı',
        'kanit' => 'AND kimliği kanıtı geçersiz',
    ];
    const BELGE_OMRU = 120;
    const ISTEK_OMRU = 600;
    const SAAT_PAYI = 60;
    const AD_SINIRI = 64;
    const GOVDE_SINIRI = 16384;
    const KOD_DENEME_SINIRI = 5;
    const IP_DAKIKA_SINIRI = 30;
    const DEPO_SINIRI = 10000;
    const CEREZ = 'and_giris';
    const OTURUM_CEREZI = 'and_giris_oturum';
    const OTURUM_OMRU = 2592000; // 30 gün
    const ANAHTAR_SINIRI = 32;
    const CROCKFORD = '0123456789ABCDEFGHJKMNPQRSTVWXYZ';
    const BASE58 = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz';
    const PEER_ONEKI = "\x00\x24\x08\x01\x12\x20";

    /** @var array|null */
    private static $ayar = null;
    /** @var string|null depo klasöründeki oturum anahtarı (istek boyunca) */
    private static $dosyaAnahtari = null;

    // ── Ayar ──

    /**
     * Ayarları denetleyip saklar. Anahtarlar: koken (zorunlu), giris_yapildi
     * (sitenin kendi hesapları için: function (array $kullanici); hesabı bulur ya
     * da açar, istisna fırlatırsa giriş reddedilir), oturum (hazır oturum;
     * varsayılanı giris_yapildi yoksa açık), oturum_anahtari (en az 32 karakter;
     * yoksa AND_GIRIS_ANAHTAR, o da yoksa depo klasöründe üretilir), alan, ad,
     * istenenler (['ad']),
     * zorunlu, yalniz_yerel, depo_klasoru, depo_siniri (depoda en çok kayıt;
     * varsayılan 10000, dolunca en eski düşer), gelistirici, saat (function (): int),
     * adres (bu dosyanın URL yolu), js (and-giris.js'in adresi), well_known
     * (site /.well-known/and-giris.json'u sunuyorsa true), uc_adresi (uçların
     * yol kalıbı; varsayılan adres.'?u={uc}', ör. /wp-json/and-giris/v1/{uc}),
     * kesif_yolu (kullanıcının "Kodla giriş"e yazacağı adres; varsayılanı
     * kalıptan çıkar).
     */
    public static function ayarla(array $a): void
    {
        $gel = !empty($a['gelistirici']);
        $koken = self::kokenNormalize((string)($a['koken'] ?? ''), $gel);
        $giris = $a['giris_yapildi'] ?? null;
        if ($giris !== null && !is_callable($giris)) {
            throw new InvalidArgumentException('giris_yapildi bir işlev olmalı');
        }
        $oturum = isset($a['oturum']) ? (bool)$a['oturum'] : $giris === null;
        if (!$oturum && $giris === null) {
            throw new InvalidArgumentException("giris_yapildi işlevi gerekli ('oturum' => false iken doğrulanan kullanıcıyla oturumu site açar)");
        }
        $anahtar = '';
        if ($oturum) {
            $anahtar = (string)($a['oturum_anahtari'] ?? '');
            $kaynak = 'oturum_anahtari';
            if ($anahtar === '') {
                $anahtar = (string)getenv('AND_GIRIS_ANAHTAR');
                $kaynak = 'AND_GIRIS_ANAHTAR';
            }
            if ($anahtar !== '' && strlen($anahtar) < self::ANAHTAR_SINIRI) {
                throw new InvalidArgumentException($kaynak . ' en az ' . self::ANAHTAR_SINIRI . ' karakter olmalı (rastgele bir dize; üretmek için: php -r "echo bin2hex(random_bytes(32));")');
            }
        }
        $alan = strtolower((string)($a['alan'] ?? self::anaBilgisayar($koken)));
        self::alanDenetle($koken, $alan);
        $istenenler = [];
        foreach ($a['istenenler'] ?? ['ad'] as $i) {
            if ($i !== 'ad' && $i !== 'and_kimligi') {
                throw new InvalidArgumentException('bilinmeyen istenen: ' . json_encode($i) . ' (ad ya da and_kimligi olabilir)');
            }
            if (!in_array($i, $istenenler, true)) {
                $istenenler[] = $i;
            }
        }
        if (!$istenenler) {
            $istenenler = ['ad'];
        }
        $zorunlu = [];
        foreach ($a['zorunlu'] ?? [] as $z) {
            if (!in_array($z, $istenenler, true)) {
                throw new InvalidArgumentException('zorunlu ' . json_encode($z) . ' istenenlerde yok');
            }
            if (!in_array($z, $zorunlu, true)) {
                $zorunlu[] = $z;
            }
        }
        $adres = isset($a['adres']) ? (string)$a['adres'] : self::kendiAdresi();
        $uc = isset($a['uc_adresi']) ? (string)$a['uc_adresi'] : $adres . '?u={uc}';
        if ($uc === '' || $uc[0] !== '/' || substr_count($uc, '{uc}') !== 1 || substr($uc, -4) !== '{uc}') {
            throw new InvalidArgumentException('uc_adresi "/" ile başlamalı ve tek bir {uc} ile bitmeli (ör. /wp-json/and-giris/v1/{uc}): ' . json_encode($uc));
        }
        self::$ayar = [
            'koken' => $koken,
            'alan' => $alan,
            'ad' => self::adKirp((string)($a['ad'] ?? '')),
            'istenenler' => $istenenler,
            'zorunlu' => $zorunlu,
            'yalniz_yerel' => !empty($a['yalniz_yerel']),
            'depo' => (string)($a['depo_klasoru'] ?? (sys_get_temp_dir() . DIRECTORY_SEPARATOR . 'and-giris-' . substr(sha1($koken), 0, 12))),
            'depo_varsayilan' => !isset($a['depo_klasoru']),
            'depo_siniri' => max(1, (int)($a['depo_siniri'] ?? self::DEPO_SINIRI)),
            'giris_yapildi' => $giris,
            'oturum' => $oturum,
            'oturum_anahtari' => $anahtar,
            'saat' => $a['saat'] ?? null,
            'adres' => $adres,
            'js' => (string)($a['js'] ?? (rtrim(dirname($adres), '/\\') . '/and-giris.js')),
            'well_known' => !empty($a['well_known']),
            'uc_adresi' => $uc,
            'kesif_yolu' => (string)($a['kesif_yolu'] ?? ''),
        ];
        self::$dosyaAnahtari = null;
    }

    /** Uç noktanın kökene göre adresi (ör. /and-giris.php?u=istek). */
    private static function uc(string $ad): string
    {
        return str_replace('{uc}', $ad, self::ayar()['uc_adresi']);
    }

    /**
     * Keşif adresi, kullanıcının "Kodla giriş"e yazacağı adres ve tarayıcı
     * çerezinin yolu: ['kesif' => …, 'kesif_yolu' => …, 'cerez_yolu' => …].
     */
    public static function kesifBilgisi(): array
    {
        $a = self::ayar();
        $taban = substr($a['uc_adresi'], 0, -4);
        $q = strpos($taban, '?');
        $yol = $q === false ? $taban : substr($taban, 0, $q);
        $host = (string)preg_replace('#^https?://#', '', $a['koken']);
        if ($a['well_known']) {
            $kesifYolu = $host;
        } elseif ($a['kesif_yolu'] !== '') {
            $kesifYolu = $a['kesif_yolu'];
        } else {
            $kesifYolu = $host . rtrim($yol, '/');
        }
        return [
            'kesif' => $a['well_known'] ? $a['koken'] . '/.well-known/and-giris.json' : $a['koken'] . self::uc('kesif'),
            'kesif_yolu' => $kesifYolu,
            'cerez_yolu' => $yol === '' ? '/' : $yol,
        ];
    }

    public static function ayarlandiMi(): bool
    {
        return self::$ayar !== null;
    }

    private static function ayar(): array
    {
        if (self::$ayar === null) {
            throw new RuntimeException('AND ile Giriş ayarlanmadı: and-giris.php\'nin yanına and-giris-ayar.php yaz (and-giris-ayar.ornek.php\'ye bak)');
        }
        return self::$ayar;
    }

    /** Bu dosyanın sitedeki URL yolu (ör. /and-giris.php). */
    private static function kendiAdresi(): string
    {
        if (isset($_SERVER['SCRIPT_FILENAME']) && @realpath((string)$_SERVER['SCRIPT_FILENAME']) === __FILE__ && isset($_SERVER['SCRIPT_NAME'])) {
            return (string)$_SERVER['SCRIPT_NAME'];
        }
        $kok = isset($_SERVER['DOCUMENT_ROOT']) ? @realpath((string)$_SERVER['DOCUMENT_ROOT']) : false;
        if ($kok && strpos(__FILE__, $kok) === 0) {
            return '/' . ltrim(str_replace(DIRECTORY_SEPARATOR, '/', substr(__FILE__, strlen($kok))), '/');
        }
        return '/and-giris.php';
    }

    private static function simdi(): int
    {
        $s = self::$ayar['saat'] ?? null;
        return $s ? (int)$s() : time();
    }

    // ── Sayfa için düğme ──

    /**
     * "AND ile kaydol / giriş yap" düğmesini yazar. Seçenekler: sonra (girişten
     * sonra gidilecek adres), metin ('kaydol'|'giris'|'bagla'), tema ('acik'|'koyu'|
     * 'otomatik'), boyut, dil, yontem ('otomatik'|'yerel'|'baglanti').
     */
    public static function dugme(array $s = []): void
    {
        $a = self::ayar();
        $h = function ($x) { return htmlspecialchars((string)$x, ENT_QUOTES, 'UTF-8'); };
        $nit = ' data-adres="' . $h(substr($a['uc_adresi'], 0, -4)) . '"';
        foreach (['sonra', 'metin', 'tema', 'boyut', 'dil', 'yontem'] as $k) {
            if (isset($s[$k])) {
                $nit .= ' data-' . $k . '="' . $h($s[$k]) . '"';
            }
        }
        echo '<script src="' . $h($a['js']) . '" defer></script><div data-and-giris' . $nit . '></div>';
    }

    // ── Hazır oturum ──

    /**
     * Hazır oturumdaki kullanıcı (['kimlik', 'ad'?, 'and_kimligi'?, 'kanal']) ya
     * da null. Sayfanın herhangi bir yerinde çağrılabilir (çerezi yalnızca okur).
     */
    public static function kullanici(): ?array
    {
        $a = self::ayar();
        if (!$a['oturum']) {
            return null;
        }
        $c = (string)($_COOKIE[self::OTURUM_CEREZI] ?? '');
        $i = strpos($c, '.');
        if ($i === false || $i === 0) {
            return null;
        }
        $yuk = substr($c, 0, $i);
        if (!hash_equals(self::oturumImzasi($yuk), substr($c, $i + 1))) {
            return null;
        }
        $ham = self::b64uCoz($yuk);
        $v = $ham === null ? null : json_decode($ham, true);
        if (!is_array($v) || !is_string($v['kimlik'] ?? null) || !is_int($v['bitis'] ?? null) || $v['bitis'] < self::simdi()) {
            return null;
        }
        $k = ['kimlik' => $v['kimlik']];
        foreach (['ad', 'and_kimligi'] as $x) {
            if (isset($v[$x]) && is_string($v[$x]) && $v[$x] !== '') {
                $k[$x] = $v[$x];
            }
        }
        $k['kanal'] = (string)($v['kanal'] ?? '');
        return $k;
    }

    /** Çıkış formunun adresi (method="post"); çıkıştan sonra $sonra'ya (bu sitenin bir yolu) gidilir. */
    public static function cikisAdresi(string $sonra = '/'): string
    {
        $u = self::uc('cikis');
        return $u . (strpos($u, '?') === false ? '?' : '&') . 'sonra=' . rawurlencode($sonra);
    }

    /** Hazır oturumun anahtarı: ayardan, AND_GIRIS_ANAHTAR'dan ya da depo klasöründe bir kez üretilen. */
    private static function oturumAnahtari(): string
    {
        $a = self::ayar();
        if ($a['oturum_anahtari'] !== '') {
            return $a['oturum_anahtari'];
        }
        if (self::$dosyaAnahtari === null) {
            $d = self::depoKlasoru() . DIRECTORY_SEPARATOR;
            // Kendi kilidi: depo kilidi tutulurken de (girisYap) çağrılabilir.
            $kilit = fopen($d . 'anahtar-kilit', 'c');
            flock($kilit, LOCK_EX);
            try {
                $k = is_file($d . 'oturum-anahtari') ? trim((string)file_get_contents($d . 'oturum-anahtari')) : '';
                if (strlen($k) < self::ANAHTAR_SINIRI) {
                    $k = self::b64u(random_bytes(32));
                    file_put_contents($d . 'oturum-anahtari', $k);
                    @chmod($d . 'oturum-anahtari', 0600);
                }
            } finally {
                flock($kilit, LOCK_UN);
                fclose($kilit);
            }
            self::$dosyaAnahtari = $k;
        }
        return self::$dosyaAnahtari;
    }

    private static function oturumImzasi(string $yuk): string
    {
        return self::b64u(hash_hmac('sha256', "AND-GIRIS/oturum/1\x00" . self::ayar()['koken'] . "\x00" . $yuk, self::oturumAnahtari(), true));
    }

    private static function oturumCereziYaz(string $deger, int $omur): void
    {
        if (headers_sent()) {
            return;
        }
        setcookie(self::OTURUM_CEREZI, $deger, ['expires' => $omur > 0 ? time() + $omur : 1, 'path' => '/',
            'secure' => strpos(self::ayar()['koken'], 'https://') === 0, 'httponly' => true, 'samesite' => 'Lax']);
    }

    private static function oturumAc(array $kul): void
    {
        $yuk = self::b64u(self::json($kul + ['bitis' => self::simdi() + self::OTURUM_OMRU]));
        self::oturumCereziYaz($yuk . '.' . self::oturumImzasi($yuk), self::OTURUM_OMRU);
    }

    /**
     * İstek tarayıcıda başka bir siteden mi yapıldı? Origin yoksa (tarayıcı
     * dışı) ya da "null"sa (Referrer-Policy: no-referrer olan sayfalar aynı
     * kökende de "null" yollar) yabancı sayılmaz.
     */
    private static function yabanciKoken(): bool
    {
        $o = (string)($_SERVER['HTTP_ORIGIN'] ?? '');
        return $o !== '' && $o !== 'null' && $o !== self::ayar()['koken'];
    }

    private static function cikis(): void
    {
        if (self::yabanciKoken()) {
            self::hata(403, 'koken', 'çıkış yalnızca bu sitenin sayfasından istenebilir');
            return;
        }
        $sonra = (string)($_GET['sonra'] ?? '/');
        if (!preg_match('#^/(?![/\\\\])[!-~]*$#', $sonra)) {
            $sonra = '/';
        }
        self::oturumCereziYaz('', 0);
        if (!headers_sent()) {
            header('Cache-Control: no-store');
            header('Location: ' . $sonra, true, 303);
        }
    }

    /** Keşif belgesi (site .well-known/and-giris.json'u kendisi sunacaksa içeriği budur). */
    public static function kesifBelgesi(): string
    {
        $a = self::ayar();
        return self::json(['surum' => self::SURUM, 'ad' => $a['ad'],
            'istek_adresi' => $a['koken'] . self::uc('istek'), 'yanit_adresi' => $a['koken'] . self::uc('yanit')]);
    }

    // ── Yardımcılar (testler de kullanır) ──

    private static function json($v): string
    {
        return (string)json_encode($v, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
    }

    private static function b64u(string $b): string
    {
        return rtrim(strtr(base64_encode($b), '+/', '-_'), '=');
    }

    private static function b64uCoz($s): ?string
    {
        if (!is_string($s) || !preg_match('/^[A-Za-z0-9_-]*$/', $s)) {
            return null;
        }
        $b = base64_decode(strtr($s, '-_', '+/') . str_repeat('=', (4 - strlen($s) % 4) % 4), true);
        return $b === false ? null : $b;
    }

    private static function yerelAd(string $h): bool
    {
        return in_array($h, ['localhost', '127.0.0.1', '[::1]', '::1'], true);
    }

    /** Kökeni karşılaştırılabilir biçime getirir (bkz. Go KokenNormalize). */
    public static function kokenNormalize(string $s, bool $gelistirici): string
    {
        $u = @parse_url(trim($s));
        if (!is_array($u) || empty($u['host']) || empty($u['scheme'])) {
            throw new InvalidArgumentException('köken bir adres olmalı (ör. https://ornek.com): ' . json_encode($s));
        }
        if (isset($u['user']) || isset($u['pass']) || (isset($u['path']) && $u['path'] !== '/' && $u['path'] !== '') || isset($u['query']) || isset($u['fragment'])) {
            throw new InvalidArgumentException('köken yalnızca şema ve ana bilgisayardan oluşur (ör. https://ornek.com): ' . json_encode($s));
        }
        $sema = strtolower($u['scheme']);
        $host = strtolower($u['host']);
        if ($sema === 'http' && self::yerelAd($host) && !$gelistirici) {
            throw new InvalidArgumentException("http://$host yalnızca geliştirici kipinde kullanılabilir");
        }
        if (!($sema === 'https' || ($sema === 'http' && $gelistirici && self::yerelAd($host)))) {
            throw new InvalidArgumentException('köken https:// ile başlamalı: ' . json_encode($s));
        }
        $port = isset($u['port']) ? (int)$u['port'] : null;
        if (($sema === 'https' && $port === 443) || ($sema === 'http' && $port === 80)) {
            $port = null;
        }
        return $sema . '://' . $host . ($port ? ':' . $port : '');
    }

    private static function anaBilgisayar(string $koken): string
    {
        $h = strtolower((string)parse_url($koken, PHP_URL_HOST));
        return $h;
    }

    /** Alan kökenin ana bilgisayarı ya da üst alanı mı (kamu soneki denetimi AND'dadır). */
    private static function alanDenetle(string $koken, string $alan): void
    {
        $host = self::anaBilgisayar($koken);
        if ($alan === '') {
            throw new InvalidArgumentException('alan boş olamaz');
        }
        if ($host !== $alan && substr($host, -strlen('.' . $alan)) !== '.' . $alan) {
            throw new InvalidArgumentException("alan ($alan) kökenin ana bilgisayarı ($host) ya da onun üst alanı olmalı");
        }
        if (strpos($alan, '.') === false && !self::yerelAd($alan)) {
            throw new InvalidArgumentException("alan ($alan) herkese açık bir sonek; kendi alan adını kullan");
        }
    }

    public static function kodUret(): string
    {
        $b = random_bytes(5);
        $v = 0;
        for ($i = 0; $i < 5; $i++) {
            $v = ($v << 8) | ord($b[$i]);
        }
        $k = '';
        for ($i = 0; $i < 8; $i++) {
            $k = self::CROCKFORD[$v & 31] . $k;
            $v >>= 5;
        }
        return substr($k, 0, 4) . '-' . substr($k, 4);
    }

    /** Kullanıcının yazdığı kodu normalleştirir; geçersizse null. */
    public static function kodNormalize(?string $s): ?string
    {
        $out = '';
        $s = strtoupper((string)$s);
        for ($i = 0, $n = strlen($s); $i < $n; $i++) {
            $c = $s[$i];
            if ($c === '-' || $c === ' ') {
                continue;
            }
            if ($c === 'O') {
                $c = '0';
            } elseif ($c === 'I' || $c === 'L') {
                $c = '1';
            }
            if (strpos(self::CROCKFORD, $c) === false) {
                return null;
            }
            $out .= $c;
        }
        return strlen($out) === 8 ? $out : null;
    }

    private static function base58Coz(string $s): ?string
    {
        if ($s === '' || strlen($s) > 128) {
            return null;
        }
        $bayt = []; // küçük uçlu
        for ($i = 0, $n = strlen($s); $i < $n; $i++) {
            $tasi = strpos(self::BASE58, $s[$i]);
            if ($tasi === false) {
                return null;
            }
            for ($j = 0, $m = count($bayt); $j < $m; $j++) {
                $tasi += $bayt[$j] * 58;
                $bayt[$j] = $tasi & 0xff;
                $tasi >>= 8;
            }
            while ($tasi > 0) {
                $bayt[] = $tasi & 0xff;
                $tasi >>= 8;
            }
        }
        $sifir = strlen($s) - strlen(ltrim($s, '1'));
        return str_repeat("\x00", $sifir) . implode('', array_map('chr', array_reverse($bayt)));
    }

    /** AND kimliğinin Peer ID'sinden Ed25519 açık anahtarı (32 bayt) ya da null. */
    public static function peerAnahtari(string $peer): ?string
    {
        $b = self::base58Coz($peer);
        if ($b === null || strlen($b) !== strlen(self::PEER_ONEKI) + 32 || strncmp($b, self::PEER_ONEKI, strlen(self::PEER_ONEKI)) !== 0) {
            return null;
        }
        return substr($b, strlen(self::PEER_ONEKI));
    }

    private static function ed25519Dogrula(string $acik, string $veri, string $imza): bool
    {
        if (!function_exists('sodium_crypto_sign_verify_detached')) {
            throw new RuntimeException('PHP\'de sodium eklentisi kapalı (php.ini: extension=sodium)');
        }
        try {
            return sodium_crypto_sign_verify_detached($imza, $veri, $acik);
        } catch (SodiumException $e) {
            return false;
        }
    }

    private static function kanitDogrula(string $peer, string $alan, string $sub, string $kanit): void
    {
        $acik = self::peerAnahtari($peer);
        if ($acik === null) {
            throw new AndGirisHatasi('kanit', 'Peer ID bir Ed25519 AND kimliği değil');
        }
        $imza = self::b64uCoz($kanit);
        if ($imza === null || strlen($imza) !== 64 || !self::ed25519Dogrula($acik, "AND-GIRIS-KIMLIK/1\x00" . $alan . "\x00" . $sub, $imza)) {
            throw new AndGirisHatasi('kanit', 'kanıt AND kimliğiyle doğrulanmadı');
        }
    }

    private static function adKirp(string $ad): string
    {
        $ad = (string)preg_replace('/^\s+|\s+$/u', '', $ad);
        if (function_exists('mb_substr')) {
            return mb_substr($ad, 0, self::AD_SINIRI, 'UTF-8');
        }
        preg_match_all('/./us', $ad, $m);
        return implode('', array_slice($m[0], 0, self::AD_SINIRI));
    }

    private static function iso(int $t): string
    {
        return gmdate('Y-m-d\TH:i:s\Z', $t);
    }

    private static function isoCoz(string $s): int
    {
        return (int)strtotime((string)preg_replace('/\.\d+/', '', $s));
    }

    private static function belgeAyristir(string $belge): array
    {
        $p = explode('.', $belge);
        if (count($p) !== 3) {
            throw new AndGirisHatasi('bicim', 'üç parça değil');
        }
        $bb = self::b64uCoz($p[0]);
        $baslik = $bb === null ? null : json_decode($bb, true);
        if (!is_array($baslik) || ($baslik['alg'] ?? null) !== 'EdDSA' || ($baslik['typ'] ?? null) !== 'and-giris+jwt') {
            throw new AndGirisHatasi('bicim', 'başlık alg=EdDSA, typ=and-giris+jwt olmalı');
        }
        $yb = self::b64uCoz($p[1]);
        $yuk = $yb === null ? null : json_decode($yb, true);
        if (!is_array($yuk)) {
            throw new AndGirisHatasi('bicim', 'yük');
        }
        $acik = self::b64uCoz($yuk['sub'] ?? null);
        if ($acik === null || strlen($acik) !== 32) {
            throw new AndGirisHatasi('bicim', 'sub bir Ed25519 açık anahtarı değil');
        }
        $imza = self::b64uCoz($p[2]);
        if ($imza === null || strlen($imza) !== 64) {
            throw new AndGirisHatasi('bicim', 'imza');
        }
        if (!self::ed25519Dogrula($acik, $p[0] . '.' . $p[1], $imza)) {
            throw new AndGirisHatasi('imza');
        }
        return $yuk;
    }

    /**
     * Giriş belgesini doğrular. $beklenen: ['koken', 'alan', 'yalniz_yerel',
     * 'zorunlu']; $istek: sitenin sakladığı istek; $simdi: Unix saniyesi.
     * Sonuç: ['kimlik', 'ad'?, 'and_kimligi'?, 'kanal']; hata: AndGirisHatasi
     * (->kod). İsteği "kullanıldı" işaretlemek çağıranın işidir.
     */
    public static function belgeDogrula(string $belge, array $beklenen, array $istek, ?int $simdi = null): array
    {
        $simdi = $simdi ?? time();
        $y = self::belgeAyristir($belge);
        $iat = $y['iat'] ?? null;
        $exp = $y['exp'] ?? null;
        if (($y['iss'] ?? null) !== 'and' || ($y['surum'] ?? null) !== self::SURUM || !in_array($y['kanal'] ?? null, ['yerel', 'baglanti'], true)
            || !is_int($iat) || !is_int($exp) || $exp < $iat || $exp - $iat > self::BELGE_OMRU) {
            throw new AndGirisHatasi('bicim', 'yük alanları');
        }
        $koken = (string)($beklenen['koken'] ?? '');
        try {
            $koken = self::kokenNormalize($koken, true);
        } catch (InvalidArgumentException $e) {
            // olduğu gibi karşılaştır
        }
        if (($y['aud'] ?? null) !== $koken) {
            throw new AndGirisHatasi('koken', 'belge ' . ($y['aud'] ?? '') . " için, bu site $koken");
        }
        $alan = strtolower((string)(($beklenen['alan'] ?? '') ?: ($istek['alan'] ?? '')));
        if (($y['alan'] ?? null) !== $alan) {
            throw new AndGirisHatasi('alan', 'belge ' . ($y['alan'] ?? '') . ", beklenen $alan");
        }
        if (empty($istek['id']) || empty($istek['nonce']) || ($y['istek'] ?? null) !== $istek['id'] || ($y['nonce'] ?? null) !== $istek['nonce']) {
            throw new AndGirisHatasi('istek');
        }
        if ($iat > $simdi + self::SAAT_PAYI || $exp < $simdi - self::SAAT_PAYI) {
            throw new AndGirisHatasi('saat', 'belge ' . self::iso($iat) . ', sunucu ' . self::iso($simdi));
        }
        if (!empty($istek['bitis']) && $simdi > self::isoCoz((string)$istek['bitis']) + self::SAAT_PAYI) {
            throw new AndGirisHatasi('istek', 'isteğin süresi doldu');
        }
        if (!empty($beklenen['yalniz_yerel']) && $y['kanal'] !== 'yerel') {
            throw new AndGirisHatasi('kanal');
        }
        if (!empty($y['and_id']) || !empty($y['and_kanit'])) {
            self::kanitDogrula((string)($y['and_id'] ?? ''), (string)$y['alan'], (string)$y['sub'], (string)($y['and_kanit'] ?? ''));
        }
        foreach ($beklenen['zorunlu'] ?? [] as $z) {
            if (($z === 'ad' && empty($y['name'])) || ($z === 'and_kimligi' && empty($y['and_id']))) {
                throw new AndGirisHatasi('eksik', (string)$z);
            }
        }
        $k = ['kimlik' => $y['sub']];
        if (!empty($y['name'])) {
            $k['ad'] = $y['name'];
        }
        if (!empty($y['and_id'])) {
            $k['and_kimligi'] = $y['and_id'];
        }
        $k['kanal'] = $y['kanal'];
        return $k;
    }

    // ── Dosya deposu ──

    private static function depoKlasoru(): string
    {
        $d = self::ayar()['depo'];
        if (!is_dir($d) && !@mkdir($d, 0700, true) && !is_dir($d)) {
            throw new RuntimeException("depo klasörü oluşturulamadı: $d");
        }
        // Varsayılan klasör ortak geçici klasördedir: başka bir kullanıcı onu
        // önceden herkese açık oluşturduysa bekleyen girişlere ve oturum
        // anahtarına dokunabilir. Yalnızca bu sürecin kullanıcısına aitse kullanılır.
        if (self::ayar()['depo_varsayilan'] && DIRECTORY_SEPARATOR === '/' && !self::klasorOzelMi($d)) {
            throw new RuntimeException("depo klasörü ($d) başka kullanıcılara açık ya da başkasına ait; onu silin ya da 'depo_klasoru' ile yalnızca sitenin okuyabildiği bir klasör verin");
        }
        return $d;
    }

    /** Klasör yalnızca bu sürecin kullanıcısına mı açık (grup ve diğerleri hiçbir izne sahip değil). */
    private static function klasorOzelMi(string $d): bool
    {
        clearstatcache(true, $d);
        $izin = @fileperms($d);
        if ($izin === false || ($izin & 0077) !== 0) {
            return false;
        }
        return !function_exists('posix_geteuid') || @fileowner($d) === posix_geteuid();
    }

    /** İşlemi depo kilidiyle çalıştırır. */
    private static function kilitli(callable $f)
    {
        $kilit = fopen(self::depoKlasoru() . DIRECTORY_SEPARATOR . 'kilit', 'c');
        flock($kilit, LOCK_EX);
        try {
            return $f(self::depoKlasoru() . DIRECTORY_SEPARATOR);
        } finally {
            flock($kilit, LOCK_UN);
            fclose($kilit);
        }
    }

    private static function kayitOku(string $d, string $id): ?array
    {
        if (!preg_match('/^[A-Za-z0-9_-]{8,64}$/', $id) || !is_file($d . "i-$id.json")) {
            return null;
        }
        $k = json_decode((string)file_get_contents($d . "i-$id.json"), true);
        return is_array($k) ? $k : null;
    }

    private static function kayitYaz(string $d, array $k): void
    {
        file_put_contents($d . 'i-' . $k['istek']['id'] . '.json', self::json($k), LOCK_EX);
    }

    // ── Uç noktalar ──

    private static function yanit(int $kod, array $v, array $basliklar = []): void
    {
        if (!headers_sent()) {
            http_response_code($kod);
            header('Content-Type: application/json; charset=utf-8');
            header('Cache-Control: no-store');
            header('X-Content-Type-Options: nosniff');
            foreach ($basliklar as $b) {
                header($b);
            }
        }
        echo self::json($v);
    }

    private static function hata(int $kod, string $hata, string $ileti): void
    {
        self::yanit($kod, ['hata' => $hata, 'ileti' => $ileti]);
    }

    private static function cerez(): string
    {
        $c = (string)($_COOKIE[self::CEREZ] ?? '');
        return (strlen($c) >= 32 && strlen($c) <= 64 && preg_match('/^[A-Za-z0-9_-]+$/', $c)) ? $c : '';
    }

    private static function cerezTutar(array $k): bool
    {
        $c = self::cerez();
        return $c !== '' && hash_equals((string)($k['tarayici_ozeti'] ?? ''), hash('sha256', $c));
    }

    private static function acikMi(array $k): bool
    {
        return ($k['durum'] ?? '') === 'bekliyor' && self::simdi() <= self::isoCoz((string)$k['istek']['bitis']);
    }

    private static function beklenen(): array
    {
        $a = self::ayar();
        return ['koken' => $a['koken'], 'alan' => $a['alan'], 'yalniz_yerel' => $a['yalniz_yerel'], 'zorunlu' => $a['zorunlu']];
    }

    /**
     * Uç noktayı işler (dosya doğrudan istendiğinde kendiliğinden çağrılır).
     * $u verilmezse uç ?u= parametresinden okunur (yol biçimli uçlarda verilir).
     */
    public static function isle(?string $u = null): void
    {
        try {
            $a = self::ayar();
            $u = $u ?? (string)($_GET['u'] ?? '');
            $yontemler = ['kesif' => 'GET', 'baslat' => 'POST', 'istek' => 'GET', 'yanit' => 'POST', 'durum' => 'GET', 'dogrula' => 'POST', 'saglik' => 'GET'];
            if ($a['oturum']) {
                $yontemler += ['ben' => 'GET', 'cikis' => 'POST'];
            }
            if (!isset($yontemler[$u])) {
                http_response_code(404);
                echo '404';
                return;
            }
            $yontem = (string)($_SERVER['REQUEST_METHOD'] ?? 'GET');
            if ($yontem !== $yontemler[$u] && !($yontemler[$u] === 'GET' && $yontem === 'HEAD')) {
                self::hata(405, 'bicim', 'yalnızca ' . $yontemler[$u]);
                return;
            }
            if (($u === 'baslat' || $u === 'dogrula') && self::yabanciKoken()) {
                self::hata(403, 'koken', 'giriş yalnızca bu sitenin sayfasından yapılabilir');
                return;
            }
            $govde = '';
            if ($yontem === 'POST') {
                if ((int)($_SERVER['CONTENT_LENGTH'] ?? 0) > self::GOVDE_SINIRI) {
                    self::hata(413, 'bicim', 'gövde çok büyük');
                    return;
                }
                $govde = (string)file_get_contents('php://input', false, null, 0, self::GOVDE_SINIRI);
            }
            switch ($u) {
                case 'kesif':
                    if (!headers_sent()) {
                        header('Access-Control-Allow-Origin: *');
                    }
                    self::yanit(200, json_decode(self::kesifBelgesi(), true));
                    return;
                case 'saglik':
                    self::yanit(200, ['surum' => self::SURUM, 'koken' => $a['koken'], 'alan' => $a['alan'], 'saat' => self::simdi(), 'kesif' => true,
                        'oturum' => $a['oturum'] ? 'kalici' : 'yok', 'sodium' => function_exists('sodium_crypto_sign_verify_detached')], ['Access-Control-Allow-Origin: *']);
                    return;
                case 'baslat':
                    self::baslat();
                    return;
                case 'istek':
                    self::istekGetir();
                    return;
                case 'yanit':
                    self::yanitAl($govde);
                    return;
                case 'durum':
                    self::durum();
                    return;
                case 'dogrula':
                    self::dogrula($govde);
                    return;
                case 'ben':
                    self::yanit(200, ['kullanici' => self::kullanici()]);
                    return;
                case 'cikis':
                    self::cikis();
                    return;
            }
        } catch (Throwable $e) {
            // Ayrıntı (klasör yolları…) yanıtta değil, sunucu günlüğünde.
            error_log('and-giris: ' . get_class($e) . ': ' . $e->getMessage() . ' (' . $e->getFile() . ':' . $e->getLine() . ')');
            self::hata(500, 'sunucu', 'sunucu hatası');
        }
    }

    /**
     * Süresi geçen kayıtları ve IP sayaçlarını siler, kayıt sayısını sınırda
     * tutar (en eski düşer). Dakikada bir ya da depo dolunca çalışır.
     */
    private static function depoyuAyikla(string $d): void
    {
        $dosyalar = glob($d . 'i-*.json') ?: [];
        $simdi = time();
        $sinir = self::ayar()['depo_siniri'];
        $isaret = $d . 'ayiklandi';
        if (count($dosyalar) < $sinir && is_file($isaret) && (int)@filemtime($isaret) > $simdi - 60) {
            return;
        }
        @touch($isaret);
        $zamanlar = [];
        foreach ($dosyalar as $f) {
            $zamanlar[$f] = (int)@filemtime($f);
        }
        asort($zamanlar);
        $fazla = count($zamanlar) - $sinir + 1; // yeni kayda yer açılır
        foreach ($zamanlar as $f => $t) {
            if ($t >= $simdi - 2 * self::ISTEK_OMRU && $fazla <= 0) {
                break;
            }
            $eski = json_decode((string)@file_get_contents($f), true);
            $n = self::kodNormalize((string)($eski['istek']['kod'] ?? ''));
            if ($n) {
                @unlink($d . "k-$n.txt");
            }
            @unlink($f);
            $fazla--;
        }
        foreach (glob($d . 'ip-*.json') ?: [] as $f) {
            if ((int)@filemtime($f) < $simdi - 120) {
                @unlink($f);
            }
        }
    }

    /** IP sayacının anahtarı: IPv4 adresinin kendisi, IPv6'da /64 ağı. */
    private static function ipAnahtari(string $ip): string
    {
        $b = @inet_pton($ip);
        if ($b === false) {
            return $ip;
        }
        if (strlen($b) === 16 && substr($b, 0, 12) === str_repeat("\0", 10) . "\xff\xff") {
            return (string)inet_ntop(substr($b, 12));
        }
        if (strlen($b) === 16) {
            return inet_ntop(substr($b, 0, 8) . str_repeat("\0", 8)) . '/64';
        }
        return (string)inet_ntop($b);
    }

    private static function baslat(): void
    {
        $a = self::ayar();
        $simdi = self::simdi();
        $ist = ['surum' => self::SURUM, 'id' => self::b64u(random_bytes(16)), 'nonce' => self::b64u(random_bytes(32)), 'koken' => $a['koken'], 'alan' => $a['alan']];
        if ($a['ad'] !== '') {
            $ist['ad'] = $a['ad'];
        }
        $ist['istenenler'] = $a['istenenler'];
        $ist['zorunlu'] = $a['zorunlu'];
        $ist['kod'] = self::kodUret();
        $ist['bitis'] = self::iso($simdi + self::ISTEK_OMRU);
        $cerez = self::cerez() ?: self::b64u(random_bytes(32));
        self::kilitli(function (string $d) use ($ist, $cerez) {
            self::depoyuAyikla($d);
            self::kayitYaz($d, ['istek' => $ist, 'tarayici_ozeti' => hash('sha256', $cerez), 'durum' => 'bekliyor', 'kullanici' => null, 'denemeler' => 0]);
            file_put_contents($d . 'k-' . self::kodNormalize($ist['kod']) . '.txt', $ist['id'], LOCK_EX);
        });
        $k = self::kesifBilgisi();
        setcookie(self::CEREZ, $cerez, ['expires' => time() + self::ISTEK_OMRU, 'path' => $k['cerez_yolu'], 'httponly' => true,
            'samesite' => 'Lax', 'secure' => strncmp($a['koken'], 'https://', 8) === 0]);
        self::yanit(200, ['istek' => $ist, 'kesif' => $k['kesif'], 'kesif_yolu' => $k['kesif_yolu']]);
    }

    private static function istekGetir(): void
    {
        $sonuc = self::kilitli(function (string $d) {
            $ip = hash('sha1', self::ipAnahtari((string)($_SERVER['REMOTE_ADDR'] ?? '')));
            $s = self::simdi();
            $ipDosya = $d . "ip-$ip.json";
            $son = array_values(array_filter(is_file($ipDosya) ? (json_decode((string)file_get_contents($ipDosya), true) ?: []) : [],
                function ($t) use ($s) { return $s - (int)$t < 60; }));
            if (count($son) >= self::IP_DAKIKA_SINIRI) {
                return [429, ['hata' => 'sinir', 'ileti' => 'çok fazla kod denemesi; bir dakika sonra yeniden dene']];
            }
            $son[] = $s;
            file_put_contents($ipDosya, json_encode($son));
            $kod = self::kodNormalize((string)($_GET['kod'] ?? ''));
            if ($kod === null || !is_file($d . "k-$kod.txt")) {
                return [404, ['hata' => 'bulunamadi', 'ileti' => 'bu kodla açık bir giriş isteği yok']];
            }
            $k = self::kayitOku($d, trim((string)file_get_contents($d . "k-$kod.txt")));
            if ($k === null || !self::acikMi($k)) {
                return [404, ['hata' => 'bulunamadi', 'ileti' => 'bu kodla açık bir giriş isteği yok']];
            }
            $k['denemeler'] = (int)($k['denemeler'] ?? 0) + 1;
            self::kayitYaz($d, $k);
            if ($k['denemeler'] > self::KOD_DENEME_SINIRI) {
                return [429, ['hata' => 'sinir', 'ileti' => 'bu kod çok kez denendi; sayfada girişi yeniden başlat']];
            }
            return [200, ['istek' => $k['istek']]];
        });
        self::yanit($sonuc[0], $sonuc[1]);
    }

    /** Gövdedeki {"belge": …}'yi ve ait olduğu kaydı bulur; hata varsa yazar ve null döner. */
    private static function belgeOku(string $d, string $govde): ?array
    {
        $g = json_decode($govde, true);
        if (!is_array($g) || !is_string($g['belge'] ?? null) || $g['belge'] === '') {
            self::hata(400, 'bicim', 'gövde {"belge": "…"} olmalı');
            return null;
        }
        try {
            $y = self::belgeAyristir($g['belge']);
        } catch (AndGirisHatasi $e) {
            self::hata(400, $e->kod, $e->getMessage());
            return null;
        }
        $k = self::kayitOku($d, (string)($y['istek'] ?? ''));
        if ($k === null) {
            self::hata(400, 'istek', self::ILETILER['istek']);
            return null;
        }
        return [$g['belge'], $k];
    }

    private static function yanitAl(string $govde): void
    {
        self::kilitli(function (string $d) use ($govde) {
            $o = self::belgeOku($d, $govde);
            if ($o === null) {
                return;
            }
            [$belge, $k] = $o;
            if (!self::acikMi($k)) {
                self::hata(400, 'istek', 'bu istek artık açık değil');
                return;
            }
            try {
                $kul = self::belgeDogrula($belge, self::beklenen(), $k['istek'], self::simdi());
            } catch (AndGirisHatasi $e) {
                self::hata(400, $e->kod, $e->getMessage());
                return;
            }
            $k['durum'] = 'tamam';
            $k['kullanici'] = $kul;
            self::kayitYaz($d, $k);
            self::yanit(200, ['durum' => 'tamam']);
        });
    }

    /** Kullanıcıyı siteye verir; başarıda true. */
    private static function girisYap(string $d, array $k, array $kul): bool
    {
        $k['durum'] = 'kullanildi';
        $k['kullanici'] = $kul;
        self::kayitYaz($d, $k);
        $a = self::ayar();
        try {
            if ($a['giris_yapildi'] !== null) {
                ($a['giris_yapildi'])($kul);
            }
        } catch (Throwable $e) {
            self::hata(403, 'site', $e->getMessage());
            return false;
        }
        if ($a['oturum']) {
            self::oturumAc($kul);
        }
        return true;
    }

    private static function durum(): void
    {
        self::kilitli(function (string $d) {
            $k = self::kayitOku($d, (string)($_GET['id'] ?? ''));
            if ($k === null) {
                self::hata(404, 'bulunamadi', 'istek bulunamadı');
                return;
            }
            if (!self::cerezTutar($k)) {
                self::hata(403, 'cerez', 'bu giriş bu tarayıcıda başlatılmadı');
                return;
            }
            if (($k['durum'] ?? '') === 'tamam' && is_array($k['kullanici'] ?? null)) {
                if (self::girisYap($d, $k, $k['kullanici'])) {
                    self::yanit(200, ['durum' => 'tamam', 'kullanici' => $k['kullanici']]);
                }
                return;
            }
            self::yanit(200, ['durum' => self::acikMi($k) ? 'bekliyor' : 'suresi_doldu']);
        });
    }

    private static function dogrula(string $govde): void
    {
        self::kilitli(function (string $d) use ($govde) {
            $o = self::belgeOku($d, $govde);
            if ($o === null) {
                return;
            }
            [$belge, $k] = $o;
            if (!self::cerezTutar($k)) {
                self::hata(403, 'cerez', 'bu giriş bu tarayıcıda başlatılmadı');
                return;
            }
            if (($k['durum'] ?? '') !== 'bekliyor') {
                self::hata(400, 'istek', 'bu istek zaten kullanıldı');
                return;
            }
            try {
                $kul = self::belgeDogrula($belge, self::beklenen(), $k['istek'], self::simdi());
            } catch (AndGirisHatasi $e) {
                self::hata(400, $e->kod, $e->getMessage());
                return;
            }
            if (self::girisYap($d, $k, $kul)) {
                self::yanit(200, ['kullanici' => $kul]);
            }
        });
    }
}

}

// Ayar dosyası (sitenin kendi ayarları) yanındaysa yükle.
if (!AndGiris::ayarlandiMi() && is_file(__DIR__ . '/and-giris-ayar.php')) {
    require_once __DIR__ . '/and-giris-ayar.php';
}

// Ön denetleyici: bu dosya tarayıcıdan ya da AND'dan doğrudan istendiyse uç noktayı işle.
if (PHP_SAPI !== 'cli' && isset($_SERVER['SCRIPT_FILENAME']) && @realpath((string)$_SERVER['SCRIPT_FILENAME']) === __FILE__) {
    if (!AndGiris::ayarlandiMi()) {
        http_response_code(500);
        header('Content-Type: application/json; charset=utf-8');
        echo json_encode(['hata' => 'sunucu', 'ileti' => 'and-giris-ayar.php bulunamadı: and-giris.php\'nin yanına yaz (and-giris-ayar.ornek.php\'ye bak)'], JSON_UNESCAPED_UNICODE);
        exit;
    }
    AndGiris::isle();
    exit;
}
