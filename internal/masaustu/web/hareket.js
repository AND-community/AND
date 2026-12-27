// AND arayüzünün hareketleri.
//
// Hareket bir işlemi yanıtlar ve neyin değiştiğini gösterir: etkin işaret eski
// yerinden yenisine kayar, ekran gidilen yönden gelir, yeni gelen konu bir kez
// parlar, tema seçilen karttan yayılır. Arayüz ağaçlarını sık sık yeniden
// kurduğu için (canlı olaylar) hareketler öğeye değil bu dosyadaki kayıtlara
// bağlıdır: yeniden çizim, süren bir hareketi baştan başlatmaz.
//
// İşletim sisteminde hareket azaltılmışsa ya da pencere görünmüyorsa hiçbir
// hareket oynamaz; her işlev o durumda da işini (kaldırma, renk değişimi)
// hemen yapar.

"use strict";

(() => {
  // uygulama.css'teki --yumusak ve --yayli ile aynı eğriler.
  const YUMUSAK = "cubic-bezier(.2, .8, .2, 1)";
  const YAYLI = "cubic-bezier(.3, 1.5, .5, 1)";
  const azaltilmis = window.matchMedia("(prefers-reduced-motion: reduce)");
  const telefon = window.matchMedia("(max-width: 720px)");
  const hareketsiz = () => azaltilmis.matches || document.hidden;

  function oynat(oge, kareler, secenekler) {
    if (!oge || !oge.isConnected || hareketsiz() || typeof oge.animate !== "function") return null;
    return oge.animate(kareler, { duration: 200, easing: YUMUSAK, ...secenekler });
  }

  // ── Etkin işaret (kenar çubuğu, sekmeler, listeler) ───────────────────

  const ISARET_SURESI = 260;
  const izler = new Map();

  // isaret, kap içindeki etkin öğenin işaretini (::before) bir önceki etkin
  // öğenin yerinden kaydırır. ad, bu işaretin yeniden çizimler boyunca
  // değişmeyen adıdır; aynı öğe etkin kaldıysa işaret oynamaz.
  function isaret(ad, kap, secici, yatay) {
    if (!kap) return;
    requestAnimationFrame(() => {
      if (!kap.isConnected) return;
      const e = kap.querySelector(secici);
      const r = e && e.getBoundingClientRect();
      if (!r || !r.width || !r.height) { izler.delete(ad); return; } // etkin öğe yok ya da gizli
      const k = kap.getBoundingClientRect();
      const sol = parseFloat(getComputedStyle(e, "::before").left) || 0;
      const yer = {
        kimlik: isaretKimligi(e), hareket: null, genislik: r.width,
        x: r.left - k.left + kap.scrollLeft + (yatay ? 0 : sol),
        y: r.top - k.top + kap.scrollTop + (yatay ? 0 : r.height / 2),
      };
      const onceki = izler.get(ad);
      izler.set(ad, yer);
      if (!onceki) return;
      yer.hareket = onceki.kimlik === yer.kimlik ? onceki.hareket : {
        dx: onceki.x - yer.x,
        // Çok uzaktaki bir satırdan gelen işaret listeyi baştan başa geçmesin.
        dy: Math.max(-k.height, Math.min(k.height, onceki.y - yer.y)),
        oran: onceki.genislik / yer.genislik, bas: performance.now(),
      };
      const h = yer.hareket;
      if (!h) return;
      const gecen = performance.now() - h.bas;
      if (gecen >= ISARET_SURESI || (Math.abs(h.dx) < 1 && Math.abs(h.dy) < 1)) { yer.hareket = null; return; }
      const a = oynat(e, [
        { transform: yatay ? `translateX(${h.dx}px) scaleX(${h.oran})` : `translate(${h.dx}px, ${h.dy}px)` },
        { transform: "none" },
      ], { duration: ISARET_SURESI, pseudoElement: "::before" });
      if (a) a.currentTime = gecen;
    });
  }

  function isaretKimligi(e) {
    const ic = e.firstElementChild;
    return e.getAttribute("data-id") || e.getAttribute("data-oge") || e.getAttribute("title")
      || (ic && ic.getAttribute("title")) || e.textContent;
  }

  // ── Ekranlar ve sekmeler ──────────────────────────────────────────────

  function belir(oge, yon, sure) {
    const { x = 0, y = 0 } = yon || {};
    return oynat(oge, [{ opacity: 0, transform: `translate(${x}px, ${y}px)` }, { opacity: 1, transform: "none" }], { duration: sure || 220 });
  }

  let ekranGozlemci = null;
  let ekranZamani = -Infinity;

  // ekran, alanın içeriği ilk değiştiğinde yeni içeriği verilen yönden
  // getirir. Çizim bir isteği bekleyebilir (forum); eski ekran o sürede
  // kıpırdamaz.
  function ekran(alan, yon) {
    if (ekranGozlemci) ekranGozlemci.disconnect();
    ekranGozlemci = new MutationObserver(() => {
      ekranGozlemci.disconnect();
      ekranGozlemci = null;
      ekranZamani = performance.now();
      belir(alan, yon);
    });
    ekranGozlemci.observe(alan, { childList: true });
  }

  // haritaCiz, boş ekranlardaki küçük ağ haritasının hatlarını çizer. Her
  // harita oturumda bir kez ve yalnızca ekran yeni açıldığında çizilir.
  const cizilenHaritalar = new Set();
  function haritaCiz(harita, ad) {
    if (cizilenHaritalar.has(ad)) return;
    requestAnimationFrame(() => {
      if (!harita.isConnected || performance.now() - ekranZamani > 600) return;
      cizilenHaritalar.add(ad);
      harita.querySelectorAll(".hat").forEach((h, i) => oynat(h,
        [{ strokeDasharray: "1", strokeDashoffset: "1" }, { strokeDasharray: "1", strokeDashoffset: "0" }],
        { duration: 620, delay: i * 120, fill: "backwards", easing: "cubic-bezier(.6, .1, .2, 1)" }));
    });
  }

  // paketGonder, giriş ekranındaki haritanın hatlarından birer ışık parçası
  // geçirir (imzalı bir paketin eşten eşe gidişi). Sürekli değildir.
  function paketGonder(harita, gecikme) {
    if (!harita) return;
    requestAnimationFrame(() => harita.querySelectorAll(".paket").forEach((p, i) => oynat(p,
      [{ strokeDashoffset: ".04", opacity: 1 }, { strokeDashoffset: "-1", opacity: 1 }],
      { duration: 1500 + i * 200, delay: gecikme + i * 380, easing: "cubic-bezier(.45, .05, .4, 1)" })));
  }

  // ── Açılıp kapanan bölümler ───────────────────────────────────────────

  const kapali = { height: "0px", marginTop: "0px", marginBottom: "0px", opacity: 0, overflow: "hidden" };
  function acikHal(oge) {
    const s = getComputedStyle(oge);
    return { height: s.height, marginTop: s.marginTop, marginBottom: s.marginBottom, opacity: 1, overflow: "hidden" };
  }
  function bolumAc(oge) {
    if (oge && !hareketsiz()) oynat(oge, [kapali, acikHal(oge)], { duration: 200 });
  }
  // bolumKapat, bölümü kapatıp bitince sonra'yı çağırır (bölümü o kaldırır).
  function bolumKapat(oge, sonra) {
    const a = oge && !hareketsiz() ? oynat(oge, [acikHal(oge), kapali], { duration: 160, fill: "forwards" }) : null;
    if (a) setTimeout(sonra, 160);
    else sonra();
  }
  // okDondur, bölümün okunu eski yönünden yenisine çevirir.
  function okDondur(ok, kapandi) {
    if (ok) oynat(ok.firstElementChild, [{ transform: kapandi ? "none" : "rotate(-90deg)" }, { transform: kapandi ? "rotate(-90deg)" : "none" }], { duration: 200 });
  }

  // ── Pencereler ────────────────────────────────────────────────────────

  // pencereKapat, kapanan pencereyi katmandan hemen çıkarır (klavye ve odak
  // o an altındaki ekrana döner) ve soluklaşmasını katmanın dışında oynatır.
  function pencereKapat(perde) {
    if (!perde || !perde.isConnected || perde.classList.contains("cikiyor")) return;
    if (hareketsiz()) { perde.remove(); return; }
    // Taşınan öğenin kaydırma konumu sıfırlanır; içerik başa zıplamasın.
    const konumlar = [...perde.querySelectorAll(".pencere-govde, .palet-liste, [data-kaydir]")].map((o) => [o, o.scrollTop]);
    perde.classList.add("cikiyor");
    perde.inert = true;
    perde.setAttribute("aria-hidden", "true");
    document.body.append(perde);
    for (const [o, ust] of konumlar) o.scrollTop = ust;
    const cikis = { duration: 150, easing: "ease-in", fill: "forwards" };
    oynat(perde, [{ opacity: 1 }, { opacity: 0 }], cikis);
    oynat(perde.firstElementChild, [{ transform: "none" }, { transform: "translateY(8px) scale(.985)" }], cikis);
    setTimeout(() => perde.remove(), 150);
  }

  // ── Bildirimler ve canlı listeler ─────────────────────────────────────

  // diz, kapta bir değişiklik yapar ve yerinde kalan öğeleri eski
  // yerlerinden yenilerine kaydırır.
  function diz(kap, degistir) {
    if (hareketsiz()) { degistir(); return; }
    const kalan = (o) => o.isConnected && !o.classList.contains("cikiyor");
    const once = new Map([...kap.children].filter(kalan).map((o) => [o, o.getBoundingClientRect().top]));
    degistir();
    for (const [o, ust] of once) {
      if (kalan(o)) kaydir(o, ust - o.getBoundingClientRect().top);
    }
  }
  function kaydir(oge, fark) {
    if (Math.abs(fark) >= 1) oynat(oge, [{ transform: `translateY(${fark}px)` }, { transform: "none" }], { duration: 260 });
  }

  // bildirimKaldir, bildirimi geldiği yöne (sağa) çıkarır; ötekiler boşalan
  // yere kayar.
  function bildirimKaldir(b) {
    const kap = b.parentElement;
    if (!kap || b.classList.contains("cikiyor")) return;
    if (hareketsiz()) { b.remove(); return; }
    diz(kap, () => {
      const r = b.getBoundingClientRect();
      Object.assign(b.style, { position: "absolute", right: "0", bottom: kap.getBoundingClientRect().bottom - r.bottom + "px", width: r.width + "px" });
      b.classList.add("cikiyor");
      b.inert = true;
    });
    oynat(b, [{ opacity: 1, transform: "none" }, { opacity: 0, transform: "translateX(28px)" }], { duration: 180, easing: "ease-in", fill: "forwards" });
    setTimeout(() => b.remove(), 180);
  }

  // parlat, yeni gelen bir öğeyi bir kez vurgular.
  function parlat(oge) {
    oynat(oge, [{ backgroundColor: "color-mix(in oklab, var(--vurgu) 30%, transparent)", offset: 0 }], { duration: 1600, easing: "ease-out" });
  }

  // canliListe, canlı bir olayla yenilenen listeyi çizer: yeni öğeler
  // parlar, ötekiler yeni yerlerine kayar. Yalnızca görünen satırlar oynar.
  function canliListe(kap, secici, oznitelik, ciz) {
    const once = new Map([...kap.querySelectorAll(secici)].map((o) => [o.getAttribute(oznitelik), o.getBoundingClientRect().top]));
    ciz();
    if (!once.size || hareketsiz()) return;
    const sinir = kap.getBoundingClientRect();
    for (const o of kap.querySelectorAll(secici)) {
      const r = o.getBoundingClientRect();
      if (r.bottom < sinir.top || r.top > sinir.bottom) continue;
      const eski = once.get(o.getAttribute(oznitelik));
      if (eski === undefined) parlat(o);
      else kaydir(o, eski - r.top);
    }
  }

  // ── Küçük işaretler ───────────────────────────────────────────────────

  // cal, yeni bildirim gelince zili bir kez sallar, sayacı büyütüp oturtur.
  function cal(zil, sayac) {
    oynat(zil, [0, 16, -12, 7, -3, 0].map((a) => ({ transform: `rotate(${a}deg)`, transformOrigin: "50% 10%" })), { duration: 620, easing: "ease-in-out" });
    oynat(sayac, [{ transform: "scale(.2)" }, { transform: "none" }], { duration: 320, easing: YAYLI });
  }

  // hapAc, telefonun alt çubuğunda yeni seçilen sekmenin zeminini ortadan açar.
  function hapAc(ikon) {
    oynat(ikon, [{ transform: "scaleX(.35)", opacity: 0 }, { transform: "none", opacity: 1 }], { duration: 240, pseudoElement: "::before" });
  }

  // esZaman, sık yeniden kurulan bir öğedeki sonsuz animasyonu ortak saate
  // bağlar: öğe yenilenince animasyon baştan başlamaz.
  function esZaman(oge, sureMs) {
    oge.style.setProperty("--faz", -(performance.now() % sureMs) + "ms");
    return oge;
  }

  // baglandi, AND ağa bağlanınca pencerenin üst şeridini soldan sağa çizer.
  function baglandi() {
    oynat(document.body, [{ clipPath: "inset(0 100% 0 0)" }, { clipPath: "inset(0 0 0 0)" }], { duration: 800, pseudoElement: "::before" });
  }

  // ── Tema ──────────────────────────────────────────────────────────────

  let sonTiklama = null;
  document.addEventListener("pointerdown", (e) => { sonTiklama = { x: e.clientX, y: e.clientY, zaman: performance.now() }; }, true);

  // temaMerkezi: yeni tema az önce tıklanan yerden, klavyeyle seçildiyse
  // odaktaki karttan, başka yerden geldiyse (terminal arayüzü) üst şeritten yayılır.
  function temaMerkezi() {
    if (sonTiklama && performance.now() - sonTiklama.zaman < 1500) return sonTiklama;
    const o = document.activeElement;
    if (o && o !== document.body) {
      const r = o.getBoundingClientRect();
      if (r.width) return { x: r.left + r.width / 2, y: r.top + r.height / 2 };
    }
    return { x: innerWidth / 2, y: 0 };
  }

  // temaGecisi, renkleri degistir() ile değiştirir; yeni görünüm eskisinin
  // üstüne bir daireyle açılır. Tarayıcı desteklemiyorsa renkler hemen değişir.
  function temaGecisi(degistir) {
    if (hareketsiz() || typeof document.startViewTransition !== "function") { degistir(); return; }
    const { x, y } = temaMerkezi();
    const gecis = document.startViewTransition(degistir);
    gecis.ready.then(() => {
      const yaricap = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
      document.documentElement.animate(
        { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${yaricap}px at ${x}px ${y}px)`] },
        { duration: 560, easing: "cubic-bezier(.35, .1, .2, 1)", pseudoElement: "::view-transition-new(root)" });
    }).catch(() => { /* geçiş atlandı (ör. pencere gizlendi); renkler yine değişti */ });
    gecis.finished.catch(() => {});
  }

  window._ANDHareket = {
    telefonMu: () => telefon.matches,
    isaret, belir, ekran, haritaCiz, paketGonder,
    bolumAc, bolumKapat, okDondur,
    pencereKapat, diz, bildirimKaldir, parlat, canliListe,
    cal, hapAc, esZaman, baglandi, temaGecisi,
  };
})();
