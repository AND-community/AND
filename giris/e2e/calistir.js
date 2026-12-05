#!/usr/bin/env node
'use strict';
// calistir.js — AND ile Giriş'in uçtan uca testi. Örnek siteyi (giris/ornek),
// AND masaüstü önizlemesini (go test -tags onizleme; gerçek webgiris servisi
// ve masaüstü API'si) ve başsız Edge/Chrome'u (DevTools protokolü) çalıştırır;
// AND'daki onayı masaüstü API'siyle verir.
//
//   (a) yol 2: düğme → AND'ın yerel köprüsü → onay → /hesabim
//   (b) yol 1: köprüye ulaşılamaz → sayfadaki kod AND'a yazılır (Kodla giriş) → /hesabim
//   (c) ret: AND'da reddedilir → panelde "reddedildi"
//   (d) AND'ın saati 5 dk geri → site belgeyi reddeder → panelde "saat" iletisi
//
// Çalıştır (depo kökünden): node giris/e2e/calistir.js
// TARAYICI=<yol> tarayıcıyı, E2E_CIKTI=<klasör> ekran görüntülerinin yerini seçer.
// Köprü portları (47391-47393) doluysa (bu bilgisayarda AND açıksa) test,
// gerçek AND'a dokunmamak için başlamadan durur.

const { spawn, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');
const { siteyiBaslat } = require('../ornek/sunucu.js');

const KOK = path.resolve(__dirname, '..', '..');
const PORTLAR = [47391, 47392, 47393];
const CIKTI = process.env.E2E_CIKTI || path.join(os.tmpdir(), 'and-giris-e2e');
const uyu = (ms) => new Promise((c) => setTimeout(c, ms));

// ── Yardımcılar ──

function portBos(port) {
  return new Promise((coz) => {
    const s = net.createServer();
    s.once('error', () => coz(false));
    s.listen(port, '127.0.0.1', () => s.close(() => coz(true)));
  });
}

async function portlarBos() {
  for (const p of PORTLAR) if (!(await portBos(p))) return false;
  return true;
}

async function bekle(f, sure, ad) {
  const son = Date.now() + sure;
  for (;;) {
    const v = await f();
    if (v) return v;
    if (Date.now() > son) throw new Error(`zaman aşımı: ${ad}`);
    await uyu(200);
  }
}

function agacOldur(cocuk) {
  if (!cocuk || cocuk.exitCode !== null) return;
  if (process.platform === 'win32') spawnSync('taskkill', ['/PID', String(cocuk.pid), '/T', '/F'], { stdio: 'ignore' });
  else {
    try {
      process.kill(-cocuk.pid, 'SIGKILL');
    } catch {
      cocuk.kill('SIGKILL');
    }
  }
}

// ── AND önizlemesi ──

async function onizlemeBaslat(ortam) {
  const cocuk = spawn('go', ['test', '-tags', 'onizleme', '-run', '^TestOnizleme$', '-count=1', '-timeout', '0', '-v', './internal/masaustu'], {
    cwd: KOK, env: { ...process.env, ONIZLEME_SURE: '30m', ...ortam }, stdio: ['ignore', 'pipe', 'pipe'],
    detached: process.platform !== 'win32',
  });
  let gunluk = '';
  const adres = await new Promise((coz, red) => {
    const zaman = setTimeout(() => red(new Error('önizleme başlamadı:\n' + gunluk.slice(-2000))), 300000);
    const oku = (b) => {
      gunluk += b;
      const m = /ADRES (http:\/\/\S+)/.exec(gunluk);
      if (m) {
        clearTimeout(zaman);
        coz(m[1]);
      }
    };
    cocuk.stdout.on('data', oku);
    cocuk.stderr.on('data', oku);
    cocuk.on('exit', () => red(new Error('önizleme kapandı:\n' + gunluk.slice(-2000))));
  });
  const taban = new URL(adres).origin;
  const r = await fetch(adres, { redirect: 'manual' });
  const cerez = (/and_oturum=[^;]+/.exec(r.headers.get('set-cookie') || '') || [])[0];
  if (!cerez) throw new Error('önizleme oturumu açılmadı');
  const api = async (yontem, yol, govde) => {
    const y = await fetch(taban + yol, {
      method: yontem, headers: { Cookie: cerez, 'X-AND': '1', 'Content-Type': 'application/json' },
      body: govde === undefined ? undefined : JSON.stringify(govde),
    });
    const j = await y.json().catch(() => ({}));
    if (!y.ok) throw new Error(`${yontem} ${yol}: ${y.status} ${JSON.stringify(j)}`);
    return j;
  };
  await api('POST', '/api/webgiris/ayar', { acik: true, gelistirici: true });
  return {
    api,
    // AND'da bekleyen ilk onay (site bu kökendense).
    onayBekle: (koken) => bekle(async () => (await api('GET', '/api/webgiris')).bekleyenler.find((o) => o.istek.koken === koken), 20000, 'AND onayı'),
    kapat: async () => {
      agacOldur(cocuk);
      await bekle(portlarBos, 15000, 'köprü portlarının boşalması');
    },
  };
}

// ── Tarayıcı (DevTools protokolü) ──

function tarayiciBul() {
  if (process.env.TARAYICI) return process.env.TARAYICI;
  const adaylar = process.platform === 'win32'
    ? [`${process.env['ProgramFiles(x86)']}\\Microsoft\\Edge\\Application\\msedge.exe`, `${process.env.ProgramFiles}\\Microsoft\\Edge\\Application\\msedge.exe`,
      `${process.env.ProgramFiles}\\Google\\Chrome\\Application\\chrome.exe`, `${process.env.LOCALAPPDATA}\\Google\\Chrome\\Application\\chrome.exe`]
    : process.platform === 'darwin'
      ? ['/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge']
      : ['/usr/bin/google-chrome', '/usr/bin/google-chrome-stable', '/usr/bin/chromium', '/usr/bin/chromium-browser', '/usr/bin/microsoft-edge'];
  const bulunan = adaylar.find((a) => a && fs.existsSync(a));
  if (!bulunan) throw new Error('Edge ya da Chrome bulunamadı; TARAYICI=<yol> ile ver');
  return bulunan;
}

async function tarayiciAc() {
  // Yeni, boş profil: and:// gibi harici bir uygulama onaysız açılamaz.
  const profil = fs.mkdtempSync(path.join(os.tmpdir(), 'and-giris-e2e-profil-'));
  const cocuk = spawn(tarayiciBul(), ['--headless=new', '--disable-gpu', '--no-first-run', '--no-default-browser-check',
    `--user-data-dir=${profil}`, '--remote-debugging-port=0', '--window-size=900,820', 'about:blank'], { stdio: 'ignore', detached: process.platform !== 'win32' });
  const port = await bekle(() => {
    try {
      return Number(fs.readFileSync(path.join(profil, 'DevToolsActivePort'), 'utf8').split('\n')[0]) || null;
    } catch {
      return null;
    }
  }, 30000, 'tarayıcı');
  const hedef = await bekle(async () => (await (await fetch(`http://127.0.0.1:${port}/json/list`)).json()).find((h) => h.type === 'page'), 10000, 'sayfa');
  const ws = new WebSocket(hedef.webSocketDebuggerUrl);
  await new Promise((coz, red) => { ws.onopen = coz; ws.onerror = red; });
  let sira = 0;
  const bekleyen = new Map();
  const hatalar = [];
  ws.onmessage = (e) => {
    const m = JSON.parse(e.data);
    if (m.id && bekleyen.has(m.id)) {
      const { coz, red } = bekleyen.get(m.id);
      bekleyen.delete(m.id);
      if (m.error) red(new Error(m.error.message));
      else coz(m.result);
    } else if (m.method === 'Runtime.exceptionThrown') {
      hatalar.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text);
    } else if (m.method === 'Runtime.consoleAPICalled' && m.params.type === 'error') {
      hatalar.push(m.params.args.map((a) => a.value ?? a.description).join(' '));
    }
  };
  const gonder = (method, params = {}) => new Promise((coz, red) => {
    const id = ++sira;
    bekleyen.set(id, { coz, red });
    ws.send(JSON.stringify({ id, method, params }));
  });
  await gonder('Page.enable');
  await gonder('Runtime.enable');
  const degerlendir = async (ifade) => {
    const r = await gonder('Runtime.evaluate', { expression: ifade, awaitPromise: true, returnByValue: true });
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description || r.exceptionDetails.text);
    return r.result.value;
  };
  return {
    hatalar,
    degerlendir,
    git: async (url) => {
      await gonder('Page.navigate', { url });
      await bekle(() => degerlendir(`location.href.startsWith(${JSON.stringify(url)}) && document.readyState === 'complete'`), 15000, url);
    },
    ekran: async (ad) => {
      fs.mkdirSync(CIKTI, { recursive: true });
      const r = await gonder('Page.captureScreenshot', { format: 'png' });
      fs.writeFileSync(path.join(CIKTI, ad + '.png'), Buffer.from(r.data, 'base64'));
    },
    kapat: () => {
      try {
        ws.close();
      } catch {}
      agacOldur(cocuk);
      for (let i = 0; i < 10; i++) {
        try {
          fs.rmSync(profil, { recursive: true, force: true });
          break;
        } catch {
          spawnSync(process.execPath, ['-e', 'setTimeout(()=>{},300)']);
        }
      }
    },
  };
}

// Son hatadan sonra panelde yalnızca hata kalır: "AND'daki pencereye bak",
// eşleşme kodu ve başka cihaz satırı artık geçersizdir.
function hataSonrasi(panel) {
  if (panel.durum || panel.kod || panel.baska || panel.kopya) throw new Error('hatadan sonra eski durum görünüyor: ' + JSON.stringify(panel));
}

// Düğmenin hesaplanmış biçimi: sıkı CSP'de stil uygulanmadıysa yükseklik 44px olmaz.
const DUGME_STILI = `(() => {
  const h = document.querySelector('[data-and-giris]');
  const b = h && h.shadowRoot && h.shadowRoot.querySelector('button');
  if (!b) return null;
  const s = getComputedStyle(b);
  return { yukseklik: s.height, zemin: s.backgroundImage };
})()`;

// Sayfadaki düğmeye basar (gölge DOM).
const DUGMEYE_BAS = `document.querySelector('[data-and-giris]').shadowRoot.querySelector('button').click(), true`;
// Açık giriş panelinin görünen metinleri: durum, hata, kod, "başka cihaz" satırı
// ve Kopyala düğmesi (gizlenenler boş döner).
const PANEL = `(() => {
  const h = [...document.body.children].reverse().find((e) => e.shadowRoot && e.shadowRoot.querySelector('.p'));
  if (!h) return null;
  const r = h.shadowRoot;
  const g = (s) => { const e = r.querySelector(s); return e && !e.classList.contains('x') ? e.textContent : ''; };
  const kopya = r.querySelector('.a button'); // ilk düğme Kopyala, ikincisi Vazgeç
  return { durum: g('.s'), hata: g('.h'), kod: g('.k'), baska: (r.querySelector('.b:not(.x) code') || {}).textContent || '', kopya: !!kopya && !kopya.classList.contains('x') };
})()`;

// ── Senaryolar ──

async function yol2(t, and, taban) {
  await t.git(taban + '/');
  // Örnek site style-src'de 'unsafe-inline' vermez: düğme yine de biçimlenmiş olmalı.
  const dugme = await bekle(() => t.degerlendir(DUGME_STILI), 5000, 'düğme');
  if (dugme.yukseklik !== '44px' || !dugme.zemin.includes('linear-gradient')) throw new Error('düğme biçimlenmemiş (CSP): ' + JSON.stringify(dugme));
  await t.degerlendir(DUGMEYE_BAS);
  const onay = await and.onayBekle(taban);
  if (onay.kanal !== 'yerel' || !onay.ilk || onay.istek.alan !== 'localhost') throw new Error('onay: ' + JSON.stringify(onay));
  const panel = await bekle(() => t.degerlendir(PANEL), 5000, 'panel');
  if (!/^[0-9A-Z]{4}-[0-9A-Z]{4}$/.test(panel.kod) || panel.kod !== onay.istek.kod) throw new Error('sayfadaki kod AND\'dakiyle aynı değil: ' + JSON.stringify(panel));
  await t.ekran('a-panel');
  await and.api('POST', '/api/webgiris/karar', { id: onay.id, onay: true, ad: true });
  await bekle(() => t.degerlendir(`location.pathname === '/hesabim' && document.readyState === 'complete'`), 15000, '/hesabim');
  const h = await t.degerlendir(`({ merhaba: document.getElementById('merhaba').textContent, kimlik: document.getElementById('kimlik').textContent, kanal: document.getElementById('kanal').textContent })`);
  if (h.merhaba !== 'Merhaba, Umut' || !/^[A-Za-z0-9_-]{43}$/.test(h.kimlik) || !h.kanal.startsWith('yerel köprü')) throw new Error('hesap: ' + JSON.stringify(h));
  const siteler = (await and.api('GET', '/api/webgiris')).siteler;
  if (!siteler.some((s) => s.alan === 'localhost' && s.koken === taban)) throw new Error('AND siteyi kaydetmedi: ' + JSON.stringify(siteler));
  await t.ekran('a-hesabim');
}

async function ret(t, and, taban) {
  await t.git(taban + '/');
  await t.degerlendir(DUGMEYE_BAS);
  const onay = await and.onayBekle(taban);
  await and.api('POST', '/api/webgiris/karar', { id: onay.id, onay: false });
  const panel = await bekle(async () => { const p = await t.degerlendir(PANEL); return p && p.hata ? p : null; }, 10000, 'ret iletisi');
  if (panel.hata !== "Giriş AND'da reddedildi.") throw new Error('panel: ' + JSON.stringify(panel));
  hataSonrasi(panel);
  if (await t.degerlendir(`location.pathname`) !== '/') throw new Error('retten sonra sayfa değişmemeli');
  await t.ekran('c-ret');
}

async function yol1(t, and, taban) {
  await t.git(taban + '/');
  await t.degerlendir(DUGMEYE_BAS);
  // Köprüye ulaşılamaz: sayfa kodu ve AND'a yazılacak adresi gösterir.
  const panel = await bekle(async () => { const p = await t.degerlendir(PANEL); return p && p.baska ? p : null; }, 15000, 'kod satırı');
  const [adres, kod] = panel.baska.split('  ·  ');
  if (adres !== taban.replace('http://', '') || kod !== panel.kod) throw new Error('kod satırı: ' + JSON.stringify(panel));
  await t.ekran('b-kod');
  await and.api('POST', '/api/webgiris/kod', { adres, kod: kod.toLowerCase().replace('-', ' ') });
  const onay = await and.onayBekle(taban);
  if (onay.kanal !== 'baglanti') throw new Error('onay kanalı: ' + onay.kanal);
  await and.api('POST', '/api/webgiris/karar', { id: onay.id, onay: true, ad: true });
  await bekle(() => t.degerlendir(`location.pathname === '/hesabim' && document.readyState === 'complete'`), 20000, '/hesabim');
  const h = await t.degerlendir(`({ kimlik: document.getElementById('kimlik').textContent, kanal: document.getElementById('kanal').textContent })`);
  if (!/^[A-Za-z0-9_-]{43}$/.test(h.kimlik) || !h.kanal.startsWith('and://')) throw new Error('hesap (kod yolu beklenir): ' + JSON.stringify(h));
  await t.ekran('b-hesabim');
}

async function saat(t, and, taban) {
  await t.git(taban + '/');
  await t.degerlendir(DUGMEYE_BAS);
  const onay = await and.onayBekle(taban);
  await and.api('POST', '/api/webgiris/karar', { id: onay.id, onay: true, ad: true });
  const panel = await bekle(async () => { const p = await t.degerlendir(PANEL); return p && p.hata ? p : null; }, 10000, 'saat iletisi');
  if (panel.hata !== 'Bilgisayarının saati yanlış görünüyor; saati düzeltip yeniden dene.') throw new Error('panel: ' + JSON.stringify(panel));
  hataSonrasi(panel);
  if (await t.degerlendir(`location.pathname`) !== '/') throw new Error('saat hatasında giriş yapılmamalı');
  await t.ekran('d-saat');
}

// ── Akış ──

async function main() {
  if (!(await portlarBos())) {
    console.error(`Köprü portları (${PORTLAR.join(', ')}) kullanımda: bu bilgisayarda AND açık olabilir. Gerçek AND'a dokunmamak için test durdu; AND'ı kapatıp yeniden çalıştır.`);
    process.exit(2);
  }
  const site = await siteyiBaslat({ port: 0, sessiz: true });
  const taban = `http://localhost:${site.address().port}`;
  const t = await tarayiciAc();
  const sonuclar = [];
  let and = null;
  const kos = async (ad, f) => {
    const once = t.hatalar.length;
    try {
      const v = await f();
      if (t.hatalar.length > once) throw new Error('sayfa hatası: ' + t.hatalar.slice(once).join(' | '));
      sonuclar.push([ad, 'TAMAM']);
      console.log(`${ad}: TAMAM`);
      return v;
    } catch (e) {
      sonuclar.push([ad, 'HATA']);
      console.error(`${ad}: HATA — ${e.message}`);
      await t.ekran(ad.slice(0, 1) + '-hata').catch(() => {});
      return null;
    }
  };
  try {
    and = await onizlemeBaslat({ ONIZLEME_WEBGIRIS_PORTLAR: 'standart' });
    await kos('(a) yol 2 — yerel köprü', () => yol2(t, and, taban));
    await kos('(c) ret', () => ret(t, and, taban));
    await and.kapat();

    and = await onizlemeBaslat({});
    await kos('(b) yol 1 — kodla giriş, köprü yok', () => yol1(t, and, taban));
    await and.kapat();

    and = await onizlemeBaslat({ ONIZLEME_WEBGIRIS_PORTLAR: 'standart', ONIZLEME_SAAT_KAYMASI: '-5m' });
    await kos('(d) saat kayması', () => saat(t, and, taban));
    await and.kapat();
    and = null;
  } finally {
    if (and) await and.kapat().catch(() => {});
    t.kapat();
    await new Promise((c) => site.close(c));
  }
  console.log(`ekran görüntüleri: ${CIKTI}`);
  const basarisiz = sonuclar.filter(([, s]) => s !== 'TAMAM').length;
  if (basarisiz || sonuclar.length !== 4) {
    console.error(`${basarisiz} senaryo başarısız`);
    process.exit(1);
  }
  console.log('TAMAM (4 senaryo)');
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
