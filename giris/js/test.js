'use strict';
// test.js — and-giris.js'in tarayıcıdan bağımsız mantığının testleri (akış,
// adresler, dil). Düğme ve panel uçtan uca testlerde sınanır.
// Çalıştır: node --test giris/js/test.js

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const zlib = require('node:zlib');

const { _ic } = require('./and-giris.js');
const { ucAdresi, dilSec, akis, METINLER, PORTLAR, metinSec, hataMetni } = _ic;

test('uç adresi: yol ve sorgu biçimi', () => {
  assert.equal(ucAdresi('/and-giris', 'baslat'), '/and-giris/baslat');
  assert.equal(ucAdresi('/and-giris/', 'baslat'), '/and-giris/baslat');
  assert.equal(ucAdresi('/and-giris.php?u=', 'baslat'), '/and-giris.php?u=baslat');
  assert.equal(ucAdresi('/wp-json/and-giris/v1', 'durum'), '/wp-json/and-giris/v1/durum');
  assert.equal(ucAdresi('/?rest_route=/and-giris/v1/', 'durum'), '/?rest_route=/and-giris/v1/durum');
});

test('hata metni: bilinen kod, sitenin iletisi, genel', () => {
  const m = METINLER.tr;
  const h = (kod, ileti) => Object.assign(new Error(ileti || kod), { kod });
  assert.equal(hataMetni(m, h('saat')), m.saat);
  assert.equal(hataMetni(m, h('sinir')), 'Kısa sürede çok fazla giriş denemesi oldu; bir dakika sonra yeniden dene.');
  assert.equal(hataMetni(m, h('site', 'Bu sitede yeni hesap açılamıyor.')), 'Bu sitede yeni hesap açılamıyor.');
  assert.equal(hataMetni(m, h('site')), m.genel);
  assert.equal(hataMetni(m, h('sunucu', 'PDOException: …')), m.genel);
});

test('düğme metni: kaydol, giriş, bağla', () => {
  const m = METINLER.tr;
  assert.deepEqual(metinSec(m, undefined), [m.kaydol, m.tamam]);
  assert.deepEqual(metinSec(m, 'giris'), [m.giris, m.tamam]);
  assert.deepEqual(metinSec(m, 'bagla'), ["AND'ı bu hesaba bağla", 'AND bu hesaba bağlandı.']);
});

test('dil seçimi ve bütün dillerde bütün metinler', () => {
  assert.equal(dilSec('tr-TR', undefined), 'tr');
  assert.equal(dilSec('de', 'fr'), 'fr');
  assert.equal(dilSec('ja', undefined), 'en');
  assert.equal(dilSec('', undefined), 'en');
  const anahtarlar = Object.keys(METINLER.tr).sort();
  for (const d of ['tr', 'en', 'de', 'es', 'fr', 'ru']) {
    assert.deepEqual(Object.keys(METINLER[d]).sort(), anahtarlar, d);
    for (const [k, v] of Object.entries(METINLER[d])) assert.ok(v && typeof v === 'string', `${d}.${k}`);
  }
});

test('boyut: gzip ile en çok 15 KB', () => {
  const b = zlib.gzipSync(fs.readFileSync(path.join(__dirname, 'and-giris.js'))).length;
  assert.ok(b <= 15 * 1024, `${b} bayt`);
});

// ── Akış: sahte site ve sahte AND ──

const ISTEK = { surum: 1, id: 'id1', nonce: 'n1', koken: 'https://ornek.com', alan: 'ornek.com', istenenler: ['ad'], zorunlu: [], kod: 'K7Q4-M2XD', bitis: '2099-01-01T00:00:00Z' };
const KULLANICI = { kimlik: 'sub1', ad: 'Umut', kanal: 'yerel' };

const yanit = (durum, govde) => ({ status: durum, ok: durum >= 200 && durum < 300, json: async () => govde });

// sahte(senaryo): fetch, açılan bağlantılar ve olaylarla bağımlılıklar.
function sahte(s = {}) {
  const kayit = { acilan: [], olaylar: [], istekler: [] };
  const durumlar = [...(s.durumlar || [{ durum: 'tamam', kullanici: { ...KULLANICI, kanal: 'baglanti' } }])];
  const b = {
    adres: '/and-giris',
    yontem: s.yontem || 'otomatik',
    yerelZamanAsimi: 30,
    izinZamanAsimi: 60,
    yoklamaAraligi: 1,
    fetch: async (url, se = {}) => {
      kayit.istekler.push(url);
      if (url === '/and-giris/baslat') return yanit(200, { istek: ISTEK, kesif: 'https://ornek.com/.well-known/and-giris.json', kesif_yolu: 'ornek.com' });
      if (url.startsWith('http://127.0.0.1:')) {
        if (!s.kopru) throw new TypeError('Failed to fetch');
        return s.kopru(url, se);
      }
      if (url === '/and-giris/dogrula') return s.dogrula ? s.dogrula(JSON.parse(se.body)) : yanit(200, { kullanici: KULLANICI });
      if (url.startsWith('/and-giris/durum?id=')) {
        const d = durumlar.length > 1 ? durumlar.shift() : durumlar[0];
        if (d === 'ag') throw new TypeError('Failed to fetch');
        if (d === 403) return yanit(403, { hata: 'cerez' });
        if (typeof d === 'number') return { status: d, ok: false, json: async () => { throw new SyntaxError('html'); } };
        return yanit(200, d);
      }
      throw new Error('beklenmeyen istek ' + url);
    },
    ac: (u) => kayit.acilan.push(u),
    bekle: async () => {},
    izinDurumu: async () => (s.izin === undefined ? 'granted' : s.izin),
    odakKaybi: async () => (s.odak === undefined ? true : s.odak),
    durum: (ad, veri) => kayit.olaylar.push([ad, veri]),
    iptalMi: s.iptalMi || (() => false),
  };
  return { b, kayit };
}

const hataKodu = async (p) => {
  try { await p; } catch (e) { return e.kod; }
  return 'hata yok';
};

test('akış: yerel köprü belge döner → dogrula, and:// açılmaz', async () => {
  const { b, kayit } = sahte({ kopru: async () => yanit(200, { belge: 'B' }) });
  const k = await akis(b);
  assert.deepEqual(k, KULLANICI);
  assert.equal(kayit.acilan.length, 0);
  assert.ok(kayit.istekler.includes('/and-giris/dogrula'));
  assert.ok(kayit.istekler.includes(`http://127.0.0.1:${PORTLAR[0]}/giris/v1`));
});

test('akış: köprüye ulaşılamaz → bütün portlar denenir, and:// açılır, durum yoklanır', async () => {
  const { b, kayit } = sahte({ durumlar: [{ durum: 'bekliyor' }, { durum: 'bekliyor' }, { durum: 'tamam', kullanici: { kimlik: 'sub1', kanal: 'baglanti' } }] });
  const k = await akis(b);
  assert.deepEqual(k, { kimlik: 'sub1', kanal: 'baglanti' });
  for (const p of PORTLAR) assert.ok(kayit.istekler.includes(`http://127.0.0.1:${p}/giris/v1`), String(p));
  assert.equal(kayit.acilan.length, 1);
  const u = new URL(kayit.acilan[0]);
  assert.equal(u.protocol, 'and:');
  assert.equal(u.searchParams.get('site'), 'https://ornek.com');
  assert.equal(u.searchParams.get('kod'), 'K7Q4-M2XD');
  assert.equal(u.searchParams.get('kesif'), 'https://ornek.com/.well-known/and-giris.json');
  assert.ok(kayit.olaylar.some(([ad, v]) => ad === 'kod' && v.kod === 'K7Q4-M2XD' && v.kesifYolu === 'ornek.com'));
  assert.ok(kayit.olaylar.some(([ad]) => ad === 'baglanti'), 'and:// yoluna geçiş bildirilir (panel metni değişsin)');
  assert.equal(kayit.istekler.filter((x) => x.startsWith('/and-giris/durum')).length, 3);
});

test('akış: AND\'da reddedildi → hata, and:// açılmaz', async () => {
  const { b, kayit } = sahte({ kopru: async () => yanit(200, { hata: 'reddedildi' }) });
  assert.equal(await hataKodu(akis(b)), 'reddedildi');
  assert.equal(kayit.acilan.length, 0);
});

test('akış: AND\'da bekleyen onay (409) → "bekleyen" hatası', async () => {
  const { b, kayit } = sahte({ kopru: async () => yanit(409, { hata: 'bekleyen' }) });
  assert.equal(await hataKodu(akis(b)), 'bekleyen');
  assert.equal(kayit.acilan.length, 0);
});

test('akış: AND\'ın istek sınırı (429) → "sinir" hatası; başka port ve and:// denenmez', async () => {
  // AND bir siteden dakikada sınırlı istek kabul eder. 429'u "AND yok" saymak ziyaretçiyi
  // yanlış ekrana (and:// ve kod) götürür; doğrusu biraz beklemesini söylemektir.
  const { b, kayit } = sahte({ kopru: async () => yanit(429, { hata: 'sinir' }) });
  assert.equal(await hataKodu(akis(b)), 'sinir');
  assert.equal(kayit.acilan.length, 0);
  assert.deepEqual(kayit.istekler.filter((x) => x.startsWith('http://127.0.0.1:')), [`http://127.0.0.1:${PORTLAR[0]}/giris/v1`]);
  assert.ok(!kayit.olaylar.some(([ad]) => ad === 'baglanti'));
});

test('akış: AND kilitli (503) → and:// ile sürer ve kullanıcıya söylenir', async () => {
  const { b, kayit } = sahte({ kopru: async () => yanit(503, { hata: 'kilitli' }) });
  await akis(b);
  assert.equal(kayit.acilan.length, 1);
  assert.ok(kayit.olaylar.some(([ad]) => ad === 'kilitli'));
});

test('akış: sitenin "saat" hatası koduyla iletilir', async () => {
  const { b } = sahte({ kopru: async () => yanit(200, { belge: 'B' }), dogrula: async () => yanit(400, { hata: 'saat', ileti: '…' }) });
  assert.equal(await hataKodu(akis(b)), 'saat');
});

test('akış: iptal edilince yoklama durur', async () => {
  let n = 0;
  const { b, kayit } = sahte({ durumlar: [{ durum: 'bekliyor' }], iptalMi: () => ++n > 3 });
  assert.equal(await hataKodu(akis(b)), 'iptal');
  assert.ok(kayit.istekler.filter((x) => x.startsWith('/and-giris/durum')).length <= 3);
});

test('akış: süre dolarsa "suresi_doldu"', async () => {
  const { b } = sahte({ durumlar: [{ durum: 'suresi_doldu' }] });
  assert.equal(await hataKodu(akis(b)), 'suresi_doldu');
});

test('akış: yerel ağ izni reddedilmişse köprü hiç denenmez', async () => {
  const { b, kayit } = sahte({ izin: 'denied' });
  await akis(b);
  assert.ok(!kayit.istekler.some((x) => x.startsWith('http://127.0.0.1')));
  assert.equal(kayit.acilan.length, 1);
});

test('akış: yontem "baglanti" köprüyü atlar', async () => {
  const { b, kayit } = sahte({ yontem: 'baglanti', kopru: async () => yanit(200, { belge: 'B' }) });
  await akis(b);
  assert.ok(!kayit.istekler.some((x) => x.startsWith('http://127.0.0.1')));
});

test('akış: köprü başlıkları zaman aşımında → and://; izin sorusu açıkken beklenir', async () => {
  // Zaman aşımı: köprü yanıt vermez (iptal sinyaline uyar).
  const askida = (url, se) => new Promise((_, red) => se.signal.addEventListener('abort', () => red(Object.assign(new Error('abort'), { name: 'AbortError' }))));
  const { b, kayit } = sahte({ kopru: askida });
  await akis(b);
  assert.equal(kayit.acilan.length, 1);
  // İzin sorusu ("prompt"): kısa zaman aşımı uygulanmaz; köprü geç ama gelir.
  const gec = (url, se) => new Promise((coz) => setTimeout(() => coz(yanit(200, { belge: 'B' })), 45));
  const s2 = sahte({ izin: 'prompt', kopru: gec });
  assert.deepEqual(await akis(s2.b), KULLANICI);
  assert.equal(s2.kayit.acilan.length, 0);
  assert.ok(s2.kayit.olaylar.some(([ad]) => ad === 'izin'));
});

test('akış: and:// sonrasında odak değişmezse "indir" önerilir', async () => {
  const { b, kayit } = sahte({ odak: false });
  await akis(b);
  assert.ok(kayit.olaylar.some(([ad]) => ad === 'indir'));
});

test('akış: yoklamada geçici ağ kopması ya da 5xx girişi bozmaz; sürerse "ag"', async () => {
  const { b, kayit } = sahte({ durumlar: [{ durum: 'bekliyor' }, 'ag', 502, 'ag', { durum: 'tamam', kullanici: { kimlik: 'sub1', kanal: 'baglanti' } }] });
  assert.deepEqual(await akis(b), { kimlik: 'sub1', kanal: 'baglanti' });
  assert.equal(kayit.istekler.filter((x) => x.startsWith('/and-giris/durum')).length, 5);
  const s2 = sahte({ durumlar: ['ag'] });
  assert.equal(await hataKodu(akis(s2.b)), 'ag');
  const n = s2.kayit.istekler.filter((x) => x.startsWith('/and-giris/durum')).length;
  assert.ok(n > 3 && n <= 20, `${n} deneme`);
  const s3 = sahte({ durumlar: [{ durum: 'bekliyor' }, 403] });
  assert.equal(await hataKodu(akis(s3.b)), 'cerez', '4xx hemen biter');
});

test('sonra adresi: yalnızca http(s); javascript: ve data: yok sayılır', () => {
  const { sonraAdresi } = _ic;
  const taban = 'https://ornek.com/giris';
  assert.equal(sonraAdresi('/hesabim?a=1', taban), 'https://ornek.com/hesabim?a=1');
  assert.equal(sonraAdresi('https://ornek.com/wp-admin/', taban), 'https://ornek.com/wp-admin/');
  for (const kotu of ['javascript:alert(1)', ' JavaScript:alert(1)', 'data:text/html,<b>x</b>', 'vbscript:x', '', undefined, null]) {
    assert.equal(sonraAdresi(kotu, taban), null, String(kotu));
  }
});

test('giris/ her platformda LF çekilir: WordPress zip\'i ve SRI özeti aynı baytlardan', (t) => {
  // core.autocrlf=true ile Windows'ta çekilen kopya CRLF olursa paketle.js
  // sitedeki zip'ten farklı bir zip üretir.
  const { spawnSync } = require('node:child_process');
  const kok = path.join(__dirname, '..', '..');
  const ls = spawnSync('git', ['ls-files', 'giris'], { cwd: kok, encoding: 'utf8' });
  if (ls.status !== 0) return t.skip('git deposu değil');
  const dosyalar = ls.stdout.split('\n').filter(Boolean);
  const r = spawnSync('git', ['check-attr', 'eol', '--', ...dosyalar], { cwd: kok, encoding: 'utf8' });
  const lfOlmayan = r.stdout.split('\n').filter((s) => s && !s.endsWith(': eol: lf'));
  assert.deepStrictEqual(lfOlmayan, []);
});

test('README: jsDelivr adresi bu sürümün etiketiyle, SRI özeti bu dosyayla aynı', () => {
  // GitHub'daki dosya LF'dir; Windows'ta çekilmiş kopya CRLF olabilir.
  const kaynak = fs.readFileSync(path.join(__dirname, 'and-giris.js'), 'utf8').replace(/\r\n/g, '\n');
  const surum = /var SURUM = '([^']+)'/.exec(kaynak)[1];
  const adres = `https://cdn.jsdelivr.net/gh/AND-community/AND@giris-v${surum}/giris/js/and-giris.js`;
  const sri = 'sha384-' + require('node:crypto').createHash('sha384').update(kaynak).digest('base64');
  for (const ad of ['README.md', 'README.tr.md']) {
    const metin = fs.readFileSync(path.join(__dirname, '..', ad), 'utf8');
    assert.ok(metin.includes(`src="${adres}"`), `${ad}: ${adres}`);
    assert.ok(metin.includes(`integrity="${sri}"`), `${ad}: ${sri}`);
  }
});
