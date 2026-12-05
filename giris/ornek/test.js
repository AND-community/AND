'use strict';
// test.js — örnek sitenin duman testi. Çalıştır: node --test giris/ornek/test.js
const test = require('node:test');
const assert = require('node:assert/strict');
const { siteyiBaslat } = require('./sunucu.js');

test('örnek site: sayfalar, keşif, sağlık, kitaplık', async () => {
  const s = await siteyiBaslat({ port: 0, sessiz: true });
  // Site 127.0.0.1'de dinler; Node 18 localhost'u önce ::1'e çözer ve IPv4'ü denemez.
  const taban = `http://127.0.0.1:${s.address().port}`;
  const koken = `http://localhost:${s.address().port}`; // sitenin kendini bildiği adres
  try {
    let r = await fetch(taban + '/');
    const html = await r.text();
    assert.equal(r.status, 200);
    assert.match(html, /data-and-giris/);
    assert.match(html, /data-adres="\/and-giris"/);
    r = await fetch(taban + '/.well-known/and-giris.json');
    assert.equal(r.status, 200);
    assert.equal((await r.json()).yanit_adresi, koken + '/and-giris/yanit');
    r = await fetch(taban + '/and-giris/saglik');
    assert.equal((await r.json()).surum, 1);
    r = await fetch(taban + '/and-giris.js');
    assert.equal(r.status, 200);
    assert.match(r.headers.get('content-type'), /javascript/);
    r = await fetch(taban + '/hesabim', { redirect: 'manual' });
    assert.equal(r.status, 302, 'oturumsuz hesap sayfası girişe yönlendirir');
  } finally {
    await new Promise((c) => s.close(c));
  }
});
