'use strict';
// test.js — Node.js kütüphanesinin testleri: ortak vektörler (Go ile aynı
// sonuç) ve gerçek bir HTTP sunucusunda giriş akışları.
// Çalıştır: node --test giris/node/test.js

const test = require('node:test');
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const http = require('node:http');
const path = require('node:path');

const { andGiris, belgeDogrula, bellekDepo, HATA_KODLARI, _ic } = require('./and-giris.js');

const vektorler = JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'testdata', 'vektorler.json'), 'utf8'));

// ── AND'ın yerine geçen test yardımcısı (Go'daki BelgeUret'in aynısı) ──

const b64u = (b) => Buffer.from(b).toString('base64url');
const PKCS8_ED25519 = Buffer.from('302e020100300506032b657004220420', 'hex');
const ozelAnahtar = (tohum) => crypto.createPrivateKey({ key: Buffer.concat([PKCS8_ED25519, tohum]), format: 'der', type: 'pkcs8' });
const acikX = (ozel) => crypto.createPublicKey(ozel).export({ format: 'jwk' }).x;

function siteAnahtariTest(tohum, alan) {
  const m = crypto.createHmac('sha256', tohum);
  m.update('AND-GIRIS/site-anahtari/1');
  m.update(Buffer.from([0]));
  m.update(alan);
  return ozelAnahtar(m.digest());
}

function belgeUretTest(tohumHex, peerID, ad, istek, kanal, paylasim, simdi) {
  const tohum = Buffer.from(tohumHex, 'hex');
  const site = siteAnahtariTest(tohum, istek.alan);
  const sub = acikX(site);
  const yuk = { surum: 1, iss: 'and', sub, aud: istek.koken, alan: istek.alan, istek: istek.id, nonce: istek.nonce,
    kanal, iat: simdi, exp: simdi + 120 };
  if (paylasim.ad && istek.istenenler.includes('ad')) {
    const kirpik = Array.from(ad.trim()).slice(0, 64).join('');
    if (kirpik) yuk.name = kirpik;
  }
  if (paylasim.and_kimligi && istek.istenenler.includes('and_kimligi')) {
    yuk.and_id = peerID;
    const veri = Buffer.concat([Buffer.from('AND-GIRIS-KIMLIK/1'), Buffer.from([0]), Buffer.from(istek.alan), Buffer.from([0]), Buffer.from(sub)]);
    yuk.and_kanit = b64u(crypto.sign(null, veri, ozelAnahtar(tohum)));
  }
  const girdi = b64u('{"alg":"EdDSA","typ":"and-giris+jwt"}') + '.' + b64u(JSON.stringify(yuk));
  return girdi + '.' + b64u(crypto.sign(null, Buffer.from(girdi), site));
}

const sonucuCevir = (s) => s && Object.fromEntries(Object.entries({ kimlik: s.kimlik, ad: s.ad, andKimligi: s.and_kimligi, kanal: s.kanal }).filter(([, v]) => v !== undefined));
const beklenenCevir = (b) => ({ koken: b.koken, alan: b.alan, yalnizYerel: b.yalniz_yerel, zorunlu: b.zorunlu });
const unix = (iso) => Math.floor(Date.parse(iso) / 1000);

// ── Vektörler ──

test('vektörler: üretim belgeleri bayt bayt yeniden üretilir', () => {
  assert.ok(vektorler.uretim.length >= 5);
  for (const u of vektorler.uretim) {
    assert.equal(belgeUretTest(vektorler.kimlik_tohumu_hex, vektorler.peer_id, u.ad, u.istek, u.kanal, u.paylasim, u.simdi), u.belge);
  }
});

test('vektörler: siteye özel kimlikler', () => {
  const tohum = Buffer.from(vektorler.kimlik_tohumu_hex, 'hex');
  for (const a of vektorler.alan_vektorleri) assert.equal(acikX(siteAnahtariTest(tohum, a.alan)), a.sub, a.alan);
});

test('vektörler: belgeler Go ile aynı sonucu ya da hata kodunu verir', () => {
  for (const b of vektorler.belgeler) {
    let sonuc = null, kod = '';
    try {
      sonuc = belgeDogrula(b.belge, beklenenCevir(b.beklenen), b.istek, b.simdi);
    } catch (e) {
      kod = e.kod;
      assert.ok(HATA_KODLARI.includes(e.kod), `${b.ad}: bilinmeyen kod ${e.kod} (${e.message})`);
    }
    assert.equal(kod, b.hata, `${b.ad}: hata kodu`);
    assert.deepEqual(sonuc, sonucuCevir(b.sonuc), `${b.ad}: sonuç`);
  }
});

test('vektörler: Peer ID ve kodlar', () => {
  for (const p of vektorler.peer_idler) {
    const a = _ic.peerAnahtari(p.peer_id);
    assert.equal(a ? a.toString('hex') : null, p.acik_anahtar_hex, p.peer_id);
  }
  for (const k of vektorler.kodlar) assert.equal(_ic.kodNormalize(k.girdi), k.normal, k.girdi);
  assert.match(_ic.kodUret(), /^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$/);
});

test('kodNormalize açık API\'de: kendi deposunu yazan site _ic\'e uzanmaz', () => {
  const { kodNormalize } = require('./and-giris.js');
  assert.equal(typeof kodNormalize, 'function');
  for (const k of vektorler.kodlar) assert.equal(kodNormalize(k.girdi), k.normal, k.girdi);
});

test('köken normalleştirme', () => {
  assert.equal(_ic.kokenNormalize('https://Ornek.com:443/', false), 'https://ornek.com');
  assert.throws(() => _ic.kokenNormalize('http://ornek.com', false), /https/);
  assert.throws(() => _ic.kokenNormalize('http://localhost:3000', false));
  assert.equal(_ic.kokenNormalize('http://localhost:3000', true), 'http://localhost:3000');
  assert.throws(() => _ic.kokenNormalize('https://ornek.com/yol', false));
});

// ── Akışlar ──

const T0 = 1764756000;
const TOHUM = vektorler.kimlik_tohumu_hex;
const PEER = vektorler.peer_id;

async function testSitesi(ayar = {}) {
  const girisler = [];
  const durum = { simdi: T0 };
  const isle = andGiris({
    koken: 'https://ornek.com', ad: 'Örnek', istenenler: ['ad'],
    saat: () => new Date(durum.simdi * 1000),
    girisYapildi: async (k, req, res) => { girisler.push(k); res.setHeader('Set-Cookie', 'oturum=acik; Path=/'); },
    ...ayar,
  });
  const sunucu = http.createServer((req, res) => isle(req, res));
  await new Promise((r) => sunucu.listen(0, '127.0.0.1', r));
  const taban = `http://127.0.0.1:${sunucu.address().port}`;
  const iste = async (yontem, yol, { cerez, govde, basliklar = {} } = {}) => {
    const h = { ...basliklar };
    if (cerez) h.cookie = `and_giris=${cerez}`;
    if (govde !== undefined) h['content-type'] = 'application/json';
    const r = await fetch(taban + yol, { method: yontem, headers: h, redirect: 'manual', body: govde === undefined ? undefined : JSON.stringify(govde) });
    const metin = await r.text();
    let json = null;
    try { json = JSON.parse(metin); } catch { /* düz metin */ }
    return { kod: r.status, json, metin, basliklar: r.headers };
  };
  const baslat = async (cerez, basliklar) => {
    const r = await iste('POST', '/and-giris/baslat', { govde: {}, cerez, basliklar });
    assert.equal(r.kod, 200, r.metin);
    const sc = r.basliklar.get('set-cookie') || '';
    const m = /and_giris=([^;]+)/.exec(sc);
    assert.ok(m, 'and_giris çerezi');
    assert.match(sc, /HttpOnly/i);
    assert.match(sc, /SameSite=Lax/i);
    assert.match(sc, /Secure/i);
    return { istek: r.json.istek, cerez: m[1], yanit: r.json };
  };
  return { isle, iste, baslat, girisler, durum, kapat: () => new Promise((r) => sunucu.close(r)) };
}

const belge = (istek, kanal, simdi = T0) => belgeUretTest(TOHUM, PEER, 'Umut', istek, kanal, { ad: true }, simdi);

test('akış: yerel köprü (dogrula)', async () => {
  const s = await testSitesi();
  try {
    const { istek, cerez } = await s.baslat();
    const b = belge(istek, 'yerel');
    let r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: b } });
    assert.equal(r.kod, 403); assert.equal(r.json.hata, 'cerez');
    r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: b }, cerez });
    assert.equal(r.kod, 200, r.metin);
    assert.deepEqual(r.json.kullanici, { kimlik: vektorler.alan_vektorleri[0].sub, ad: 'Umut', kanal: 'yerel' });
    assert.equal(s.girisler.length, 1);
    assert.equal(s.girisler[0].ad, 'Umut');
    assert.match(r.basliklar.get('set-cookie') || '', /oturum=acik/);
    r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: b }, cerez });
    assert.equal(r.kod, 400); assert.equal(r.json.hata, 'istek');
    assert.equal(s.girisler.length, 1);
  } finally { await s.kapat(); }
});

test('akış: and:// ve kod (istek, yanit, durum)', async () => {
  const s = await testSitesi();
  try {
    const { istek, cerez } = await s.baslat();
    let r = await s.iste('GET', '/and-giris/istek?kod=' + encodeURIComponent(istek.kod.toLowerCase()));
    assert.equal(r.kod, 200, r.metin);
    assert.equal(r.json.istek.id, istek.id);
    r = await s.iste('GET', '/and-giris/durum?id=' + istek.id, { cerez });
    assert.equal(r.json.durum, 'bekliyor');
    r = await s.iste('POST', '/and-giris/yanit', { govde: { belge: belge(r.json.istek || istek, 'baglanti') } });
    assert.equal(r.kod, 200, r.metin);
    assert.equal(s.girisler.length, 0, 'giriş AND\'ın isteğinde yapılmamalı');
    r = await s.iste('GET', '/and-giris/durum?id=' + istek.id, { cerez: 'baska-tarayici-baska-tarayici-baska-tarayici' });
    assert.equal(r.kod, 403);
    r = await s.iste('GET', '/and-giris/durum?id=' + istek.id, { cerez });
    assert.equal(r.json.durum, 'tamam', r.metin);
    assert.equal(s.girisler.length, 1);
    assert.equal(s.girisler[0].kanal, 'baglanti');
    r = await s.iste('GET', '/and-giris/istek?kod=' + istek.kod);
    assert.equal(r.kod, 404);
    const ikinci = await s.baslat();
    s.durum.simdi = T0 + 12 * 60;
    r = await s.iste('GET', '/and-giris/durum?id=' + ikinci.istek.id, { cerez: ikinci.cerez });
    assert.equal(r.json.durum, 'suresi_doldu');
  } finally { await s.kapat(); }
});

test('akış: kod ve IP deneme sınırı', async () => {
  const s = await testSitesi();
  try {
    const { istek } = await s.baslat();
    for (let i = 1; i <= 6; i++) {
      const r = await s.iste('GET', '/and-giris/istek?kod=' + istek.kod);
      assert.equal(r.kod, i <= 5 ? 200 : 429, `${i}. getirme`);
      if (i === 6) assert.equal(r.json.hata, 'sinir');
    }
  } finally { await s.kapat(); }
  const s2 = await testSitesi();
  try {
    for (let i = 1; i <= 31; i++) {
      const r = await s2.iste('GET', '/and-giris/istek?kod=0000-0000');
      assert.equal(r.kod, i <= 30 ? 404 : 429, `${i}. yanlış kod`);
    }
  } finally { await s2.kapat(); }
});

test('akış: keşif ve sağlık', async () => {
  const s = await testSitesi();
  try {
    let r = await s.iste('GET', '/.well-known/and-giris.json');
    assert.equal(r.kod, 200);
    assert.equal(r.basliklar.get('access-control-allow-origin'), '*');
    assert.deepEqual(r.json, { surum: 1, ad: 'Örnek', istek_adresi: 'https://ornek.com/and-giris/istek', yanit_adresi: 'https://ornek.com/and-giris/yanit' });
    r = await s.iste('GET', '/and-giris/saglik');
    assert.equal(r.basliklar.get('access-control-allow-origin'), '*');
    assert.deepEqual(r.json, { surum: 1, koken: 'https://ornek.com', alan: 'ornek.com', saat: T0, kesif: true, oturum: 'yok' });
    const { yanit } = await s.baslat();
    assert.equal(yanit.kesif, 'https://ornek.com/.well-known/and-giris.json');
    assert.equal(yanit.kesif_yolu, 'ornek.com');
    r = await s.iste('GET', '/baska');
    assert.equal(r.kod, 404);
  } finally { await s.kapat(); }
});

test('akış: Host başlığı yok sayılır (ters vekil)', async () => {
  const s = await testSitesi();
  try {
    const { istek, cerez, yanit } = await s.baslat(undefined, { 'x-forwarded-host': 'kotu.com' });
    assert.equal(istek.koken, 'https://ornek.com');
    assert.equal(yanit.kesif, 'https://ornek.com/.well-known/and-giris.json');
    const r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: belge(istek, 'yerel') }, cerez });
    assert.equal(r.kod, 200, r.metin);
  } finally { await s.kapat(); }
});

test('yanlış ayar açık iletiyle reddedilir', () => {
  const gir = async () => {};
  assert.throws(() => andGiris({ koken: 'http://ornek.com', girisYapildi: gir }), /https/);
  assert.throws(() => andGiris({ koken: 'https://ornek.com', girisYapildi: 'hesap' }), /girisYapildi/);
  assert.throws(() => andGiris({ koken: 'https://ornek.com', alan: 'baska.com', girisYapildi: gir }), /alan/);
  assert.throws(() => andGiris({ koken: 'https://ornek.com', istenenler: ['eposta'], girisYapildi: gir }), /eposta/);
  assert.throws(() => andGiris({ koken: 'https://ornek.com', onek: 'and-giris/', girisYapildi: gir }), /onek/);
  assert.doesNotThrow(() => andGiris({ koken: 'http://localhost:3000', gelistirici: true, girisYapildi: gir }));
});

test('akış: saat kayması "saat" koduyla döner', async () => {
  const s = await testSitesi();
  try {
    const { istek, cerez } = await s.baslat();
    const r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: belge(istek, 'yerel', T0 - 300) }, cerez });
    assert.equal(r.kod, 400); assert.equal(r.json.hata, 'saat');
  } finally { await s.kapat(); }
});

test('akış: iki sekme aynı çerezi paylaşır', async () => {
  const s = await testSitesi();
  try {
    const bir = await s.baslat();
    const iki = await s.baslat(bir.cerez);
    assert.equal(iki.cerez, bir.cerez);
    for (const ist of [bir.istek, iki.istek]) {
      const r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: belge(ist, 'yerel') }, cerez: bir.cerez });
      assert.equal(r.kod, 200, r.metin);
    }
  } finally { await s.kapat(); }
});

test('Express gibi: eşleşmeyen yol next()\'e gider, ayrıştırılmış gövde kullanılır', async () => {
  const depo = bellekDepo();
  const isle = andGiris({ koken: 'https://ornek.com', girisYapildi: async () => {}, depo });
  let sonraki = false;
  await isle({ url: '/baska', method: 'GET', headers: {}, socket: {} }, {}, () => { sonraki = true; });
  assert.ok(sonraki);
});

// ── Hazır oturum (girisYapildi verilmeyince) ──

const ANAHTAR = 'test-anahtari-test-anahtari-test-anahtari';
const oturumCerezi = (r) => {
  const m = /and_giris_oturum=([^;,]*)/.exec(r.basliklar.get('set-cookie') || '');
  return m ? m[1] : null;
};

test('hazır oturum: giriş çerezi, kullanici(req), ben ve cikis', async () => {
  const s = await testSitesi({ girisYapildi: undefined, oturumAnahtari: ANAHTAR });
  try {
    const { istek, cerez } = await s.baslat();
    let r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: belge(istek, 'yerel') }, cerez });
    assert.equal(r.kod, 200, r.metin);
    const sc = r.basliklar.get('set-cookie') || '';
    assert.match(sc, /and_giris_oturum=[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+; Path=\/; Max-Age=2592000; HttpOnly; SameSite=Lax; Secure/);
    const oturum = oturumCerezi(r);
    const beklenen = { kimlik: vektorler.alan_vektorleri[0].sub, ad: 'Umut', kanal: 'yerel' };

    r = await s.iste('GET', '/and-giris/ben', { basliklar: { cookie: 'x=1; and_giris_oturum=' + oturum } });
    assert.equal(r.kod, 200, r.metin);
    assert.deepEqual(r.json, { kullanici: beklenen });
    assert.equal(r.basliklar.get('cache-control'), 'no-store');
    assert.equal(r.basliklar.get('access-control-allow-origin'), null);
    assert.deepEqual(s.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + oturum } }), { kimlik: beklenen.kimlik, ad: 'Umut', kanal: 'yerel' });

    // Değiştirilmiş, eksik ya da süresi geçmiş çerez kimseyi tanıtmaz.
    const [yuk, imza] = oturum.split('.');
    const sahte = b64u(JSON.stringify({ ...JSON.parse(Buffer.from(yuk, 'base64url')), kimlik: 'A'.repeat(43) })) + '.' + imza;
    for (const c of [sahte, yuk, yuk + '.', 'bozuk', '']) {
      assert.equal(s.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + c } }), null, c);
    }
    r = await s.iste('GET', '/and-giris/ben', { basliklar: { cookie: 'and_giris_oturum=' + sahte } });
    assert.deepEqual(r.json, { kullanici: null });
    assert.equal(s.isle.kullanici({ headers: {} }), null);
    s.durum.simdi = T0 + 30 * 86400 - 1;
    assert.ok(s.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + oturum } }));
    s.durum.simdi = T0 + 30 * 86400 + 1;
    assert.equal(s.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + oturum } }), null);
    s.durum.simdi = T0;

    // Çıkış: yalnızca POST, başka kökenden değil; ?sonra yalnızca bu sitenin yolu.
    r = await s.iste('GET', '/and-giris/cikis');
    assert.equal(r.kod, 405);
    r = await s.iste('POST', '/and-giris/cikis', { basliklar: { origin: 'https://kotu.com', cookie: 'and_giris_oturum=' + oturum } });
    assert.equal(r.kod, 403);
    assert.equal(oturumCerezi(r), null);
    r = await s.iste('POST', '/and-giris/cikis?sonra=%2Fhesap%3Fa%3D1', { basliklar: { origin: 'https://ornek.com', cookie: 'and_giris_oturum=' + oturum } });
    assert.equal(r.kod, 303);
    assert.equal(r.basliklar.get('location'), '/hesap?a=1');
    assert.match(r.basliklar.get('set-cookie') || '', /and_giris_oturum=; Path=\/; Max-Age=0; HttpOnly; SameSite=Lax; Secure/);
    for (const sonra of ['//kotu.com', '/\\kotu.com', 'https://kotu.com', 'hesap']) {
      r = await s.iste('POST', '/and-giris/cikis?sonra=' + encodeURIComponent(sonra));
      assert.equal(r.kod, 303, sonra);
      assert.equal(r.basliklar.get('location'), '/', sonra);
    }
  } finally { await s.kapat(); }
});

test('hazır oturum: kodla girişte çerez tarayıcının durum isteğinde verilir', async () => {
  const s = await testSitesi({ girisYapildi: undefined, oturumAnahtari: ANAHTAR });
  try {
    const { istek, cerez } = await s.baslat();
    let r = await s.iste('POST', '/and-giris/yanit', { govde: { belge: belge(istek, 'baglanti') } });
    assert.equal(r.kod, 200, r.metin);
    assert.equal(oturumCerezi(r), null, 'AND\'ın isteğine oturum çerezi verilmez');
    r = await s.iste('GET', '/and-giris/durum?id=' + istek.id, { cerez });
    assert.equal(r.json.durum, 'tamam', r.metin);
    const k = s.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + oturumCerezi(r) } });
    assert.equal(k.kanal, 'baglanti');
  } finally { await s.kapat(); }
});

test('hazır oturum: girisYapildi varken kapalı, oturum: true ile ikisi birden', async () => {
  const s = await testSitesi();
  try {
    let r = await s.iste('GET', '/and-giris/ben');
    assert.equal(r.kod, 404);
    r = await s.iste('POST', '/and-giris/cikis');
    assert.equal(r.kod, 404);
    assert.equal(s.isle.kullanici({ headers: {} }), null);
  } finally { await s.kapat(); }
  const s2 = await testSitesi({ oturum: true, oturumAnahtari: ANAHTAR });
  try {
    const { istek, cerez } = await s2.baslat();
    const r = await s2.iste('POST', '/and-giris/dogrula', { govde: { belge: belge(istek, 'yerel') }, cerez });
    assert.equal(r.kod, 200, r.metin);
    assert.match(r.basliklar.get('set-cookie') || '', /oturum=acik/);
    assert.ok(oturumCerezi(r), 'and_giris_oturum da verilir');
    assert.equal(s2.girisler.length, 1);
  } finally { await s2.kapat(); }
  // girisYapildi girişi reddederse oturum açılmaz.
  const s3 = await testSitesi({ oturum: true, oturumAnahtari: ANAHTAR, girisYapildi: async () => { throw new Error('Kayıt kapalı.'); } });
  try {
    const { istek, cerez } = await s3.baslat();
    const r = await s3.iste('POST', '/and-giris/dogrula', { govde: { belge: belge(istek, 'yerel') }, cerez });
    assert.equal(r.kod, 403);
    assert.equal(r.json.ileti, 'Kayıt kapalı.');
    assert.equal(oturumCerezi(r), null);
  } finally { await s3.kapat(); }
});

test('hazır oturum: anahtar ayardan, AND_GIRIS_ANAHTAR\'dan ya da geçici', async () => {
  const eski = process.env.AND_GIRIS_ANAHTAR;
  const kur = (ayar) => andGiris({ koken: 'https://ornek.com', ...ayar });
  try {
    delete process.env.AND_GIRIS_ANAHTAR;
    assert.throws(() => kur({ oturumAnahtari: 'kisa' }), /oturumAnahtari/);
    assert.throws(() => kur({ oturum: false }), /girisYapildi/);
    process.env.AND_GIRIS_ANAHTAR = 'kisa';
    assert.throws(() => kur({}), /AND_GIRIS_ANAHTAR/);

    // Aynı anahtarlı iki süreç birbirinin çerezini tanır; geçici anahtarlılar tanımaz.
    const cerezle = async (ayar) => {
      const s = await testSitesi({ girisYapildi: undefined, ...ayar });
      try {
        const { istek, cerez } = await s.baslat();
        const r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: belge(istek, 'yerel') }, cerez });
        const saglik = await s.iste('GET', '/and-giris/saglik');
        return { oturum: oturumCerezi(r), durum: saglik.json.oturum, isle: s.isle };
      } finally { await s.kapat(); }
    };
    process.env.AND_GIRIS_ANAHTAR = ANAHTAR;
    const a = await cerezle({});
    const b = await cerezle({});
    assert.equal(a.durum, 'kalici');
    assert.ok(b.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + a.oturum } }), 'AND_GIRIS_ANAHTAR paylaşılır');
    const c = await cerezle({ oturumAnahtari: ANAHTAR + 'x' });
    assert.equal(b.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + c.oturum } }), null, 'ayardaki anahtar ortamdakinden önce gelir');
    delete process.env.AND_GIRIS_ANAHTAR;
    const g1 = await cerezle({});
    const g2 = await cerezle({});
    assert.equal(g1.durum, 'gecici');
    assert.ok(g1.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + g1.oturum } }));
    assert.equal(g2.isle.kullanici({ headers: { cookie: 'and_giris_oturum=' + g1.oturum } }), null);
    // Aynı anahtar başka bir kökende geçmez.
    process.env.AND_GIRIS_ANAHTAR = ANAHTAR;
    const baska = andGiris({ koken: 'https://baska.com' });
    assert.equal(baska.kullanici({ headers: { cookie: 'and_giris_oturum=' + a.oturum } }), null);
  } finally {
    if (eski === undefined) delete process.env.AND_GIRIS_ANAHTAR; else process.env.AND_GIRIS_ANAHTAR = eski;
  }
});

// ── Güvenlik sertleştirmeleri ──

test('güvenlik: bellek deposu sınırlı, en eski kayıt düşer', () => {
  const d = bellekDepo();
  for (let i = 0; i <= 10000; i++) d.kaydet({ istek: { id: `id-${i}`, kod: `${String(Math.floor(i / 10000)).padStart(4, '0')}-${String(i % 10000).padStart(4, '0')}` }, durum: 'bekliyor' });
  assert.equal(d.id('id-0'), null, 'en eski kayıt düşmeli');
  assert.equal(d.kod('0000-0000'), null, 'en eski kaydın kodu da düşmeli');
  assert.ok(d.id('id-10000'), 'en yeni kayıt kalmalı');
  assert.ok(d.id('id-1'), 'sınırın içindeki kayıt kalmalı');
});

// sahteIstek, işleyiciyi HTTP sunucusu olmadan çağırır (uzak adresi seçmek için).
async function sahteIstek(isle, { yontem = 'GET', yol, uzak = '203.0.113.7', ip, basliklar = {} }) {
  const res = { statusCode: 200, b: {}, govde: '', headersSent: false, writableEnded: false,
    setHeader(k, v) { this.b[k.toLowerCase()] = v; }, getHeader(k) { return this.b[k.toLowerCase()]; },
    end(g) { this.govde = g || ''; this.writableEnded = true; } };
  await isle({ method: yontem, url: yol, headers: basliklar, socket: { remoteAddress: uzak }, ...(ip ? { ip } : {}) }, res);
  return res;
}

test('güvenlik: IP sayaçları ayıklanır, IPv6 /64 ağına göre sayılır, req.ip (Express trust proxy) önce gelir', async () => {
  const durum = { simdi: T0 };
  const isle = andGiris({ koken: 'https://ornek.com', saat: () => new Date(durum.simdi * 1000) });
  for (let i = 0; i < 50; i++) await sahteIstek(isle, { yol: '/and-giris/istek?kod=0000-0000', uzak: `198.51.100.${i}` });
  durum.simdi += 120;
  await sahteIstek(isle, { yol: '/and-giris/istek?kod=0000-0000' });
  assert.equal(isle._ic.ipSayisi(), 1, 'eski IP sayaçları silinmeli');
  let son;
  for (let i = 1; i <= 31; i++) son = await sahteIstek(isle, { yol: '/and-giris/istek?kod=0000-0000', uzak: `2001:db8:1:2::${i.toString(16)}` });
  assert.equal(son.statusCode, 429, 'aynı /64 tek IP sayılır');
  for (let i = 1; i <= 31; i++) son = await sahteIstek(isle, { yol: '/and-giris/istek?kod=0000-0000', uzak: '127.0.0.1', ip: `192.0.2.${i}` });
  assert.equal(son.statusCode, 404, 'vekil arkasında req.ip ayrı istemcileri ayırır');
  assert.deepEqual(['::ffff:127.0.0.1', '203.0.113.7', '2001:0db8:0001:0002:ffff:0:0:1', 'fe80::1%eth0'].map(_ic.ipAnahtari),
    ['127.0.0.1', '203.0.113.7', '2001:db8:1:2::/64', 'fe80:0:0:0::/64']);
});

test('güvenlik: aynı istek eşzamanlı yoklamada ve doğrulamada tek giriş yaptırır', async () => {
  const ic = bellekDepo();
  const bekle = (ms) => new Promise((r) => setTimeout(r, ms));
  const depo = { kaydet: (k) => ic.kaydet(k), kod: (k) => ic.kod(k), guncelle: async (k) => { await bekle(5); ic.guncelle(k); }, id: async (i) => { await bekle(10); return ic.id(i); } };
  const s = await testSitesi({ depo });
  try {
    let { istek, cerez } = await s.baslat();
    let r = await s.iste('POST', '/and-giris/yanit', { govde: { belge: belge(istek, 'baglanti') } });
    assert.equal(r.kod, 200, r.metin);
    await Promise.all(Array.from({ length: 8 }, () => s.iste('GET', '/and-giris/durum?id=' + istek.id, { cerez })));
    assert.equal(s.girisler.length, 1, 'durum yarışı');
    ({ istek, cerez } = await s.baslat());
    const b = belge(istek, 'yerel');
    await Promise.all(Array.from({ length: 8 }, () => s.iste('POST', '/and-giris/dogrula', { govde: { belge: b }, cerez })));
    assert.equal(s.girisler.length, 2, 'dogrula yarışı');
  } finally { await s.kapat(); }
});

test('güvenlik: başka kökenden baslat ve dogrula reddedilir', async () => {
  const s = await testSitesi();
  try {
    let r = await s.iste('POST', '/and-giris/baslat', { govde: {}, basliklar: { origin: 'https://kotu.com' } });
    assert.equal(r.kod, 403); assert.equal(r.json.hata, 'koken');
    await s.baslat(undefined, { origin: 'https://ornek.com' });
    await s.baslat(undefined, { origin: 'null' });
    const { istek, cerez } = await s.baslat();
    const b = belge(istek, 'yerel');
    r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: b }, cerez, basliklar: { origin: 'https://kotu.com' } });
    assert.equal(r.kod, 403); assert.equal(r.json.hata, 'koken');
    assert.equal(s.girisler.length, 0);
    r = await s.iste('POST', '/and-giris/dogrula', { govde: { belge: b }, cerez, basliklar: { origin: 'https://ornek.com' } });
    assert.equal(r.kod, 200, r.metin);
  } finally { await s.kapat(); }
});

test('güvenlik: iç hatanın ayrıntısı yanıtta dönmez, günlüğe yazılır; JSON yanıtlarında nosniff', async () => {
  const depo = { ...bellekDepo(), kaydet() { throw new Error('connect ECONNREFUSED 10.0.0.5:6379 parola=gizli123'); } };
  const s = await testSitesi({ depo });
  const eski = console.error;
  const gunluk = [];
  console.error = (...a) => gunluk.push(a.join(' '));
  try {
    const r = await s.iste('POST', '/and-giris/baslat', { govde: {} });
    assert.equal(r.kod, 500);
    assert.doesNotMatch(r.metin, /gizli123|10\.0\.0\.5/);
    assert.match(gunluk.join('\n'), /gizli123/, 'ayrıntı sunucu günlüğünde');
    for (const yol of ['/and-giris/saglik', '/.well-known/and-giris.json', '/and-giris/durum?id=yok']) {
      const y = await s.iste('GET', yol);
      assert.equal(y.basliklar.get('x-content-type-options'), 'nosniff', yol);
    }
  } finally { console.error = eski; await s.kapat(); }
});
