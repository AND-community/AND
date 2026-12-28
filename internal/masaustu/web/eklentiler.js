(() => {
  "use strict";
  // Eklenti yönetimi, .and paket kurulumu, terminal ve yapılandırılmış arayüz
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

  async function eklentilerSekmesi(ic) {
    const [r, h] = await Promise.all([api("/api/eklentiler"), api("/api/harici").catch(() => null)]);
    const menuyuYenile = (menu) => {
      D.oturum.menu = menu || [];
      gezinmeCiz();
      AND.fn.bildirimleriYukle();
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
        AND.fn.sayfaCiz();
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
        AND.fn.sayfaCiz();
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
          AND.fn.bildirimleriYukle();
          AND.fn.sayfaCiz();
        } catch (err) {
          anahtar.checked = !anahtar.checked;
          bildir(err.message, "hata");
        }
      });
      const veriDugmesi = (e.wasm && e.veriBoyutu > 0)
        ? el("button", { class: "dugme kucuk", title: t("Veriyi temizle") }, t("Veriyi temizle"))
        : null;
      if (veriDugmesi) veriDugmesi.addEventListener("click", () => veriTemizle(e, veriDugmesi));
      const yenidenBaslatDugmesi = (e.wasm && e.etkin && e.calisiyor)
        ? el("button", { class: "dugme kucuk", title: t("Yeniden başlat") }, ikon("yenile"), t("Yeniden başlat"))
        : null;
      if (yenidenBaslatDugmesi) yenidenBaslatDugmesi.addEventListener("click", async () => {
        yenidenBaslatDugmesi.disabled = true;
        try {
          await terminaliAt(e.ad);
          arayuzuAt(e.ad);
          const s = await api("/api/eklenti/yeniden-baslat", { ad: e.ad });
          if (s && s.mesaj) bildir(s.mesaj, "iyi");
          await oturumlariYukle();
          AND.fn.sayfaCiz();
        } catch (err) {
          yenidenBaslatDugmesi.disabled = false;
          bildir(err.message, "hata");
        }
      });
      const guncelleDugmesi = (e.wasm && e.guncellemeAdresi)
        ? el("button", { class: "dugme kucuk", title: t("Güncelleme denetle") }, ikon("indir"), t("Güncelleme denetle"))
        : null;
      if (guncelleDugmesi) guncelleDugmesi.addEventListener("click", async () => {
        guncelleDugmesi.disabled = true;
        try {
          const s = await api("/api/eklenti/guncelle-denetle", { ad: e.ad });
          if (s && s.paket) {
            eklentiPaketDiyalogu(s.paket);
          } else if (s && s.mesaj) {
            bildir(s.mesaj, "iyi");
          }
        } catch (err) {
          bildir(err.message, "hata");
        } finally {
          guncelleDugmesi.disabled = false;
        }
      });
      const kaldirDugmesi = (e.resmi || e.harici) ? el("button", { class: "dugme kucuk tehlike", title: tb("kaldır") }, tb("kaldır")) : null;
      if (kaldirDugmesi) kaldirDugmesi.addEventListener("click", () => kaldir(e, kaldirDugmesi));
      return el("div", { class: "eklenti-karti" },
        el("div", { class: "eklenti-simgesi" },
          e.simge ? el("img", { class: "eklenti-paket-simge", src: e.simge, alt: "" }) : ikon(kategoriIkonu(e.kategoriKodu))),
        el("div", { class: "bilgi" },
          el("div", { class: "ad" },
            e.etiket,
            e.wasm ? el("span", { class: "rozet iyi" }, ".and") : null,
            e.webUI ? el("span", { class: "rozet kategori" }, "Web UI") : null,
            e.calisiyor ? el("span", { class: "rozet iyi" }, t("Çalışıyor")) : null,
            (e.calisiyor && e.bellekBayt > 0) ? el("span", { class: "rozet kategori", title: "RAM" }, paketBoyutuYaz(e.bellekBayt)) : null,
            e.imzali ? el("span", { class: "rozet iyi", title: e.yayinciParmakIzi || "" }, t("İmzalı")) : null,
            e.harici ? el("span", { class: "rozet uyari" }, t("dışarıdan")) : null,
            e.veriBoyutu > 0 ? el("span", { class: "rozet kategori", title: "/data" }, paketBoyutuYaz(e.veriBoyutu)) : null),
          el("div", { class: "ust-bilgi" }, [e.surum && "v" + e.surum, e.yazar, e.yayinciParmakIzi].filter(Boolean).join(" · ")),
          e.aciklama ? el("p", { class: "aciklama" }, e.aciklama) : null,
          e.izinler && e.izinler.length ? el("div", { class: "izinler" }, e.izinler.map((iz) => el("span", { class: "rozet kategori", title: iz.aciklama }, iz.baslik))) : null),
        el("div", { class: "islemler" },
          el("label", { class: "anahtar" }, anahtar, el("span")),
          e.etkin && !e.tema ? el("button", { class: "dugme kucuk", on: { click: () => eklentiGoster(e.ad) } }, ikon(kategoriIkonu(e.kategoriKodu)), tb("aç")) : null,
          yenidenBaslatDugmesi,
          guncelleDugmesi,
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

    const vitrinListesi = el("div", { class: "kutu kutu-ic soluk" }, t("Topluluk vitrini yükleniyor…"));
    const vitrinArama = el("input", {
      class: "girdi",
      type: "search",
      placeholder: t("Vitrinde ara…"),
      "aria-label": t("Vitrinde ara…"),
    });
    let sonVitrinVeri = [];
    const vitrinKart = (k) => {
      const inceleDugmesi = el("button", { class: "dugme kucuk birincil", type: "button" }, ikon("indir"), t("İncele ve kur"));
      inceleDugmesi.addEventListener("click", async () => {
        inceleDugmesi.disabled = true;
        bosalt(inceleDugmesi, ikon("indir"), t("İnceleniyor…"));
        try {
          const j = await api("/api/vitrin/incele", { yayinci: k.yayinci, ad: k.ad });
          if (j && j.paket) eklentiPaketDiyalogu(j.paket);
        } catch (err) {
          bildir(err.message, "hata");
        } finally {
          inceleDugmesi.disabled = false;
          bosalt(inceleDugmesi, ikon("indir"), t("İncele ve kur"));
        }
      });
      const duzenleDugmesi = k.kendi
        ? el("button", { class: "dugme kucuk", type: "button", on: { click: () => vitrinYayinlaAc(k) } }, tb("düzenle"))
        : null;
      const kaldirDugmesi = k.kendi
        ? el("button", { class: "dugme kucuk tehlike", type: "button" }, t("Vitrinden kaldır"))
        : null;
      if (kaldirDugmesi) {
        kaldirDugmesi.addEventListener("click", async () => {
          const evet = await onayla(
            tf("%s vitrinden kaldırılsın mı?", k.etiket),
            t("Diğer eşlere imzalı kaldırma bildirimi gönderilir."),
            t("Vitrinden kaldır"),
            true,
          );
          if (!evet) return;
          kaldirDugmesi.disabled = true;
          try {
            const s = await api("/api/vitrin/kaldir", { ad: k.ad });
            if (s && s.mesaj) bildir(s.mesaj, "iyi");
            await vitriniYukle();
          } catch (err) {
            kaldirDugmesi.disabled = false;
            bildir(err.message, "hata");
          }
        });
      }
      return el("div", { class: "eklenti-karti" },
        el("div", { class: "eklenti-simgesi" }, ikon(kategoriIkonu(k.kategoriKodu))),
        el("div", { class: "bilgi" },
          el("div", { class: "ad" },
            k.etiket,
            el("span", { class: "rozet iyi" }, ".and"),
            k.webUI ? el("span", { class: "rozet kategori" }, "Web UI") : null,
            k.kurulu ? el("span", { class: "rozet iyi" }, t("Kurulu")) : null),
          el("div", { class: "ust-bilgi" }, [k.surum && "v" + k.surum, k.yazar, k.parmakIzi, k.sha256 ? "sha256:" + k.sha256.slice(0, 12) + "…" : ""].filter(Boolean).join(" · ")),
          k.aciklama ? el("p", { class: "aciklama" }, k.aciklama) : null,
          k.izinler && k.izinler.length ? el("div", { class: "izinler" }, k.izinler.map((iz) => el("span", { class: "rozet kategori", title: iz.aciklama }, iz.baslik))) : null),
        el("div", { class: "islemler" }, inceleDugmesi, duzenleDugmesi, kaldirDugmesi));
    };
    const vitriniCiz = () => {
      if (!vitrinListesi.isConnected) return;
      const q = vitrinArama.value.trim().toLocaleLowerCase(AND.DIL);
      const suzulen = (sonVitrinVeri || []).filter((k) =>
        !q || (k.ad + " " + k.etiket + " " + (k.aciklama || "") + " " + (k.yazar || "")).toLocaleLowerCase(AND.DIL).includes(q));
      bosalt(vitrinListesi, suzulen.length
        ? suzulen.map(vitrinKart)
        : el("div", { class: "kutu-ic soluk" }, q ? t("Sonuç yok") : t("Vitrinde henüz uygulama yok.")));
    };
    vitrinArama.addEventListener("input", vitriniCiz);
    const vitriniYukle = async () => {
      try {
        const vr = await api("/api/vitrin");
        if (!vitrinListesi.isConnected) return;
        sonVitrinVeri = vr.kayitlar || [];
        vitriniCiz();
      } catch (err) {
        if (!vitrinListesi.isConnected) return;
        bosalt(vitrinListesi, el("div", { class: "kutu-ic soluk" }, err.message));
      }
    };
    let vitrinYenileZaman = null;
    vitrinYenileIslev = () => {
      clearTimeout(vitrinYenileZaman);
      vitrinYenileZaman = setTimeout(() => vitriniYukle(), 1000);
    };

    const vitrinYayinlaAc = (mevcut) => {
      const m = mevcut && typeof mevcut === "object" && "ad" in mevcut ? mevcut : null;
      const adG = el("input", { class: "girdi", placeholder: "ornek_eklenti", value: m ? m.ad : "", required: true });
      const etiketG = el("input", { class: "girdi", placeholder: "Örnek Eklenti", value: m ? m.etiket : "", required: true });
      const surumG = el("input", { class: "girdi", value: m ? m.surum : "1.0.0", required: true });
      const aciklamaG = el("input", { class: "girdi", value: m ? (m.aciklama || "") : "", placeholder: t("Kısa açıklama") });
      const kategoriG = el("select", { class: "secim" },
        ["iletisim", "icerik", "yonetim", "gelistirme", "arac", "oyun", "tema"].map((kod) => el("option", { value: kod }, kod)));
      kategoriG.value = (m && m.kategoriKodu) || "arac";
      const izinSecenekleri = ["p2p", "network", "background", "notify", "forum", "chat", "dm", "file", "sign", "theme"];
      const seciliIzin = new Set((m && m.izinKodlari) || []);
      const izinKutulari = izinSecenekleri.map((kod) => {
        const cb = el("input", { type: "checkbox", checked: seciliIzin.has(kod) });
        return { kod, cb, node: el("label", { class: "webgiris-secim" }, cb, el("span", null, kod)) };
      });
      const adresG = el("input", { class: "girdi", type: "url", value: m ? (m.indirmeURL || "") : "", placeholder: "https://.../eklenti.and", required: true });
      const shaG = el("input", { class: "girdi es-aralikli", value: m ? (m.sha256 || "") : "", placeholder: t("64 karakter SHA-256 özeti"), required: true });
      const webUIG = el("input", { type: "checkbox", checked: !!(m && m.webUI) });
      const paketGirdisi = el("input", { type: "file", accept: ".and,.zip", class: "gizli" });
      const paketOkuDugme = el("button", { type: "button", class: "dugme kucuk" }, ikon("indir"), t("Yerel .and dosyasından doldur"));
      paketOkuDugme.addEventListener("click", () => paketGirdisi.click());
      paketGirdisi.addEventListener("change", async () => {
        const dosya = paketGirdisi.files && paketGirdisi.files[0];
        if (!dosya) return;
        paketOkuDugme.disabled = true;
        try {
          const fd = new FormData();
          fd.append("dosya", dosya);
          const res = await fetch("/api/vitrin/paketten-oku", {
            method: "POST",
            headers: { "X-AND": "1" },
            body: fd,
          });
          const j = await res.json().catch(() => ({}));
          if (!res.ok) throw new Error(j.hata || t("Paket okunamadı."));
          adG.value = j.ad || adG.value;
          etiketG.value = j.etiket || etiketG.value;
          surumG.value = j.surum || surumG.value;
          aciklamaG.value = j.aciklama || "";
          if (j.kategori) kategoriG.value = j.kategori;
          shaG.value = j.sha256 || "";
          webUIG.checked = !!j.webUI;
          const yeniSet = new Set(j.izinler || []);
          for (const ik of izinKutulari) ik.cb.checked = yeniSet.has(ik.kod);
          bildir(t(".and paket bilgileri forma aktarıldı."), "iyi");
        } catch (err) {
          bildir(err.message, "hata");
        } finally {
          paketOkuDugme.disabled = false;
          paketGirdisi.value = "";
        }
      });
      const vazgec = el("button", { type: "button", class: "dugme" }, tb("vazgeç"));
      const formId = "vitrin-yayinla-form";
      const gonder = el("button", { type: "submit", form: formId, class: "dugme birincil" }, m ? tb("kaydet") : t("Vitrinde yayınla"));
      let kapat = () => {};
      const form = el("form", {
        id: formId,
        class: "a-yigin a-aralik-kucuk",
        on: {
          submit: async (ev) => {
            ev.preventDefault();
            gonder.disabled = true;
            try {
              const s = await api("/api/vitrin/yayinla", {
                ad: adG.value.trim(),
                etiket: etiketG.value.trim(),
                surum: surumG.value.trim(),
                aciklama: aciklamaG.value.trim(),
                kategori: kategoriG.value,
                izinler: izinKutulari.filter((x) => x.cb.checked).map((x) => x.kod),
                indirmeURL: adresG.value.trim(),
                sha256: shaG.value.trim(),
                webUI: !!webUIG.checked,
              });
              kapat();
              if (s && s.mesaj) bildir(s.mesaj, "iyi");
              await vitriniYukle();
            } catch (err) {
              gonder.disabled = false;
              bildir(err.message, "hata");
            }
          },
        },
      },
      el("p", { class: "paragraf soluk" }, t("Uygulaman AND kimliğinle imzalanır, bağlı eşlere dağıtılır ve indirenlerin cihazında SHA-256 ile doğrulanır.")),
      el("div", null, paketGirdisi, paketOkuDugme),
      el("label", { class: "alan-etiket" }, t("Eklenti adı"), adG),
      el("label", { class: "alan-etiket" }, t("Görünen başlık"), etiketG),
      el("label", { class: "alan-etiket" }, t("Sürüm"), surumG),
      el("label", { class: "alan-etiket" }, t("Kategori"), kategoriG),
      el("label", { class: "alan-etiket" }, t("Açıklama"), aciklamaG),
      el("label", { class: "alan-etiket" }, t("HTTPS indirme adresi (.and)"), adresG),
      el("label", { class: "alan-etiket" }, "SHA-256", shaG),
      el("div", { class: "a-satir sarmal" }, izinKutulari.map((x) => x.node)),
      el("label", { class: "webgiris-secim" }, webUIG, el("span", null, t("Zengin Web UI içerir (assets/ui)"))));
      kapat = pencereAc({
        baslik: t("Uygulamayı P2P vitrinde yayınla"),
        genis: true,
        govde: form,
        dugmeler: [vazgec, gonder],
      });
      vazgec.addEventListener("click", kapat);
    };

    const yayinlaDugmesi = el("button", { type: "button", class: "dugme kucuk birincil", on: { click: () => vitrinYayinlaAc(null) } }, ikon("ekle"), t("Vitrinde yayınla"));
    const vitrinBolumu = el("div", { class: "bolum" },
      el("div", { class: "a-bolum-ust" },
        el("div", null,
          el("h3", null, t("Topluluk Vitrini (P2P)")),
          el("p", { class: "paragraf soluk" }, t("Sunucusuz, eşten eşe yayımlanan topluluk .and eklentileri. Her kayıt yayıncısının Ed25519 imzasını ve SHA-256 doğrulamasını taşır."))),
        yayinlaDugmesi),
      el("div", { class: "a-yigin a-aralik-kucuk" }, vitrinArama, vitrinListesi));

    // Resmi eklentiler AND'la gelmez; kullanıcı istediğini buradan kurar.
    // Liste GitHub'dan geldiği için sekme beklemeden çizilir, liste sonra dolar.
    let surenKurulum = null;
    const resmiKart = (e) => {
      const dugme = el("button", { class: "dugme kucuk birincil", "data-resmi-kur": e.ad }, ikon("indir"), tb("kur"));
      // Sayfa bir kurulum sürerken çizildiyse düğme onu göstermeye devam eder.
      if (surenKurulum && surenKurulum.ad === e.ad) kurulumDugmesi(dugme, surenKurulum.yuzde);
      dugme.addEventListener("click", async () => {
        dugme.dataset.tiklandi = "1";
        kurulumDugmesi(dugme, -1);
        try {
          const s = await api("/api/eklenti/kur", { ad: e.ad });
          menuyuYenile(s.menu);
          bildir(s.mesaj, "iyi");
          AND.fn.sayfaCiz();
        } catch (err) {
          dugme.disabled = false;
          bosalt(dugme, ikon("indir"), tb("kur"));
          bildir(err.message, "hata");
        }
      });
      return el("div", { class: "eklenti-karti" },
        el("div", { class: "eklenti-simgesi" }, ikon(kategoriIkonu(e.kategoriKodu))),
        el("div", { class: "bilgi" },
          el("div", { class: "ad" }, e.etiket, e.kurulu ? el("span", { class: "rozet iyi" }, t("Kurulu")) : null),
          el("div", { class: "ust-bilgi" }, [e.surum && "v" + e.surum, e.kategori].filter(Boolean).join(" · ")),
          e.aciklama ? el("p", { class: "aciklama" }, e.aciklama) : null,
          e.izinler && e.izinler.length ? el("div", { class: "izinler" }, e.izinler.map((iz) => el("span", { class: "rozet kategori", title: iz.aciklama }, iz.baslik))) : null,
          e.komut ? el("p", { class: "aciklama" }, t("Kurmak için AND'ın kaynak klasöründe bu komutu çalıştır, sonra AND'ı yeniden aç. and başka bir klasördeyse Eklentiler klasörünü onun yanına kopyala."),
            el("br"), el("code", null, e.komut)) : null),
        el("div", { class: "islemler" }, e.kurulu || e.komut ? null : dugme));
    };
    const resmiListesi = el("div", { class: "kutu kutu-ic soluk" }, t("Resmi eklentiler yükleniyor…"));
    const resmiBolumu = el("div", { class: "bolum" }, el("h3", null, t("Resmi eklentiler")),
      el("p", { class: "paragraf soluk" }, t("AND geliştiricilerinin yayımladığı eklentiler. İstediğini kur: AND onu kendi sürümünün yayınından indirir, imzasını doğrular ve kendisiyle birlikte günceller.")),
      resmiListesi);
    // Kategoriler sütunlara akar (gazete sütunu gibi): geniş pencerede yan
    // yana dizilir, sayfanın sağı boş kalmaz.
    bosalt(ic, h && h.var ? AND.fn.hariciBolumu(h) : null, el("div", { class: "bolum" }, el("h3", null, t("Kurulu eklentiler")),
      el("p", { class: "paragraf soluk" }, t("Eklentiler AND'ın içinde açılır. Kapattığın eklenti menüde görünmez.")),
      r.eklentiler.length
        ? el("div", { class: "eklenti-akisi" }, bolumle(r.eklentiler).map((g) => el("div", { class: "eklenti-bolumu" },
          el("h4", null, ikon(kategoriIkonu(g.ogeler[0].kategoriKodu)), g.kategori, el("span", { class: "sayi" }, String(g.ogeler.length))),
          el("div", { class: "kutu" }, g.ogeler.map(kart)))))
        : bosDurum("eklenti", t("Eklenti yok"), t("Aşağıdaki resmi eklentilerden istediğini kurabilirsin."))),
      toplulukBolumu,
      vitrinBolumu,
      resmiBolumu);
    vitriniYukle();
    let rr;
    try {
      rr = await api("/api/eklentiler/resmi");
    } catch (err) {
      rr = { eklentiler: [], hata: err.message };
    }
    if (!resmiListesi.isConnected) return;
    surenKurulum = rr.kurulum || null;
    // Kurulu olanlar da listede kalır ("Kurulu" rozetiyle): bölüm hiç boş
    // görünmez, kullanıcı hangi resmi eklentilerin olduğunu hep görür.
    resmiListesi.replaceWith(...[
      rr.hata ? el("div", { class: "kutu kutu-ic soluk" }, rr.hata) : null,
      rr.eklentiler.length ? el("div", { class: "kutu" }, rr.eklentiler.map(resmiKart)) : null,
    ].filter(Boolean));
  }

  // kurulumDugmesi, resmi eklentinin Kur düğmesini sürmekte olan kurulumu
  // gösterir hale getirir: yavaş bir bağlantıda indirme dakikalar sürebilir,
  // yüzde ilerlediğini gösterir (yuzde < 0: henüz bilinmiyor).
  function kurulumDugmesi(dugme, yuzde) {
    dugme.disabled = true;
    const metin = yuzde >= 0
      ? t("Kuruluyor…") + " " + new Intl.NumberFormat(AND.DIL, { style: "percent" }).format(yuzde / 100)
      : t("Kuruluyor…");
    bosalt(dugme, ikon("indir"), metin);
  }

  // resmiKurulumOlayi, sunucunun bildirdiği kurulum ilerleyişini sayfadaki
  // düğmeye yansıtır.
  function resmiKurulumOlayi(k) {
    const dugme = document.querySelector('[data-resmi-kur="' + CSS.escape(k.ad) + '"]');
    if (!dugme) return;
    if (!k.bitti) {
      kurulumDugmesi(dugme, k.yuzde);
      return;
    }
    // Düğmeye bu sayfada tıklandıysa sonucu tıklama işleyicisi gösterir;
    // sayfa kurulum sürerken yeniden çizildiyse güncel liste gösterir.
    if (!dugme.dataset.tiklandi && D.gorunum === "ayarlar" && D.ayarSekmesi === "eklentiler") AND.fn.sayfaCiz();
  }

  let aktifPaketDiyalogKapat = null;
  let vitrinYenileIslev = null;
  function vitriniYenile() {
    if (vitrinYenileIslev) vitrinYenileIslev();
  }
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
        AND.fn.bildirimleriYukle();
        bildir(s.mesaj, "iyi");
        kapat();
        if (D.gorunum === "ayarlar" && D.ayarSekmesi === "eklentiler") AND.fn.sayfaCiz();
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

  const T = AND.T; // eklenti adı → terminal durumu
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
    bosalt(AND.gorunumAlani,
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

  const A = AND.A; // eklenti adı → arayüz oturumu durumu
  let arayuzAkisi = null;
  let gorunurOturum = null; // eklentiye "görünür" bildirilen oturum

  function arayuzDurumu(ad) {
    if (!A[ad]) A[ad] = { ad, oturum: null, ekran: null, onceki: null, surum: 0, bitti: false, kod: 0, hata: null, yazilan: {}, canliZaman: {}, suzgecler: {}, bolunmus: {}, aciliyor: false, vazgecildi: false, diyalog: null, webUI: "", webCerceve: null, webHazir: false, webKuyruk: [] };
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
    if (s.dosyaDiyalogKapat) {
      const k = s.dosyaDiyalogKapat;
      s.dosyaDiyalogKapat = null;
      k();
    }
    s.webUI = "";
    s.webCerceve = null;
    s.webHazir = false;
    s.webKuyruk = [];
    delete A[ad];
    gorunurlukGuncelle();
  }

  function temaDegiskenleri() {
    const cs = getComputedStyle(document.documentElement);
    const adlar = [
      "--zemin", "--yuzey-1", "--yuzey-2", "--yazi", "--yazi-2", "--yazi-3",
      "--cizgi", "--cizgi-2", "--vurgu", "--vurgu-2", "--vurgu-yazi",
      "--secim-yazi", "--iyi", "--uyari", "--hata",
    ];
    const out = {};
    for (const ad of adlar) {
      const v = cs.getPropertyValue(ad).trim();
      if (v) out[ad] = v;
    }
    return out;
  }

  function webUIPost(s, payload) {
    if (!s || !s.webCerceve || !s.webCerceve.contentWindow) return;
    try {
      s.webCerceve.contentWindow.postMessage({ andBridge: 1, ...payload }, "*");
    } catch {}
  }

  function webUITemaGonder(s) {
    if (!s || !s.webHazir) return;
    webUIPost(s, { tur: "tema", degiskenler: temaDegiskenleri(), dil: AND.DIL || "tr" });
  }

  function webUITemalariniGuncelle() {
    for (const s of Object.values(A)) {
      if (s.webHazir && !s.bitti) webUITemaGonder(s);
    }
  }

  function webUIMesajGonder(s, veri) {
    if (!s) return;
    if (!s.webHazir || !s.webCerceve || !s.webCerceve.contentWindow) {
      if (!s.webKuyruk) s.webKuyruk = [];
      if (veri && (veri.tur === "baslat" || veri.tur === "proje")) {
        s.webKuyruk = s.webKuyruk.filter((x) => !x || x.tur !== veri.tur);
      }
      if (s.webKuyruk.length >= 64) s.webKuyruk.shift();
      s.webKuyruk.push(veri);
      return;
    }
    webUIPost(s, { tur: "mesaj", veri });
  }

  function base64BaytSayisi(b64) {
    if (!b64) return 0;
    let pad = 0;
    if (b64.endsWith("==")) pad = 2;
    else if (b64.endsWith("=")) pad = 1;
    return Math.max(0, Math.floor((b64.length * 3) / 4) - pad);
  }

  function guvenliDosyaAdi(ad) {
    // Kontrol karakterleri, Bidi yön değiştirme (RTLO sahteciliği) ve yol ayırıcıları temizle.
    let temiz = String(ad || "dosya.bin")
      .replace(/[\x00-\x1f\x7f-\x9f\u061c\u200e\u200f\u202a-\u202e\u2066-\u2069\\/:*?"<>|]/g, "_")
      .trim()
      .replace(/[. ]+$/, "");
    if (!temiz || temiz === "." || temiz === "..") return "dosya.bin";
    if (/^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\.|$)/i.test(temiz)) temiz = "_" + temiz;
    return temiz.slice(0, 128);
  }

  function dosyaAcIstegiGoster(s, istek, webCb) {
    if (!s || s.bitti) return;
    if (s.dosyaDiyalogKapat) {
      if (webCb) webCb({ istekId: (istek && istek.istekId) || "", iptal: true });
      return;
    }
    const azami = 2 << 20;
    const enBuyuk = istek && istek.enBuyuk > 0 && istek.enBuyuk <= azami ? istek.enBuyuk : azami;
    const istekId = (istek && (istek.id || istek.istekId)) || "";
    const bilgi = eklentiBilgisi(s.ad) || { etiket: s.ad };
    const girdi = el("input", { type: "file", accept: (istek && istek.kabul) || undefined, class: "gizli" });
    let tamamlandi = false;
    const gonder = (sonuc) => {
      if (tamamlandi) return;
      tamamlandi = true;
      if (webCb) {
        webCb(sonuc);
        return;
      }
      if (!s.oturum || s.bitti) return;
      api("/api/arayuz/dosya", { id: s.oturum, ...sonuc }).catch((e) => bildir(e.message, "hata"));
    };
    const secDugme = el("button", { type: "button", class: "dugme birincil" }, ikon("indir"), t("Dosya seç"));
    const vazgecDugme = el("button", { type: "button", class: "dugme" }, tb("vazgeç"));
    const kapat = pencereAc({
      baslik: (istek && istek.baslik) || tf("%s dosya seçmeni istiyor", bilgi.etiket),
      govde: el("div", { class: "a-yigin a-aralik-kucuk" },
        el("p", { class: "a-dosya-not" }, t("Yalnızca seçeceğin tek dosya eklentiyle paylaşılır; eklenti cihazındaki diğer dosyalara erişemez.")),
        el("div", { class: "ust-bilgi" }, tf("En büyük boyut: %s", paketBoyutuYaz(enBuyuk))),
        girdi),
      dugmeler: [vazgecDugme, secDugme],
      kapaninca: () => {
        if (s.dosyaDiyalogKapat === kapat) s.dosyaDiyalogKapat = null;
        if (!tamamlandi) gonder({ istekId, iptal: true });
      },
    });
    s.dosyaDiyalogKapat = kapat;
    vazgecDugme.addEventListener("click", () => kapat());
    secDugme.addEventListener("click", () => girdi.click());
    girdi.addEventListener("change", () => {
      const dosya = girdi.files && girdi.files[0];
      if (!dosya) return;
      if (dosya.size > enBuyuk) {
        const mesaj = tf("Seçilen dosya çok büyük (en fazla %s).", paketBoyutuYaz(enBuyuk));
        bildir(mesaj, "hata");
        gonder({ istekId, iptal: true, hata: mesaj });
        kapat();
        return;
      }
      secDugme.disabled = true;
      const okuyucu = new FileReader();
      okuyucu.onload = () => {
        const res = String(okuyucu.result || "");
        const idx = res.indexOf(",");
        const b64 = idx >= 0 ? res.slice(idx + 1) : "";
        gonder({
          istekId,
          ad: dosya.name,
          turMime: dosya.type || "application/octet-stream",
          boyut: dosya.size,
          veriBase64: b64,
        });
        kapat();
      };
      okuyucu.onerror = () => {
        gonder({ istekId, iptal: true, hata: t("Dosya okunamadı.") });
        kapat();
      };
      okuyucu.readAsDataURL(dosya);
    });
  }

  async function dosyaKaydetIstegiGoster(s, istek) {
    if (!s || s.bitti || !istek || typeof istek.veriBase64 !== "string" || !istek.veriBase64) return;
    if (s.dosyaKaydetBekliyor) return;
    s.dosyaKaydetBekliyor = true;
    try {
      const ad = guvenliDosyaAdi(istek.ad);
      const boyut = base64BaytSayisi(istek.veriBase64);
      if (boyut > (2 << 20)) {
        bildir(t("Dosya boyutu sınırı aşıyor."), "hata");
        return;
      }
      const bilgi = eklentiBilgisi(s.ad) || { etiket: s.ad };
      const onay = await onayla(
        t("Dosyayı kaydet"),
        tf("%s eklentisi cihazına bir dosya kaydetmek istiyor: %s (%s)", bilgi.etiket, ad, paketBoyutuYaz(boyut)),
        tb("kaydet"),
      );
      if (!onay) return;
      const turMime = typeof istek.turMime === "string" && /^[\w.+-]+\/[\w.+-]+$/.test(istek.turMime)
        ? istek.turMime
        : "application/octet-stream";
      if (window.AndKopru && typeof window.AndKopru.dosyaKaydet === "function") {
        if (!window.AndKopru.dosyaKaydet(ad, turMime, istek.veriBase64)) {
          bildir(t("Dosya kaydedilemedi."), "hata");
        }
        return;
      }
      const bin = atob(istek.veriBase64);
      const bytes = new Uint8Array(bin.length);
      for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
      const blob = new Blob([bytes], { type: turMime });
      const url = URL.createObjectURL(blob);
      const a = el("a", { href: url, download: ad, class: "gizli" });
      document.body.append(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 60000);
      bildir(tf("%s kaydedildi.", ad), "iyi");
    } catch {
      bildir(t("Dosya kaydedilemedi."), "hata");
    } finally {
      s.dosyaKaydetBekliyor = false;
    }
  }

  window.addEventListener("message", (ev) => {
    const d = ev.data;
    if (!d || typeof d !== "object" || d.andBridge !== 1) return;
    const s = Object.values(A).find((x) => x.webCerceve && x.webCerceve.contentWindow === ev.source);
    if (!s || s.bitti) return;
    if (d.tur === "hazir") {
      s.webHazir = true;
      webUITemaGonder(s);
      const kuyruk = s.webKuyruk || [];
      s.webKuyruk = [];
      for (const v of kuyruk) webUIPost(s, { tur: "mesaj", veri: v });
      return;
    }
    if (d.tur === "mesaj") {
      if (!s.oturum || s.bitti) return;
      api("/api/arayuz/web-mesaj", { id: s.oturum, veri: d.veri }).catch((e) => bildir(e.message, "hata"));
      return;
    }
    if (d.tur === "dosyaAc") {
      dosyaAcIstegiGoster(s, d, (sonuc) => {
        webUIPost(s, { tur: "dosyaSonuc", istekId: d.istekId || "", sonuc });
      });
      return;
    }
    if (d.tur === "dosyaKaydet") {
      dosyaKaydetIstegiGoster(s, d);
      return;
    }
    if (d.tur === "bildirim") {
      const durum = ["bilgi", "iyi", "uyari", "hata"].includes(d.durum) ? d.durum : "bilgi";
      if (d.metin) bildir(String(d.metin).slice(0, 512), durum);
      return;
    }
    if (d.tur === "kopyala") {
      // Korumalı sayfanın pano izni yoktur: panoya AND yazar. Yalnızca bir
      // kullanıcı tıklamasının hemen ardından (çerçevedeki etkileşim üst
      // belgeye de geçer): sayfa panoyu kendiliğinden değiştiremez.
      const etkin = !navigator.userActivation || navigator.userActivation.isActive;
      if (etkin && typeof d.metin === "string" && d.metin && d.metin.length <= WEB_KOPYA_SINIRI) kopyala(d.metin);
    }
  });

  // WEB_KOPYA_SINIRI, Web UI'nin AND.copy ile panoya yazdırabileceği en uzun metindir.
  const WEB_KOPYA_SINIRI = 64 * 1024;
  const eklentiCalisiyor = (ad) => calisiyor(ad) || !!(A[ad] && A[ad].oturum && !A[ad].bitti);
  const arayuzGosteriliyor = (s) => D.gorunum === "eklenti" && D.eklentiAd === s.ad;
  // webGoster: eklentinin Web UI'si var ve şimdiki ekranı onu gizlemiyor
  // (sürüm 4: ekran.webGizle iken gövde bileşenlerle çizilir).
  const webGoster = (s) => !!s.webUI && !(s.ekran && s.ekran.webGizle);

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
      if (typeof o.webUI === "string" && o.webUI !== s.webUI) {
        s.webUI = o.webUI;
        s.webCerceve = null;
        s.webHazir = false;
        s.webKuyruk = [];
      }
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
    arayuzAkisi.addEventListener("webMesaj", (e) => {
      const o = oku(e);
      const s = bul(o.id);
      if (s && !s.bitti) webUIMesajGonder(s, o.veri);
    });
    arayuzAkisi.addEventListener("dosyaAc", (e) => {
      const o = oku(e);
      const s = bul(o.id);
      if (s && !s.bitti) dosyaAcIstegiGoster(s, o.istek, null);
    });
    arayuzAkisi.addEventListener("dosyaKaydet", (e) => {
      const o = oku(e);
      const s = bul(o.id);
      if (s && !s.bitti) dosyaKaydetIstegiGoster(s, o.istek);
    });
    arayuzAkisi.addEventListener("bitti", (e) => {
      const o = oku(e);
      const s = bul(o.id);
      if (!s) return;
      if (s.dosyaDiyalogKapat) {
        const k = s.dosyaDiyalogKapat;
        s.dosyaDiyalogKapat = null;
        k();
      }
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
      if (typeof g.webUI === "string" && g.webUI !== s.webUI) {
        s.webUI = g.webUI;
        s.webCerceve = null;
        s.webHazir = false;
        s.webKuyruk = [];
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
    for (const s of Object.values(A)) {
      if (!arayuzGosteriliyor(s)) {
        diyalogKapat(s);
        if (s.dosyaDiyalogKapat) {
          const k = s.dosyaDiyalogKapat;
          s.dosyaDiyalogKapat = null;
          k();
        }
      }
    }
    gorunurlukGuncelle();
  }

  function arayuzEklentisiCiz(e) {
    const s = arayuzDurumu(e.ad);
    D.arayuzAlani = el("div", { class: "eklenti-arayuzu" });
    bosalt(AND.gorunumAlani, D.arayuzAlani);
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
      if (s.oturum !== r.oturum || (r.webUI && r.webUI !== s.webUI)) {
        canliZamanlariTemizle(s);
        Object.assign(s, { oturum: r.oturum, ekran: null, onceki: null, surum: 0, bitti: false, kod: 0, hata: null, yazilan: {}, suzgecler: {}, bolunmus: {}, webUI: r.webUI || "", webCerceve: null, webHazir: false, webKuyruk: [] });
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

    if (!s.bitti && !s.vazgecildi && webGoster(s)) {
      if (s.webCerceve && s.webCerceve.parentNode === alan) {
        if (alan.firstChild) alan.replaceChild(ust, alan.firstChild);
        arayuzDiyalogu(s, e.diyalog);
        return;
      }
      s.webHazir = false;
      if (!s.webCerceve) {
        s.webCerceve = el("iframe", {
          class: "a-web-cerceve",
          sandbox: "allow-scripts",
          referrerpolicy: "no-referrer",
          src: s.webUI,
          title: baslik,
        });
      }
      bosalt(alan, ust, s.webCerceve);
      arayuzDiyalogu(s, e.diyalog);
      return;
    }
    // Web UI bu ekranda gizli: çerçeve alandan çıkar; dönünce yeniden yüklenir
    // ve eski bekleyen iletiler yeni oturuma sızmasın diye kuyruk temizlenir.
    if (s.webCerceve) { s.webHazir = false; s.webKuyruk = []; }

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
    const oncekiMesaj = alan.querySelectorAll(".a-mesaj").length;
    bosalt(alan, ust, e.mesgul && !s.bitti ? hareket.esZaman(el("div", { class: "a-mesgul", role: "progressbar" }), 1000) : null, govde,
      e.durum && !s.bitti ? el("div", { class: "a-durum" }, e.durum) : null);
    durumuGeriYukle(alan, durum);
    ekranHareketleri(s, alan, govde, oncekiMesaj);
    arayuzDiyalogu(s, s.bitti ? null : e.diyalog);
    const odak = !document.activeElement || document.activeElement === document.body ? alan.querySelector("[data-odak]") : null;
    if (odak) odak.focus();
  }

  // ekranHareketleri: eklenti ekranı her güncellemede yeniden kurulur; yalnızca
  // gezinme, seçim ve yeni gelen mesaj hareketle gösterilir.
  function ekranHareketleri(s, alan, govde, oncekiMesaj) {
    for (const l of alan.querySelectorAll(".a-liste[data-anahtar]")) {
      hareket.isaret("liste:" + s.ad + ":" + l.getAttribute("data-anahtar"), l, ".a-oge.etkin");
    }
    for (const k of alan.querySelectorAll(".a-sekmeler")) {
      hareket.isaret("sekme:" + s.ad + ":" + k.getAttribute("data-kaydir"), k, ".sekme.etkin", true);
    }
    const e = s.ekran;
    const bol = alan.querySelector(".a-bolunmus");
    const yer = {
      derinlik: (e && e.yol && e.yol.length) || 0,
      menu: (s.menu || []).findIndex((m) => m.id === s.menuSecili),
      ayrinti: !!bol && !bol.matches(".sag-bos, .mobil-liste"),
    };
    const onceki = s.cizilenYer;
    s.cizilenYer = e ? yer : null;
    if (!onceki || !e) return;
    if (yer.menu !== onceki.menu) hareket.belir(govde, { y: Math.sign(yer.menu - onceki.menu) * 12 });
    else if (yer.derinlik !== onceki.derinlik) hareket.belir(govde, { x: Math.sign(yer.derinlik - onceki.derinlik) * 18 });
    else if (bol && hareket.telefonMu() && yer.ayrinti !== onceki.ayrinti) {
      hareket.belir(bol.querySelector(yer.ayrinti ? ".a-sag" : ".a-sol"), { x: yer.ayrinti ? 26 : -26 });
    } else {
      const mesajlar = [...alan.querySelectorAll(".a-mesaj")];
      const yeni = mesajlar.length - oncekiMesaj;
      if (oncekiMesaj && yeni > 0 && yeni <= 3) for (const m of mesajlar.slice(-yeni)) hareket.belir(m, { y: 10 });
    }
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
        else hareket.esZaman(cubuk, 1000);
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
    let suzgec = hamSuzgec.trim().toLocaleLowerCase(AND.DIL);
    const satirlar = el("div", { class: "a-liste", role: "listbox", tabindex: "0", "aria-activedescendant": undefined, "data-anahtar": anahtar,
      on: { keydown: (ev) => listeTusu(ev, s, o, satirlar) } });
    const ciz = () => {
      const g = ogeler.filter((x) => !suzgec || (x.baslik + " " + (x.alt || "")).toLocaleLowerCase(AND.DIL).includes(suzgec));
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
      on: { input: (ev) => { hamSuzgec = ev.target.value; s.suzgecler[anahtar] = hamSuzgec; suzgec = hamSuzgec.trim().toLocaleLowerCase(AND.DIL); ciz(); } } }) : null;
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
    hareket.pencereKapat(s.diyalog.perde);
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
    const yaziyor = ev.target && ((ev.target.matches && ev.target.matches("input, textarea, select")) || ev.target.isContentEditable);
    if (!kendiDiyalogu && !webGoster(s) && (ad === "escape" || ad === "alt+left") && !yaziyor) {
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
        if (s.oturum !== x.id && (!s.oturum || s.bitti)) Object.assign(s, { oturum: x.id, bitti: x.bitti, kod: x.kod, ekran: null, onceki: null, surum: 0, hata: null, yazilan: {}, webUI: x.webUI || "", webCerceve: null, webHazir: false, webKuyruk: [] });
        if (s.oturum === x.id) {
          s.menu = x.menu || [];
          if (x.webUI && x.webUI !== s.webUI) { s.webUI = x.webUI; s.webCerceve = null; s.webHazir = false; s.webKuyruk = []; }
        }
        if (!x.bitti) { arayuzAkisiniAc(); arayuzEkraniCek(s); }
      } else {
        const s = terminalDurumu(x.ad);
        if (s.oturum !== x.id && (!s.oturum || s.bitti)) Object.assign(s, { oturum: x.id, bitti: x.bitti, kod: x.kod, ofs: 0 });
        if (!x.bitti) terminalAkisiniAc();
      }
    }
    if (r.oturumlar.length) gezinmeCiz();
  }

  Object.assign(AND.fn, {
    eklentilerSekmesi, eklentiPaketDiyalogu, eklentiBilgisi, calisiyor,
    terminalTemalariniGuncelle, webUITemalariniGuncelle, vitriniYenile, eklentiGoster, resmiKurulumOlayi,
    eklentiMenusuAc, eklentiMenusu, eklentiCiz, arayuzuAt, eklentiCalisiyor,
    arayuzGorunumDegisti, arayuzCiz, arayuzTusu, oturumlariYukle,
  });
})();
