# AND ile Giriş — örnek site

En küçük çalışan örnek: giriş sayfası, "AND ile kaydol" düğmesi ve hesap sayfası. Bağımlılık yok.

```sh
git clone https://github.com/AND-community/AND.git
cd AND
node giris/ornek/sunucu.js        # http://localhost:3000
```

Bilgisayarında AND açıkken <http://localhost:3000> adresine git ve düğmeye bas. Örnek `http://localhost`
üzerinde çalıştığı için AND'da **Ayarlar › Web siteleriyle giriş › Geliştirici kipi** açık olmalı; gerçek
bir sitede köken `https://` olur ve buna gerek kalmaz.

- `sunucu.js` — Node.js'in `http` modülüyle site; `giris/node/and-giris.js`'i kullanır.
- Hazır oturum — `girisYapildi` verilmediği için kütüphane ziyaretçiyi kendisi oturumda tutar; hesap sayfası
  `giris.kullanici(req)` ile kim olduğunu öğrenir, çıkış formu `/and-giris/cikis`'e gider.
- `sayfalar/` — giriş ve hesap sayfaları.

Kendi sitene eklemek için: [`giris/README.tr.md`](../README.tr.md).
