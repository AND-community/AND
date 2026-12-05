<?php
// test-yardimci.php — PHP ve WordPress testlerinin ortak yardımcıları: denetim
// sayacı ve AND'ın yerine belge üreten imzalayıcı (Go'daki BelgeUret'in aynısı).

declare(strict_types=1);

$hatalar = 0;
$sayac = 0;
function esit($beklenen, $gercek, string $ad): void
{
    global $hatalar, $sayac;
    $sayac++;
    if ($beklenen !== $gercek) {
        $hatalar++;
        fwrite(STDERR, "HATA: $ad\n  beklenen: " . var_export($beklenen, true) . "\n  gerçek:   " . var_export($gercek, true) . "\n");
    }
}

// ── AND'ın yerine geçen test yardımcısı (Go'daki BelgeUret'in aynısı) ──

function b64u(string $b): string { return rtrim(strtr(base64_encode($b), '+/', '-_'), '='); }

function siteTohumu(string $tohum, string $alan): string
{
    return hash_hmac('sha256', "AND-GIRIS/site-anahtari/1\x00" . $alan, $tohum, true);
}

function acikAnahtar(string $tohum): string
{
    return sodium_crypto_sign_publickey(sodium_crypto_sign_seed_keypair($tohum));
}

function imzala(string $tohum, string $mesaj): string
{
    return sodium_crypto_sign_detached($mesaj, sodium_crypto_sign_secretkey(sodium_crypto_sign_seed_keypair($tohum)));
}

function belgeUretTest(string $tohumHex, string $peer, string $ad, array $istek, string $kanal, array $paylasim, int $simdi): string
{
    $tohum = hex2bin($tohumHex);
    $st = siteTohumu($tohum, $istek['alan']);
    $sub = b64u(acikAnahtar($st));
    $yuk = ['surum' => 1, 'iss' => 'and', 'sub' => $sub, 'aud' => $istek['koken'], 'alan' => $istek['alan'], 'istek' => $istek['id'],
        'nonce' => $istek['nonce'], 'kanal' => $kanal, 'iat' => $simdi, 'exp' => $simdi + 120];
    if (!empty($paylasim['ad']) && in_array('ad', $istek['istenenler'], true)) {
        $kirpik = mb_substr(preg_replace('/^\s+|\s+$/u', '', $ad), 0, 64, 'UTF-8');
        if ($kirpik !== '') {
            $yuk['name'] = $kirpik;
        }
    }
    if (!empty($paylasim['and_kimligi']) && in_array('and_kimligi', $istek['istenenler'], true)) {
        $yuk['and_id'] = $peer;
        $yuk['and_kanit'] = b64u(imzala($tohum, "AND-GIRIS-KIMLIK/1\x00" . $istek['alan'] . "\x00" . $sub));
    }
    $girdi = b64u('{"alg":"EdDSA","typ":"and-giris+jwt"}') . '.' . b64u(json_encode($yuk, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES));
    return $girdi . '.' . b64u(imzala($st, $girdi));
}
