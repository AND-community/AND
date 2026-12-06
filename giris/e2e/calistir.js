#!/usr/bin/env node
'use strict';
// calistir.js — AND ile Giriş'in uçtan uca testi. Örnek siteyi (giris/ornek),
// AND masaüstü önizlemesini (go test -tags onizleme; gerçek webgiris servisi
// ve masaüstü API'si) ve başsız Edge/Chrome'u (DevTools protokolü) çalıştırır;
// AND'daki onayı masaüstü API'siyle verir.
//
//   (a) yol 2: düğme → AND'ın yerel köprüsü → onay → /hesabim
//   (b) yol 1: köprüye ulaşılamaz → sayfadaki kod AND'a yazılır (Kodla giriş) → /hesabim
//   (c) ret: AND'da reddedilir → panelde "reddedildi", "Yeniden dene" ile ikinci istek → /hesabim
//   (d) AND'ın saati 5 dk geri → site belgeyi reddeder → panelde "saat" iletisi
//   (e) AND'ın masaüstü arayüzündeki onay penceresi: hemen basılan Enter/Boşluk
//       bir şey yapmaz, onay düğmesi kısa bir süre kilitli; tıklanınca → /hesabim
//   (f) erişilebilirlik: panel adlı bir iletişim kutusu; Tab panelin içinde döner,
//       Esc kapatır ve odak düğmeye döner
//   (g) daha önce yerel köprüden girilen siteye kodla istek: AND'ın penceresi uyarır,
//       "adres çubuğunda … yazıyor" işaretlenene kadar onay düğmesi kapalı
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
    adres, // masaüstü arayüzünü tarayıcıda açar (oturum çerezini koyup / adresine yönlendirir)
    taban,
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

// sayfaBagla, bir sekmeye DevTools protokolüyle bağlanır.
async function sayfaBagla(wsAdresi) {
  const ws = new WebSocket(wsAdresi);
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
    // git, url'ye gider; yönlendiren adreslerde beklenen, varılacak adresin başıdır.
    git: async (url, beklenen = url) => {
      await gonder('Page.navigate', { url });
      await bekle(() => degerlendir(`location.href.startsWith(${JSON.stringify(beklenen)}) && document.readyState === 'complete'`), 15000, url);
    },
    ekran: async (ad) => {
      fs.mkdirSync(CIKTI, { recursive: true });
      const r = await gonder('Page.captureScreenshot', { format: 'png' });
      fs.writeFileSync(path.join(CIKTI, ad + '.png'), Buffer.from(r.data, 'base64'));
    },
    // tus, odaktaki öğeye gerçek bir tuş basışı gönderir (Enter, ' ', Tab, ShiftTab, Escape).
    tus: async (tus) => {
      const k = {
        Enter: { key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13, text: '\r' },
        ' ': { key: ' ', code: 'Space', windowsVirtualKeyCode: 32, text: ' ' },
        Tab: { key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 },
        ShiftTab: { key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9, modifiers: 8 },
        Escape: { key: 'Escape', code: 'Escape', windowsVirtualKeyCode: 27 },
      }[tus];
      await gonder('Input.dispatchKeyEvent', { type: k.text ? 'keyDown' : 'rawKeyDown', ...k });
      await gonder('Input.dispatchKeyEvent', { type: 'keyUp', key: k.key, code: k.code, windowsVirtualKeyCode: k.windowsVirtualKeyCode, modifiers: k.modifiers || 0 });
    },
    kapat: () => {
      try {
        ws.close();
      } catch {}
    },
  };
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
  const ilk = await sayfaBagla(hedef.webSocketDebuggerUrl);
  const sekmeler = [];
  return {
    ...ilk,
    // yeniSekme, url'yi ayrı bir sekmede açar (ör. AND'ın masaüstü arayüzü).
    yeniSekme: async (url, beklenen) => {
      const h = await (await fetch(`http://127.0.0.1:${port}/json/new?about:blank`, { method: 'PUT' })).json();
      const s = await sayfaBagla(h.webSocketDebuggerUrl);
      sekmeler.push(s);
      await s.git(url, beklenen);
      return s;
    },
    kapat: () => {
      for (const s of [ilk, ...sekmeler]) s.kapat();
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
  const kopya = r.querySelector('.a button'); // ilk düğme Kopyala, sonuncusu Vazgeç/Kapat
  return { durum: g('.s'), hata: g('.h'), kod: g('.k'), baska: (r.querySelector('.b:not(.x) code') || {}).textContent || '', kopya: !!kopya && !kopya.classList.contains('x'),
    tekrar: g('.a .r'), vazgec: r.querySelector('.a button:last-child').textContent };
})()`;
// Paneldeki "Yeniden dene"ye basar.
const TEKRAR_BAS = `[...document.body.children].reverse().find((e) => e.shadowRoot && e.shadowRoot.querySelector('.p')).shadowRoot.querySelector('.a .r').click(), true`;

// Hatadan sonra panel "Yeniden dene" ve "Kapat" sunar (Vazgeç değil: akış bitti).
function hataDugmeleri(panel) {
  if (panel.tekrar !== 'Yeniden dene' || panel.vazgec !== 'Kapat') throw new Error('hatadan sonra düğmeler: ' + JSON.stringify(panel));
}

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
  hataDugmeleri(panel);
  if (await t.degerlendir(`location.pathname`) !== '/') throw new Error('retten sonra sayfa değişmemeli');
  await t.ekran('c-ret');
  // Yeniden dene: yeni bir istek AND'a gider; onaylanınca giriş tamamlanır.
  await t.degerlendir(TEKRAR_BAS);
  const yeni = await bekle(async () => (await and.api('GET', '/api/webgiris')).bekleyenler.find((o) => o.istek.koken === taban && o.id !== onay.id), 10000, 'yeniden denenen onay');
  const panel2 = await bekle(async () => { const p = await t.degerlendir(PANEL); return p && p.kod ? p : null; }, 5000, 'yeni panel');
  if (panel2.kod !== yeni.istek.kod || panel2.hata) throw new Error('yeniden deneyince panel: ' + JSON.stringify(panel2));
  await and.api('POST', '/api/webgiris/karar', { id: yeni.id, onay: true, ad: true });
  await bekle(() => t.degerlendir(`location.pathname === '/hesabim' && document.readyState === 'complete'`), 15000, 'yeniden denemeden sonra /hesabim');
}

// (f) Panel adlı bir iletişim kutusudur; Tab ve Shift+Tab odağı panelin içinde
// tutar; Esc paneli kapatır ve odak sayfadaki düğmeye döner.
const PANEL_KOKU = `[...document.body.children].reverse().find((e) => e.shadowRoot && e.shadowRoot.querySelector('.p'))`;
async function erisilebilirlik(t, and, taban) {
  await t.git(taban + '/');
  await t.degerlendir(DUGMEYE_BAS);
  const onay = await and.onayBekle(taban);
  await bekle(() => t.degerlendir(PANEL), 5000, 'panel');
  const ad = await t.degerlendir(`${PANEL_KOKU}.shadowRoot.querySelector('.p').getAttribute('aria-label')`);
  if (ad !== "AND'da onayla") throw new Error('panelin adı: ' + ad);
  const odak = `(() => { const h = ${PANEL_KOKU}; return h && document.activeElement === h && h.shadowRoot.activeElement ? h.shadowRoot.activeElement.textContent : null; })()`;
  const gorulen = [];
  for (const k of ['Tab', 'Tab', 'Tab', 'ShiftTab', 'ShiftTab']) {
    await t.tus(k);
    const o = await t.degerlendir(odak);
    if (!o) throw new Error(`${k} sonrası odak panelden çıktı (${gorulen.join(' → ')})`);
    gorulen.push(o);
  }
  if (new Set(gorulen).size < 2) throw new Error('Tab panelde dolaşmıyor: ' + gorulen.join(' → '));
  await t.tus('Escape');
  await bekle(async () => !(await t.degerlendir(PANEL)), 3000, 'panelin kapanması');
  if (!(await t.degerlendir(`document.activeElement === document.querySelector('[data-and-giris]')`))) throw new Error('Esc sonrası odak düğmeye dönmedi');
  await and.api('POST', '/api/webgiris/karar', { id: onay.id, onay: false });
}

// AND masaüstü arayüzündeki onay penceresi: odak nerede, onay düğmesi kilitli
// mi, kutucuklar hangi durumda (gizlenenler yok).
const ONAY_PENCERESI = `(async () => {
  const p = [...document.querySelectorAll('.pencere[role=dialog]')].find((x) => x.querySelector('.webgiris'));
  if (!p) return null;
  await new Promise((r) => setTimeout(r, 0)); // pencere odağı bir sonraki görevde verir
  const onay = p.querySelector('.pencere-alt .birincil');
  const a = document.activeElement;
  const odak = a === onay ? 'onay' : !p.contains(a) ? 'dis' : /^(INPUT|BUTTON|SELECT|TEXTAREA)$/.test(a.tagName) ? 'girdi' : 'pencere';
  return { odak, onayKilitli: onay.disabled, kutular: [...p.querySelectorAll('input[type=checkbox]')].map((k) => k.checked) };
})()`;

// Sayfa AND'ın penceresini öne getirdiğinde kullanıcı tarayıcıda yazmaya devam
// ediyor olabilir: pencere açılır açılmaz basılan Enter onay vermemeli, Boşluk
// bir kutucuğu (ör. "bu siteyi hatırla") değiştirmemeli; onay düğmesi kısa bir
// süre sonra açılır ve tıklanınca giriş tamamlanır.
async function masaustuOnay(t, and, taban) {
  const a = await t.yeniSekme(and.adres, and.taban + '/');
  try {
    await bekle(() => a.degerlendir(`!!document.getElementById('katman')`), 10000, 'AND arayüzü');
    await t.git(taban + '/');
    await t.degerlendir(DUGMEYE_BAS);
    const onay = await and.onayBekle(taban);
    const ilk = await bekle(() => a.degerlendir(ONAY_PENCERESI), 5000, 'AND onay penceresi');
    if (ilk.odak !== 'pencere' || !ilk.onayKilitli) throw new Error('pencere açılınca odak ya da kilit yanlış: ' + JSON.stringify(ilk));
    await a.tus('Enter');
    await a.tus(' ');
    await uyu(150);
    const sonra = await a.degerlendir(ONAY_PENCERESI);
    if (!sonra || JSON.stringify(sonra.kutular) !== JSON.stringify(ilk.kutular)) throw new Error('tuşlar pencereyi değiştirdi: ' + JSON.stringify({ ilk, sonra }));
    if (!(await and.api('GET', '/api/webgiris')).bekleyenler.some((o) => o.id === onay.id)) throw new Error('hemen basılan tuş onayı verdi ya da reddetti');
    await bekle(async () => { const p = await a.degerlendir(ONAY_PENCERESI); return p && !p.onayKilitli; }, 3000, 'onay düğmesinin açılması');
    await a.ekran('e-and-onay');
    await a.degerlendir(`[...document.querySelectorAll('.pencere[role=dialog]')].find((x) => x.querySelector('.webgiris')).querySelector('.pencere-alt .birincil').click(), true`);
    await bekle(() => t.degerlendir(`location.pathname === '/hesabim' && document.readyState === 'complete'`), 15000, '/hesabim');
    if (a.hatalar.length) throw new Error('AND arayüzünde hata: ' + a.hatalar.join(' | '));
  } finally {
    a.kapat();
  }
}

// (g) Taklit site belirtisi: siteye daha önce yerel köprüden (tarayıcının
// doğruladığı yoldan) girildi; bu kez istek kodla (bağlantı kanalı) gelir.
// AND'ın penceresi sert uyarır, "adres çubuğunda … yazıyor" kutusu
// işaretlenene kadar onay düğmesi kapalıdır; işaretlenince giriş tamamlanır.
async function onceYerel(t, and, taban) {
  const a = await t.yeniSekme(and.adres, and.taban + '/');
  try {
    await bekle(() => a.degerlendir(`!!document.getElementById('katman')`), 10000, 'AND arayüzü');
    await t.git(taban + '/');
    // Sayfa girişi kendisi başlatır (çerez bu tarayıcıda), kod AND'a elle yazılır.
    const ist = await t.degerlendir(`fetch('/and-giris/baslat', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' }).then((r) => r.json()).then((j) => j.istek)`);
    await and.api('POST', '/api/webgiris/kod', { adres: taban, kod: ist.kod });
    const onay = await and.onayBekle(taban);
    if (onay.kanal !== 'baglanti' || onay.once_yerel !== true) throw new Error('onay: ' + JSON.stringify(onay));
    const PENCERE = `(() => {
      const p = [...document.querySelectorAll('.pencere[role=dialog]')].find((x) => x.querySelector('.webgiris'));
      if (!p) return null;
      const adres = p.querySelector('.webgiris-secim.adres');
      return { uyari: (p.querySelector('.webgiris-uyari.guclu') || {}).textContent || '', adres: adres ? adres.textContent : '',
        isaretli: !!(adres && adres.querySelector('input').checked), onayKapali: p.querySelector('.pencere-alt .birincil').disabled };
    })()`;
    await bekle(() => a.degerlendir(PENCERE), 5000, 'AND onay penceresi');
    await uyu(1000); // açılış kilidi (700 ms) geçti: düğme yine kapalı kalmalı
    const ilk = await a.degerlendir(PENCERE);
    const ad = taban.replace('http://', '');
    if (!ilk.uyari.includes('adres doğrulanamadı') || !ilk.uyari.includes(ad) || ilk.adres !== `Tarayıcımın adres çubuğunda ${ad} yazıyor` || ilk.isaretli || !ilk.onayKapali) {
      throw new Error('pencere: ' + JSON.stringify(ilk));
    }
    await a.degerlendir(`[...document.querySelectorAll('.pencere[role=dialog]')].find((x) => x.querySelector('.webgiris')).querySelector('.pencere-alt .birincil').click(), true`);
    await uyu(300);
    if (!(await and.api('GET', '/api/webgiris')).bekleyenler.some((o) => o.id === onay.id)) throw new Error('kapalı düğme onay verdi');
    await a.ekran('g-uyari');
    await a.degerlendir(`document.querySelector('.webgiris-secim.adres input').click(), true`);
    const sonra = await a.degerlendir(PENCERE);
    if (!sonra.isaretli || sonra.onayKapali) throw new Error('kutu işaretlenince düğme açılmadı: ' + JSON.stringify(sonra));
    await a.degerlendir(`[...document.querySelectorAll('.pencere[role=dialog]')].find((x) => x.querySelector('.webgiris')).querySelector('.pencere-alt .birincil').click(), true`);
    const durum = await bekle(async () => {
      const d = await t.degerlendir(`fetch('/and-giris/durum?id=' + encodeURIComponent(${JSON.stringify(ist.id)})).then((r) => r.json()).then((j) => j.durum)`);
      return d === 'tamam' ? d : null;
    }, 15000, 'sitede giriş');
    if (durum !== 'tamam') throw new Error('durum: ' + durum);
    if (a.hatalar.length) throw new Error('AND arayüzünde hata: ' + a.hatalar.join(' | '));
  } finally {
    a.kapat();
  }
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
  hataDugmeleri(panel);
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
    await kos('(e) AND onay penceresi', () => masaustuOnay(t, and, taban));
    await kos('(f) erişilebilirlik', () => erisilebilirlik(t, and, taban));
    await kos('(g) taklit site uyarısı', () => onceYerel(t, and, taban));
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
  if (basarisiz || sonuclar.length !== 7) {
    console.error(`${basarisiz} senaryo başarısız`);
    process.exit(1);
  }
  console.log('TAMAM (7 senaryo)');
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
