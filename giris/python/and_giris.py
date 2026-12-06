"""and_giris.py — AND ile Giriş, Python sunucu kütüphanesi (protokol 1).

Bağımlılıksız, tek dosya, Python 3.9+. Ed25519 doğrulaması saf Python'dur
(RFC 8032); ``cryptography`` paketi kuruluysa o kullanılır.

WSGI::

    from and_giris import AndGiris
    giris = AndGiris(koken='https://ornek.com', ad='Örnek Mağaza')
    application = giris.wsgi_sarmala(sitenin_uygulamasi)
    # Sayfada: kullanici = giris.kullanici(environ)  → None ya da {'kimlik', 'ad', …}

giris_yapildi verilmezse kütüphane ziyaretçiyi kendisi oturumda tutar (imzalı
and_giris_oturum çerezi); sitenin kendi hesapları varsa giris_yapildi(kullanici,
istek) hesabı bulur ya da açar.

Flask::

    app.register_blueprint(giris.flask_blueprint())   # giris_yapildi içinde flask.session kullanılabilir

Django (urls.py)::

    urlpatterns = [*giris.django_urlpatterns(), ...]   # giris_yapildi(kullanici, request) içinde login()

Protokol: https://github.com/AND-community/AND/blob/main/giris/PROTOKOL.md
Lisans: MIT (giris/LICENSE).
"""

import base64
import hashlib
import hmac
import ipaddress
import json
import os
import threading
import time
from datetime import datetime, timezone
from http.cookies import SimpleCookie
from urllib.parse import parse_qs, urlsplit

__all__ = ['AndGiris', 'belge_dogrula', 'bellek_depo', 'kod_normalize', 'GirisHatasi', 'HATA_KODLARI']

SURUM = 1
KANAL_YEREL = 'yerel'
KANAL_BAGLANTI = 'baglanti'
ISTENEN_AD = 'ad'
ISTENEN_AND = 'and_kimligi'
BELGE_OMRU = 120
ISTEK_OMRU = 600
SAAT_PAYI = 60
AD_SINIRI = 64
GOVDE_SINIRI = 16 * 1024
KOD_DENEME_SINIRI = 5
IP_DAKIKA_SINIRI = 30
BELLEK_DEPO_SINIRI = 10000
CEREZ = 'and_giris'
OTURUM_CEREZI = 'and_giris_oturum'
OTURUM_OMRU = 30 * 86400
ANAHTAR_SINIRI = 32
CROCKFORD = '0123456789ABCDEFGHJKMNPQRSTVWXYZ'
BASE58 = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz'
PEER_ONEKI = bytes([0x00, 0x24, 0x08, 0x01, 0x12, 0x20])

HATA_KODLARI = ('bicim', 'imza', 'koken', 'alan', 'istek', 'saat', 'kanal', 'eksik', 'kanit')

ILETILER = {
    'bicim': 'belge biçimi geçersiz',
    'imza': 'belgenin imzası geçersiz',
    'koken': 'belge bu site için değil',
    'alan': 'belgenin alanı bu sitenin alanı değil',
    'istek': 'belge bu giriş isteğine ait değil ya da istek geçersiz',
    'saat': 'belgenin zamanı geçersiz: bilgisayarın saati yanlış olabilir',
    'kanal': 'bu site yalnızca yerel bağlantıyla girişe izin veriyor',
    'eksik': 'sitenin zorunlu tuttuğu bilgi paylaşılmadı',
    'kanit': 'AND kimliği kanıtı geçersiz',
}


class GirisHatasi(Exception):
    """Doğrulama hatası; ``kod`` HATA_KODLARI'ndan biridir."""

    def __init__(self, kod, ek=''):
        super().__init__(ILETILER[kod] + (': ' + ek if ek else ''))
        self.kod = kod


# ── Ed25519 (RFC 8032 başvuru algoritması; yalnızca doğrulama) ──

_p = 2 ** 255 - 19
_L = 2 ** 252 + 27742317777372353535851937790883648493
_d = -121665 * pow(121666, _p - 2, _p) % _p
_kok_m1 = pow(2, (_p - 1) // 4, _p)


def _nokta_topla(P, Q):
    A, B = (P[1] - P[0]) * (Q[1] - Q[0]) % _p, (P[1] + P[0]) * (Q[1] + Q[0]) % _p
    C, D = 2 * P[3] * Q[3] * _d % _p, 2 * P[2] * Q[2] % _p
    E, F, G, H = B - A, D - C, D + C, B + A
    return (E * F % _p, G * H % _p, F * G % _p, E * H % _p)


def _nokta_carp(s, P):
    Q = (0, 1, 1, 0)
    while s > 0:
        if s & 1:
            Q = _nokta_topla(Q, P)
        P = _nokta_topla(P, P)
        s >>= 1
    return Q


def _nokta_esit(P, Q):
    return (P[0] * Q[2] - Q[0] * P[2]) % _p == 0 and (P[1] * Q[2] - Q[1] * P[2]) % _p == 0


def _x_bul(y, isaret):
    if y >= _p:
        return None
    x2 = (y * y - 1) * pow(_d * y * y + 1, _p - 2, _p)
    if x2 == 0:
        return None if isaret else 0
    x = pow(x2, (_p + 3) // 8, _p)
    if (x * x - x2) % _p != 0:
        x = x * _kok_m1 % _p
    if (x * x - x2) % _p != 0:
        return None
    if (x & 1) != isaret:
        x = _p - x
    return x


_gy = 4 * pow(5, _p - 2, _p) % _p
_gx = _x_bul(_gy, 0)
_G = (_gx, _gy, 1, _gx * _gy % _p)


def _nokta_sikistir(P):
    zinv = pow(P[2], _p - 2, _p)
    x, y = P[0] * zinv % _p, P[1] * zinv % _p
    return int.to_bytes(y | ((x & 1) << 255), 32, 'little')


def _nokta_coz(s):
    if len(s) != 32:
        return None
    y = int.from_bytes(s, 'little')
    isaret = y >> 255
    y &= (1 << 255) - 1
    x = _x_bul(y, isaret)
    if x is None:
        return None
    return (x, y, 1, x * y % _p)


def _saf_dogrula(acik, mesaj, imza):
    if len(acik) != 32 or len(imza) != 64:
        return False
    A = _nokta_coz(acik)
    R = _nokta_coz(imza[:32])
    if A is None or R is None:
        return False
    s = int.from_bytes(imza[32:], 'little')
    if s >= _L:
        return False
    h = int.from_bytes(hashlib.sha512(imza[:32] + acik + mesaj).digest(), 'little') % _L
    return _nokta_esit(_nokta_carp(s, _G), _nokta_topla(R, _nokta_carp(h, A)))


try:  # cryptography kuruluysa (çok daha hızlı) onu kullan.
    from cryptography.exceptions import InvalidSignature
    from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey

    def _cryptography_dogrula(acik, mesaj, imza):
        try:
            Ed25519PublicKey.from_public_bytes(acik).verify(imza, mesaj)
            return True
        except (InvalidSignature, ValueError):
            return False
except ImportError:  # pragma: no cover - ortama bağlı
    _cryptography_dogrula = None


def _ed25519_dogrula(acik, mesaj, imza):
    if _cryptography_dogrula is not None:
        return _cryptography_dogrula(acik, mesaj, imza)
    return _saf_dogrula(acik, mesaj, imza)


# ── Yardımcılar ──

def _b64u(b):
    return base64.urlsafe_b64encode(b).rstrip(b'=').decode('ascii')


def _b64u_coz(s):
    if not isinstance(s, str) or any(c not in 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_' for c in s):
        return None
    try:
        return base64.urlsafe_b64decode(s + '=' * (-len(s) % 4))
    except ValueError:
        return None


def _rastgele(n):
    return _b64u(os.urandom(n))


def _yerel_ad(h):
    return h in ('localhost', '127.0.0.1', '[::1]', '::1')


def _koken_normalize(s, gelistirici):
    """Kökeni karşılaştırılabilir biçime getirir (bkz. Go KokenNormalize)."""
    u = urlsplit(str(s or '').strip())
    try:
        port = u.port
    except ValueError:
        raise ValueError('köken bir adres olmalı (ör. https://ornek.com): %r' % s)
    host = (u.hostname or '').lower()
    if not host or u.username or u.password or u.path not in ('', '/') or u.query or u.fragment:
        raise ValueError('köken yalnızca şema ve ana bilgisayardan oluşur (ör. https://ornek.com): %r' % s)
    sema = u.scheme.lower()
    if sema == 'http' and _yerel_ad(host) and not gelistirici:
        raise ValueError('http://%s yalnızca geliştirici kipinde kullanılabilir' % host)
    if not (sema == 'https' or (sema == 'http' and gelistirici and _yerel_ad(host))):
        raise ValueError('köken https:// ile başlamalı: %r' % s)
    if (sema == 'https' and port == 443) or (sema == 'http' and port == 80):
        port = None
    if ':' in host:
        host = '[' + host + ']'
    return '%s://%s%s' % (sema, host, ':%d' % port if port else '')


def _ana_bilgisayar(koken):
    return (urlsplit(koken).hostname or '').lower()


def _alan_denetle(koken, alan):
    host = _ana_bilgisayar(koken)
    if not alan:
        raise ValueError('alan boş olamaz')
    if host != alan and not host.endswith('.' + alan):
        raise ValueError('alan (%s) kökenin ana bilgisayarı (%s) ya da onun üst alanı olmalı' % (alan, host))
    if '.' not in alan and not _yerel_ad(alan):
        raise ValueError('alan (%s) herkese açık bir sonek; kendi alan adını kullan' % alan)


def _kod_uret():
    v = int.from_bytes(os.urandom(5), 'big')
    k = ''
    for _ in range(8):
        k = CROCKFORD[v & 31] + k
        v >>= 5
    return k[:4] + '-' + k[4:]


def kod_normalize(s):
    """Kullanıcının yazdığı kodu normalleştirir (k7q4 m2xd → K7Q4M2XD); geçersizse None.

    Kendi deposunu yazan site, kaydederken istek['kod']'u bununla normalleştirir.
    """
    out = ''
    for c in str(s or '').upper():
        if c in '- ':
            continue
        c = {'O': '0', 'I': '1', 'L': '1'}.get(c, c)
        if c not in CROCKFORD:
            return None
        out += c
    return out if len(out) == 8 else None


def _base58_coz(s):
    if not isinstance(s, str) or not s or len(s) > 128:
        return None
    n = 0
    for c in s:
        i = BASE58.find(c)
        if i < 0:
            return None
        n = n * 58 + i
    govde = n.to_bytes((n.bit_length() + 7) // 8, 'big') if n else b''
    sifir = len(s) - len(s.lstrip('1'))
    return b'\x00' * sifir + govde


def _peer_anahtari(peer_id):
    b = _base58_coz(peer_id)
    if b is None or len(b) != len(PEER_ONEKI) + 32 or not b.startswith(PEER_ONEKI):
        return None
    return b[len(PEER_ONEKI):]


def _kanit_dogrula(peer_id, alan, sub, kanit):
    acik = _peer_anahtari(peer_id)
    if acik is None:
        raise GirisHatasi('kanit', 'Peer ID bir Ed25519 AND kimliği değil')
    imza = _b64u_coz(kanit)
    veri = b'AND-GIRIS-KIMLIK/1\x00' + alan.encode('utf-8') + b'\x00' + sub.encode('utf-8')
    if imza is None or len(imza) != 64 or not _ed25519_dogrula(acik, veri, imza):
        raise GirisHatasi('kanit', 'kanıt AND kimliğiyle doğrulanmadı')


def _ad_kirp(ad):
    return str(ad or '').strip()[:AD_SINIRI]


def _iso(t):
    return datetime.fromtimestamp(int(t), timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')


def _iso_coz(s):
    s = str(s).replace('Z', '+00:00')
    if '.' in s:  # Go en çok 9 basamak yazabilir; Python 6 alır.
        bas, _, son = s.partition('.')
        basamak = ''.join(c for c in son if c.isdigit())
        s = bas + '.' + basamak[:6].ljust(6, '0') + son[len(basamak):]
    return datetime.fromisoformat(s).timestamp()


def _istek_uret(koken, alan, ad, istenenler, zorunlu, simdi):
    ist = {'surum': SURUM, 'id': _rastgele(16), 'nonce': _rastgele(32), 'koken': koken, 'alan': alan}
    a = _ad_kirp(ad)
    if a:
        ist['ad'] = a
    ist['istenenler'] = list(istenenler)
    ist['zorunlu'] = list(zorunlu)
    ist['kod'] = _kod_uret()
    ist['bitis'] = _iso(int(simdi) + ISTEK_OMRU)
    return ist


def _belge_ayristir(belge):
    p = str(belge or '').split('.')
    if len(p) != 3:
        raise GirisHatasi('bicim', 'üç parça değil')
    try:
        baslik = json.loads(_b64u_coz(p[0]).decode('utf-8'))
    except Exception:
        raise GirisHatasi('bicim', 'başlık')
    if not isinstance(baslik, dict) or baslik.get('alg') != 'EdDSA' or baslik.get('typ') != 'and-giris+jwt':
        raise GirisHatasi('bicim', 'başlık alg=EdDSA, typ=and-giris+jwt olmalı')
    try:
        yuk = json.loads(_b64u_coz(p[1]).decode('utf-8'))
    except Exception:
        raise GirisHatasi('bicim', 'yük')
    if not isinstance(yuk, dict):
        raise GirisHatasi('bicim', 'yük')
    acik = _b64u_coz(yuk.get('sub'))
    if acik is None or len(acik) != 32:
        raise GirisHatasi('bicim', 'sub bir Ed25519 açık anahtarı değil')
    imza = _b64u_coz(p[2])
    if imza is None or len(imza) != 64:
        raise GirisHatasi('bicim', 'imza')
    if not _ed25519_dogrula(acik, (p[0] + '.' + p[1]).encode('ascii'), imza):
        raise GirisHatasi('imza')
    return yuk


def belge_dogrula(belge, beklenen, istek, simdi=None):
    """Giriş belgesini doğrular.

    beklenen: {'koken', 'alan', 'yalniz_yerel', 'zorunlu'}; istek: sitenin
    sakladığı istek; simdi: Unix saniyesi. Sonuç: {'kimlik', 'ad'?,
    'and_kimligi'?, 'kanal'}; hata: GirisHatasi (.kod). İsteği "kullanıldı"
    işaretlemek çağıranın işidir.
    """
    simdi = int(time.time() if simdi is None else simdi)
    y = _belge_ayristir(belge)

    def tamsayi(x):
        return isinstance(x, int) and not isinstance(x, bool)

    if (y.get('iss') != 'and' or y.get('surum') != SURUM or y.get('kanal') not in (KANAL_YEREL, KANAL_BAGLANTI)
            or not tamsayi(y.get('iat')) or not tamsayi(y.get('exp')) or y['exp'] < y['iat'] or y['exp'] - y['iat'] > BELGE_OMRU):
        raise GirisHatasi('bicim', 'yük alanları')
    koken = beklenen.get('koken', '')
    try:
        koken = _koken_normalize(koken, True)
    except ValueError:
        pass
    if y.get('aud') != koken:
        raise GirisHatasi('koken', 'belge %s için, bu site %s' % (y.get('aud'), koken))
    alan = str(beklenen.get('alan') or istek.get('alan') or '').lower()
    if y.get('alan') != alan:
        raise GirisHatasi('alan', 'belge %s, beklenen %s' % (y.get('alan'), alan))
    if not istek.get('id') or not istek.get('nonce') or y.get('istek') != istek['id'] or y.get('nonce') != istek['nonce']:
        raise GirisHatasi('istek')
    if y['iat'] > simdi + SAAT_PAYI or y['exp'] < simdi - SAAT_PAYI:
        raise GirisHatasi('saat', 'belge %s, sunucu %s' % (_iso(y['iat']), _iso(simdi)))
    if istek.get('bitis') and simdi > _iso_coz(istek['bitis']) + SAAT_PAYI:
        raise GirisHatasi('istek', 'isteğin süresi doldu')
    if beklenen.get('yalniz_yerel') and y['kanal'] != KANAL_YEREL:
        raise GirisHatasi('kanal')
    if y.get('and_id') or y.get('and_kanit'):
        _kanit_dogrula(y.get('and_id') or '', y['alan'], y['sub'], y.get('and_kanit') or '')
    for z in beklenen.get('zorunlu') or ():
        if (z == ISTENEN_AD and not y.get('name')) or (z == ISTENEN_AND and not y.get('and_id')):
            raise GirisHatasi('eksik', z)
    k = {'kimlik': y['sub']}
    if y.get('name'):
        k['ad'] = y['name']
    if y.get('and_id'):
        k['and_kimligi'] = y['and_id']
    k['kanal'] = y['kanal']
    return k


# ── Depo ──

class bellek_depo:
    """Tek süreçli siteler için bellek içi depo. Çok süreçli siteler aynı
    yöntemleri (kaydet, id, kod, guncelle) kendi veritabanlarıyla verir;
    kod, istek['kod']'un kod_normalize edilmiş hâlidir. En çok
    BELLEK_DEPO_SINIRI kayıt tutar: dolunca en eski kayıt düşer."""

    def __init__(self):
        self._kilit = threading.Lock()
        self._id = {}
        self._kod = {}
        self._eklendi = {}

    def kaydet(self, k):
        with self._kilit:
            simdi = time.time()
            # Kayıtlar eklenme sırasıyla eskir: baştan, eskimemiş ilk kayda dek ayıkla.
            while self._eklendi:
                i, t = next(iter(self._eklendi.items()))
                if simdi - t <= 2 * ISTEK_OMRU and len(self._id) < BELLEK_DEPO_SINIRI:
                    break
                n = kod_normalize(self._id[i]['istek'].get('kod'))
                if n and self._kod.get(n) == i:
                    del self._kod[n]
                del self._id[i], self._eklendi[i]
            self._id[k['istek']['id']] = json.loads(json.dumps(k))
            self._eklendi.setdefault(k['istek']['id'], simdi)
            n = kod_normalize(k['istek'].get('kod'))
            if n:
                self._kod[n] = k['istek']['id']

    def id(self, i):
        with self._kilit:
            k = self._id.get(i)
            return json.loads(json.dumps(k)) if k else None

    def kod(self, kod):
        with self._kilit:
            i = self._kod.get(kod)
            return json.loads(json.dumps(self._id[i])) if i in self._id else None

    def guncelle(self, k):
        with self._kilit:
            self._id[k['istek']['id']] = json.loads(json.dumps(k))


# ── Site tarafı ──

class _Yanit:
    def __init__(self, kod, govde, basliklar=None):
        self.kod, self.govde, self.basliklar = kod, govde, list(basliklar or [])


_DURUM_METNI = {200: 'OK', 400: 'Bad Request', 403: 'Forbidden', 404: 'Not Found', 405: 'Method Not Allowed',
                413: 'Payload Too Large', 429: 'Too Many Requests', 500: 'Internal Server Error'}


def _json(kod, v, basliklar=None):
    b = [('Content-Type', 'application/json; charset=utf-8'), ('Cache-Control', 'no-store'),
         ('X-Content-Type-Options', 'nosniff')] + list(basliklar or [])
    return _Yanit(kod, json.dumps(v, ensure_ascii=False, separators=(',', ':')).encode('utf-8'), b)


def _hata(kod, hata, ileti):
    return _json(kod, {'hata': hata, 'ileti': ileti})


def _cerez_degeri(baslik, ad):
    """Cookie başlığından bir çerezin değeri ('' yoksa). Bozuk başka çerezler engel olmaz."""
    for p in (baslik or '').split(';'):
        k, esit, v = p.partition('=')
        if esit and k.strip() == ad:
            return v.strip()
    return ''


def _istek_cerezleri(istek):
    """Çerçevenin istek nesnesinden (WSGI environ, Django HttpRequest, Flask request) Cookie başlığı."""
    if isinstance(istek, dict):
        return istek.get('HTTP_COOKIE') or ''
    meta = getattr(istek, 'META', None)
    if isinstance(meta, dict):
        return meta.get('HTTP_COOKIE') or ''
    basliklar = getattr(istek, 'headers', None)
    if basliklar is not None:
        return basliklar.get('Cookie') or ''
    return ''


def _ip_anahtari(ip):
    """IP sayacının anahtarı: IPv4 adresinin kendisi, IPv6'da /64 ağı (bir
    bağlantı bütün bir /64'ü kullanabilir; adres değiştirerek sınır aşılmaz)."""
    try:
        a = ipaddress.ip_address(str(ip or '').split('%')[0])
    except ValueError:
        return str(ip or '')
    if a.version == 6 and a.ipv4_mapped:
        return str(a.ipv4_mapped)
    if a.version == 6:
        return str(ipaddress.ip_network('%s/64' % a, strict=False))
    return str(a)


def _oturum_anahtari_sec(verilen):
    """Hazır oturumun anahtarı: ayardan, AND_GIRIS_ANAHTAR'dan ya da bu sürece özel rastgele."""
    kaynak, ad = verilen, 'oturum_anahtari'
    if not kaynak:
        kaynak, ad = os.environ.get('AND_GIRIS_ANAHTAR'), 'AND_GIRIS_ANAHTAR'
    if not kaynak:
        return os.urandom(32), 'gecici'
    b = kaynak if isinstance(kaynak, bytes) else str(kaynak).encode('utf-8')
    if len(b) < ANAHTAR_SINIRI:
        raise ValueError('%s en az %d karakter olmalı (rastgele bir dize; üretmek için: '
                         'python -c "import secrets; print(secrets.token_urlsafe(32))")' % (ad, ANAHTAR_SINIRI))
    return b, 'kalici'


class AndGiris:
    """AND ile Giriş'in site tarafı.

    koken (zorunlu), giris_yapildi(kullanici, istek) (sitenin kendi hesapları
    için: hesabı bulur ya da açar; istek, çerçevenin istek nesnesidir — WSGI'de
    environ. Yanıta eklenecek (başlık, değer) listesi dönebilir; hata
    fırlatırsa giriş reddedilir), oturum (hazır oturum; varsayılanı
    giris_yapildi yoksa açık), oturum_anahtari (en az 32 karakter; yoksa
    AND_GIRIS_ANAHTAR, o da yoksa bu sürece özel), alan, ad, istenenler
    (['ad']), zorunlu, yalniz_yerel, onek ('/and-giris'), depo (bellek_depo()),
    gelistirici, saat (Unix saniyesi döndüren işlev).

    kullanici(istek) hazır oturumdaki kullanıcıyı ya da None verir.
    """

    _YONTEMLER = {'baslat': 'POST', 'istek': 'GET', 'yanit': 'POST', 'durum': 'GET', 'dogrula': 'POST', 'saglik': 'GET',
                  'ben': 'GET', 'cikis': 'POST'}

    def __init__(self, koken, giris_yapildi=None, alan=None, ad='', istenenler=('ad',), zorunlu=(), yalniz_yerel=False,
                 onek='/and-giris', depo=None, gelistirici=False, saat=None, oturum=None, oturum_anahtari=None):
        self.koken = _koken_normalize(koken, gelistirici)
        if giris_yapildi is not None and not callable(giris_yapildi):
            raise ValueError('giris_yapildi bir işlev olmalı')
        oturum = giris_yapildi is None if oturum is None else bool(oturum)
        if not oturum and giris_yapildi is None:
            raise ValueError('giris_yapildi işlevi gerekli (oturum=False iken doğrulanan kullanıcıyla oturumu site açar)')
        self._anahtar, self.oturum_durumu = _oturum_anahtari_sec(oturum_anahtari) if oturum else (None, 'yok')
        if not isinstance(onek, str) or not onek.startswith('/') or onek.endswith('/'):
            raise ValueError('onek "/" ile başlamalı ve onunla bitmemeli: %r' % onek)
        self.alan = str(alan or _ana_bilgisayar(self.koken)).lower()
        _alan_denetle(self.koken, self.alan)
        self.istenenler = []
        for i in istenenler or (ISTENEN_AD,):
            if i not in (ISTENEN_AD, ISTENEN_AND):
                raise ValueError('bilinmeyen istenen: %r (ad ya da and_kimligi olabilir)' % i)
            if i not in self.istenenler:
                self.istenenler.append(i)
        self.zorunlu = []
        for z in zorunlu or ():
            if z not in self.istenenler:
                raise ValueError('zorunlu %r istenenlerde yok' % z)
            if z not in self.zorunlu:
                self.zorunlu.append(z)
        self.giris_yapildi = giris_yapildi
        self.ad = _ad_kirp(ad)
        self.onek = onek
        self.depo = depo or bellek_depo()
        self.saat = saat or time.time
        self.beklenen = {'koken': self.koken, 'alan': self.alan, 'yalniz_yerel': bool(yalniz_yerel), 'zorunlu': self.zorunlu}
        self.kesif = self.koken + '/.well-known/and-giris.json'
        self.kesif_yolu = self.koken.split('://', 1)[1]
        self._guvenli = self.koken.startswith('https://')
        self._ipler = {}
        self._ip_sil = 0
        self._ip_kilit = threading.Lock()
        # Aynı isteğin kaydını okuyup güncelleyen işlemler sıraya girer:
        # eşzamanlı iki yanıt/doğrulama/yoklama tek giriş yaptırır.
        self._kilitler = [threading.Lock() for _ in range(64)]

    def _simdi(self):
        return int(self.saat())

    # İsteği çerçeveden bağımsız işler; giriş yapılacaksa (yanıt, kullanıcı)
    # döndürür, kullanıcıyı _girisi_tamamla siteye verir.
    def _isle(self, yontem, yol, sorgu, govde, cerez_basligi, ip, origin=''):
        if yol == '/.well-known/and-giris.json':
            if yontem not in ('GET', 'HEAD'):
                return _hata(405, 'bicim', 'yalnızca GET'), None
            return _json(200, {'surum': SURUM, 'ad': self.ad, 'istek_adresi': self.koken + self.onek + '/istek',
                               'yanit_adresi': self.koken + self.onek + '/yanit'},
                         [('Access-Control-Allow-Origin', '*')]), None
        if not yol.startswith(self.onek + '/'):
            return None, None
        uc = yol[len(self.onek) + 1:]
        if uc not in self._YONTEMLER or (uc in ('ben', 'cikis') and self._anahtar is None):
            return None, None
        if yontem != self._YONTEMLER[uc] and not (self._YONTEMLER[uc] == 'GET' and yontem == 'HEAD'):
            return _hata(405, 'bicim', 'yalnızca ' + self._YONTEMLER[uc]), None
        if uc == 'ben':
            return _json(200, {'kullanici': self._oturum_coz(_cerez_degeri(cerez_basligi, OTURUM_CEREZI))}), None
        if uc == 'cikis':
            return self._cikis(sorgu, origin), None
        if uc in ('baslat', 'dogrula') and self._yabanci_koken(origin):
            return _hata(403, 'koken', 'giriş yalnızca bu sitenin sayfasından yapılabilir'), None
        return getattr(self, '_' + uc)(sorgu, govde, self._cerez_oku(cerez_basligi), ip)

    def _yabanci_koken(self, origin):
        """İstek tarayıcıda başka bir siteden yapıldı mı? Origin yoksa (tarayıcı
        dışı) ya da "null"sa (Referrer-Policy: no-referrer olan sayfalar aynı
        kökende de "null" yollar) yabancı sayılmaz."""
        return bool(origin) and origin != 'null' and origin != self.koken

    def _kilit(self, i):
        return self._kilitler[hash(i) % len(self._kilitler)]

    # ── Hazır oturum: imzalı and_giris_oturum çerezi ──

    def _oturum_imzasi(self, yuk):
        veri = ('AND-GIRIS/oturum/1\x00%s\x00%s' % (self.koken, yuk)).encode('utf-8')
        return _b64u(hmac.new(self._anahtar, veri, hashlib.sha256).digest())

    def _oturum_nitelikleri(self, omur):
        return 'Path=/; Max-Age=%d; HttpOnly; SameSite=Lax%s' % (omur, '; Secure' if self._guvenli else '')

    def _oturum_cerezi(self, kul):
        v = dict(kul)
        v['bitis'] = self._simdi() + OTURUM_OMRU
        yuk = _b64u(json.dumps(v, ensure_ascii=False, separators=(',', ':')).encode('utf-8'))
        return '%s=%s.%s; %s' % (OTURUM_CEREZI, yuk, self._oturum_imzasi(yuk), self._oturum_nitelikleri(OTURUM_OMRU))

    def _oturum_coz(self, deger):
        if self._anahtar is None:
            return None
        yuk, nokta, imza = deger.partition('.')
        if not yuk or not nokta or not hmac.compare_digest(imza.encode('ascii', 'replace'), self._oturum_imzasi(yuk).encode('ascii')):
            return None
        try:
            v = json.loads((_b64u_coz(yuk) or b'').decode('utf-8'))
        except ValueError:
            return None
        if not isinstance(v, dict) or not isinstance(v.get('kimlik'), str) or type(v.get('bitis')) is not int \
                or v['bitis'] < self._simdi():
            return None
        k = {'kimlik': v['kimlik']}
        for a in ('ad', 'and_kimligi'):
            if v.get(a):
                k[a] = v[a]
        k['kanal'] = v.get('kanal')
        return k

    def kullanici(self, istek):
        """Hazır oturumdaki kullanıcı ({'kimlik', 'ad'?, 'and_kimligi'?, 'kanal'}) ya da None.

        istek: WSGI environ, Flask request ya da Django HttpRequest.
        """
        return self._oturum_coz(_cerez_degeri(_istek_cerezleri(istek), OTURUM_CEREZI))

    def _cikis(self, sorgu, origin):
        if self._yabanci_koken(origin):
            return _hata(403, 'koken', 'çıkış yalnızca bu sitenin sayfasından istenebilir')
        sonra = (sorgu.get('sonra') or ['/'])[0]
        gecerli = sonra.startswith('/') and sonra[1:2] not in ('/', '\\') and all('!' <= c <= '~' for c in sonra)
        return _Yanit(303, b'', [('Location', sonra if gecerli else '/'), ('Cache-Control', 'no-store'),
                                 ('Set-Cookie', '%s=; %s' % (OTURUM_CEREZI, self._oturum_nitelikleri(0)))])

    def _acik_mi(self, k):
        return k['durum'] == 'bekliyor' and self._simdi() <= _iso_coz(k['istek']['bitis'])

    @staticmethod
    def _ozet(s):
        return hashlib.sha256(s.encode('utf-8')).hexdigest()

    def _cerez_tutar(self, cerez, k):
        return bool(cerez) and hmac.compare_digest(self._ozet(cerez), str(k.get('tarayici_ozeti', '')))

    def _ip_siniri(self, ip):
        ip = _ip_anahtari(ip)
        s = self._simdi()
        with self._ip_kilit:
            if s - self._ip_sil >= 60:  # dakikada bir, son dakikada sorgusu olmayan IP'ler silinir
                for a in [a for a, ts in self._ipler.items() if not ts or s - ts[-1] >= 60]:
                    del self._ipler[a]
                self._ip_sil = s
            son = [t for t in self._ipler.get(ip, []) if s - t < 60]
            if len(son) >= IP_DAKIKA_SINIRI:
                self._ipler[ip] = son
                return False
            son.append(s)
            self._ipler[ip] = son
            return True

    def _baslat(self, sorgu, govde, cerez, ip):
        ist = _istek_uret(self.koken, self.alan, self.ad, self.istenenler, self.zorunlu, self._simdi())
        cerez = cerez or _rastgele(32)
        self.depo.kaydet({'istek': ist, 'tarayici_ozeti': self._ozet(cerez), 'durum': 'bekliyor', 'kullanici': None, 'denemeler': 0})
        c = '%s=%s; Path=%s; Max-Age=%d; HttpOnly; SameSite=Lax%s' % (CEREZ, cerez, self.onek, ISTEK_OMRU, '; Secure' if self._guvenli else '')
        return _json(200, {'istek': ist, 'kesif': self.kesif, 'kesif_yolu': self.kesif_yolu}, [('Set-Cookie', c)]), None

    def _istek(self, sorgu, govde, cerez, ip):
        if not self._ip_siniri(ip):
            return _hata(429, 'sinir', 'çok fazla kod denemesi; bir dakika sonra yeniden dene'), None
        kod = kod_normalize((sorgu.get('kod') or [''])[0])
        if not kod:
            return _hata(404, 'bulunamadi', 'kod geçersiz'), None
        k = self.depo.kod(kod)
        if not k or not self._acik_mi(k):
            return _hata(404, 'bulunamadi', 'bu kodla açık bir giriş isteği yok'), None
        k['denemeler'] = k.get('denemeler', 0) + 1
        self.depo.guncelle(k)
        if k['denemeler'] > KOD_DENEME_SINIRI:
            return _hata(429, 'sinir', 'bu kod çok kez denendi; sayfada girişi yeniden başlat'), None
        return _json(200, {'istek': k['istek']}), None

    def _belge_oku(self, govde):
        try:
            g = json.loads(govde.decode('utf-8') or '{}')
        except ValueError:
            g = None
        if not isinstance(g, dict) or not isinstance(g.get('belge'), str) or not g['belge']:
            return None, None, _hata(400, 'bicim', 'gövde {"belge": "…"} olmalı')
        try:
            y = _belge_ayristir(g['belge'])
        except GirisHatasi as e:
            return None, None, _hata(400, e.kod, str(e))
        return g['belge'], str(y.get('istek')), None

    def _kayitla(self, govde, f):
        """Gövdedeki belgenin kaydını isteğin kilidiyle okur ve f(belge, kayıt)'ı çalıştırır."""
        belge, i, h = self._belge_oku(govde)
        if h:
            return h, None
        with self._kilit(i):
            k = self.depo.id(i)
            if not k:
                return _hata(400, 'istek', ILETILER['istek']), None
            return f(belge, k)

    def _yanit(self, sorgu, govde, cerez, ip):
        return self._kayitla(govde, self._yanit_kayit)

    def _yanit_kayit(self, belge, k):
        if not self._acik_mi(k):
            return _hata(400, 'istek', 'bu istek artık açık değil'), None
        try:
            kul = belge_dogrula(belge, self.beklenen, k['istek'], self._simdi())
        except GirisHatasi as e:
            return _hata(400, e.kod, str(e)), None
        k['durum'], k['kullanici'] = 'tamam', kul
        self.depo.guncelle(k)
        return _json(200, {'durum': 'tamam'}), None

    def _durum(self, sorgu, govde, cerez, ip):
        i = (sorgu.get('id') or [''])[0]
        with self._kilit(i):
            return self._durum_kayit(i, cerez)

    def _durum_kayit(self, i, cerez):
        k = self.depo.id(i)
        if not k:
            return _hata(404, 'bulunamadi', 'istek bulunamadı'), None
        if not self._cerez_tutar(cerez, k):
            return _hata(403, 'cerez', 'bu giriş bu tarayıcıda başlatılmadı'), None
        if k['durum'] == 'tamam' and k.get('kullanici'):
            kul = k['kullanici']
            k['durum'] = 'kullanildi'
            self.depo.guncelle(k)
            return _json(200, {'durum': 'tamam', 'kullanici': kul}), kul
        return _json(200, {'durum': 'bekliyor' if self._acik_mi(k) else 'suresi_doldu'}), None

    def _dogrula(self, sorgu, govde, cerez, ip):
        return self._kayitla(govde, lambda belge, k: self._dogrula_kayit(belge, k, cerez))

    def _dogrula_kayit(self, belge, k, cerez):
        if not self._cerez_tutar(cerez, k):
            return _hata(403, 'cerez', 'bu giriş bu tarayıcıda başlatılmadı'), None
        if k['durum'] != 'bekliyor':
            return _hata(400, 'istek', 'bu istek zaten kullanıldı'), None
        try:
            kul = belge_dogrula(belge, self.beklenen, k['istek'], self._simdi())
        except GirisHatasi as e:
            return _hata(400, e.kod, str(e)), None
        k['durum'], k['kullanici'] = 'kullanildi', kul
        self.depo.guncelle(k)
        return _json(200, {'kullanici': kul}), kul

    def _saglik(self, sorgu, govde, cerez, ip):
        return _json(200, {'surum': SURUM, 'koken': self.koken, 'alan': self.alan, 'saat': self._simdi(), 'kesif': True,
                           'oturum': self.oturum_durumu}, [('Access-Control-Allow-Origin', '*')]), None

    def _girisi_tamamla(self, y, kul, istek):
        if kul is None:
            return y
        try:
            ek = self.giris_yapildi(kul, istek) if self.giris_yapildi else None
        except Exception as e:  # site girişi reddetti
            return _hata(403, 'site', str(e))
        y.basliklar.extend(ek or [])
        if self._anahtar is not None:
            y.basliklar.append(('Set-Cookie', self._oturum_cerezi(kul)))
        return y

    @staticmethod
    def _cerez_oku(baslik):
        v = _cerez_degeri(baslik, CEREZ)
        return v if 32 <= len(v) <= 64 and v.isascii() and v.replace('-', '').replace('_', '').isalnum() else ''

    # ── WSGI ──

    def wsgi(self, environ, start_response):
        """Yalnızca AND ile Giriş uçlarını sunan WSGI uygulaması (diğer yollar 404)."""
        y = self._wsgi_isle(environ)
        if y is None:
            y = _Yanit(404, b'404', [('Content-Type', 'text/plain')])
        start_response('%d %s' % (y.kod, _DURUM_METNI.get(y.kod, '')), y.basliklar)
        return [y.govde]

    def wsgi_sarmala(self, uygulama):
        """Sitenin WSGI uygulamasını sarar: AND ile Giriş uçları burada, diğerleri uygulamada."""
        def sarmalanmis(environ, start_response):
            y = self._wsgi_isle(environ)
            if y is None:
                return uygulama(environ, start_response)
            start_response('%d %s' % (y.kod, _DURUM_METNI.get(y.kod, '')), y.basliklar)
            return [y.govde]
        return sarmalanmis

    def _wsgi_isle(self, environ):
        yontem = environ.get('REQUEST_METHOD', 'GET')
        govde = b''
        if yontem == 'POST':
            try:
                uzunluk = int(environ.get('CONTENT_LENGTH') or 0)
            except ValueError:
                uzunluk = 0
            if uzunluk > GOVDE_SINIRI:
                return _hata(413, 'bicim', 'gövde çok büyük')
            govde = environ['wsgi.input'].read(uzunluk) if uzunluk else b''
        y, kul = self._isle(yontem, environ.get('PATH_INFO', '/'), parse_qs(environ.get('QUERY_STRING', '')), govde,
                            environ.get('HTTP_COOKIE') or '', environ.get('REMOTE_ADDR', ''),
                            environ.get('HTTP_ORIGIN', ''))
        if y is None:
            return None
        return self._girisi_tamamla(y, kul, environ)

    # ── Flask ve Django ──

    def flask_blueprint(self, ad='and_giris'):
        """Flask için blueprint; giris_yapildi(kullanici, flask.request) içinde flask.session kullanılabilir."""
        from flask import Blueprint, Response, request

        bp = Blueprint(ad, __name__)

        def isle(yol):
            govde = request.get_data(cache=False) if request.method == 'POST' else b''
            if len(govde) > GOVDE_SINIRI:
                y = _hata(413, 'bicim', 'gövde çok büyük')
            else:
                y, kul = self._isle(request.method, yol, parse_qs(request.query_string.decode('latin-1')), govde,
                                    request.headers.get('Cookie') or '', request.remote_addr or '',
                                    request.headers.get('Origin') or '')
                if y is None:
                    return Response('404', status=404)
                y = self._girisi_tamamla(y, kul, request)
            # Başlıklar kurucuya verilir: sonradan eklenirse Flask'ın varsayılan
            # Content-Type'ı (text/html) ikinci bir Content-Type olarak kalır.
            return Response(y.govde, status=y.kod, headers=y.basliklar)

        bp.add_url_rule('/.well-known/and-giris.json', 'kesif', lambda: isle('/.well-known/and-giris.json'), methods=['GET', 'HEAD'])
        bp.add_url_rule(self.onek + '/<uc>', 'uc', lambda uc: isle(self.onek + '/' + uc), methods=['GET', 'HEAD', 'POST'])
        return bp

    def django_urlpatterns(self):
        """Django için URL desenleri; giris_yapildi(kullanici, request) içinde django.contrib.auth.login kullanılabilir."""
        from django.http import HttpResponse
        from django.urls import re_path
        from django.views.decorators.csrf import csrf_exempt

        @csrf_exempt  # AND'ın yanit isteği çerezsizdir; tarayıcı uçları and_giris çereziyle korunur.
        def gorunum(request, uc=None):
            yol = request.path
            govde = request.body if request.method == 'POST' else b''
            y, kul = self._isle(request.method, yol, parse_qs(request.META.get('QUERY_STRING', '')), govde,
                                request.META.get('HTTP_COOKIE') or '', request.META.get('REMOTE_ADDR', ''),
                                request.META.get('HTTP_ORIGIN', ''))
            if y is None:
                return HttpResponse('404', status=404)
            y = self._girisi_tamamla(y, kul, request)
            r = HttpResponse(y.govde, status=y.kod)
            for k, v in y.basliklar:
                if k.lower() == 'set-cookie':
                    c = SimpleCookie()
                    c.load(v)
                    for ad, m in c.items():
                        r.cookies[ad] = m.value
                        for oz in ('path', 'max-age', 'httponly', 'samesite', 'secure'):
                            if m[oz]:
                                r.cookies[ad][oz] = m[oz]
                else:
                    r[k] = v
            return r

        onek = self.onek.lstrip('/')
        return [re_path(r'^\.well-known/and-giris\.json$', gorunum), re_path(r'^%s/(?P<uc>[a-z]+)$' % onek, gorunum)]
