/*!
 * and-giris.js — "AND ile kaydol / giriş yap" düğmesi (protokol 1).
 * Bağımlılıksız, tek dosya. Kullanım:
 *   <script src="/and-giris.js" defer></script>
 *   <div data-and-giris data-adres="/and-giris" data-sonra="/hesabim"></div>
 * Protokol: https://github.com/AND-community/AND/blob/main/giris/PROTOKOL.md
 * Lisans: MIT (giris/LICENSE).
 */
(function (kok) {
  'use strict';

  var SURUM = '1.0.0';
  var PORTLAR = [47391, 47392, 47393];
  var INDIR = 'https://and-community.vercel.app/';
  var YOKLAMA_HATA_SINIRI = 10; // art arda bu kadar geçici hatada (ağ, 5xx) yoklama biter

  var METINLER = {
    tr: {
      kaydol: 'AND ile kaydol', giris: 'AND ile giriş yap',
      bagla: "AND'ı bu hesaba bağla", baglandi: 'AND bu hesaba bağlandı.',
      baslik: "AND'da onayla",
      bekliyor: "AND'daki onay penceresine bak; sayfadaki kod oradakiyle aynı olmalı.",
      kod: 'Eşleşme kodu', baskaCihaz: "Başka bir cihazdasın? Bilgisayarındaki AND'da Siteye giriş'i aç ve şunu yaz:",
      indir: 'AND yüklü değil mi?', indirBaglanti: "AND'ı indir", iptal: 'Vazgeç', kapat: 'Kapat', kopyala: 'Kopyala', kopyalandi: 'Kopyalandı',
      tekrar: 'Yeniden dene', tamam: 'Giriş yapıldı.', izin: "Tarayıcın, bu sitenin bilgisayarındaki AND'a bağlanması için izin isteyebilir.",
      kilitli: "AND açık ama kilitli: AND'da giriş yap, onay penceresi sonra açılır.",
      reddedildi: "Giriş AND'da reddedildi.", bekleyen: "AND'da bekleyen bir onay var; önce onu tamamla.",
      sinir: 'Kısa sürede çok fazla giriş denemesi oldu; bir dakika sonra yeniden dene.',
      saat: 'Bilgisayarının saati yanlış görünüyor; saati düzeltip yeniden dene.',
      suresi_doldu: 'Süre doldu; yeniden dene.', ag: 'Siteye ulaşılamadı.', genel: 'Giriş tamamlanamadı.',
    },
    en: {
      kaydol: 'Sign up with AND', giris: 'Sign in with AND',
      bagla: 'Link AND to this account', baglandi: 'AND is now linked to this account.',
      baslik: 'Confirm in AND',
      bekliyor: 'Check the confirmation window in AND; the code on this page must match the one there.',
      kod: 'Matching code', baskaCihaz: 'On another device? Open Sign in to a site in AND on your computer and type:',
      indir: "Don't have AND?", indirBaglanti: 'Download AND', iptal: 'Cancel', kapat: 'Close', kopyala: 'Copy', kopyalandi: 'Copied',
      tekrar: 'Try again', tamam: 'Signed in.', izin: 'Your browser may ask permission for this site to connect to AND on your computer.',
      kilitli: 'AND is open but locked: sign in to AND, then the confirmation window opens.',
      reddedildi: 'Sign-in was declined in AND.', bekleyen: 'A confirmation is already waiting in AND; finish it first.',
      sinir: 'Too many sign-in attempts in a short time; try again in a minute.',
      saat: "Your computer's clock looks wrong; fix it and try again.",
      suresi_doldu: 'Time ran out; try again.', ag: 'Could not reach the site.', genel: 'Sign-in could not be completed.',
    },
    de: {
      kaydol: 'Mit AND registrieren', giris: 'Mit AND anmelden',
      bagla: 'AND mit diesem Konto verknüpfen', baglandi: 'AND ist jetzt mit diesem Konto verknüpft.',
      baslik: 'In AND bestätigen',
      bekliyor: 'Sieh im Bestätigungsfenster von AND nach; der Code auf dieser Seite muss mit dem dort übereinstimmen.',
      kod: 'Abgleichcode', baskaCihaz: 'Auf einem anderen Gerät? Öffne in AND auf deinem Computer „Bei einer Website anmelden“ und gib ein:',
      indir: 'Kein AND installiert?', indirBaglanti: 'AND herunterladen', iptal: 'Abbrechen', kapat: 'Schließen', kopyala: 'Kopieren', kopyalandi: 'Kopiert',
      tekrar: 'Erneut versuchen', tamam: 'Angemeldet.', izin: 'Dein Browser fragt eventuell nach der Erlaubnis, dass diese Website sich mit AND auf deinem Computer verbindet.',
      kilitli: 'AND ist geöffnet, aber gesperrt: melde dich in AND an, dann öffnet sich das Bestätigungsfenster.',
      reddedildi: 'Die Anmeldung wurde in AND abgelehnt.', bekleyen: 'In AND wartet bereits eine Bestätigung; schließe sie zuerst ab.',
      sinir: 'Zu viele Anmeldeversuche in kurzer Zeit; versuche es in einer Minute erneut.',
      saat: 'Die Uhr deines Computers scheint falsch zu gehen; stelle sie richtig und versuche es erneut.',
      suresi_doldu: 'Die Zeit ist abgelaufen; versuche es erneut.', ag: 'Die Website war nicht erreichbar.', genel: 'Die Anmeldung konnte nicht abgeschlossen werden.',
    },
    es: {
      kaydol: 'Regístrate con AND', giris: 'Inicia sesión con AND',
      bagla: 'Vincular AND a esta cuenta', baglandi: 'AND ya está vinculado a esta cuenta.',
      baslik: 'Confirma en AND',
      bekliyor: 'Mira la ventana de confirmación de AND; el código de esta página debe coincidir con el de allí.',
      kod: 'Código de verificación', baskaCihaz: '¿Estás en otro dispositivo? Abre «Iniciar sesión en un sitio» en AND en tu ordenador y escribe:',
      indir: '¿No tienes AND?', indirBaglanti: 'Descargar AND', iptal: 'Cancelar', kapat: 'Cerrar', kopyala: 'Copiar', kopyalandi: 'Copiado',
      tekrar: 'Reintentar', tamam: 'Sesión iniciada.', izin: 'Tu navegador puede pedir permiso para que este sitio se conecte con AND en tu ordenador.',
      kilitli: 'AND está abierto pero bloqueado: inicia sesión en AND y luego se abrirá la ventana de confirmación.',
      reddedildi: 'El inicio de sesión se rechazó en AND.', bekleyen: 'Ya hay una confirmación pendiente en AND; termínala primero.',
      sinir: 'Demasiados intentos de inicio de sesión en poco tiempo; vuelve a intentarlo en un minuto.',
      saat: 'El reloj de tu ordenador parece incorrecto; corrígelo y vuelve a intentarlo.',
      suresi_doldu: 'Se agotó el tiempo; vuelve a intentarlo.', ag: 'No se pudo conectar con el sitio.', genel: 'No se pudo completar el inicio de sesión.',
    },
    fr: {
      kaydol: "S'inscrire avec AND", giris: 'Se connecter avec AND',
      bagla: 'Associer AND à ce compte', baglandi: 'AND est maintenant associé à ce compte.',
      baslik: 'Confirmez dans AND',
      bekliyor: 'Regardez la fenêtre de confirmation dans AND ; le code de cette page doit correspondre à celui qui y est affiché.',
      kod: 'Code de correspondance', baskaCihaz: 'Sur un autre appareil ? Ouvrez « Se connecter à un site » dans AND sur votre ordinateur et tapez :',
      indir: "Vous n'avez pas AND ?", indirBaglanti: 'Télécharger AND', iptal: 'Annuler', kapat: 'Fermer', kopyala: 'Copier', kopyalandi: 'Copié',
      tekrar: 'Réessayer', tamam: 'Connecté.', izin: "Votre navigateur peut demander l'autorisation pour que ce site se connecte à AND sur votre ordinateur.",
      kilitli: 'AND est ouvert mais verrouillé : connectez-vous à AND, la fenêtre de confirmation s’ouvrira ensuite.',
      reddedildi: 'La connexion a été refusée dans AND.', bekleyen: 'Une confirmation attend déjà dans AND ; terminez-la d’abord.',
      sinir: 'Trop de tentatives de connexion en peu de temps ; réessayez dans une minute.',
      saat: "L'horloge de votre ordinateur semble fausse ; corrigez-la et réessayez.",
      suresi_doldu: 'Le délai est écoulé ; réessayez.', ag: 'Impossible de joindre le site.', genel: "La connexion n'a pas pu aboutir.",
    },
    ru: {
      kaydol: 'Регистрация через AND', giris: 'Войти через AND',
      bagla: 'Привязать AND к этому аккаунту', baglandi: 'AND привязан к этому аккаунту.',
      baslik: 'Подтвердите в AND',
      bekliyor: 'Посмотрите на окно подтверждения в AND; код на этой странице должен совпадать с кодом там.',
      kod: 'Код сопоставления', baskaCihaz: 'Вы на другом устройстве? Откройте «Вход на сайт» в AND на компьютере и введите:',
      indir: 'Нет AND?', indirBaglanti: 'Скачать AND', iptal: 'Отмена', kapat: 'Закрыть', kopyala: 'Копировать', kopyalandi: 'Скопировано',
      tekrar: 'Повторить', tamam: 'Вход выполнен.', izin: 'Браузер может запросить разрешение на подключение этого сайта к AND на вашем компьютере.',
      kilitli: 'AND открыт, но заблокирован: войдите в AND, после этого откроется окно подтверждения.',
      reddedildi: 'Вход отклонён в AND.', bekleyen: 'В AND уже ждёт подтверждение; сначала завершите его.',
      sinir: 'Слишком много попыток входа за короткое время; попробуйте снова через минуту.',
      saat: 'Похоже, часы на компьютере идут неверно; исправьте их и повторите.',
      suresi_doldu: 'Время истекло; попробуйте снова.', ag: 'Не удалось связаться с сайтом.', genel: 'Не удалось выполнить вход.',
    },
  };

  // Düğme metni ve başarı iletisi: metin 'kaydol' (varsayılan) | 'giris' | 'bagla'.
  function metinSec(m, metin) {
    if (metin === 'bagla') return [m.bagla, m.baglandi];
    return [metin === 'giris' ? m.giris : m.kaydol, m.tamam];
  }

  // Hata metni: bilinen kodun metni; sitenin kendi reddi ("site") için
  // sitenin iletisi; başka her şey için genel metin.
  function hataMetni(m, e) {
    if (m[e.kod]) return m[e.kod];
    return e.kod === 'site' && e.message && e.message !== 'site' ? e.message : m.genel;
  }

  function ucAdresi(adres, ad) {
    return adres.indexOf('?') >= 0 ? adres + ad : adres.replace(/\/+$/, '') + '/' + ad;
  }

  function dilSec(sayfaDili, verilen) {
    var d = String(verilen || sayfaDili || '').toLowerCase().split('-')[0];
    return METINLER[d] ? d : 'en';
  }

  function hata(kod, ileti) {
    var e = new Error(ileti || kod);
    e.kod = kod;
    return e;
  }

  // sonraAdresi: girişten sonra gidilecek adres; yalnızca http(s) (javascript:,
  // data: … yok sayılır).
  function sonraAdresi(s, taban) {
    if (!s) return null;
    var u;
    try { u = new URL(String(s), taban); } catch (e) { return null; }
    return u.protocol === 'https:' || u.protocol === 'http:' ? u.href : null;
  }

  function jsonOku(r) {
    return r.json().catch(function () { return {}; });
  }

  // ── Akış (tarayıcıdan bağımsız; bağımlılıklar b'de) ──
  // b: adres, yontem, fetch, ac(url), bekle(ms), izinDurumu(), odakKaybi(ms),
  //    durum(ad, veri), iptalMi(), yerelZamanAsimi, izinZamanAsimi, yoklamaAraligi.

  function siteIstegi(b, ad, govde) {
    var se = { method: govde === undefined ? 'GET' : 'POST', credentials: 'same-origin', headers: {} };
    if (govde !== undefined) {
      se.headers['Content-Type'] = 'application/json';
      se.body = JSON.stringify(govde);
    }
    return b.fetch(ucAdresi(b.adres, ad), se).then(function (r) {
      return jsonOku(r).then(function (j) {
        if (!r.ok) {
          var e = hata(j.hata || 'genel', j.ileti);
          e.durum = r.status;
          throw e;
        }
        return j;
      });
    }, function () { throw hata('ag'); });
  }

  // yerelKopru: AND'ın yerel köprüsünü dener. Sonuç: {belge} | null (ulaşılamadı:
  // yol 1'e geç). AND isteği kabul edince başlıkları hemen yollar, kararı
  // gövdede bildirir; kısa zaman aşımı yalnızca başlıklara uygulanır ve
  // tarayıcının izin sorusu açıkken uygulanmaz.
  function yerelKopru(b, istek, izin) {
    var i = 0;
    function dene() {
      if (i >= PORTLAR.length) return Promise.resolve(null);
      var port = PORTLAR[i++];
      var ctrl = typeof AbortController === 'function' ? new AbortController() : null;
      var sure = izin === 'prompt' ? b.izinZamanAsimi : b.yerelZamanAsimi;
      var zaman = setTimeout(function () { if (ctrl) ctrl.abort(); }, sure);
      return b.fetch('http://127.0.0.1:' + port + '/giris/v1', {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(istek),
        signal: ctrl ? ctrl.signal : undefined, mode: 'cors', credentials: 'omit', targetAddressSpace: 'loopback',
      }).then(function (r) {
        clearTimeout(zaman);
        if (r.status === 409) throw hata('bekleyen');
        // AND'ın istek sınırı (siteden dakikada sınırlı istek, en çok birkaç açık onay):
        // AND var ama şimdi sormaz; and:// yolu da aynı sınıra takılırdı.
        if (r.status === 429) throw hata('sinir');
        if (r.status === 503) { b.durum('kilitli'); return null; }
        if (r.status !== 200) return dene();
        return jsonOku(r).then(function (j) {
          if (j.belge) return { belge: j.belge };
          throw hata(j.hata === 'reddedildi' ? 'reddedildi' : j.hata || 'genel');
        });
      }, function () {
        clearTimeout(zaman);
        return dene();
      });
    }
    return dene();
  }

  // yokla: girişin durumunu sorar; geçici kopmada (ağ, 5xx) bir süre yeniden dener.
  function yokla(b, id, hatalar) {
    if (b.iptalMi()) return Promise.reject(hata('iptal'));
    return siteIstegi(b, 'durum?id=' + encodeURIComponent(id)).then(function (j) {
      if (j.durum === 'tamam') return j.kullanici;
      if (j.durum === 'suresi_doldu') throw hata('suresi_doldu');
      return b.bekle(b.yoklamaAraligi).then(function () { return yokla(b, id, 0); });
    }, function (e) {
      var n = (hatalar || 0) + 1;
      if ((e.kod === 'ag' || e.durum >= 500) && n < YOKLAMA_HATA_SINIRI) {
        return b.bekle(b.yoklamaAraligi * 2).then(function () { return yokla(b, id, n); });
      }
      throw e;
    });
  }

  function akis(b) {
    var veri;
    return siteIstegi(b, 'baslat', {}).then(function (j) {
      veri = j;
      b.durum('kod', { kod: j.istek.kod, kesifYolu: j.kesif_yolu });
      if (b.yontem === 'baglanti') return null;
      return b.izinDurumu().then(function (izin) {
        if (izin === 'denied') return null;
        if (izin === 'prompt') b.durum('izin');
        return yerelKopru(b, j.istek, izin);
      });
    }).then(function (k) {
      if (b.iptalMi()) throw hata('iptal');
      if (k) {
        return siteIstegi(b, 'dogrula', { belge: k.belge }).then(function (j) { return j.kullanici; });
      }
      if (b.yontem === 'yerel') throw hata('genel');
      var u = 'and://giris?site=' + encodeURIComponent(veri.istek.koken) + '&kod=' + encodeURIComponent(veri.istek.kod) +
        '&kesif=' + encodeURIComponent(veri.kesif);
      b.durum('baglanti');
      b.ac(u);
      b.odakKaybi(2500).then(function (kayboldu) { if (!kayboldu) b.durum('indir'); });
      return yokla(b, veri.istek.id);
    });
  }

  // ── Tarayıcı: düğme ve panel ──

  var GLOBE = '<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.8">' +
    '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.6 2.7 3.9 5.7 3.9 9s-1.3 6.3-3.9 9c-2.6-2.7-3.9-5.7-3.9-9S9.4 5.7 12 3z"/></svg>';

  var CSS =
    ':host{all:initial}' +
    '.d{display:inline-flex;align-items:center;gap:10px;font:600 15px/1 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;' +
    'border:0;border-radius:10px;padding:0 18px;height:44px;cursor:pointer;color:#fff;background:linear-gradient(135deg,#6d5dfc,#8b5cf6);' +
    'box-shadow:0 1px 2px rgba(0,0,0,.2)}' +
    '.d:hover{filter:brightness(1.08)}.d:focus-visible{outline:3px solid #a5b4fc;outline-offset:2px}.d:disabled{opacity:.6;cursor:progress}' +
    '.d.kucuk{height:36px;font-size:13px;padding:0 14px}.d.buyuk{height:52px;font-size:17px;padding:0 22px}' +
    '.d.acik{background:#fff;color:#4338ca;border:1px solid #c7d2fe}' +
    '.o{position:fixed;inset:0;background:rgba(10,10,20,.55);display:flex;align-items:center;justify-content:center;z-index:2147483647;padding:16px}' +
    '.p{background:var(--z);color:var(--y);border-radius:14px;max-width:420px;width:100%;padding:24px;box-sizing:border-box;' +
    'font:14px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;box-shadow:0 20px 50px rgba(0,0,0,.35)}' +
    '.p h2{margin:0 0 6px;font-size:18px;display:flex;gap:8px;align-items:center}.s{color:var(--s);margin:0 0 16px}' +
    '.k{font:700 28px/1.2 ui-monospace,"Cascadia Mono",Consolas,monospace;letter-spacing:3px;text-align:center;padding:12px;' +
    'border-radius:10px;background:var(--k);margin:4px 0 6px}.e{font-size:12px;color:var(--s);text-align:center;margin-bottom:12px}' +
    '.b{font-size:13px;color:var(--s);border-top:1px solid var(--c);padding-top:12px;margin-top:12px}.b code{color:var(--y);font-weight:600}' +
    '.h{color:#dc2626;margin:0 0 12px}.a{display:flex;gap:8px;justify-content:flex-end;margin-top:16px}' +
    '.a button,.a a{font:600 14px system-ui,sans-serif;border-radius:8px;padding:8px 14px;cursor:pointer;border:1px solid var(--c);background:transparent;color:var(--y);text-decoration:none}' +
    '.a .bir{background:#6d5dfc;border-color:#6d5dfc;color:#fff}.x{display:none}' +
    '.b a{color:var(--l);font-weight:600}' +
    '.p{--z:#fff;--y:#18181b;--s:#52525b;--k:#f4f4f5;--c:#e4e4e7;--l:#4f46e5}' +
    '.p.koyu{--z:#18181b;--y:#f4f4f5;--s:#a1a1aa;--k:#27272a;--c:#3f3f46;--l:#a5b4fc}' +
    '@media (prefers-color-scheme:dark){.p.otomatik{--z:#18181b;--y:#f4f4f5;--s:#a1a1aa;--k:#27272a;--c:#3f3f46;--l:#a5b4fc}}';

  function el(ad, sinif, metin) {
    var e = kok.document.createElement(ad);
    if (sinif) e.className = sinif;
    if (metin) e.textContent = metin;
    return e;
  }

  // stilEkle, gölge kökü biçimlendirir. Kurulabilir stil sayfası (adoptedStyleSheets)
  // sitenin CSP'sinde style-src 'unsafe-inline' gerektirmez; onu bilmeyen eski
  // tarayıcılarda <style> öğesine düşülür.
  var stilSayfasi = null;
  function stilEkle(golge) {
    var C = kok.CSSStyleSheet;
    if (C && 'adoptedStyleSheets' in golge && C.prototype.replaceSync) {
      try {
        if (!stilSayfasi) {
          stilSayfasi = new C();
          stilSayfasi.replaceSync(CSS);
        }
        golge.adoptedStyleSheets = [stilSayfasi];
        return;
      } catch (e) { /* <style>'a düş */ }
    }
    golge.appendChild(el('style', '', CSS));
  }

  function odakKaybi(ms) {
    return new Promise(function (coz) {
      var oldu = false;
      function f() { oldu = true; }
      kok.addEventListener('blur', f, { once: true });
      kok.document.addEventListener('visibilitychange', f, { once: true });
      setTimeout(function () { kok.removeEventListener('blur', f); coz(oldu); }, ms);
    });
  }

  function izinDurumu() {
    var p = kok.navigator && kok.navigator.permissions;
    if (!p || !p.query) return Promise.resolve(null);
    return p.query({ name: 'loopback-network' }).catch(function () {
      return p.query({ name: 'local-network-access' });
    }).then(function (s) { return s.state; }, function () { return null; });
  }

  function basla(s) {
    s = s || {};
    var m = METINLER[dilSec(kok.document.documentElement.lang, s.dil)];
    var iptal = false;
    var host = el('div');
    var golge = host.attachShadow({ mode: 'open' });
    var o = el('div', 'o');
    var p = el('div', 'p ' + (s.tema || 'otomatik'));
    p.setAttribute('role', 'dialog');
    p.setAttribute('aria-modal', 'true');
    p.setAttribute('aria-label', m.baslik);
    var h = el('h2');
    h.innerHTML = GLOBE;
    h.appendChild(kok.document.createTextNode(m.baslik));
    var durumP = el('p', 's', m.bekliyor);
    durumP.setAttribute('aria-live', 'polite');
    var hataP = el('p', 'h x');
    var kodB = el('div', 'e', m.kod);
    var kodK = el('div', 'k', '····-····');
    var baska = el('div', 'b x');
    var indir = el('div', 'b x');
    var a = el('div', 'a');
    var kopya = el('button', '', m.kopyala);
    var tekrar = el('button', 'r bir x', m.tekrar);
    var vazgec = el('button', '', m.iptal);
    a.appendChild(kopya);
    a.appendChild(tekrar);
    a.appendChild(vazgec);
    [h, durumP, hataP, kodK, kodB, baska, indir, a].forEach(function (x) { p.appendChild(x); });
    o.appendChild(p);
    stilEkle(golge);
    golge.appendChild(o);
    kok.document.body.appendChild(host);
    vazgec.focus();
    var kod = '';
    kopya.onclick = function () {
      if (kok.navigator.clipboard) kok.navigator.clipboard.writeText(kod).then(function () { kopya.textContent = m.kopyalandi; });
    };
    var kapat = function () { iptal = true; host.remove(); kok.removeEventListener('keydown', tus); };
    // Vazgeç/Kapat ya da Esc: akış sürüyorsa iptal, bittiyse son hata döner.
    // Hatadan sonra söz, kullanıcı paneli kapatana ya da yeniden deneyene dek bekler.
    var sonHata = null;
    var vazgecildi = function () {};
    // Esc kapatır; Tab panelin içinde döner (odak arkadaki sayfaya kaçmaz).
    function tus(e) {
      if (e.key === 'Escape') return vazgecildi();
      if (e.key !== 'Tab') return;
      var odaklar = [kopya, tekrar, vazgec].concat([].slice.call(indir.querySelectorAll('a'))).filter(function (x) {
        return !x.classList.contains('x') && !(x.parentNode && x.parentNode.classList && x.parentNode.classList.contains('x'));
      });
      if (!odaklar.length) return;
      var i = odaklar.indexOf(golge.activeElement);
      var sonraki = e.shiftKey ? (i <= 0 ? odaklar.length - 1 : i - 1) : (i < 0 || i === odaklar.length - 1 ? 0 : i + 1);
      e.preventDefault();
      odaklar[sonraki].focus();
    }
    kok.addEventListener('keydown', tus);
    var sonuc = new Promise(function (coz, red) {
      vazgecildi = function () { kapat(); red(sonHata || hata('iptal')); };
      vazgec.onclick = vazgecildi;
      tekrar.onclick = function () { kapat(); basla(s).then(coz, red); };
      akis({
        adres: s.adres || '/and-giris', yontem: s.yontem || 'otomatik', fetch: kok.fetch.bind(kok),
        ac: function (u) { kok.location.href = u; },
        bekle: function (ms) { return new Promise(function (r) { setTimeout(r, ms); }); },
        izinDurumu: izinDurumu, odakKaybi: odakKaybi, iptalMi: function () { return iptal; },
        yerelZamanAsimi: 1500, izinZamanAsimi: 60000, yoklamaAraligi: 1000,
        durum: function (ad, v) {
          if (ad === 'kod') {
            kod = v.kod;
            kodK.textContent = v.kod;
            baska.textContent = m.baskaCihaz + ' ';
            var c = el('code', '', v.kesifYolu + '  ·  ' + v.kod);
            baska.appendChild(c);
            baska.classList.remove('x');
          } else if (ad === 'izin' || ad === 'kilitli') {
            durumP.textContent = m[ad];
          } else if (ad === 'baglanti') {
            durumP.textContent = m.bekliyor;
          } else if (ad === 'indir') {
            indir.textContent = m.indir + ' ';
            var l = el('a', '', m.indirBaglanti);
            l.href = INDIR;
            l.target = '_blank';
            l.rel = 'noopener';
            indir.appendChild(l);
            indir.classList.remove('x');
          }
        },
      }).then(function (k) {
        durumP.textContent = metinSec(m, s.metin)[1];
        setTimeout(kapat, 600);
        coz(k);
      }, function (e) {
        if (iptal) return red(hata('iptal'));
        // Akış bitti: "AND'daki pencereye bak", eşleşme kodu ve başka cihaz
        // satırı artık geçersiz; yalnızca hata (ve varsa indirme bağlantısı) kalır.
        [durumP, kodK, kodB, baska, kopya].forEach(function (x) { x.classList.add('x'); });
        sonHata = e;
        hataP.textContent = hataMetni(m, e);
        hataP.classList.remove('x');
        vazgec.textContent = m.kapat;
        tekrar.classList.remove('x');
        tekrar.focus();
      });
    });
    return sonuc;
  }

  function dugme(hedef, s) {
    s = s || {};
    var m = METINLER[dilSec(kok.document.documentElement.lang, s.dil)];
    var golge = hedef.shadowRoot || hedef.attachShadow({ mode: 'open' });
    golge.innerHTML = '';
    var b = el('button', 'd ' + (s.boyut || '') + (s.tema === 'acik' ? ' acik' : ''));
    b.type = 'button';
    b.innerHTML = GLOBE;
    b.appendChild(kok.document.createTextNode(metinSec(m, s.metin)[0]));
    stilEkle(golge);
    golge.appendChild(b);
    b.onclick = function () {
      b.disabled = true;
      basla(s).then(function (k) {
        hedef.dispatchEvent(new CustomEvent('and-giris:tamam', { detail: k, bubbles: true }));
        var u = sonraAdresi(s.sonra, kok.location.href);
        if (u) kok.location.href = u;
        b.disabled = false;
      }, function () {
        b.disabled = false;
        b.focus(); // panel kapandı: odak düğmeye döner
      });
    };
    return b;
  }

  function otomatik() {
    var liste = kok.document.querySelectorAll('[data-and-giris]');
    for (var i = 0; i < liste.length; i++) {
      var d = liste[i].dataset;
      dugme(liste[i], { adres: d.adres, sonra: d.sonra, metin: d.metin, tema: d.tema, boyut: d.boyut, dil: d.dil, yontem: d.yontem });
    }
  }

  var dis = { dugme: dugme, basla: basla, surum: SURUM };
  if (typeof module === 'object' && module.exports) {
    module.exports = { _ic: { metinSec: metinSec, hataMetni: hataMetni, ucAdresi: ucAdresi, sonraAdresi: sonraAdresi, dilSec: dilSec, akis: akis, METINLER: METINLER, PORTLAR: PORTLAR } };
  } else if (kok && kok.document) {
    kok.ANDGiris = dis;
    if (kok.document.readyState === 'loading') kok.document.addEventListener('DOMContentLoaded', otomatik);
    else otomatik();
  }
})(typeof window !== 'undefined' ? window : this);
