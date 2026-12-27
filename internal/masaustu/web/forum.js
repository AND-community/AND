(() => {
  "use strict";
  // Dahili P2P forum ve bildirim ekranları
  const AND = window._AND;
  const {
    t, tb, K, tf, el, ekle, bosalt,
    ikon, api, bildir,
    bildirimAvatari, bildirimGoster, pencereAc, onayla, kopyala,
    neZaman, saat, zamanEtiketi,
    avatar, metinDugumleri, disariAc, govdeCiz, yazarSatiri,
    D, kok, metinleriUygula, hareket,
    basla, ciz, baslatiliyorCiz,
    bolumle, kategoriIkonu,
    gezinmeCiz, durumuGuncelle, git, adresiYaz,
    ustCubuk, bosDurum, mobilApkYukle, mobilGuncellemeUygula, cikis,
    sekmeler, kvSatiri,
  } = AND;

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
      bosalt(AND.gorunumAlani, el("div", { class: "forum" },
        el("div", { class: "sutun" }, el("div", { class: "sutun-ust" }, el("span", { class: "iskelet baslik-iskelet" })), iskeletSatirlari(6)),
        el("section", { class: "detay" })));
    }, 150);
    try {
      await forumYukle();
    } catch (e) {
      clearTimeout(iskelet);
      if (guncel()) bosalt(AND.gorunumAlani, bosDurum("uyari", t("Forum yüklenemedi."), e.message));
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

    bosalt(AND.gorunumAlani, D.forum.kokAlani);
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
      hareket.isaret("konular", D.forum.listeAlani, ".konu-satiri.etkin");
    }
    if (D.forum.detayAlani) {
      bosalt(D.forum.detayAlani, bosDurum("forum", t("Bir konu seç"), t("Konuları ve yanıtları burada okursun; yanıtın eşler arasında imzalı olarak yayılır.")));
    }
    adresiYaz();
    if (hareket.telefonMu() && D.forum.kokAlani) hareket.belir(D.forum.kokAlani.querySelector(".sutun"), { x: -26 });
  }

  function konuListesiCiz() {
    const v = D.forum.veri;
    if (!v || !D.forum.listeAlani) return;
    const aranan = D.forum.arama.trim().toLocaleLowerCase(AND.DIL);
    const konular = aranan ? v.konular.filter((k) => (k.baslik + " " + k.yazar + " " + k.kategoriAd).toLocaleLowerCase(AND.DIL).includes(aranan)) : v.konular;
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
    hareket.isaret("konular", D.forum.listeAlani, ".konu-satiri.etkin");
  }

  async function konuAc(id, sessiz) {
    D.forum.secili = id;
    if (D.forum.kokAlani && !D.forum.kokAlani.classList.contains("konu-acik")) {
      D.forum.kokAlani.classList.add("konu-acik");
      // Telefonda liste yerini konuya bırakır: konu sağdan gelir.
      if (hareket.telefonMu()) hareket.belir(D.forum.detayAlani, { x: 26 });
    }
    adresiYaz();
    if (D.forum.listeAlani) {
      for (const s of D.forum.listeAlani.querySelectorAll(".konu-satiri")) s.classList.toggle("etkin", s.getAttribute("data-id") === id);
      hareket.isaret("konular", D.forum.listeAlani, ".konu-satiri.etkin");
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
        k.yanitlar.length ? el("ol", { class: "izlek" }, k.yanitlar.map((y) => el("li", { class: "yanit" + (y.kendi ? " kendi" : ""), "data-id": y.id },
          avatar(y.yazar, y.yazarKisa, "kucuk"),
          el("div", { class: "icerik" }, yazarSatiri(y, yanitSilDugmesi(y, k.konu.id)), govdeCiz(y.govde))))) : null));

    let yeniler = [];
    if (yerindeGuncelle) {
      // Bu yenilemede gelen yanıtlar bir kez parlar (kendi yanıtın da).
      const eskiler = new Set([...kaydirma.querySelectorAll(".yanit")].map((y) => y.getAttribute("data-id")));
      yeniler = [...govde.querySelectorAll(".yanit")].filter((y) => !eskiler.has(y.getAttribute("data-id")));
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
    yeniler.forEach(hareket.parlat);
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
            el("div", { class: "istatistik" }, el("b", null, p.katilim ? new Date(p.katilim).toLocaleDateString(AND.DIL) : "—"), el("span", null, t("İlk görülme")))),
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
        if (D.forum.listeAlani) hareket.canliListe(D.forum.listeAlani, ".konu-satiri", "data-id", konuListesiCiz);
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
    const hata = AND.ui.hataAlani();
    const ac = el("button", { class: "dugme birincil" }, ikon("gonder"), t("Konuyu aç"));
    const kapat = pencereAc({
      baslik: tb("yeni konu"), genis: true,
      govde: [hata, AND.ui.alan(t("Kategori"), kategori), AND.ui.alan(t("Başlık"), baslik, baslikSayaci),
        AND.ui.alan(t("İçerik"), metin, null, yazmaIpuclari())],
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
    if (D.gorunum !== "bildirimler") return;
    bildirimlerCiz();
    if (o.bildirim && o.olay === "eklendi") {
      hareket.parlat([...AND.gorunumAlani.querySelectorAll(".bildirim-karti")].find((k) => k.getAttribute("data-id") === o.bildirim.id));
    }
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
        if (alt && AND.fn.ayarSekmeleri().some((s) => s[0] === alt)) D.ayarSekmesi = alt;
        git("ayarlar");
      } else if (hedef === "hakkinda") git("hakkinda");
      else git("bildirimler");
      return;
    }
    if (AND.fn.eklentiBilgisi(kaynak)) {
      if (hedef) AND.fn.eklentiMenusuAc(kaynak, hedef);
      else AND.fn.eklentiGoster(kaynak);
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

  async function bildirimTestGonder() {
    try {
      await api("/api/bildirim/test", {});
      await bildirimleriYukle();
    } catch (e) { bildir(e.message, "hata"); }
  }

  function bildirimTarihGrubu(zaman) {
    if (!zaman) return t("Daha eski");
    const dt = new Date(zaman);
    if (isNaN(dt.getTime())) return t("Daha eski");
    const bugun = new Date();
    bugun.setHours(0, 0, 0, 0);
    const dun = new Date(bugun);
    dun.setDate(dun.getDate() - 1);
    const hafta = new Date(bugun);
    hafta.setDate(hafta.getDate() - 7);
    if (dt >= bugun) return t("Bugün");
    if (dt >= dun) return t("Dün");
    if (dt >= hafta) return t("Bu hafta");
    return t("Daha eski");
  }

  function bildirimListesiDoldur(govde) {
    const ay = D.bildirimler.ayarlar || {};
    const sessizler = ay.sessizKaynaklar || {};
    const tumListe = D.bildirimler.liste || [];
    const aranan = (D.bildirimler.ara || "").trim().toLocaleLowerCase();
    const suzulmus = tumListe.filter((b) => {
      if (D.bildirimler.filtre === "okunmamis" && b.okundu) return false;
      if (D.bildirimler.filtre === "uyari" && b.tur !== "uyari" && b.tur !== "hata") return false;
      if (D.bildirimler.kaynak && b.kaynak !== D.bildirimler.kaynak) return false;
      if (aranan) {
        const birlesik = ((b.baslik || "") + " " + (b.metin || "") + " " + (b.kaynakEtiket || b.kaynak || "")).toLocaleLowerCase();
        if (!birlesik.includes(aranan)) return false;
      }
      return true;
    });

    govde.replaceChildren();
    if (!suzulmus.length) {
      if (aranan) {
        govde.append(bosDurum("ara", t("Aramayla eşleşen bildirim yok"), t("Farklı bir arama terimi veya süzgeç dene.")));
      } else if (D.bildirimler.filtre === "okunmamis") {
        govde.append(bosDurum("tamam", t("Okunmamış bildirim yok"), t("Tüm bildirimler okundu.")));
      } else {
        govde.append(bosDurum("zil", t("Henüz bildirim yok"), t("Eklentilerden ve AND'dan gelen bildirimler burada toplanır.")));
      }
      return;
    }

    const liste = el("div", { class: "bildirim-listesi" });
    let sonGrup = "";
    for (const b of suzulmus) {
      const tarihGrup = bildirimTarihGrubu(b.zaman);
      if (tarihGrup !== sonGrup) {
        sonGrup = tarihGrup;
        liste.append(el("div", { class: "bildirim-tarih-baslik" }, tarihGrup));
      }
      const tur = b.tur || "bilgi";
      const kaynakSessiz = !!sessizler[b.kaynak];
      liste.append(el("div", {
        class: "bildirim-karti " + tur + (b.okundu ? " okundu" : " okunmamis"), "data-id": b.id,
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
            on: { click: () => bildirimOkunduIsaretle({ id: b.id, okundu: true }) },
          }, ikon("tamam")) : el("button", {
            class: "ikon-dugme", title: t("Okunmadı işaretle"), "aria-label": t("Okunmadı işaretle"),
            on: { click: () => bildirimOkunduIsaretle({ id: b.id, okundu: false }) },
          }, ikon("okunmadi")),
          el("button", {
            class: "ikon-dugme",
            title: kaynakSessiz ? t("Sesi aç") : t("Sessize al"),
            "aria-label": kaynakSessiz ? t("Sesi aç") : t("Sessize al"),
            on: { click: () => bildirimAyariGuncelle({ kaynak: b.kaynak, sessiz: !kaynakSessiz }) },
          }, ikon(kaynakSessiz ? "zil" : "sessiz")),
          el("button", {
            class: "ikon-dugme", title: t("Sil"), "aria-label": t("Sil"),
            on: { click: () => bildirimSilIstegi({ id: b.id }) },
          }, ikon("kapat")))));
    }
    govde.append(liste);
  }

  function bildirimlerCiz() {
    if (!D.bildirimler.yuklendi) bildirimleriYukle();
    const ay = D.bildirimler.ayarlar || {};
    const sessizler = ay.sessizKaynaklar || {};
    const rahatsiz = !!ay.rahatsizEtme;
    const sistemAcik = !ay.sistemKapali;
    const sesAcik = !ay.sesKapali;
    const tumListe = D.bildirimler.liste || [];
    const okunanVar = tumListe.some((b) => b.okundu && (!D.bildirimler.kaynak || b.kaynak === D.bildirimler.kaynak));

    const sistemDugme = el("button", {
      class: "dugme " + (sistemAcik ? "ikincil" : "hayalet"),
      on: { click: () => bildirimAyariGuncelle({ sistemKapali: sistemAcik }) },
    }, ikon(sistemAcik ? "zil" : "sessiz"), t("Sistem bildirimleri"));

    const sesDugme = el("button", {
      class: "dugme " + (sesAcik ? "ikincil" : "hayalet"),
      on: { click: () => bildirimAyariGuncelle({ sesKapali: sesAcik }) },
    }, ikon(sesAcik ? "ses" : "sesKapali"), t("Ses"));

    const rahatsizDugme = el("button", {
      class: "dugme " + (rahatsiz ? "birincil" : "hayalet"),
      on: { click: () => bildirimAyariGuncelle({ rahatsizEtme: !rahatsiz }) },
    }, ikon(rahatsiz ? "sessiz" : "zil"), t("Rahatsız etme"));

    const hepsiOkunduDugme = D.bildirimler.okunmamis > 0 ? el("button", {
      class: "dugme hayalet",
      on: { click: () => bildirimOkunduIsaretle({ hepsi: true, kaynak: D.bildirimler.kaynak }) },
    }, ikon("tamam"), t("Hepsini okundu say")) : null;

    const okunanTemizleDugme = okunanVar ? el("button", {
      class: "dugme hayalet",
      on: { click: () => bildirimSilIstegi({ sadeceOkunan: true, kaynak: D.bildirimler.kaynak }) },
    }, ikon("tamam"), t("Okunanları temizle")) : null;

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

    const govde = el("div", { class: "bildirim-govde" });
    const araGirdi = el("input", {
      class: "girdi bildirim-ara",
      type: "search",
      placeholder: t("Bildirimlerde ara…"),
      "aria-label": t("Bildirimlerde ara…"),
      value: D.bildirimler.ara || "",
      on: {
        input: (e) => {
          D.bildirimler.ara = e.target.value;
          bildirimListesiDoldur(govde);
        },
      },
    });

    const suzgecSatiri = el("div", { class: "bildirim-suzgec" },
      sekmeler([
        ["tumu", null, K("Tümü")],
        ["okunmamis", null, K("Okunmamış")],
        ["uyari", null, K("Uyarılar")],
      ], D.bildirimler.filtre, (f, yon) => {
        D.bildirimler.filtre = f;
        bildirimlerCiz();
        hareket.belir(AND.gorunumAlani.querySelector(".bildirim-govde"), { x: yon * 18 });
      }),
      el("div", { class: "bildirim-suzgec-sag" }, araGirdi, kaynakSec));

    const akis = el("div", { class: "bildirim-akis" });
    if (rahatsiz) {
      let sureMetin = t("Rahatsız etme açık: anlık bildirimler gizlenir.");
      if (ay.rahatsizBitis) {
        const kalanDk = Math.max(1, Math.ceil((new Date(ay.rahatsizBitis).getTime() - Date.now()) / 60000));
        if (!isNaN(kalanDk)) sureMetin = tf("Rahatsız etme açık (%d dk kaldı)", kalanDk);
      }
      const sureSec = el("div", { class: "bildirim-sure-secim" },
        el("button", { class: "dugme kucuk hayalet", on: { click: () => bildirimAyariGuncelle({ rahatsizSureDk: 30 }) } }, t("30 dk")),
        el("button", { class: "dugme kucuk hayalet", on: { click: () => bildirimAyariGuncelle({ rahatsizSureDk: 60 }) } }, t("1 saat")),
        el("button", { class: "dugme kucuk hayalet", on: { click: () => bildirimAyariGuncelle({ rahatsizSureDk: 240 }) } }, t("4 saat")),
        el("button", { class: "dugme kucuk hayalet", on: { click: () => bildirimAyariGuncelle({ rahatsizSureDk: 0 }) } }, t("Süresiz")),
        el("button", { class: "dugme kucuk ikincil", on: { click: () => bildirimAyariGuncelle({ rahatsizEtme: false }) } }, t("Kapat")));
      akis.append(el("div", { class: "serit bilgi bildirim-uyari" }, ikon("sessiz"), el("span", null, sureMetin), el("span", { class: "bosluk" }), sureSec));
    }
    bildirimListesiDoldur(govde);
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
            k.okunmamis > 0 ? el("span", { class: "kaynak-okunmamis" }, String(k.okunmamis > 99 ? "99+" : k.okunmamis)) : null,
            el("button", {
              class: "dugme kucuk " + (sessiz ? "hayalet" : "ikincil"),
              on: { click: (e) => { e.stopPropagation(); bildirimAyariGuncelle({ kaynak: k.ad, sessiz: !sessiz }); } },
            }, ikon(sessiz ? "sessiz" : "zil"), sessiz ? t("Sesi aç") : t("Sessize al")));
        })),
        el("div", { class: "bildirim-kaynaklar-alt" },
          el("button", { class: "dugme ikincil tam", on: { click: bildirimTestGonder } }, ikon("zil"), t("Test bildirimi")))));
    }

    const testDugme = !cokKaynak ? el("button", { class: "dugme hayalet", on: { click: bildirimTestGonder } }, ikon("zil"), t("Test bildirimi")) : null;
    const araclar = el("div", { class: "bildirim-araclar" }, sistemDugme, sesDugme, rahatsizDugme, hepsiOkunduDugme, okunanTemizleDugme, temizleDugme, testDugme);
    const ust = ustCubuk("zil", t("Bildirimler"), null, araclar);
    ust.classList.add("bildirim-ust");
    bosalt(AND.gorunumAlani,
      ust,
      suzgecSatiri,
      ic);
  }

  Object.assign(AND.fn, {
    forumYukle, forumCiz, forumListeyeDon, konuListesiCiz,
    yazarProfiliniGoster, forumOlayi, forumAc,
    bildirimleriYukle, bildirimOlayi, bildirimAc, bildirimlerCiz,
  });
})();
