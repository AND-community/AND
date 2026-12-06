# Bilgisayardan bağla, hesap güvenliği ve telefon sekmesi — uygulama planı

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Kurtarma koduyla geri yüklemede ad sorulmasın (ağdan öğrenilsin); yeni cihaz hesabı aynı ağdaki
cihazdan adı ve (seçime göre) şifresiyle alsın; Ayarlar › Hesap'ta bağlı cihazlar ve şifre değiştirme;
deneme bekletmesi ve güçlü şifre kuralı; Web siteleriyle giriş sekmesi telefonda rahat.

**Architecture:** Yeni `internal/hesap` (şifre kuralı, bekletme, şifre değiştirme, kimlik özeti, ad
öğrenme, cihaz listesi) ve `internal/esle` (yerel ağ bağlama protokolü) paketleri; `internal/masaustu`
bunları uçlar ve ekranlarla sunar (masaüstü + telefon aynı arayüz); terminal arayüzü bekletme, kural,
adsız geri yükleme ve şifre değiştirmeyi alır.

**Tech Stack:** Go 1.26 (crypto/ecdh, crypto/hkdf, AES-GCM), JS/CSS (uygulama.js/css), bubbletea (TUI).

**Spec:** docs/superpowers/specs/2026-12-06-cihaz-bagla-design.md

## Global Constraints

- Her kullanıcı dizesi dil.T/dil.F'den geçer; tui.json'da en/de/es/fr/ru (dil.TestKapsam). JS dizeleri
  `t()/tf()/tb()`; `internal/masaustu/metinler.go` üretilir (TestArayuzMetinleri).
- Var olan şifreyle açmak değişmez; kurallar yalnızca yeni belirlenen şifrelere.
- Kimlik dosyası biçimi değişmez (eski sürümler açabilmeli).
- Ağ protokolleri (libp2p, escihaz, webgiris) değişmez; `and-esle-v1` yeni ve ayrı.
- Öbür oturumun kaydedilmemiş dosyalarındaki bölgelere dokunulmaz: api.go 339–382, cekirdek.go
  olaylariIlet, uygulama.js 1260–1670 ve 3871–3975, uygulama.css ~1588, mobile.go ~460, forum/forum.go.
  Yeni kod yeni dosyalarda; rota kaydı api.go `rotalar()` içinde (30–100).
- `go vet ./...`, `go test -count=1 ./...` yeşil; gofmt (CR ayıklanarak) temiz; README.md + README.tr.md birlikte.

## Review Focus

- Bağlama oturumu kapandıktan / süresi dolduktan sonra UDP ve TCP dinlemesi gerçekten kapanmalı.
- Ortadaki saldırgan (iki ayrı anahtar) iki tarafta farklı kod üretmeli; ret sonrası dosya gönderilmemeli.
- Bekletme yeniden başlatmada sıfırlanmamalı; doğru şifre sıfırlamalı; bozuk sayaç dosyası kilitlememeli.
- Adsız geri yüklenen kimlikte "anonymous" ad olarak öğrenilmemeli; ad aynı anda okunup yazılırken yarış olmamalı.
- Şifre değiştirmede dosya yarıda kalırsa eski dosya sağlam kalmalı.

---

### Task 1: `internal/hesap` — şifre kuralı, bekletme, şifre değiştirme, özet, cihazlar

**Files:** Create `internal/hesap/{sifre.go,bekletme.go,ozet.go,cihaz.go,yaygin.txt,*_test.go}`;
Modify `internal/crypto/{identity.go,storage.go}` (ad için kilit; `DecryptIdentity(blob, sifre)`),
`internal/tui/{login.go,geri_yukle.go,paylasilan.go}` (güç ve özet hesap'a yönlenir).

**Interfaces (Produces):**
- `hesap.Guc(s string) (int, string)` (tui.sifreGucu'nun yerine; tui çağırır).
- `hesap.YeniSifreDenetle(sifre, tekrar, ad string) error` — boş, <8, eşleşmiyor, güç<2, yaygın
  (liste + kurallar: tek karakter tekrarı, ardışık rakam/harf, klavye dizisi), adı içeriyor.
- `hesap.Bekletme`: `YeniBekletme(dir string) *Bekletme`, `Kalan() time.Duration`, `Hata()`, `Sifirla()`;
  dosya `giris_denemeleri.json`; 1–3 hata 0, 4. 30 sn, sonra ikiye katlanır, en çok 15 dk.
- `hesap.SifreDegistir(dosya, eski, yeni string) (*stdcrypto.Identity, error)` (eski yanlışsa
  `stdcrypto.ErrWrongPassphrase`).
- `hesap.OzetYaz(dir, id)`, `hesap.Karsilastir(dir, id) (durum, ad string)`, `hesap.OzetAdi(dir, id) string`.
- `hesap.Cihaz{ID, Ad string; Zaman time.Time; Yon string /* "buradan" | "buraya" */}`,
  `CihazlarOku(dir) []Cihaz`, `CihazEkle(dir, Cihaz) error`, `CihazSil(dir, id) error`, `CihazAdi() string`.
- `hesap.AdAdayi{Ad string; Zaman time.Time}`, `hesap.AdOgren(ctx, dir, id, adaylar func() []AdAdayi, aralik) string`.
- `stdcrypto.DecryptIdentity(blob []byte, sifre string) (*Identity, error)`.

- [ ] Testler: kural tabloları (12345678, qwerty123, aaaaaaaa, adı içeren, "Umut1234!" geçer…); bekletme
  süreleri, kalıcılık (yeni nesne aynı kalanı görür), sıfırlama, bozuk dosya; SifreDegistir (eski
  yanlış → dosya değişmez; doğru → yeni şifreyle açılır, eskisiyle açılmaz); özet; cihaz listesi;
  AdOgren ("anonymous"/boş atlanır, en yeni seçilir, id'ye ve özete yazılır, ctx bitince döner);
  `go test -race` uygun değil (C derleyici yok) → ad kilidi için eşzamanlı Name/SetName testi.
- [ ] Kırmızı → uygula → yeşil; tui testleri yeşil kalır.

### Task 2: `internal/esle` — yerel ağ bağlama protokolü

**Files:** Create `internal/esle/{esle.go,kanal.go,kesif.go,esle_test.go}`.

**Interfaces (Produces):**
- `esle.KesifPortu = 41740`; `SunucuAyar{CihazAdi string; Paket func() (Paket, error); UDPPort int /* 0: KesifPortu, <0: kapalı */; Sure time.Duration}`.
- `esle.Baslat(ctx, SunucuAyar) (*Sunucu, error)`; `(*Sunucu).Istekler() <-chan Istek` (`Istek{ID, CihazAdi, Kod string}`),
  `Karar(id string, onay bool) error`, `Sonuclar() <-chan Sonuc` (`Sonuc{CihazAdi string; Hata error}`),
  `Port() int`, `Adresler() []string`, `Kapat()`.
- `esle.Paket{Kimlik []byte; Ad, KisaKimlik, Gonderen string}`.
- `esle.Ara(ctx, yayinlar []string, port int, sure time.Duration) []Bulunan` (`Bulunan{Ad, Adres string}`).
- `esle.Baglan(ctx, adres, cihazAdi string) (*Baglanti, error)`; `(*Baglanti).Kod string`,
  `Bekle(ctx) (Paket, error)` (ret → `ErrReddedildi`), `Tamam() error`, `Kapat()`.

- [ ] Testler (loopback): uçtan uca (kod iki tarafta aynı, paket gelir, Tamam → Sonuc); ret → ErrReddedildi
  ve paket gönderilmez; ortadaki vekil iki ayrı anahtarla → kodlar farklı; oturum süresi dolunca port
  kapanır; Kapat sonrası bağlantı reddedilir; aynı anda ikinci istek reddedilir; 3 bağlantı sınırı;
  64 KiB üstü çerçeve reddedilir; keşif (UDP, 127.0.0.1'e tek noktaya) bulur, oturum yokken bulmaz.

### Task 3: masaüstü/telefon çekirdeği — uçlar

**Files:** Create `internal/masaustu/{hesap.go,esle.go,hesap_test.go,esle_test.go}`; Modify `api.go`
(yalnızca `rotalar()`), `giris.go`, `geri_yukle.go`, `masaustu.go` (Calistir'e ad öğrenme;
`YayinAdresleriAyarla`), `internal/webgiris/baglanti.go` (localhost hata metni), `mobile/mobile.go`
(Baslat'ta yayın adresleri), `internal/forum/kendi.go` (yeni: `(*Forum) KendiAdlari(yazarHex) []hesap.AdAdayi`
yerine forum'a özgü `[]AdZaman`; masaustu çevirir).

**Interfaces:** Consumes Task 1–2. Produces uçlar:
- `GET /api/hesap` → `{ad, kimlik, cihazlar:[{id,ad,zaman,yon}]}`; `POST /api/hesap/sifre {eski,yeni,tekrar}`;
  `POST /api/hesap/cihaz-sil {id}`.
- `POST /api/cihaz-ekle {sifre}` → `{adresler}`; olay `cihaz-ekle` `{tur:"istek",id,cihaz,kod}` /
  `{tur:"bitti",cihaz}` / `{tur:"hata",metin}`; `POST /api/cihaz-ekle/karar {id,onay}`; `POST /api/cihaz-ekle/kapat`.
- Giriş: aşama `esle`; `POST /api/esle {geri}`; `POST /api/esle/ara` → `{bulunanlar}`; `POST /api/esle/baglan {adres}` → `{kod}`;
  `GET /api/esle/durum` → `{durum:"bekliyor"|"geldi"|"red"|"hata", ad, kimlik, gonderen, metin}`;
  `POST /api/esle/kaydet {sifre, ayri, yeni, tekrar}` → aşama `basliyor`.
- Bekletme: `girisAc`, `profilKurtarmaKodu`, `hesap/sifre`, `cihaz-ekle`, `esle/kaydet` → 429 `{hata, bekle}`.
- Kural: `kayitOl`, `geriYukle`, `hesap/sifre`, `esle/kaydet` (ayri).
- `geriYukle` ad istemez (özet adı ya da boş); `girisAc` adsız kimlikte özet adını sessizce yazar.
- Bağlanınca bilgisayarda bildirim "Yeni cihaz bağlandı" / "%s hesabına bağlandı"; iki tarafta `cihazlar.json`.

- [ ] Testler: iki `yeniUygulama` loopback'te (UDP kapalı, elle adres) uçtan uca bağlanır — "aynı şifre" ve
  "ayrı şifre" yolları, ad gelir, cihaz listeleri dolar, bildirim eklenir; yanlış şifre → 401 ve bekletme;
  ret → durum "red"; şifre değiştirme; adsız geri yükleme + sonraki açılışta özet adı; ad öğrenme forumdan;
  localhost hata metni. Var olan masaustu/mobile testleri yeşil kalır (ad alanı beklenen testler güncellenir).

### Task 4: Arayüz (uygulama.js / uygulama.css)

**Files:** Modify `internal/masaustu/web/uygulama.js` (öbür oturumun bölgeleri dışında), `uygulama.css`,
`internal/masaustu/metinler.go` (üretilir), `dil/ceviriler/tui.json`.

- [ ] Açılış (kimlik yok): "Bilgisayarımdaki hesapla gir" (birincil), "Yeni kimlik oluştur", "Kurtarma koduyla
  geri yükle"; kilit ekranında "Başka bir cihazdaki hesabı bu cihaza al".
- [ ] Bağlama ekranları: arama listesi + elle adres → kod → bekleme → şifre + seçenek (Aynı şifreyi kullan /
  Bu cihaz için yeni şifre) → AND açılır.
- [ ] Geri yükleme formu: ad alanı yok; şifre notu "bilgisayardakiyle aynı da olabilir".
- [ ] Ayarlar › Hesap sekmesi: ad + kısa kimlik, Cihazlar (liste, "Cihaz ekle" penceresi: şifre → bekle →
  istek kodu + Onayla/Reddet → bitti), Şifre değiştir; 429'da geri sayım.
- [ ] Web siteleriyle giriş: dar ekranda alt alta/tam genişlik, inputmode/autocapitalize/enterkeyhint,
  "adres · KOD" yapıştırınca bölünür, cihazdan bağımsız metinler.
- [ ] `node --check`; metinler.go yeniden üretilir; çeviriler; önizlemede telefon boyutunda ekran görüntüleri.

### Task 5: Terminal arayüzü

**Files:** Modify `internal/tui/{login.go,geri_yukle.go,app.go}`, Create `internal/tui/hesap.go`; `cmd/and/main.go` (ad öğrenme).

- [ ] Kilit açmada bekletme (kalan süre mesajı); kayıt ve geri yüklemede yeni şifre kuralı; geri yükleme
  formunda ad yok; adsız kimlikte özet adı; Ayarlar'da sona "Hesap" sekmesi (ad, kimlik, cihazlar, şifre
  değiştir formu). Testler: tui login/geri yükleme testleri güncellenir + yeni testler.

### Task 6: Belgeler, doğrulama, birleştirme, yayın

- [ ] README.md + README.tr.md: Bilgisayardan bağla, Hesap sekmesi, bekletme, güçlü şifre; terminalde bağlama yok.
- [ ] `go vet ./...`, `GOOS=android GOARCH=arm64 go vet ./mobile`, `go test -count=1 ./...`, gofmt, `node --check`.
- [ ] Ana dala birleştir (öbür oturumun işi korunarak), `git push origin main`, CI + APK izle.
