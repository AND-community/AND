# Telefondaki AND'da AND ile Giriş — uygulama planı

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Android'deki AND, AND ile Giriş'i çalıştırsın: telefonun tarayıcısındaki girişleri (köprü + `and://`) ve başka cihazdaki girişleri (Kodla giriş) onaylasın.

**Architecture:** mobile paketi webgiris servisini masaüstündeki gibi kurar ve masaustu.Cekirdek'e verir; masaustu gömülü kipte (pencere yok) yerel köprü onaylarını bildirim merkezine ekler; Android manifest `and://giris`'i MainActivity'ye bağlar, MainActivity bağlantıyı Go'ya iletir ve karardan sonra tarayıcıya döner.

**Tech Stack:** Go (mobile, internal/masaustu), gomobile, Kotlin (Android), JS (uygulama.js).

**Spec:** docs/superpowers/specs/2026-12-06-mobil-and-ile-giris-design.md

## Global Constraints

- Her yeni kullanıcı dizesi dil.T/dil.F'den geçer ve dil/ceviriler/tui.json'da en/de/es/fr/ru karşılığı olur (dil.TestKapsam).
- Protokol ve site kütüphaneleri değişmez.
- `go vet ./...` ve `go test -count=1 ./...` yeşil; gofmt temiz.
- Kotlin yerelde derlenemez (Android SDK yok): CI'daki android.yml derler. Kotlin değişikliği küçük ve öbür oturumun değişikliklerinden (MainActivity'de pencere kenarları, arayuzuYukle) ayrı yerlerde.
- Belgeler: README.md + README.tr.md birlikte.

## Review Focus

- Köprü portları doluyken (başka bir süreç) mobil AND yine açılmalı; servis hatası Baslat'ı düşürmemeli.
- Kimlik açılmadan gelen `and://` bağlantısı kaybolmamalı (sıraya girer).
- Onay iptal edilince / süre dolunca bildirim merkezden silinmeli.
- Masaüstünde (pencere varken) bildirim eklenmemeli; davranış değişmemeli.
- `GirisBaglantisi` nil Dugum'da ya da servis yokken paniklememeli.

---

### Task 1: Gömülü kipte yerel köprü onayı için bildirim

**Files:** Modify `internal/masaustu/webgiris.go`; Test `internal/masaustu/webgiris_test.go`; Modify `dil/ceviriler/tui.json`.

**Interfaces:** Produces `(u *Uygulama) webGirisBildir(d *cekirdek, o webgiris.Onay)` ve `webGirisBildirimiSil(d *cekirdek, id string)`; bildirim Kaynak `bildirim.KaynakAND`, Hedef `"ayarlar/webgiris"`, Grup `"webgiris:"+o.ID`.

- [ ] Test `TestWebGiris_GomuluKipteBildirim`: Bildirim merkezli çekirdek, `webGirisIlet` çalışır, köprüye istek → merkezde Hedef `ayarlar/webgiris`, Grup `webgiris:<id>` bildirim; karar → bildirim yok.
- [ ] Test `TestWebGiris_BildirimYalnizcaGomuluVeYerel`: Kanal baglanti → bildirim yok; `u.pen` dolu → bildirim yok.
- [ ] Kırmızıyı gör; uygula (Onay'da pen yoksa bildir, İptal'de ve /api/webgiris/karar'da sil); dizeler "Giriş onayı", "%s AND ile giriş yapmak istiyor" + çeviriler; yeşil.

### Task 2: mobile paketinde servis

**Files:** Modify `mobile/mobile.go`; Test `mobile/mobile_test.go`.

**Interfaces:** Produces `func (d *Dugum) GirisBaglantisi(baglanti string)`; paket değişkeni `webGirisPortlari []int` (testler değiştirir; boşsa varsayılan portlar).

- [ ] Test `TestWebGirisKoprusuKimlikAcilmadan503`: `webGirisPortlari` boş bir porta; Baslat → köprüye POST → 503; Kapat → bağlantı reddedilir.
- [ ] Test `TestGirisBaglantisiGuvenli`: nil Dugum'da ve servis yokken panik yok.
- [ ] Uygula: Baslat'ta Yeni+Baslat (hata loglanır), Giris sonrası KimlikAyarla, Cekirdek.WebGiris, GirisBaglantisi → goroutine'de BaglantiAc.

### Task 3: Android ve arayüz

**Files:** Modify `mobile/android/app/src/main/AndroidManifest.xml`, `.../MainActivity.kt`, `.../AndService.kt`, `internal/masaustu/web/uygulama.js`.

- [ ] Manifest: MainActivity'ye VIEW/DEFAULT/BROWSABLE, scheme `and`, host `giris`.
- [ ] AndService: `fun girisBaglantisi(b: String) { dugum?.girisBaglantisi(b) }`.
- [ ] MainActivity: and:// intent'ini oku (onCreate, onNewIntent), servis bağlıysa hemen, değilse onServiceConnected'da ilet; `ayarlar/webgiris` hedefli bildirim ya da and:// → `girisIcinAcildi`; `AndKopru.girisTamam()` → bayrak varsa `moveTaskToBack(true)`.
- [ ] uygulama.js: karar gönderilince `AndKopru.girisTamam` varsa çağır. `node --check`.

### Task 4: Belgeler, doğrulama, birleştirme

- [ ] giris/README(.tr).md: gereksinimlerde Android'deki AND; AND README(.tr).md'de mobil bölümünde bir satır (varsa).
- [ ] `go vet ./...`, `go test -count=1 ./...`, gofmt, `GOOS=android go vet ./mobile`.
- [ ] Ana dala birleştir (öbür oturumun kaydedilmemiş işi korunarak), `git push origin main` (kullanıcı onayladı), android.yml'i izle.
