(() => {
  "use strict";
  // Ayarlar sekmeleri, ağ durumu ve AND ile Giriş akışı
  const AND = window._AND;
  const {
    t, tb, K, tf, el, ekle, bosalt,
    svgEl, ikon, api, bildir,
    bildirimAvatari, bildirimGoster, pencereAc, onayla, kopyala,
    neZaman, saat, zamanEtiketi,
    avatar, metinDugumleri, disariAc, govdeCiz, yazarSatiri,
    D, kok, temaDegistir, metinleriUygula, hareket,
    basla, ciz, baslatiliyorCiz,
    bolumle, kategoriIkonu,
    gezinmeCiz, durumuGuncelle, git, adresiYaz,
    ustCubuk, bosDurum, mobilApkYukle, mobilGuncellemeUygula, cikis,
    sekmeler, kvSatiri,
  } = AND;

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



  function ayarlarCiz(yon) {
    const liste = ayarSekmeleri();
    if (!liste.some((s) => s[0] === D.ayarSekmesi)) D.ayarSekmesi = "profil";
    sayfaAlani = el("div", { class: "sayfa" });
    bosalt(AND.gorunumAlani,
      ustCubuk("ayarlar", t("Ayarlar")),
      sekmeler(liste, D.ayarSekmesi, (ad, yon) => { D.ayarSekmesi = ad; adresiYaz(); ayarlarCiz(yon); }),
      sayfaAlani);
    sayfaCiz(yon);
  }

  // yon: sekme çubuğunda gidilen yön; yalnızca kullanıcı sekme değiştirince
  // verilir (canlı yenilemede sayfa kıpırdamaz).
  async function sayfaCiz(yon) {
    clearInterval(agZamanlayici);
    if (D.gorunum !== "ayarlar" || !sayfaAlani) return;
    const ic = el("div", { class: "sayfa-ic" });
    bosalt(sayfaAlani, ic);
    if (yon) hareket.ekran(ic, { x: yon * 18 });
    // Yükleme uzarsa (150 ms'den çok) dönen bir gösterge; kısa yüklemelerde
    // ekran kırpışmaz.
    const yukleniyor = setTimeout(() => {
      if (!ic.childNodes.length) bosalt(ic, el("div", { class: "sayfa-yukleniyor" }, el("div", { class: "donen" })));
    }, 150);
    try {
      switch (D.ayarSekmesi) {
        case "gorunum": return await gorunumSekmesi(ic);
        case "dil": return dilSekmesi(ic);
        case "eklentiler": return await AND.fn.eklentilerSekmesi(ic);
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
      const sifre = AND.ui.sifreGirdisi(t("şifre"));
      const hata = AND.ui.hataAlani();
      const gosterBtn = el("button", { class: "dugme birincil", type: "submit" }, ikon("kilit"), t("Göster"));
      const govdeAlani = el("div");
      const altAlani = el("div", { class: "dugme-satiri kurtarma-alt" });
      let kapat = () => {};
      const form = el("form", null,
        el("p", { class: "paragraf soluk" }, t("Kurtarma kodunu görmek için şifreni gir.")),
        hata,
        AND.ui.alan(t("Şifre"), sifre),
        el("div", { class: "dugme-satiri kurtarma-alt" },
          el("button", { class: "dugme", type: "button", on: { click: () => kapat() } }, tb("vazgeç")),
          gosterBtn));
      AND.ui.gonderilebilir(form, gosterBtn, async () => {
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
          AND.ui.bekletmeUygula(gosterBtn, e.bekle);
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
              AND.ui.alan(t("Hakkında"), bio, sayac(bio, p.sinir.bio)),
              AND.ui.alan(t("Durum"), durum, sayac(durum, p.sinir.durum)),
              AND.ui.alan(t("Bağlantı"), baglanti, sayac(baglanti, p.sinir.baglanti)))),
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
            el("div", { class: "istatistik" }, el("b", null, p.katilim ? new Date(p.katilim).toLocaleDateString(AND.DIL) : "—"), el("span", null, t("İlk görülme"))))),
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
    kutu.style.setProperty("--onizleme-ton", tm.ton);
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

  // Görünüm sekmesi: solda tema kartları, sağ sütunda özel renk. Tema
  // değişince sekme yeniden çizilmez; temaSecildi seçimi yerinde taşır (odak
  // ve kaydırma korunur, yeni tema tıklanan kartın üstünden yayılır).
  let temaIsaretle = null;
  function temaSecildi(tema) {
    if (temaIsaretle) temaIsaretle(tema);
  }

  async function gorunumSekmesi(ic) {
    const r = await api("/api/temalar");

    // Özel renk: renk seçilirken türetilen tema önizlenir, Uygula ile kaydedilir.
    const renk = el("input", { type: "color", class: "renk-secici", "aria-label": t("Özel renk") });
    const kod = el("span", { class: "renk-kodu" });
    const onizlemeYeri = el("div", { class: "ozel-onizleme" });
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
        temaDegistir(await api("/api/tema/ozel", { renk: renk.value }));
      } catch (e) {
        bildir(e.message, "hata");
      }
    });

    const kartlar = r.temalar.map((tm) => {
      const secim = el("span", { class: "tema-secim" });
      const kart = el("button", { class: "tema-karti", on: { click: () => temaSec(tm.ad) } },
        temaOnizleme(tm), el("div", { class: "tema-adi" }, tm.etiket, secim));
      return { ad: tm.ad, kart, secim };
    });
    const izgara = el("div", { class: "tema-izgarasi" }, kartlar.map((k) => k.kart));
    const ozelRozet = el("span", { class: "ozel-etkin" }, ikon("tamam"), t("Özel"));
    const ozelKutu = el("div", { class: "ozel-tema" },
      onizlemeYeri,
      el("div", { class: "ozel-denetim" }, el("label", { class: "renk-alani" }, renk, kod), uygula));
    temaIsaretle = (etkin) => {
      for (const { ad, kart, secim } of kartlar) {
        const secili = ad === etkin.ad;
        kart.classList.toggle("etkin", secili);
        kart.setAttribute("aria-pressed", String(secili));
        bosalt(secim, secili ? ikon("tamam") : null);
      }
      ozelKutu.classList.toggle("etkin", etkin.ad === r.ozelAd);
      ozelRozet.classList.toggle("gizli", etkin.ad !== r.ozelAd);
      renk.value = kod.textContent = etkin.vurgu;
      bosalt(onizlemeYeri, temaOnizleme(etkin));
    };
    temaIsaretle(r.etkin);
    bosalt(ic, el("div", { class: "yanli" },
      el("div", { class: "bolum" }, el("h3", null, t("Tema")),
        el("p", { class: "paragraf soluk" }, t("Tema, terminal arayüzünde ve eklentilerde de geçerlidir.")),
        izgara),
      el("aside", { class: "bolum" },
        el("div", { class: "bolum-ust" }, el("h3", null, t("Özel renk")), ozelRozet),
        el("p", { class: "paragraf soluk" }, t("Kendi vurgu rengini seç; AND öteki renkleri okunur kalacak biçimde ondan türetir.")),
        ozelKutu)));
    izgarayiDengele(izgara, r.temalar.length, { enDar: 130, hedef: 220, enGenis: 300 });
  }

  async function temaSec(ad) {
    try {
      temaDegistir(await api("/api/tema", { ad }));
    } catch (e) {
      bildir(e.message, "hata");
    }
  }

  // Dil sekmesi: diller tek satırda (dar pencerede dengeli satırlarda) kart.
  function dilSekmesi(ic) {
    const izgara = el("div", { class: "dil-izgarasi", role: "radiogroup", "aria-label": t("Arayüz dili") }, D.diller.map((d) => el("button", {
      class: "dil-karti" + (d.kod === AND.DIL ? " etkin" : ""), role: "radio", "aria-checked": d.kod === AND.DIL ? "true" : "false",
      on: { click: () => AND.ui.diliDegistir(d.kod) },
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
                : t("AND'ı tek tıkla bilgisayarına uygulama olarak kur: klasörlerle uğraşmadan Başlat Menüsü ve Masaüstü kısayolundan açılır, sistem ayarlarından kaldırılabilir."))),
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
          el("p", { class: "aciklama" }, t("Açıkken VS Code'daki AND eklentisi bu AND'a bağlanır: forum, mesajlar, sohbet ve DeltaX. Bağlantıya yalnızca bu bilgisayardaki kendi kullanıcı hesabın erişebilir.")),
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

    const eski = AND.ui.sifreGirdisi(t("mevcut şifre"));
    const yeni = AND.ui.sifreGirdisi(t("yeni şifre"));
    const tekrar = AND.ui.sifreGirdisi(t("yeni şifre (tekrar)"));
    const guc = AND.ui.gucGostergesi(yeni);
    const yeniAlani = AND.ui.sifreAlani(yeni, guc, t("En az 8 karakter; uzun bir cümle ya da harf, rakam ve simge karışımı seç. Yalnızca bu cihazda kullanılır."));
    yeniAlani.querySelector("label").textContent = t("Yeni şifre");
    const hata = AND.ui.hataAlani();
    const degistir = el("button", { class: "dugme birincil", type: "submit" }, ikon("kilit"), t("Şifreyi değiştir"));
    const sifreFormu = el("form", { class: "sifre-formu" }, hata,
      AND.ui.alan(t("Mevcut şifre"), eski), yeniAlani, AND.ui.alan(t("Yeni şifre (tekrar)"), tekrar), degistir);
    AND.ui.gonderilebilir(sifreFormu, degistir, async () => {
      hata.goster("");
      try {
        await api("/api/hesap/sifre", { eski: eski.value, yeni: yeni.value, tekrar: tekrar.value });
        for (const g of [eski, yeni, tekrar]) g.value = "";
        guc.etiket.textContent = "";
        guc.cubuk.className = "guc-cubugu";
        bildir(t("Şifren değişti. Bu cihazda artık yeni şifrenle açarsın."), "iyi");
      } catch (e) {
        hata.goster(e.message);
        AND.ui.bekletmeUygula(degistir, e.bekle);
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
      AND.onCihazEkle = null;
    };
    const kapat = pencereAc({
      baslik: t("Cihaz ekle"), govde,
      kapaninca: () => {
        temizle();
        if (oturumAcik && !bitti) api("/api/cihaz-ekle/kapat", {}).catch(() => {});
        if (D.gorunum === "ayarlar" && D.ayarSekmesi === "hesap") sayfaCiz();
      },
    });

    const sifre = AND.ui.sifreGirdisi(t("şifre"));
    const hata = AND.ui.hataAlani();
    const basla = el("button", { class: "dugme birincil", type: "submit" }, ikon("kilit"), t("Başlat"));
    const form = el("form", null,
      el("p", { class: "paragraf soluk" }, t("Hesabını vermeden önce bu cihazdaki şifreni doğrula.")),
      hata, AND.ui.alan(t("Şifre"), sifre),
      el("div", { class: "dugme-satiri" }, el("button", { class: "dugme", type: "button", on: { click: () => kapat() } }, tb("vazgeç")), basla));
    AND.ui.gonderilebilir(form, basla, async () => {
      hata.goster("");
      try {
        const r = await api("/api/cihaz-ekle", { sifre: sifre.value });
        sifre.value = "";
        oturumAcik = true;
        bekleme(r, Date.now() + r.sure * 1000);
      } catch (e) {
        hata.goster(e.message);
        AND.ui.bekletmeUygula(basla, e.bekle);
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
    AND.onCihazEkle = olay;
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

  Object.assign(AND.fn, {
    ayarSekmeleri, ayarlarCiz, sayfaCiz, temaSecildi, hariciBolumu,
    webGirisOlayi, webGirisEsitle,
    agZamanlayiciDurdur: () => clearInterval(agZamanlayici),
  });

  // Tüm modüller yüklendikten sonra uygulamayı başlat.
  basla();
})();
