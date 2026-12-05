#!/usr/bin/env node
'use strict';
// paketle.js — WordPress eklentisini kurulabilir zip'e paketler: and-giris/
// klasörünü, ortak kütüphaneyi (giris/php/and-giris.php → lib/, giris/js/and-giris.js
// → lib/) ve lisansı birleştirir. Çıktı: giris/wordpress/dist/and-giris/ ve
// giris/wordpress/dist/and-giris.zip (Eklentiler › Yeni ekle › Eklenti yükle).
// Bağımlılık yok; aynı girdiden hep aynı zip çıkar.
// Çalıştır: node giris/wordpress/paketle.js

const fs = require('node:fs');
const path = require('node:path');
const zlib = require('node:zlib');

const BURA = __dirname;
const GIRIS = path.join(BURA, '..');
const DIST = path.join(BURA, 'dist');
const HEDEF = path.join(DIST, 'and-giris');

// Kütüphane eklentinin içinde doğrudan istenirse hiçbir şey yapmasın (WordPress kuralı).
function kutuphane() {
  const k = fs.readFileSync(path.join(GIRIS, 'php', 'and-giris.php'), 'utf8');
  const m = /declare\(strict_types=1\);\r?\n/.exec(k);
  if (!m) throw new Error('giris/php/and-giris.php: declare(strict_types=1); satırı bulunamadı');
  const son = m.index + m[0].length;
  return k.slice(0, son) + "\n// WordPress eklentisinin parçası: doğrudan istenirse hiçbir şey yapmaz.\nif (!defined('ABSPATH')) {\n    exit;\n}\n" + k.slice(son);
}

function dosyalar(kok, onek) {
  const sonuc = [];
  for (const ad of fs.readdirSync(kok).sort()) {
    const tam = path.join(kok, ad);
    if (fs.statSync(tam).isDirectory()) sonuc.push(...dosyalar(tam, onek + ad + '/'));
    else sonuc.push({ ad: onek + ad, veri: fs.readFileSync(tam) });
  }
  return sonuc;
}

const CRC = (() => {
  const t = new Uint32Array(256);
  for (let n = 0; n < 256; n++) {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    t[n] = c >>> 0;
  }
  return t;
})();

function crc32(b) {
  let c = 0xffffffff;
  for (const x of b) c = CRC[(c ^ x) & 0xff] ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}

// Klasör girdileri "/" ile biter. Tarih sabit (1 Ocak 2026): zip tekrar üretilebilir.
function zip(girdiler) {
  const TARIH = ((2026 - 1980) << 9) | (1 << 5) | 1;
  const yerel = [];
  const merkez = [];
  let konum = 0;
  for (const { ad, veri } of girdiler) {
    const klasor = ad.endsWith('/');
    const adB = Buffer.from(ad, 'utf8');
    const govde = klasor ? Buffer.alloc(0) : zlib.deflateRawSync(veri, { level: 9 });
    const crc = klasor ? 0 : crc32(veri);
    const boy = klasor ? 0 : veri.length;
    const y = Buffer.alloc(30);
    y.writeUInt32LE(0x04034b50, 0);
    y.writeUInt16LE(20, 4);
    y.writeUInt16LE(0x0800, 6); // ad UTF-8
    y.writeUInt16LE(klasor ? 0 : 8, 8);
    y.writeUInt16LE(0, 10);
    y.writeUInt16LE(TARIH, 12);
    y.writeUInt32LE(crc, 14);
    y.writeUInt32LE(govde.length, 18);
    y.writeUInt32LE(boy, 22);
    y.writeUInt16LE(adB.length, 26);
    y.writeUInt16LE(0, 28);
    yerel.push(y, adB, govde);
    const m = Buffer.alloc(46);
    m.writeUInt32LE(0x02014b50, 0);
    m.writeUInt16LE(0x0314, 4); // Unix, sürüm 2.0
    m.writeUInt16LE(20, 6);
    m.writeUInt16LE(0x0800, 8);
    m.writeUInt16LE(klasor ? 0 : 8, 10);
    m.writeUInt16LE(0, 12);
    m.writeUInt16LE(TARIH, 14);
    m.writeUInt32LE(crc, 16);
    m.writeUInt32LE(govde.length, 20);
    m.writeUInt32LE(boy, 24);
    m.writeUInt16LE(adB.length, 28);
    m.writeUInt32LE(klasor ? ((0o40755 << 16) | 0x10) >>> 0 : (0o100644 << 16) >>> 0, 38);
    m.writeUInt32LE(konum, 42);
    merkez.push(m, adB);
    konum += 30 + adB.length + govde.length;
  }
  const merkezB = Buffer.concat(merkez);
  const son = Buffer.alloc(22);
  son.writeUInt32LE(0x06054b50, 0);
  son.writeUInt16LE(girdiler.length, 8);
  son.writeUInt16LE(girdiler.length, 10);
  son.writeUInt32LE(merkezB.length, 12);
  son.writeUInt32LE(konum, 16);
  return Buffer.concat([...yerel, merkezB, son]);
}

function paketle() {
  const girdiler = [
    ...dosyalar(path.join(BURA, 'and-giris'), 'and-giris/'),
    { ad: 'and-giris/LICENSE', veri: fs.readFileSync(path.join(GIRIS, 'LICENSE')) },
    { ad: 'and-giris/lib/and-giris.php', veri: Buffer.from(kutuphane(), 'utf8') },
    { ad: 'and-giris/lib/and-giris.js', veri: fs.readFileSync(path.join(GIRIS, 'js', 'and-giris.js')) },
  ];
  const klasorler = new Set();
  for (const g of girdiler) {
    const p = g.ad.split('/');
    for (let i = 1; i < p.length; i++) klasorler.add(p.slice(0, i).join('/') + '/');
  }
  const hepsi = [...[...klasorler].map((ad) => ({ ad })), ...girdiler].sort((a, b) => (a.ad < b.ad ? -1 : a.ad > b.ad ? 1 : 0));

  fs.rmSync(DIST, { recursive: true, force: true });
  for (const g of hepsi) {
    const hedef = path.join(DIST, ...g.ad.split('/'));
    if (g.ad.endsWith('/')) fs.mkdirSync(hedef, { recursive: true });
    else fs.writeFileSync(hedef, g.veri);
  }
  const zipYolu = path.join(DIST, 'and-giris.zip');
  fs.writeFileSync(zipYolu, zip(hepsi));
  return { zipYolu, sayi: girdiler.length };
}

if (require.main === module) {
  const { zipYolu, sayi } = paketle();
  console.log(`${path.relative(process.cwd(), zipYolu)} (${sayi} dosya, ${fs.statSync(zipYolu).size} bayt)`);
}

module.exports = { paketle, zip, crc32, HEDEF };
