'use strict';
/*!
 * and-giris.js — AND ile Giriş, Node.js sunucu kütüphanesi (protokol 1).
 * Bağımlılıksız, tek dosya, Node.js 18+. Express ara yazılımı ya da çıplak
 * http işleyicisi olarak kullanılır:
 *
 *   const { andGiris } = require('./and-giris');
 *   const giris = andGiris({ koken: 'https://ornek.com', ad: 'Örnek Mağaza' });
 *   app.use(giris);
 *   app.get('/hesabim', (req, res) => { const k = giris.kullanici(req); … });
 *
 * girisYapildi verilmezse kütüphane ziyaretçiyi kendisi oturumda tutar
 * (imzalı and_giris_oturum çerezi); sitenin kendi hesapları varsa girisYapildi'de
 * hesabı bulur ya da açar.
 *
 * Protokol: https://github.com/AND-community/AND/blob/main/giris/PROTOKOL.md
 * Lisans: MIT (giris/LICENSE).
 */

const crypto = require('node:crypto');

const SURUM = 1;
const KANAL_YEREL = 'yerel';
const KANAL_BAGLANTI = 'baglanti';
const ISTENEN_AD = 'ad';
const ISTENEN_AND = 'and_kimligi';
const BELGE_OMRU = 120;
const ISTEK_OMRU = 600;
const SAAT_PAYI = 60;
const AD_SINIRI = 64;
const GOVDE_SINIRI = 16 * 1024;
const KOD_DENEME_SINIRI = 5;
const IP_DAKIKA_SINIRI = 30;
const BELLEK_DEPO_SINIRI = 10000;
const CEREZ = 'and_giris';
const OTURUM_CEREZI = 'and_giris_oturum';
const OTURUM_OMRU = 30 * 86400;
const ANAHTAR_SINIRI = 32;
const CROCKFORD = '0123456789ABCDEFGHJKMNPQRSTVWXYZ';
const BASE58 = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz';
const PEER_ONEKI = Buffer.from([0x00, 0x24, 0x08, 0x01, 0x12, 0x20]);

/** Doğrulama hata kodları (bütün dillerde aynı). */
const HATA_KODLARI = ['bicim', 'imza', 'koken', 'alan', 'istek', 'saat', 'kanal', 'eksik', 'kanit'];

const ILETILER = {
  bicim: 'belge biçimi geçersiz',
  imza: 'belgenin imzası geçersiz',
  koken: 'belge bu site için değil',
  alan: 'belgenin alanı bu sitenin alanı değil',
  istek: 'belge bu giriş isteğine ait değil ya da istek geçersiz',
  saat: 'belgenin zamanı geçersiz: bilgisayarın saati yanlış olabilir',
  kanal: 'bu site yalnızca yerel bağlantıyla girişe izin veriyor',
  eksik: 'sitenin zorunlu tuttuğu bilgi paylaşılmadı',
  kanit: 'AND kimliği kanıtı geçersiz',
};

class GirisHatasi extends Error {
  constructor(kod, ek) {
    super(ILETILER[kod] + (ek ? ': ' + ek : ''));
    this.name = 'GirisHatasi';
    this.kod = kod;
  }
}

const b64u = (b) => Buffer.from(b).toString('base64url');
function b64uCoz(s) {
  if (typeof s !== 'string' || !/^[A-Za-z0-9_-]*$/.test(s)) return null;
  return Buffer.from(s, 'base64url');
}
const rastgele = (n) => b64u(crypto.randomBytes(n));

// ── Köken, alan, kod, Peer ID ──

const yerelAdMi = (h) => h === 'localhost' || h === '127.0.0.1' || h === '[::1]' || h === '::1';

/** Kökeni karşılaştırılabilir biçime getirir (bkz. Go KokenNormalize). */
function kokenNormalize(s, gelistirici) {
  let u;
  try { u = new URL(String(s).trim()); } catch { throw new Error(`köken bir adres olmalı (ör. https://ornek.com): ${JSON.stringify(s)}`); }
  if (u.username || u.password || (u.pathname !== '/' && u.pathname !== '') || u.search || u.hash || !u.hostname) {
    throw new Error(`köken yalnızca şema ve ana bilgisayardan oluşur (ör. https://ornek.com): ${JSON.stringify(s)}`);
  }
  const sema = u.protocol.slice(0, -1);
  const host = u.hostname.toLowerCase();
  if (sema === 'http' && yerelAdMi(host) && !gelistirici) throw new Error(`http://${host} yalnızca geliştirici kipinde kullanılabilir`);
  if (sema !== 'https' && !(sema === 'http' && gelistirici && yerelAdMi(host))) throw new Error(`köken https:// ile başlamalı: ${JSON.stringify(s)}`);
  return `${sema}://${host}${u.port ? ':' + u.port : ''}`;
}

function anaBilgisayar(koken) {
  return new URL(koken).hostname.toLowerCase();
}

/** Alan kökenin ana bilgisayarı ya da üst alanı mı (kamu soneki denetimi AND'dadır). */
function alanDenetle(koken, alan) {
  const host = anaBilgisayar(koken);
  if (!alan) throw new Error('alan boş olamaz');
  if (host !== alan && !host.endsWith('.' + alan)) throw new Error(`alan (${alan}) kökenin ana bilgisayarı (${host}) ya da onun üst alanı olmalı`);
  if (!alan.includes('.') && !yerelAdMi(alan)) throw new Error(`alan (${alan}) herkese açık bir sonek; kendi alan adını kullan`);
}

function kodUret() {
  const b = crypto.randomBytes(5);
  let v = 0n;
  for (const x of b) v = (v << 8n) | BigInt(x);
  let k = '';
  for (let i = 0; i < 8; i++) { k = CROCKFORD[Number(v & 31n)] + k; v >>= 5n; }
  return k.slice(0, 4) + '-' + k.slice(4);
}

/**
 * Kullanıcının yazdığı kodu normalleştirir (k7q4 m2xd → K7Q4M2XD); geçersizse null.
 * Kendi deposunu yazan site, kaydederken istek.kod'u bununla normalleştirir.
 */
function kodNormalize(s) {
  let out = '';
  for (let c of String(s || '').toUpperCase()) {
    if (c === '-' || c === ' ') continue;
    if (c === 'O') c = '0';
    if (c === 'I' || c === 'L') c = '1';
    if (!CROCKFORD.includes(c)) return null;
    out += c;
  }
  return out.length === 8 ? out : null;
}

function base58Coz(s) {
  if (typeof s !== 'string' || !s || s.length > 128) return null;
  let n = 0n;
  for (const c of s) {
    const i = BASE58.indexOf(c);
    if (i < 0) return null;
    n = n * 58n + BigInt(i);
  }
  const bayt = [];
  while (n > 0n) { bayt.unshift(Number(n & 255n)); n >>= 8n; }
  let sifir = 0;
  while (sifir < s.length && s[sifir] === '1') sifir++;
  return Buffer.concat([Buffer.alloc(sifir), Buffer.from(bayt)]);
}

/** AND kimliğinin Peer ID'sinden Ed25519 açık anahtarı (32 bayt) ya da null. */
function peerAnahtari(peerID) {
  const b = base58Coz(peerID);
  if (!b || b.length !== PEER_ONEKI.length + 32 || !b.subarray(0, PEER_ONEKI.length).equals(PEER_ONEKI)) return null;
  return b.subarray(PEER_ONEKI.length);
}

function ed25519Dogrula(acik, veri, imza) {
  try {
    const anahtar = crypto.createPublicKey({ key: { kty: 'OKP', crv: 'Ed25519', x: b64u(acik) }, format: 'jwk' });
    return crypto.verify(null, veri, anahtar, imza);
  } catch {
    return false;
  }
}

function kanitDogrula(peerID, alan, sub, kanit) {
  const acik = peerAnahtari(peerID);
  if (!acik) throw new GirisHatasi('kanit', 'Peer ID bir Ed25519 AND kimliği değil');
  const imza = b64uCoz(kanit);
  const veri = Buffer.concat([Buffer.from('AND-GIRIS-KIMLIK/1'), Buffer.from([0]), Buffer.from(alan), Buffer.from([0]), Buffer.from(sub)]);
  if (!imza || imza.length !== 64 || !ed25519Dogrula(acik, veri, imza)) throw new GirisHatasi('kanit', 'kanıt AND kimliğiyle doğrulanmadı');
}

// ── İstek ve belge ──

function adKirp(ad) {
  return Array.from(String(ad || '').trim()).slice(0, AD_SINIRI).join('');
}

/** Yeni bir giriş isteği (alan sırası Go'daki Istek'le aynı). */
function istekUret({ koken, alan, ad, istenenler, zorunlu }, simdiSn) {
  const ist = { surum: SURUM, id: rastgele(16), nonce: rastgele(32), koken, alan };
  const a = adKirp(ad);
  if (a) ist.ad = a;
  ist.istenenler = istenenler;
  ist.zorunlu = zorunlu;
  ist.kod = kodUret();
  ist.bitis = new Date((simdiSn + ISTEK_OMRU) * 1000).toISOString().replace('.000Z', 'Z');
  return ist;
}

/** Belgenin biçimini ve imzasını denetler, yükü döndürür. */
function belgeAyristir(belge) {
  const p = String(belge || '').split('.');
  if (p.length !== 3) throw new GirisHatasi('bicim', 'üç parça değil');
  let baslik, yuk;
  try {
    baslik = JSON.parse(b64uCoz(p[0]).toString('utf8'));
  } catch { throw new GirisHatasi('bicim', 'başlık'); }
  if (!baslik || baslik.alg !== 'EdDSA' || baslik.typ !== 'and-giris+jwt') throw new GirisHatasi('bicim', 'başlık alg=EdDSA, typ=and-giris+jwt olmalı');
  try {
    yuk = JSON.parse(b64uCoz(p[1]).toString('utf8'));
  } catch { throw new GirisHatasi('bicim', 'yük'); }
  if (!yuk || typeof yuk !== 'object') throw new GirisHatasi('bicim', 'yük');
  const acik = b64uCoz(yuk.sub);
  if (!acik || acik.length !== 32) throw new GirisHatasi('bicim', 'sub bir Ed25519 açık anahtarı değil');
  const imza = b64uCoz(p[2]);
  if (!imza || imza.length !== 64) throw new GirisHatasi('bicim', 'imza');
  if (!ed25519Dogrula(acik, Buffer.from(p[0] + '.' + p[1]), imza)) throw new GirisHatasi('imza');
  return yuk;
}

/**
 * Giriş belgesini doğrular. beklenen: { koken, alan, yalnizYerel, zorunlu };
 * istek: sitenin sakladığı istek; simdi: Unix saniyesi. Sonuç:
 * { kimlik, ad?, andKimligi?, kanal }; hata: GirisHatasi (.kod).
 * İsteği "kullanıldı" işaretlemek çağıranın işidir.
 */
function belgeDogrula(belge, beklenen, istek, simdi = Math.floor(Date.now() / 1000)) {
  const y = belgeAyristir(belge);
  const tamsayi = (x) => Number.isInteger(x);
  if (y.iss !== 'and' || y.surum !== SURUM || (y.kanal !== KANAL_YEREL && y.kanal !== KANAL_BAGLANTI) ||
      !tamsayi(y.iat) || !tamsayi(y.exp) || y.exp < y.iat || y.exp - y.iat > BELGE_OMRU) {
    throw new GirisHatasi('bicim', 'yük alanları');
  }
  let koken = beklenen.koken;
  try { koken = kokenNormalize(koken, true); } catch { /* olduğu gibi karşılaştır */ }
  if (y.aud !== koken) throw new GirisHatasi('koken', `belge ${y.aud} için, bu site ${koken}`);
  const alan = String(beklenen.alan || istek.alan || '').toLowerCase();
  if (y.alan !== alan) throw new GirisHatasi('alan', `belge ${y.alan}, beklenen ${alan}`);
  if (!istek.id || !istek.nonce || y.istek !== istek.id || y.nonce !== istek.nonce) throw new GirisHatasi('istek');
  if (y.iat > simdi + SAAT_PAYI || y.exp < simdi - SAAT_PAYI) {
    throw new GirisHatasi('saat', `belge ${new Date(y.iat * 1000).toISOString()}, sunucu ${new Date(simdi * 1000).toISOString()}`);
  }
  if (istek.bitis && simdi > Date.parse(istek.bitis) / 1000 + SAAT_PAYI) throw new GirisHatasi('istek', 'isteğin süresi doldu');
  if (beklenen.yalnizYerel && y.kanal !== KANAL_YEREL) throw new GirisHatasi('kanal');
  if (y.and_id || y.and_kanit) kanitDogrula(y.and_id, y.alan, y.sub, y.and_kanit);
  for (const z of beklenen.zorunlu || []) {
    if ((z === ISTENEN_AD && !y.name) || (z === ISTENEN_AND && !y.and_id)) throw new GirisHatasi('eksik', z);
  }
  const k = { kimlik: y.sub };
  if (y.name) k.ad = y.name;
  if (y.and_id) k.andKimligi = y.and_id;
  k.kanal = y.kanal;
  return k;
}

const kullaniciJSON = (k) => {
  const o = { kimlik: k.kimlik };
  if (k.ad) o.ad = k.ad;
  if (k.andKimligi) o.and_kimligi = k.andKimligi;
  o.kanal = k.kanal;
  return o;
};

// ── Depo ──

/**
 * Tek süreçli siteler için bellek içi depo. Çok sunuculu siteler aynı
 * arayüzü (kaydet, id, kod, guncelle; Promise de dönebilir) kendi
 * veritabanlarıyla verir. kod, istek.kod'un kodNormalize edilmiş hâlidir.
 */
function bellekDepo() {
  const idIle = new Map();
  const kodIle = new Map();
  const eklendi = new Map(); // eklenme sırasıyla (en eski başta)
  return {
    kaydet(k) {
      const simdi = Date.now();
      // Kayıtlar eklenme sırasıyla eskir: baştan, eskimemiş ilk kayda dek ayıkla;
      // en çok BELLEK_DEPO_SINIRI kayıt tutulur (dolunca en eski düşer).
      for (const [id, t] of eklendi) {
        if (simdi - t <= 2 * ISTEK_OMRU * 1000 && idIle.size < BELLEK_DEPO_SINIRI) break;
        const n = kodNormalize(idIle.get(id).istek.kod);
        if (n && kodIle.get(n) === id) kodIle.delete(n);
        idIle.delete(id);
        eklendi.delete(id);
      }
      if (!eklendi.has(k.istek.id)) eklendi.set(k.istek.id, simdi);
      idIle.set(k.istek.id, structuredClone(k));
      const n = kodNormalize(k.istek.kod);
      if (n) kodIle.set(n, k.istek.id);
    },
    id: (id) => (idIle.has(id) ? structuredClone(idIle.get(id)) : null),
    kod: (kod) => (kodIle.has(kod) && idIle.has(kodIle.get(kod)) ? structuredClone(idIle.get(kodIle.get(kod))) : null),
    guncelle(k) { idIle.set(k.istek.id, structuredClone(k)); },
  };
}

// ── HTTP ──

const ozet = (s) => crypto.createHash('sha256').update(s).digest('hex');

function cerezDegeri(req, ad) {
  for (const p of String((req && req.headers && req.headers.cookie) || '').split(';')) {
    const i = p.indexOf('=');
    if (i > 0 && p.slice(0, i).trim() === ad) return p.slice(i + 1).trim();
  }
  return '';
}

function cerezOku(req) {
  const v = cerezDegeri(req, CEREZ);
  return v.length >= 32 && v.length <= 64 ? v : '';
}

/** Yanıta bir Set-Cookie daha ekler (girisYapildi'nin koyduklarını silmeden). */
function cerezEkle(res, c) {
  const eski = typeof res.getHeader === 'function' ? res.getHeader('Set-Cookie') : undefined;
  res.setHeader('Set-Cookie', eski ? [].concat(eski, c) : c);
}

/** Hazır oturumun anahtarı: ayardan, AND_GIRIS_ANAHTAR'dan ya da bu sürece özel rastgele. */
function oturumAnahtariSec(verilen) {
  let kaynak = verilen;
  let ad = 'oturumAnahtari';
  if (kaynak === undefined || kaynak === null || kaynak === '') {
    kaynak = process.env.AND_GIRIS_ANAHTAR;
    ad = 'AND_GIRIS_ANAHTAR';
  }
  if (!kaynak) return { anahtar: crypto.randomBytes(32), durum: 'gecici' };
  const b = Buffer.isBuffer(kaynak) ? kaynak : Buffer.from(String(kaynak), 'utf8');
  if (b.length < ANAHTAR_SINIRI) {
    throw new Error(`${ad} en az ${ANAHTAR_SINIRI} karakter olmalı (rastgele bir dize; üretmek için: node -e "console.log(require('crypto').randomBytes(32).toString('base64url'))")`);
  }
  return { anahtar: b, durum: 'kalici' };
}

function jsonYaz(res, kod, v, ekBaslik = {}) {
  if (res.headersSent || res.writableEnded) return;
  res.statusCode = kod;
  res.setHeader('Content-Type', 'application/json; charset=utf-8');
  res.setHeader('Cache-Control', 'no-store');
  res.setHeader('X-Content-Type-Options', 'nosniff');
  for (const [k, d] of Object.entries(ekBaslik)) res.setHeader(k, d);
  res.end(JSON.stringify(v));
}

const hataYaz = (res, kod, hata, ileti) => jsonYaz(res, kod, { hata, ileti });

/**
 * IP sayacının anahtarı: IPv4 adresinin kendisi, IPv6'da /64 ağı (bir
 * bağlantı bütün bir /64'ü kullanabilir; adres değiştirerek sınır aşılmaz).
 */
function ipAnahtari(ip) {
  let a = String(ip || '').replace(/%.*$/, '');
  const v4 = /^(?:::ffff:)?(\d{1,3}(?:\.\d{1,3}){3})$/i.exec(a);
  if (v4) return v4[1];
  if (!a.includes(':')) return a;
  const [bas, son] = a.split('::');
  const b = bas ? bas.split(':') : [];
  const c = son !== undefined ? (son ? son.split(':') : []) : [];
  const gruplar = son !== undefined ? [...b, ...Array(Math.max(0, 8 - b.length - c.length)).fill('0'), ...c] : b;
  return gruplar.slice(0, 4).map((g) => parseInt(g, 16).toString(16)).join(':') + '::/64';
}

function govdeOku(req) {
  if (req.body && typeof req.body === 'object' && !Buffer.isBuffer(req.body)) return Promise.resolve(req.body);
  return new Promise((coz, reddet) => {
    let boyut = 0;
    const parcalar = [];
    req.on('data', (p) => {
      boyut += p.length;
      if (boyut > GOVDE_SINIRI) { reddet(new Error('gövde çok büyük')); req.destroy(); return; }
      parcalar.push(p);
    });
    req.on('end', () => {
      try { coz(JSON.parse(Buffer.concat(parcalar).toString('utf8') || '{}')); } catch (e) { reddet(e); }
    });
    req.on('error', reddet);
  });
}

/**
 * AND ile Giriş'in site tarafı: Express ara yazılımı ya da http işleyicisi.
 * Ayar: koken (zorunlu), girisYapildi(kullanici, req, res) (sitenin kendi
 * hesapları için; hesabı bulur ya da açar, yanıtı bitirmemeli; hata fırlatırsa
 * giriş reddedilir), oturum (hazır oturum; varsayılanı girisYapildi yoksa
 * açık), oturumAnahtari (en az 32 karakter; yoksa AND_GIRIS_ANAHTAR, o da
 * yoksa bu sürece özel), alan, ad, istenenler (['ad']), zorunlu, yalnizYerel,
 * onek ('/and-giris'), depo (bellekDepo()), gelistirici, saat.
 * Dönen işlevin kullanici(req)'i hazır oturumdaki kullanıcıyı ya da null verir.
 */
function andGiris(ayar = {}) {
  const koken = kokenNormalize(ayar.koken, !!ayar.gelistirici);
  const girisVar = typeof ayar.girisYapildi === 'function';
  if (ayar.girisYapildi !== undefined && ayar.girisYapildi !== null && !girisVar) throw new Error('girisYapildi bir işlev olmalı');
  const oturumAcik = ayar.oturum === undefined || ayar.oturum === null ? !girisVar : !!ayar.oturum;
  if (!oturumAcik && !girisVar) throw new Error('girisYapildi işlevi gerekli (oturum: false iken doğrulanan kullanıcıyla oturumu site açar)');
  const { anahtar, durum: oturumDurumu } = oturumAcik ? oturumAnahtariSec(ayar.oturumAnahtari) : { anahtar: null, durum: 'yok' };
  const onek = ayar.onek === undefined ? '/and-giris' : ayar.onek;
  if (typeof onek !== 'string' || !onek.startsWith('/') || onek.endsWith('/')) throw new Error(`onek "/" ile başlamalı ve onunla bitmemeli: ${JSON.stringify(onek)}`);
  const alan = String(ayar.alan || anaBilgisayar(koken)).toLowerCase();
  alanDenetle(koken, alan);
  const istenenler = [];
  for (const i of ayar.istenenler && ayar.istenenler.length ? ayar.istenenler : [ISTENEN_AD]) {
    if (i !== ISTENEN_AD && i !== ISTENEN_AND) throw new Error(`bilinmeyen istenen: ${JSON.stringify(i)} (ad ya da and_kimligi olabilir)`);
    if (!istenenler.includes(i)) istenenler.push(i);
  }
  const zorunlu = [];
  for (const z of ayar.zorunlu || []) {
    if (!istenenler.includes(z)) throw new Error(`zorunlu ${JSON.stringify(z)} istenenlerde yok`);
    if (!zorunlu.includes(z)) zorunlu.push(z);
  }
  const depo = ayar.depo || bellekDepo();
  const saat = ayar.saat || (() => new Date());
  const simdi = () => Math.floor(saat().getTime() / 1000);
  const ad = adKirp(ayar.ad);
  const beklenen = { koken, alan, yalnizYerel: !!ayar.yalnizYerel, zorunlu };
  const kesif = koken + '/.well-known/and-giris.json';
  const kesifYolu = koken.replace(/^https?:\/\//, '');
  const guvenli = koken.startsWith('https://');
  const ipler = new Map();
  let ipSil = 0;
  const kilitler = new Map();

  // kilitle, aynı isteğin kaydını okuyup güncelleyen işlemleri sıraya sokar:
  // eşzamanlı iki yanıt/doğrulama/yoklama tek giriş yaptırır.
  async function kilitle(id, f) {
    const onceki = kilitler.get(id) || Promise.resolve();
    let birak;
    const bu = new Promise((r) => { birak = r; });
    const kuyruk = onceki.then(() => bu);
    kilitler.set(id, kuyruk);
    await onceki;
    try {
      return await f();
    } finally {
      birak();
      if (kilitler.get(id) === kuyruk) kilitler.delete(id);
    }
  }
  // yabanciKoken: istek tarayıcıda başka bir siteden yapıldı. Origin yoksa
  // (tarayıcı dışı) ya da "null"sa (Referrer-Policy: no-referrer olan sayfalar
  // aynı kökende de "null" yollar) yabancı sayılmaz.
  const yabanciKoken = (req) => {
    const o = req.headers && req.headers.origin;
    return !!o && o !== 'null' && o !== koken;
  };

  const acikMi = (k) => k.durum === 'bekliyor' && simdi() <= Date.parse(k.istek.bitis) / 1000;
  const cerezTutar = (req, k) => {
    const c = cerezOku(req);
    if (!c) return false;
    const a = Buffer.from(ozet(c)), b = Buffer.from(String(k.tarayiciOzeti || ''));
    return a.length === b.length && crypto.timingSafeEqual(a, b);
  };
  // IP, Express'in req.ip'si (trust proxy ayarına uyar) ya da bağlantının adresidir.
  const ipSiniri = (req) => {
    const ip = ipAnahtari(req.ip || (req.socket && req.socket.remoteAddress) || '');
    const s = simdi();
    if (s - ipSil >= 60) {
      for (const [a, ts] of ipler) if (!ts.length || s - ts[ts.length - 1] >= 60) ipler.delete(a);
      ipSil = s;
    }
    const son = (ipler.get(ip) || []).filter((t) => s - t < 60);
    if (son.length >= IP_DAKIKA_SINIRI) { ipler.set(ip, son); return false; }
    son.push(s);
    ipler.set(ip, son);
    return true;
  };

  // belgeIle, gövdedeki {"belge": …}'yi ve ait olduğu kaydı bulur ve f(belge, kayıt)'ı
  // isteğin kilidiyle çalıştırır; hata varsa yazar.
  async function belgeIle(req, res, f) {
    let g;
    try { g = await govdeOku(req); } catch { return hataYaz(res, 400, 'bicim', 'gövde {"belge": "…"} olmalı'); }
    if (!g || typeof g.belge !== 'string' || !g.belge) return hataYaz(res, 400, 'bicim', 'gövde {"belge": "…"} olmalı');
    let y;
    try { y = belgeAyristir(g.belge); } catch (e) { return hataYaz(res, 400, e.kod || 'bicim', e.message); }
    return kilitle(y.istek, async () => {
      const k = await depo.id(y.istek);
      if (!k) return hataYaz(res, 400, 'istek', ILETILER.istek);
      return f(g.belge, k);
    });
  }

  // ── Hazır oturum: imzalı and_giris_oturum çerezi ──
  const oturumImzasi = (yuk) => b64u(crypto.createHmac('sha256', anahtar).update(`AND-GIRIS/oturum/1\0${koken}\0${yuk}`).digest());
  const oturumNitelikleri = `Path=/; Max-Age=${OTURUM_OMRU}; HttpOnly; SameSite=Lax${guvenli ? '; Secure' : ''}`;
  function oturumAc(res, kul) {
    const yuk = b64u(JSON.stringify({ ...kullaniciJSON(kul), bitis: simdi() + OTURUM_OMRU }));
    cerezEkle(res, `${OTURUM_CEREZI}=${yuk}.${oturumImzasi(yuk)}; ${oturumNitelikleri}`);
  }
  function kullanici(req) {
    if (!anahtar) return null;
    const c = cerezDegeri(req, OTURUM_CEREZI);
    const i = c.indexOf('.');
    if (i <= 0) return null;
    const gelen = Buffer.from(c.slice(i + 1));
    const beklenenImza = Buffer.from(oturumImzasi(c.slice(0, i)));
    if (gelen.length !== beklenenImza.length || !crypto.timingSafeEqual(gelen, beklenenImza)) return null;
    let o;
    try { o = JSON.parse(b64uCoz(c.slice(0, i)).toString('utf8')); } catch { return null; }
    if (!o || typeof o.kimlik !== 'string' || !Number.isInteger(o.bitis) || o.bitis < simdi()) return null;
    const k = { kimlik: o.kimlik };
    if (o.ad) k.ad = o.ad;
    if (o.and_kimligi) k.andKimligi = o.and_kimligi;
    k.kanal = o.kanal;
    return k;
  }

  async function girisYap(req, res, k, kul) {
    k.durum = 'kullanildi';
    k.kullanici = kullaniciJSON(kul);
    await depo.guncelle(k);
    try {
      if (girisVar) await ayar.girisYapildi(kul, req, res);
    } catch (e) {
      hataYaz(res, 403, 'site', e.message);
      return false;
    }
    if (anahtar) oturumAc(res, kul);
    return true;
  }

  const uclar = {
    async baslat(req, res) {
      if (yabanciKoken(req)) return hataYaz(res, 403, 'koken', 'giriş yalnızca bu sitenin sayfasından başlatılabilir');
      const ist = istekUret({ koken, alan, ad, istenenler, zorunlu }, simdi());
      const cerez = cerezOku(req) || rastgele(32);
      await depo.kaydet({ istek: ist, tarayiciOzeti: ozet(cerez), durum: 'bekliyor', kullanici: null, denemeler: 0 });
      const c = `${CEREZ}=${cerez}; Path=${onek}; Max-Age=${ISTEK_OMRU}; HttpOnly; SameSite=Lax${guvenli ? '; Secure' : ''}`;
      jsonYaz(res, 200, { istek: ist, kesif, kesif_yolu: kesifYolu }, { 'Set-Cookie': c });
    },
    async istek(req, res, url) {
      if (!ipSiniri(req)) return hataYaz(res, 429, 'sinir', 'çok fazla kod denemesi; bir dakika sonra yeniden dene');
      const kod = kodNormalize(url.searchParams.get('kod'));
      if (!kod) return hataYaz(res, 404, 'bulunamadi', 'kod geçersiz');
      const k = await depo.kod(kod);
      if (!k || !acikMi(k)) return hataYaz(res, 404, 'bulunamadi', 'bu kodla açık bir giriş isteği yok');
      k.denemeler = (k.denemeler || 0) + 1;
      await depo.guncelle(k);
      if (k.denemeler > KOD_DENEME_SINIRI) return hataYaz(res, 429, 'sinir', 'bu kod çok kez denendi; sayfada girişi yeniden başlat');
      jsonYaz(res, 200, { istek: k.istek });
    },
    yanit: (req, res) => belgeIle(req, res, async (belge, k) => {
      if (!acikMi(k)) return hataYaz(res, 400, 'istek', 'bu istek artık açık değil');
      let kul;
      try { kul = belgeDogrula(belge, beklenen, k.istek, simdi()); } catch (e) { return hataYaz(res, 400, e.kod || 'bicim', e.message); }
      k.durum = 'tamam';
      k.kullanici = kullaniciJSON(kul);
      await depo.guncelle(k);
      jsonYaz(res, 200, { durum: 'tamam' });
    }),
    durum: (req, res, url) => kilitle(url.searchParams.get('id') || '', async () => {
      const k = await depo.id(url.searchParams.get('id') || '');
      if (!k) return hataYaz(res, 404, 'bulunamadi', 'istek bulunamadı');
      if (!cerezTutar(req, k)) return hataYaz(res, 403, 'cerez', 'bu giriş bu tarayıcıda başlatılmadı');
      if (k.durum === 'tamam' && k.kullanici) {
        const kul = { kimlik: k.kullanici.kimlik, ...(k.kullanici.ad ? { ad: k.kullanici.ad } : {}),
          ...(k.kullanici.and_kimligi ? { andKimligi: k.kullanici.and_kimligi } : {}), kanal: k.kullanici.kanal };
        if (await girisYap(req, res, k, kul)) jsonYaz(res, 200, { durum: 'tamam', kullanici: kullaniciJSON(kul) });
        return;
      }
      jsonYaz(res, 200, { durum: acikMi(k) ? 'bekliyor' : 'suresi_doldu' });
    }),
    async dogrula(req, res) {
      if (yabanciKoken(req)) return hataYaz(res, 403, 'koken', 'giriş yalnızca bu sitenin sayfasından tamamlanabilir');
      return belgeIle(req, res, async (belge, k) => {
        if (!cerezTutar(req, k)) return hataYaz(res, 403, 'cerez', 'bu giriş bu tarayıcıda başlatılmadı');
        if (k.durum !== 'bekliyor') return hataYaz(res, 400, 'istek', 'bu istek zaten kullanıldı');
        let kul;
        try { kul = belgeDogrula(belge, beklenen, k.istek, simdi()); } catch (e) { return hataYaz(res, 400, e.kod || 'bicim', e.message); }
        if (await girisYap(req, res, k, kul)) jsonYaz(res, 200, { kullanici: kullaniciJSON(kul) });
      });
    },
    saglik(req, res) {
      jsonYaz(res, 200, { surum: SURUM, koken, alan, saat: simdi(), kesif: true, oturum: oturumDurumu }, { 'Access-Control-Allow-Origin': '*' });
    },
  };
  if (anahtar) {
    uclar.ben = (req, res) => {
      const k = kullanici(req);
      jsonYaz(res, 200, { kullanici: k ? kullaniciJSON(k) : null });
    };
    uclar.cikis = (req, res, url) => {
      if (yabanciKoken(req)) return hataYaz(res, 403, 'koken', 'çıkış yalnızca bu sitenin sayfasından istenebilir');
      const sonra = url.searchParams.get('sonra') || '/';
      res.statusCode = 303;
      res.setHeader('Location', /^\/(?![/\\])[!-~]*$/.test(sonra) ? sonra : '/');
      res.setHeader('Cache-Control', 'no-store');
      cerezEkle(res, `${OTURUM_CEREZI}=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax${guvenli ? '; Secure' : ''}`);
      res.end();
    };
  }
  const yontemler = { baslat: 'POST', istek: 'GET', yanit: 'POST', durum: 'GET', dogrula: 'POST', saglik: 'GET', ben: 'GET', cikis: 'POST' };

  async function andGirisIsleyici(req, res, next) {
    const url = new URL(req.originalUrl || req.url || '/', 'http://yerel');
    const bulunamadi = () => {
      if (typeof next === 'function') return next();
      res.statusCode = 404;
      res.end('404');
    };
    try {
      if (url.pathname === '/.well-known/and-giris.json') {
        if (req.method !== 'GET' && req.method !== 'HEAD') return hataYaz(res, 405, 'bicim', 'yalnızca GET');
        return jsonYaz(res, 200, { surum: SURUM, ad, istek_adresi: koken + onek + '/istek', yanit_adresi: koken + onek + '/yanit' },
          { 'Access-Control-Allow-Origin': '*' });
      }
      if (!url.pathname.startsWith(onek + '/')) return bulunamadi();
      const uc = url.pathname.slice(onek.length + 1);
      if (!Object.prototype.hasOwnProperty.call(uclar, uc)) return bulunamadi();
      const beklenenYontem = yontemler[uc];
      if (req.method !== beklenenYontem && !(beklenenYontem === 'GET' && req.method === 'HEAD')) {
        return hataYaz(res, 405, 'bicim', 'yalnızca ' + beklenenYontem);
      }
      await uclar[uc](req, res, url);
    } catch (e) {
      // Ayrıntı (depo adresi, dosya yolu…) yanıtta değil, sunucu günlüğünde.
      console.error('and-giris:', e);
      hataYaz(res, 500, 'sunucu', 'sunucu hatası');
    }
  }
  andGirisIsleyici.kullanici = kullanici;
  Object.defineProperty(andGirisIsleyici, '_ic', { value: { ipSayisi: () => ipler.size } });
  return andGirisIsleyici;
}

module.exports = {
  andGiris,
  belgeDogrula,
  bellekDepo,
  kodNormalize,
  GirisHatasi,
  HATA_KODLARI,
  // Testler ve ileri kullanım için iç işlevler.
  _ic: { kokenNormalize, kodNormalize, kodUret, peerAnahtari, belgeAyristir, istekUret, ipAnahtari },
};
