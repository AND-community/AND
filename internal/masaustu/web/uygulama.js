// AND masaüstü arayüzü.
//
// Güvenlik: ağdan gelen hiçbir metin HTML olarak yorumlanmaz. Bütün öğeler
// el() ile kurulur; metinler her zaman metin düğümü (textContent) olur.
// Metni HTML olarak işleyen DOM özellikleri hiç kullanılmaz (bkz.
// TestArayuzHTMLYorumlamaz). Simgeler bu dosyadaki sabit SVG yollarıdır.
//
// Metinler Türkçe kaynak metinlerdir; t() onları sunucunun gönderdiği etkin
// dildeki çevirileriyle değiştirir (bkz. internal/masaustu/metinler.go).

"use strict";

(() => {
  const hareket = window._ANDHareket; // hareket.js

  // ── Temel yardımcılar ─────────────────────────────────────────────────

  let M = {};
  let DIL = "tr";
  const t = (s) => M[s] || s;
  // tb, küçük harfle başlayan bir kaynak metni (terminal arayüzünün kısayol
  // metinleri) çevirir ve ilk harfini etkin dilin kurallarıyla büyütür.
  const tb = (s) => {
    const c = t(s);
    return c.charAt(0).toLocaleUpperCase(DIL) + c.slice(1);
  };
  // K, çizilirken çevrilecek bir metni işaretler (metinler.go onu da toplar).
  const K = (s) => s;
  const tf = (s, ...a) => {
    let i = 0;
    return t(s).replace(/%[ds]/g, () => String(a[i++] ?? ""));
  };

  function el(etiket, ozellik, ...cocuklar) {
    const e = document.createElement(etiket);
    if (ozellik) {
      for (const [k, v] of Object.entries(ozellik)) {
        if (v === undefined || v === null || v === false) continue;
        if (k === "class") e.className = v;
        else if (k === "on") for (const [olay, f] of Object.entries(v)) e.addEventListener(olay, f);
        else if (k === "value") e.value = v;
        else if (k === "checked" || k === "disabled") e[k] = !!v;
        else e.setAttribute(k, v === true ? "" : String(v));
      }
    }
    ekle(e, cocuklar);
    return e;
  }

  function ekle(e, cocuklar) {
    for (const c of cocuklar.flat(Infinity)) {
      if (c === null || c === undefined || c === false) continue;
      e.append(c instanceof Node ? c : document.createTextNode(String(c)));
    }
    return e;
  }

  function bosalt(e, ...cocuklar) {
    e.replaceChildren();
    return ekle(e, cocuklar);
  }

  const SVG = "http://www.w3.org/2000/svg";
  const IKONLAR = {
    forum: "M3 6.5A2.5 2.5 0 0 1 5.5 4h9A2.5 2.5 0 0 1 17 6.5v5a2.5 2.5 0 0 1-2.5 2.5H9l-4 3v-3.1a2.5 2.5 0 0 1-2-2.4zM20 9.5v6a2.5 2.5 0 0 1-2 2.45V21l-3.5-3H11",
    sohbet: "M21 12a8.5 8.5 0 0 1-12.4 7.55L4 21l1.45-4.6A8.5 8.5 0 1 1 21 12zM8.5 12h.01M12.5 12h.01M16.5 12h.01",
    eklenti: "M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z",
    ayarlar: "M4 6h9M19 6h1M4 12h3M11 12h9M4 18h11M19 18h1M13 6a3 3 0 1 0 6 0a3 3 0 1 0-6 0M5 12a3 3 0 1 0 6 0a3 3 0 1 0-6 0M13 18a3 3 0 1 0 6 0a3 3 0 1 0-6 0",
    bilgi: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM12 11v5M12 7.5h.01",
    guc: "M12 3v8M6.3 6.3a8 8 0 1 0 11.4 0",
    arti: "M12 5v14M5 12h14",
    gonder: "M4 12L20 4l-6 16-3-7-7-1zM11 13l9-9",
    kopyala: "M9 9h10v10H9zM5 15V5h10",
    ara: "M11 4a7 7 0 1 0 0 14a7 7 0 1 0 0-14zM20 20l-4-4",
    dis: "M14 4h6v6M20 4l-9 9M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5",
    geri: "M15 5l-7 7 7 7",
    kilit: "M6 11h12v9H6zM8.5 11V8a3.5 3.5 0 0 1 7 0v3",
    kure: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18zM3 12h18M12 3c2.5 2.6 3.8 5.6 3.8 9s-1.3 6.4-3.8 9c-2.5-2.6-3.8-5.6-3.8-9S9.5 5.6 12 3z",
    ag: "M10 5a2 2 0 1 0 4 0a2 2 0 1 0-4 0M3 18a2 2 0 1 0 4 0a2 2 0 1 0-4 0M17 18a2 2 0 1 0 4 0a2 2 0 1 0-4 0M11 6.8l-5 9.4M13 6.8l5 9.4M7 18h10",
    profil: "M12 12a4 4 0 1 0 0-8a4 4 0 1 0 0 8zM4 21a8 8 0 0 1 16 0",
    palet: "M12 3a9 9 0 1 0 0 18c1.1 0 1.5-.8 1.5-1.6 0-1.4-1.2-1.4-1.2-2.6 0-.9.7-1.6 1.6-1.6H16a5 5 0 0 0 5-5C21 6.4 17 3 12 3zM7.5 11h.01M10 7.5h.01M15 7.5h.01",
    dil: "M4 5h8M8 3v2M10.5 5c-.8 3.5-3 6.3-6.5 8M6 9c1.2 1.8 3 3.2 5 4M13 21l4-9 4 9M14.5 18h5",
    kalkan: "M12 3l7 3v5c0 4.5-3 8.3-7 10-4-1.7-7-5.5-7-10V6z",
    belge: "M7 3h7l5 5v13H7zM14 3v5h5M10 13h6M10 17h6",
    tamam: "M5 12.5l4.5 4.5L19 7",
    uyari: "M12 4l9 16H3zM12 10v4M12 17h.01",
    kapat: "M6 6l12 12M18 6L6 18",
    asagi: "M6 9l6 6 6-6",
    imza: "M4 17c3-1 4-6 6-6s1 5 3 5 3-3 4-3 1 2 3 2M4 21h16",
    yildiz: "M12 3l2.6 5.6L20.5 9l-4.4 4 1.2 6L12 16.2 6.7 19l1.2-6L3.5 9l5.9-.4z",
    muhur: "M12 3l2.2 1.6 2.7-.2.9 2.6 2.2 1.6-.9 2.6.9 2.6-2.2 1.6-.9 2.6-2.7-.2L12 21l-2.2-1.6-2.7.2-.9-2.6-2.2-1.6.9-2.6-.9-2.6 2.2-1.6.9-2.6 2.7.2zM9 12l2 2 4-4",
    kod: "M8 8l-4 4 4 4M16 8l4 4-4 4M14 5l-4 14",
    yanitla: "M9 7l-5 5 5 5M4 12h10a6 6 0 0 1 6 6v1",
    yenile: "M20 12a8 8 0 1 1-2.34-5.66M20 4v5h-5",
    zil: "M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9M13.73 21a2 2 0 0 1-3.46 0",
    sessiz: "M13.73 21a2 2 0 0 1-3.46 0M18.63 13A17.9 17.9 0 0 1 18 8M6.26 6.26A5.86 5.86 0 0 0 6 8c0 7-3 9-3 9h14M18 8a6 6 0 0 0-9.33-5M3 3l18 18",
    ses: "M11 5L6 9H2v6h4l5 4V5zM15.54 8.46a5 5 0 0 1 0 7.07M19.07 4.93a10 10 0 0 1 0 14.14",
    sesKapali: "M11 5L6 9H2v6h4l5 4V5zM23 9l-6 6M17 9l6 6",
    okunmadi: "M12 7a5 5 0 1 0 0 10a5 5 0 1 0 0-10z",
    goz: "M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z",
    gozKapali: "M17.94 17.94A10.1 10.1 0 0 1 12 19c-6.5 0-10-7-10-7a18.5 18.5 0 0 1 5.06-5.94M9.9 4.24A9.1 9.1 0 0 1 12 5c6.5 0 10 7 10 7a18.5 18.5 0 0 1-2.16 3.19M14.12 14.12a3 3 0 1 1-4.24-4.24M3 3l18 18",
    masaustu: "M3 5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5zM8 21h8M12 17v4",
    indir: "M12 4v11M7 10l5 5 5-5M5 20h14",
  };

  function svgEl(etiket, ozellik, ...cocuklar) {
    const e = document.createElementNS(SVG, etiket);
    for (const [k, v] of Object.entries(ozellik || {})) e.setAttribute(k, String(v));
    for (const c of cocuklar.flat()) if (c) e.append(c);
    return e;
  }

  // agHaritasi, giriş ekranının tek gösterişli öğesidir: AND ağının bir
  // metro hattı şeması gibi çizimi. Sen bir duraksın, eşler öteki duraklar;
  // hatlar açılışta bir kez çizilir (hareket azaltılmışsa çizili gelir).
  const HATLAR = [
    "M30 300H150L230 220H390L470 140V60",
    "M230 40V330",
    "M60 110H330L410 190H490",
  ];
  const DURAKLAR = [[30, 300], [150, 300], [310, 220], [470, 60], [230, 40], [230, 330], [60, 110], [140, 110], [330, 110], [490, 190]];
  const AKTARMALAR = [[230, 110], [420, 190]];
  function agHaritasi() {
    return svgEl("svg", { class: "ag-haritasi", viewBox: "0 0 520 360", "aria-hidden": "true" },
      HATLAR.map((d, i) => svgEl("path", { class: "hat hat-" + (i + 1), d, pathLength: 1 })),
      DURAKLAR.map(([x, y]) => svgEl("circle", { class: "durak", cx: x, cy: y, r: 6 })),
      AKTARMALAR.map(([x, y]) => svgEl("circle", { class: "durak aktarma", cx: x, cy: y, r: 9 })),
      HATLAR.map((d) => svgEl("path", { class: "paket", d, pathLength: 1 })),
      svgEl("circle", { class: "dalga", cx: 230, cy: 220, r: 12 }),
      svgEl("circle", { class: "sen", cx: 230, cy: 220, r: 12 }));
  }

  function ikon(ad, sinif) {
    const s = document.createElementNS(SVG, "svg");
    s.setAttribute("viewBox", "0 0 24 24");
    s.setAttribute("fill", "none");
    s.setAttribute("stroke", "currentColor");
    s.setAttribute("stroke-width", "1.8");
    s.setAttribute("stroke-linecap", "round");
    s.setAttribute("stroke-linejoin", "round");
    s.setAttribute("aria-hidden", "true");
    if (sinif) s.setAttribute("class", sinif);
    const p = document.createElementNS(SVG, "path");
    p.setAttribute("d", IKONLAR[ad] || "");
    s.append(p);
    return s;
  }

  async function api(yol, govde) {
    const ayar = govde === undefined
      ? { method: "GET", credentials: "same-origin" }
      : { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-AND": "1" }, body: JSON.stringify(govde) };
    let r;
    try {
      r = await fetch(yol, ayar);
    } catch {
      throw new Error(t("AND'a ulaşılamıyor."));
    }
    let veri = null;
    try { veri = await r.json(); } catch { /* boş yanıt */ }
    if (!r.ok) {
      const e = new Error((veri && veri.hata) || t("Bir şeyler ters gitti."));
      e.durum = r.status;
      e.bekle = (veri && veri.bekle) || 0; // yanlış şifre bekletmesi (saniye)
      throw e;
    }
    return veri;
  }

  // ── Bildirimler ve pencereler ─────────────────────────────────────────

  function bildir(metin, tur = "bilgi") {
    if (!metin) return;
    const kutu = document.getElementById("bildirimler");
    const b = el("div", { class: "bildirim " + tur }, ikon(tur === "iyi" ? "tamam" : tur === "hata" ? "uyari" : "bilgi"), el("div", null, metin));
    hareket.diz(kutu, () => kutu.append(b));
    setTimeout(() => hareket.bildirimKaldir(b), tur === "hata" ? 7000 : 4000);
  }

  function bildirimAvatari(kayit) {
    const tur = kayit.tur || "bilgi";
    const kaynak = kayit.kaynak || "and";
    const noktaSinif = tur === "hata" ? "hata" : tur === "uyari" ? "uyari" : "iyi";
    const ic = kaynak === "and"
      ? el("img", { class: "bildirim-avatar-logo", src: "logo.png", alt: "" })
      : avatar(kayit.baslik || kayit.kaynakEtiket || kaynak, kayit.grup || kayit.baslik || kaynak, "orta");
    return el("div", { class: "bildirim-avatar" },
      ic,
      el("span", { class: "bildirim-durum " + noktaSinif }),
      kayit.sayac > 1 ? el("span", { class: "bildirim-avatar-sayac" }, String(kayit.sayac > 99 ? "99+" : kayit.sayac)) : null);
  }

  let sonSesZamani = 0;
  function bildirimSesiCal(tur) {
    try {
      const ay = (D && D.bildirimler && D.bildirimler.ayarlar) || {};
      if (ay.sesKapali || ay.rahatsizEtme) return;
      const simdi = Date.now();
      if (simdi - sonSesZamani < 1500) return;
      sonSesZamani = simdi;
      const AudioCtx = window.AudioContext || window.webkitAudioContext;
      if (!AudioCtx) return;
      const ctx = new AudioCtx();
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = "sine";
      osc.frequency.value = tur === "hata" ? 392 : tur === "uyari" ? 523.25 : 659.25;
      gain.gain.setValueAtTime(0.0001, ctx.currentTime);
      gain.gain.exponentialRampToValueAtTime(0.055, ctx.currentTime + 0.02);
      gain.gain.exponentialRampToValueAtTime(0.0001, ctx.currentTime + 0.18);
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start();
      osc.stop(ctx.currentTime + 0.2);
      osc.onended = () => { ctx.close().catch(() => {}); };
    } catch { /* ses çalınamazsa sessizce atla */ }
  }

  function bildirimGoster(kayit) {
    if (!kayit || !kayit.baslik) return;
    const kutu = document.getElementById("bildirimler");
    const tur = kayit.tur || "bilgi";
    const sureMs = tur === "hata" ? 7000 : 5000;
    bildirimSesiCal(tur);

    const anahtar = kayit.grup ? ((kayit.kaynak || "and") + ":" + kayit.grup) : (kayit.id || "");
    const mevcutlar = Array.from(kutu.querySelectorAll(".bildirim.discord:not(.cikiyor)"));
    // Aynı konunun eski bildirimi yerini yenisine bırakır; en çok üç bildirim durur.
    const yenilenen = anahtar ? mevcutlar.filter((x) => x.dataset.anahtar === anahtar) : [];
    const duran = mevcutlar.filter((x) => !yenilenen.includes(x));
    for (const enEski of duran.slice(0, Math.max(0, duran.length - 2))) hareket.bildirimKaldir(enEski);

    let zamanlayici = null;
    let kalan = sureMs;
    let baslangic = 0;
    const kaldir = () => {
      if (zamanlayici) { clearTimeout(zamanlayici); zamanlayici = null; }
      kalan = 0;
      hareket.bildirimKaldir(b);
    };
    const baslat = () => {
      if (zamanlayici || kalan <= 0) return;
      baslangic = Date.now();
      zamanlayici = setTimeout(kaldir, kalan);
    };
    const duraklat = () => {
      if (!zamanlayici) return;
      clearTimeout(zamanlayici);
      zamanlayici = null;
      kalan = Math.max(250, kalan - (Date.now() - baslangic));
    };

    const okunduBtn = kayit.id ? el("button", {
      class: "ikon-dugme bildirim-kapat",
      title: t("Okundu işaretle"),
      "aria-label": t("Okundu işaretle"),
      on: {
        click: (e) => {
          e.stopPropagation();
          api("/api/bildirim/okundu", { id: kayit.id, okundu: true }).then((r) => {
            if (r && typeof r.okunmamis === "number") {
              D.bildirimler.okunmamis = r.okunmamis;
              gezinmeCiz();
            }
          }).catch(() => {});
          kaldir();
        },
      },
    }, ikon("tamam")) : null;

    const kapatBtn = el("button", {
      class: "ikon-dugme bildirim-kapat",
      title: t("Kapat"),
      "aria-label": t("Kapat"),
      on: { click: (e) => { e.stopPropagation(); kaldir(); } },
    }, ikon("kapat"));

    const ilerleme = el("span", { class: "bildirim-ilerleme" });
    ilerleme.style.animationDuration = sureMs + "ms"; // CSP satır içi style özniteliğine izin vermez
    const b = el("div", {
      class: "bildirim discord tiklanabilir " + tur,
      role: "button",
      tabindex: "0",
      "data-anahtar": anahtar,
      on: {
        click: () => { kaldir(); AND.fn.bildirimAc(kayit); },
        keydown: (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); kaldir(); AND.fn.bildirimAc(kayit); } },
        mouseenter: duraklat,
        mouseleave: baslat,
        focusin: duraklat,
        focusout: baslat,
      },
    },
      bildirimAvatari(kayit),
      el("div", { class: "bildirim-ic" },
        el("div", { class: "bildirim-ust" },
          el("span", { class: "bildirim-baslik" }, kayit.baslik),
          el("span", { class: "bildirim-kaynak" }, kayit.kaynakEtiket || kayit.kaynak || "AND"),
          el("span", { class: "bosluk" }),
          okunduBtn,
          kapatBtn),
        kayit.metin ? el("div", { class: "bildirim-metin" }, kayit.metin) : null),
      ilerleme);
    hareket.diz(kutu, () => {
      for (const eski of yenilenen) eski.remove();
      kutu.append(b);
    });
    baslat();
  }

  // odak verilirse açılışta o öğe odaklanır; yoksa ilk girdi ya da birincil düğme.
  function pencereAc({ baslik, govde, dugmeler, genis, kapanabilir = true, kapaninca, odak }) {
    const katman = document.getElementById("katman");
    const onceki = document.activeElement;
    let kapandi = false;
    const kapat = () => {
      if (kapandi) return;
      kapandi = true;
      hareket.pencereKapat(perde);
      document.removeEventListener("keydown", tus);
      if (onceki && onceki.focus) onceki.focus();
      if (kapaninca) kapaninca();
    };
    const tus = (e) => {
      if (e.key === "Escape" && kapanabilir && katman.lastElementChild === perde) {
        e.preventDefault();
        e.stopImmediatePropagation();
        kapat();
      }
    };
    const pencere = el("div", { class: "pencere" + (genis ? " genis" : ""), role: "dialog", "aria-modal": "true", "aria-label": baslik },
      el("div", { class: "pencere-ust" }, el("h2", null, baslik),
        kapanabilir ? el("button", { class: "ikon-dugme", "aria-label": t("Kapat"), on: { click: kapat } }, ikon("kapat")) : null),
      el("div", { class: "pencere-govde" }, govde),
      dugmeler && dugmeler.length ? el("div", { class: "pencere-alt" }, dugmeler) : null);
    const perde = el("div", { class: "perde", on: { mousedown: (e) => { if (e.target === perde && kapanabilir) kapat(); } } }, pencere);
    katman.append(perde);
    document.addEventListener("keydown", tus);
    setTimeout(() => {
      const ilk = odak || pencere.querySelector("input, textarea, select, .pencere-alt .birincil");
      if (ilk) ilk.focus();
    }, 0);
    return kapat;
  }

  function onayla(baslik, govde, tamamMetni, tehlike) {
    return new Promise((coz) => {
      let sonuc = false;
      const kapat = pencereAc({
        baslik,
        govde: el("div", { class: "paragraf soluk" }, govde),
        dugmeler: [
          el("button", { class: "dugme", on: { click: () => kapat() } }, tb("vazgeç")),
          el("button", { class: "dugme " + (tehlike ? "tehlike" : "birincil"), on: { click: () => { sonuc = true; kapat(); } } }, tamamMetni),
        ],
        kapaninca: () => coz(sonuc),
      });
    });
  }

  async function kopyala(metin) {
    try {
      if (window.AndKopru && typeof window.AndKopru.kopyala === "function" && window.AndKopru.kopyala(String(metin))) {
        bildir(t("Panoya kopyalandı."), "iyi");
        return;
      }
      if (navigator.clipboard && navigator.clipboard.writeText) {
        await navigator.clipboard.writeText(metin);
        bildir(t("Panoya kopyalandı."), "iyi");
        return;
      }
      throw new Error("clipboard");
    } catch {
      try {
        const alan = el("textarea", { readonly: "" });
        alan.value = String(metin);
        alan.style.cssText = "position:fixed;left:-9999px;top:0;opacity:0";
        document.body.append(alan);
        alan.select();
        const ok = document.execCommand("copy");
        alan.remove();
        if (ok) {
          bildir(t("Panoya kopyalandı."), "iyi");
          return;
        }
      } catch { /* başarısız */ }
      bildir(t("Panoya kopyalanamadı."), "hata");
    }
  }

  // ── Zaman ─────────────────────────────────────────────────────────────

  function neZaman(iso) {
    const d = new Date(iso);
    if (isNaN(d)) return "";
    const fark = (d.getTime() - Date.now()) / 1000;
    const rtf = new Intl.RelativeTimeFormat(DIL, { numeric: "auto" });
    const mutlak = Math.abs(fark);
    if (mutlak < 45) return rtf.format(0, "second");
    if (mutlak < 3600) return rtf.format(Math.round(fark / 60), "minute");
    if (mutlak < 86400) return rtf.format(Math.round(fark / 3600), "hour");
    if (mutlak < 7 * 86400) return rtf.format(Math.round(fark / 86400), "day");
    return d.toLocaleDateString(DIL, { day: "numeric", month: "short", year: d.getFullYear() === new Date().getFullYear() ? undefined : "numeric" });
  }
  const tamZaman = (iso) => new Date(iso).toLocaleString(DIL, { dateStyle: "long", timeStyle: "short" });
  const saat = (iso) => new Date(iso).toLocaleTimeString(DIL, { hour: "2-digit", minute: "2-digit" });
  const gun = (iso) => new Date(iso).toLocaleDateString(DIL, { weekday: "long", day: "numeric", month: "long" });

  function zamanEtiketi(iso, sinif) {
    return el("time", { class: sinif, datetime: iso, title: tamZaman(iso), "data-zaman": iso }, neZaman(iso));
  }
  setInterval(() => {
    for (const z of document.querySelectorAll("[data-zaman]")) z.textContent = neZaman(z.getAttribute("data-zaman"));
  }, 30000);

  // ── İçerik ────────────────────────────────────────────────────────────

  const RENKLER = ["#3b429f", "#5b3ea8", "#9d2c68", "#b34b1e", "#167a72", "#14689c", "#1e7a46", "#966f14", "#a82d43", "#2b5c8f"];
  function avatar(ad, anahtar, boyut) {
    let h = 0;
    for (const c of ((anahtar || "").slice(0, 8) || ad || "?")) h = (h * 31 + c.codePointAt(0)) >>> 0;
    const harf = [...(ad || "?").trim()][0] || "?";
    const a = el("div", { class: "avatar" + (boyut ? " " + boyut : ""), "aria-hidden": "true" }, harf);
    a.style.setProperty("background", RENKLER[h % RENKLER.length]);
    return a;
  }

  const BAGLANTI = /\bhttps?:\/\/[^\s<>"'`]+[^\s<>"'`.,;:!?)\]]/g;
  function metinDugumleri(metin) {
    const parcalar = [];
    let son = 0;
    BAGLANTI.lastIndex = 0;
    for (const m of metin.matchAll(BAGLANTI)) {
      if (m.index > son) parcalar.push(metin.slice(son, m.index));
      const u = m[0];
      parcalar.push(el("a", {
        href: u, target: "_blank", rel: "noopener noreferrer",
        on: { click: (e) => { e.preventDefault(); disariAc(u); } },
      }, u));
      if (/^https:\/\//i.test(u) && /\.and$/i.test(u.split(/[?#]/)[0])) {
        parcalar.push(" ");
        parcalar.push(el("button", {
          type: "button",
          class: "and-forum-dugme",
          title: t("İncele (.and)"),
          on: {
            click: async (ev) => {
              const btn = ev.currentTarget;
              if (btn.disabled) return;
              btn.disabled = true;
              try {
                const j = await api("/api/eklenti/paket/adres", { adres: u });
                if (j && j.paket && AND.fn.eklentiPaketDiyalogu) AND.fn.eklentiPaketDiyalogu(j.paket);
              } catch (err) {
                bildir(err.message, "hata");
              } finally {
                btn.disabled = false;
              }
            },
          },
        }, t("İncele (.and)")));
      }
      son = m.index + u.length;
    }
    if (son < metin.length) parcalar.push(metin.slice(son));
    return parcalar;
  }

  async function disariAc(adres) {
    const govde = [el("p", { class: "paragraf" }, t("Bu bağlantı varsayılan tarayıcında açılsın mı?")),
      el("div", { class: "kimlik-ozeti es-aralikli" }, adres)];
    if (await onayla(t("Bağlantıyı aç"), govde, tb("aç"))) {
      if (window.AndKopru && typeof window.AndKopru.disariAc === "function" && window.AndKopru.disariAc(adres)) return;
      try { await api("/api/disari", { adres }); } catch (e) { bildir(e.message, "hata"); }
    }
  }

  function govdeCiz(parcalar) {
    return (parcalar || []).map((p) => {
      if (!p.kod) return el("div", { class: "metin" }, metinDugumleri(p.metin.replace(/^\n+|\n+$/g, "")));
      return el("div", { class: "kod-blogu" },
        el("div", { class: "kod-ust" }, el("span", null, p.dil || t("kod")),
          el("button", { class: "ikon-dugme", title: t("Kopyala"), "aria-label": t("Kopyala"), on: { click: () => kopyala(p.metin) } }, ikon("kopyala"))),
        el("pre", null, el("code", null, p.metin)));
    });
  }

  // yazarSatiri: ad (genel anahtarın kısası üzerine gelince), rol, zaman ve
  // imza mührü. AND, ağdan gelen her konu ve yanıtın imzasını saklamadan önce
  // doğrular; mühür bunu söyler.
  function yazarSatiri(o, ek, muhursuz) {
    const adEtiketi = o.yazarAnahtar
      ? el("button", {
        type: "button",
        class: "yazar-dugme ad" + (o.kendi ? " kendi" : ""),
        title: o.yazarKisa ? t("Genel anahtar") + ": " + o.yazarKisa : undefined,
        on: { click: () => AND.fn.yazarProfiliniGoster(o.yazarAnahtar, o.yazar) },
      }, o.yazar || t("adsız"))
      : el("span", { class: "ad" + (o.kendi ? " kendi" : ""), title: o.yazarKisa ? t("Genel anahtar") + ": " + o.yazarKisa : undefined }, o.yazar || t("adsız"));
    return el("div", { class: "yazar-satiri" },
      adEtiketi,
      o.rol ? el("span", { class: "rozet rol" }, o.rol) : null,
      zamanEtiketi(o.zaman, "zaman"),
      muhursuz ? null : el("span", { class: "imza", title: t("Her konu ve mesaj Ed25519 ile imzalanır") }, ikon("muhur")),
      ek);
  }

  // ── Durum ─────────────────────────────────────────────────────────────

  const D = {
    asama: "",
    surum: "",
    diller: [],
    oturum: null,
    durum: {},
    gorunum: "forum",
    forum: {
      kategori: "", secili: null, veri: null, konu: null, arama: "",
      taslaklar: (() => {
        try { return JSON.parse(localStorage.getItem("and.yanitTaslaklari") || "{}") || {}; }
        catch { return {}; }
      })(),
      konuTaslaklari: (() => {
        try { return JSON.parse(localStorage.getItem("and.konuTaslaklari") || "{}") || {}; }
        catch { return {}; }
      })(),
    },
    bildirimler: { liste: [], okunmamis: 0, ayarlar: {}, kaynaklar: [], filtre: "tumu", kaynak: "", ara: "", yuklendi: false },
    ayarSekmesi: "profil",
    hakkindaSekmesi: "genel",
    eklentiAd: "",
    kapaliMenuler: (() => {
      try { return JSON.parse(localStorage.getItem("and.kapaliMenuler") || "{}") || {}; }
      catch { return {}; }
    })(),
    kurallarGerekli: false,
  };
  function kapaliMenuleriKaydet() {
    try { localStorage.setItem("and.kapaliMenuler", JSON.stringify(D.kapaliMenuler)); } catch {}
  }
  const kok = () => document.getElementById("kok");

  let sonTema = "";

  // temaDegistir, açık arayüzde seçilen temaya geçer. Aynı tema hem isteğin
  // yanıtıyla hem canlı olayla gelir; ikincisi yeni bir geçiş başlatmaz.
  function temaDegistir(tema) {
    if (!tema || JSON.stringify(tema) === sonTema) return;
    sonTema = JSON.stringify(tema);
    hareket.temaGecisi(() => {
      temaUygula(tema);
      AND.fn.temaSecildi(tema);
    });
  }

  function temaUygula(tema) {
    if (!tema) return;
    sonTema = JSON.stringify(tema);
    const r = document.documentElement.style;
    r.setProperty("--vurgu", tema.vurgu);
    r.setProperty("--vurgu-2", tema.secimZemin);
    r.setProperty("--secim-yazi", tema.secimYazi);
    r.setProperty("--isim", tema.isim);
    r.setProperty("--rozet", tema.rozet);
    r.setProperty("--vurgu-yazi", tema.vurguYazi || "#ffffff");
    r.setProperty("--ton", tema.ton);
    document.querySelector('meta[name="theme-color"]').content = tema.zemin;
    if (AND.fn.terminalTemalariniGuncelle) AND.fn.terminalTemalariniGuncelle();
    if (AND.fn.webUITemalariniGuncelle) AND.fn.webUITemalariniGuncelle();
  }

  function metinleriUygula(veri) {
    M = veri.metinler || {};
    DIL = veri.dil || "tr";
    document.documentElement.lang = DIL;
    // Eklentilerin web sayfaları dili tema mesajıyla alır (AND.lang, AND.onLang).
    if (AND.fn.webUITemalariniGuncelle) AND.fn.webUITemalariniGuncelle();
  }

  // ── Açılış ────────────────────────────────────────────────────────────

  async function basla() {
    try {
      const b = await api("/api/baslangic");
      metinleriUygula(b);
      temaUygula(b.tema);
      D.asama = b.asama;
      D.baslangicHatasi = b.baslangicHatasi || "";
      D.baslangicAdimi = b.baslangicAdimi || "";
      D.surum = b.surum;
      D.diller = b.diller;
      olaylariDinle();
      if (D.asama === "uygulama") await uygulamayaGec();
      else ciz();
    } catch (e) {
      bosalt(kok(), el("div", { class: "baslatiliyor" }, el("div", null, el("h2", null, t("AND'a ulaşılamıyor.")), el("p", null, e.message))));
    }
  }

  function ciz() {
    switch (D.asama) {
      case "uygulama": return uygulamaCiz();
      case "basliyor": return baslatiliyorCiz(D.baslangicHatasi);
      default: return AND.fn.girisCiz();
    }
  }

  function olaylariDinle() {
    const k = new EventSource("/api/olaylar");
    let koptu = false;
    k.addEventListener("error", () => { koptu = true; });
    k.addEventListener("open", () => {
      if (!koptu) return;
      koptu = false;
      if (D.asama === "uygulama") {
        AND.fn.oturumlariYukle();
        AND.fn.bildirimleriYukle();
        AND.fn.forumYukle().then(() => { if (D.gorunum === "forum") { gezinmeCiz(); AND.fn.konuListesiCiz(); } }).catch(() => {});
      } else if (D.asama === "basliyor") {
        api("/api/baslangic").then((b) => {
          if (b.asama === "uygulama") uygulamayaGec();
        }).catch(() => {});
      }
    });
    k.addEventListener("hazir", () => { if (D.asama !== "uygulama") uygulamayaGec(); });
    k.addEventListener("baslangic-hata", (e) => { D.baslangicHatasi = JSON.parse(e.data); if (D.asama === "basliyor") baslatiliyorCiz(D.baslangicHatasi); });
    k.addEventListener("baslangic-adim", (e) => { D.baslangicAdimi = JSON.parse(e.data); const a = document.getElementById("baslatiliyor-adim"); if (a) a.textContent = D.baslangicAdimi; });
    k.addEventListener("durum", (e) => { D.durum = JSON.parse(e.data); durumuGuncelle(); });
    k.addEventListener("guncelleme", (e) => {
      const g = JSON.parse(e.data);
      D.guncellemeDurumu = g;
      if (D.durum) D.durum.guncellemeDurumu = g;
      if (D.guncellemeIstendi && g.mobil && g.asama === "yuklenebilir" && g.apkYolu) {
        D.guncellemeIstendi = false;
        if (window.AndKopru && typeof window.AndKopru.apkYukle === "function") window.AndKopru.apkYukle(g.apkYolu);
      }
      durumuGuncelle();
      if (D.gorunum === "ayarlar" && D.ayarSekmesi === "sistem") AND.fn.sayfaCiz();
    });
    k.addEventListener("tema", (e) => temaDegistir(JSON.parse(e.data)));
    k.addEventListener("masaustu-ayarlar", () => { if (D.gorunum === "ayarlar" && D.ayarSekmesi === "sistem") AND.fn.sayfaCiz(); });
    k.addEventListener("menu", (e) => {
      if (!D.oturum) return;
      D.oturum.menu = JSON.parse(e.data) || [];
      gezinmeCiz();
      if (D.gorunum === "eklenti" && !AND.fn.eklentiBilgisi(D.eklentiAd)) {
        AND.fn.arayuzuAt(D.eklentiAd);
        git("forum");
      }
    });
    k.addEventListener("forum", (e) => AND.fn.forumOlayi(JSON.parse(e.data)));
    k.addEventListener("bildirim", (e) => AND.fn.bildirimOlayi(JSON.parse(e.data)));
    // Bir web sitesinden "AND ile Giriş" isteği, iptali ya da sonucu.
    k.addEventListener("webgiris", (e) => AND.fn.webGirisOlayi(JSON.parse(e.data)));
    // Bilgisayardan bağla: bu cihazda (hesabı alan) diğer cihazın kararı;
    // Ayarlar › Hesap › Cihaz ekle'de (hesabı veren) istek ve sonuç.
    k.addEventListener("esle", () => { if (D.asama === "esle") AND.fn.esleCiz(); });
    // Kurtarma koduyla geri yüklemede diğer cihaz araması bitti.
    k.addEventListener("geri", (e) => { if (AND.onGeri) AND.onGeri(JSON.parse(e.data)); });
    k.addEventListener("cihaz-ekle", (e) => { if (AND.onCihazEkle) AND.onCihazEkle(JSON.parse(e.data)); });
    // Kurtarma koduyla adsız geri yüklenen kimliğin adı ağdan öğrenildi.
    k.addEventListener("ad", (e) => {
      const ad = JSON.parse(e.data);
      if (!D.oturum) return;
      D.oturum.ad = ad;
      bildir(tf("Görünen adın ağdaki konularından bulundu: %s", ad), "iyi");
      if (D.gorunum === "ayarlar" && D.ayarSekmesi === "hesap") AND.fn.sayfaCiz();
    });
    // Açılışta arka planda başlayan eklentiler (kenar çubuğunda yeşil nokta).
    k.addEventListener("terminaller", () => { if (D.asama === "uygulama") AND.fn.oturumlariYukle(); });
    // Dil değişti ama açık bir eklenti eski dilde kaldı (eski sürüm ya da terminal).
    k.addEventListener("eklenti-dil", (e) => bildir(JSON.parse(e.data), "bilgi"));
    // Çift tıklanan ya da telefondan açılan .and paketi kurulum onayı.
    k.addEventListener("eklenti-paket", (e) => AND.fn.eklentiPaketDiyalogu(JSON.parse(e.data)));
    k.addEventListener("eklenti-paket-hata", (e) => bildir(JSON.parse(e.data), "hata"));
    // Resmi eklenti kurulumunun ilerleyişi (Ayarlar › Eklentiler'deki düğme).
    k.addEventListener("eklenti-kurulum", (e) => AND.fn.resmiKurulumOlayi(JSON.parse(e.data)));
    k.addEventListener("vitrin", () => {
      if (D.gorunum === "ayarlar" && D.ayarSekmesi === "eklentiler" && AND.fn.vitriniYenile) AND.fn.vitriniYenile();
    });
  }

  let uygulamayaGeciyor = false;
  async function uygulamayaGec() {
    if ((D.asama === "uygulama" && D.oturum) || uygulamayaGeciyor) return;
    uygulamayaGeciyor = true;
    clearTimeout(basliyorZamanlayici);
    try {
      D.oturum = await api("/api/oturum");
    } catch (e) {
      uygulamayaGeciyor = false;
      if (e.durum === 503) { D.asama = "basliyor"; ciz(); return; }
      bildir(e.message, "hata");
      return;
    }
    try {
      D.asama = "uygulama";
      D.kurallarGerekli = !D.oturum.kurallarOnayli;
      adrestenOku();
      await AND.fn.oturumlariYukle();
      AND.fn.bildirimleriYukle();
      if (D.gorunum !== "forum") AND.fn.forumYukle().catch(() => {});
      ciz();
      AND.fn.webGirisEsitle();
      api("/api/eklenti/paket/bekleyen").then((r) => {
        if (r && r.paket) AND.fn.eklentiPaketDiyalogu(r.paket);
      }).catch(() => {});
      if (window.AndKopru && typeof window.AndKopru.hazir === "function") {
        window.AndKopru.hazir();
      }
    } finally {
      uygulamayaGeciyor = false;
    }
  }


  let basliyorZamanlayici = null;
  function baslatiliyorCiz(hataMetni) {
    clearTimeout(basliyorZamanlayici);
    if (hataMetni) {
      bosalt(kok(), el("div", { class: "baslatiliyor" },
        el("div", { class: "kart" },
          el("h2", null, t("AND başlatılamadı")),
          el("div", { class: "hata-kutusu" }, ikon("uyari"), el("div", null, hataMetni)),
          el("button", { class: "dugme birincil genis", type: "button", on: { click: () => location.reload() } }, t("Yeniden dene")))));
      return;
    }
    // Bekleme ekranı açıksa yalnızca adımı yenilenir: dönen gösterge her
    // sorguda baştan başlamaz.
    const adim = document.getElementById("baslatiliyor-adim");
    if (adim) adim.textContent = D.baslangicAdimi || "";
    else {
      bosalt(kok(), el("div", { class: "baslatiliyor" },
        el("div", null,
          el("div", { class: "donen" }),
          el("p", null, t("AND başlatılıyor…")),
          el("p", { id: "baslatiliyor-adim", class: "baslatiliyor-adim" }, D.baslangicAdimi || ""))));
    }
    // Canlı olay kaçırılırsa diye arada bir sorulur.
    basliyorZamanlayici = setTimeout(async () => {
      if (D.asama !== "basliyor") return;
      try {
        const b = await api("/api/baslangic");
        if (D.asama !== "basliyor") return;
        if (b.baslangicAdimi) D.baslangicAdimi = b.baslangicAdimi;
        if (b.asama === "uygulama") { uygulamayaGec(); return; }
        if (b.baslangicHatasi) { D.baslangicHatasi = b.baslangicHatasi; baslatiliyorCiz(b.baslangicHatasi); return; }
      } catch { /* yeniden denenir */ }
      if (D.asama === "basliyor") baslatiliyorCiz();
    }, 1500);
  }

  // ── Uygulama iskeleti ─────────────────────────────────────────────────

  let durumAlani = null;
  let seritAlani = null;
  let gorunumAlani = null;
  let gezinmeAlani = null;
  let mobilAltAlani = null;
  let uygulamaAlani = null;

  function mobilMenuAyarla(acik) {
    if (!uygulamaAlani) return;
    uygulamaAlani.classList.toggle("mobil-menu-acik", !!acik);
  }

  function mobilAltCiz() {
    if (!mobilAltAlani) return;
    const oge = (etkin, ikonAd, etiket, sayac, is) => el("button", {
      class: "mobil-sekme" + (etkin ? " etkin" : ""),
      type: "button",
      "aria-current": etkin ? "page" : undefined,
      on: { click: () => { mobilMenuAyarla(false); is(); } },
    },
      el("span", { class: "mobil-sekme-ikon" }, ikon(ikonAd), sayac ? el("b", { class: "mobil-rozet" }, String(sayac)) : null),
      el("span", { class: "mobil-sekme-ad" }, etiket));
    const menuAcik = uygulamaAlani && uygulamaAlani.classList.contains("mobil-menu-acik");
    const etkinSekme = () => [...mobilAltAlani.children].findIndex((b) => b.classList.contains("etkin"));
    const onceki = etkinSekme();
    bosalt(mobilAltAlani,
      oge(D.gorunum === "forum", "forum", t("Forum"), null, () => { D.forum.secili = null; git("forum"); }),
      oge(D.gorunum === "bildirimler", "zil", t("Bildirimler"), D.bildirimler.okunmamis > 99 ? "99+" : (D.bildirimler.okunmamis || null), () => git("bildirimler")),
      oge(D.gorunum === "ayarlar", "ayarlar", t("Ayarlar"), null, () => git("ayarlar")),
      el("button", {
        class: "mobil-sekme" + (menuAcik || D.gorunum === "eklenti" ? " etkin" : ""),
        type: "button",
        "aria-label": t("Gezinme"),
        "aria-expanded": String(!!menuAcik),
        on: { click: () => { mobilMenuAyarla(!menuAcik); mobilAltCiz(); } },
      },
        el("span", { class: "mobil-sekme-ikon" }, ikon("eklenti")),
        el("span", { class: "mobil-sekme-ad" }, t("Eklentiler"))));
    const simdiki = etkinSekme();
    if (onceki >= 0 && simdiki >= 0 && simdiki !== onceki && hareket.telefonMu()) {
      hareket.hapAc(mobilAltAlani.children[simdiki].querySelector(".mobil-sekme-ikon"));
    }
  }

  function uygulamaCiz() {
    durumAlani = el("footer", { class: "durum-cubugu", role: "status" });
    seritAlani = el("div");
    gorunumAlani = el("div", { class: "gorunum" });
    gezinmeAlani = el("nav", { class: "gezinme", "aria-label": t("Gezinme") });
    mobilAltAlani = el("nav", { class: "mobil-alt", "aria-label": t("Gezinme") });
    const o = D.oturum;
    const profileGit = () => { mobilMenuAyarla(false); D.ayarSekmesi = "profil"; git("ayarlar"); };
    uygulamaAlani = el("div", { class: "uygulama" },
      el("div", { class: "mobil-perde", on: { click: () => { mobilMenuAyarla(false); mobilAltCiz(); } } }),
      el("aside", { class: "kenar" },
        el("div", { class: "marka" }, el("img", { class: "logo", src: "logo.png", alt: "" }), el("span", { class: "marka-ad" }, "AND"),
          (o.surum || D.surum) ? el("span", { class: "marka-surum" }, o.surum || D.surum) : null),
        el("button", { class: "arama-dugmesi", on: { click: () => { mobilMenuAyarla(false); mobilAltCiz(); hizliErisim(); } } },
          ikon("ara"), el("span", null, t("Ara ya da git…")), el("kbd", null, "Ctrl K")),
        gezinmeAlani,
        el("div", { class: "kullanici-karti" },
          el("button", { class: "kullanici", title: t("Profil"), on: { click: profileGit } },
            avatar(o.ad, o.anahtar, "kucuk"),
            el("span", { class: "bilgi" }, el("span", { class: "ad" }, o.ad || t("adsız")), el("span", { class: "rol" }, o.rol || t("Profil")))),
          el("button", { class: "ikon-dugme", title: t("Çıkış"), "aria-label": t("Çıkış"), on: { click: cikis } }, ikon("guc")))),
      el("main", { class: "ana" }, seritAlani, gorunumAlani, durumAlani, mobilAltAlani));
    bosalt(kok(), uygulamaAlani);
    cizilenSira = null;
    gezinmeCiz();
    durumuGuncelle();
    gorunumCiz();
    if (D.kurallarGerekli) kurallarCiz();
  }

  // bolumle, kategorisine göre dizili eklentileri ardışık bölümlere ayırır.
  function bolumle(liste) {
    const gruplar = [];
    for (const e of liste) {
      const son = gruplar[gruplar.length - 1];
      if (son && son.kategori === e.kategori) son.ogeler.push(e);
      else gruplar.push({ kategori: e.kategori, ogeler: [e] });
    }
    return gruplar;
  }

  // kategoriIkonu, bir eklenti kategorisinin simgesidir.
  function kategoriIkonu(kod) {
    return { communication: "sohbet", content: "belge", moderation: "kalkan", development: "kod", tools: "ayarlar", theme: "palet" }[kod] || "eklenti";
  }

  // menuyuAcKapat, kenar çubuğundaki bir bölümü (forum ya da bir eklenti)
  // açar ya da kapatır; bölüm yerinde açılıp kapanır, oku döner.
  function menuyuAcKapat(ad, satir) {
    const kapandi = !D.kapaliMenuler[ad];
    D.kapaliMenuler[ad] = kapandi;
    kapaliMenuleriKaydet();
    const ciz = () => {
      gezinmeCiz();
      return [...gezinmeAlani.querySelectorAll(".nav-ok")].find((o) => o.getAttribute("data-menu") === ad);
    };
    if (kapandi) {
      hareket.okDondur(satir.querySelector(".nav-ok"), true);
      hareket.bolumKapat(satir.nextElementSibling, () => { const ok = ciz(); if (ok) ok.focus({ preventScroll: true }); });
      return;
    }
    const ok = ciz();
    if (!ok) return;
    ok.focus({ preventScroll: true });
    hareket.okDondur(ok, false);
    hareket.bolumAc(ok.closest(".nav-satir").nextElementSibling);
  }

  let sonOkunmamis = null;
  function gezinmeCiz() {
    // Düzen henüz kurulmadıysa (ör. sayfa yeniden yüklenirken eklenti
    // oturumları ilk çizimden önce gelirse) kenar çubuğu ciz()'de çizilir.
    if (!gezinmeAlani) return;
    const o = D.oturum;
    const nav = (ad, ikonAd, etiket, sayac) => el("button", {
      class: "nav" + (D.gorunum === ad ? " etkin" : ""), "aria-current": D.gorunum === ad ? "page" : undefined, title: etiket,
      on: { click: () => git(ad) },
    }, ikon(ikonAd), el("span", null, etiket), sayac ? el("b", { class: "sayac" }, String(sayac)) : null);
    // eklentiNavi, bir eklentinin kenar çubuğu girdisi ve (protokol sürüm 2)
    // altındaki menüsüdür.
    const eklentiNavi = (e, ikonAd) => {
      const etkin = D.gorunum === "eklenti" && D.eklentiAd === e.ad;
      const menu = AND.fn.eklentiMenusu(e.ad);
      const calis = AND.fn.eklentiCalisiyor(e.ad)
        ? el("i", { class: "calisiyor", title: t("Çalışıyor"), "aria-label": t("Çalışıyor") }) : null;
      if (!menu.length) {
        return el("button", { class: "nav" + (etkin ? " etkin" : ""), "aria-current": etkin ? "page" : undefined, title: e.etiket, on: { click: () => AND.fn.eklentiGoster(e.ad) } },
          ikon(ikonAd), el("span", null, e.etiket), calis);
      }
      const kapali = !!D.kapaliMenuler[e.ad];
      const satir = el("div", { class: "nav-satir" + (etkin ? " etkin" : "") },
        el("button", {
          class: "nav", "aria-current": etkin ? "page" : undefined, title: e.etiket,
          on: { click: () => AND.fn.eklentiGoster(e.ad) },
        }, ikon(ikonAd), el("span", null, e.etiket), calis),
        el("button", {
          class: "nav-ok" + (kapali ? " kapali" : ""), type: "button", "data-menu": e.ad,
          "aria-expanded": String(!kapali), "aria-label": e.etiket,
          on: { click: () => menuyuAcKapat(e.ad, satir) },
        }, ikon("asagi")));
      if (kapali) return satir;
      const s = AND.A[e.ad];
      return [satir, el("div", { class: "alt-gezinme" }, menu.map((m) => el("button", {
        class: "alt-nav" + (etkin && s.menuSecili === m.id ? " etkin" : ""), title: m.etiket,
        on: { click: () => AND.fn.eklentiMenusuAc(e.ad, m.id) },
      }, el("span", null, m.etiket), m.sayi ? el("span", { class: "sayi" }, String(m.sayi)) : null)))];
    };
    // Forum sisteme gömülüdür: Topluluk'ta konu bulunan kategorileriyle birlikte
    // listelenir. Eklentiler kategorilerine göre ayrı bölümlerde (İletişim, İçerik, Yönetim…).
    const menu = (o && o.menu) || [];
    const kategoriler = D.forum.veri ? D.forum.veri.kategoriler.filter((k) => k.sayi > 0) : [];
    const kategoriAc = (ad) => { D.forum.kategori = ad; D.forum.secili = null; git("forum"); };
    const forumEtkin = D.gorunum === "forum";
    const forumKapali = !!D.kapaliMenuler.forum;
    const forumNavi = () => {
      const anaDugme = el("button", {
        class: "nav" + (forumEtkin && !kategoriler.length ? " etkin" : ""),
        "aria-current": forumEtkin && !D.forum.kategori ? "page" : undefined,
        title: t("Forum"),
        on: { click: () => { D.forum.kategori = ""; D.forum.secili = null; git("forum"); } },
      }, ikon("forum"), el("span", null, t("Forum")));
      if (!kategoriler.length) return anaDugme;
      const satir = el("div", { class: "nav-satir" + (forumEtkin && !D.forum.kategori ? " etkin" : "") },
        anaDugme,
        el("button", {
          class: "nav-ok" + (forumKapali ? " kapali" : ""), type: "button", "data-menu": "forum",
          "aria-expanded": String(!forumKapali), "aria-label": t("Forum"),
          on: { click: () => menuyuAcKapat("forum", satir) },
        }, ikon("asagi")));
      if (forumKapali) return satir;
      return [satir, el("div", { class: "alt-gezinme" }, kategoriler.map((k) => el("button", {
        class: "alt-nav" + (forumEtkin && D.forum.kategori === k.ad ? " etkin" : ""), title: k.etiket,
        on: { click: () => kategoriAc(k.ad) },
      }, el("span", null, k.etiket), el("span", { class: "sayi" }, String(k.sayi)))))];
    };
    bosalt(gezinmeAlani,
      el("div", { class: "grup-basligi" }, t("Topluluk")),
      forumNavi(),
      nav("bildirimler", "zil", t("Bildirimler"), D.bildirimler.okunmamis || null),
      menu.length
        ? bolumle(menu).map((g) => [el("div", { class: "grup-basligi" }, g.kategori), g.ogeler.map((e) => eklentiNavi(e, kategoriIkonu(e.kategoriKodu)))])
        : [el("div", { class: "grup-basligi" }, t("Eklentiler")), el("div", { class: "gezinme-bos" }, t("Etkin eklenti yok"))],
      el("div", { class: "gezinme-alt" },
        nav("ayarlar", "ayarlar", t("Ayarlar")),
        nav("hakkinda", "bilgi", t("AND hakkında"))));
    mobilAltCiz();
    hareket.isaret("kenar", gezinmeAlani, ".nav.etkin, .nav-satir.etkin, .alt-nav.etkin");
    // Yeni bildirim geldiyse zil bir kez çalar (ilk yüklemede değil).
    const okunmamis = D.bildirimler.okunmamis || 0;
    if (sonOkunmamis !== null && okunmamis > sonOkunmamis) {
      const zil = hareket.telefonMu() ? mobilAltAlani.children[1] : gezinmeAlani.querySelector(".nav .sayac").parentElement;
      hareket.cal(zil.querySelector("svg"), zil.querySelector(".sayac, .mobil-rozet"));
    }
    if (D.bildirimler.yuklendi) sonOkunmamis = okunmamis;
  }


  let sonEsler = null;
  function durumuGuncelle() {
    if (!durumAlani) return;
    const d = D.durum || {};
    const esler = d.esler || 0;
    if (sonEsler === 0 && esler > 0) hareket.baglandi();
    sonEsler = esler;
    // Durum çubuğu: ağın durumu, eş sayısı, son senkron ve sürüm.
    const parca = (ozellik, ...c) => el("span", { class: "parca", ...ozellik }, c);
    const nokta = esler === 0 ? "uyari" : d.erisimDurum === "iyi" ? "iyi" : d.erisimDurum === "uyari" ? "uyari" : "";
    bosalt(durumAlani,
      parca({ title: t("Erişilebilirlik") }, esler > 0 ? el("span", { class: "nokta " + nokta }) : hareket.esZaman(el("span", { class: "nokta uyari bekliyor" }), 1600), esler > 0 ? (d.erisim || t("Erişilebilirlik")) : t("ağa bağlanıyor…")),
      esler > 0 ? parca(null, ikon("ag"), tf("Eşler: %d", esler)) : null,
      d.senkron ? parca(null, ikon("yenile"), t("Son senkron"), " ", zamanEtiketi(d.senkron)) : null,
      el("span", { class: "bosluk" }),
      parca(null, "AND " + ((D.oturum && D.oturum.surum) || D.surum)));
    const seritler = [];
    const gd = d.guncellemeDurumu || D.guncellemeDurumu;
    if (gd) D.guncellemeDurumu = gd;
    // Pencereyi kapatmak AND'ı tepsiye gizler, güncellemeyi uygulamaz; yeni
    // sürüme geçmek için tam çıkış gerekir. Düğme bunu tek tıkla yapar.
    if (gd && gd.asama === "hazir") {
      seritler.push(el("div", { class: "serit bilgi" }, ikon("yildiz"), el("span", null, gd.bildirim || d.guncelleme || ""),
        el("button", { class: "dugme birincil kucuk", on: { click: cikis } }, ikon("yenile"), t("Şimdi yeniden başlat"))));
    } else if (gd && gd.mobil && gd.asama === "mevcut") {
      seritler.push(el("div", { class: "serit bilgi" }, ikon("yildiz"), el("span", null, gd.bildirim || tf("Yeni sürüm hazır: %s", gd.yeniSurum || "")),
        el("button", { class: "dugme birincil kucuk", on: { click: mobilGuncellemeUygula } }, ikon("yenile"), t("İndir ve kur"))));
    } else if (gd && gd.mobil && gd.asama === "indiriliyor") {
      seritler.push(el("div", { class: "serit bilgi" }, ikon("yildiz"), el("span", null, t("Güncelleme indiriliyor…"))));
    } else if (gd && gd.mobil && gd.asama === "yuklenebilir" && gd.apkYolu) {
      seritler.push(el("div", { class: "serit bilgi" }, ikon("yildiz"), el("span", null, gd.bildirim || tf("Yeni sürüm hazır: %s", gd.yeniSurum || "")),
        el("button", { class: "dugme birincil kucuk", on: { click: () => mobilApkYukle(gd.apkYolu) } }, ikon("yenile"), t("Şimdi yükle"))));
    } else if (d.guncelleme) {
      seritler.push(el("div", { class: "serit bilgi" }, ikon("yildiz"), el("span", null, d.guncelleme),
        el("button", { class: "dugme birincil kucuk", on: { click: cikis } }, ikon("yenile"), t("Şimdi yeniden başlat"))));
    }
    if (D.oturum && D.oturum.uyari && !D.uyariKapandi) {
      seritler.push(el("div", { class: "serit uyari" }, ikon("uyari"), el("span", null, D.oturum.uyari),
        el("button", { class: "ikon-dugme", "aria-label": t("Kapat"), on: { click: () => { D.uyariKapandi = true; durumuGuncelle(); } } }, ikon("kapat"))));
    }
    bosalt(seritAlani, seritler);
  }

  function git(gorunum) {
    mobilMenuAyarla(false);
    if (!gorunum) gorunum = "forum";
    D.gorunum = gorunum;
    adresiYaz();
    gezinmeCiz();
    gorunumCiz();
  }

  // Açık ekran adreste tutulur (#forum, #forum/<id>, #ayarlar/ag): pencere
  // yenilenince aynı ekran açılır.
  const GORUNUMLER = ["forum", "bildirimler", "ayarlar", "hakkinda", "eklenti"];
  function adresiYaz() {
    const alt = D.gorunum === "forum" ? (D.forum.secili ? "/" + encodeURIComponent(D.forum.secili) : "")
      : D.gorunum === "ayarlar" ? "/" + D.ayarSekmesi
      : D.gorunum === "hakkinda" ? "/" + D.hakkindaSekmesi
      : D.gorunum === "eklenti" ? "/" + encodeURIComponent(D.eklentiAd) : "";
    history.replaceState(null, "", "#" + D.gorunum + alt);
  }
  function adrestenOku() {
    let ham = "";
    try { ham = decodeURIComponent(location.hash.slice(1)); } catch { return; }
    const [g, alt] = ham.split("/");
    if (!GORUNUMLER.includes(g)) return;
    if (g === "eklenti" && !alt) return;
    D.gorunum = g;
    if (g === "forum" && alt) D.forum.secili = alt;
    if (g === "eklenti") D.eklentiAd = alt;
    if (g === "ayarlar" && AND.fn.ayarSekmeleri().some((s) => s[0] === alt)) D.ayarSekmesi = alt;
    if (g === "hakkinda" && HAKKINDA_SEKMELERI.some((s) => s[0] === alt)) D.hakkindaSekmesi = alt;
  }

  // gezinmeSirasi, açık ekranın kenar çubuğundaki (telefonda alt çubuktaki)
  // yeridir: yeni ekran, gidilen yönden gelir.
  function gezinmeSirasi() {
    const sira = { forum: 0, bildirimler: 1, eklenti: 2, ayarlar: 3, hakkinda: 4 }[D.gorunum] || 0;
    if (D.gorunum !== "eklenti") return sira;
    const menu = (D.oturum && D.oturum.menu) || [];
    return sira + (menu.findIndex((e) => e.ad === D.eklentiAd) + 1) / (menu.length + 2);
  }

  let cizilenSira = null;
  function gorunumCiz() {
    if (!D.gorunum) { git("forum"); return; }
    if (D.gorunum !== "ayarlar") if (AND.fn.agZamanlayiciDurdur) AND.fn.agZamanlayiciDurdur();
    AND.fn.arayuzGorunumDegisti();
    const sira = gezinmeSirasi();
    const yon = cizilenSira === null ? 0 : Math.sign(sira - cizilenSira);
    cizilenSira = sira;
    hareket.ekran(gorunumAlani, hareket.telefonMu() ? { x: yon * 22 } : { y: yon * 12 });
    switch (D.gorunum) {
      case "forum": return AND.fn.forumCiz();
      case "bildirimler": return AND.fn.bildirimlerCiz();
      case "ayarlar": return AND.fn.ayarlarCiz();
      case "hakkinda": return hakkindaCiz();
      case "eklenti": return AND.fn.eklentiCiz();
      default: return AND.fn.forumCiz();
    }
  }

  // ustCubuk, her ekranın başındaki araç çubuğudur: simge, başlık, kısa
  // açıklama ve sağda o ekranın işlemleri.
  function ustCubuk(ikonAd, baslik, altBaslik, ...sag) {
    return el("header", { class: "ust-cubuk" },
      ikon(ikonAd, "baslik-ikon"),
      el("div", { class: "baslik-grubu" }, el("h1", null, baslik), altBaslik ? el("span", { class: "alt-baslik" }, altBaslik) : null),
      el("div", { class: "bosluk" }), sag);
  }

  // bosHarita, giriş ekranındaki ağ haritasının küçük bir parçasıdır: iki
  // hat, birkaç durak ve ortada ekranın simgesini taşıyan durak.
  function bosHarita(ikonAd) {
    const harita = svgEl("svg", { class: "bos-harita", viewBox: "0 0 176 64", "aria-hidden": "true" },
      svgEl("path", { class: "hat hat-yan", d: "M4 14H172", pathLength: 1 }),
      svgEl("path", { class: "hat hat-ana", d: "M4 54H40L62 32H172", pathLength: 1 }),
      [[30, 14], [146, 14], [24, 54], [140, 32]].map(([x, y]) => svgEl("circle", { class: "durak", cx: x, cy: y, r: 3.5 })),
      svgEl("circle", { class: "merkez", cx: 92, cy: 32, r: 21 }),
      svgEl("svg", { class: "simge", x: 80, y: 20, width: 24, height: 24, viewBox: "0 0 24 24" }, svgEl("path", { d: IKONLAR[ikonAd] || "" })));
    hareket.haritaCiz(harita, ikonAd);
    return harita;
  }

  function bosDurum(ikonAd, baslik, metin) {
    return el("div", { class: "bos-durum" }, bosHarita(ikonAd), el("h3", null, baslik), metin ? el("p", null, metin) : null);
  }

  function mobilApkYukle(yol) {
    if (!yol) return;
    if (window.AndKopru && typeof window.AndKopru.apkYukle === "function") {
      window.AndKopru.apkYukle(yol);
    }
  }

  async function mobilGuncellemeUygula() {
    D.guncellemeIstendi = true;
    try {
      const gd = await api("/api/guncelleme/uygula", {});
      D.guncellemeDurumu = gd;
      durumuGuncelle();
      if (D.gorunum === "ayarlar" && D.ayarSekmesi === "sistem") AND.fn.sayfaCiz();
    } catch (e) {
      D.guncellemeIstendi = false;
      bildir(e.message, "hata");
    }
  }

  async function cikis() {
    try { await api("/api/kapat", {}); } catch { /* pencere zaten kapanıyor */ }
    if (window.AndKopru && typeof window.AndKopru.kapat === "function") {
      window.AndKopru.kapat();
      return;
    }
    const yazi = el("p", null, t("AND kapanıyor…"));
    bosalt(kok(), el("div", { class: "baslatiliyor" }, el("div", null, el("img", { class: "acilis-logo", src: "logo.png", alt: "" }), yazi)));
    try { window.close(); } catch {}
    setTimeout(() => { yazi.textContent = t("AND kapatıldı. Bu pencereyi kapatabilirsin."); }, 1500);
  }

  // ── Kurallar ──────────────────────────────────────────────────────────

  async function kurallarCiz() {
    let k;
    try { k = await api("/api/kurallar"); } catch (e) { bildir(e.message, "hata"); return; }
    if (k.onayli) { D.kurallarGerekli = false; return; }
    const kabul = el("button", { class: "dugme birincil", disabled: true }, ikon("tamam"), tb("okudum, kabul ediyorum"));
    const ipucu = el("span", { class: "cok-soluk sola" }, t("Kabul etmeden önce metnin sonuna kadar kaydır."));
    const govde = el("div", { class: "pencere-govde" },
      el("p", { class: "paragraf" }, k.giris),
      el("h3", null, t("Gizlilik")), el("ul", { class: "maddeler" }, k.gizlilik.map((m) => el("li", null, m))),
      el("h3", null, t("Topluluk kuralları")), el("ul", { class: "maddeler" }, k.kurallar.map((m) => el("li", null, m))),
      el("p", { class: "paragraf soluk" }, k.not));
    const sonaGeldi = () => {
      if (govde.scrollTop + govde.clientHeight >= govde.scrollHeight - 8) {
        kabul.disabled = false;
        ipucu.classList.add("gizli");
      }
    };
    govde.addEventListener("scroll", sonaGeldi);
    const katman = el("div", { class: "kurallar" },
      el("div", { class: "pencere", role: "dialog", "aria-modal": "true", "aria-label": t("Başlamadan önce") },
        el("div", { class: "pencere-ust" }, el("h2", null, t("Başlamadan önce")), el("span", { class: "rozet kategori" }, tf("kurallar sürüm %d", k.surum))),
        govde,
        el("div", { class: "pencere-alt" }, ipucu,
          el("button", { class: "dugme", on: { click: cikis } }, tb("kabul etmeden çık")), kabul)));
    kabul.addEventListener("click", async () => {
      try {
        await api("/api/kurallar", {});
        D.kurallarGerekli = false;
        hareket.pencereKapat(katman);
      } catch (e) {
        bildir(e.message, "hata");
      }
    });
    for (const eski of document.querySelectorAll(".kurallar")) eski.remove();
    document.body.append(katman);
    setTimeout(sonaGeldi, 50);
  }


  // sekmeler, bir sekme çubuğudur. sec(ad, yon) seçilen sekmeyle birlikte
  // çubuktaki yönü de alır (sağdaki sekme 1, soldaki -1).
  function sekmeler(liste, etkin, sec) {
    let etkinDugme = null;
    const sira = (ad) => liste.findIndex((x) => x[0] === ad);
    const cubuk = el("div", { class: "sekmeler", role: "tablist" }, liste.map(([ad, ikonAd, etiket]) => {
      const d = el("button", { class: "sekme" + (etkin === ad ? " etkin" : ""), role: "tab", "aria-selected": etkin === ad ? "true" : "false", on: { click: () => sec(ad, Math.sign(sira(ad) - sira(etkin))) } },
        ikonAd ? ikon(ikonAd) : null, t(etiket));
      if (etkin === ad) etkinDugme = d;
      return d;
    }));
    if (etkinDugme) requestAnimationFrame(() => etkinDugme.scrollIntoView({ inline: "nearest", block: "nearest" }));
    hareket.isaret("sekme:" + liste.map((x) => x[0]).join(), cubuk, ".sekme.etkin", true);
    return cubuk;
  }

  function kvSatiri(s) {
    return el("div", { class: "satir-kv" }, el("div", { class: "k" }, s.etiket),
      el("div", null, el("div", { class: "v " + (s.durum || "") }, s.deger), s.aciklama ? el("div", { class: "not" }, s.aciklama) : null));
  }

  // ── AND hakkında ──────────────────────────────────────────────────────

  const HAKKINDA_SEKMELERI = [
    ["genel", "bilgi", K("Genel")],
    ["gizlilik", "kalkan", K("Gizlilik")],
    ["kurallar", "forum", K("Kurallar")],
    ["lisans", "belge", K("Lisans")],
    ["ucuncu", "eklenti", K("Üçüncü taraf")],
  ];

  async function hakkindaCiz(yon) {
    const alanH = el("div", { class: "sayfa" });
    bosalt(gorunumAlani, ustCubuk("bilgi", t("AND hakkında"), "AND " + ((D.oturum && D.oturum.surum) || D.surum)),
      sekmeler(HAKKINDA_SEKMELERI, D.hakkindaSekmesi, (ad, yon) => { D.hakkindaSekmesi = ad; adresiYaz(); hakkindaCiz(yon); }), alanH);
    const ic = el("div", { class: "sayfa-ic" }, el("div", { class: "donen" }));
    alanH.append(ic);
    if (yon) hareket.ekran(ic, { x: yon * 18 });
    const sekme = D.hakkindaSekmesi;
    let v;
    try {
      v = await api("/api/hakkinda" + (sekme === "lisans" || sekme === "ucuncu" ? "?sekme=" + sekme : ""));
    } catch (e) {
      bosalt(ic, bosDurum("uyari", t("Yüklenemedi."), e.message));
      return;
    }
    if (D.gorunum !== "hakkinda" || D.hakkindaSekmesi !== sekme) return;
    // Maddeler sütunlara akar; giriş ve not paragrafı üstte ve altta.
    const maddeli = (giris, maddeler, not) => [el("p", { class: "paragraf" }, giris),
      el("ul", { class: "maddeler sutunlu" }, maddeler.map((m) => el("li", null, m))), el("p", { class: "paragraf soluk" }, not)];
    switch (sekme) {
      case "gizlilik":
        bosalt(ic, ...maddeli(v.gizlilikGiris, v.gizlilik, v.gizlilikNot));
        break;
      case "kurallar":
        bosalt(ic, ...maddeli(v.kurallarGiris, v.kurallar, v.kurallarNot));
        break;
      case "lisans":
      case "ucuncu":
        bosalt(ic, el("p", { class: "paragraf soluk" }, v.giris), belgeGorunumu(v.metin));
        break;
      default:
        bosalt(ic, el("div", { class: "iki-sutun" },
          el("div", null,
            el("div", { class: "bolum" }, el("div", { class: "kutu satirlar" }, v.bilgiler.map(([k, d]) => kvSatiri({ etiket: k, deger: d })))),
            el("div", { class: "bolum" }, el("h3", null, t("Üçüncü taraf bileşenler")), el("p", { class: "paragraf" }, v.ucuncu)),
            el("div", { class: "bolum" }, el("h3", null, t("Güvenlik açığı bildirimi")), el("p", { class: "paragraf" }, v.guvenlik))),
          el("div", { class: "bolum" }, el("h3", null, t("Yasal bildirim")), v.yasal.map((p) => el("p", { class: "paragraf" }, p)))));
    }
  }

  // belgeBasliklari, düz metin bir lisans belgesinin bölüm başlıklarını
  // bulur: altı çizili başlıklar; bileşen notlarında "=====" ile başlayan
  // her lisans grubu (ilk modülü ve kaç modül daha olduğu); tek lisans
  // metninde boş satırlar arasındaki numaralı bölümler ("0. Definitions.")
  // ve ortalanmış başlıklar ("Preamble").
  function belgeBasliklari(satirlar) {
    const bos = (i) => i < 0 || i >= satirlar.length || !satirlar[i].trim();
    const gruplu = satirlar.some((x) => /^={60,}$/.test(x));
    const sonuc = [];
    for (let i = 0; i < satirlar.length; i++) {
      const k = satirlar[i].trim();
      if (!k) continue;
      const alt = (satirlar[i + 1] || "").trim();
      if (/^[-=]{3,}$/.test(alt) && alt.length === k.length) { sonuc.push({ satir: i, ad: k }); i++; continue; }
      if (gruplu) {
        if (/^={60,}$/.test(k)) {
          let son = i + 1;
          while (son < satirlar.length && !/^-{60,}$/.test(satirlar[son].trim())) son++;
          const adet = son - i - 1;
          if (adet > 0 && son < satirlar.length) sonuc.push({ satir: i, ad: satirlar[i + 1].trim().split(/\s+/)[0], ek: adet > 1 ? "+" + (adet - 1) : "" });
          i = son;
        }
        continue;
      }
      if (!bos(i - 1) || !bos(i + 1)) continue;
      if ((/^\d{1,2}\. \p{Lu}/u.test(k) && k.length <= 80) || (/^ {8,}\S/.test(satirlar[i]) && k.length <= 64)) sonuc.push({ satir: i, ad: k.replace(/\.$/, "") });
    }
    return sonuc;
  }

  // belgeGorunumu, uzun bir düz metni solda yapışkan içindekilerle gösterir;
  // bir başlığa tıklamak metinde o bölüme gider. Başlık çoksa (bileşen
  // notları) içindekilerin üstünde bir süzgeç olur.
  function belgeGorunumu(metin) {
    const satirlar = String(metin || "").replace(/\r/g, "").split("\n");
    const basliklar = belgeBasliklari(satirlar);
    if (basliklar.length < 3) return el("pre", { class: "lisans-metni" }, metin);
    const parcalar = [];
    const pre = el("pre", { class: "lisans-metni" });
    if (basliklar[0].satir > 0) pre.append(satirlar.slice(0, basliklar[0].satir).join("\n") + "\n");
    basliklar.forEach((b, i) => {
      const son = i + 1 < basliklar.length ? basliklar[i + 1].satir : satirlar.length;
      const parca = el("span", { class: "belge-parca" }, satirlar.slice(b.satir, son).join("\n") + (son < satirlar.length ? "\n" : ""));
      parcalar.push(parca);
      pre.append(parca);
    });
    const ogeler = basliklar.map((b, i) => el("button", { class: "icindekiler-oge", title: b.ad, on: { click: () => parcalar[i].scrollIntoView({ block: "start" }) } },
      el("span", null, b.ad), b.ek ? el("span", { class: "sayi" }, b.ek) : null));
    const liste = el("nav", { class: "icindekiler-liste", "aria-label": t("İçindekiler") }, ogeler);
    let suzgec = null;
    if (basliklar.length > 40) {
      suzgec = el("input", { class: "girdi", type: "search", placeholder: t("Süz…"), "aria-label": t("Süz…") });
      suzgec.addEventListener("input", () => {
        const q = suzgec.value.trim().toLocaleLowerCase(DIL);
        basliklar.forEach((b, i) => ogeler[i].classList.toggle("gizli", !!q && !b.ad.toLocaleLowerCase(DIL).includes(q)));
      });
    }
    return el("div", { class: "belge" },
      el("aside", { class: "icindekiler" }, el("div", { class: "icindekiler-baslik" }, t("İçindekiler")), suzgec, liste),
      pre);
  }

  // ── Hızlı erişim (Ctrl+K) ─────────────────────────────────────────────
  //
  // Ekranlara, ayar sekmelerine, konusu olan kategorilere, yüklenmiş
  // konulara ve eklentilere klavyeden ulaşılır: yaz, ↑↓ ile seç, Enter.

  function erisimKomutlari() {
    const k = [];
    const ekle = (grup, ikonAd, ad, is, alt) => k.push({ grup, ikonAd, ad, is, alt });
    ekle(t("Gezinme"), "forum", t("Forum"), () => { D.forum.kategori = ""; D.forum.secili = null; git("forum"); });
    ekle(t("Gezinme"), "zil", t("Bildirimler"), () => git("bildirimler"));
    for (const [ad, ikonAd, etiket] of AND.fn.ayarSekmeleri()) {
      ekle(t("Gezinme"), ikonAd, t("Ayarlar") + " › " + t(etiket), () => { D.ayarSekmesi = ad; git("ayarlar"); });
    }
    ekle(t("Gezinme"), "bilgi", t("AND hakkında"), () => git("hakkinda"));
    const v = D.forum.veri;
    if (v) {
      for (const kat of v.kategoriler.filter((x) => x.sayi > 0)) {
        ekle(t("Kategoriler"), "forum", kat.etiket, () => { D.forum.kategori = kat.ad; D.forum.secili = null; git("forum"); }, String(kat.sayi));
      }
      for (const konu of v.konular) {
        ekle(t("Konular"), "sohbet", konu.baslik, () => AND.fn.forumAc("konu:" + konu.id), konu.yazar);
      }
    }
    for (const e of (D.oturum && D.oturum.menu) || []) {
      ekle(e.kategori, kategoriIkonu(e.kategoriKodu), e.etiket, () => AND.fn.eklentiGoster(e.ad));
      for (const m of AND.fn.eklentiMenusu(e.ad)) ekle(e.etiket, m.ikon || kategoriIkonu(e.kategoriKodu), m.etiket, () => AND.fn.eklentiMenusuAc(e.ad, m.id), m.sayi ? String(m.sayi) : undefined);
    }
    return k;
  }

  function hizliErisim() {
    if (D.asama !== "uygulama" || document.querySelector("#katman .palet")) return;
    const girdi = el("input", { class: "palet-girdi", placeholder: t("Ara ya da git…"), "aria-label": t("Hızlı erişim"), spellcheck: "false" });
    const liste = el("div", { class: "palet-liste", role: "listbox", "aria-label": t("Hızlı erişim") });
    const komutlar = erisimKomutlari();
    let sonuc = [];
    let secili = 0;
    const katman = document.getElementById("katman");
    const onceki = document.activeElement;
    const escDinle = (e) => {
      if (e.key === "Escape" && katman.lastElementChild === perde) {
        e.preventDefault();
        e.stopImmediatePropagation();
        kapat();
      }
    };
    const kapat = () => {
      document.removeEventListener("keydown", escDinle);
      hareket.pencereKapat(perde);
      if (onceki && onceki.focus) onceki.focus();
    };
    const calistir = (k) => { kapat(); k.is(); };
    const ciz = () => {
      const aranan = girdi.value.trim().toLocaleLowerCase(DIL);
      sonuc = komutlar.filter((k) => !aranan || (k.ad + " " + (k.alt || "")).toLocaleLowerCase(DIL).includes(aranan)).slice(0, 40);
      secili = Math.min(secili, Math.max(sonuc.length - 1, 0));
      if (!sonuc.length) {
        bosalt(liste, el("div", { class: "palet-bos" }, t("Sonuç yok")));
        return;
      }
      const ogeler = [];
      let grup = "";
      butonlar = sonuc.map((k, i) => el("button", {
        class: "palet-oge", role: "option", tabindex: "-1",
        on: { click: () => calistir(k), mousemove: () => { if (secili !== i) isaretle(i, false); } },
      }, ikon(k.ikonAd), el("span", { class: "ad" }, k.ad), k.alt ? el("span", { class: "alt" }, k.alt) : null));
      sonuc.forEach((k, i) => {
        if (k.grup !== grup) { grup = k.grup; ogeler.push(el("div", { class: "palet-grup" }, grup)); }
        ogeler.push(butonlar[i]);
      });
      bosalt(liste, ogeler);
      isaretle(secili, true);
    };
    let butonlar = [];
    const isaretle = (i, kaydir) => {
      secili = i;
      butonlar.forEach((b, j) => {
        b.classList.toggle("secili", j === i);
        b.setAttribute("aria-selected", j === i ? "true" : "false");
      });
      if (kaydir && butonlar[i]) butonlar[i].scrollIntoView({ block: "nearest" });
    };
    girdi.addEventListener("input", () => { secili = 0; ciz(); });
    girdi.addEventListener("keydown", (e) => {
      if (e.key === "ArrowDown") { e.preventDefault(); isaretle(Math.min(secili + 1, sonuc.length - 1), true); }
      else if (e.key === "ArrowUp") { e.preventDefault(); isaretle(Math.max(secili - 1, 0), true); }
      else if (e.key === "Enter") { e.preventDefault(); if (sonuc[secili]) calistir(sonuc[secili]); }
      else if (e.key === "Escape") { e.preventDefault(); kapat(); }
    });
    const perde = el("div", { class: "perde palet-perde", on: { mousedown: (e) => { if (e.target === perde) kapat(); } } },
      el("div", { class: "palet", role: "dialog", "aria-modal": "true", "aria-label": t("Hızlı erişim") },
        el("div", { class: "palet-ust" }, ikon("ara"), girdi, el("kbd", null, "Esc"),
          el("button", { class: "ikon-dugme palet-kapat", type: "button", "aria-label": t("Kapat"), on: { click: kapat } }, ikon("kapat"))), liste));
    document.getElementById("katman").append(perde);
    document.addEventListener("keydown", escDinle);
    ciz();
    girdi.focus();
  }

  // ── Klavye ────────────────────────────────────────────────────────────

  document.addEventListener("keydown", (e) => {
    if (D.asama !== "uygulama") return;
    // Zorunlu kurallar ekranı kapanmadan kısayollar devreye girmesin.
    if (document.querySelector(".kurallar:not(.cikiyor)")) return;
    // Eklentinin terminali odaktayken bütün tuşlar eklentinindir.
    if (e.target && e.target.closest && e.target.closest(".terminal-kutusu")) return;
    const katman = document.getElementById("katman");
    if ((e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === "k") {
      if (katman && katman.children.length) return;
      e.preventDefault();
      hizliErisim();
      return;
    }
    if (e.key === "Escape" && uygulamaAlani && uygulamaAlani.classList.contains("mobil-menu-acik")) {
      e.preventDefault();
      mobilMenuAyarla(false);
      mobilAltCiz();
      return;
    }
    if (AND.fn.arayuzTusu(e)) return;
    if (katman && katman.children.length) return;
    if (!e.altKey || e.ctrlKey || e.metaKey) return;
    const kisayol = { 1: "forum", 2: "bildirimler", 3: "ayarlar", 4: "hakkinda" }[e.key];
    if (kisayol) { e.preventDefault(); git(kisayol); }
  });

  // Mobil geri tuşu köprüsü (Android WebView onBackPressed burayı çağırır):
  // açık diyalog, çekmece ya da eklenti alt ekranı kapatıldıysa true döner.
  let andGeriEklenti = null;
  window.andGeri = () => {
    const perde = document.querySelector("#katman .perde");
    if (perde) {
      document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
      return true;
    }
    if (uygulamaAlani && uygulamaAlani.classList.contains("mobil-menu-acik")) {
      mobilMenuAyarla(false);
      mobilAltCiz();
      return true;
    }
    if (D.gorunum === "forum" && D.forum.secili && window.matchMedia("(max-width: 720px)").matches) {
      AND.fn.forumListeyeDon();
      return true;
    }
    if (D.gorunum === "eklenti") {
      const s = D.eklentiAd && AND.A[D.eklentiAd];
      const bol = D.arayuzAlani && D.arayuzAlani.querySelector(".a-bolunmus:not(.sag-bos):not(.mobil-liste)");
      if (s && bol && window.matchMedia("(max-width: 720px)").matches) {
        const anahtar = bol.getAttribute("data-bolunmus");
        if (anahtar && s.bolunmus && s.bolunmus[anahtar]) {
          s.bolunmus[anahtar].mobilListe = true;
          AND.fn.arayuzCiz(s);
          return true;
        }
      }
      if (AND.fn.arayuzTusu({ key: "Escape", preventDefault() {} })) {
        // Eklenti kök ekranındaysa "geri"yi yok sayar ve kullanıcı hapsolurdu:
        // kısa süre içinde ikinci geri basmada ekran değişmediyse Forum'a dön.
        const simdi = Date.now();
        const onceki = andGeriEklenti;
        andGeriEklenti = { ad: D.eklentiAd, surum: s ? s.surum : 0, zaman: simdi };
        if (onceki && onceki.ad === D.eklentiAd && s && s.surum === onceki.surum && simdi - onceki.zaman < 2000) {
          andGeriEklenti = null;
          git("forum");
        }
        return true;
      }
    }
    return false;
  };

  // Mobil bildirim tıklaması köprüsü: Android/iOS bildirime tıklandığında
  // ilgili eklentiye ve hedefe doğrudan gider ve bildirimi okundu işaretler.
  window.andAc = (kaynak, hedef, id) => {
    if (D.asama !== "uygulama") return false;
    AND.fn.bildirimAc({ id: id || "", kaynak: kaynak || "and", hedef: hedef || "" });
    return true;
  };

  const AND = (window._AND = {
    get M() { return M; },
    get DIL() { return DIL; },
    get gorunumAlani() { return gorunumAlani; },
    hareket: hareket,
    t, tb, K, tf, el, ekle, bosalt,
    svgEl, agHaritasi, ikon, api, bildir,
    bildirimAvatari, bildirimGoster, pencereAc, onayla, kopyala,
    neZaman, tamZaman, saat, gun, zamanEtiketi,
    avatar, metinDugumleri, disariAc, govdeCiz, yazarSatiri,
    D, kapaliMenuleriKaydet, kok, temaUygula, temaDegistir, metinleriUygula,
    basla, ciz, baslatiliyorCiz,
    mobilMenuAyarla, mobilAltCiz, bolumle, kategoriIkonu,
    gezinmeCiz, durumuGuncelle, git, adresiYaz,
    ustCubuk, bosDurum, mobilApkYukle, mobilGuncellemeUygula, cikis,
    sekmeler, kvSatiri,
    A: {},
    T: {},
    fn: {},
    ui: {},
    onGeri: null,
    onCihazEkle: null,
  });
})();