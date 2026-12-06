# test_and_giris.py — Python kütüphanesinin testleri: RFC 8032 vektörleri, ortak
# protokol vektörleri (Go ile aynı sonuç) ve WSGI üzerinden giriş akışları.
# Çalıştır: python -m unittest giris/python/test_and_giris.py

import base64
import hashlib
import hmac
import io
import json
import os
import sys
import unittest
from urllib.parse import quote
from wsgiref.util import setup_testing_defaults

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import and_giris  # noqa: E402

VEKTORLER = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'testdata', 'vektorler.json'), encoding='utf-8'))


def b64u(b):
    return base64.urlsafe_b64encode(b).rstrip(b'=').decode('ascii')


# ── AND'ın yerine geçen test yardımcısı: saf Ed25519 imzalama (RFC 8032) ──

def _gizli_genislet(tohum):
    h = hashlib.sha512(tohum).digest()
    a = int.from_bytes(h[:32], 'little')
    a &= (1 << 254) - 8
    a |= 1 << 254
    return a, h[32:]


def acik_anahtar(tohum):
    a, _ = _gizli_genislet(tohum)
    return and_giris._nokta_sikistir(and_giris._nokta_carp(a, and_giris._G))


def imzala(tohum, mesaj):
    a, onek = _gizli_genislet(tohum)
    acik = and_giris._nokta_sikistir(and_giris._nokta_carp(a, and_giris._G))
    r = int.from_bytes(hashlib.sha512(onek + mesaj).digest(), 'little') % and_giris._L
    Rs = and_giris._nokta_sikistir(and_giris._nokta_carp(r, and_giris._G))
    h = int.from_bytes(hashlib.sha512(Rs + acik + mesaj).digest(), 'little') % and_giris._L
    s = (r + h * a) % and_giris._L
    return Rs + s.to_bytes(32, 'little')


def site_tohumu(tohum, alan):
    return hmac.new(tohum, b'AND-GIRIS/site-anahtari/1\x00' + alan.encode('utf-8'), hashlib.sha256).digest()


def belge_uret_test(tohum_hex, peer_id, ad, istek, kanal, paylasim, simdi):
    tohum = bytes.fromhex(tohum_hex)
    st = site_tohumu(tohum, istek['alan'])
    sub = b64u(acik_anahtar(st))
    yuk = {'surum': 1, 'iss': 'and', 'sub': sub, 'aud': istek['koken'], 'alan': istek['alan'], 'istek': istek['id'],
           'nonce': istek['nonce'], 'kanal': kanal, 'iat': simdi, 'exp': simdi + 120}
    if paylasim.get('ad') and 'ad' in istek['istenenler']:
        kirpik = ad.strip()[:64]
        if kirpik:
            yuk['name'] = kirpik
    if paylasim.get('and_kimligi') and 'and_kimligi' in istek['istenenler']:
        yuk['and_id'] = peer_id
        veri = b'AND-GIRIS-KIMLIK/1\x00' + istek['alan'].encode() + b'\x00' + sub.encode()
        yuk['and_kanit'] = b64u(imzala(tohum, veri))
    girdi = b64u(b'{"alg":"EdDSA","typ":"and-giris+jwt"}') + '.' + b64u(json.dumps(yuk, ensure_ascii=False, separators=(',', ':')).encode('utf-8'))
    return girdi + '.' + b64u(imzala(st, girdi.encode('ascii')))


def sonuc_cevir(s):
    if s is None:
        return None
    return {k: v for k, v in s.items() if v not in (None, '')}


class Ed25519Testleri(unittest.TestCase):
    # RFC 8032 bölüm 7.1, TEST 1–3.
    RFC = [
        ('9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60',
         'd75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a', '',
         'e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e065224901555fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b'),
        ('4ccd089b28ff96da9db6c346ec114e0f5b8a319f35aba624da8cf6ed4fb8a6fb',
         '3d4017c3e843895a92b70aa74d1b7ebc9c982ccf2ec4968cc0cd55f12af4660c', '72',
         '92a009a9f0d4cab8720e820b5f642540a2b27b5416503f8fb3762223ebdb69da085ac1e43e15996e458f3613d0f11d8c387b2eaeb4302aeeb00d291612bb0c00'),
        ('c5aa8df43f9f837bedb7442f31dcb7b166d38535076f094b85ce3a2e0b4458f7',
         'fc51cd8e6218a1a38da47ed00230f0580816ed13ba3303ac5deb911548908025', 'af82',
         '6291d657deec24024827e69c3abe01a30ce548a284743a445e3680d7db5ac3ac18ff9b538d16f290ae67f760984dc6594a7c15e9716ed28dc027beceea1ec40a'),
    ]

    def test_rfc8032(self):
        for gizli, acik, mesaj, imza in self.RFC:
            self.assertEqual(acik_anahtar(bytes.fromhex(gizli)).hex(), acik)
            self.assertEqual(imzala(bytes.fromhex(gizli), bytes.fromhex(mesaj)).hex(), imza)
            self.assertTrue(and_giris._saf_dogrula(bytes.fromhex(acik), bytes.fromhex(mesaj), bytes.fromhex(imza)))
            bozuk = bytearray(bytes.fromhex(imza))
            bozuk[0] ^= 1
            self.assertFalse(and_giris._saf_dogrula(bytes.fromhex(acik), bytes.fromhex(mesaj), bytes(bozuk)))

    def test_cryptography_olmadan_saf_yol(self):
        eski = and_giris._cryptography_dogrula
        try:
            and_giris._cryptography_dogrula = None
            gizli, acik, mesaj, imza = self.RFC[1]
            self.assertTrue(and_giris._ed25519_dogrula(bytes.fromhex(acik), bytes.fromhex(mesaj), bytes.fromhex(imza)))
        finally:
            and_giris._cryptography_dogrula = eski


class VektorTestleri(unittest.TestCase):
    def test_uretim_bayt_bayt(self):
        self.assertGreaterEqual(len(VEKTORLER['uretim']), 5)
        for u in VEKTORLER['uretim']:
            self.assertEqual(belge_uret_test(VEKTORLER['kimlik_tohumu_hex'], VEKTORLER['peer_id'], u['ad'], u['istek'],
                                             u['kanal'], u['paylasim'], u['simdi']), u['belge'])

    def test_site_kimlikleri(self):
        tohum = bytes.fromhex(VEKTORLER['kimlik_tohumu_hex'])
        for a in VEKTORLER['alan_vektorleri']:
            self.assertEqual(b64u(acik_anahtar(site_tohumu(tohum, a['alan']))), a['sub'], a['alan'])

    def test_belgeler(self):
        for b in VEKTORLER['belgeler']:
            be = b['beklenen']
            beklenen = {'koken': be['koken'], 'alan': be['alan'], 'yalniz_yerel': be['yalniz_yerel'], 'zorunlu': be['zorunlu']}
            sonuc, kod = None, ''
            try:
                sonuc = and_giris.belge_dogrula(b['belge'], beklenen, b['istek'], b['simdi'])
            except and_giris.GirisHatasi as e:
                kod = e.kod
                self.assertIn(e.kod, and_giris.HATA_KODLARI)
            self.assertEqual(kod, b['hata'], b['ad'])
            self.assertEqual(sonuc, sonuc_cevir(b['sonuc']), b['ad'])

    def test_peer_ve_kod(self):
        for p in VEKTORLER['peer_idler']:
            a = and_giris._peer_anahtari(p['peer_id'])
            self.assertEqual(a.hex() if a else None, p['acik_anahtar_hex'], p['peer_id'])
        # Kendi deposunu yazan site kodu kaydederken normalleştirir: işlev açık API'dedir.
        self.assertIn('kod_normalize', and_giris.__all__)
        for k in VEKTORLER['kodlar']:
            self.assertEqual(and_giris.kod_normalize(k['girdi']), k['normal'], k['girdi'])
        import re
        self.assertRegex(and_giris._kod_uret(), r'^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$')

    def test_koken(self):
        self.assertEqual(and_giris._koken_normalize('https://Ornek.com:443/', False), 'https://ornek.com')
        for kotu in ('http://ornek.com', 'https://ornek.com/yol', 'ornek.com'):
            with self.assertRaises(ValueError):
                and_giris._koken_normalize(kotu, False)
        self.assertEqual(and_giris._koken_normalize('http://localhost:3000', True), 'http://localhost:3000')


# ── WSGI akışları ──

T0 = 1764756000
TOHUM = VEKTORLER['kimlik_tohumu_hex']
PEER = VEKTORLER['peer_id']


class TestSitesi:
    def __init__(self, **ayar):
        self.girisler = []
        self.simdi = T0

        def giris_yapildi(kullanici, istek):
            self.girisler.append(kullanici)
            return [('Set-Cookie', 'oturum=acik; Path=/')]

        secenek = dict(koken='https://ornek.com', ad='Örnek', istenenler=['ad'], saat=lambda: self.simdi, giris_yapildi=giris_yapildi)
        secenek.update(ayar)
        self.uyg = and_giris.AndGiris(**secenek)

    def iste(self, yontem, yol, cerez=None, govde=None, basliklar=None, uzak='203.0.113.7'):
        env = {}
        setup_testing_defaults(env)
        yol_, _, sorgu = yol.partition('?')
        env.update({'REQUEST_METHOD': yontem, 'PATH_INFO': yol_, 'QUERY_STRING': sorgu, 'REMOTE_ADDR': uzak})
        if cerez:
            env['HTTP_COOKIE'] = 'and_giris=' + cerez
        if govde is not None:
            veri = json.dumps(govde).encode()
            env.update({'wsgi.input': io.BytesIO(veri), 'CONTENT_LENGTH': str(len(veri)), 'CONTENT_TYPE': 'application/json'})
        for k, v in (basliklar or {}).items():
            env['HTTP_' + k.upper().replace('-', '_')] = v
        sonuc = {}

        def start_response(durum, bas):
            sonuc['kod'] = int(durum.split()[0])
            sonuc['basliklar'] = bas

        govde_b = b''.join(self.uyg.wsgi(env, start_response))
        try:
            sonuc['json'] = json.loads(govde_b.decode('utf-8'))
        except ValueError:
            sonuc['json'] = None
        return sonuc

    def baslat(self, cerez=None, basliklar=None):
        r = self.iste('POST', '/and-giris/baslat', cerez=cerez, govde={}, basliklar=basliklar)
        assert r['kod'] == 200, r
        cerezler = [v for k, v in r['basliklar'] if k.lower() == 'set-cookie']
        sc = [c for c in cerezler if c.startswith('and_giris=')][0]
        assert 'HttpOnly' in sc and 'SameSite=Lax' in sc and 'Secure' in sc, sc
        return r['json']['istek'], sc.split(';')[0].split('=', 1)[1], r['json']


def belge(istek, kanal, simdi=T0):
    return belge_uret_test(TOHUM, PEER, 'Umut', istek, kanal, {'ad': True}, simdi)


class AkisTestleri(unittest.TestCase):
    def test_yerel(self):
        s = TestSitesi()
        istek, cerez, _ = s.baslat()
        b = belge(istek, 'yerel')
        r = s.iste('POST', '/and-giris/dogrula', govde={'belge': b})
        self.assertEqual((r['kod'], r['json']['hata']), (403, 'cerez'))
        r = s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': b})
        self.assertEqual(r['kod'], 200, r)
        self.assertEqual(r['json']['kullanici'], {'kimlik': VEKTORLER['alan_vektorleri'][0]['sub'], 'ad': 'Umut', 'kanal': 'yerel'})
        self.assertEqual(len(s.girisler), 1)
        self.assertIn(('Set-Cookie', 'oturum=acik; Path=/'), r['basliklar'])
        r = s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': b})
        self.assertEqual((r['kod'], r['json']['hata']), (400, 'istek'))
        self.assertEqual(len(s.girisler), 1)

    def test_baglanti(self):
        s = TestSitesi()
        istek, cerez, _ = s.baslat()
        r = s.iste('GET', '/and-giris/istek?kod=' + istek['kod'].lower())
        self.assertEqual(r['kod'], 200, r)
        self.assertEqual(r['json']['istek']['id'], istek['id'])
        self.assertEqual(s.iste('GET', '/and-giris/durum?id=' + istek['id'], cerez=cerez)['json']['durum'], 'bekliyor')
        r = s.iste('POST', '/and-giris/yanit', govde={'belge': belge(r['json']['istek'], 'baglanti')})
        self.assertEqual(r['kod'], 200, r)
        self.assertEqual(len(s.girisler), 0)
        self.assertEqual(s.iste('GET', '/and-giris/durum?id=' + istek['id'], cerez='b' * 43)['kod'], 403)
        r = s.iste('GET', '/and-giris/durum?id=' + istek['id'], cerez=cerez)
        self.assertEqual(r['json']['durum'], 'tamam', r)
        self.assertEqual(s.girisler[0]['kanal'], 'baglanti')
        self.assertEqual(s.iste('GET', '/and-giris/istek?kod=' + istek['kod'])['kod'], 404)
        istek2, cerez2, _ = s.baslat()
        s.simdi = T0 + 12 * 60
        self.assertEqual(s.iste('GET', '/and-giris/durum?id=' + istek2['id'], cerez=cerez2)['json']['durum'], 'suresi_doldu')

    def test_sinirlar(self):
        s = TestSitesi()
        istek, _, _ = s.baslat()
        for i in range(1, 7):
            r = s.iste('GET', '/and-giris/istek?kod=' + istek['kod'])
            self.assertEqual(r['kod'], 200 if i <= 5 else 429, i)
        s2 = TestSitesi()
        for i in range(1, 32):
            r = s2.iste('GET', '/and-giris/istek?kod=0000-0000')
            self.assertEqual(r['kod'], 404 if i <= 30 else 429, i)

    def test_kesif_ve_saglik(self):
        s = TestSitesi()
        r = s.iste('GET', '/.well-known/and-giris.json')
        self.assertIn(('Access-Control-Allow-Origin', '*'), r['basliklar'])
        self.assertEqual(r['json'], {'surum': 1, 'ad': 'Örnek', 'istek_adresi': 'https://ornek.com/and-giris/istek',
                                     'yanit_adresi': 'https://ornek.com/and-giris/yanit'})
        r = s.iste('GET', '/and-giris/saglik')
        self.assertEqual(r['json'], {'surum': 1, 'koken': 'https://ornek.com', 'alan': 'ornek.com', 'saat': T0, 'kesif': True,
                                     'oturum': 'yok'})
        _, _, y = s.baslat()
        self.assertEqual((y['kesif'], y['kesif_yolu']), ('https://ornek.com/.well-known/and-giris.json', 'ornek.com'))
        self.assertEqual(s.iste('GET', '/baska')['kod'], 404)

    def test_host_yok_sayilir(self):
        s = TestSitesi()
        istek, cerez, y = s.baslat(basliklar={'Host': 'ic-sunucu:8080', 'X-Forwarded-Host': 'kotu.com'})
        self.assertEqual(istek['koken'], 'https://ornek.com')
        self.assertEqual(s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': belge(istek, 'yerel')})['kod'], 200)

    def test_yanlis_ayar(self):
        gir = lambda k, i: None  # noqa: E731
        for ayar, ileti in ((dict(koken='http://ornek.com', giris_yapildi=gir), 'https'),
                            (dict(koken='https://ornek.com', oturum=False), 'giris_yapildi'),
                            (dict(koken='https://ornek.com', giris_yapildi='hesap'), 'giris_yapildi'),
                            (dict(koken='https://ornek.com', alan='baska.com', giris_yapildi=gir), 'alan'),
                            (dict(koken='https://ornek.com', istenenler=['eposta'], giris_yapildi=gir), 'eposta'),
                            (dict(koken='https://ornek.com', onek='and-giris/', giris_yapildi=gir), 'onek')):
            with self.assertRaises(ValueError) as c:
                and_giris.AndGiris(**ayar)
            self.assertIn(ileti, str(c.exception))
        and_giris.AndGiris(koken='http://localhost:3000', gelistirici=True, giris_yapildi=gir)

    def test_saat_kaymasi(self):
        s = TestSitesi()
        istek, cerez, _ = s.baslat()
        r = s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': belge(istek, 'yerel', T0 - 300)})
        self.assertEqual((r['kod'], r['json']['hata']), (400, 'saat'))

    def test_iki_sekme(self):
        s = TestSitesi()
        istek1, cerez, _ = s.baslat()
        istek2, cerez2, _ = s.baslat(cerez=cerez)
        self.assertEqual(cerez2, cerez)
        for ist in (istek1, istek2):
            self.assertEqual(s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': belge(ist, 'yerel')})['kod'], 200)


ANAHTAR = 'test-anahtari-test-anahtari-test-anahtari'


def oturum_cerezi(r):
    for k, v in r['basliklar']:
        if k.lower() == 'set-cookie' and v.startswith('and_giris_oturum='):
            return v
    return None


def oturum_degeri(r):
    sc = oturum_cerezi(r)
    return sc.split(';')[0].split('=', 1)[1] if sc else None


class _Ortam:
    """AND_GIRIS_ANAHTAR'ı test süresince değiştirir."""

    def __init__(self, deger):
        self.deger = deger

    def __enter__(self):
        self.eski = os.environ.pop('AND_GIRIS_ANAHTAR', None)
        if self.deger is not None:
            os.environ['AND_GIRIS_ANAHTAR'] = self.deger

    def __exit__(self, *a):
        os.environ.pop('AND_GIRIS_ANAHTAR', None)
        if self.eski is not None:
            os.environ['AND_GIRIS_ANAHTAR'] = self.eski


class OturumTestleri(unittest.TestCase):
    def test_hazir_oturum(self):
        s = TestSitesi(giris_yapildi=None, oturum_anahtari=ANAHTAR)
        istek, cerez, _ = s.baslat()
        r = s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': belge(istek, 'yerel')})
        self.assertEqual(r['kod'], 200, r)
        self.assertRegex(oturum_cerezi(r), r'^and_giris_oturum=[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+; Path=/; Max-Age=2592000; HttpOnly; SameSite=Lax; Secure$')
        deger = oturum_degeri(r)
        beklenen = {'kimlik': VEKTORLER['alan_vektorleri'][0]['sub'], 'ad': 'Umut', 'kanal': 'yerel'}

        r = s.iste('GET', '/and-giris/ben', basliklar={'Cookie': 'x=1; and_giris_oturum=' + deger})
        self.assertEqual(r['kod'], 200, r)
        self.assertEqual(r['json'], {'kullanici': beklenen})
        self.assertIn(('Cache-Control', 'no-store'), r['basliklar'])
        self.assertFalse([k for k, _ in r['basliklar'] if k == 'Access-Control-Allow-Origin'])
        self.assertEqual(s.uyg.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + deger}), beklenen)

        class Flaskvari:
            headers = {'Cookie': 'and_giris_oturum=' + deger}

        class Djangovari:
            META = {'HTTP_COOKIE': 'bozuk="a;b"; and_giris_oturum=' + deger}

        self.assertEqual(s.uyg.kullanici(Flaskvari()), beklenen)
        self.assertEqual(s.uyg.kullanici(Djangovari()), beklenen)

        # Değiştirilmiş, eksik ya da süresi geçmiş çerez kimseyi tanıtmaz.
        yuk, imza = deger.split('.')
        y = json.loads(base64.urlsafe_b64decode(yuk + '=' * (-len(yuk) % 4)))
        y['kimlik'] = 'A' * 43
        sahte = b64u(json.dumps(y).encode()) + '.' + imza
        for c in (sahte, yuk, yuk + '.', 'bozuk', ''):
            self.assertIsNone(s.uyg.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + c}), c)
        self.assertEqual(s.iste('GET', '/and-giris/ben', basliklar={'Cookie': 'and_giris_oturum=' + sahte})['json'], {'kullanici': None})
        self.assertIsNone(s.uyg.kullanici({}))
        s.simdi = T0 + 30 * 86400 - 1
        self.assertIsNotNone(s.uyg.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + deger}))
        s.simdi = T0 + 30 * 86400 + 1
        self.assertIsNone(s.uyg.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + deger}))
        s.simdi = T0

        # Çıkış: yalnızca POST, başka kökenden değil; ?sonra yalnızca bu sitenin yolu.
        self.assertEqual(s.iste('GET', '/and-giris/cikis')['kod'], 405)
        r = s.iste('POST', '/and-giris/cikis', basliklar={'Origin': 'https://kotu.com', 'Cookie': 'and_giris_oturum=' + deger})
        self.assertEqual(r['kod'], 403)
        self.assertIsNone(oturum_cerezi(r))
        r = s.iste('POST', '/and-giris/cikis?sonra=%2Fhesap%3Fa%3D1', basliklar={'Origin': 'https://ornek.com'})
        self.assertEqual(r['kod'], 303)
        self.assertIn(('Location', '/hesap?a=1'), r['basliklar'])
        self.assertEqual(oturum_cerezi(r), 'and_giris_oturum=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax; Secure')
        for sonra in ('//kotu.com', '/\\kotu.com', 'https://kotu.com', 'hesap', '/a\r\nX: y'):
            r = s.iste('POST', '/and-giris/cikis?sonra=' + quote(sonra, safe=''))
            self.assertEqual(r['kod'], 303, sonra)
            self.assertIn(('Location', '/'), r['basliklar'])

    def test_kodla_giriste_cerez_durumda(self):
        s = TestSitesi(giris_yapildi=None, oturum_anahtari=ANAHTAR)
        istek, cerez, _ = s.baslat()
        r = s.iste('POST', '/and-giris/yanit', govde={'belge': belge(istek, 'baglanti')})
        self.assertEqual(r['kod'], 200, r)
        self.assertIsNone(oturum_cerezi(r), "AND'ın isteğine oturum çerezi verilmez")
        r = s.iste('GET', '/and-giris/durum?id=' + istek['id'], cerez=cerez)
        self.assertEqual(r['json']['durum'], 'tamam', r)
        self.assertEqual(s.uyg.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + oturum_degeri(r)})['kanal'], 'baglanti')

    def test_giris_yapildi_ile(self):
        s = TestSitesi()
        self.assertEqual(s.iste('GET', '/and-giris/ben')['kod'], 404)
        self.assertEqual(s.iste('POST', '/and-giris/cikis')['kod'], 404)
        self.assertIsNone(s.uyg.kullanici({}))
        s2 = TestSitesi(oturum=True, oturum_anahtari=ANAHTAR)
        istek, cerez, _ = s2.baslat()
        r = s2.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': belge(istek, 'yerel')})
        self.assertEqual(r['kod'], 200, r)
        self.assertIn(('Set-Cookie', 'oturum=acik; Path=/'), r['basliklar'])
        self.assertIsNotNone(oturum_cerezi(r))

        def reddet(kullanici, istek):
            raise ValueError('Kayıt kapalı.')

        s3 = TestSitesi(oturum=True, oturum_anahtari=ANAHTAR, giris_yapildi=reddet)
        istek, cerez, _ = s3.baslat()
        r = s3.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': belge(istek, 'yerel')})
        self.assertEqual((r['kod'], r['json']['ileti']), (403, 'Kayıt kapalı.'))
        self.assertIsNone(oturum_cerezi(r))

    def test_anahtar(self):
        def cerezle(**ayar):
            s = TestSitesi(giris_yapildi=None, **ayar)
            istek, cerez, _ = s.baslat()
            r = s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': belge(istek, 'yerel')})
            return oturum_degeri(r), s.iste('GET', '/and-giris/saglik')['json']['oturum'], s.uyg

        with _Ortam(None):
            with self.assertRaises(ValueError) as c:
                and_giris.AndGiris(koken='https://ornek.com', oturum_anahtari='kisa')
            self.assertIn('oturum_anahtari', str(c.exception))
        with _Ortam('kisa'):
            with self.assertRaises(ValueError) as c:
                and_giris.AndGiris(koken='https://ornek.com')
            self.assertIn('AND_GIRIS_ANAHTAR', str(c.exception))
        with _Ortam(ANAHTAR):
            a, durum, _ = cerezle()
            _, _, b = cerezle()
            self.assertEqual(durum, 'kalici')
            self.assertIsNotNone(b.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + a}), 'AND_GIRIS_ANAHTAR paylaşılır')
            c_, _, _ = cerezle(oturum_anahtari=ANAHTAR + 'x')
            self.assertIsNone(b.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + c_}), 'ayardaki anahtar ortamdakinden önce gelir')
            baska = and_giris.AndGiris(koken='https://baska.com')
            self.assertIsNone(baska.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + a}), 'anahtar başka kökende geçmez')
        with _Ortam(None):
            g1, durum, u1 = cerezle()
            _, _, u2 = cerezle()
            self.assertEqual(durum, 'gecici')
            self.assertIsNotNone(u1.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + g1}))
            self.assertIsNone(u2.kullanici({'HTTP_COOKIE': 'and_giris_oturum=' + g1}))


def _var_mi(modul):
    try:
        __import__(modul)
        return True
    except ImportError:
        return False


@unittest.skipUnless(_var_mi('flask'), 'flask kurulu değil (CI kurar)')
class FlaskTestleri(unittest.TestCase):
    def test_flask_akisi(self):
        import flask
        girisler = []

        def giris_yapildi(kullanici, istek):
            girisler.append(kullanici)
            flask.session['kimlik'] = kullanici['kimlik']

        giris = and_giris.AndGiris(koken='https://ornek.com', saat=lambda: T0, giris_yapildi=giris_yapildi)
        app = flask.Flask(__name__)
        app.secret_key = 'test'
        app.register_blueprint(giris.flask_blueprint())
        c = app.test_client()
        self.assertEqual(c.get('/.well-known/and-giris.json').get_json()['surum'], 1)
        r = c.post('/and-giris/baslat', json={}, base_url='https://ornek.com')
        self.assertEqual(r.headers.getlist('Content-Type'), ['application/json; charset=utf-8'])
        self.assertEqual(len(r.headers.getlist('Set-Cookie')), 1)
        istek = r.get_json()['istek']
        r = c.post('/and-giris/dogrula', json={'belge': belge(istek, 'yerel')}, base_url='https://ornek.com')
        self.assertEqual(r.status_code, 200, r.get_data(as_text=True))
        self.assertEqual(len(girisler), 1)

    def test_flask_hazir_oturum(self):
        import flask
        giris = and_giris.AndGiris(koken='https://ornek.com', saat=lambda: T0, oturum_anahtari=ANAHTAR)
        app = flask.Flask(__name__)
        app.register_blueprint(giris.flask_blueprint())

        @app.route('/hesap')
        def hesap():
            k = giris.kullanici(flask.request)
            return k['ad'] if k else 'misafir'

        c = app.test_client()
        r = c.post('/and-giris/baslat', json={}, base_url='https://ornek.com')
        istek = r.get_json()['istek']
        r = c.post('/and-giris/dogrula', json={'belge': belge(istek, 'yerel')}, base_url='https://ornek.com')
        self.assertEqual(r.status_code, 200, r.get_data(as_text=True))
        self.assertEqual(c.get('/hesap', base_url='https://ornek.com').get_data(as_text=True), 'Umut')
        self.assertEqual(c.get('/and-giris/ben', base_url='https://ornek.com').get_json()['kullanici']['ad'], 'Umut')
        r = c.post('/and-giris/cikis?sonra=/hesap', base_url='https://ornek.com', headers={'Origin': 'https://ornek.com'})
        self.assertEqual((r.status_code, r.headers['Location']), (303, '/hesap'))
        self.assertEqual(c.get('/hesap', base_url='https://ornek.com').get_data(as_text=True), 'misafir')


@unittest.skipUnless(_var_mi('django'), 'django kurulu değil (CI kurar)')
class DjangoTestleri(unittest.TestCase):
    def test_django_akisi(self):
        import django
        from django.conf import settings
        girisler = []
        giris = and_giris.AndGiris(koken='https://ornek.com', saat=lambda: T0,
                                   giris_yapildi=lambda kullanici, istek: girisler.append(kullanici))
        if not settings.configured:
            settings.configure(DEBUG=True, ALLOWED_HOSTS=['*'], ROOT_URLCONF=__name__, SECRET_KEY='test',
                               MIDDLEWARE=[], INSTALLED_APPS=[])
            django.setup()
        global urlpatterns
        urlpatterns = giris.django_urlpatterns()
        from django.test import Client
        c = Client(HTTP_HOST='ornek.com')
        self.assertEqual(c.get('/.well-known/and-giris.json').json()['surum'], 1)
        r = c.post('/and-giris/baslat', data='{}', content_type='application/json', secure=True)
        istek = r.json()['istek']
        r = c.post('/and-giris/dogrula', data=json.dumps({'belge': belge(istek, 'yerel')}), content_type='application/json', secure=True)
        self.assertEqual(r.status_code, 200, r.content)
        self.assertEqual(len(girisler), 1)

    def test_django_hazir_oturum(self):
        import django
        from django.conf import settings
        from django.http import HttpResponse
        from django.urls import clear_url_caches, path
        giris = and_giris.AndGiris(koken='https://ornek.com', saat=lambda: T0, oturum_anahtari=ANAHTAR)
        if not settings.configured:
            settings.configure(DEBUG=True, ALLOWED_HOSTS=['*'], ROOT_URLCONF=__name__, SECRET_KEY='test',
                               MIDDLEWARE=[], INSTALLED_APPS=[])
            django.setup()

        def hesap(request):
            k = giris.kullanici(request)
            return HttpResponse(k['ad'] if k else 'misafir')

        global urlpatterns
        urlpatterns = [*giris.django_urlpatterns(), path('hesap', hesap)]
        clear_url_caches()
        from django.test import Client
        c = Client(HTTP_HOST='ornek.com')
        istek = c.post('/and-giris/baslat', data='{}', content_type='application/json', secure=True).json()['istek']
        r = c.post('/and-giris/dogrula', data=json.dumps({'belge': belge(istek, 'yerel')}), content_type='application/json', secure=True)
        self.assertEqual(r.status_code, 200, r.content)
        self.assertEqual(c.get('/hesap', secure=True).content, 'Umut'.encode())
        r = c.post('/and-giris/cikis?sonra=/hesap', secure=True, HTTP_ORIGIN='https://ornek.com')
        self.assertEqual((r.status_code, r['Location']), (303, '/hesap'))
        self.assertEqual(c.get('/hesap', secure=True).content, b'misafir')


class GuvenlikTestleri(unittest.TestCase):
    def test_bellek_deposu_sinirli(self):
        d = and_giris.bellek_depo()
        for i in range(10001):
            d.kaydet({'istek': {'id': 'id-%d' % i, 'kod': '%04d-%04d' % (i // 10000, i % 10000)}, 'durum': 'bekliyor'})
        self.assertIsNone(d.id('id-0'), 'en eski kayıt düşmeli')
        self.assertIsNone(d.kod('0000-0000'), 'en eski kaydın kodu da düşmeli')
        self.assertIsNotNone(d.id('id-10000'))
        self.assertIsNotNone(d.id('id-1'))

    def test_ip_sayaclari(self):
        s = TestSitesi()
        for i in range(50):
            s.iste('GET', '/and-giris/istek?kod=0000-0000', uzak='198.51.100.%d' % i)
        s.simdi += 120
        s.iste('GET', '/and-giris/istek?kod=0000-0000')
        self.assertEqual(len(s.uyg._ipler), 1, 'eski IP sayaçları silinmeli')
        for i in range(1, 32):
            r = s.iste('GET', '/and-giris/istek?kod=0000-0000', uzak='2001:db8:1:2::%x' % i)
        self.assertEqual(r['kod'], 429, 'aynı /64 tek IP sayılır')

    def test_cift_kullanim_yarisi(self):
        import threading
        import time as _t

        class YavasDepo(and_giris.bellek_depo):
            def id(self, i):
                k = super().id(i)  # okuma bitti, yanıt gecikiyor (ağdaki bir veritabanı gibi)
                _t.sleep(0.02)
                return k

        s = TestSitesi(depo=YavasDepo())
        istek, cerez, _ = s.baslat()
        r = s.iste('POST', '/and-giris/yanit', govde={'belge': belge(istek, 'baglanti')})
        self.assertEqual(r['kod'], 200, r)

        def kos(f):
            ipler = [threading.Thread(target=f) for _ in range(8)]
            for t in ipler:
                t.start()
            for t in ipler:
                t.join()

        kos(lambda: s.iste('GET', '/and-giris/durum?id=' + istek['id'], cerez=cerez))
        self.assertEqual(len(s.girisler), 1, 'durum yarışı')
        istek, cerez, _ = s.baslat()
        b = belge(istek, 'yerel')
        kos(lambda: s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': b}))
        self.assertEqual(len(s.girisler), 2, 'dogrula yarışı')

    def test_baska_koken(self):
        s = TestSitesi()
        r = s.iste('POST', '/and-giris/baslat', govde={}, basliklar={'Origin': 'https://kotu.com'})
        self.assertEqual((r['kod'], r['json']['hata']), (403, 'koken'))
        s.baslat(basliklar={'Origin': 'https://ornek.com'})
        s.baslat(basliklar={'Origin': 'null'})
        istek, cerez, _ = s.baslat()
        b = belge(istek, 'yerel')
        r = s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': b}, basliklar={'Origin': 'https://kotu.com'})
        self.assertEqual((r['kod'], r['json']['hata']), (403, 'koken'))
        self.assertEqual(len(s.girisler), 0)
        r = s.iste('POST', '/and-giris/dogrula', cerez=cerez, govde={'belge': b}, basliklar={'Origin': 'https://ornek.com'})
        self.assertEqual(r['kod'], 200, r)

    def test_nosniff(self):
        s = TestSitesi()
        for yol in ('/and-giris/saglik', '/.well-known/and-giris.json', '/and-giris/durum?id=yok'):
            r = s.iste('GET', yol)
            self.assertIn(('X-Content-Type-Options', 'nosniff'), r['basliklar'], yol)


if __name__ == '__main__':
    unittest.main()
