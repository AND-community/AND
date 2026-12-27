(() => {
  "use strict";
  // Giriş, kayıt, kurtarma ve cihaz eşleme ekranları
  const AND = window._AND;
  const {
    t, tb, K, tf, el, ekle, bosalt,
    ikon, api, bildir,
    bildirimAvatari, bildirimGoster, pencereAc, onayla, kopyala,
    neZaman, saat, zamanEtiketi,
    avatar, metinDugumleri, disariAc, govdeCiz, yazarSatiri,
    D, kok, metinleriUygula, hareket,
    agHaritasi, basla, ciz, baslatiliyorCiz,
    bolumle, kategoriIkonu,
    gezinmeCiz, durumuGuncelle, git, adresiYaz,
    ustCubuk, bosDurum, mobilApkYukle, mobilGuncellemeUygula, cikis,
    sekmeler, kvSatiri,
  } = AND;

  // ── Giriş ekranları ───────────────────────────────────────────────────

  function dilSecici() {
    const s = el("select", { class: "secim", "aria-label": t("Dil"), on: { change: () => diliDegistir(s.value) } },
      D.diller.map((d) => el("option", { value: d.kod, selected: d.kod === AND.DIL }, d.ad)));
    s.value = AND.DIL;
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
    h.goster = (m) => { if (!m) { h.classList.add("gizli"); return; } bosalt(h, ikon("uyari"), el("div", null, m)); h.classList.remove("gizli"); hareket.belir(h, { y: -6 }); };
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

  // Giriş adımlarının sırası: ilerlenen adım sağdan, geri dönülen soldan gelir.
  const ADIM_SIRASI = { giris: 0, kayit: 0, esle: 1, "geri-kod": 1, kod: 1, "geri-form": 2, ad: 3 };
  let cizilenAdim = null;

  // girisSayfasi, giriş sahnesini bir kez kurar; sonraki adımlarda yalnızca
  // kart değişir (arkadaki ağ haritası her adımda baştan çizilmez).
  function girisSayfasi(kart) {
    const onceki = cizilenAdim;
    cizilenAdim = {
      sira: (ADIM_SIRASI[D.asama] || 0) + (D.asama === "kod" && D.kodAdimi === 2 ? .5 : 0),
      baslik: kart.querySelector("h2").textContent, dil: AND.DIL,
    };
    const orta = kok().querySelector(".giris-orta");
    if (orta && onceki && onceki.dil === AND.DIL) {
      orta.lastElementChild.replaceWith(kart);
      if (onceki.baslik !== cizilenAdim.baslik) {
        const yon = Math.sign(cizilenAdim.sira - onceki.sira);
        orta.scrollTop = 0;
        hareket.belir(kart, { x: yon * 26 }, 260);
        if (yon > 0) hareket.paketGonder(orta.querySelector(".ag-haritasi"), 0);
      }
    } else sahneyiKur(kart);
    const ilk = kart.querySelector("input");
    if (ilk) ilk.focus();
  }

  function sahneyiKur(kart) {
    const harita = agHaritasi();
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
        el("div", { class: "giris-sahne", "aria-hidden": "true" }, harita),
        kart),
      el("footer", { class: "giris-alt" },
        el("ul", null,
          el("li", null, ikon("kilit"), el("span", null, t("Hesap ve sunucu yok; kimliğin bu cihazda üretilir"))),
          el("li", null, ikon("muhur"), el("span", null, t("Her konu ve mesaj Ed25519 ile imzalanır"))),
          el("li", null, ikon("ag"), el("span", null, t("İçerik eşler arasında doğrudan yayılır")))))));
    hareket.paketGonder(harita, 1700); // hatlar çizildikten sonra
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

  // AND.onGeri, açık geri yükleme formunun "geri" olayı işleyicisidir
  // (diğer cihaz araması bitti).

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
        AND.onGeri = null;
        ciz();
      } catch (e) {
        hata.goster(e.message);
        bekletmeUygula(dugme, e.bekle);
        if (e.durum === 401) { sifre.value = ""; sifre.focus(); }
      }
    });
    AND.onGeri = (b) => { if (D.asama === "geri-form") bilgiUygula(b); };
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

  Object.assign(AND.fn, { girisCiz, esleCiz });
  Object.assign(AND.ui, { dilSecici, diliDegistir, alan, hataAlani, adimlar, gonderilebilir, bekletmeUygula, sifreGirdisi, gucGostergesi, sifreAlani });
})();
