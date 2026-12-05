'use strict';
// sunucu.js — "AND ile Giriş"in en küçük çalışan örneği (bağımlılıksız).
//
//   node giris/ornek/sunucu.js            → http://localhost:3000
//   node giris/ornek/sunucu.js --port 8080
//
// Yerelde denemek için AND'da Ayarlar › Web siteleriyle giriş › Geliştirici
// kipi açık olmalı (http://localhost kökenlerine izin verir). Gerçek sitede
// köken https:// olur ve geliştirici kipi gerekmez.

const crypto = require('node:crypto');
const fs = require('node:fs');
const http = require('node:http');
const path = require('node:path');
const { andGiris } = require('../node/and-giris.js');

const sayfa = (ad) => fs.readFileSync(path.join(__dirname, 'sayfalar', ad), 'utf8');
// html, sayfayı sıkı bir CSP ile gönderir: satır içi stil yalnızca sayfanın
// kendi <style>'ı (özetiyle), betik yalnızca bu sunucudan, bağlantı bu sunucuya
// ve AND'ın yerel köprüsüne. Düğme bu CSP'de 'unsafe-inline' olmadan çalışır.
const KOPRU = 'http://127.0.0.1:47391 http://127.0.0.1:47392 http://127.0.0.1:47393';
function html(res, govde) {
  const stiller = [...govde.matchAll(/<style>([\s\S]*?)<\/style>/g)]
    .map((m) => `'sha256-${crypto.createHash('sha256').update(m[1]).digest('base64')}'`);
  res.setHeader('Content-Type', 'text/html; charset=utf-8');
  res.setHeader('Content-Security-Policy', ["default-src 'none'", "script-src 'self'", `style-src ${stiller.join(' ') || "'none'"}`,
    "img-src 'self'", `connect-src 'self' ${KOPRU}`, "form-action 'self'", "base-uri 'none'", "frame-ancestors 'none'"].join('; '));
  return res.end(govde);
}
const kacis = (s) => String(s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

function siteyiBaslat({ port = 3000, sessiz = false } = {}) {
  const oturumlar = new Map(); // oturum çerezi → kullanıcı kimliği
  const kullanicilar = new Map(); // kimlik → { ad, ilk, son, kanal }
  const sunucu = http.createServer();
  let giris = null;

  const oturumKullanicisi = (req) => {
    const m = /(?:^|;\s*)oturum=([A-Za-z0-9_-]+)/.exec(req.headers.cookie || '');
    const kimlik = m && oturumlar.get(m[1]);
    return kimlik ? { kimlik, ...kullanicilar.get(kimlik) } : null;
  };

  sunucu.on('request', async (req, res) => {
    const url = new URL(req.url, 'http://yerel');
    if (url.pathname === '/' && req.method === 'GET') {
      return html(res, sayfa('giris.html'));
    }
    if (url.pathname === '/and-giris.js') {
      res.setHeader('Content-Type', 'text/javascript; charset=utf-8');
      return res.end(fs.readFileSync(path.join(__dirname, '..', 'js', 'and-giris.js')));
    }
    if (url.pathname === '/hesabim') {
      const k = oturumKullanicisi(req);
      if (!k) {
        res.writeHead(302, { Location: '/' });
        return res.end();
      }
      return html(res, sayfa('hesabim.html')
        .replace('{{ad}}', kacis(k.ad || 'AND kullanıcısı'))
        .replace('{{kimlik}}', kacis(k.kimlik))
        .replace('{{kanal}}', kacis(k.kanal === 'yerel' ? 'yerel köprü (tarayıcı doğruladı)' : 'and:// bağlantısı ya da kod'))
        .replace('{{ilk}}', kacis(k.ilk)));
    }
    if (url.pathname === '/cikis' && req.method === 'POST') {
      const m = /(?:^|;\s*)oturum=([A-Za-z0-9_-]+)/.exec(req.headers.cookie || '');
      if (m) oturumlar.delete(m[1]);
      res.writeHead(303, { Location: '/', 'Set-Cookie': 'oturum=; Path=/; Max-Age=0' });
      return res.end();
    }
    return giris(req, res);
  });

  return new Promise((coz) => {
    sunucu.listen(port, '127.0.0.1', () => {
      const koken = `http://localhost:${sunucu.address().port}`;
      giris = andGiris({
        koken,
        ad: 'AND ile Giriş örneği',
        gelistirici: true,
        istenenler: ['ad'],
        // Kullanıcı AND ile giriş yapınca: hesabı bul ya da aç, oturumu aç.
        girisYapildi: async (k, req, res) => {
          const simdi = new Date().toISOString();
          const eski = kullanicilar.get(k.kimlik);
          kullanicilar.set(k.kimlik, { ad: k.ad, ilk: eski ? eski.ilk : simdi, son: simdi, kanal: k.kanal });
          const oturum = crypto.randomBytes(24).toString('base64url');
          oturumlar.set(oturum, k.kimlik);
          res.setHeader('Set-Cookie', `oturum=${oturum}; Path=/; HttpOnly; SameSite=Lax`);
        },
      });
      if (!sessiz) console.log(`AND ile Giriş örneği: ${koken}`);
      coz(sunucu);
    });
  });
}

module.exports = { siteyiBaslat };

if (require.main === module) {
  const i = process.argv.indexOf('--port');
  siteyiBaslat({ port: i > 0 ? Number(process.argv[i + 1]) : 3000 });
}
