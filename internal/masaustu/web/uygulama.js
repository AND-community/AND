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
    kutu.append(b);
    setTimeout(() => b.remove(), tur === "hata" ? 7000 : 4000);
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

  function bildirimGoster(kayit) {
    if (!kayit || !kayit.baslik) return;
    const kutu = document.getElementById("bildirimler");
    const tur = kayit.tur || "bilgi";
    const sureMs = tur === "hata" ? 7000 : 5000;
    const kapatBtn = el("button", {
      class: "ikon-dugme bildirim-kapat",
      title: t("Kapat"),
      "aria-label": t("Kapat"),
      on: { click: (e) => { e.stopPropagation(); b.remove(); } },
    }, ikon("kapat"));
    const b = el("div", {
      class: "bildirim discord tiklanabilir " + tur,
      role: "button",
      tabindex: "0",
      on: {
        click: () => { b.remove(); bildirimAc(kayit); },
        keydown: (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); b.remove(); bildirimAc(kayit); } },
      },
    },
      bildirimAvatari(kayit),
      el("div", { class: "bildirim-ic" },
        el("div", { class: "bildirim-ust" },
          el("span", { class: "bildirim-baslik" }, kayit.baslik),
          el("span", { class: "bildirim-kaynak" }, kayit.kaynakEtiket || kayit.kaynak || "AND"),
          el("span", { class: "bosluk" }),
          kapatBtn),
        kayit.metin ? el("div", { class: "bildirim-metin" }, kayit.metin) : null));
    kutu.append(b);
    setTimeout(() => b.remove(), sureMs);
  }

  // odak verilirse açılışta o öğe odaklanır; yoksa ilk girdi ya da birincil düğme.
  function pencereAc({ baslik, govde, dugmeler, genis, kapanabilir = true, kapaninca, odak }) {
    const katman = document.getElementById("katman");
    const onceki = document.activeElement;
    let kapandi = false;
    const kapat = () => {
      if (kapandi) return;
      kapandi = true;
      perde.remove();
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
    const out = [];
    let son = 0;
    for (const m of metin.matchAll(BAGLANTI)) {
      if (m.index > son) out.push(metin.slice(son, m.index));
      const adres = m[0];
      out.push(el("a", { href: "#", title: adres, on: { click: (e) => { e.preventDefault(); disariAc(adres); } } }, adres));
      son = m.index + adres.length;
    }
    if (son < metin.length) out.push(metin.slice(son));
    return out;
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
        on: { click: () => yazarProfiliniGoster(o.yazarAnahtar, o.yazar) },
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
    bildirimler: { liste: [], okunmamis: 0, ayarlar: {}, kaynaklar: [], filtre: "tumu", kaynak: "", yuklendi: false },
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

  function temaUygula(tema) {
    if (!tema) return;
    const r = document.documentElement.style;
    r.setProperty("--vurgu", tema.vurgu);
    r.setProperty("--vurgu-2", tema.secimZemin);
    r.setProperty("--secim-yazi", tema.secimYazi);
    r.setProperty("--isim", tema.isim);
    r.setProperty("--rozet", tema.rozet);
    r.setProperty("--vurgu-yazi", tema.vurguYazi || "#ffffff");
    terminalTemalariniGuncelle();
  }

  function metinleriUygula(veri) {
    M = veri.metinler || {};
    DIL = veri.dil || "tr";
    document.documentElement.lang = DIL;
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
      default: return girisCiz();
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
        oturumlariYukle();
        bildirimleriYukle();
        forumYukle().then(() => { if (D.gorunum === "forum") { gezinmeCiz(); konuListesiCiz(); } }).catch(() => {});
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
      if (D.gorunum === "ayarlar" && D.ayarSekmesi === "sistem") sayfaCiz();
    });
    k.addEventListener("tema", (e) => { temaUygula(JSON.parse(e.data)); if (D.gorunum === "ayarlar" && D.ayarSekmesi === "gorunum") sayfaCiz(); });
    k.addEventListener("masaustu-ayarlar", () => { if (D.gorunum === "ayarlar" && D.ayarSekmesi === "sistem") sayfaCiz(); });
    k.addEventListener("menu", (e) => {
      if (!D.oturum) return;
      D.oturum.menu = JSON.parse(e.data) || [];
      gezinmeCiz();
      if (D.gorunum === "eklenti" && !eklentiBilgisi(D.eklentiAd)) {
        arayuzuAt(D.eklentiAd);
        git("forum");
      }
    });
    k.addEventListener("forum", (e) => forumOlayi(JSON.parse(e.data)));
    k.addEventListener("bildirim", (e) => bildirimOlayi(JSON.parse(e.data)));
    // Bir web sitesinden "AND ile Giriş" isteği, iptali ya da sonucu.
    k.addEventListener("webgiris", (e) => webGirisOlayi(JSON.parse(e.data)));
    // Bilgisayardan bağla: bu cihazda (hesabı alan) diğer cihazın kararı;
    // Ayarlar › Hesap › Cihaz ekle'de (hesabı veren) istek ve sonuç.
    k.addEventListener("esle", () => { if (D.asama === "esle") esleCiz(); });
    // Kurtarma koduyla geri yüklemede diğer cihaz araması bitti.
    k.addEventListener("geri", (e) => { if (geriDinleyici) geriDinleyici(JSON.parse(e.data)); });
    k.addEventListener("cihaz-ekle", (e) => { if (cihazEkleDinleyici) cihazEkleDinleyici(JSON.parse(e.data)); });
    // Kurtarma koduyla adsız geri yüklenen kimliğin adı ağdan öğrenildi.
    k.addEventListener("ad", (e) => {
      const ad = JSON.parse(e.data);
      if (!D.oturum) return;
      D.oturum.ad = ad;
      bildir(tf("Görünen adın ağdaki konularından bulundu: %s", ad), "iyi");
      if (D.gorunum === "ayarlar" && D.ayarSekmesi === "hesap") sayfaCiz();
    });
    // Açılışta arka planda başlayan eklentiler (kenar çubuğunda yeşil nokta).
    k.addEventListener("terminaller", () => { if (D.asama === "uygulama") oturumlariYukle(); });
    // Çift tıklanan ya da telefondan açılan .and paketi kurulum onayı.
    k.addEventListener("eklenti-paket", (e) => eklentiPaketDiyalogu(JSON.parse(e.data)));
    k.addEventListener("eklenti-paket-hata", (e) => bildir(JSON.parse(e.data), "hata"));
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
      await oturumlariYukle();
      bildirimleriYukle();
      if (D.gorunum !== "forum") forumYukle().catch(() => {});
      ciz();
      webGirisEsitle();
      api("/api/eklenti/paket/bekleyen").then((r) => {
        if (r && r.paket) eklentiPaketDiyalogu(r.paket);
      }).catch(() => {});
      if (window.AndKopru && typeof window.AndKopru.hazir === "function") {
        window.AndKopru.hazir();
      }
    } finally {
      uygulamayaGeciyor = false;
    }
  }

  // ── Giriş ekranları ───────────────────────────────────────────────────

  function dilSecici() {
    const s = el("select", { class: "secim", "aria-label": t("Dil"), on: { change: () => diliDegistir(s.value) } },
      D.diller.map((d) => el("option", { value: d.kod, selected: d.kod === DIL }, d.ad)));
    s.value = DIL;
    return el("label", { class: "dil-secici" }, ikon("dil"), s);
  }

  async function diliDegistir(kod) {
    try {
      const r = await api("/api/dil", { kod });
      metinleriUygula(r);
      D.geriBilgi = null;
      if (D.asama === "uygulama") D.oturum = await api("/api/oturum");
      ciz();
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  function alan(etiket, girdi, sag, not) {
    const kimlik = "a" + Math.random().toString(36).slice(2, 9);
    girdi.id = kimlik;
    let govde = girdi;
    if (girdi.tagName === "INPUT" && girdi.type === "password") {
      const gozDugme = el("button", {
        class: "sifre-goz",
        type: "button",
        "aria-label": t("Şifreyi göster"),
        "aria-pressed": "false",
        title: t("Şifreyi göster"),
        on: {
          click: () => {
            const acik = girdi.type === "password";
            girdi.type = acik ? "text" : "password";
            const yazi = acik ? t("Şifreyi gizle") : t("Şifreyi göster");
            gozDugme.setAttribute("aria-label", yazi);
            gozDugme.setAttribute("title", yazi);
            gozDugme.setAttribute("aria-pressed", acik ? "true" : "false");
            bosalt(gozDugme, ikon(acik ? "gozKapali" : "goz"));
            girdi.focus();
          },
        },
      }, ikon("goz"));
      govde = el("div", { class: "sifre-kap" }, girdi, gozDugme);
    }
    return el("div", { class: "alan" },
      el("div", { class: "alan-ust" }, el("label", { for: kimlik }, etiket), sag || null),
      govde,
      not ? el("div", { class: "alan-not" }, not) : null);
  }

  function hataAlani() {
    const h = el("div", { class: "hata-kutusu gizli", role: "alert" });
    h.goster = (m) => { if (!m) { h.classList.add("gizli"); return; } bosalt(h, ikon("uyari"), el("div", null, m)); h.classList.remove("gizli"); };
    return h;
  }

  function adimlar(etkin) {
    const ad = [t("Bilgiler"), t("Kurtarma kodu"), t("Doğrulama")];
    const out = [];
    ad.forEach((a, i) => {
      if (i) out.push(el("span", { class: "adim-cizgi" }));
      out.push(el("span", { class: "adim" + (i < etkin ? " bitti" : i === etkin ? " etkin" : "") },
        el("b", null, i < etkin ? "✓" : String(i + 1)), a));
    });
    return el("div", { class: "adimlar" }, out);
  }

  function gonderilebilir(form, dugme, f) {
    form.addEventListener("submit", async (e) => {
      e.preventDefault();
      if (dugme.disabled) return;
      dugme.disabled = true;
      try { await f(); } finally { dugme.disabled = !!dugme.dataset.bekle; }
    });
  }

  // bekletmeUygula: çok fazla yanlış şifreden sonra düğme süre bitene dek
  // kapalı kalır ve üzerinde geri sayım görünür.
  function bekletmeUygula(dugme, saniye) {
    if (!dugme || !(saniye > 0)) return;
    const bitis = Date.now() + saniye * 1000;
    let sayac = dugme.querySelector(".geri-sayim");
    if (!sayac) { sayac = el("span", { class: "geri-sayim" }); dugme.append(sayac); }
    dugme.dataset.bekle = "1";
    dugme.disabled = true;
    let zaman = null;
    const tik = () => {
      const kalan = Math.ceil((bitis - Date.now()) / 1000);
      if (kalan <= 0 || !dugme.isConnected) {
        clearInterval(zaman);
        delete dugme.dataset.bekle;
        sayac.remove();
        dugme.disabled = false;
        return;
      }
      sayac.textContent = Math.floor(kalan / 60) + ":" + String(kalan % 60).padStart(2, "0");
    };
    zaman = setInterval(tik, 500);
    tik();
  }

  function girisSayfasi(kart) {
    bosalt(kok(), el("div", { class: "giris" },
      el("header", { class: "giris-ust" },
        el("div", { class: "amblem" },
          el("img", { class: "logo", src: "logo.png", alt: "" }),
          el("h1", null, "AND"),
          el("span", { class: "giris-slogan" }, t("Sunucusuz, eşten eşe topluluk"))),
        el("div", { class: "giris-araclar" },
          el("div", { class: "surum" }, "AND " + D.surum),
          dilSecici())),
      el("main", { class: "giris-orta" },
        el("div", { class: "giris-sahne", "aria-hidden": "true" }, agHaritasi()),
        kart),
      el("footer", { class: "giris-alt" },
        el("ul", null,
          el("li", null, ikon("kilit"), el("span", null, t("Hesap ve sunucu yok; kimliğin bu cihazda üretilir"))),
          el("li", null, ikon("muhur"), el("span", null, t("Her konu ve mesaj Ed25519 ile imzalanır"))),
          el("li", null, ikon("ag"), el("span", null, t("İçerik eşler arasında doğrudan yayılır")))))));
    const ilk = kart.querySelector("input");
    if (ilk) ilk.focus();
  }

  function sifreGirdisi(yer) {
    return el("input", { class: "girdi", type: "password", autocomplete: "off", placeholder: yer, spellcheck: "false" });
  }

  function gucGostergesi(girdi) {
    const etiket = el("span", { class: "alan-durum" });
    const cubuk = el("div", { class: "guc-cubugu" }, el("span"), el("span"), el("span"), el("span"));
    let zaman;
    girdi.addEventListener("input", () => {
      clearTimeout(zaman);
      zaman = setTimeout(async () => {
        try {
          const r = await api("/api/sifre-gucu", { sifre: girdi.value });
          cubuk.className = "guc-cubugu guc-" + r.puan + (cubuk.classList.contains("gizli") ? " gizli" : "");
          etiket.textContent = r.etiket;
        } catch { /* gösterge isteğe bağlı */ }
      }, 120);
    });
    return { etiket, cubuk };
  }

  // sifreAlani, şifre girdisini güç çubuğuyla (ve isteğe bağlı notla) birlikte kurar.
  function sifreAlani(sifre, guc, not) {
    const a = alan(t("Şifre"), sifre, guc.etiket, not);
    const hedef = sifre.parentElement && sifre.parentElement.classList.contains("sifre-kap") ? sifre.parentElement : sifre;
    a.insertBefore(guc.cubuk, hedef.nextSibling);
    return a;
  }

  async function asamaIste(yol, govde) {
    const r = await api(yol, govde);
    if (r && r.asama) D.asama = r.asama;
    return r;
  }

  function girisCiz() {
    switch (D.asama) {
      case "giris": return girisFormu();
      case "kayit": return kayitFormu();
      case "kod": return kurtarmaKoduEkrani();
      case "ad": return adFormu();
      case "geri-kod": return geriKodFormu();
      case "geri-form": return geriYuklemeFormu(D.geriBilgi || {});
      case "esle": return esleCiz();
      default: return baslatiliyorCiz();
    }
  }

  function girisFormu() {
    const sifre = sifreGirdisi(t("şifre"));
    const hata = hataAlani();
    const dugme = el("button", { class: "dugme birincil genis", type: "submit" }, ikon("kilit"), tb("kilidi aç"));
    const form = el("form", { class: "kart" },
      el("h2", null, t("Kimliğinin kilidini aç")),
      el("p", { class: "aciklama" }, t("Kimliğin bu cihazda, şifrenle şifrelenmiş olarak saklanıyor.")),
      hata, alan(t("Şifre"), sifre), dugme,
      el("div", { class: "kart-alt" },
        el("button", { class: "baglanti-dugme", type: "button", on: { click: () => geriYuklemeyeGec() } }, tb("şifremi unuttum")),
        el("span", { class: "ayrac", "aria-hidden": "true" }, "·"),
        el("button", { class: "baglanti-dugme", type: "button", on: { click: () => esleyeGec() } }, t("Diğer cihazımdaki hesabı al"))));
    gonderilebilir(form, dugme, async () => {
      try {
        await asamaIste("/api/giris", { sifre: sifre.value });
        ciz();
      } catch (e) {
        hata.goster(e.message);
        bekletmeUygula(dugme, e.bekle);
        sifre.value = "";
        sifre.focus();
      }
    });
    girisSayfasi(form);
  }

  function kayitFormu() {
    const ad = el("input", { class: "girdi", maxlength: "32", placeholder: t("görünen adın"), autocomplete: "nickname" });
    const sifre = sifreGirdisi(t("şifre"));
    const tekrar = sifreGirdisi(t("şifre (tekrar)"));
    const guc = gucGostergesi(sifre);
    const eslesme = el("span", { class: "alan-durum" });
    const eslesmeGuncelle = () => {
      eslesme.textContent = !tekrar.value ? "" : tekrar.value === sifre.value ? t("✓ eşleşiyor") : t("eşleşmiyor");
    };
    sifre.addEventListener("input", eslesmeGuncelle);
    tekrar.addEventListener("input", eslesmeGuncelle);
    const hata = hataAlani();
    const dugme = el("button", { class: "dugme birincil genis", type: "submit" }, tb("devam"));
    const form = el("form", { class: "kart" },
      adimlar(0),
      el("h2", null, t("Kimliğini oluştur")),
      el("p", { class: "aciklama" }, t("Hesap ya da sunucu yok: kimliğin bu cihazda üretilir ve şifrenle korunur.")),
      el("div", { class: "esle-oneri" },
        el("div", null, el("b", null, t("Başka bir cihazda AND kimliğin var mı?")),
          el("span", null, t("Aynı Wi-Fi'daki bilgisayarından ya da telefonundan, adın ve şifrenle birlikte al."))),
        el("button", { class: "dugme", type: "button", on: { click: () => esleyeGec() } }, ikon("ag"), t("Diğer cihazımdaki hesapla gir"))),
      hata,
      alan(t("Görünen ad"), ad, null, t("Adın forumda diğer kullanıcılara gösterilir; imzalarını etkilemez.")),
      sifreAlani(sifre, guc, t("En az 8 karakter; uzun bir cümle ya da harf, rakam ve simge karışımı seç. Yalnızca bu cihazda kullanılır.")),
      alan(t("Şifre (tekrar)"), tekrar, eslesme),
      dugme,
      el("div", { class: "kart-alt" }, t("Kurtarma kodun var mı?"),
        el("button", { class: "baglanti-dugme", type: "button", on: { click: () => geriYuklemeyeGec() } }, t("Kimliğini geri yükle"))));
    gonderilebilir(form, dugme, async () => {
      try {
        const r = await asamaIste("/api/kayit", { ad: ad.value, sifre: sifre.value, tekrar: tekrar.value });
        D.kurtarmaKodu = r.kod;
        D.kodAdimi = 1;
        ciz();
      } catch (e) {
        hata.goster(e.message);
      }
    });
    girisSayfasi(form);
  }

  async function kurtarmaKoduEkrani() {
    if (!D.kurtarmaKodu) {
      try { D.kurtarmaKodu = (await api("/api/kayit/kod")).kod; } catch (e) { bildir(e.message, "hata"); return; }
    }
    if (D.kodAdimi === 2) return dogrulamaFormu();
    const geri = el("button", { class: "dugme", type: "button", on: { click: async () => {
      await asamaIste("/api/kayit/geri", {});
      D.kurtarmaKodu = "";
      ciz();
    } } }, ikon("geri"), tb("geri"));
    const devam = el("button", { class: "dugme birincil", type: "button", on: { click: () => { D.kodAdimi = 2; ciz(); } } }, tb("kaydettim"));
    const kart = el("div", { class: "kart" },
      adimlar(1),
      el("h2", null, t("Kurtarma kodunu kaydet")),
      el("p", { class: "aciklama" }, t("Bu kod, kimliğini başka bir cihazda ya da şifreni unutursan geri getirmenin tek yoludur. Kâğıda yaz ya da güvenli bir yere kaydet.")),
      el("div", { class: "kurtarma-kodu", "aria-label": D.kurtarmaKodu }, D.kurtarmaKodu.split("-").map((p) => el("span", null, p))),
      el("div", { class: "dugme-satiri" },
        el("button", { class: "dugme", type: "button", on: { click: () => kopyala(D.kurtarmaKodu) } }, ikon("kopyala"), t("Kopyala"))),
      el("div", { class: "uyari-kutusu" }, ikon("uyari"), el("div", null, t("Bu kod bir daha gösterilmeyecek."))),
      el("div", { class: "dugme-satiri" }, geri, devam));
    girisSayfasi(kart);
    devam.focus();
  }

  function dogrulamaFormu() {
    const kod = el("input", { class: "girdi es-aralikli", placeholder: "XXXXXXXX-XXXXXXXX-XXXXXXXX-XXXXXXXX", autocomplete: "off", spellcheck: "false" });
    const hata = hataAlani();
    const dugme = el("button", { class: "dugme birincil", type: "submit" }, tb("doğrula ve bitir"));
    const form = el("form", { class: "kart" },
      adimlar(2),
      el("h2", null, t("Kurtarma kodunu doğrula")),
      el("p", { class: "aciklama" }, t("Kodu gerçekten kaydettiğinden emin olmak için tamamını yaz. Tireleri yazmasan da olur.")),
      hata, alan(t("Kurtarma kodu"), kod),
      el("div", { class: "dugme-satiri" },
        el("button", { class: "dugme", type: "button", on: { click: () => { D.kodAdimi = 1; ciz(); } } }, ikon("geri"), tb("koda dön")),
        dugme));
    gonderilebilir(form, dugme, async () => {
      try {
        await asamaIste("/api/kayit/dogrula", { kod: kod.value });
        D.kurtarmaKodu = "";
        ciz();
      } catch (e) {
        hata.goster(e.message);
        kod.select();
      }
    });
    girisSayfasi(form);
  }

  function adFormu() {
    const ad = el("input", { class: "girdi", maxlength: "32", placeholder: t("görünen adın") });
    const hata = hataAlani();
    const dugme = el("button", { class: "dugme birincil", type: "submit" }, tb("kaydet"));
    const form = el("form", { class: "kart" },
      el("h2", null, t("Görünen adını belirle")),
      el("p", { class: "aciklama" }, t("Adın forumda diğer kullanıcılara gösterilir; imzalarını etkilemez.")),
      hata, alan(t("Görünen ad"), ad),
      el("div", { class: "dugme-satiri" },
        el("button", { class: "dugme", type: "button", on: { click: async () => { await asamaIste("/api/ad", { atla: true }); ciz(); } } }, tb("şimdilik atla")),
        dugme));
    gonderilebilir(form, dugme, async () => {
      try {
        await asamaIste("/api/ad", { ad: ad.value });
        ciz();
      } catch (e) {
        hata.goster(e.message);
      }
    });
    girisSayfasi(form);
  }

  async function geriYuklemeyeGec(geri) {
    try {
      await asamaIste("/api/geri-yukleme", { geri: !!geri });
      ciz();
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  function geriKodFormu() {
    const kod = el("textarea", { class: "metin-alani es-aralikli", rows: "3", placeholder: "XXXXXXXX-XXXXXXXX-XXXXXXXX-XXXXXXXX", spellcheck: "false" });
    const hata = hataAlani();
    const dugme = el("button", { class: "dugme birincil", type: "submit" }, tb("devam"));
    const form = el("form", { class: "kart" },
      el("h2", null, t("Kimliğini geri yükle")),
      el("p", { class: "aciklama" }, t("Kimliğini oluştururken kaydettiğin kurtarma kodunu yaz. Tire ve boşluk önemsiz; eski sürümlerin 12 kelimelik kodu da olur.")),
      hata, alan(t("Kurtarma kodu"), kod),
      el("div", { class: "bilgi-kutusu" }, ikon("bilgi"), el("div", null, t("Bu cihazdaki kimlik dosyası silinmez; yanına yedek olarak alınır."))),
      el("div", { class: "dugme-satiri" },
        el("button", { class: "dugme", type: "button", on: { click: () => geriYuklemeyeGec(true) } }, ikon("geri"), tb("geri")),
        dugme));
    gonderilebilir(form, dugme, async () => {
      try {
        D.geriBilgi = await asamaIste("/api/geri-yukleme/kod", { kod: kod.value });
        ciz();
      } catch (e) {
        hata.goster(e.message);
      }
    });
    girisSayfasi(form);
  }

  // geriDinleyici, açık geri yükleme formunun "geri" olayı işleyicisidir
  // (diğer cihaz araması bitti).
  let geriDinleyici = null;

  // Ad ve şifre: kurtarma kodu yalnızca anahtarı üretir. AND aynı ağda bu
  // hesabın açık olduğu cihazı (ör. bilgisayar) arka planda arar; aranırken
  // şifre sorulmaz. Bulursa ad oradan gelir ve "İki cihazda aynı şifre"
  // seçildiğinde yazılan şifre oradan gelen hesapla denetlenir (tekrarı
  // sorulmaz). Bulamazsa önce uyarı çıkar (yeniden ara); kullanıcı yine de
  // bilgisayar olmadan devam ederse ad bu cihazdaki özetten ya da ağdaki konu
  // ve yanıtlarından öğrenilir, aynı şifre denetlenemez (yalnızca en az 8
  // karakter ve tekrarı aranır).
  async function geriYuklemeFormu(bilgi) {
    if (!bilgi || !bilgi.kimlik) {
      try {
        bilgi = await api("/api/geri-yukleme/bilgi");
        D.geriBilgi = bilgi;
      } catch {
        bilgi = bilgi || {};
      }
      if (D.asama !== "geri-form") return;
    }
    const sifre = sifreGirdisi(t("şifre"));
    const tekrar = sifreGirdisi(t("şifre (tekrar)"));
    const guc = gucGostergesi(sifre);
    const hata = hataAlani();
    const uyari = el("div", { class: "uyari-kutusu gizli" });
    const dugme = el("button", { class: "dugme birincil", type: "submit" }, t("Geri yükle"));
    const sifreKutusu = sifreAlani(sifre, guc, "");
    const sifreEtiketi = sifreKutusu.querySelector("label");
    const sifreNotu = el("div", { class: "alan-not" });
    sifreKutusu.appendChild(sifreNotu);
    const tekrarKutusu = alan(t("Şifre (tekrar)"), tekrar);
    const adSatiri = el("div");
    const durumSatiri = el("div", { class: "geri-uzak", "aria-live": "polite" });
    let secimDokunuldu = false;
    let bilgisayarsiz = false; // bulunamadı uyarısından sonra "Bilgisayar olmadan devam et"
    const bulundu = () => bilgi.bilgisayar === "bulundu";
    // Şifre bölümü: aranırken ve bulunamadı uyarısı açıkken gizli.
    const sifreSoruluyor = () => bilgi.bilgisayar !== "araniyor" && (bilgi.bilgisayar !== "yok" || bilgisayarsiz);
    const ayniSecili = () => form.querySelector("input[name=geri-sifre]:checked").value === "ayni";
    const secimUygula = () => {
      const ayni = ayniSecili();
      sifreEtiketi.textContent = ayni ? t("Diğer cihazdaki şifren") : t("Şifre");
      sifreNotu.textContent = !ayni
        ? t("Güçlü bir şifre seç; en az 8 karakter.")
        : bulundu()
          ? t("Şifren, diğer cihazdan gelen hesapla denetlenir; yanlışsa kabul edilmez.")
          : t("Bu cihaz şifreni diğer cihazla karşılaştıramaz; dikkatli yaz. Güç kuralı aranmaz, en az 8 karakter yeter.");
      tekrarKutusu.classList.toggle("gizli", ayni && bulundu());
      // Var olan şifrenin gücü sorulmaz; gösterge yalnızca yeni şifrede.
      guc.cubuk.classList.toggle("gizli", ayni);
      guc.etiket.classList.toggle("gizli", ayni);
      hata.goster("");
    };
    const secenek = (deger, baslik, aciklama) => {
      const r = el("input", { type: "radio", name: "geri-sifre", value: deger, checked: deger === "ayri" });
      r.addEventListener("change", () => { secimDokunuldu = true; secimUygula(); });
      return el("label", { class: "secenek" }, r, el("div", null, el("b", null, baslik), el("span", null, aciklama)));
    };
    const yenidenAra = async () => {
      hata.goster("");
      try {
        bilgisayarsiz = false;
        bilgiUygula(await api("/api/geri-yukleme/ara", {}));
      } catch (e) {
        hata.goster(e.message);
      }
    };
    const bilgisayarsizDevam = () => {
      bilgisayarsiz = true;
      bilgiUygula(bilgi);
      sifre.focus();
    };
    const bulunamadi = el("div", { class: "geri-bulunamadi gizli" },
      el("div", { class: "uyari-kutusu" }, ikon("uyari"),
        el("div", null,
          el("b", null, t("Hesabın açık olduğu cihaz bulunamadı.")),
          el("ul", null,
            el("li", null, t("Bilgisayarında AND açık olmalı (şifrenle giriş yapılmış).")),
            el("li", null, t("İki cihaz aynı Wi-Fi'a bağlı olmalı.")),
            el("li", null, t("Bilgisayardaki AND güncel olmalı; eski sürümler hesabı veremez.")),
            el("li", null, t("Bilgisayarın güvenlik duvarı AND için izin sorarsa izin ver."))))),
      el("button", { class: "dugme birincil genis", type: "button", on: { click: yenidenAra } }, ikon("yenile"), t("Yeniden ara")),
      el("div", { class: "geri-bilgisayarsiz" },
        el("button", { class: "baglanti-dugme", type: "button", on: { click: bilgisayarsizDevam } }, t("Bilgisayar olmadan devam et")),
        el("div", { class: "alan-not" }, t("Bilgisayar olmadan devam edersen adın ağdaki konu ve yanıtlarından öğrenilir; şifren diğer cihazla karşılaştırılamaz."))));
    const sifreBolumu = el("div", null,
      el("div", { class: "secenekler", role: "radiogroup", "aria-label": t("Bu cihazda") },
        secenek("ayni", t("İki cihazda aynı şifre"), t("Bilgisayarında ya da diğer cihazında AND'ı açtığın şifreyi yaz; bu cihazda da onunla girersin.")),
        secenek("ayri", t("İki cihazda farklı şifre"), t("Bu cihaz için yeni bir şifre belirle; diğer cihazdaki şifren değişmez."))),
      uyari,
      sifreKutusu,
      tekrarKutusu);
    let yedekZamanlayici = null;
    // bilgiUygula, sunucudan gelen bilgiyi (ad ve diğer cihaz durumu)
    // formu yeniden kurmadan uygular; yazılan şifreler korunur.
    const bilgiUygula = (b) => {
      if (!b || !form.isConnected) return;
      const oncekiSoruluyor = sifreSoruluyor();
      bilgi = b;
      D.geriBilgi = b;
      bosalt(adSatiri, b.ad ? el("b", null, b.ad) : null);
      clearTimeout(yedekZamanlayici);
      switch (b.bilgisayar) {
        case "araniyor":
          bosalt(durumSatiri, el("div", { class: "donen kucuk" }), el("span", null, t("Aynı ağda bu hesabın açık olduğu cihaz aranıyor…")));
          // Olay kaçarsa (bağlantı koptuysa) durum yine de sorulur.
          yedekZamanlayici = setTimeout(async () => {
            try { if (form.isConnected) bilgiUygula(await api("/api/geri-yukleme/bilgi")); } catch { /* olay beklenir */ }
          }, 10000);
          break;
        case "bulundu":
          bosalt(durumSatiri, ikon("tamam"), el("span", null, tf("Adın ve hesabın %s cihazından alındı.", b.gonderen || "?")));
          break;
        case "yok":
          // Uyarı açıkken ayrıntı uyarıdadır; bilgisayar olmadan devam
          // edilince burada kısaca kalır.
          bosalt(durumSatiri, bilgisayarsiz
            ? [el("span", null, t("Hesabın açık olduğu cihaz bulunamadı."), " ",
                el("button", { class: "baglanti-dugme", type: "button", on: { click: yenidenAra } }, t("Yeniden ara"))),
              b.ad ? null : el("div", { class: "cok-soluk" }, t("Görünen adın, AND açılınca ağdaki konu ve yanıtlarından alınır."))]
            : null);
          break;
        default:
          bosalt(durumSatiri, b.ad ? null : el("span", { class: "cok-soluk" }, t("Görünen adın, AND açılınca ağdaki konu ve yanıtlarından alınır.")));
      }
      durumSatiri.classList.toggle("bulundu", b.bilgisayar === "bulundu");
      const soruluyor = sifreSoruluyor();
      bulunamadi.classList.toggle("gizli", b.bilgisayar !== "yok" || bilgisayarsiz);
      sifreBolumu.classList.toggle("gizli", !soruluyor);
      dugme.classList.toggle("gizli", !soruluyor);
      // Diğer cihaz bulununca, kullanıcı seçime dokunmadıysa "aynı şifre"
      // öne çıkar: bilgisayarındaki şifreyle girer.
      if (b.bilgisayar === "bulundu" && !secimDokunuldu) {
        form.querySelector("input[name=geri-sifre][value=ayni]").checked = true;
      }
      secimUygula();
      if (soruluyor && !oncekiSoruluyor) sifre.focus();
    };
    const form = el("form", { class: "kart" },
      el("h2", null, t("Adın ve şifren")),
      el("p", { class: "aciklama" }, t("Kimliğin kurtarma kodundan yeniden üretildi. Adın, hesabın açık olduğu diğer cihazından alınır; şifre için birini seç.")),
      el("div", { class: "kimlik-ozeti" }, ikon("profil"),
        el("div", { class: "kimlik-ozeti-ic" },
          adSatiri,
          el("div", { class: "es-aralikli" }, bilgi.kimlik || ""),
          el("div", { class: "cok-soluk" }, bilgi.eslesmeMetni || ""),
          durumSatiri)),
      hata,
      bulunamadi,
      sifreBolumu,
      el("div", { class: "dugme-satiri" },
        el("button", { class: "dugme", type: "button", on: { click: () => geriYuklemeyeGec(true) } }, ikon("geri"), tb("koda dön")),
        dugme));
    gonderilebilir(form, dugme, async () => {
      if (!sifreSoruluyor()) return;
      hata.goster("");
      const ayni = ayniSecili();
      const tekrarYok = ayni && bulundu();
      try {
        const r = await asamaIste("/api/geri-yukleme/kaydet", { ayni, sifre: sifre.value, tekrar: tekrarYok ? "" : tekrar.value });
        if (r.onayGerekli) {
          bosalt(uyari, ikon("uyari"), el("div", null, r.uyari));
          uyari.classList.remove("gizli");
          return;
        }
        D.geriBilgi = null;
        geriDinleyici = null;
        ciz();
      } catch (e) {
        hata.goster(e.message);
        bekletmeUygula(dugme, e.bekle);
        if (e.durum === 401) { sifre.value = ""; sifre.focus(); }
      }
    });
    geriDinleyici = (b) => { if (D.asama === "geri-form") bilgiUygula(b); };
    girisSayfasi(form);
    bilgiUygula(bilgi);
  }

  // ── Bilgisayardan bağla (bu cihaz hesabı alıyor) ─────────────────────
  // Adımlar: aynı ağdaki cihazı bul (ya da adresini yaz) → iki ekrandaki
  // kodu karşılaştır, diğer cihazda onayla → diğer cihazdaki şifreyi yaz,
  // aynı şifreyi kullan ya da bu cihaza yeni bir şifre belirle.

  const ESLE = { bulunanlar: null, araniyor: false, aramaHatasi: "" };
  let esleZamanlayici = null;

  async function esleyeGec(geri) {
    try {
      Object.assign(ESLE, { bulunanlar: null, araniyor: false, aramaHatasi: "" });
      await asamaIste("/api/esle", { geri: !!geri });
      ciz();
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  async function esleAra() {
    if (ESLE.araniyor) return;
    ESLE.araniyor = true;
    if (D.asama === "esle") esleCiz();
    try {
      ESLE.bulunanlar = (await api("/api/esle/ara", {})).bulunanlar || [];
      ESLE.aramaHatasi = "";
    } catch (e) {
      ESLE.bulunanlar = [];
      ESLE.aramaHatasi = e.message;
    } finally {
      ESLE.araniyor = false;
    }
    if (D.asama === "esle") esleCiz();
  }

  async function esleCiz() {
    clearTimeout(esleZamanlayici);
    let d;
    try { d = await api("/api/esle/durum"); } catch (e) { bildir(e.message, "hata"); return; }
    if (D.asama !== "esle") return;
    if (d.durum === "bekliyor") {
      // Canlı olay kaçırılırsa diye arada bir sorulur.
      esleZamanlayici = setTimeout(() => { if (D.asama === "esle") esleCiz(); }, 2500);
      return esleKodEkrani(d);
    }
    if (d.durum === "geldi") return esleSifreEkrani(d);
    return esleBulEkrani(d);
  }

  function esleBulEkrani(d) {
    const hata = hataAlani();
    const adres = el("input", { class: "girdi es-aralikli", placeholder: "192.168.1.20:52341", autocomplete: "off", spellcheck: "false",
      inputmode: "url", autocapitalize: "off", autocorrect: "off", enterkeyhint: "go" });
    const baglanDugmesi = el("button", { class: "dugme birincil genis", type: "submit" }, ikon("ag"), t("Bağlan"));
    const baglan = async (hedef) => {
      hata.goster("");
      try {
        await api("/api/esle/baglan", { adres: hedef });
        esleCiz();
      } catch (e) {
        hata.goster(e.message);
      }
    };
    let liste;
    if (ESLE.araniyor || ESLE.bulunanlar === null) {
      liste = el("div", { class: "esle-araniyor" }, el("div", { class: "donen kucuk" }), t("Aynı ağdaki cihazlar aranıyor…"));
    } else if (ESLE.bulunanlar.length) {
      liste = el("div", { class: "esle-liste" }, ESLE.bulunanlar.map((b) => el("button", { class: "esle-cihaz", type: "button", on: { click: () => baglan(b.adres) } },
        ikon("masaustu"), el("div", null, el("b", null, b.ad), el("span", { class: "es-aralikli" }, b.adres)))));
    } else {
      liste = el("div", { class: "esle-bos" }, ESLE.aramaHatasi || t("Aynı ağda Cihaz ekle'si açık bir cihaz bulunamadı."));
    }
    const form = el("form", { class: "kart" },
      el("h2", null, t("Diğer cihazındaki hesapla gir")),
      el("p", { class: "aciklama" }, t("Hesabının olduğu cihazda AND'ı aç ve Ayarlar › Hesap › Cihaz ekle'ye dokun. İki cihaz aynı Wi-Fi'da olmalı.")),
      hata,
      d.durum === "red" ? el("div", { class: "uyari-kutusu" }, ikon("uyari"), el("div", null, t("Diğer cihazda istek reddedildi."))) : null,
      d.durum === "hata" && d.metin ? el("div", { class: "uyari-kutusu" }, ikon("uyari"), el("div", null, d.metin)) : null,
      el("div", { class: "esle-baslik" }, el("span", null, t("Aynı ağdaki cihazlar")),
        el("button", { class: "baglanti-dugme", type: "button", disabled: ESLE.araniyor, on: { click: () => esleAra() } }, ikon("yenile"), t("Yeniden ara"))),
      liste,
      alan(t("Ya da diğer cihazda görünen adresi yaz"), adres),
      baglanDugmesi,
      d.kimlikVar ? el("div", { class: "bilgi-kutusu" }, ikon("bilgi"), el("div", null, t("Bu cihazdaki kimlik dosyası silinmez; yanına yedek olarak alınır."))) : null,
      el("div", { class: "kart-alt" },
        el("button", { class: "baglanti-dugme", type: "button", on: { click: () => esleyeGec(true) } }, tb("geri"))));
    gonderilebilir(form, baglanDugmesi, () => baglan(adres.value));
    girisSayfasi(form);
    if (ESLE.bulunanlar === null && !ESLE.araniyor) esleAra();
  }

  function esleKodEkrani(d) {
    const kart = el("div", { class: "kart" },
      el("h2", null, t("Kodları karşılaştır")),
      el("p", { class: "aciklama" }, t("Diğer cihazda da aynı kod görünüyor olmalı. Aynıysa orada Onayla'ya dokun; farklıysa reddet.")),
      el("div", { class: "esle-kod", "aria-label": d.kod }, d.kod),
      el("div", { class: "esle-araniyor" }, el("div", { class: "donen kucuk" }), t("Diğer cihazdan onay bekleniyor…")),
      el("div", { class: "kart-alt" },
        el("button", { class: "baglanti-dugme", type: "button", on: { click: () => esleyeGec(true) } }, tb("vazgeç"))));
    girisSayfasi(kart);
  }

  function esleSifreEkrani(d) {
    const sifre = sifreGirdisi(t("şifre"));
    const yeni = sifreGirdisi(t("yeni şifre"));
    const tekrar = sifreGirdisi(t("yeni şifre (tekrar)"));
    const guc = gucGostergesi(yeni);
    const yeniAlanlari = el("div", { class: "gizli" }, sifreAlani(yeni, guc), alan(t("Yeni şifre (tekrar)"), tekrar));
    yeniAlanlari.querySelector("label").textContent = t("Bu cihazın şifresi");
    const secenek = (deger, baslik, aciklama, secili) => {
      const r = el("input", { type: "radio", name: "esle-sifre", value: deger, checked: secili });
      r.addEventListener("change", () => yeniAlanlari.classList.toggle("gizli", deger !== "ayri"));
      return el("label", { class: "secenek" }, r, el("div", null, el("b", null, baslik), el("span", null, aciklama)));
    };
    const hata = hataAlani();
    const dugme = el("button", { class: "dugme birincil genis", type: "submit" }, ikon("kilit"), t("Hesabı bu cihaza al"));
    const form = el("form", { class: "kart" },
      el("h2", null, t("Şifreni yaz")),
      el("p", { class: "aciklama" }, tf("%s cihazında AND'ı açarken kullandığın şifreyi yaz.", d.gonderen || "?")),
      el("div", { class: "kimlik-ozeti" }, ikon("profil"),
        el("div", null, el("div", null, el("b", null, d.ad || t("(adsız)"))), el("div", { class: "es-aralikli" }, d.kimlik || ""))),
      hata,
      alan(t("Diğer cihazdaki şifren"), sifre),
      el("div", { class: "secenekler", role: "radiogroup", "aria-label": t("Bu cihazda") },
        secenek("ayni", t("Aynı şifreyi kullan"), t("Bu cihazda da aynı şifreyle açarsın."), true),
        secenek("ayri", t("Bu cihaz için yeni şifre belirle"), t("Diğer cihazdaki şifren değişmez."), false)),
      yeniAlanlari,
      dugme,
      el("div", { class: "kart-alt" },
        el("button", { class: "baglanti-dugme", type: "button", on: { click: () => esleyeGec(true) } }, tb("vazgeç"))));
    gonderilebilir(form, dugme, async () => {
      hata.goster("");
      const ayri = form.querySelector("input[name=esle-sifre]:checked").value === "ayri";
      try {
        await asamaIste("/api/esle/kaydet", { sifre: sifre.value, ayri, yeni: ayri ? yeni.value : "", tekrar: ayri ? tekrar.value : "" });
        ciz();
      } catch (e) {
        hata.goster(e.message);
        bekletmeUygula(dugme, e.bekle);
        if (e.durum === 401) { sifre.value = ""; sifre.focus(); }
      }
    });
    girisSayfasi(form);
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
    bosalt(kok(), el("div", { class: "baslatiliyor" },
      el("div", null,
        el("div", { class: "donen" }),
        el("p", null, t("AND başlatılıyor…")),
        el("p", { id: "baslatiliyor-adim", class: "baslatiliyor-adim" }, D.baslangicAdimi || ""))));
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
      const menu = eklentiMenusu(e.ad);
      const calis = eklentiCalisiyor(e.ad)
        ? el("i", { class: "calisiyor", title: t("Çalışıyor"), "aria-label": t("Çalışıyor") }) : null;
      if (!menu.length) {
        return el("button", { class: "nav" + (etkin ? " etkin" : ""), "aria-current": etkin ? "page" : undefined, title: e.etiket, on: { click: () => eklentiGoster(e.ad) } },
          ikon(ikonAd), el("span", null, e.etiket), calis);
      }
      const kapali = !!D.kapaliMenuler[e.ad];
      const satir = el("div", { class: "nav-satir" + (etkin ? " etkin" : "") },
        el("button", {
          class: "nav", "aria-current": etkin ? "page" : undefined, title: e.etiket,
          on: { click: () => eklentiGoster(e.ad) },
        }, ikon(ikonAd), el("span", null, e.etiket), calis),
        el("button", {
          class: "nav-ok" + (kapali ? " kapali" : ""), type: "button",
          "aria-expanded": String(!kapali), "aria-label": e.etiket,
          on: { click: () => { D.kapaliMenuler[e.ad] = !kapali; kapaliMenuleriKaydet(); gezinmeCiz(); } },
        }, ikon("asagi")));
      if (kapali) return satir;
      const s = A[e.ad];
      return [satir, el("div", { class: "alt-gezinme" }, menu.map((m) => el("button", {
        class: "alt-nav" + (etkin && s.menuSecili === m.id ? " etkin" : ""), title: m.etiket,
        on: { click: () => eklentiMenusuAc(e.ad, m.id) },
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
          class: "nav-ok" + (forumKapali ? " kapali" : ""), type: "button",
          "aria-expanded": String(!forumKapali), "aria-label": t("Forum"),
          on: { click: () => { D.kapaliMenuler.forum = !forumKapali; kapaliMenuleriKaydet(); gezinmeCiz(); } },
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
  }


  function durumuGuncelle() {
    if (!durumAlani) return;
    const d = D.durum || {};
    const esler = d.esler || 0;
    // Durum çubuğu: ağın durumu, eş sayısı, son senkron ve sürüm.
    const parca = (ozellik, ...c) => el("span", { class: "parca", ...ozellik }, c);
    const nokta = esler === 0 ? "uyari" : d.erisimDurum === "iyi" ? "iyi" : d.erisimDurum === "uyari" ? "uyari" : "";
    bosalt(durumAlani,
      parca({ title: t("Erişilebilirlik") }, el("span", { class: "nokta " + nokta }), esler > 0 ? (d.erisim || t("Erişilebilirlik")) : t("ağa bağlanıyor…")),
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
    if (g === "ayarlar" && ayarSekmeleri().some((s) => s[0] === alt)) D.ayarSekmesi = alt;
    if (g === "hakkinda" && HAKKINDA_SEKMELERI.some((s) => s[0] === alt)) D.hakkindaSekmesi = alt;
  }

  function gorunumCiz() {
    if (!D.gorunum) { git("forum"); return; }
    if (D.gorunum !== "ayarlar") clearInterval(agZamanlayici);
    arayuzGorunumDegisti();
    // Ekran değişirken kısa bir geçiş (hareket azaltılmışsa yok).
    gorunumAlani.classList.remove("gecis");
    void gorunumAlani.offsetWidth;
    gorunumAlani.classList.add("gecis");
    switch (D.gorunum) {
      case "forum": return forumCiz();
      case "bildirimler": return bildirimlerCiz();
      case "ayarlar": return ayarlarCiz();
      case "hakkinda": return hakkindaCiz();
      case "eklenti": return eklentiCiz();
      default: return forumCiz();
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
    return svgEl("svg", { class: "bos-harita", viewBox: "0 0 176 64", "aria-hidden": "true" },
      svgEl("path", { class: "hat hat-yan", d: "M4 14H172" }),
      svgEl("path", { class: "hat hat-ana", d: "M4 54H40L62 32H172" }),
      [[30, 14], [146, 14], [24, 54], [140, 32]].map(([x, y]) => svgEl("circle", { class: "durak", cx: x, cy: y, r: 3.5 })),
      svgEl("circle", { class: "merkez", cx: 92, cy: 32, r: 21 }),
      svgEl("svg", { class: "simge", x: 80, y: 20, width: 24, height: 24, viewBox: "0 0 24 24" }, svgEl("path", { d: IKONLAR[ikonAd] || "" })));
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
      if (D.gorunum === "ayarlar" && D.ayarSekmesi === "sistem") sayfaCiz();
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
    bosalt(kok(), el("div", { class: "baslatiliyor" }, el("div", null, el("img", { class: "acilis-logo", src: "logo.png", alt: "" }), el("p", null, t("AND kapanıyor…")))));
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
        katman.remove();
      } catch (e) {
        bildir(e.message, "hata");
      }
    });
    for (const eski of document.querySelectorAll(".kurallar")) eski.remove();
    document.body.append(katman);
    setTimeout(sonaGeldi, 50);
  }

  // ── Forum ─────────────────────────────────────────────────────────────
  //
  // Forum bir eklentidir (Eklentiler/forum): ekranını eklenti çizer. AND
  // Ctrl+K'deki konu araması için konu özetini (GET /api/forum) okur ve
  // bağlantıları eklentiye "git" olarak iletir (kategori:<ad>, konu:<id>).

  // ── Forum ─────────────────────────────────────────────────────────────

  function yanitTaslaklariniKaydet() {
    try { localStorage.setItem("and.yanitTaslaklari", JSON.stringify(D.forum.taslaklar)); } catch {}
  }
  function konuTaslaklariniKaydet() {
    try { localStorage.setItem("and.konuTaslaklari", JSON.stringify(D.forum.konuTaslaklari)); } catch {}
  }

  async function forumYukle() {
    const q = D.forum.kategori ? "?kategori=" + encodeURIComponent(D.forum.kategori) : "";
    D.forum.veri = await api("/api/forum" + q);
  }

  function iskeletSatirlari(n) {
    return Array.from({ length: n }, () => el("div", { class: "iskelet-satir" },
      el("span", { class: "iskelet k1" }), el("span", { class: "iskelet k2" }), el("span", { class: "iskelet k3" })));
  }

  let forumCizSayac = 0;
  async function forumCiz() {
    const nesil = ++forumCizSayac;
    const guncel = () => nesil === forumCizSayac && D.gorunum === "forum";
    const iskelet = setTimeout(() => {
      if (!guncel()) return;
      bosalt(gorunumAlani, el("div", { class: "forum" },
        el("div", { class: "sutun" }, el("div", { class: "sutun-ust" }, el("span", { class: "iskelet baslik-iskelet" })), iskeletSatirlari(6)),
        el("section", { class: "detay" })));
    }, 150);
    try {
      await forumYukle();
    } catch (e) {
      clearTimeout(iskelet);
      if (guncel()) bosalt(gorunumAlani, bosDurum("uyari", t("Forum yüklenemedi."), e.message));
      return;
    } finally {
      clearTimeout(iskelet);
    }
    if (!guncel()) return;
    gezinmeCiz();
    const v = D.forum.veri;

    const katSecimi = el("select", { class: "baslik-secimi", "aria-label": t("Kategori"), on: { change: () => kategoriSec(katSecimi.value) } },
      el("option", { value: "" }, t("Tüm konular")),
      v.kategoriler.map((k) => el("option", { value: k.ad }, k.sayi ? k.etiket + " (" + k.sayi + ")" : k.etiket)));
    katSecimi.value = D.forum.kategori;

    const arama = el("input", { class: "girdi", type: "search", placeholder: t("Konularda ara"), value: D.forum.arama,
      on: { input: () => { D.forum.arama = arama.value; konuListesiCiz(); } } });

    const yeniKonu = el("button", { class: "dugme birincil kucuk", on: { click: yeniKonuPenceresi } }, ikon("arti"), tb("yeni konu"));

    D.forum.listeAlani = el("div", { class: "kaydirma", role: "list" });
    D.forum.detayAlani = el("section", { class: "detay" });
    D.forum.kokAlani = el("div", { class: "forum" + (D.forum.secili ? " konu-acik" : "") },
      el("div", { class: "sutun" },
        el("div", { class: "sutun-ust" }, el("label", { class: "baslik-sarmal" }, katSecimi, ikon("asagi")), yeniKonu),
        el("div", { class: "arama" }, ikon("ara"), arama),
        D.forum.listeAlani),
      D.forum.detayAlani);

    bosalt(gorunumAlani, D.forum.kokAlani);
    konuListesiCiz();
    if (D.forum.secili) konuAc(D.forum.secili, true);
    else bosalt(D.forum.detayAlani, bosDurum("forum", t("Bir konu seç"), t("Konuları ve yanıtları burada okursun; yanıtın eşler arasında imzalı olarak yayılır.")));
  }

  function kategoriSec(ad) {
    D.forum.kategori = ad;
    D.forum.secili = null;
    adresiYaz();
    forumCiz();
  }

  function forumListeyeDon() {
    D.forum.secili = null;
    D.forum.konu = null;
    D.forum.cizilen = null;
    if (D.forum.kokAlani) D.forum.kokAlani.classList.remove("konu-acik");
    if (D.forum.listeAlani) {
      for (const s of D.forum.listeAlani.querySelectorAll(".konu-satiri")) s.classList.remove("etkin");
    }
    if (D.forum.detayAlani) {
      bosalt(D.forum.detayAlani, bosDurum("forum", t("Bir konu seç"), t("Konuları ve yanıtları burada okursun; yanıtın eşler arasında imzalı olarak yayılır.")));
    }
    adresiYaz();
  }

  function konuListesiCiz() {
    const v = D.forum.veri;
    if (!v || !D.forum.listeAlani) return;
    const aranan = D.forum.arama.trim().toLocaleLowerCase(DIL);
    const konular = aranan ? v.konular.filter((k) => (k.baslik + " " + k.yazar + " " + k.kategoriAd).toLocaleLowerCase(DIL).includes(aranan)) : v.konular;
    if (!konular.length) {
      bosalt(D.forum.listeAlani, aranan
        ? bosDurum("ara", t("Eşleşen konu yok"))
        : bosDurum("forum", t("Henüz konu yok"), t("Eşlerden gelen konular burada görünür. Forum konuları 5 gün sonra kendiliğinden silinir.")));
      return;
    }
    bosalt(D.forum.listeAlani, konular.map((k) => el("button", {
      class: "konu-satiri" + (D.forum.secili === k.id ? " etkin" : ""), role: "listitem", "data-id": k.id,
      on: { click: () => konuAc(k.id) },
    },
      D.forum.kategori ? null : el("div", { class: "konu-kategori" }, k.kategoriAd),
      el("div", { class: "baslik" }, k.baslik),
      el("div", { class: "meta" },
        el("span", { class: "yazar" + (k.kendi ? " kendi" : "") }, k.yazar || t("adsız")),
        k.rol ? el("span", { class: "rozet rol" }, k.rol) : null,
        zamanEtiketi(k.sonEtkinlik, "zaman"),
        el("span", { class: "yanit-sayisi" + (k.yanit ? "" : " sifir"), title: t("Yanıtlar") }, ikon("sohbet"), String(k.yanit))))));
  }

  async function konuAc(id, sessiz) {
    D.forum.secili = id;
    if (D.forum.kokAlani) D.forum.kokAlani.classList.add("konu-acik");
    adresiYaz();
    if (D.forum.listeAlani) {
      for (const s of D.forum.listeAlani.querySelectorAll(".konu-satiri")) s.classList.toggle("etkin", s.getAttribute("data-id") === id);
    }
    let k;
    try {
      k = await api("/api/forum/konu?id=" + encodeURIComponent(id));
    } catch (e) {
      if (!sessiz) bildir(e.message, "hata");
      forumListeyeDon();
      return;
    }
    if (D.forum.secili !== id || D.gorunum !== "forum") return;
    D.forum.konu = k;
    konuDetayCiz(k);
    // Bu konunun okunmamış yanıt bildirimlerini okundu işaretle.
    api("/api/bildirim/okundu", { kaynak: "forum", grup: "forum-yanit:" + id }).then((r) => {
      if (r && typeof r.okunmamis === "number") { D.bildirimler.okunmamis = r.okunmamis; gezinmeCiz(); }
    }).catch(() => {});
  }

  function konuDetayCiz(k) {
    const kaydirma = D.forum.detayAlani.querySelector(".detay-govde");
    const altta = kaydirma && kaydirma.scrollTop + kaydirma.clientHeight >= kaydirma.scrollHeight - 40;
    const eskiKonum = kaydirma ? kaydirma.scrollTop : 0;
    const ayniKonu = D.forum.cizilen === k.konu.id;
    // Aynı konu canlı yenileniyorsa yanıt kutusu (odak, imleç, mobil klavye)
    // korunur; yalnızca araç çubuğu ve yanıt listesi değiştirilir.
    const eskiArac = ayniKonu ? D.forum.detayAlani.querySelector(".detay-arac") : null;
    const eskiYazmaKutusu = ayniKonu ? D.forum.detayAlani.querySelector(".yazma") : null;
    const yerindeGuncelle = !!(kaydirma && eskiArac && eskiYazmaKutusu);

    const yazma = yerindeGuncelle ? eskiYazmaKutusu.querySelector("textarea")
      : el("textarea", { class: "metin-alani", placeholder: t("Yanıtını yaz…"), value: D.forum.taslaklar[k.konu.id] || "" });
    const sayac = el("span", { class: "sayac" });
    const gonder = el("button", { class: "dugme birincil", on: { click: () => yanitGonder(k.konu.id, yazma, gonder) } }, ikon("gonder"), tb("gönder"));
    const sayacGuncelle = () => {
      const bayt = new TextEncoder().encode(yazma.value).length;
      sayac.textContent = bayt + " / " + k.sinir;
      sayac.classList.toggle("asim", bayt > k.sinir);
      if (yazma.value) D.forum.taslaklar[k.konu.id] = yazma.value;
      else delete D.forum.taslaklar[k.konu.id];
      yanitTaslaklariniKaydet();
    };
    if (!yerindeGuncelle) {
      yazma.addEventListener("input", sayacGuncelle);
      yazma.addEventListener("keydown", (e) => {
        if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) { e.preventDefault(); gonder.click(); }
      });
      sayacGuncelle();
    }

    const geriDugme = el("button", {
      type: "button", class: "ikon-dugme forum-geri", title: tb("geri"), "aria-label": tb("geri"),
      on: { click: forumListeyeDon },
    }, ikon("geri"));
    const silDugme = k.konu.silinebilir
      ? el("button", {
        type: "button", class: "dugme kucuk", title: t("Konuyu sil"),
        on: { click: () => konuSilIstegi(k.konu.id) },
      }, t("Sil"))
      : null;

    const aracKonu = el("span", { class: "arac-konu", "aria-hidden": "true" }, ikon("asagi", "arac-ayrac"), el("span", null, k.konu.baslik));
    const arac = el("div", { class: "detay-arac" },
      geriDugme,
      el("button", { class: "kirinti", title: k.konu.kategoriAd, on: { click: () => kategoriSec(k.konu.kategori) } }, ikon("forum"), k.konu.kategoriAd),
      aracKonu,
      el("span", { class: "yanit-sayisi" + (k.yanitlar.length ? "" : " sifir"), title: t("Yanıtlar") }, ikon("sohbet"), String(k.yanitlar.length)),
      silDugme,
      el("button", { class: "dugme kucuk", on: { click: () => { yazma.focus(); yazma.scrollIntoView({ block: "nearest" }); } } }, ikon("yanitla"), tb("yanıtla")));

    const baslik = el("h1", null, k.konu.baslik);
    const govde = el("div", { class: "detay-govde" },
      el("div", { class: "okuma" },
        el("header", { class: "detay-ust" },
          baslik,
          el("div", { class: "konu-yazar" }, avatar(k.konu.yazar, k.konu.yazarKisa, "kucuk"), yazarSatiri(k.konu))),
        el("article", { class: "ana-metin" }, govdeCiz(k.govde)),
        el("h2", { class: "yanitlar-basligi" }, k.yanitlar.length ? tf("Yanıtlar (%d)", k.yanitlar.length) : t("Henüz yanıt yok")),
        k.yanitlar.length ? el("ol", { class: "izlek" }, k.yanitlar.map((y) => el("li", { class: "yanit" + (y.kendi ? " kendi" : "") },
          avatar(y.yazar, y.yazarKisa, "kucuk"),
          el("div", { class: "icerik" }, yazarSatiri(y, yanitSilDugmesi(y, k.konu.id)), govdeCiz(y.govde))))) : null));

    if (yerindeGuncelle) {
      eskiArac.replaceWith(arac);
      kaydirma.replaceWith(govde);
    } else {
      bosalt(D.forum.detayAlani,
        arac,
        govde,
        el("div", { class: "yazma" }, yazma,
          el("div", { class: "yazma-alt" }, yazmaIpuclari(), sayac, gonder)));
    }
    if (D.forum.gozlemci) D.forum.gozlemci.disconnect();
    D.forum.gozlemci = new IntersectionObserver(([g]) => aracKonu.classList.toggle("gorunur", !g.isIntersecting), { root: govde });
    D.forum.gozlemci.observe(baslik);
    if (ayniKonu) govde.scrollTop = altta ? govde.scrollHeight : eskiKonum;
    D.forum.cizilen = k.konu.id;
  }

  function yazmaIpuclari() {
    return el("div", { class: "ipuclari" },
      el("span", { class: "ipucu" }, el("kbd", null, "Ctrl"), el("kbd", null, "Enter"), t("gönderir")),
      el("span", { class: "ipucu" }, el("code", null, "[code]…[/code]"), t("kod bloğu")));
  }

  async function yanitGonder(konu, yazma, dugme) {
    const metin = yazma.value.trim();
    if (!metin) { bildir(t("Yanıt boş olamaz"), "hata"); return; }
    dugme.disabled = true;
    try {
      await api("/api/forum/yanit", { konu, metin });
      yazma.value = "";
      yazma.dispatchEvent(new Event("input"));
      await konuAc(konu, true);
      const g = D.forum.detayAlani && D.forum.detayAlani.querySelector(".detay-govde");
      if (g) g.scrollTop = g.scrollHeight;
      bildir(t("Yanıtın gönderildi."), "iyi");
    } catch (e) {
      bildir(e.message, "hata");
    } finally {
      dugme.disabled = false;
    }
  }

  async function konuSilIstegi(id) {
    if (!await onayla(t("Konuyu sil"), el("p", null, t("Bu konu silinsin mi?")), t("Sil"))) return;
    try {
      await api("/api/forum/sil", { id });
      delete D.forum.taslaklar[id];
      yanitTaslaklariniKaydet();
      bildir(t("Konu silindi."), "iyi");
      forumListeyeDon();
      await forumCiz();
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  // yanitSilDugmesi: kurucu ve moderatörler her yanıtı silebilir (sunucu
  // "silinebilir" ile bildirir); öbürlerinde düğme yok.
  function yanitSilDugmesi(y, konu) {
    if (!y.silinebilir) return null;
    return el("button", {
      type: "button", class: "dugme kucuk yanit-sil", title: t("Yanıtı sil"),
      on: { click: () => yanitSilIstegi(y.id, konu) },
    }, t("Sil"));
  }

  async function yanitSilIstegi(id, konu) {
    if (!await onayla(t("Yanıtı sil"), el("p", null, t("Bu yanıt herkesten silinsin mi?")), t("Sil"))) return;
    try {
      await api("/api/forum/sil", { id });
      bildir(t("Yanıt silindi."), "iyi");
      if (D.forum.secili === konu) await konuAc(konu, true);
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  // moderatorDugmesi: yalnızca kurucu, profil penceresinden birini moderatör
  // yapar ya da moderatörlüğünü alır.
  function moderatorDugmesi(p, kapat) {
    if (!p.atayabilir) return null;
    const ver = !p.moderator;
    return el("button", {
      class: "dugme", on: {
        click: async () => {
          const soru = ver
            ? tf("%s moderatör olsun mu? Forumdaki konuları ve yanıtları silebilecek.", p.ad || p.kisa)
            : tf("%s artık moderatör olmasın mı?", p.ad || p.kisa);
          if (!await onayla(ver ? t("Moderatör yap") : t("Moderatörlüğü al"), el("p", null, soru), ver ? t("Moderatör yap") : t("Moderatörlüğü al"))) return;
          try {
            await api("/api/moderator", { anahtar: p.anahtar, ver });
            bildir(ver ? tf("%s artık moderatör.", p.ad || p.kisa) : tf("%s artık moderatör değil.", p.ad || p.kisa), "iyi");
            kapat();
            await forumYukle();
            if (D.gorunum === "forum") konuListesiCiz();
            if (D.forum.secili && D.gorunum === "forum") await konuAc(D.forum.secili, true);
          } catch (e) {
            bildir(e.message, "hata");
          }
        },
      },
    }, ikon("kalkan"), ver ? t("Moderatör yap") : t("Moderatörlüğü al"));
  }

  async function yazarProfiliniGoster(anahtar, ad) {
    try {
      const p = await api("/api/forum/profil?anahtar=" + encodeURIComponent(anahtar) + (ad ? "&ad=" + encodeURIComponent(ad) : ""));
      const alanlar = [];
      if (p.durum) alanlar.push(el("p", { class: "on-durum" }, p.durum));
      if (p.bio) alanlar.push(el("p", { class: "on-bio" }, p.bio));
      if (p.baglanti) {
        const adres = /^https?:\/\//i.test(p.baglanti) ? p.baglanti : "https://" + p.baglanti;
        alanlar.push(el("p", { class: "on-baglanti" }, el("a", {
          href: "#", on: { click: (e) => { e.preventDefault(); disariAc(adres); } },
        }, p.baglanti)));
      }
      if (p.etiketler && p.etiketler.length) {
        alanlar.push(el("div", { class: "on-etiketler" }, p.etiketler.map((et) => el("span", { class: "rozet kategori" }, et))));
      }
      if (!alanlar.length) alanlar.push(el("p", { class: "paragraf soluk" }, t("Henüz profil bilgisi yok.")));
      const kapat = pencereAc({
        baslik: p.ad || t("adsız"),
        govde: el("div", { class: "on-kart" },
          el("div", { class: "on-ust" }, avatar(p.ad, p.anahtar, "buyuk"),
            el("div", null,
              el("div", { class: "on-ad" }, p.ad || t("adsız")),
              el("div", { class: "on-rozetler" },
                p.rol ? el("span", { class: "rozet rol" }, p.rol) : null,
                p.github ? el("span", { class: "rozet kategori" }, "GitHub: " + p.github) : null))),
          alanlar,
          el("div", { class: "istatistikler" },
            el("div", { class: "istatistik" }, el("b", null, String(p.konuSayisi || 0)), el("span", null, t("Konu"))),
            el("div", { class: "istatistik" }, el("b", null, String(p.yanitSayisi || 0)), el("span", null, t("Yanıt"))),
            el("div", { class: "istatistik" }, el("b", null, p.katilim ? new Date(p.katilim).toLocaleDateString(DIL) : "—"), el("span", null, t("İlk görülme")))),
          el("div", { class: "kimlik-satiri" },
            el("div", { class: "kimlik-ust" }, el("span", { class: "alan-etiket" }, t("Genel anahtar")),
              el("button", { class: "ikon-dugme", title: t("Kopyala"), "aria-label": t("Kopyala"), on: { click: () => kopyala(p.anahtar) } }, ikon("kopyala"))),
            el("code", null, p.anahtar))),
        dugmeler: [moderatorDugmesi(p, () => kapat()), el("button", { class: "dugme birincil", on: { click: () => kapat() } }, t("Kapat"))].filter(Boolean),
      });
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  let forumYenileme = null;
  let forumAcikKonuYenile = false;
  let forumSilinenler = new Set();
  function forumOlayi(o) {
    // Birleştirme penceresinde gelen tüm olaylar biriktirilir; son olay
    // öncekileri ezmesin (açık konunun yanıtı/silinmesi kaybolmasın).
    if (o && o.konu) {
      if (o.tur === "silindi") forumSilinenler.add(o.konu);
      if (o.konu === D.forum.secili) forumAcikKonuYenile = true;
    }
    clearTimeout(forumYenileme);
    forumYenileme = setTimeout(async () => {
      const silinenler = forumSilinenler;
      const acikYenile = forumAcikKonuYenile;
      forumSilinenler = new Set();
      forumAcikKonuYenile = false;
      try {
        await forumYukle();
        gezinmeCiz();
        if (D.gorunum !== "forum") return;
        konuListesiCiz();
        kategoriSecimiGuncelle();
        const secili = D.forum.secili;
        if (!secili) return;
        if (silinenler.has(secili)) {
          forumListeyeDon();
          return;
        }
        if (acikYenile) {
          let k;
          try {
            k = await api("/api/forum/konu?id=" + encodeURIComponent(secili));
          } catch {
            if (D.forum.secili === secili) forumListeyeDon();
            return;
          }
          if (D.forum.secili === secili && D.gorunum === "forum") {
            D.forum.konu = k;
            konuDetayCiz(k);
            if (!document.hidden) {
              api("/api/bildirim/okundu", { kaynak: "forum", grup: "forum-yanit:" + secili }).then((r) => {
                if (r && typeof r.okunmamis === "number") { D.bildirimler.okunmamis = r.okunmamis; gezinmeCiz(); }
              }).catch(() => {});
            }
          }
        }
      } catch { /* bir sonraki olayda yeniden denenir */ }
    }, 350);
  }

  // kategoriSecimiGuncelle, forum başlığındaki kategori seçicisinin konu
  // sayılarını yeniler (seçimi korur).
  function kategoriSecimiGuncelle() {
    const v = D.forum.veri;
    const secim = D.forum.kokAlani && D.forum.kokAlani.querySelector(".baslik-secimi");
    if (!v || !secim) return;
    const sayilar = new Map(v.kategoriler.map((k) => [k.ad, k]));
    for (const opt of secim.options) {
      const k = sayilar.get(opt.value);
      if (k) opt.textContent = k.sayi ? k.etiket + " (" + k.sayi + ")" : k.etiket;
    }
  }

  function forumAc(hedef) {
    if (hedef && hedef.startsWith("konu:")) {
      // Hedef konu listede görünsün: çakışan kategori/arama filtresi kaldırılır.
      D.forum.secili = hedef.slice(5);
      D.forum.kategori = "";
      D.forum.arama = "";
    } else if (hedef && hedef.startsWith("kategori:")) {
      D.forum.kategori = hedef.slice(9);
      D.forum.secili = null;
    }
    git("forum");
  }

  function yeniKonuPenceresi() {
    const v = D.forum.veri;
    if (!v) return;
    const kategori = el("select", { class: "secim" },
      el("option", { value: "" }, t("Kategori seç…")),
      v.kategoriler.map((k) => el("option", { value: k.ad }, k.etiket)));
    kategori.value = D.forum.kategori;
    const taslakAnahtar = () => kategori.value || "_genel";
    const ilkAnahtar = taslakAnahtar();
    const ilkTaslak = D.forum.konuTaslaklari[ilkAnahtar] || { baslik: "", metin: "" };
    const baslik = el("input", { class: "girdi", maxlength: "100", placeholder: t("Konunun başlığı"), value: ilkTaslak.baslik || "" });
    const baslikSayaci = el("span", { class: "alan-durum" }, [...baslik.value].length + " / 100");
    const metin = el("textarea", { class: "metin-alani", rows: "9", placeholder: t("Ne paylaşmak istiyorsun?"), value: ilkTaslak.metin || "" });
    const taslakKaydet = () => {
      const k = taslakAnahtar();
      if (baslik.value || metin.value) D.forum.konuTaslaklari[k] = { baslik: baslik.value, metin: metin.value };
      else delete D.forum.konuTaslaklari[k];
      konuTaslaklariniKaydet();
    };
    let oncekiAnahtar = ilkAnahtar;
    kategori.addEventListener("change", () => {
      const yeniAnahtar = taslakAnahtar();
      if (baslik.value || metin.value) {
        // Yazılan taslak yeni kategoriye taşınır; eski anahtarda hayalet kalmasın.
        delete D.forum.konuTaslaklari[oncekiAnahtar];
        taslakKaydet();
      } else {
        const ts = D.forum.konuTaslaklari[yeniAnahtar] || { baslik: "", metin: "" };
        baslik.value = ts.baslik || "";
        metin.value = ts.metin || "";
        baslikSayaci.textContent = [...baslik.value].length + " / 100";
      }
      oncekiAnahtar = yeniAnahtar;
    });
    baslik.addEventListener("input", () => { baslikSayaci.textContent = [...baslik.value].length + " / 100"; taslakKaydet(); });
    metin.addEventListener("input", taslakKaydet);
    const hata = hataAlani();
    const ac = el("button", { class: "dugme birincil" }, ikon("gonder"), t("Konuyu aç"));
    const kapat = pencereAc({
      baslik: tb("yeni konu"), genis: true,
      govde: [hata, alan(t("Kategori"), kategori), alan(t("Başlık"), baslik, baslikSayaci),
        alan(t("İçerik"), metin, null, yazmaIpuclari())],
      dugmeler: [el("button", { class: "dugme", on: { click: () => kapat() } }, tb("vazgeç")), ac],
    });
    metin.addEventListener("keydown", (e) => { if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) { e.preventDefault(); ac.click(); } });
    ac.addEventListener("click", async () => {
      ac.disabled = true;
      try {
        const r = await api("/api/forum/konu", { kategori: kategori.value, baslik: baslik.value, metin: metin.value });
        delete D.forum.konuTaslaklari[taslakAnahtar()];
        delete D.forum.konuTaslaklari[ilkAnahtar];
        konuTaslaklariniKaydet();
        kapat();
        bildir(t("Konun açıldı."), "iyi");
        if (D.forum.kategori && D.forum.kategori !== kategori.value) D.forum.kategori = kategori.value;
        D.forum.arama = "";
        D.forum.secili = r.id;
        forumCiz();
      } catch (e) {
        hata.goster(e.message);
      } finally {
        ac.disabled = false;
      }
    });
  }

  // ── Bildirimler ───────────────────────────────────────────────────────

  async function bildirimleriYukle() {
    try {
      const v = await api("/api/bildirimler");
      D.bildirimler.liste = v.bildirimler || [];
      D.bildirimler.okunmamis = v.okunmamis || 0;
      D.bildirimler.ayarlar = v.ayarlar || {};
      D.bildirimler.kaynaklar = v.kaynaklar || [];
      if (D.bildirimler.kaynak && !D.bildirimler.kaynaklar.some((k) => k.ad === D.bildirimler.kaynak)) {
        D.bildirimler.kaynak = "";
      }
      D.bildirimler.yuklendi = true;
      gezinmeCiz();
      if (D.gorunum === "bildirimler") bildirimlerCiz();
    } catch { /* çekirdek henüz hazır değilse sonra yüklenir */ }
  }

  function bildirimOlayi(o) {
    if (!o) return;
    if (typeof o.okunmamis === "number") D.bildirimler.okunmamis = o.okunmamis;
    if (o.ayarlar) D.bildirimler.ayarlar = o.ayarlar;
    if (o.bildirim && (o.olay === "eklendi" || o.olay === "guncellendi")) {
      const kalan = D.bildirimler.liste.filter((x) => x.id !== o.bildirim.id);
      D.bildirimler.liste = [o.bildirim, ...kalan];
      if (o.goster && D.gorunum !== "bildirimler") bildirimGoster(o.bildirim);
    } else if (o.olay === "okundu" || o.olay === "silindi" || o.olay === "temizlendi" || o.olay === "ayarlar") {
      bildirimleriYukle();
      return;
    }
    gezinmeCiz();
    if (D.gorunum === "bildirimler") bildirimlerCiz();
  }

  async function bildirimAc(b) {
    if (!b) return;
    if (!b.okundu && b.id) {
      b.okundu = true;
      api("/api/bildirim/okundu", { id: b.id }).then((r) => {
        if (r && typeof r.okunmamis === "number") D.bildirimler.okunmamis = r.okunmamis;
        gezinmeCiz();
      }).catch(() => {});
    }
    const kaynak = b.kaynak || "and";
    const hedef = b.hedef || "";
    if (kaynak === "forum") {
      forumAc(hedef);
      return;
    }
    if (kaynak === "and") {
      if (hedef.startsWith("ayarlar")) {
        const [, alt] = hedef.split("/");
        if (alt && ayarSekmeleri().some((s) => s[0] === alt)) D.ayarSekmesi = alt;
        git("ayarlar");
      } else if (hedef === "hakkinda") git("hakkinda");
      else git("bildirimler");
      return;
    }
    if (eklentiBilgisi(kaynak)) {
      if (hedef) eklentiMenusuAc(kaynak, hedef);
      else eklentiGoster(kaynak);
    } else {
      git("bildirimler");
    }
  }

  async function bildirimOkunduIsaretle(istek) {
    try {
      const r = await api("/api/bildirim/okundu", istek);
      D.bildirimler.okunmamis = (r && r.okunmamis) || 0;
      await bildirimleriYukle();
    } catch (e) { bildir(e.message, "hata"); }
  }

  async function bildirimSilIstegi(istek) {
    try {
      const r = await api("/api/bildirim/sil", istek);
      D.bildirimler.okunmamis = (r && r.okunmamis) || 0;
      await bildirimleriYukle();
    } catch (e) { bildir(e.message, "hata"); }
  }

  async function bildirimAyariGuncelle(istek) {
    try {
      const r = await api("/api/bildirim/ayarlar", istek);
      D.bildirimler.ayarlar = (r && r.ayarlar) || {};
      await bildirimleriYukle();
    } catch (e) { bildir(e.message, "hata"); }
  }

  function bildirimlerCiz() {
    if (!D.bildirimler.yuklendi) bildirimleriYukle();
    const ay = D.bildirimler.ayarlar || {};
    const sessizler = ay.sessizKaynaklar || {};
    const rahatsiz = !!ay.rahatsizEtme;
    const sistemAcik = !ay.sistemKapali;
    const tumListe = D.bildirimler.liste || [];
    const suzulmus = tumListe.filter((b) => {
      if (D.bildirimler.filtre === "okunmamis" && b.okundu) return false;
      if (D.bildirimler.kaynak && b.kaynak !== D.bildirimler.kaynak) return false;
      return true;
    });

    const sistemDugme = el("button", {
      class: "dugme " + (sistemAcik ? "ikincil" : "hayalet"),
      on: { click: () => bildirimAyariGuncelle({ sistemKapali: sistemAcik }) },
    }, ikon(sistemAcik ? "zil" : "sessiz"), t("Sistem bildirimleri"));

    const rahatsizDugme = el("button", {
      class: "dugme " + (rahatsiz ? "birincil" : "hayalet"),
      on: { click: () => bildirimAyariGuncelle({ rahatsizEtme: !rahatsiz }) },
    }, ikon(rahatsiz ? "sessiz" : "zil"), t("Rahatsız etme"));

    const hepsiOkunduDugme = D.bildirimler.okunmamis > 0 ? el("button", {
      class: "dugme hayalet",
      on: { click: () => bildirimOkunduIsaretle({ hepsi: true, kaynak: D.bildirimler.kaynak }) },
    }, ikon("tamam"), t("Hepsini okundu say")) : null;

    const temizleDugme = tumListe.length > 0 ? el("button", {
      class: "dugme hayalet",
      on: { click: () => bildirimSilIstegi({ hepsi: true, kaynak: D.bildirimler.kaynak }) },
    }, ikon("kapat"), t("Temizle")) : null;

    const kaynaklar = D.bildirimler.kaynaklar || [];
    const kaynakSec = kaynaklar.length > 1 ? el("select", {
      class: "secim",
      "aria-label": t("Kaynaklar"),
      value: D.bildirimler.kaynak,
      on: { change: (e) => { D.bildirimler.kaynak = e.target.value; bildirimlerCiz(); } },
    },
      el("option", { value: "" }, t("Tümü")),
      kaynaklar.map((k) => el("option", { value: k.ad, selected: k.ad === D.bildirimler.kaynak }, k.etiket))) : null;

    const suzgecSatiri = el("div", { class: "bildirim-suzgec" },
      sekmeler([
        ["tumu", null, K("Tümü")],
        ["okunmamis", null, K("Okunmamış")],
      ], D.bildirimler.filtre, (f) => { D.bildirimler.filtre = f; bildirimlerCiz(); }),
      kaynakSec);

    const akis = el("div", { class: "bildirim-akis" });
    if (rahatsiz) {
      akis.append(el("div", { class: "serit bilgi bildirim-uyari" }, ikon("sessiz"), el("span", null, t("Rahatsız etme açık: anlık bildirimler gizlenir."))));
    }
    const govde = el("div", { class: "bildirim-govde" });
    if (!suzulmus.length) {
      govde.append(D.bildirimler.filtre === "okunmamis"
        ? bosDurum("tamam", t("Okunmamış bildirim yok"), t("Tüm bildirimler okundu."))
        : bosDurum("zil", t("Henüz bildirim yok"), t("Eklentilerden ve AND'dan gelen bildirimler burada toplanır.")));
    } else {
      const liste = el("div", { class: "bildirim-listesi" }, suzulmus.map((b) => {
        const tur = b.tur || "bilgi";
        const kaynakSessiz = !!sessizler[b.kaynak];
        return el("div", {
          class: "bildirim-karti " + tur + (b.okundu ? " okundu" : " okunmamis"),
          on: { click: () => bildirimAc(b) },
        },
          bildirimAvatari(b),
          el("div", { class: "bildirim-karti-govde" },
            el("div", { class: "bildirim-karti-ust" },
              el("span", { class: "bildirim-karti-baslik" }, b.baslik),
              el("span", { class: "bildirim-kaynak" }, b.kaynakEtiket || b.kaynak || "AND"),
              !b.okundu ? el("span", { class: "bildirim-nokta", "aria-label": t("Okunmamış") }) : null,
              el("span", { class: "bosluk" }),
              zamanEtiketi(b.zaman, "zaman")),
            b.metin ? el("div", { class: "bildirim-karti-metin" }, b.metin) : null),
          el("div", { class: "bildirim-karti-islem", on: { click: (e) => e.stopPropagation() } },
            !b.okundu ? el("button", {
              class: "ikon-dugme", title: t("Okundu işaretle"), "aria-label": t("Okundu işaretle"),
              on: { click: () => bildirimOkunduIsaretle({ id: b.id }) },
            }, ikon("tamam")) : null,
            el("button", {
              class: "ikon-dugme",
              title: kaynakSessiz ? t("Sesi aç") : t("Sessize al"),
              "aria-label": kaynakSessiz ? t("Sesi aç") : t("Sessize al"),
              on: { click: () => bildirimAyariGuncelle({ kaynak: b.kaynak, sessiz: !kaynakSessiz }) },
            }, ikon(kaynakSessiz ? "zil" : "sessiz")),
            el("button", {
              class: "ikon-dugme", title: t("Sil"), "aria-label": t("Sil"),
              on: { click: () => bildirimSilIstegi({ id: b.id }) },
            }, ikon("kapat"))));
      }));
      govde.append(liste);
    }
    akis.append(govde);

    const cokKaynak = kaynaklar.length > 1;
    const ic = el("div", { class: "bildirim-merkezi" + (cokKaynak ? "" : " tek-sutun") }, akis);
    if (cokKaynak) {
      ic.append(el("aside", { class: "bildirim-kaynaklar" },
        el("div", { class: "bildirim-kaynaklar-ust" },
          el("h3", null, t("Kaynaklar")),
          el("span", { class: "kaynak-sayac" }, String(kaynaklar.length))),
        el("div", { class: "kaynak-izgara" }, kaynaklar.map((k) => {
          const sessiz = !!sessizler[k.ad];
          const secili = D.bildirimler.kaynak === k.ad;
          return el("div", {
            class: "kaynak-satir" + (sessiz ? " sessiz" : "") + (secili ? " secili" : ""),
            on: { click: () => { D.bildirimler.kaynak = secili ? "" : k.ad; bildirimlerCiz(); } },
          },
            el("span", { class: "kaynak-nokta" + (sessiz ? "" : " etkin") }),
            el("span", { class: "kaynak-ad" }, k.etiket),
            el("button", {
              class: "dugme kucuk " + (sessiz ? "hayalet" : "ikincil"),
              on: { click: (e) => { e.stopPropagation(); bildirimAyariGuncelle({ kaynak: k.ad, sessiz: !sessiz }); } },
            }, ikon(sessiz ? "sessiz" : "zil"), sessiz ? t("Sesi aç") : t("Sessize al")));
        }))));
    }

    const araclar = el("div", { class: "bildirim-araclar" }, sistemDugme, rahatsizDugme, hepsiOkunduDugme, temizleDugme);
    const ust = ustCubuk("zil", t("Bildirimler"), null, araclar);
    ust.classList.add("bildirim-ust");
    bosalt(gorunumAlani,
      ust,
      suzgecSatiri,
      ic);
  }

  // ── Ayarlar ───────────────────────────────────────────────────────────

  const AYAR_SEKMELERI = [
    ["profil", "profil", K("Profil")],
    ["hesap", "kilit", K("Hesap")],
    ["gorunum", "palet", K("Görünüm")],
    ["dil", "dil", K("Dil")],
    ["eklentiler", "eklenti", K("Eklentiler")],
    ["webgiris", "kure", K("Web siteleriyle giriş")],
    ["ag", "ag", K("Ağ")],
  ];
  const SISTEM_SEKMESI = ["sistem", "masaustu", K("Sistem")];
  function ayarSekmeleri() {
    return (D.oturum && (D.oturum.arkaPlanDestekli || D.oturum.guncellemeDestekli || D.oturum.uygulamaDestekli)) ? [...AYAR_SEKMELERI, SISTEM_SEKMESI] : AYAR_SEKMELERI;
  }

  let sayfaAlani = null;
  let agZamanlayici = null;

  function sekmeler(liste, etkin, sec) {
    let etkinDugme = null;
    const cubuk = el("div", { class: "sekmeler", role: "tablist" }, liste.map(([ad, ikonAd, etiket]) => {
      const d = el("button", { class: "sekme" + (etkin === ad ? " etkin" : ""), role: "tab", "aria-selected": etkin === ad ? "true" : "false", on: { click: () => sec(ad) } },
        ikonAd ? ikon(ikonAd) : null, t(etiket));
      if (etkin === ad) etkinDugme = d;
      return d;
    }));
    if (etkinDugme) requestAnimationFrame(() => etkinDugme.scrollIntoView({ inline: "nearest", block: "nearest" }));
    return cubuk;
  }

  function ayarlarCiz() {
    const liste = ayarSekmeleri();
    if (!liste.some((s) => s[0] === D.ayarSekmesi)) D.ayarSekmesi = "profil";
    sayfaAlani = el("div", { class: "sayfa" });
    bosalt(gorunumAlani,
      ustCubuk("ayarlar", t("Ayarlar")),
      sekmeler(liste, D.ayarSekmesi, (ad) => { D.ayarSekmesi = ad; adresiYaz(); ayarlarCiz(); }),
      sayfaAlani);
    sayfaCiz();
  }

  async function sayfaCiz() {
    clearInterval(agZamanlayici);
    if (D.gorunum !== "ayarlar" || !sayfaAlani) return;
    const ic = el("div", { class: "sayfa-ic" });
    bosalt(sayfaAlani, ic);
    // Yükleme uzarsa (150 ms'den çok) dönen bir gösterge; kısa yüklemelerde
    // ekran kırpışmaz.
    const yukleniyor = setTimeout(() => {
      if (!ic.childNodes.length) bosalt(ic, el("div", { class: "sayfa-yukleniyor" }, el("div", { class: "donen" })));
    }, 150);
    try {
      switch (D.ayarSekmesi) {
        case "gorunum": return await gorunumSekmesi(ic);
        case "dil": return dilSekmesi(ic);
        case "eklentiler": return await eklentilerSekmesi(ic);
        case "webgiris": return await webGirisSekmesi(ic);
        case "hesap": return await hesapSekmesi(ic);
        case "sistem": return await sistemSekmesi(ic);
        case "ag": {
          await agSekmesi(ic);
          if (D.gorunum !== "ayarlar" || D.ayarSekmesi !== "ag" || !ic.isConnected) return;
          // Her 5 saniyede yenilenir; yeni içerik o an ekrandakinin yerine
          // geçer (ilk içeriğin değil: o ilk yenilemede ekrandan çıkar).
          clearInterval(agZamanlayici);
          let ekrandaki = ic;
          const zamanId = setInterval(() => {
            if (D.gorunum !== "ayarlar" || D.ayarSekmesi !== "ag" || !ekrandaki.isConnected) { clearInterval(zamanId); return; }
            const yeni = el("div", { class: "sayfa-ic" });
            agSekmesi(yeni).then(() => {
              if (!ekrandaki.isConnected) return;
              ekrandaki.replaceWith(yeni);
              ekrandaki = yeni;
            }).catch(() => {});
          }, 5000);
          agZamanlayici = zamanId;
          return;
        }
        default: return await profilSekmesi(ic);
      }
    } catch (e) {
      bosalt(ic, bosDurum("uyari", t("Yüklenemedi."), e.message));
    } finally {
      clearTimeout(yukleniyor);
    }
  }

  // Profil sekmesi: solda düzenleme formu (geniş pencerede alanlar ve ilgi
  // alanları yan yana iki kutu), sağda profilin eşlere nasıl göründüğünün
  // canlı önizlemesi ve kimlik bilgileri; değişiklik varken altta yapışkan
  // bir kaydetme çubuğu.
  async function profilSekmesi(ic) {
    const p = await api("/api/profil");
    const kayitli = { bio: p.bio || "", durum: p.durum || "", baglanti: p.baglanti || "", etiketler: [...(p.etiketler || [])] };
    const bio = el("textarea", { class: "metin-alani", rows: "4", placeholder: t("kendinden kısaca bahset…"), value: kayitli.bio });
    const durum = el("input", { class: "girdi", placeholder: t("şu an ne yapıyorsun?…"), value: kayitli.durum });
    const baglanti = el("input", { class: "girdi", placeholder: t("github.com/kullanici-adi"), value: kayitli.baglanti });
    const secili = new Set(kayitli.etiketler);
    const etiketAdi = (ad) => (p.kategoriler.find((k) => k.ad === ad) || { etiket: ad }).etiket;

    const sayac = (girdi, sinir) => {
      const s = el("span", { class: "alan-durum" });
      const g = () => {
        const n = new TextEncoder().encode(girdi.value).length;
        s.textContent = n + " / " + sinir;
        s.classList.toggle("asim", n > sinir);
      };
      girdi.addEventListener("input", g);
      g();
      return s;
    };

    // Canlı önizleme.
    const onDurum = el("div", { class: "on-durum" });
    const onBio = el("div", { class: "on-bio metin" });
    const onBaglanti = el("div", { class: "on-baglanti" });
    const onEtiketler = el("div", { class: "on-etiketler" });
    const onizlemeGuncelle = () => {
      bosalt(onDurum, durum.value.trim());
      bosalt(onBio, bio.value.trim() ? metinDugumleri(bio.value.trim()) : null);
      bosalt(onBaglanti, baglanti.value.trim() ? [ikon("dis"), baglanti.value.trim()] : null);
      bosalt(onEtiketler, [...secili].map((ad) => el("span", { class: "rozet kategori" }, etiketAdi(ad))));
      for (const e of [onDurum, onBio, onBaglanti, onEtiketler]) e.classList.toggle("gizli", !e.childNodes.length);
    };

    // İlgi alanları.
    const etiketSayaci = el("span", { class: "alan-durum" });
    const cipler = el("div", { class: "cipler" });
    const ciplerCiz = () => {
      const dolu = secili.size >= p.sinir.etiket;
      etiketSayaci.textContent = secili.size + " / " + p.sinir.etiket;
      bosalt(cipler, p.kategoriler.map((k) => {
        const s = secili.has(k.ad);
        return el("button", {
          class: "cip" + (s ? " secili" : ""), type: "button", "aria-pressed": s ? "true" : "false",
          disabled: !s && dolu, title: !s && dolu ? tf("en çok %d", p.sinir.etiket) : undefined,
          on: { click: () => { if (s) secili.delete(k.ad); else secili.add(k.ad); ciplerCiz(); degisti(); } },
        }, s ? ikon("tamam") : null, k.etiket);
      }));
    };

    // Kaydetme çubuğu: yalnızca kaydedilmemiş değişiklik varken etkin.
    const durumYazisi = el("span", { class: "kaydet-durumu" });
    const vazgec = el("button", { class: "dugme hayalet" }, tb("vazgeç"));
    const kaydet = el("button", { class: "dugme birincil" }, ikon("tamam"), t("Profili yayınla"));
    const cubuk = el("div", { class: "kaydet-cubugu" }, durumYazisi, el("span", { class: "bosluk" }), vazgec, kaydet);
    const simdiki = () => ({ bio: bio.value, durum: durum.value, baglanti: baglanti.value, etiketler: [...secili] });
    const kirli = () => {
      const s = simdiki();
      return s.bio !== kayitli.bio || s.durum !== kayitli.durum || s.baglanti !== kayitli.baglanti ||
        s.etiketler.length !== kayitli.etiketler.length || s.etiketler.some((e) => !kayitli.etiketler.includes(e));
    };
    const degisti = () => {
      const k = kirli();
      cubuk.classList.toggle("kirli", k);
      durumYazisi.textContent = k ? t("Kaydedilmemiş değişiklikler") : "";
      kaydet.disabled = !k;
      vazgec.disabled = !k;
      onizlemeGuncelle();
    };
    for (const g of [bio, durum, baglanti]) g.addEventListener("input", degisti);
    vazgec.addEventListener("click", () => {
      bio.value = kayitli.bio;
      durum.value = kayitli.durum;
      baglanti.value = kayitli.baglanti;
      secili.clear();
      kayitli.etiketler.forEach((e) => secili.add(e));
      for (const g of [bio, durum, baglanti]) g.dispatchEvent(new Event("input"));
      ciplerCiz();
      degisti();
    });
    kaydet.addEventListener("click", async () => {
      kaydet.disabled = true;
      try {
        const s = simdiki();
        await api("/api/profil", s);
        Object.assign(kayitli, { bio: s.bio, durum: s.durum, baglanti: s.baglanti, etiketler: [...s.etiketler] });
        bildir(t("Profilin yayınlandı."), "iyi");
      } catch (e) {
        bildir(e.message, "hata");
      } finally {
        degisti();
      }
    });

    const kimlikSatiri = (etiket, deger) => el("div", { class: "kimlik-satiri" },
      el("div", { class: "kimlik-ust" }, el("span", null, etiket),
        deger ? el("button", { class: "ikon-dugme", title: t("Kopyala"), "aria-label": t("Kopyala"), on: { click: () => kopyala(deger) } }, ikon("kopyala")) : null),
      el("code", null, deger || "—"));

    function kurtarmaKoduGoster() {
      const sifre = sifreGirdisi(t("şifre"));
      const hata = hataAlani();
      const gosterBtn = el("button", { class: "dugme birincil", type: "submit" }, ikon("kilit"), t("Göster"));
      const govdeAlani = el("div");
      const altAlani = el("div", { class: "dugme-satiri kurtarma-alt" });
      let kapat = () => {};
      const form = el("form", null,
        el("p", { class: "paragraf soluk" }, t("Kurtarma kodunu görmek için şifreni gir.")),
        hata,
        alan(t("Şifre"), sifre),
        el("div", { class: "dugme-satiri kurtarma-alt" },
          el("button", { class: "dugme", type: "button", on: { click: () => kapat() } }, tb("vazgeç")),
          gosterBtn));
      gonderilebilir(form, gosterBtn, async () => {
        hata.goster("");
        try {
          const r = await api("/api/profil/kurtarma-kodu", { sifre: sifre.value });
          sifre.value = "";
          bosalt(govdeAlani,
            el("div", { class: "kurtarma-kodu", "aria-label": r.kod }, r.kod.split("-").map((parca) => el("span", null, parca))),
            el("div", { class: "uyari-kutusu" }, ikon("uyari"), el("div", null, t("Bu kodu kimseyle paylaşma; kimliğine tam erişim verir."))),
            el("div", { class: "dugme-satiri kurtarma-alt" },
              el("button", { class: "dugme", type: "button", on: { click: () => kopyala(r.kod) } }, ikon("kopyala"), t("Kopyala")),
              el("button", { class: "dugme birincil", type: "button", on: { click: () => kapat() } }, t("Kapat"))));
        } catch (e) {
          hata.goster(e.message);
          bekletmeUygula(gosterBtn, e.bekle);
          sifre.value = "";
          sifre.focus();
        }
      });
      bosalt(govdeAlani, form);
      void altAlani;
      kapat = pencereAc({ baslik: t("Kurtarma kodunu göster"), govde: govdeAlani });
    }

    const kurtarmaSatiri = el("div", { class: "kimlik-satiri kimlik-satiri-eylem" },
      el("div", { class: "kimlik-ust" },
        el("span", null, t("Kurtarma kodu")),
        el("button", { class: "dugme kucuk", type: "button", on: { click: kurtarmaKoduGoster } }, ikon("kilit"), t("Göster"))));

    ciplerCiz();
    bosalt(ic, el("div", { class: "yanli profil-duzen" },
      el("div", { class: "profil-form" },
        el("div", { class: "bolum" }, el("h3", null, t("Herkese açık profil")),
          el("p", { class: "paragraf soluk" }, t("Profilin eşlere yayılır ve herkes görebilir.")),
          el("div", { class: "profil-kutulari" },
            el("div", { class: "kutu" }, el("div", { class: "kutu-ic" },
              alan(t("Hakkında"), bio, sayac(bio, p.sinir.bio)),
              alan(t("Durum"), durum, sayac(durum, p.sinir.durum)),
              alan(t("Bağlantı"), baglanti, sayac(baglanti, p.sinir.baglanti)))),
            el("div", { class: "kutu" }, el("div", { class: "kutu-ic" },
              el("div", { class: "alan son" }, el("div", { class: "alan-ust" }, el("span", { class: "alan-etiket" }, t("İlgi alanları")), etiketSayaci), cipler))))),
        cubuk),
      el("aside", { class: "profil-yan" },
        el("div", { class: "yan-baslik" }, t("Profilin eşlere böyle görünür")),
        el("div", { class: "kutu on-kart" },
          el("div", { class: "on-ust" }, avatar(p.ad, p.anahtar, "buyuk"),
            el("div", null, el("div", { class: "on-ad" }, p.ad || t("adsız")),
              el("div", { class: "on-rozetler" }, p.rol ? el("span", { class: "rozet rol" }, p.rol) : null,
                p.github ? el("span", { class: "rozet kategori" }, "GitHub: " + p.github) : null))),
          onDurum, onBio, onBaglanti, onEtiketler,
          el("div", { class: "istatistikler" },
            el("div", { class: "istatistik" }, el("b", null, String(p.konuSayisi || 0)), el("span", null, t("Konu"))),
            el("div", { class: "istatistik" }, el("b", null, String(p.yanitSayisi || 0)), el("span", null, t("Yanıt"))),
            el("div", { class: "istatistik" }, el("b", null, p.katilim ? new Date(p.katilim).toLocaleDateString(DIL) : "—"), el("span", null, t("İlk görülme"))))),
        el("div", { class: "yan-baslik" }, t("Kimlik")),
        el("div", { class: "kutu kimlik-kutusu" }, kimlikSatiri(t("Peer ID"), p.peerID), kimlikSatiri(t("Genel anahtar"), p.anahtar), kurtarmaSatiri))));
    degisti();
  }

  // temaOnizleme, giriş ekranındaki ağ haritasının bir temanın renkleriyle
  // küçük bir çizimidir; zemini de temanın tonunu taşır.
  function temaOnizleme(tm) {
    const kutu = el("div", { class: "tema-onizleme" },
      svgEl("svg", { class: "tema-harita", viewBox: "0 0 160 64", "aria-hidden": "true" },
        svgEl("path", { d: "M8 14H152", stroke: tm.isim }),
        svgEl("path", { d: "M90 6V58", stroke: tm.secimZemin }),
        svgEl("path", { d: "M8 50H50L74 26H152", stroke: tm.vurgu }),
        svgEl("circle", { class: "aktarma", cx: 90, cy: 14, r: 5 }),
        svgEl("circle", { class: "durak", cx: 130, cy: 26, r: 4, fill: tm.rozet }),
        svgEl("circle", { class: "sen", cx: 90, cy: 26, r: 7, fill: tm.vurgu })));
    kutu.style.setProperty("--onizleme-vurgu", tm.vurgu);
    return kutu;
  }

  // izgarayiDengele, bir kart ızgarasının sütun sayısını seçer: kartlar
  // enGenis'ten geniş olmasın, son satırda en az boş hücre kalsın, sonra
  // kart genişliği hedefe en yakın olsun (kartlar sığabileceklerinin en
  // fazla yarısına dek büyür). 10 tema geniş pencerede 5 + 5, 6 dil tek
  // satır dizilir; yarım satır kalmaz.
  function izgarayiDengele(izgara, adet, { enDar, hedef, enGenis, aralik = 12 }) {
    const gozlemci = new ResizeObserver(() => {
      if (!izgara.isConnected) { gozlemci.disconnect(); return; }
      const g = izgara.clientWidth;
      if (!g || !adet) return;
      const genislik = (c) => (g - aralik * (c - 1)) / c;
      const enFazla = Math.min(adet, Math.max(1, Math.floor((g + aralik) / (enDar + aralik))));
      let sutun = enFazla, enIyi = Infinity;
      for (let c = enFazla; c >= Math.ceil(enFazla / 2); c--) {
        const puan = (genislik(c) > enGenis ? 1e8 : 0) + ((c - adet % c) % c) * 1e4 + Math.abs(genislik(c) - hedef);
        if (puan < enIyi) { enIyi = puan; sutun = c; }
      }
      const yeni = "repeat(" + sutun + ", minmax(0, 1fr))";
      if (izgara.style.gridTemplateColumns !== yeni) {
        requestAnimationFrame(() => { if (izgara.isConnected) izgara.style.gridTemplateColumns = yeni; });
      }
    });
    gozlemci.observe(izgara);
  }

  // Görünüm sekmesi: solda tema kartları, sağ sütunda özel renk.
  async function gorunumSekmesi(ic) {
    const r = await api("/api/temalar");
    const ozelEtkin = r.etkin.ad === r.ozelAd;

    // Özel renk: renk seçilirken türetilen tema önizlenir, Uygula ile kaydedilir.
    const renk = el("input", { type: "color", class: "renk-secici", value: r.etkin.vurgu, "aria-label": t("Özel renk") });
    const kod = el("span", { class: "renk-kodu" }, r.etkin.vurgu);
    const onizlemeYeri = el("div", { class: "ozel-onizleme" }, temaOnizleme(r.etkin));
    let zaman;
    renk.addEventListener("input", () => {
      kod.textContent = renk.value;
      clearTimeout(zaman);
      zaman = setTimeout(async () => {
        try {
          bosalt(onizlemeYeri, temaOnizleme(await api("/api/tema/ozel?renk=" + encodeURIComponent(renk.value))));
        } catch { /* önizleme isteğe bağlı */ }
      }, 80);
    });
    const uygula = el("button", { class: "dugme birincil" }, ikon("palet"), tb("uygula"));
    uygula.addEventListener("click", async () => {
      try {
        temaUygula(await api("/api/tema/ozel", { renk: renk.value }));
        sayfaCiz();
      } catch (e) {
        bildir(e.message, "hata");
      }
    });

    const izgara = el("div", { class: "tema-izgarasi" }, r.temalar.map((tm) => {
      const etkin = tm.ad === r.etkin.ad;
      return el("button", { class: "tema-karti" + (etkin ? " etkin" : ""), "aria-pressed": etkin ? "true" : "false", on: { click: () => temaSec(tm.ad) } },
        temaOnizleme(tm), el("div", { class: "tema-adi" }, tm.etiket, etkin ? ikon("tamam") : null));
    }));
    bosalt(ic, el("div", { class: "yanli" },
      el("div", { class: "bolum" }, el("h3", null, t("Tema")),
        el("p", { class: "paragraf soluk" }, t("Tema, terminal arayüzünde ve eklentilerde de geçerlidir.")),
        izgara),
      el("aside", { class: "bolum" },
        el("div", { class: "bolum-ust" }, el("h3", null, t("Özel renk")),
          ozelEtkin ? el("span", { class: "ozel-etkin" }, ikon("tamam"), t("Özel")) : null),
        el("p", { class: "paragraf soluk" }, t("Kendi vurgu rengini seç; AND öteki renkleri okunur kalacak biçimde ondan türetir.")),
        el("div", { class: "ozel-tema" + (ozelEtkin ? " etkin" : "") },
          onizlemeYeri,
          el("div", { class: "ozel-denetim" }, el("label", { class: "renk-alani" }, renk, kod), uygula)))));
    izgarayiDengele(izgara, r.temalar.length, { enDar: 130, hedef: 220, enGenis: 300 });
  }

  async function temaSec(ad) {
    try {
      temaUygula(await api("/api/tema", { ad }));
      sayfaCiz();
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  // Dil sekmesi: diller tek satırda (dar pencerede dengeli satırlarda) kart.
  function dilSekmesi(ic) {
    const izgara = el("div", { class: "dil-izgarasi", role: "radiogroup", "aria-label": t("Arayüz dili") }, D.diller.map((d) => el("button", {
      class: "dil-karti" + (d.kod === DIL ? " etkin" : ""), role: "radio", "aria-checked": d.kod === DIL ? "true" : "false",
      on: { click: () => diliDegistir(d.kod) },
    }, el("span", { class: "daire" }), el("span", { class: "ad" }, d.ad), el("span", { class: "kod" }, d.kod))));
    bosalt(ic, el("div", { class: "bolum" }, el("h3", null, t("Arayüz dili")),
      el("p", { class: "paragraf soluk" }, t("Seçilen dil terminal arayüzünde ve eklentilerde de kullanılır.")),
      izgara));
    izgarayiDengele(izgara, D.diller.length, { enDar: 150, hedef: 230, enGenis: 340, aralik: 10 });
  }

  // Sistem sekmesi: bilgisayar/mobil güncelleme denetimi ve (Windows masaüstü
  // penceresinde) kapatılınca sistem tepsisinde arka planda çalışma tercihi.
  async function sistemSekmesi(ic) {
    const [s, gdBaslangic, ud] = await Promise.all([
      api("/api/masaustu/ayarlar"),
      api("/api/guncelleme").catch(() => null),
      api("/api/uygulama/durum").catch(() => null),
    ]);
    const gd = gdBaslangic || D.guncellemeDurumu;
    if (gd) D.guncellemeDurumu = gd;
    const bolumler = [];
    if (gd) {
      const denetleDugme = el("button", {
        class: "dugme ikincil",
        disabled: gd.asama === "denetleniyor" || gd.asama === "indiriliyor",
        on: {
          click: async () => {
            denetleDugme.disabled = true;
            try {
              const g = await api("/api/guncelleme/denetle", {});
              D.guncellemeDurumu = g;
              durumuGuncelle();
              sayfaCiz();
            } catch (err) {
              denetleDugme.disabled = false;
              bildir(err.message, "hata");
            }
          },
        },
      }, ikon("yenile"), t("Güncellemeleri denetle"));

      let durumMetni = t("Henüz kontrol edilmedi");
      let eylemDugme = denetleDugme;
      switch (gd.asama) {
        case "denetleniyor":
          durumMetni = t("Güncellemeler denetleniyor…");
          break;
        case "indiriliyor":
          durumMetni = t("Güncelleme indiriliyor…");
          break;
        case "guncel":
          durumMetni = t("Güncel sürüm kullanılıyor");
          break;
        case "hazir":
          durumMetni = gd.bildirim || tf("Yeni sürüm hazır: %s", gd.yeniSurum || "");
          eylemDugme = el("button", { class: "dugme birincil", on: { click: cikis } }, ikon("yenile"), t("Şimdi yeniden başlat"));
          break;
        case "yuklenebilir":
          durumMetni = gd.bildirim || tf("Yeni sürüm hazır: %s", gd.yeniSurum || "");
          eylemDugme = el("button", { class: "dugme birincil", on: { click: () => mobilApkYukle(gd.apkYolu) } }, ikon("yenile"), t("Şimdi yükle"));
          break;
        case "mevcut":
          durumMetni = gd.bildirim || tf("Yeni sürüm hazır: %s", gd.yeniSurum || "");
          if (gd.mobil && gd.destekli) {
            eylemDugme = el("button", { class: "dugme birincil", on: { click: mobilGuncellemeUygula } }, ikon("yenile"), t("İndir ve kur"));
          } else if (!gd.destekli) {
            eylemDugme = el("button", {
              class: "dugme birincil",
              on: { click: () => api("/api/disari", { adres: "https://github.com/AND-community/AND/releases/latest" }).catch((e) => bildir(e.message, "hata")) },
            }, ikon("baglanti"), t("Sürümü aç"));
          }
          break;
        case "hata":
          durumMetni = gd.hata || t("Güncelleme denetlenemedi");
          break;
      }

      const otoAnahtar = el("input", {
        type: "checkbox",
        checked: !!gd.otomatik,
        disabled: !!gd.ortamKapali || !gd.destekli,
        "aria-label": t("Otomatik güncelleme"),
      });
      otoAnahtar.addEventListener("change", async () => {
        try {
          const yeni = await api("/api/guncelleme/otomatik", { otomatik: otoAnahtar.checked });
          D.guncellemeDurumu = yeni;
          otoAnahtar.checked = !!yeni.otomatik;
          bildir(yeni.otomatik ? t("Otomatik güncelleme açıldı") : t("Otomatik güncelleme kapatıldı"), "iyi");
          if (D.gorunum === "ayarlar" && D.ayarSekmesi === "sistem") sayfaCiz();
        } catch (err) {
          otoAnahtar.checked = !otoAnahtar.checked;
          bildir(err.message, "hata");
        }
      });

      const surumEtiketi = "AND " + (gd.mevcut || ((D.oturum && D.oturum.surum) || D.surum)) + (gd.derleme ? " (" + gd.derleme + ")" : "");
      bolumler.push(el("div", { class: "bolum" }, el("h3", null, t("Güncellemeler")),
        el("div", { class: "kutu" },
          el("div", { class: "eklenti-karti" },
            el("div", { class: "eklenti-simgesi" }, ikon("yildiz")),
            el("div", { class: "bilgi" },
              el("div", { class: "ad" }, surumEtiketi),
              el("p", { class: "aciklama" }, durumMetni),
              !gd.destekli ? el("p", { class: "aciklama soluk" }, t("Yerel geliştirme derlemesi: otomatik güncelleme yalnızca resmi sürümlerde çalışır.")) : null),
            el("div", { class: "islemler" }, eylemDugme)),
          el("div", { class: "eklenti-karti" },
            el("div", { class: "eklenti-simgesi" }, ikon("yenile")),
            el("div", { class: "bilgi" },
              el("div", { class: "ad" }, t("Otomatik güncelleme")),
              el("p", { class: "aciklama" }, gd.mobil
                ? t("Açıkken yeni mobil sürüm çıktığında bildirim alırsın.")
                : t("Açıkken yeni sürüm çıktığında arka planda indirilir ve doğrulanır.")),
              gd.ortamKapali ? el("p", { class: "aciklama soluk" }, t("AND_AUTO_UPDATE=0 ile kapatıldı.")) : null),
            el("div", { class: "islemler" }, el("label", { class: "anahtar" }, otoAnahtar, el("span")))))));
    }
    if (s && s.destekli) {
      const anahtar = el("input", { type: "checkbox", checked: !!s.arkaPlan, "aria-label": t("Kapatınca arka planda çalış") });
      anahtar.addEventListener("change", async () => {
        try {
          const yeni = await api("/api/masaustu/ayarlar", { arkaPlan: anahtar.checked });
          anahtar.checked = !!yeni.arkaPlan;
          bildir(yeni.arkaPlan ? t("Arka planda çalışma açıldı") : t("Arka planda çalışma kapatıldı"), "iyi");
        } catch (err) {
          anahtar.checked = !anahtar.checked;
          bildir(err.message, "hata");
        }
      });
      bolumler.push(el("div", { class: "bolum" }, el("h3", null, t("Sistem tepsisi")),
        el("div", { class: "kutu" }, el("div", { class: "eklenti-karti" },
          el("div", { class: "eklenti-simgesi" }, ikon("masaustu")),
          el("div", { class: "bilgi" },
            el("div", { class: "ad" }, t("Kapatınca arka planda çalış")),
            el("p", { class: "aciklama" }, t("Açıkken pencereyi kapattığında AND tamamen kapanmaz; sağ alttaki sistem tepsisinde çalışmaya devam eder. Bildirimler ve bağlantılar kesilmez; tamamen kapatmak için tepsi simgesine sağ tıkla ya da Çıkış'ı kullan.")),
            el("p", { class: "aciklama soluk" }, t("Kapalıyken pencerenin kapatma (X) düğmesi AND'ı doğrudan kapatır."))),
          el("div", { class: "islemler" }, el("label", { class: "anahtar" }, anahtar, el("span")))))));
    }
    if (ud && ud.destekli) {
      const baslangicAnahtar = el("input", { type: "checkbox", checked: !!ud.baslangic, "aria-label": t("Bilgisayar açıldığında başlat") });
      baslangicAnahtar.addEventListener("change", async () => {
        try {
          const yeni = await api("/api/uygulama/baslangic", { acik: baslangicAnahtar.checked });
          baslangicAnahtar.checked = !!yeni.baslangic;
          bildir(yeni.baslangic ? t("Otomatik başlatma açıldı") : t("Otomatik başlatma kapatıldı"), "iyi");
        } catch (err) {
          baslangicAnahtar.checked = !baslangicAnahtar.checked;
          bildir(err.message, "hata");
        }
      });

      const kurDugme = el("button", {
        class: "dugme birincil",
        on: {
          click: async () => {
            kurDugme.disabled = true;
            try {
              const r = await api("/api/uygulama/kur", { masaustu: true });
              if (r.yenidenBaslatildi) {
                bildir(t("AND kuruldu ve yeniden başlatılıyor…"), "iyi");
              } else {
                bildir(t("Başlat Menüsü ve masaüstü kısayolları güncellendi."), "iyi");
                sayfaCiz();
              }
            } catch (err) {
              kurDugme.disabled = false;
              bildir(err.message, "hata");
            }
          },
        },
      }, ikon("indir"), ud.kuruluYerden ? t("Kısayolları yenile") : t("Uygulama olarak kur"));

      bolumler.push(el("div", { class: "bolum" }, el("h3", null, t("Masaüstü uygulaması")),
        el("div", { class: "kutu" },
          el("div", { class: "eklenti-karti" },
            el("div", { class: "eklenti-simgesi" }, ikon("masaustu")),
            el("div", { class: "bilgi" },
              el("div", { class: "ad" }, ud.kurulu ? t("Kurulu masaüstü uygulaması") : t("Klasörden bağımsız kurulum"),
                ud.kurulu ? el("span", { class: "rozet iyi" }, t("Kurulu")) : el("span", { class: "rozet uyari" }, t("Taşınabilir"))),
              el("p", { class: "aciklama" }, ud.kuruluYerden
                ? t("AND bilgisayarında Başlat Menüsü ve Masaüstü kısayoluyla uygulama olarak kurulu. Eklentiler ve güncellemeler arka planda yönetilir.")
                : t("AND'ı tek tıkla bilgisayarına uygulama olarak kur: klasörlerle uğraşmadan Başlat Menüsü ve Masaüstü kısayolundan açılır, Windows ayarlarından kaldırılabilir."))),
            el("div", { class: "islemler" }, kurDugme)),
          el("div", { class: "eklenti-karti" },
            el("div", { class: "eklenti-simgesi" }, ikon("yenile")),
            el("div", { class: "bilgi" },
              el("div", { class: "ad" }, t("Bilgisayar açıldığında başlat")),
              el("p", { class: "aciklama" }, t("Açıkken bilgisayarını açtığında AND otomatik olarak arka planda başlar; bağlantılar ve bildirimler hazır kalır."))),
            el("div", { class: "islemler" }, el("label", { class: "anahtar" }, baslangicAnahtar, el("span")))))));
    }
    bosalt(ic, ...bolumler);
  }

  // hariciBolumu, VS Code'daki AND eklentisinin bu AND'a bağlanmasını açıp
  // kapatan kart (eklenti API'sinin harici dinleyicisi). Ortam değişkeniyle
  // açıksa anahtar kilitlidir.
  function hariciBolumu(h) {
    const anahtar = el("input", { type: "checkbox", checked: h.acik, disabled: h.ortamdan, "aria-label": t("VS Code bağlantısı") });
    anahtar.addEventListener("change", async () => {
      try {
        const s = await api("/api/harici", { acik: anahtar.checked });
        anahtar.checked = s.acik;
        bildir(s.acik ? t("VS Code bağlantısı açıldı") : t("VS Code bağlantısı kapatıldı"), "iyi");
      } catch (err) {
        anahtar.checked = !anahtar.checked;
        bildir(err.message, "hata");
      }
    });
    return el("div", { class: "bolum" }, el("h3", null, t("VS Code bağlantısı")),
      el("div", { class: "kutu" }, el("div", { class: "eklenti-karti" },
        el("div", { class: "eklenti-simgesi" }, ikon("kod")),
        el("div", { class: "bilgi" },
          el("div", { class: "ad" }, t("VS Code'daki AND eklentisi")),
          el("p", { class: "aciklama" }, t("Açıkken VS Code'daki AND eklentisi bu AND'a bağlanır: forum, mesajlar, sohbet, site ve DeltaX. Bağlantıya yalnızca bu bilgisayardaki kendi kullanıcı hesabın erişebilir.")),
          h.ortamdan ? el("p", { class: "aciklama soluk" }, t("AND_ENABLE_EXTERNAL_API ile açık; buradan kapatılamaz")) : null),
        el("div", { class: "islemler" }, el("label", { class: "anahtar" }, anahtar, el("span"))))));
  }

  // ── AND ile Giriş (web siteleri) ────────────────────────────────────────
  // Bir site "AND ile kaydol / giriş yap" dediğinde AND kullanıcıya sorar:
  // hangi site, eşleşme kodu, paylaşılacaklar. Karar /api/webgiris/karar'a
  // gider; sayfa kapanırsa (iptal olayı) diyalog kendiliğinden kapanır.

  const webGirisDiyaloglari = new Map(); // onay kimliği → kapat
  // Onay düğmesinin pencere açılınca ya da öne gelince kilitli kaldığı süre (TUI'deki gibi).
  const WEBGIRIS_KILIT_MS = 700;

  function webGirisOlayi(v) {
    if (v.tur === "onay") webGirisDiyalogu(v.onay);
    else if (v.tur === "iptal") {
      const kapat = webGirisDiyaloglari.get(v.id);
      webGirisDiyaloglari.delete(v.id);
      if (kapat) kapat();
    } else if (v.tur === "bildirim") bildir(v.metin, v.hata ? "hata" : "iyi");
  }

  // webGirisEsitle, açılışta bekleyen onayları açar (akış bağlanmadan gelmiş olabilirler).
  async function webGirisEsitle() {
    try {
      const r = await api("/api/webgiris");
      for (const o of r.bekleyenler || []) webGirisDiyalogu(o);
    } catch { /* AND ile Giriş yok */ }
  }

  function kisaKimlik(p) {
    return p && p.length > 14 ? p.slice(0, 8) + "…" + p.slice(-4) : p || "";
  }

  function webGirisDiyalogu(o) {
    if (webGirisDiyaloglari.has(o.id)) return;
    const ist = o.istek;
    const istenen = (x) => (ist.istenenler || []).includes(x);
    const zorunlu = (x) => (ist.zorunlu || []).includes(x);
    let karar = false;
    const secim = (etiket, deger, varsayilan, kilitli) => {
      const kutu = el("input", { type: "checkbox", checked: varsayilan || kilitli, disabled: kilitli });
      return { kutu, satir: el("label", { class: "webgiris-secim" }, kutu, el("span", null, etiket), deger ? el("span", { class: "soluk es-aralikli" }, deger) : null,
        kilitli ? el("span", { class: "rozet" }, t("site zorunlu tutuyor")) : null) };
    };
    const ad = istenen("ad") ? secim(t("Görünen ad"), o.ad || t("adsız"), true, zorunlu("ad")) : null;
    const kimlik = istenen("and_kimligi") ? secim(t("AND kimliğin"), kisaKimlik(o.peer), false, zorunlu("and_kimligi")) : null;
    const hatirla = o.kanal === "yerel" ? secim(t("Bu siteyi hatırla: bir dahaki sefere sormadan giriş yap"), "", false, false) : null;
    // Daha önce tarayıcının doğruladığı yoldan girilen siteye bu kez and:// ya
    // da kodla istek geldi: taklit site belirtisi olabilir. Onay, kullanıcı
    // adres çubuğunu doğruladığını işaretleyince açılır (servis de bunu ister).
    const onceYerel = o.kanal !== "yerel" && !!o.once_yerel;
    const adresAdi = String(ist.koken || "").split("://").pop();
    const adres = onceYerel ? secim(tf("Tarayıcımın adres çubuğunda %s yazıyor", adresAdi), "", false, false) : null;
    if (adres) adres.satir.classList.add("adres");
    const govde = el("div", { class: "webgiris", tabindex: "-1" },
      el("div", { class: "webgiris-ust" },
        el("div", null, el("div", { class: "webgiris-site" }, ist.ad || ist.alan), el("div", { class: "soluk es-aralikli" }, ist.koken)),
        el("div", { class: "webgiris-kod es-aralikli", title: t("Sayfadaki kod bununla aynı olmalı") }, ist.kod || "")),
      o.kanal === "yerel"
        ? el("p", { class: "webgiris-dogrulandi" }, ikon("muhur"), tf("Tarayıcın bu isteğin %s adresinden geldiğini doğruladı.", ist.koken))
        : onceYerel
          ? el("p", { class: "webgiris-uyari guclu", role: "alert" }, ikon("uyari"), tf("Bu siteye daha önce tarayıcının doğruladığı yoldan girmiştin, bu kez adres doğrulanamadı. Taklit bir site gerçek sitenin isteğini sana onaylatmaya çalışıyor olabilir: tarayıcının adres çubuğunda %s yazmıyorsa vazgeç.", adresAdi))
          : el("p", { class: "webgiris-uyari" }, ikon("uyari"), tf("Bu isteği tarayıcında %s sitesinde sen başlattıysan ve sayfadaki kod bununla aynıysa onayla.", ist.alan)),
      adres ? adres.satir : null,
      o.gelistirici ? el("p", { class: "rozet uyari" }, t("geliştirici kipi")) : null,
      ad || kimlik ? el("h4", null, t("Paylaşılacaklar")) : null,
      ad ? ad.satir : null,
      kimlik ? kimlik.satir : null,
      el("p", { class: "paragraf soluk" }, t("Site yalnızca bu siteye özel bir kimlik alır; siteler seni birbirleriyle eşleştiremez. E-posta ya da parola paylaşılmaz.")),
      hatirla ? hatirla.satir : null);
    const tarayiciyaDon = () => {
      // Android: AND bu giriş için açıldıysa kullanıcı tarayıcıya döner.
      if (window.AndKopru && typeof window.AndKopru.girisTamam === "function") window.AndKopru.girisTamam();
    };
    let kilit = 0;
    let kilitli = false;
    let isleniyor = false;
    const onayDugmesi = el("button", { class: "dugme birincil", disabled: true }, ikon("muhur"), o.ilk ? t("Kaydol") : t("Giriş yap"));
    const vazgecDugmesi = el("button", { class: "dugme" }, tb("vazgeç"));
    // Onay düğmesi kilitliyken ya da adres kutusu işaretsizken kapalıdır.
    const dugmeyiGuncelle = () => {
      const adresEksik = !!(adres && !adres.kutu.checked);
      onayDugmesi.disabled = isleniyor || kilitli || adresEksik;
      onayDugmesi.title = adresEksik ? t("Onaylamak için önce adres çubuğuna bakıp kutuyu işaretle.") : "";
    };
    const gonder = async (onay) => {
      if (isleniyor) return;
      isleniyor = true;
      vazgecDugmesi.disabled = true;
      dugmeyiGuncelle();
      try {
        await api("/api/webgiris/karar", { id: o.id, onay, ad: !!(ad && ad.kutu.checked), and_kimligi: !!(kimlik && kimlik.kutu.checked),
          hatirla: !!(hatirla && hatirla.kutu.checked), adres: !!(adres && adres.kutu.checked) });
        karar = true;
        if (onay && o.kanal === "yerel") bildir(tf("%s sitesine giriş yapılıyor…", ist.alan), "iyi");
        kapat();
        tarayiciyaDon();
      } catch (e) {
        isleniyor = false;
        vazgecDugmesi.disabled = false;
        dugmeyiGuncelle();
        bildir(e.message, "hata");
      }
    };
    onayDugmesi.addEventListener("click", () => gonder(true));
    vazgecDugmesi.addEventListener("click", () => gonder(false));
    const kilitle = () => {
      kilitli = true;
      dugmeyiGuncelle();
      clearTimeout(kilit);
      kilit = setTimeout(() => { kilitli = false; dugmeyiGuncelle(); }, WEBGIRIS_KILIT_MS);
    };
    if (adres) adres.kutu.addEventListener("change", dugmeyiGuncelle);
    kilitle();
    window.addEventListener("focus", kilitle);
    const kapat = pencereAc({
      baslik: o.ilk ? tf("%s hesap açmak istiyor", ist.alan) : tf("%s giriş yapmak istiyor", ist.alan),
      govde,
      odak: govde,
      dugmeler: [
        vazgecDugmesi,
        onayDugmesi,
      ],
      kapaninca: () => {
        clearTimeout(kilit);
        window.removeEventListener("focus", kilitle);
        // Diyalog kararsız kapandıysa (Esc, perde) reddedilmiş sayılır;
        // iptal olayıyla kapandıysa onay zaten yok.
        if (!karar && !isleniyor && webGirisDiyaloglari.has(o.id)) {
          api("/api/webgiris/karar", { id: o.id, onay: false }).catch(() => {}).finally(tarayiciyaDon);
        }
        webGirisDiyaloglari.delete(o.id);
      },
    });
    webGirisDiyaloglari.set(o.id, kapat);
  }

  // ── Ayarlar › Hesap ───────────────────────────────────────────────────
  // Görünen ad ve kimlik, bağlı cihazlar (Cihaz ekle ile bu hesabı aynı
  // ağdaki başka bir cihaza verme) ve şifre değiştirme.

  let cihazEkleDinleyici = null; // açık Cihaz ekle penceresinin olay işleyicisi

  async function hesapSekmesi(ic) {
    const h = await api("/api/hesap");
    const cihazKarti = (c) => el("div", { class: "eklenti-karti" },
      el("div", { class: "eklenti-simgesi" }, ikon(c.yon === "buraya" ? "masaustu" : "ag")),
      el("div", { class: "bilgi" },
        el("div", { class: "ad" }, c.ad),
        el("div", { class: "ust-bilgi" }, (c.yon === "buraya" ? t("hesap buraya bu cihazdan alındı") : t("hesap bu cihaza buradan verildi")) + " · " + c.tarih)),
      el("div", { class: "islemler" }, el("button", { class: "dugme kucuk", type: "button", on: { click: async () => {
        if (!await onayla(tf("%s listeden kaldırılsın mı?", c.ad), t("Yalnızca bu listedeki kayıt silinir; o cihazdaki hesap açık kalır. Bir cihazdaki hesabı orada kimlik dosyasını silerek kapatabilirsin."), t("Kaldır"), true)) return;
        try { await api("/api/hesap/cihaz-sil", { id: c.id }); sayfaCiz(); } catch (e) { bildir(e.message, "hata"); }
      } } }, t("Listeden kaldır"))));

    const eski = sifreGirdisi(t("mevcut şifre"));
    const yeni = sifreGirdisi(t("yeni şifre"));
    const tekrar = sifreGirdisi(t("yeni şifre (tekrar)"));
    const guc = gucGostergesi(yeni);
    const yeniAlani = sifreAlani(yeni, guc, t("En az 8 karakter; uzun bir cümle ya da harf, rakam ve simge karışımı seç. Yalnızca bu cihazda kullanılır."));
    yeniAlani.querySelector("label").textContent = t("Yeni şifre");
    const hata = hataAlani();
    const degistir = el("button", { class: "dugme birincil", type: "submit" }, ikon("kilit"), t("Şifreyi değiştir"));
    const sifreFormu = el("form", { class: "sifre-formu" }, hata,
      alan(t("Mevcut şifre"), eski), yeniAlani, alan(t("Yeni şifre (tekrar)"), tekrar), degistir);
    gonderilebilir(sifreFormu, degistir, async () => {
      hata.goster("");
      try {
        await api("/api/hesap/sifre", { eski: eski.value, yeni: yeni.value, tekrar: tekrar.value });
        for (const g of [eski, yeni, tekrar]) g.value = "";
        guc.etiket.textContent = "";
        guc.cubuk.className = "guc-cubugu";
        bildir(t("Şifren değişti. Bu cihazda artık yeni şifrenle açarsın."), "iyi");
      } catch (e) {
        hata.goster(e.message);
        bekletmeUygula(degistir, e.bekle);
        if (e.durum === 401) { eski.value = ""; eski.focus(); }
      }
    });

    const satir = (etiket, deger) => el("div", { class: "kimlik-satiri" },
      el("div", { class: "kimlik-ust" }, el("span", null, etiket)), el("code", null, deger || "—"));
    bosalt(ic, el("div", { class: "hesap-duzen" },
      el("div", null,
        el("div", { class: "bolum" }, el("h3", null, t("Hesap")),
          el("div", { class: "kutu kimlik-kutusu" },
            satir(t("Görünen ad"), h.ad || t("(henüz bilinmiyor)")),
            satir(t("Kimlik"), h.kimlik),
            satir(t("Bu cihaz"), h.cihaz))),
        el("div", { class: "bolum" }, el("h3", null, t("Cihazlar")),
          el("p", { class: "paragraf soluk" }, t("Bu hesabı aynı Wi-Fi'daki başka bir cihaza (ör. telefonuna) almak için Cihaz ekle'ye dokun; o cihazda giriş ekranında \"Diğer cihazımdaki hesapla gir\"i seç. Adın ve şifren de gelir.")),
          el("button", { class: "dugme birincil", type: "button", on: { click: cihazEklePenceresi } }, ikon("arti"), t("Cihaz ekle")),
          h.cihazlar.length ? el("div", { class: "kutu cihaz-listesi" }, h.cihazlar.map(cihazKarti)) : el("p", { class: "soluk" }, t("Henüz bağlı bir cihaz yok.")))),
      el("div", { class: "bolum" }, el("h3", null, t("Şifreyi değiştir")),
        el("p", { class: "paragraf soluk" }, t("Şifre yalnızca bu cihazdaki kimlik dosyasını korur; diğer cihazlarındaki şifreler değişmez. Çok sayıda yanlış denemeden sonra yeni deneme bir süre bekletilir.")),
        el("div", { class: "kutu" }, el("div", { class: "kutu-ic" }, sifreFormu)))));
  }

  // cihazEklePenceresi: şifre → bağlama oturumu (diğer cihaz bu cihazı
  // bulur) → istek gelince iki ekrandaki kod karşılaştırılıp onaylanır →
  // hesap aktarılır.
  function cihazEklePenceresi() {
    const govde = el("div", { class: "cihaz-ekle" });
    let bitti = false;
    let oturumAcik = false;
    let sureZamani = null;
    let yoklama = null;
    const temizle = () => {
      clearInterval(sureZamani);
      clearInterval(yoklama);
      cihazEkleDinleyici = null;
    };
    const kapat = pencereAc({
      baslik: t("Cihaz ekle"), govde,
      kapaninca: () => {
        temizle();
        if (oturumAcik && !bitti) api("/api/cihaz-ekle/kapat", {}).catch(() => {});
        if (D.gorunum === "ayarlar" && D.ayarSekmesi === "hesap") sayfaCiz();
      },
    });

    const sifre = sifreGirdisi(t("şifre"));
    const hata = hataAlani();
    const basla = el("button", { class: "dugme birincil", type: "submit" }, ikon("kilit"), t("Başlat"));
    const form = el("form", null,
      el("p", { class: "paragraf soluk" }, t("Hesabını vermeden önce bu cihazdaki şifreni doğrula.")),
      hata, alan(t("Şifre"), sifre),
      el("div", { class: "dugme-satiri" }, el("button", { class: "dugme", type: "button", on: { click: () => kapat() } }, tb("vazgeç")), basla));
    gonderilebilir(form, basla, async () => {
      hata.goster("");
      try {
        const r = await api("/api/cihaz-ekle", { sifre: sifre.value });
        sifre.value = "";
        oturumAcik = true;
        bekleme(r, Date.now() + r.sure * 1000);
      } catch (e) {
        hata.goster(e.message);
        bekletmeUygula(basla, e.bekle);
        sifre.value = "";
        sifre.focus();
      }
    });
    bosalt(govde, form);

    let bitis = 0;
    let bilgi = null;
    const sureYazisi = el("span", { class: "es-aralikli" });
    const sureGuncelle = () => {
      const kalan = Math.max(0, Math.ceil((bitis - Date.now()) / 1000));
      sureYazisi.textContent = Math.floor(kalan / 60) + ":" + String(kalan % 60).padStart(2, "0");
    };
    function bekleme(r, son, not) {
      bilgi = r;
      if (son) bitis = son;
      bosalt(govde,
        not ? el("div", { class: "uyari-kutusu" }, ikon("uyari"), el("div", null, not)) : null,
        el("ol", { class: "cihaz-ekle-adimlar" },
          el("li", null, t("Diğer cihazda AND'ı aç (yoksa kur).")),
          el("li", null, t("Giriş ekranında \"Diğer cihazımdaki hesapla gir\"e dokun.")),
          el("li", null, tf("Listede %s görünür; ona dokun.", r.cihaz))),
        r.adresler && r.adresler.length
          ? el("div", { class: "cihaz-ekle-adres" }, el("span", null, t("Listede görünmezse bu adresi yaz:")),
            r.adresler.map((a) => el("code", { class: "es-aralikli" }, a)))
          : null,
        el("div", { class: "esle-araniyor" }, el("div", { class: "donen kucuk" }), t("Bekleniyor…"), el("span", { class: "bosluk" }), sureYazisi),
        el("div", { class: "dugme-satiri" }, el("button", { class: "dugme", type: "button", on: { click: () => kapat() } }, t("Kapat"))));
      clearInterval(sureZamani);
      sureGuncelle();
      sureZamani = setInterval(sureGuncelle, 1000);
    }
    function istek(i) {
      const karar = async (onay) => {
        try {
          await api("/api/cihaz-ekle/karar", { id: i.id, onay });
          if (!onay) { bitti = true; sonuc(t("İstek reddedildi; bağlama kapandı."), false); }
          else bosalt(govde, el("div", { class: "esle-araniyor" }, el("div", { class: "donen kucuk" }), tf("%s hesabı kaydediyor…", i.cihaz)));
        } catch (e) { bildir(e.message, "hata"); bekleme(bilgi); }
      };
      bosalt(govde,
        el("p", { class: "paragraf" }, tf("%s bu hesaba bağlanmak istiyor.", i.cihaz)),
        el("div", { class: "esle-kod", "aria-label": i.kod }, i.kod),
        el("div", { class: "uyari-kutusu" }, ikon("uyari"),
          el("div", null, t("Bu kod diğer cihazdakiyle aynı mı? Aynı değilse ya da bu isteği sen başlatmadıysan reddet: onaylarsan hesabın o cihaza geçer."))),
        el("div", { class: "dugme-satiri" },
          el("button", { class: "dugme tehlike", type: "button", on: { click: () => karar(false) } }, t("Reddet")),
          el("button", { class: "dugme birincil", type: "button", on: { click: () => karar(true) } }, ikon("tamam"), t("Onayla"))));
    }
    function sonuc(metin, iyi) {
      temizle();
      bosalt(govde,
        el("div", { class: iyi ? "bilgi-kutusu" : "uyari-kutusu" }, ikon(iyi ? "tamam" : "uyari"), el("div", null, metin)),
        el("div", { class: "dugme-satiri" }, el("button", { class: "dugme birincil", type: "button", on: { click: () => kapat() } }, t("Kapat"))));
    }
    let sonIstek = "";
    const olay = (v) => {
      if (bitti) return;
      switch (v.tur) {
        case "istek": if (v.istek && v.istek.id !== sonIstek) { sonIstek = v.istek.id; istek(v.istek); } break;
        case "iptal": if (bilgi) bekleme(bilgi, 0, t("Diğer cihazdaki istek kapandı; oradan yeniden denenebilir.")); sonIstek = ""; break;
        case "hata": if (bilgi) bekleme(bilgi, 0, v.metin); break;
        case "tamam": bitti = true; sonuc(tf("%s bu hesaba bağlandı. Orada adın ve hesabınla AND açılıyor.", v.cihaz), true); break;
        case "bitti": bitti = true; sonuc(t("Bağlama süresi doldu ya da kapandı. Yeniden denemek için Cihaz ekle'ye dokun."), false); break;
      }
    };
    cihazEkleDinleyici = olay;
    // Canlı olay kaçırılırsa diye arada bir sorulur.
    yoklama = setInterval(async () => {
      if (!oturumAcik || bitti) return;
      try {
        const d = await api("/api/cihaz-ekle");
        if (!d.acik) olay({ tur: "bitti" });
        else if (d.istek) olay({ tur: "istek", istek: d.istek });
      } catch { /* yeniden denenir */ }
    }, 3000);
  }

  async function webGirisSekmesi(ic) {
    const r = await api("/api/webgiris");
    if (!r.var) { bosalt(ic, bosDurum("kure", t("AND ile Giriş bu AND'da yok"))); return; }
    for (const o of r.bekleyenler || []) webGirisDiyalogu(o);
    const anahtarli = (baslik, aciklama, deger, degisti) => {
      const k = el("input", { type: "checkbox", checked: deger, "aria-label": baslik });
      k.addEventListener("change", () => degisti(k));
      return el("div", { class: "eklenti-karti" },
        el("div", { class: "bilgi" }, el("div", { class: "ad" }, baslik), el("p", { class: "aciklama" }, aciklama)),
        el("div", { class: "islemler" }, el("label", { class: "anahtar" }, k, el("span"))));
    };
    const ayarla = async (k, alan) => {
      try {
        const g = { acik: r.acik, gelistirici: r.gelistirici };
        g[alan] = k.checked;
        const y = await api("/api/webgiris/ayar", g);
        r.acik = y.acik; r.gelistirici = y.gelistirici;
        bildir(t("Kaydedildi."), "iyi");
      } catch (e) { k.checked = !k.checked; bildir(e.message, "hata"); }
    };
    const adres = el("input", { class: "girdi", placeholder: "ornek.com", "aria-label": t("Site adresi"), autocomplete: "off",
      inputmode: "url", autocapitalize: "off", autocorrect: "off", spellcheck: "false", enterkeyhint: "next" });
    const kod = el("input", { class: "girdi es-aralikli", placeholder: "K7Q4-M2XD", "aria-label": t("Kod"), autocomplete: "off", maxlength: 16,
      autocapitalize: "characters", autocorrect: "off", spellcheck: "false", enterkeyhint: "go" });
    // Sayfanın gösterdiği "adres · KOD" satırı bir kerede yapıştırılabilir:
    // adres ve kod kendi kutularına ayrılır.
    adres.addEventListener("paste", (e) => {
      const m = /^\s*(\S+?)\s*[·•|,]?\s+([A-Za-z0-9]{4}-?[A-Za-z0-9]{4})\s*$/.exec((e.clipboardData || window.clipboardData).getData("text") || "");
      if (!m) return;
      e.preventDefault();
      adres.value = m[1];
      kod.value = m[2].toUpperCase();
      kod.focus();
    });
    adres.addEventListener("keydown", (e) => { if (e.key === "Enter" && !kod.value) { e.preventDefault(); kod.focus(); } });
    const kodGonder = async (e) => {
      e.preventDefault();
      try {
        await api("/api/webgiris/kod", { adres: adres.value, kod: kod.value });
        bildir(t("Siteyle bağlantı kuruluyor; onay penceresi birazdan açılır."), "bilgi");
        kod.value = "";
      } catch (err) { bildir(err.message, "hata"); }
    };
    const siteKarti = (s) => el("div", { class: "eklenti-karti" },
      el("div", { class: "eklenti-simgesi" }, ikon("kure")),
      el("div", { class: "bilgi" },
        el("div", { class: "ad" }, s.ad || s.alan, s.hatirla ? el("span", { class: "rozet" }, t("hatırlanıyor")) : null),
        el("div", { class: "ust-bilgi" }, s.alan + " · " + tf("son giriş %s", neZaman(s.son))),
        el("div", { class: "izinler" }, (s.paylasilanlar || []).map((p) => el("span", { class: "rozet kategori" }, p === "ad" ? t("görünen ad") : t("AND kimliği"))))),
      el("div", { class: "islemler" }, el("button", { class: "dugme kucuk", on: { click: async () => {
        if (!await onayla(tf("%s unutulsun mu?", s.alan), t("Bu cihazdaki kaydı ve hatırlamayı siler. Sitedeki hesabın silinmez; ona yeniden AND ile girebilirsin."), t("Unut"), true)) return;
        try { await api("/api/webgiris/unut", { alan: s.alan }); sayfaCiz(); } catch (e) { bildir(e.message, "hata"); }
      } } }, t("Unut"))));
    bosalt(ic,
      el("div", { class: "bolum" }, el("h3", null, t("Web sitelerine AND ile giriş")),
        el("div", { class: "kutu" },
          anahtarli(t("AND ile Giriş"), t("Açıkken \"AND ile kaydol\" düğmesi olan siteler, senin onayınla seni AND kimliğinle tanır. Her siteye ayrı bir kimlik verilir; e-posta ya da parola paylaşılmaz."), r.acik, (k) => ayarla(k, "acik")),
          anahtarli(t("Geliştirici kipi"), t("http://localhost adreslerindeki sitelere de izin verir. Yalnızca kendi bilgisayarında site geliştirirken aç."), r.gelistirici, (k) => ayarla(k, "gelistirici")))),
      el("div", { class: "bolum" }, el("h3", null, t("Kodla giriş")),
        el("p", { class: "paragraf soluk" }, t("Siteyi AND'ın olmadığı bir cihazda açtıysan, sayfanın gösterdiği adresi ve kodu buraya yaz; giriş bu cihazdaki AND'la yapılır. İkisini birlikte yapıştırabilirsin.")),
        el("form", { class: "kodla-giris", on: { submit: kodGonder } }, adres, kod, el("button", { class: "dugme birincil", type: "submit" }, ikon("muhur"), t("Giriş yap")))),
      el("div", { class: "bolum" }, el("h3", null, t("Bağlı siteler")),
        el("p", { class: "paragraf soluk" }, t("AND ile giriş yaptığın siteler. Bu kayıt yalnızca bu cihazdadır.")),
        r.siteler && r.siteler.length ? el("div", { class: "kutu" }, r.siteler.map(siteKarti)) : el("p", { class: "soluk" }, t("Henüz AND ile giriş yaptığın bir site yok."))));
  }

  async function eklentilerSekmesi(ic) {
    const [r, h] = await Promise.all([api("/api/eklentiler"), api("/api/harici").catch(() => null)]);
    const menuyuYenile = (menu) => {
      D.oturum.menu = menu || [];
      gezinmeCiz();
      bildirimleriYukle();
    };
    const veriTemizle = async (e, dugme) => {
      const evet = await onayla(
        tf("%s verileri temizlensin mi?", e.etiket),
        t("Eklentinin /data klasöründeki kayıtlı tüm dosyaları silinir; eklenti kurulu kalır."),
        t("Veriyi temizle"),
        true,
      );
      if (!evet) return;
      dugme.disabled = true;
      try {
        await terminaliAt(e.ad);
        arayuzuAt(e.ad);
        const s = await api("/api/eklenti/veri/temizle", { ad: e.ad });
        bildir(s.mesaj, "iyi");
        sayfaCiz();
      } catch (err) {
        dugme.disabled = false;
        bildir(err.message, "hata");
      }
    };
    const kaldirSor = (e) => new Promise((coz) => {
      if (!(e.harici && e.veriBoyutu > 0)) {
        const aciklama = e.harici
          ? t("Eklenti bu cihazdan kaldırılır; kendi kaydettiği dosyalar kalır. İstediğin zaman .and paketini yeniden yükleyebilirsin.")
          : t("Eklenti bu bilgisayardan silinir; kendi kaydettiği dosyalar kalır. İstediğin zaman Resmi eklentiler bölümünden yeniden kurabilirsin.");
        onayla(tf("%s kaldırılsın mı?", e.etiket), aciklama, tb("kaldır"), true).then((evet) => coz({ onay: evet, veriSil: false }));
        return;
      }
      const kutu = el("input", { type: "checkbox" });
      let secildi = false;
      const vazgec = el("button", { class: "dugme", type: "button" }, tb("vazgeç"));
      const onay = el("button", { class: "dugme tehlike", type: "button" }, tb("kaldır"));
      const kapat = pencereAc({
        baslik: tf("%s kaldırılsın mı?", e.etiket),
        govde: el("div", { class: "paket-tofu-onay" },
          el("p", { class: "paragraf soluk" }, t("Eklenti bu cihazdan kaldırılır; kendi kaydettiği dosyalar kalır. İstediğin zaman .and paketini yeniden yükleyebilirsin.")),
          el("label", { class: "webgiris-secim" }, kutu, el("span", null, tf("Kayıtlı /data verilerini de sil (%s)", paketBoyutuYaz(e.veriBoyutu))))),
        dugmeler: [vazgec, onay],
        kapaninca: () => { if (!secildi) coz({ onay: false, veriSil: false }); },
      });
      vazgec.addEventListener("click", () => { secildi = true; kapat(); coz({ onay: false, veriSil: false }); });
      onay.addEventListener("click", () => { secildi = true; const vs = !!kutu.checked; kapat(); coz({ onay: true, veriSil: vs }); });
    });
    const kaldir = async (e, dugme) => {
      const karar = await kaldirSor(e);
      if (!karar.onay) return;
      dugme.disabled = true;
      try {
        await terminaliAt(e.ad);
        arayuzuAt(e.ad);
        const s = await api("/api/eklenti/kaldir", { ad: e.ad, veriSil: karar.veriSil });
        menuyuYenile(s.menu);
        bildir(s.mesaj, "iyi");
        sayfaCiz();
      } catch (err) {
        dugme.disabled = false;
        bildir(err.message, "hata");
      }
    };
    const kart = (e) => {
      const anahtar = el("input", { type: "checkbox", checked: e.etkin, "aria-label": t("Etkin") });
      anahtar.addEventListener("change", async () => {
        try {
          const s = await api("/api/eklenti/etkin", { ad: e.ad, etkin: anahtar.checked });
          // Kapatılan eklenti AND'ın içinde çalışıyorsa o da durur: menüden
          // kalkınca ekranına ulaşılamaz.
          if (!anahtar.checked) {
            await terminaliAt(e.ad);
            arayuzuAt(e.ad);
          }
          D.oturum.menu = s.menu;
          gezinmeCiz();
          bildirimleriYukle();
          sayfaCiz();
        } catch (err) {
          anahtar.checked = !anahtar.checked;
          bildir(err.message, "hata");
        }
      });
      const veriDugmesi = (e.wasm && e.veriBoyutu > 0)
        ? el("button", { class: "dugme kucuk", title: t("Veriyi temizle") }, t("Veriyi temizle"))
        : null;
      if (veriDugmesi) veriDugmesi.addEventListener("click", () => veriTemizle(e, veriDugmesi));
      const kaldirDugmesi = (e.resmi || e.harici) ? el("button", { class: "dugme kucuk tehlike", title: tb("kaldır") }, tb("kaldır")) : null;
      if (kaldirDugmesi) kaldirDugmesi.addEventListener("click", () => kaldir(e, kaldirDugmesi));
      return el("div", { class: "eklenti-karti" },
        el("div", { class: "eklenti-simgesi" },
          e.simge ? el("img", { class: "eklenti-paket-simge", src: e.simge, alt: "" }) : ikon(kategoriIkonu(e.kategoriKodu))),
        el("div", { class: "bilgi" },
          el("div", { class: "ad" },
            e.etiket,
            e.wasm ? el("span", { class: "rozet iyi" }, ".and") : null,
            e.imzali ? el("span", { class: "rozet iyi", title: e.yayinciParmakIzi || "" }, t("İmzalı")) : null,
            e.harici ? el("span", { class: "rozet uyari" }, t("dışarıdan")) : null,
            e.veriBoyutu > 0 ? el("span", { class: "rozet kategori", title: "/data" }, paketBoyutuYaz(e.veriBoyutu)) : null),
          el("div", { class: "ust-bilgi" }, [e.surum && "v" + e.surum, e.yazar, e.yayinciParmakIzi].filter(Boolean).join(" · ")),
          e.aciklama ? el("p", { class: "aciklama" }, e.aciklama) : null,
          e.izinler && e.izinler.length ? el("div", { class: "izinler" }, e.izinler.map((iz) => el("span", { class: "rozet kategori", title: iz.aciklama }, iz.baslik))) : null),
        el("div", { class: "islemler" },
          el("label", { class: "anahtar" }, anahtar, el("span")),
          e.etkin && !e.tema ? el("button", { class: "dugme kucuk", on: { click: () => eklentiGoster(e.ad) } }, ikon(kategoriIkonu(e.kategoriKodu)), tb("aç")) : null,
          veriDugmesi,
          kaldirDugmesi));
    };

    const dosyaGirdisi = el("input", { type: "file", accept: ".and,.zip,.tar.gz,.tgz", class: "gizli" });
    const dosyaDugmesi = el("button", { type: "button", class: "dugme birincil" }, ikon("indir"), t("Dosya seç (.and)"));
    let yukleniyor = false;
    const dosyaYukle = async (dosya) => {
      if (!dosya || yukleniyor) return;
      yukleniyor = true;
      dosyaDugmesi.disabled = true;
      bosalt(dosyaDugmesi, ikon("indir"), t("İnceleniyor…"));
      try {
        const fd = new FormData();
        fd.append("dosya", dosya);
        const res = await fetch("/api/eklenti/paket/yukle", {
          method: "POST",
          headers: { "X-AND": "1" },
          body: fd,
        });
        const j = await res.json().catch(() => ({}));
        if (!res.ok) throw new Error(j.hata || t("Paket okunamadı."));
        if (j.paket) eklentiPaketDiyalogu(j.paket);
      } catch (err) {
        bildir(err.message, "hata");
      } finally {
        yukleniyor = false;
        dosyaDugmesi.disabled = false;
        bosalt(dosyaDugmesi, ikon("indir"), t("Dosya seç (.and)"));
        dosyaGirdisi.value = "";
      }
    };
    dosyaDugmesi.addEventListener("click", () => dosyaGirdisi.click());
    dosyaGirdisi.addEventListener("change", () => { if (dosyaGirdisi.files && dosyaGirdisi.files[0]) dosyaYukle(dosyaGirdisi.files[0]); });

    const surukleAlani = el("div", { class: "eklenti-surukle" },
      el("div", { class: "eklenti-surukle-metin" },
        el("b", null, t(".and eklenti paketi yükle")),
        el("span", { class: "soluk" }, t("Bilgisayarda çift tıklayarak, sürükleyip bırakarak ya da dosyayı seçerek kur. Aynı .and dosyası Windows, Linux, macOS ve Android'de izole korumalı alanda çalışır."))),
      el("div", { class: "eklenti-surukle-dugme" }, dosyaGirdisi, dosyaDugmesi));
    surukleAlani.addEventListener("dragover", (ev) => { ev.preventDefault(); surukleAlani.classList.add("uzerinde"); });
    surukleAlani.addEventListener("dragleave", () => surukleAlani.classList.remove("uzerinde"));
    surukleAlani.addEventListener("drop", (ev) => {
      ev.preventDefault();
      surukleAlani.classList.remove("uzerinde");
      if (ev.dataTransfer && ev.dataTransfer.files && ev.dataTransfer.files[0]) dosyaYukle(ev.dataTransfer.files[0]);
    });

    const adresGirdisi = el("input", {
      class: "girdi",
      type: "url",
      placeholder: "https://.../eklenti.and",
      "aria-label": t("Paket bağlantısı"),
      autocomplete: "off",
      autocapitalize: "off",
      spellcheck: "false",
    });
    const adresDugmesi = el("button", { type: "submit", class: "dugme" }, ikon("kure"), t("İndir ve incele"));
    const adresFormu = el("form", {
      class: "eklenti-adres-form",
      on: {
        submit: async (ev) => {
          ev.preventDefault();
          const adres = adresGirdisi.value.trim();
          if (!adres) return;
          adresDugmesi.disabled = true;
          bosalt(adresDugmesi, ikon("kure"), t("İnceleniyor…"));
          try {
            const j = await api("/api/eklenti/paket/adres", { adres });
            if (j.paket) eklentiPaketDiyalogu(j.paket);
            adresGirdisi.value = "";
          } catch (err) {
            bildir(err.message, "hata");
          } finally {
            adresDugmesi.disabled = false;
            bosalt(adresDugmesi, ikon("kure"), t("İndir ve incele"));
          }
        },
      },
    }, adresGirdisi, adresDugmesi);

    const toplulukBolumu = el("div", { class: "bolum" },
      el("h3", null, t("Topluluk eklentisi (.and)")),
      el("p", { class: "paragraf soluk" }, t("Resmi olmayan topluluk eklentilerini .and dosyası veya HTTPS bağlantısı olarak yükle. Kurulumdan önce izinler ve dosya özeti gösterilir.")),
      el("div", { class: "kutu eklenti-yukle" }, surukleAlani, adresFormu));

    // Resmi eklentiler AND'la gelmez; kullanıcı istediğini buradan kurar.
    // Liste GitHub'dan geldiği için sekme beklemeden çizilir, liste sonra dolar.
    const resmiKart = (e) => {
      const dugme = el("button", { class: "dugme kucuk birincil" }, ikon("indir"), tb("kur"));
      dugme.addEventListener("click", async () => {
        dugme.disabled = true;
        bosalt(dugme, ikon("indir"), t("Kuruluyor…"));
        try {
          const s = await api("/api/eklenti/kur", { ad: e.ad });
          menuyuYenile(s.menu);
          bildir(s.mesaj, "iyi");
          sayfaCiz();
        } catch (err) {
          dugme.disabled = false;
          bosalt(dugme, ikon("indir"), tb("kur"));
          bildir(err.message, "hata");
        }
      });
      return el("div", { class: "eklenti-karti" },
        el("div", { class: "eklenti-simgesi" }, ikon(kategoriIkonu(e.kategoriKodu))),
        el("div", { class: "bilgi" },
          el("div", { class: "ad" }, e.etiket),
          el("div", { class: "ust-bilgi" }, [e.surum && "v" + e.surum, e.kategori].filter(Boolean).join(" · ")),
          e.aciklama ? el("p", { class: "aciklama" }, e.aciklama) : null,
          e.izinler && e.izinler.length ? el("div", { class: "izinler" }, e.izinler.map((iz) => el("span", { class: "rozet kategori", title: iz.aciklama }, iz.baslik))) : null),
        el("div", { class: "islemler" }, dugme));
    };
    const resmiListesi = el("div", { class: "kutu kutu-ic soluk" }, t("Resmi eklentiler yükleniyor…"));
    const resmiBolumu = el("div", { class: "bolum" }, el("h3", null, t("Resmi eklentiler")),
      el("p", { class: "paragraf soluk" }, t("AND geliştiricilerinin yayımladığı eklentiler. İstediğini kur: AND onu kendi sürümünün yayınından indirir, imzasını doğrular ve kendisiyle birlikte günceller.")),
      resmiListesi);
    // Kategoriler sütunlara akar (gazete sütunu gibi): geniş pencerede yan
    // yana dizilir, sayfanın sağı boş kalmaz.
    bosalt(ic, h && h.var ? hariciBolumu(h) : null, el("div", { class: "bolum" }, el("h3", null, t("Kurulu eklentiler")),
      el("p", { class: "paragraf soluk" }, t("Eklentiler AND'ın içinde açılır. Kapattığın eklenti menüde görünmez.")),
      r.eklentiler.length
        ? el("div", { class: "eklenti-akisi" }, bolumle(r.eklentiler).map((g) => el("div", { class: "eklenti-bolumu" },
          el("h4", null, ikon(kategoriIkonu(g.ogeler[0].kategoriKodu)), g.kategori, el("span", { class: "sayi" }, String(g.ogeler.length))),
          el("div", { class: "kutu" }, g.ogeler.map(kart)))))
        : bosDurum("eklenti", t("Eklenti yok"), t("Aşağıdaki resmi eklentilerden istediğini kurabilirsin."))),
      toplulukBolumu,
      resmiBolumu);
    let rr;
    try {
      rr = await api("/api/eklentiler/resmi");
    } catch (err) {
      rr = { eklentiler: [], hata: err.message };
    }
    if (!resmiListesi.isConnected) return;
    const kurulabilir = rr.eklentiler.filter((e) => !e.kurulu);
    resmiListesi.replaceWith(rr.hata ? el("div", { class: "kutu kutu-ic soluk" }, rr.hata)
      : kurulabilir.length ? el("div", { class: "kutu" }, kurulabilir.map(resmiKart))
        : el("div", { class: "kutu kutu-ic soluk" }, t("Bütün resmi eklentiler kurulu.")));
  }

  let aktifPaketDiyalogKapat = null;
  function paketBoyutuYaz(n) {
    if (!n || n < 1024) return (n || 0) + " B";
    if (n < 1048576) return (n / 1024).toFixed(1) + " KB";
    return (n / 1048576).toFixed(1) + " MB";
  }

  function eklentiPaketDiyalogu(p) {
    if (!p || !p.id) return;
    if (aktifPaketDiyalogKapat) {
      aktifPaketDiyalogKapat();
      aktifPaketDiyalogKapat = null;
    }
    let kararVerildi = false;
    const kurDugme = el("button", { class: "dugme birincil" }, p.guncelleme ? t("Güncelle") : tb("kur"));
    const vazgecDugme = el("button", { class: "dugme" }, tb("vazgeç"));

    const guvenlikKutusu = p.wasm
      ? el("div", { class: "paket-guvenlik iyi" }, ikon("kalkan"),
        el("div", null,
          el("b", null, t("İzole korumalı alan (.and)")),
          el("span", null, t("Bu eklenti sistemine, başka dosyalara ve AND dışı ağa erişemeden yalnızca kendi izole veri klasörüyle (64 MB sınır) ve salt-okunur /assets alanıyla çalışır."))))
      : el("div", { class: "uyari-kutusu" }, ikon("uyari"),
        el("div", null, t("Bu paket yerli çalıştırılabilir program içeriyor (.wasm değil); işletim sisteminin yetkileriyle çalışır.")));

    const imzaKutusu = p.imzali
      ? el("div", { class: "paket-guvenlik iyi" }, ikon("muhur"),
        el("div", null,
          el("b", null, t("Geliştirici imzası doğrulandı")),
          el("span", null, t("Paketteki tüm dosyalar Ed25519 imzasıyla doğrulandı: "), el("code", { class: "es-aralikli paket-imza-kod" }, p.yayinciParmakIzi))))
      : (p.wasm
        ? el("div", { class: "uyari-kutusu" }, ikon("uyari"),
          el("div", null, t("Bu paket geliştirici imzası taşımıyor (imzasız).")))
        : null);

    let tofuKutu = null;
    const tofuAlani = p.tofuUyari
      ? (() => {
        tofuKutu = el("input", { type: "checkbox" });
        return el("div", { class: "paket-tofu-onay" },
          el("div", { class: "uyari-kutusu" }, ikon("uyari"), el("div", null, p.tofuUyari)),
          el("label", { class: "webgiris-secim" }, tofuKutu, el("span", null, t("Yayıncı anahtarı değişikliğini onaylıyorum"))));
      })()
      : null;
    if (tofuKutu) {
      kurDugme.disabled = true;
      tofuKutu.addEventListener("change", () => { kurDugme.disabled = !tofuKutu.checked; });
    }

    const govde = [
      el("div", { class: "paket-ozet" },
        el("div", { class: "eklenti-simgesi" },
          p.simge ? el("img", { class: "eklenti-paket-simge", src: p.simge, alt: "" }) : ikon(kategoriIkonu(p.kategoriKodu))),
        el("div", { class: "bilgi" },
          el("div", { class: "ad" },
            p.etiket,
            p.wasm ? el("span", { class: "rozet iyi" }, ".and") : el("span", { class: "rozet uyari" }, p.platform),
            p.imzali ? el("span", { class: "rozet iyi" }, t("İmzalı")) : null),
          el("div", { class: "ust-bilgi" }, [
            p.surum && "v" + p.surum,
            p.yazar,
            p.kategori,
            paketBoyutuYaz(p.boyut),
          ].filter(Boolean).join(" · ")),
          p.aciklama ? el("p", { class: "aciklama" }, p.aciklama) : null)),
      p.guncelleme
        ? el("div", { class: "uyari-kutusu" }, ikon("bilgi"),
          el("div", null, tf("%s zaten kurulu; bu sürümle güncellenecek.", p.etiket)))
        : null,
      tofuAlani,
      el("div", { class: "uyari-kutusu" }, ikon("uyari"),
        el("div", null, t("Bu eklenti resmi değildir ve AND geliştiricileri tarafından incelenmedi. Yalnızca güvendiğin kaynaklardan kur."))),
      guvenlikKutusu,
      imzaKutusu,
      p.yeniIzinler && p.yeniIzinler.length
        ? el("div", { class: "paket-yeni-izinler" },
          el("h4", null, t("Yeni istenen izinler")),
          el("div", { class: "izin-listesi" }, p.yeniIzinler.map((iz) => el("div", { class: "izin" }, ikon("uyari"), el("div", null, el("b", null, iz.baslik), el("span", null, iz.aciklama))))))
        : null,
      p.izinler && p.izinler.length
        ? el("div", { class: "izin-listesi" }, p.izinler.map((iz) => el("div", { class: "izin" }, ikon("kalkan"), el("div", null, el("b", null, iz.baslik), el("span", null, iz.aciklama)))))
        : el("p", { class: "paragraf soluk" }, t("Özel izin istemiyor: yalnızca herkese açık içeriği okuyabilir.")),
      (p.uyarilar || []).map((u) => el("div", { class: "uyari-kutusu" }, ikon("uyari"), el("div", null, u))),
      p.dosyalar && p.dosyalar.length
        ? el("details", { class: "paket-dosyalar" },
          el("summary", null, tf("Paket dosyaları (%d)", p.dosyalar.length)),
          el("div", { class: "paket-dosya-listesi" }, p.dosyalar.map((d) => el("div", { class: "paket-dosya-satir" },
            el("code", null, d.yol),
            el("span", { class: "soluk" }, paketBoyutuYaz(d.boyut))))))
        : null,
      el("div", { class: "paket-parmak-izi" },
        el("span", { class: "soluk" }, "SHA-256"),
        el("code", null, p.arsivOzeti || p.ozet)),
    ];

    let kapat = () => {};
    kurDugme.addEventListener("click", async () => {
      kararVerildi = true;
      kurDugme.disabled = true;
      vazgecDugme.disabled = true;
      bosalt(kurDugme, t("Kuruluyor…"));
      try {
        const s = await api("/api/eklenti/paket/onayla", {
          id: p.id,
          onay: true,
          anahtarDegisimiOnay: !!(tofuKutu && tofuKutu.checked),
        });
        D.oturum.menu = s.menu || [];
        gezinmeCiz();
        bildirimleriYukle();
        bildir(s.mesaj, "iyi");
        kapat();
        if (D.gorunum === "ayarlar" && D.ayarSekmesi === "eklentiler") sayfaCiz();
      } catch (err) {
        kararVerildi = false;
        kurDugme.disabled = false;
        vazgecDugme.disabled = false;
        bosalt(kurDugme, p.guncelleme ? t("Güncelle") : tb("kur"));
        bildir(err.message, "hata");
      }
    });
    vazgecDugme.addEventListener("click", () => kapat());

    kapat = pencereAc({
      baslik: tf("%s kurulsun mu?", p.etiket),
      govde,
      dugmeler: [vazgecDugme, kurDugme],
      kapaninca: () => {
        if (aktifPaketDiyalogKapat === kapat) aktifPaketDiyalogKapat = null;
        if (!kararVerildi) {
          kararVerildi = true;
          api("/api/eklenti/paket/onayla", { id: p.id, onay: false }).catch(() => {});
        }
      },
    });
    aktifPaketDiyalogKapat = kapat;
  }

  function kvSatiri(s) {
    return el("div", { class: "satir-kv" }, el("div", { class: "k" }, s.etiket),
      el("div", null, el("div", { class: "v " + (s.durum || "") }, s.deger), s.aciklama ? el("div", { class: "not" }, s.aciklama) : null));
  }

  async function agSekmesi(ic) {
    const a = await api("/api/ag");
    if (a.bos) { bosalt(ic, bosDurum("ag", a.bos)); return; }
    // Solda bu düğüm ve keşif, sağda (uzayabilen) bağlı düğümler listesi.
    bosalt(ic, el("div", { class: "ag-duzen" },
      el("div", null,
        el("div", { class: "bolum" }, el("h3", null, a.dugum.baslik), el("div", { class: "kutu satirlar" }, a.dugum.satirlar.map(kvSatiri))),
        el("div", { class: "bolum" }, el("h3", null, a.kesif.baslik), el("div", { class: "kutu satirlar" }, a.kesif.satirlar.map(kvSatiri)))),
      el("div", { class: "bolum" }, el("h3", null, a.esler.baslik, "  ", el("span", { class: "rozet kategori" }, a.esler.ozet)),
        a.esler.liste.length
          ? el("div", { class: "kutu" }, a.esler.liste.map((e) => el("div", { class: "es-satiri" },
            el("span", { class: "id", title: e.id }, e.id), el("span", { class: "soluk" }, e.adres), el("span", null, e.tasiyici), el("span", null, e.gecikme),
            e.etiketler && e.etiketler.length ? el("span", { class: "etiketler" }, e.etiketler.join("  ·  ")) : null)))
          : el("div", { class: "kutu kutu-ic soluk" }, a.esler.bos))));
  }

  // ── Eklenti açma ──────────────────────────────────────────────────────

  // izinSor, eklentinin istediği izinleri gösterir; kullanıcı izin verirse
  // kabul, vazgeçerse vazgec çağrılır.
  function izinSor(r, kabul, vazgec) {
    let verildi = false;
    const kapat = pencereAc({
      baslik: r.baslik,
      govde: [
        r.uyari ? el("div", { class: "uyari-kutusu" }, ikon("uyari"), el("div", null, r.uyari)) : null,
        el("div", { class: "izin-listesi" }, r.izinler.map((iz) => el("div", { class: "izin" }, ikon("kalkan"), el("div", null, el("b", null, iz.baslik), el("span", null, iz.aciklama))))),
        el("p", { class: "paragraf cok-soluk" }, r.not),
      ],
      dugmeler: [
        el("button", { class: "dugme", on: { click: () => kapat() } }, tb("vazgeç")),
        el("button", { class: "dugme birincil", on: { click: () => { verildi = true; kapat(); } } }, tb("izin ver ve aç")),
      ],
      kapaninca: () => (verildi ? kabul() : vazgec && vazgec()),
    });
  }

  // eklentiAc, eklentiyi kendi penceresinde açar (AND'ın içinde açılamadığında
  // ya da kullanıcı "Ayrı pencerede aç" dediğinde).
  async function eklentiAc(ad, onay) {
    try {
      const r = await api("/api/eklenti/ac", { ad, onay: !!onay });
      if (r.izinGerekli) { izinSor(r, () => eklentiAc(ad, true)); return; }
      const e = eklentiBilgisi(ad);
      bildir(tf("%s kendi penceresinde açıldı.", e ? e.etiket : ad), "iyi");
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  // ── Eklentiler AND'ın içinde ──────────────────────────────────────────
  //
  // Eklentinin terminal arayüzü AND'ın penceresindeki bir terminalde
  // (xterm.js) çalışır: ekranı /api/terminal/akis'ten gelir, tuşları
  // /api/terminal/yaz ile gider. Başka ekrana geçince eklenti kapanmaz;
  // dönünce kaldığı yerden görünür. xterm.js ilk eklenti açılırken yüklenir.

  const T = {}; // eklenti adı → terminal durumu
  let terminalAkisi = null;
  let xtermSozu = null;

  const eklentiBilgisi = (ad) => ((D.oturum && D.oturum.menu) || []).find((m) => m.ad === ad);
  const calisiyor = (ad) => !!(T[ad] && T[ad].oturum && !T[ad].bitti);

  function terminalDurumu(ad) {
    if (!T[ad]) T[ad] = { ad, oturum: null, term: null, fit: null, kutu: null, acik: false, ofs: 0, kuyruk: "", gonderiliyor: false, senkron: false, bekleyen: [], bitti: false, kod: 0, ayri: false, vazgecildi: false, aciliyor: false };
    return T[ad];
  }

  function xtermYukle() {
    if (!xtermSozu) {
      const betik = (src) => new Promise((tamam, hata) =>
        document.head.append(el("script", { src, on: { load: tamam, error: () => hata(new Error(t("Bir şeyler ters gitti."))) } })));
      document.head.append(el("link", { rel: "stylesheet", href: "xterm/xterm.css" }));
      xtermSozu = betik("xterm/xterm.js").then(() => betik("xterm-fit/addon-fit.js"));
      xtermSozu.catch(() => { xtermSozu = null; });
    }
    return xtermSozu;
  }

  // xterm.js, temasını ve hücre ölçülerini sayfaya <style> öğeleriyle ekler;
  // içerik güvenlik politikası (style-src 'self') satır içi stil öğelerini
  // uygulamaz. Bu öğelerin metni oluşturulabilir stil sayfalarına taşınır,
  // öğe değiştikçe güncellenir, öğe kaldırılınca sayfa da kalkar.
  const tasinanStiller = new Map();
  function stilTasi(s) {
    let sayfa = tasinanStiller.get(s);
    if (!sayfa) {
      sayfa = new CSSStyleSheet();
      tasinanStiller.set(s, sayfa);
      document.adoptedStyleSheets = [...document.adoptedStyleSheets, sayfa];
    }
    sayfa.replaceSync(s.textContent || "");
  }
  function stilBirak(s) {
    const sayfa = tasinanStiller.get(s);
    if (!sayfa) return;
    tasinanStiller.delete(s);
    document.adoptedStyleSheets = document.adoptedStyleSheets.filter((x) => x !== sayfa);
  }
  function stilleriIzle(kok) {
    const stiller = (d) => (d.nodeName === "STYLE" ? [d] : d.querySelectorAll ? [...d.querySelectorAll("style")] : []);
    new MutationObserver((kayitlar) => {
      for (const k of kayitlar) {
        const hedef = k.type === "characterData" ? k.target.parentNode : k.target;
        if (hedef && hedef.nodeName === "STYLE") stilTasi(hedef);
        for (const d of k.addedNodes) stiller(d).forEach(stilTasi);
        for (const d of k.removedNodes) stiller(d).forEach(stilBirak);
      }
    }).observe(kok, { childList: true, subtree: true, characterData: true });
  }

  // cozulmusRenk, bir CSS rengini (değişken, color-mix…) #rrggbb'ye çevirir:
  // terminalin teması uygulamanın etkin temasından türetilir.
  function cozulmusRenk(css) {
    const olcer = el("span");
    olcer.style.color = css;
    document.body.append(olcer);
    const c = getComputedStyle(olcer).color;
    olcer.remove();
    const k = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
    k.fillStyle = c;
    k.fillRect(0, 0, 1, 1);
    const [r, g, b] = k.getImageData(0, 0, 1, 1).data;
    return "#" + [r, g, b].map((x) => x.toString(16).padStart(2, "0")).join("");
  }

  function terminalTemasi() {
    const zemin = cozulmusRenk("var(--zemin)");
    const vurgu = cozulmusRenk("var(--vurgu)");
    return {
      background: zemin, foreground: cozulmusRenk("var(--yazi)"), cursor: vurgu, cursorAccent: zemin,
      selectionBackground: vurgu + "66", selectionForeground: "#ffffff",
      black: "#18181b", red: "#ff6b7d", green: "#3ecf8e", yellow: "#f2b94f", blue: "#6b8cff", magenta: "#c084fc", cyan: "#5fd7e6", white: "#d4d4d8",
      brightBlack: "#52525b", brightRed: "#ff8a98", brightGreen: "#6ee7b0", brightYellow: "#ffd27a", brightBlue: "#93a8ff", brightMagenta: "#d8b4fe", brightCyan: "#8be9f5", brightWhite: "#fafafa",
    };
  }

  function terminalTemalariniGuncelle() {
    for (const s of Object.values(T)) if (s.term) s.term.options.theme = terminalTemasi();
  }

  function base64Cozul(veri) {
    const s = atob(veri || "");
    const b = new Uint8Array(s.length);
    for (let i = 0; i < s.length; i++) b[i] = s.charCodeAt(i);
    return b;
  }

  // Bütün terminallerin çıktısı tek bir olay akışından gelir; her parça
  // akıştaki konumunu (ofs) taşır. Kaçırılan parça olursa (yavaş arayüz)
  // eksik kalan geçmişten çekilir.
  function terminalAkisiniAc() {
    if (terminalAkisi) return;
    terminalAkisi = new EventSource("/api/terminal/akis");
    let koptu = false;
    const bul = (id) => Object.values(T).find((s) => s.oturum === id);
    terminalAkisi.addEventListener("error", () => { koptu = true; });
    terminalAkisi.addEventListener("open", () => {
      if (koptu) {
        koptu = false;
        for (const s of Object.values(T)) if (s.oturum && s.term) senkronla(s);
      }
      // Akış kurulmadan önce arka planda kapanan eklentinin "bitti" olayı
      // kaçmış olabilir (ekranı açık olanları senkronla zaten günceller).
      api("/api/terminal/liste").then((r) => {
        let degisti = false;
        for (const x of r.terminaller) {
          const s = T[x.ad];
          if (s && s.oturum === x.id && x.bitti && !s.bitti) { Object.assign(s, { bitti: true, kod: x.kod }); degisti = true; }
        }
        if (degisti) gezinmeCiz();
      }).catch(() => {});
    });
    terminalAkisi.addEventListener("cikti", (e) => {
      const o = JSON.parse(e.data);
      const s = bul(o.id);
      if (!s || !s.term) return; // ekranı henüz kurulmadı: gösterilince geçmişten okunur
      if (s.senkron) s.bekleyen.push(o);
      else parcaYaz(s, o);
    });
    terminalAkisi.addEventListener("bitti", (e) => {
      const o = JSON.parse(e.data);
      const s = bul(o.id);
      if (!s) return;
      s.bitti = true;
      s.kod = o.kod;
      if (s.term) s.term.write("\x1b[?25l"); // imleç gizlenir
      gezinmeCiz();
      eklentiDurumuCiz(s);
    });
  }

  function parcaYaz(s, o) {
    const veri = base64Cozul(o.veri);
    const son = o.ofs + veri.length;
    if (son <= s.ofs) return; // zaten yazıldı
    if (o.ofs > s.ofs) { senkronla(s); return; } // bir parça kaçtı
    s.term.write(veri.subarray(s.ofs - o.ofs));
    s.ofs = son;
  }

  // senkronla, terminale s.ofs'tan sonraki çıktıyı geçmişten yazar. Geçmiş o
  // kadar eskiye gitmiyorsa terminal sıfırlanır ve eklentinin ekranı sözde
  // konsoldan yeniden boyanır.
  async function senkronla(s) {
    if (s.senkron || !s.oturum || !s.term) return;
    s.senkron = true;
    try {
      const g = await api("/api/terminal/gecmis?id=" + encodeURIComponent(s.oturum) + "&ofs=" + s.ofs);
      if (g.kesik) s.term.reset();
      s.term.write(base64Cozul(g.veri));
      s.ofs = g.son;
      if (g.bitti && !s.bitti) { s.bitti = true; s.kod = g.kod; gezinmeCiz(); eklentiDurumuCiz(s); }
      if (g.kesik && !g.bitti) api("/api/terminal/boyut", { id: s.oturum, sutun: s.term.cols, satir: s.term.rows, yenile: true }).catch(() => {});
    } catch (e) {
      if (e.durum === 404) { s.oturum = null; s.bitti = true; gezinmeCiz(); eklentiDurumuCiz(s); }
    } finally {
      s.senkron = false;
      const bekleyen = s.bekleyen;
      s.bekleyen = [];
      for (const o of bekleyen) parcaYaz(s, o);
    }
  }

  // Tuşlar sırayla gider: bir istek sürerken gelenler birikir ve bir sonraki
  // istekte birlikte gönderilir.
  async function terminaleYaz(s, veri) {
    if (!s.oturum || s.bitti) return;
    s.kuyruk += veri;
    if (s.gonderiliyor) return;
    s.gonderiliyor = true;
    try {
      while (s.kuyruk && s.oturum) {
        const v = s.kuyruk;
        s.kuyruk = "";
        await api("/api/terminal/yaz", { id: s.oturum, veri: v });
      }
    } catch { s.kuyruk = ""; } finally { s.gonderiliyor = false; }
  }

  let boyutZamani = null;
  function olcuGuncelle(s) {
    if (!s.kutu || !s.kutu.isConnected || !s.kutu.clientWidth) return;
    s.fit.fit();
    clearTimeout(boyutZamani);
    boyutZamani = setTimeout(() => {
      if (s.oturum && !s.bitti) api("/api/terminal/boyut", { id: s.oturum, sutun: s.term.cols, satir: s.term.rows }).catch(() => {});
    }, 80);
  }

  async function terminalKur(s) {
    await xtermYukle();
    if (s.term) return;
    s.kutu = el("div", { class: "terminal-kutusu" });
    stilleriIzle(s.kutu);
    s.term = new window.Terminal({
      fontFamily: '"Cascadia Mono", "Cascadia Code", Consolas, monospace', fontSize: 13.5, lineHeight: 1.12,
      cursorBlink: true, scrollback: 2000, theme: terminalTemasi(), windowsPty: { backend: "conpty" },
    });
    s.fit = new window.FitAddon.FitAddon();
    s.term.loadAddon(s.fit);
    s.term.onData((v) => terminaleYaz(s, v));
  }

  function eklentiGoster(ad) {
    D.eklentiAd = ad;
    git("eklenti");
  }

  // eklentiMenusuAc, eklentinin menü öğesini açar: eklentinin ekranına geçer
  // ve hedefi eklentiye iletir (arayuz.Git).
  function eklentiMenusuAc(ad, hedef) {
    const s = arayuzDurumu(ad);
    s.menuSecili = hedef;
    for (const b of Object.values(s.bolunmus || {})) b.mobilListe = false;
    eklentiGoster(ad);
    // Eklenti henüz açılmadıysa hedef, ilk ekranı gelince gönderilir.
    if (!s.oturum || s.bitti) { s.bekleyenGit = hedef; return; }
    s.bekleyenGit = null;
    api("/api/arayuz/git", { id: s.oturum, hedef }).catch((e) => bildir(e.message, "hata"));
  }

  // eklentiMenusu, çalışan arayüz eklentisinin menüsüdür (yoksa boş).
  const eklentiMenusu = (ad) => (A[ad] && A[ad].oturum && !A[ad].bitti && A[ad].menu) || [];

  async function eklentiCiz() {
    const ad = D.eklentiAd;
    const e = eklentiBilgisi(ad);
    if (!e) { git("forum"); return; } // kapatılmış ya da kaldırılmış
    if (e.arayuz) { arayuzEklentisiCiz(e); return; } // AND'ın bileşenleriyle (bkz. Eklenti arayüzü)
    const s = terminalDurumu(ad);
    const ekran = el("div", { class: "eklenti-ekrani" });
    D.eklentiDurumAlani = el("div", { class: "eklenti-durum" });
    bosalt(gorunumAlani,
      ustCubuk(kategoriIkonu(e.kategoriKodu), e.etiket, e.kategori,
        el("button", { class: "dugme kucuk hayalet", on: { click: () => ayriPenceredeAc(s) } }, ikon("dis"), t("Ayrı pencerede aç")),
        el("button", { class: "ikon-dugme", title: t("Eklentiyi kapat"), "aria-label": t("Eklentiyi kapat"), on: { click: () => eklentiyiKapat(s) } }, ikon("kapat"))),
      ekran);
    try {
      await terminalKur(s);
    } catch (err) {
      bosalt(ekran, bosDurum("uyari", t("Yüklenemedi."), err.message));
      return;
    }
    if (D.gorunum !== "eklenti" || D.eklentiAd !== ad) return;
    ekran.append(s.kutu, D.eklentiDurumAlani);
    if (!s.acik) {
      s.term.open(s.kutu);
      s.acik = true;
      new ResizeObserver(() => olcuGuncelle(s)).observe(s.kutu);
    }
    s.fit.fit();
    s.term.refresh(0, s.term.rows - 1);
    eklentiDurumuCiz(s);
    if (s.oturum) {
      terminalAkisiniAc();
      senkronla(s);
    } else if (!s.bitti && !s.ayri && !s.vazgecildi) {
      eklentiyiBaslat(s);
    }
    s.term.focus();
  }

  async function eklentiyiBaslat(s, onay) {
    if (s.aciliyor) return;
    s.aciliyor = true;
    s.vazgecildi = false;
    eklentiDurumuCiz(s);
    try {
      const boyut = (s.fit && s.fit.proposeDimensions()) || { cols: 100, rows: 30 };
      const r = await api("/api/eklenti/ac", { ad: s.ad, onay: !!onay, gomulu: true, sutun: boyut.cols, satir: boyut.rows });
      if (r.izinGerekli) {
        s.aciliyor = false;
        izinSor(r, () => eklentiyiBaslat(s, true), () => { s.vazgecildi = true; eklentiDurumuCiz(s); });
        return;
      }
      if (!r.oturum) {
        // Bu sistemde AND'ın içinde açılamıyor: kendi penceresinde açıldı.
        s.ayri = true;
        return;
      }
      terminalAkisiniAc();
      if (s.oturum !== r.oturum) {
        s.term.reset();
        Object.assign(s, { oturum: r.oturum, ofs: 0, bitti: false, kod: 0, ayri: false });
      }
      await senkronla(s);
      gezinmeCiz();
      if (D.gorunum === "eklenti" && D.eklentiAd === s.ad) s.term.focus();
    } catch (e) {
      bildir(e.message, "hata");
    } finally {
      s.aciliyor = false;
      eklentiDurumuCiz(s);
    }
  }

  // eklentiDurumuCiz, terminalin üstündeki durum katmanıdır: açılırken,
  // eklenti kapanınca, izin verilmeyince ya da kendi penceresinde açıkken.
  function eklentiDurumuCiz(s) {
    const alan = D.eklentiDurumAlani;
    if (!alan || D.gorunum !== "eklenti" || D.eklentiAd !== s.ad) return;
    const e = eklentiBilgisi(s.ad);
    const etiket = e ? e.etiket : s.ad;
    const simge = kategoriIkonu(e && e.kategoriKodu);
    const dugmeler = (...d) => el("div", { class: "durum-dugmeleri" }, d);
    const yeniden = () => {
      if (s.oturum) api("/api/terminal/kapat", { id: s.oturum }).catch(() => {});
      Object.assign(s, { oturum: null, bitti: false, ayri: false, ofs: 0 });
      s.term.reset();
      eklentiyiBaslat(s);
    };
    if (s.aciliyor) bosalt(alan, el("div", { class: "donen" }));
    else if (s.bitti) {
      bosalt(alan, bosDurum(simge, tf("%s kapandı.", etiket), s.kod ? tf("Çıkış kodu: %d", s.kod) : null),
        dugmeler(el("button", { class: "dugme birincil", on: { click: yeniden } }, ikon("yenile"), t("Yeniden aç"))));
    } else if (s.ayri) {
      bosalt(alan, bosDurum(simge, tf("%s kendi penceresinde açıldı.", etiket)),
        dugmeler(el("button", { class: "dugme", on: { click: () => eklentiAc(s.ad) } }, ikon("dis"), t("Ayrı pencerede aç"))));
    } else if (s.vazgecildi) {
      bosalt(alan, bosDurum("kalkan", t("Eklenti açılmadı")),
        dugmeler(el("button", { class: "dugme birincil", on: { click: () => eklentiyiBaslat(s) } }, tb("aç"))));
    } else bosalt(alan);
  }

  async function ayriPenceredeAc(s) {
    if (calisiyor(s.ad)) {
      const e = eklentiBilgisi(s.ad);
      if (!(await onayla(t("Ayrı pencerede aç"), tf("%s burada kapanır ve kendi penceresinde yeniden açılır.", e ? e.etiket : s.ad), t("Ayrı pencerede aç")))) return;
      await api("/api/terminal/kapat", { id: s.oturum }).catch(() => {});
      Object.assign(s, { oturum: null, bitti: false });
      s.term.reset();
    }
    s.ayri = true;
    eklentiDurumuCiz(s);
    gezinmeCiz();
    eklentiAc(s.ad);
  }

  async function eklentiyiKapat(s) {
    if (calisiyor(s.ad)) {
      const e = eklentiBilgisi(s.ad);
      if (!(await onayla(t("Eklentiyi kapat"), tf("%s hemen kapanır; kaydetmediğin işler kaybolabilir.", e ? e.etiket : s.ad), t("Eklentiyi kapat"), true))) return;
    }
    await terminaliAt(s.ad);
    git("forum");
  }

  // terminaliAt, eklentiyi (AND'ın içinde çalışıyorsa) durdurur ve
  // terminalini bırakır.
  async function terminaliAt(ad) {
    const s = T[ad];
    if (!s) return;
    delete T[ad];
    if (s.oturum) await api("/api/terminal/kapat", { id: s.oturum }).catch(() => {});
    if (s.term) s.term.dispose();
  }

  // ── Eklenti arayüzü ───────────────────────────────────────────────────
  //
  // Arayüz kipindeki eklenti (manifest'te "ui": 1) ekranını bir bileşen ağacı
  // olarak gönderir (bkz. paket arayuz); burada AND'ın kendi bileşenleriyle
  // çizilir. Eklentinin metni hiçbir zaman HTML olarak yorumlanmaz. Tıklamalar,
  // form gönderimleri ve sekme seçimleri /api/arayuz/olay ile eklentiye gider.
  // Kullanıcının yazdığı değer, eklenti o alanın değerini değiştirmedikçe
  // yeni ekranlarda korunur; odak, imleç ve kaydırma da korunur.

  const A = {}; // eklenti adı → arayüz oturumu durumu
  let arayuzAkisi = null;
  let gorunurOturum = null; // eklentiye "görünür" bildirilen oturum

  function arayuzDurumu(ad) {
    if (!A[ad]) A[ad] = { ad, oturum: null, ekran: null, onceki: null, surum: 0, bitti: false, kod: 0, hata: null, yazilan: {}, canliZaman: {}, suzgecler: {}, bolunmus: {}, aciliyor: false, vazgecildi: false, diyalog: null };
    return A[ad];
  }

  function canliZamanlariTemizle(s, alanlar) {
    if (!s || !s.canliZaman) return;
    const anahtarlar = alanlar || Object.keys(s.canliZaman);
    for (const k of anahtarlar) {
      clearTimeout(s.canliZaman[k]);
      delete s.canliZaman[k];
    }
  }

  function arayuzuAt(ad) {
    const s = A[ad];
    if (!s) return;
    canliZamanlariTemizle(s);
    diyalogKapat(s);
    delete A[ad];
    gorunurlukGuncelle();
  }

  const eklentiCalisiyor = (ad) => calisiyor(ad) || !!(A[ad] && A[ad].oturum && !A[ad].bitti);
  const arayuzGosteriliyor = (s) => D.gorunum === "eklenti" && D.eklentiAd === s.ad;

  function arayuzAkisiniAc() {
    if (arayuzAkisi) return;
    arayuzAkisi = new EventSource("/api/arayuz/akis");
    const bul = (id) => Object.values(A).find((s) => s.oturum === id);
    const oku = (e) => JSON.parse(e.data);
    arayuzAkisi.addEventListener("open", () => {
      for (const s of Object.values(A)) if (s.oturum) arayuzEkraniCek(s);
    });
    arayuzAkisi.addEventListener("ekran", (e) => {
      const o = oku(e);
      const s = bul(o.id);
      if (!s || o.surum <= s.surum) return;
      ekranAl(s, o.ekran, o.surum);
    });
    arayuzAkisi.addEventListener("menu", (e) => {
      const o = oku(e);
      const s = bul(o.id);
      if (!s) return;
      s.menu = o.ogeler || [];
      gezinmeCiz();
    });
    arayuzAkisi.addEventListener("bildirim", (e) => {
      const o = oku(e);
      if (bul(o.id)) bildir(o.metin, o.durum);
    });
    arayuzAkisi.addEventListener("hata", (e) => {
      const o = oku(e);
      const s = bul(o.id);
      if (!s) return;
      s.hata = o.metin;
      if (arayuzGosteriliyor(s)) arayuzCiz(s);
    });
    arayuzAkisi.addEventListener("bitti", (e) => {
      const o = oku(e);
      const s = bul(o.id);
      if (!s) return;
      Object.assign(s, { bitti: true, kod: o.kod });
      gezinmeCiz();
      if (arayuzGosteriliyor(s)) arayuzCiz(s);
    });
  }

  function ekranAl(s, ekran, surum) {
    if (s.bekleyenGit && s.oturum) {
      const hedef = s.bekleyenGit;
      s.bekleyenGit = null;
      api("/api/arayuz/git", { id: s.oturum, hedef }).catch(() => {});
    }
    const oncekiEkran = s.ekran;
    // Yalnızca yeni bir ekran çerçevesi geldiğinde sunucunun değiştirdiği
    // alanların yazılan önbelleğini temizle (aynı ekranın yeniden çizimi
    // kullanıcının yazdığını silmez).
    for (const id of Object.keys(s.yazilan || {})) {
      const eskiDeger = ekrandakiAlanDegeri(oncekiEkran, id);
      const yeniDeger = ekrandakiAlanDegeri(ekran, id);
      if (yeniDeger === undefined || (eskiDeger !== undefined && eskiDeger !== yeniDeger)) {
        delete s.yazilan[id];
      }
    }
    s.onceki = oncekiEkran;
    s.ekran = ekran;
    s.surum = surum;
    s.hata = null;
    if (arayuzGosteriliyor(s)) arayuzCiz(s);
  }

  async function arayuzEkraniCek(s) {
    try {
      const g = await api("/api/arayuz/ekran?id=" + encodeURIComponent(s.oturum));
      if (Array.isArray(g.menu)) {
        const degisti = JSON.stringify(s.menu || []) !== JSON.stringify(g.menu);
        s.menu = g.menu;
        if (degisti) gezinmeCiz();
      }
      if (g.bitti && !s.bitti) { Object.assign(s, { bitti: true, kod: g.kod }); gezinmeCiz(); }
      if (g.ekran && g.surum > s.surum) ekranAl(s, g.ekran, g.surum);
      else if (arayuzGosteriliyor(s)) arayuzCiz(s);
    } catch (e) {
      if (e.durum === 404) { Object.assign(s, { oturum: null, bitti: true }); gezinmeCiz(); }
    }
  }

  // gorunurlukGuncelle, eklentiye ekranının kullanıcıya görünüp görünmediğini
  // bildirir (ör. mesajları ancak görünürken okundu sayabilsin).
  function gorunurlukGuncelle() {
    const s = D.gorunum === "eklenti" ? A[D.eklentiAd] : null;
    const simdiki = s && s.oturum && !s.bitti && !document.hidden ? s.oturum : null;
    if (simdiki === gorunurOturum) return;
    if (gorunurOturum) api("/api/arayuz/gorunur", { id: gorunurOturum, gorunur: false }).catch(() => {});
    if (simdiki) api("/api/arayuz/gorunur", { id: simdiki, gorunur: true }).catch(() => {});
    gorunurOturum = simdiki;
  }
  document.addEventListener("visibilitychange", gorunurlukGuncelle);

  // arayuzGorunumDegisti, ekran değişirken çağrılır: gizlenen eklentilerin
  // diyalogları kapanır, eklentilere görünürlükleri bildirilir.
  function arayuzGorunumDegisti() {
    for (const s of Object.values(A)) if (!arayuzGosteriliyor(s)) diyalogKapat(s);
    gorunurlukGuncelle();
  }

  function arayuzEklentisiCiz(e) {
    const s = arayuzDurumu(e.ad);
    D.arayuzAlani = el("div", { class: "eklenti-arayuzu" });
    bosalt(gorunumAlani, D.arayuzAlani);
    arayuzCiz(s);
    if (!s.oturum && !s.bitti && !s.vazgecildi) arayuzBaslat(s);
    else if (s.oturum && !s.ekran) arayuzEkraniCek(s);
  }

  async function arayuzBaslat(s, onay) {
    if (s.aciliyor) return;
    s.aciliyor = true;
    s.vazgecildi = false;
    try {
      const r = await api("/api/eklenti/ac", { ad: s.ad, onay: !!onay, gomulu: true });
      if (r.izinGerekli) {
        s.aciliyor = false;
        izinSor(r, () => arayuzBaslat(s, true), () => { s.vazgecildi = true; arayuzCiz(s); });
        return;
      }
      if (s.oturum !== r.oturum) {
        canliZamanlariTemizle(s);
        Object.assign(s, { oturum: r.oturum, ekran: null, onceki: null, surum: 0, bitti: false, kod: 0, hata: null, yazilan: {}, suzgecler: {}, bolunmus: {} });
      }
      arayuzAkisiniAc();
      await arayuzEkraniCek(s);
      gezinmeCiz();
      gorunurlukGuncelle();
    } catch (e) {
      bildir(e.message, "hata");
    } finally {
      s.aciliyor = false;
      if (arayuzGosteriliyor(s)) arayuzCiz(s);
    }
  }

  function arayuzOlayi(s, olay, oid, deger, degerler) {
    if (!s.oturum || s.bitti) return;
    api("/api/arayuz/olay", { id: s.oturum, olay, oid: oid || "", deger: deger || "", degerler: degerler || undefined })
      .catch((e) => bildir(e.message, "hata"));
  }

  async function arayuzKapat(s) {
    if (eklentiCalisiyor(s.ad)) {
      const e = eklentiBilgisi(s.ad);
      if (!(await onayla(t("Eklentiyi kapat"), tf("%s hemen kapanır; kaydetmediğin işler kaybolabilir.", e ? e.etiket : s.ad), t("Eklentiyi kapat"), true))) return;
    }
    if (s.oturum) await api("/api/arayuz/kapat", { id: s.oturum }).catch(() => {});
    arayuzuAt(s.ad);
    git("forum");
  }

  // ── Çizim ──

  function arayuzCiz(s) {
    const alan = D.arayuzAlani;
    if (!alan || !arayuzGosteriliyor(s)) return;
    const bilgi = eklentiBilgisi(s.ad) || { etiket: s.ad };
    const e = s.ekran || {};
    const durum = durumuYakala(alan);
    const kapatDugmesi = el("button", { class: "ikon-dugme a-kapat-dugme", title: t("Eklentiyi kapat"), "aria-label": t("Eklentiyi kapat"), on: { click: () => arayuzKapat(s) } }, ikon("kapat"));
    const araclar = s.bitti ? [] : (e.araclar || []).map((o, i) => ogeCiz(s, o, "a" + i));
    const araclarKap = araclar.length ? el("div", { class: "a-ust-araclar" }, araclar) : null;
    const baslik = e.baslik || bilgi.etiket;
    const ust = (e.yol && e.yol.length)
      ? el("header", { class: "ust-cubuk" }, ikon(e.ikon || kategoriIkonu(bilgi.kategoriKodu), "baslik-ikon"),
        el("nav", { class: "baslik-grubu a-yol", "aria-label": baslik }, e.yol.map((k, i) => [
          i ? el("span", { class: "a-yol-ayrac", "aria-hidden": "true" }, "›") : null,
          k.id && i < e.yol.length - 1
            ? el("button", { class: "a-yol-oge", on: { click: () => arayuzOlayi(s, "tikla", k.id) } }, k.metin)
            : el(i === e.yol.length - 1 ? "h1" : "span", { class: "a-yol-oge son" }, k.metin)])),
        el("div", { class: "bosluk" }), araclarKap, kapatDugmesi)
      : ustCubuk(e.ikon || kategoriIkonu(bilgi.kategoriKodu), baslik, e.altBaslik || bilgi.kategori, araclarKap, kapatDugmesi);

    let govde;
    if (s.bitti) {
      govde = el("div", { class: "a-bitti" }, bosDurum(kategoriIkonu(bilgi.kategoriKodu), tf("%s kapandı.", bilgi.etiket), s.kod ? tf("Çıkış kodu: %d", s.kod) : null),
        el("div", { class: "durum-dugmeleri" }, el("button", { class: "dugme birincil", on: { click: async () => {
          const eski = s.oturum;
          if (eski) await api("/api/arayuz/kapat", { id: eski }).catch(() => {});
          Object.assign(s, { oturum: null, bitti: false, hata: null });
          arayuzBaslat(s);
        } } }, ikon("yenile"), t("Yeniden aç"))));
    } else if (s.vazgecildi) {
      govde = el("div", { class: "a-bitti" }, bosDurum("kalkan", t("Eklenti açılmadı")),
        el("div", { class: "durum-dugmeleri" }, el("button", { class: "dugme birincil", on: { click: () => arayuzBaslat(s) } }, tb("aç"))));
    } else if (!s.ekran) {
      govde = s.hata
        ? el("div", { class: "a-bitti" }, el("div", { class: "hata-kutusu" }, t("Eklentinin ekranı gösterilemedi."), " ", s.hata))
        : el("div", { class: "a-bekle" }, el("div", { class: "donen" }), el("p", { class: "soluk" }, t("Ekran bekleniyor…")));
    } else {
      govde = el("div", { class: "a-govde", "data-kaydir": "govde" },
        s.hata ? el("div", { class: "hata-kutusu" }, t("Eklentinin ekranı gösterilemedi."), " ", s.hata) : null,
        e.govde ? ogeCiz(s, e.govde, "g") : null);
    }
    bosalt(alan, ust, e.mesgul && !s.bitti ? el("div", { class: "a-mesgul", role: "progressbar" }) : null, govde,
      e.durum && !s.bitti ? el("div", { class: "a-durum" }, e.durum) : null);
    durumuGeriYukle(alan, durum);
    arayuzDiyalogu(s, s.bitti ? null : e.diyalog);
    const odak = !document.activeElement || document.activeElement === document.body ? alan.querySelector("[data-odak]") : null;
    if (odak) odak.focus();
  }

  // durumuYakala / durumuGeriYukle: yeniden çizimde odak, imleç ve kaydırma
  // konumları korunur (anahtar: öğe kimliği, yoksa ağaçtaki yolu). Listelerin
  // seçili öğesi de yakalanır: seçili öğe yalnızca seçim değiştiyse (ya da
  // liste ilk kez çiziliyorsa) görünüme getirilir. Eskiden her çizimde
  // getiriliyordu; eklenti ekranı aynı seçimle yeniden gönderince (canlı
  // güncelleme) kullanıcının aşağı kaydırdığı liste seçili öğeye geri zıplardı.
  function durumuYakala(kok) {
    const d = { kaydir: {}, odak: null, secim: {} };
    for (const k of kok.querySelectorAll("[data-kaydir]")) {
      d.kaydir[k.getAttribute("data-kaydir")] = [k.scrollTop, k.scrollLeft, k.scrollHeight - k.scrollTop - k.clientHeight < 24];
    }
    for (const l of kok.querySelectorAll(".a-liste[data-anahtar]")) {
      const e = l.querySelector(".a-oge.etkin");
      d.secim[l.getAttribute("data-anahtar")] = e ? e.getAttribute("data-oge") : null;
    }
    const a = document.activeElement;
    if (a && kok.contains(a) && a.hasAttribute("data-anahtar")) {
      d.odak = { anahtar: a.getAttribute("data-anahtar") };
      try { d.odak.bas = a.selectionStart; d.odak.son = a.selectionEnd; } catch { /* seçimi olmayan öğe */ }
    }
    return d;
  }

  function durumuGeriYukle(kok, d) {
    for (const k of kok.querySelectorAll("[data-kaydir]")) {
      const v = d.kaydir[k.getAttribute("data-kaydir")];
      // Mesaj akışı ilk çizimde ve en alttayken yeni mesajla en altta kalır.
      if (k.classList.contains("a-mesajlar") && (!v || v[2])) k.scrollTop = k.scrollHeight;
      else if (v) { k.scrollTop = v[0]; k.scrollLeft = v[1]; }
    }
    for (const s of kok.querySelectorAll(".a-sekmeler .sekme.etkin")) {
      s.scrollIntoView({ inline: "nearest", block: "nearest" });
    }
    const secim = d.secim || {};
    for (const l of kok.querySelectorAll(".a-liste[data-anahtar]")) {
      const e = l.querySelector(".a-oge.etkin");
      const a = l.getAttribute("data-anahtar");
      if (e && (!(a in secim) || secim[a] !== e.getAttribute("data-oge"))) e.scrollIntoView({ block: "nearest" });
    }
    if (!d.odak) return;
    const a = [...kok.querySelectorAll("[data-anahtar]")].find((x) => x.getAttribute("data-anahtar") === d.odak.anahtar);
    if (!a) return;
    a.focus({ preventScroll: true });
    if (d.odak.bas != null) try { a.setSelectionRange(d.odak.bas, d.odak.son); } catch { /* seçimi olmayan öğe */ }
  }

  function ekrandakiAlanDegeri(ekran, id) {
    if (!ekran) return undefined;
    let bulunan;
    const ara = (o) => {
      if (!o || bulunan !== undefined) return;
      if (o.id === id && ["girdi", "metinAlani", "secim", "onayKutusu"].includes(o.tur)) { bulunan = o.tur === "onayKutusu" ? !!o.isaretli : (o.deger || ""); return; }
      for (const c of o.cocuklar || []) ara(c);
      ara(o.sol); ara(o.sag); ara(o.dugme);
      for (const c of o.araclar || []) ara(c);
    };
    for (const c of ekran.araclar || []) ara(c);
    ara(ekran.govde);
    if (ekran.diyalog) { ara(ekran.diyalog.govde); for (const c of ekran.diyalog.dugmeler || []) ara(c); }
    return bulunan;
  }

  function alanDegeri(s, o) {
    const yeni = o.tur === "onayKutusu" ? !!o.isaretli : (o.deger || "");
    return o.id in (s.yazilan || {}) ? s.yazilan[o.id] : yeni;
  }

  const STILLER = ["soluk", "kalin", "kod", "iyi", "uyari", "hata", "vurgu"];
  const stilSinifi = (stil) => (STILLER.includes(stil) ? " s-" + stil : "");

  function parcalarCiz(o) {
    if (!o.parcalar || !o.parcalar.length) return o.metin || "";
    return o.parcalar.map((p) => el("span", { class: stilSinifi(p.stil).trim() || undefined }, p.metin));
  }

  // gonderiCiz, eklentinin yazısını (ör. forum konusu ve yanıtları) AND'ın
  // forumuyla aynı biçimde çizer: konu makale gibi, yanıtlar izlek çizgisiyle.
  // Gövdede düz metin bağlantıları tıklanabilir, kod blokları kopyalanabilir.
  function gonderiCiz(s, o, yol) {
    const yazar = { yazar: o.yazar, yazarKisa: o.yazarAlt, kendi: o.kendi, zaman: o.zaman, rol: (o.rozetler || []).map((r) => r.metin).join(" · ") };
    const satir = yazarSatiri(yazar, null, !o.muhur);
    const govde = (o.cocuklar || []).map((c, i) => {
      if (c.tur === "kod") return el("div", { class: "kod-blogu" },
        el("div", { class: "kod-ust" }, el("span", null, c.baslik || t("kod")),
          el("button", { class: "ikon-dugme", title: t("Kopyala"), "aria-label": t("Kopyala"), on: { click: () => kopyala(c.metin || "") } }, ikon("kopyala"))),
        el("pre", null, el("code", null, c.metin || "")));
      if (c.tur === "metin") return el("div", { class: "metin" }, metinDugumleri(((c.parcalar || []).map((p) => p.metin).join("") || c.metin || "").replace(/^\n+|\n+$/g, "")));
      return ogeCiz(s, c, yol + "." + i);
    });
    const araclar = (o.araclar || []).length ? el("div", { class: "a-gonderi-araclar" }, o.araclar.map((d, i) => ogeCiz(s, d, yol + ".a" + i))) : null;
    if (o.yanit) {
      return el("div", { class: "yanit a-gonderi" + (o.kendi ? " kendi" : ""), "data-anahtar": o.id || undefined },
        avatar(o.yazar, o.yazarAlt, "kucuk"), el("div", { class: "icerik" }, satir, govde, araclar));
    }
    return el("div", { class: "a-gonderi okuma", "data-anahtar": o.id || undefined },
      el("header", { class: "detay-ust" }, o.baslik ? el("h1", null, o.baslik) : null,
        el("div", { class: "konu-yazar" }, avatar(o.yazar, o.yazarAlt, "kucuk"), satir)),
      el("article", { class: "ana-metin" }, govde, araclar));
  }

  function sagBosMu(o) {
    if (!o) return true;
    if (o.tur === "bos") return true;
    if ((o.tur === "yigin" || o.tur === "bolum") && Array.isArray(o.cocuklar)) {
      return o.cocuklar.length === 0 || o.cocuklar.every(sagBosMu);
    }
    return false;
  }

  function bolunmusSecimi(o) {
    let secim = "";
    const solAra = (n) => {
      if (!n || secim) return;
      if ((n.tur === "liste" || n.tur === "tablo") && n.secili) { secim = (n.id || n.tur) + ":" + n.secili; return; }
      for (const c of n.cocuklar || []) solAra(c);
    };
    solAra(o.sol);
    if (secim) return secim;
    const sagAra = (n) => {
      if (!n || secim) return;
      if (n.tur === "gonderi" && n.id) { secim = "gonderi:" + n.id; return; }
      if (n.tur === "baslik" && n.metin) { secim = "baslik:" + n.metin; return; }
      for (const c of n.cocuklar || []) sagAra(c);
    };
    sagAra(o.sag);
    return secim || "dolu";
  }

  function mobilDetayiAc(s) {
    for (const b of Object.values(s.bolunmus || {})) b.mobilListe = false;
  }

  function ogeCiz(s, o, yol) {
    if (!o) return null;
    const anahtar = o.id || yol;
    const cocuklar = (liste) => (liste || []).map((c, i) => ogeCiz(s, c, yol + "." + i));
    switch (o.tur) {
      case "gonderi": return gonderiCiz(s, o, yol);
      case "yigin": return el("div", { class: "a-yigin a-aralik-" + (o.aralik || "orta") }, cocuklar(o.cocuklar));
      case "satir": return el("div", { class: "a-satir" + (o.sarmala ? " sarmal" : "") + (o.hizala ? " a-hizala-" + o.hizala : "") }, cocuklar(o.cocuklar));
      case "bolunmus": {
        const sagBos = sagBosMu(o.sag);
        if (!s.bolunmus) s.bolunmus = {};
        const bd = s.bolunmus[anahtar] || (s.bolunmus[anahtar] = { mobilListe: false, sonSecim: "" });
        const secim = sagBos ? "" : bolunmusSecimi(o);
        if (bd.sonSecim !== secim) {
          bd.sonSecim = secim;
          if (!sagBos) bd.mobilListe = false;
        }
        const geriCubuk = !sagBos ? el("div", { class: "a-mobil-geri" },
          el("button", { class: "dugme hayalet kucuk", type: "button", on: { click: () => { bd.mobilListe = true; arayuzCiz(s); } } }, ikon("geri"), tb("geri"))) : null;
        return el("div", { class: "a-bolunmus" + (sagBos ? " sag-bos" : "") + (bd.mobilListe ? " mobil-liste" : ""), "data-bolunmus": anahtar },
          el("div", { class: "a-sol", "data-kaydir": anahtar + "/sol" }, ogeCiz(s, o.sol, yol + ".sol")),
          el("div", { class: "a-sag", "data-kaydir": anahtar + "/sag" }, geriCubuk, ogeCiz(s, o.sag, yol + ".sag")));
      }
      case "bolum": return el("section", { class: "a-bolum" },
        o.baslik || (o.araclar && o.araclar.length) ? el("div", { class: "a-bolum-ust" },
          el("div", null, o.baslik ? el("h3", null, o.baslik) : null, o.aciklama ? el("p", { class: "soluk" }, o.aciklama) : null),
          el("div", { class: "a-bolum-arac" }, cocuklar(o.araclar))) : null,
        cocuklar(o.cocuklar));
      case "kart": return el("div", { class: "a-kart" }, cocuklar(o.cocuklar));
      case "sekmeler": return el("div", { class: "sekmeler a-sekmeler", role: "tablist", "data-kaydir": anahtar }, (o.sekmeler || []).map((k) =>
        el("button", { class: "sekme" + (o.secili === k.id ? " etkin" : ""), role: "tab", "aria-selected": o.secili === k.id ? "true" : "false",
          on: { click: () => { if (o.secili !== k.id) arayuzOlayi(s, "sekme", o.id, k.id); } } },
        k.ikon ? ikon(k.ikon) : null, k.etiket, k.sayac ? el("b", { class: "sayac" }, String(k.sayac)) : null)));
      case "ayrac": return el("hr", { class: "a-ayrac" });
      case "metin": return el("p", { class: "a-metin" + stilSinifi(o.stil) + (o.boyut ? " b-" + o.boyut : "") }, parcalarCiz(o));
      case "baslik": return el(o.duzey === 3 ? "h3" : "h2", { class: "a-baslik" }, o.metin);
      case "rozet": return rozetCiz(o.metin, o.renk);
      case "anahtarDeger": return el("div", { class: "a-kv" }, (o.ciftler || []).map((c) =>
        el("div", { class: "satir-kv" }, el("div", { class: "k" }, c.anahtar),
          el("div", { class: "v" + (c.kod ? " es-aralikli" : "") }, c.deger,
            c.kopyala ? el("button", { class: "ikon-dugme kucuk", title: t("Kopyala"), "aria-label": t("Kopyala"), on: { click: () => kopyala(c.deger) } }, ikon("kopyala")) : null))));
      case "bos": return el("div", { class: "a-bos" }, bosDurum(o.ikon || "eklenti", o.baslik, o.metin), o.dugme ? el("div", { class: "durum-dugmeleri" }, ogeCiz(s, o.dugme, yol + ".d")) : null);
      case "kod": return el("div", { class: "kod-blogu" }, el("pre", { "data-kaydir": anahtar }, o.satirNo
        ? o.metin.split("\n").map((m, i) => [el("span", { class: "a-satir-no", "aria-hidden": "true" }, String(i + 1)), m, "\n"])
        : o.metin));
      case "fark": return farkCiz(o, anahtar);
      case "ilerleme": {
        const cubuk = el("div", { class: "a-ilerleme" + (o.oran == null ? " belirsiz" : ""), role: "progressbar" }, el("div"));
        if (o.oran != null) cubuk.firstChild.style.width = (o.oran * 100) + "%";
        return cubuk;
      }
      case "baglanti": return el("button", { class: "a-baglanti", on: { click: () => (o.url ? disariAc(o.url) : arayuzOlayi(s, "tikla", o.id)) } }, o.metin);
      case "dugme": return dugmeCiz(s, o, null);
      case "liste": return listeCiz(s, o, anahtar);
      case "tablo": return tabloCiz(s, o);
      case "form": return el("form", { class: "a-form", "data-form": o.id, on: { submit: (ev) => { ev.preventDefault(); formGonder(s, ev.currentTarget); } } }, cocuklar(o.cocuklar));
      case "girdi": case "metinAlani": case "secim": case "onayKutusu": return alanCiz(s, o, anahtar, yol);
      case "mesajAkisi": return el("div", { class: "a-mesajlar", "data-kaydir": anahtar }, (o.mesajlar || []).map((m) =>
        el("div", { class: "a-mesaj" + (m.giden ? " giden" : "") + (m.durum ? " " + m.durum : "") },
          m.kimden && !m.giden ? el("div", { class: "a-mesaj-kimden" }, m.kimden) : null,
          el("div", { class: "a-mesaj-metin" }, m.metin), m.zaman ? el("time", { class: "a-mesaj-zaman", datetime: m.zaman }, saat(m.zaman)) : null)));
      default: return el("p", { class: "a-metin s-soluk" }, t("Bu öğe bu AND sürümünde gösterilemiyor."));
    }
  }

  function rozetCiz(metin, renk) {
    return el("span", { class: "rozet a-rozet" + (["vurgu", "iyi", "uyari", "hata"].includes(renk) ? " r-" + renk : "") }, metin);
  }

  function dugmeCiz(s, o, satir) {
    const varyant = { birincil: " birincil", tehlikeli: " tehlike", hayalet: " hayalet" }[o.varyant] || "";
    const tikla = async (ev) => {
      // currentTarget olay bitince boşalır; ayrıca onay açıkken canlı ekran
      // güncellemesi DOM'u yenileyebilir, bu yüzden form kimliği önceden alınır.
      const dugme = ev.currentTarget;
      const diyalogdaMi = !!dugme.closest(".a-diyalog");
      const eskiKap = dugme.closest(".pencere") || dugme.closest(".eklenti-arayuzu");
      const eskiForm = dugme.closest("form") || (o.gonder && eskiKap && eskiKap.querySelector("form"));
      const formId = eskiForm ? eskiForm.getAttribute("data-form") : null;
      if (o.kopyala) { kopyala(o.kopyala); return; }
      if (o.onay && !(await onayla(o.onay.baslik || t("Emin misin?"), o.onay.metin || "", o.onay.dugme || o.metin, o.varyant === "tehlikeli"))) return;
      const guncelFormBul = () => {
        if (eskiForm && eskiForm.isConnected) return eskiForm;
        const kok = diyalogdaMi ? (s.diyalog && s.diyalog.pencere) : D.arayuzAlani;
        if (!kok) return null;
        if (formId) return kok.querySelector('form[data-form="' + CSS.escape(formId) + '"]') || kok.querySelector("form");
        return kok.querySelector("form");
      };
      if (o.gonder) {
        const form = guncelFormBul();
        if (form) { formGonder(s, form); return; }
      }
      // Formun içindeki başka bir düğme (ör. "Taslak olarak sakla") formun o
      // anki değerlerini de taşır; alanlar kullanıcının yazdığı olarak kalır.
      const icindeki = eskiForm && !o.gonder ? guncelFormBul() : null;
      arayuzOlayi(s, "tikla", o.id, satir, icindeki ? formDegerleri(s, icindeki, false) : undefined);
    };
    return el("button", {
      class: "dugme" + varyant + (satir != null ? " kucuk" : ""), type: "button", disabled: o.devreDisi,
      title: o.kisayol ? o.metin + " (" + o.kisayol + ")" : undefined, "data-kisayol": o.kisayol || undefined, "data-anahtar": o.id || undefined,
      on: { click: (ev) => { ev.stopPropagation(); tikla(ev); } },
    }, o.ikon ? ikon(o.ikon) : null, o.metin);
  }

  // formDegerleri, formun bütün alanlarının o anki değerleridir. birak
  // doğruysa alanlar kullanıcının yazdığı olarak tutulmaz (gönderilen
  // alanların değerini artık eklenti belirler).
  function formDegerleri(s, form, birak) {
    const degerler = {};
    const temizlenecek = [];
    for (const a of form.querySelectorAll("[data-alan]")) {
      const id = a.getAttribute("data-alan");
      degerler[id] = a.type === "checkbox" ? (a.checked ? "1" : "0") : a.value;
      if (birak) {
        delete s.yazilan[id];
        temizlenecek.push(id);
      }
    }
    if (birak && temizlenecek.length) canliZamanlariTemizle(s, temizlenecek);
    return degerler;
  }

  // formGonder, formun bütün alanlarını gönderir. Gönderilen alanların
  // değerini artık eklenti belirler (ör. mesaj gönderilince kutuyu boşaltır;
  // hata olursa değeri geri verir): kullanıcının yazdığı olarak tutulmazlar.
  function formGonder(s, form) {
    arayuzOlayi(s, "gonder", form.getAttribute("data-form"), "", formDegerleri(s, form, true));
  }

  function alanCiz(s, o, anahtar, yol) {
    const deger = alanDegeri(s, o);
    const kaydet = (v) => { s.yazilan[o.id] = v; };
    const ortak = { "data-alan": o.id, "data-anahtar": anahtar, "data-odak": o.odak ? "" : undefined, disabled: o.devreDisi, id: "a-" + yol };
    if (o.tur === "onayKutusu") {
      return el("label", { class: "a-onay" }, el("input", { ...ortak, type: "checkbox", checked: deger, on: { change: (ev) => kaydet(ev.target.checked) } }), el("span", null, o.etiket));
    }
    let girdi;
    if (o.tur === "secim") {
      girdi = el("select", { ...ortak, class: "secim", on: { change: (ev) => {
          // Anında seçimde (ör. dal) değeri eklenti belirler: işlem iptal
          // edilirse yeni ekran eski değeri gösterir.
          if (o.aninda) arayuzOlayi(s, "degisti", o.id, ev.target.value);
          else kaydet(ev.target.value);
        } } },
        (o.secenekler || []).map((c) => el("option", { value: c.deger }, c.etiket)));
      girdi.value = deger;
    } else if (o.tur === "metinAlani") {
      // Canlı metin alanı yazı durunca (600 ms) değerini "degisti" olarak
      // gönderir (ör. taslak kaydı); zamanlayıcı s üzerinde tutulur.
      girdi = el("textarea", { ...ortak, class: "metin-alani" + (o.kod ? " es-aralikli a-kod" : ""), rows: o.satir || (o.kod ? 18 : 5), maxlength: o.enUzun || undefined,
        placeholder: o.yerTutucu || undefined, spellcheck: o.kod ? "false" : undefined, value: deger,
        on: {
          input: (ev) => {
            const v = ev.target.value;
            kaydet(v);
            if (o.canli) {
              if (!s.canliZaman) s.canliZaman = {};
              clearTimeout(s.canliZaman[o.id]);
              s.canliZaman[o.id] = setTimeout(() => { delete s.canliZaman[o.id]; arayuzOlayi(s, "degisti", o.id, v); }, 600);
            }
          },
          keydown: (ev) => metinAlaniTusu(ev, o),
        } });
    } else {
      girdi = el("input", { ...ortak, class: "girdi", type: o.tip === "sifre" ? "password" : "text", maxlength: o.enUzun || undefined, placeholder: o.yerTutucu || undefined,
        required: o.zorunlu, autocomplete: "off", value: deger, list: o.oneriler && o.oneriler.length ? "a-oneri-" + yol : undefined,
        on: {
          input: (ev) => {
            const v = ev.target.value;
            kaydet(v);
            if (o.canli) {
              if (!s.canliZaman) s.canliZaman = {};
              clearTimeout(s.canliZaman[o.id]);
              s.canliZaman[o.id] = setTimeout(() => { delete s.canliZaman[o.id]; arayuzOlayi(s, "degisti", o.id, v); }, 250);
            }
          },
          keydown: (ev) => {
            if (ev.key !== "Enter" || ev.isComposing) return;
            const form = ev.target.closest("form");
            if (form) { ev.preventDefault(); formGonder(s, form); }
          },
        } });
    }
    return el("div", { class: "alan a-alan" },
      o.etiket ? el("label", { for: "a-" + yol }, o.etiket) : null,
      girdi,
      o.oneriler && o.oneriler.length ? el("datalist", { id: "a-oneri-" + yol }, o.oneriler.map((n) => el("option", { value: n.deger }, n.etiket || n.deger))) : null,
      o.aciklama ? el("div", { class: "alan-not" }, o.aciklama) : null,
      o.hata ? el("div", { class: "alan-durum asim", role: "alert" }, o.hata) : null);
  }

  function metinAlaniTusu(ev, o) {
    if (ev.key === "Enter" && (ev.ctrlKey || ev.metaKey)) {
      const form = ev.target.closest("form");
      if (form) { ev.preventDefault(); form.requestSubmit(); }
      return;
    }
    if (o.kod && ev.key === "Tab" && !ev.shiftKey && !ev.ctrlKey && !ev.altKey) {
      ev.preventDefault();
      ev.target.setRangeText("\t", ev.target.selectionStart, ev.target.selectionEnd, "end");
      ev.target.dispatchEvent(new Event("input"));
    }
  }

  function listeCiz(s, o, anahtar) {
    const ogeler = o.ogeler || [];
    if (!s.suzgecler) s.suzgecler = {};
    let hamSuzgec = s.suzgecler[anahtar] || "";
    let suzgec = hamSuzgec.trim().toLocaleLowerCase(DIL);
    const satirlar = el("div", { class: "a-liste", role: "listbox", tabindex: "0", "aria-activedescendant": undefined, "data-anahtar": anahtar,
      on: { keydown: (ev) => listeTusu(ev, s, o, satirlar) } });
    const ciz = () => {
      const g = ogeler.filter((x) => !suzgec || (x.baslik + " " + (x.alt || "")).toLocaleLowerCase(DIL).includes(suzgec));
      bosalt(satirlar, g.length ? g.map((x) => el("div", {
        class: "a-oge" + (o.secili === x.id ? " etkin" : "") + (x.soluk ? " soluk" : ""), role: "option", "aria-selected": o.secili === x.id ? "true" : "false", "data-oge": x.id,
        on: { click: () => { mobilDetayiAc(s); if (o.secili !== x.id) arayuzOlayi(s, "sec", o.id, x.id); else arayuzCiz(s); }, dblclick: () => arayuzOlayi(s, "ac", o.id, x.id) },
      }, x.ikon ? ikon(x.ikon, "a-oge-ikon") : null,
      el("div", { class: "a-oge-metin" }, el("div", { class: "a-oge-baslik" }, el("span", { class: "a-oge-baslik-metin" }, x.baslik), (x.rozetler || []).map((r) => rozetCiz(r.metin, r.renk))),
        x.alt ? el("div", { class: "a-oge-alt" }, x.alt) : null),
      x.sag ? el("span", { class: "a-oge-sag" }, x.sag) : null,
      x.dugmeler && x.dugmeler.length ? el("div", { class: "a-oge-dugmeler" }, x.dugmeler.map((d) => dugmeCiz(s, d, x.id))) : null))
        : el("p", { class: "a-bos-metin soluk" }, o.bos || t("Sonuç yok")));
    };
    ciz();
    const arama = o.arama ? el("input", { class: "girdi a-suz", type: "search", placeholder: t("Süz…"), value: hamSuzgec, "data-anahtar": anahtar + "/suz",
      on: { input: (ev) => { hamSuzgec = ev.target.value; s.suzgecler[anahtar] = hamSuzgec; suzgec = hamSuzgec.trim().toLocaleLowerCase(DIL); ciz(); } } }) : null;
    // Seçili öğeyi görünüme getirmek durumuGeriYukle'nin işidir (yalnızca
    // seçim değişince).
    return el("div", { class: "a-liste-kap", "data-kaydir": anahtar }, arama, satirlar);
  }

  function listeTusu(ev, s, o, satirlar) {
    if (ev.target !== satirlar) return;
    const ids = [...satirlar.querySelectorAll("[data-oge]")].map((x) => x.getAttribute("data-oge"));
    const i = ids.indexOf(o.secili);
    if (ev.key === "ArrowDown" || ev.key === "ArrowUp") {
      ev.preventDefault();
      const j = Math.max(0, Math.min(ids.length - 1, i + (ev.key === "ArrowDown" ? 1 : -1)));
      if (ids[j] !== undefined && ids[j] !== o.secili) { mobilDetayiAc(s); arayuzOlayi(s, "sec", o.id, ids[j]); }
    } else if (ev.key === "Enter" && o.secili) {
      ev.preventDefault();
      mobilDetayiAc(s);
      arayuzOlayi(s, "ac", o.id, o.secili);
    }
  }

  function tabloCiz(s, o) {
    const hizala = (h) => (h === "orta" || h === "son" ? " h-" + h : "");
    return el("div", { class: "a-tablo-kap" }, el("table", { class: "a-tablo" },
      el("thead", null, el("tr", null, (o.sutunlar || []).map((c) => el("th", { class: hizala(c.hizala).trim() || undefined }, c.baslik)), (o.satirlar || []).some((r) => r.dugmeler && r.dugmeler.length) ? el("th") : null)),
      el("tbody", null, (o.satirlar || []).map((r) => el("tr", { class: o.secili === r.id ? "etkin" : undefined, on: { click: () => { mobilDetayiAc(s); arayuzOlayi(s, "sec", o.id, r.id); } } },
        (r.hucreler || []).map((h, i) => el("td", { class: hizala((o.sutunlar[i] || {}).hizala).trim() || undefined }, (h || []).map((p) => el("span", { class: stilSinifi(p.stil).trim() || undefined }, p.metin)))),
        r.dugmeler && r.dugmeler.length ? el("td", { class: "a-tablo-dugmeler" }, r.dugmeler.map((d) => dugmeCiz(s, d, r.id))) : null))),
      (o.satirlar || []).length ? null : el("caption", { class: "soluk" }, o.bos || "")));
  }

  function farkCiz(o, anahtar) {
    const tur = { "+": "ekle", "-": "sil", "@": "baslik" };
    return el("div", { class: "a-fark" }, (o.dosyalar || []).map((f, i) =>
      el("details", { class: "a-fark-dosya", open: true },
        el("summary", null, f.durum ? rozetCiz(f.durum, { A: "iyi", D: "hata", M: "vurgu" }[f.durum]) : null,
          el("span", { class: "a-fark-yol es-aralikli" }, f.yol),
          f.eklenen ? el("span", { class: "s-iyi" }, "+" + f.eklenen) : null, f.silinen ? el("span", { class: "s-hata" }, "−" + f.silinen) : null),
        el("pre", { class: "a-fark-satirlar", "data-kaydir": anahtar + "/" + i }, (f.satirlar || []).map((l) =>
          el("div", { class: "a-fark-satir " + (tur[l.tur] || "bag") },
            el("span", { class: "a-satir-no", "aria-hidden": "true" }, l.eski ? String(l.eski) : ""),
            el("span", { class: "a-satir-no", "aria-hidden": "true" }, l.yeni ? String(l.yeni) : ""),
            el("span", { class: "a-fark-isaret", "aria-hidden": "true" }, l.tur === "@" ? "" : l.tur), l.metin))))));
  }

  // ── Diyalog ──

  function diyalogKapat(s) {
    if (!s.diyalog) return;
    s.diyalog.perde.remove();
    s.diyalog = null;
  }

  function arayuzDiyalogu(s, d) {
    if (!d || !arayuzGosteriliyor(s)) { diyalogKapat(s); return; }
    const kimlik = d.id || d.baslik || "";
    if (s.diyalog && s.diyalog.kimlik !== kimlik) diyalogKapat(s);
    if (!s.diyalog) {
      const govde = el("div", { class: "pencere-govde" });
      const alt = el("div", { class: "pencere-alt" });
      const baslik = el("h2");
      // Kapatma diyaloğun formundaki değerleri de taşır: eklenti yazılanı
      // (ör. taslak olarak) saklayabilir.
      const vazgec = () => {
        const form = pencere.querySelector("form");
        arayuzOlayi(s, "diyalogKapat", "", "", form ? formDegerleri(s, form, false) : undefined);
      };
      const pencere = el("div", { class: "pencere genis a-diyalog", role: "dialog", "aria-modal": "true" },
        el("div", { class: "pencere-ust" }, baslik, el("button", { class: "ikon-dugme", "aria-label": t("Kapat"), on: { click: vazgec } }, ikon("kapat"))),
        govde, alt);
      const perde = el("div", { class: "perde", on: {
        mousedown: (ev) => { if (ev.target === perde) vazgec(); },
        keydown: (ev) => { if (ev.key === "Escape") { ev.preventDefault(); ev.stopPropagation(); vazgec(); } },
      } }, pencere);
      document.getElementById("katman").append(perde);
      s.diyalog = { kimlik, perde, pencere, govde, alt, baslik, yeni: true };
    }
    const g = s.diyalog;
    const durum = durumuYakala(g.pencere);
    g.baslik.textContent = d.baslik || "";
    g.pencere.setAttribute("aria-label", d.baslik || "");
    bosalt(g.govde, d.govde ? ogeCiz(s, d.govde, "d") : null);
    bosalt(g.alt, (d.dugmeler || []).map((o, i) => ogeCiz(s, o, "dd" + i)));
    durumuGeriYukle(g.pencere, durum);
    if (g.yeni) {
      g.yeni = false;
      setTimeout(() => {
        const ilk = g.pencere.querySelector("[data-odak]") || g.pencere.querySelector("input, textarea, select") || g.alt.querySelector(".birincil");
        if (ilk) ilk.focus();
      }, 0);
    }
  }

  // ── Klavye ──

  function tusAdi(ev) {
    const k = ev.key.length === 1 ? ev.key.toLowerCase() : ev.key.toLowerCase().replace("arrow", "");
    return (ev.ctrlKey || ev.metaKey ? "ctrl+" : "") + (ev.altKey ? "alt+" : "") + (ev.shiftKey && ev.key.length > 1 ? "shift+" : "") + k;
  }

  // arayuzTusu, eklentinin ekranı açıkken tuşları işler: eklentinin
  // kısayolları, Esc ve Alt+← ("geri"). İşlediyse true döner.
  function arayuzTusu(ev) {
    if (D.gorunum !== "eklenti") return false;
    const s = A[D.eklentiAd];
    if (!s || !s.oturum || s.bitti || !D.arayuzAlani) return false;
    const katman = document.getElementById("katman");
    const kendiDiyalogu = s.diyalog && katman.lastElementChild === s.diyalog.perde;
    if (katman.children.length && !kendiDiyalogu) return false; // AND'ın kendi penceresi açık
    const ad = tusAdi(ev);
    if (kendiDiyalogu && ad === "escape") {
      ev.preventDefault();
      const form = s.diyalog.pencere.querySelector("form");
      arayuzOlayi(s, "diyalogKapat", "", "", form ? formDegerleri(s, form, false) : undefined);
      return true;
    }
    const yaziyor = ev.target && ev.target.matches && ev.target.matches("input, textarea, select");
    if (!kendiDiyalogu && (ad === "escape" || ad === "alt+left") && !(yaziyor && ad === "escape")) {
      ev.preventDefault();
      // Geri, ekrandaki formun o anki değerlerini taşır: eklenti
      // kaydedilmemiş bir değişiklik varsa çıkmadan önce sorabilir.
      const form = D.arayuzAlani.querySelector("form");
      arayuzOlayi(s, "geri", "", "", form ? formDegerleri(s, form, false) : undefined);
      return true;
    }
    if (yaziyor && !ev.ctrlKey && !ev.metaKey && !ev.altKey) return false;
    const kok = kendiDiyalogu ? s.diyalog.pencere : D.arayuzAlani;
    const d = [...kok.querySelectorAll("[data-kisayol]")].find((b) => b.getAttribute("data-kisayol") === ad && !b.disabled);
    if (!d) return false;
    ev.preventDefault();
    d.click();
    return true;
  }

  // oturumlariYukle, AND'ın içinde açık olan eklentileri bağlar: açılışta
  // arka planda başlayanları, arayüz yenilenince (ya da dil değişince) hâlâ
  // çalışanları. Çalışan varsa olay akışları açılır; eklenti arka planda
  // kapanırsa kenar çubuğundaki nokta da kalkar.
  async function oturumlariYukle() {
    let r;
    try { r = await api("/api/eklenti/oturumlar"); } catch { return; }
    for (const x of r.oturumlar) {
      if (x.tur === "arayuz") {
        const s = arayuzDurumu(x.ad);
        if (s.oturum !== x.id && (!s.oturum || s.bitti)) Object.assign(s, { oturum: x.id, bitti: x.bitti, kod: x.kod, ekran: null, onceki: null, surum: 0, hata: null, yazilan: {} });
        if (s.oturum === x.id) s.menu = x.menu || [];
        if (!x.bitti) { arayuzAkisiniAc(); arayuzEkraniCek(s); }
      } else {
        const s = terminalDurumu(x.ad);
        if (s.oturum !== x.id && (!s.oturum || s.bitti)) Object.assign(s, { oturum: x.id, bitti: x.bitti, kod: x.kod, ofs: 0 });
        if (!x.bitti) terminalAkisiniAc();
      }
    }
    if (r.oturumlar.length) gezinmeCiz();
  }

  // ── AND hakkında ──────────────────────────────────────────────────────

  const HAKKINDA_SEKMELERI = [
    ["genel", "bilgi", K("Genel")],
    ["gizlilik", "kalkan", K("Gizlilik")],
    ["kurallar", "forum", K("Kurallar")],
    ["lisans", "belge", K("Lisans")],
    ["ucuncu", "eklenti", K("Üçüncü taraf")],
  ];

  async function hakkindaCiz() {
    const alanH = el("div", { class: "sayfa" });
    bosalt(gorunumAlani, ustCubuk("bilgi", t("AND hakkında"), "AND " + ((D.oturum && D.oturum.surum) || D.surum)),
      sekmeler(HAKKINDA_SEKMELERI, D.hakkindaSekmesi, (ad) => { D.hakkindaSekmesi = ad; adresiYaz(); hakkindaCiz(); }), alanH);
    const ic = el("div", { class: "sayfa-ic" }, el("div", { class: "donen" }));
    alanH.append(ic);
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
    for (const [ad, ikonAd, etiket] of ayarSekmeleri()) {
      ekle(t("Gezinme"), ikonAd, t("Ayarlar") + " › " + t(etiket), () => { D.ayarSekmesi = ad; git("ayarlar"); });
    }
    ekle(t("Gezinme"), "bilgi", t("AND hakkında"), () => git("hakkinda"));
    const v = D.forum.veri;
    if (v) {
      for (const kat of v.kategoriler.filter((x) => x.sayi > 0)) {
        ekle(t("Kategoriler"), "forum", kat.etiket, () => { D.forum.kategori = kat.ad; D.forum.secili = null; git("forum"); }, String(kat.sayi));
      }
      for (const konu of v.konular) {
        ekle(t("Konular"), "sohbet", konu.baslik, () => forumAc("konu:" + konu.id), konu.yazar);
      }
    }
    for (const e of (D.oturum && D.oturum.menu) || []) {
      ekle(e.kategori, kategoriIkonu(e.kategoriKodu), e.etiket, () => eklentiGoster(e.ad));
      for (const m of eklentiMenusu(e.ad)) ekle(e.etiket, m.ikon || kategoriIkonu(e.kategoriKodu), m.etiket, () => eklentiMenusuAc(e.ad, m.id), m.sayi ? String(m.sayi) : undefined);
    }
    return k;
  }

  function hizliErisim() {
    if (D.asama !== "uygulama" || document.querySelector(".palet")) return;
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
      perde.remove();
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
    if (document.querySelector(".kurallar")) return;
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
    if (arayuzTusu(e)) return;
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
      forumListeyeDon();
      return true;
    }
    if (D.gorunum === "eklenti") {
      const s = D.eklentiAd && A[D.eklentiAd];
      const bol = D.arayuzAlani && D.arayuzAlani.querySelector(".a-bolunmus:not(.sag-bos):not(.mobil-liste)");
      if (s && bol && window.matchMedia("(max-width: 720px)").matches) {
        const anahtar = bol.getAttribute("data-bolunmus");
        if (anahtar && s.bolunmus && s.bolunmus[anahtar]) {
          s.bolunmus[anahtar].mobilListe = true;
          arayuzCiz(s);
          return true;
        }
      }
      if (arayuzTusu({ key: "Escape", preventDefault() {} })) {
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
    bildirimAc({ id: id || "", kaynak: kaynak || "and", hedef: hedef || "" });
    return true;
  };

  basla();
})();
