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
        for k in VEKTORLER['kodlar']:
            self.assertEqual(and_giris._kod_normalize(k['girdi']), k['normal'], k['girdi'])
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

    def iste(self, yontem, yol, cerez=None, govde=None, basliklar=None):
        env = {}
        setup_testing_defaults(env)
        yol_, _, sorgu = yol.partition('?')
        env.update({'REQUEST_METHOD': yontem, 'PATH_INFO': yol_, 'QUERY_STRING': sorgu, 'REMOTE_ADDR': '203.0.113.7'})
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
        self.assertEqual(r['json'], {'surum': 1, 'koken': 'https://ornek.com', 'alan': 'ornek.com', 'saat': T0, 'kesif': True})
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
                            (dict(koken='https://ornek.com'), 'giris_yapildi'),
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


if __name__ == '__main__':
    unittest.main()
