# Katkı Rehberi

> **English:** a shorter guide in English is in the
> [organization's contributing guide](https://github.com/AND-community/.github/blob/main/CONTRIBUTING.md).
> Issues and pull requests in English are welcome.

AND projesine katkıda bulunmak istediğin için teşekkürler.  
Bu belge; hata bildirme, özellik önerme ve kod katkısı süreçlerini açıklar.

---

## İçindekiler

- [Davranış Kuralları](#davranış-kuralları)
- [Başlamadan Önce](#başlamadan-önce)
- [Hata Bildirme](#hata-bildirme)
- [Özellik Önerme](#özellik-önerme)
- [Geliştirme Ortamı](#geliştirme-ortamı)
- [Kod Standartları](#kod-standartları)
- [Pull Request Süreci](#pull-request-süreci)
- [Eklenti Katkısı](#eklenti-katkısı)
- [Lisans ve Bağımlılıklar](#lisans-ve-bağımlılıklar)
- [Commit Mesajları](#commit-mesajları)

---

## Davranış Kuralları

Bu proje [Davranış Kuralları](CODE_OF_CONDUCT.md) kapsamındadır.  
Katkıda bulunarak bu kurallara uymayı kabul etmiş sayılırsın.

---

## Başlamadan Önce

- Aynı konuda açılmış bir issue veya PR var mı kontrol et.
- Büyük değişiklikler için kod yazmadan önce bir issue aç ve tartış.
- Güvenlik açıkları için [SECURITY.md](SECURITY.md) yönergelerini izle; herkese açık issue açma.

---

## Hata Bildirme

Hata bildirirken şunları belirt:

1. **AND versiyonu** — `./and --version` çıktısı veya derleme tarihi
2. **İşletim sistemi ve mimarisi** — örn. Windows 11 amd64, Ubuntu 24.04 arm64
3. **Hatayı yeniden oluşturma adımları** — sırasıyla ve net biçimde
4. **Beklenen davranış** — ne olması gerekiyordu
5. **Gerçekleşen davranış** — ne oldu; varsa hata mesajı veya panic çıktısı
6. **Standart hata çıktısı** — `./and` başlatılırken `stderr`'de görünen mesajlar

Kimlik bilgilerini (`identity.dat`, kurtarma kodu, `founder.key`) **asla** paylaşma.

---

## Özellik Önerme

Yeni özellik önermeden önce:

- AND'ın P2P ve sunucusuz yapısıyla uyumlu mu değerlendir.
- Önerinin mevcut güvenlik modelini (Ed25519 imzalama, ban sistemi) zayıflatıp zayıflatmadığını düşün.
- Bir issue aç; motivasyonu, önerilen arayüzü ve alternatifler varsa açıkla.

Küçük iyileştirmeler (hata düzeltme, dokümantasyon) için doğrudan PR açılabilir.

---

## Geliştirme Ortamı

### Gereksinimler

- Go 1.26.4 veya üzeri (Go 1.21 ve sonrası, `go.mod`'daki araç zinciri sürümünü gerekirse kendisi indirir)
- Git

### Kurulum

```bash
git clone https://github.com/AND-community/AND.git
cd AND
go mod download
go build ./...
go test ./...
```

### Derleme

```bash
# Tüm paketleri derle (ana binary + eklentiler)
go build ./...

# Çalıştırılabilir binary'leri oluştur
go build -o and          ./cmd/and
go build -o andmod       ./cmd/andmod

# Eklentiler kendi klasörlerine, plugin.json'ın yanına derlenir
go build -o Eklentiler/admin/and-plugin-admin          ./Eklentiler/admin
go build -o Eklentiler/ozel_chat/and-plugin-ozel_chat  ./Eklentiler/ozel_chat
go build -o Eklentiler/gazetez/and-plugin-gazetez      ./Eklentiler/gazetez
```

DeltaX ayrı bir depodur; nasıl kurulacağı README'nin
[Kaynaktan derleme](README.tr.md#kaynaktan-derleme) bölümünde.

### Test

```bash
# Tüm testleri çalıştır
go test ./...

# Belirli bir paketi test et
go test ./pluginapi/...
go test ./internal/dmmgr/...
go test ./internal/pluginmgr/...

# Statik analiz
go vet ./...
```

### Proje yapısı

```
cmd/
  and/              — ana uygulama
  andmod/           — moderasyon CLI

Eklentiler/
  admin/            — yönetici paneli binary'si
  forum/            — forum (kategoriler, konular, yanıtlar, yeni konu; eskiden konu_ac)
  ozel_chat/        — özel mesaj + dosya aktarımı binary'si
  ornek/            — yeni eklenti geliştirme şablonu

internal/
  crypto/           — BIP-39, Ed25519, kimlik depolama
  network/          — libp2p, GossipSub, DHT
  forum/            — konu yönetimi, imza, TTL, tombstone senkronu
  chatlog/          — genel P2P sohbet kanalı
  moderation/       — sertifika, esnek süreli ban/unban, denetim geçmişi, ConnectionGater
  profile/          — kullanıcı profili, rol rozetleri
  storage/          — SQLite WAL
  pluginapi/        — eklenti HTTP IPC sunucusu + istemci
  pluginmgr/        — binary keşif ve başlatma
  pluginui/         — uzak/eklenti içeriği için ANSI temizliği
  dmmgr/            — DM akış yönetimi
  filemgr/          — parçalı dosya aktarımı
  githubverify/     — GitHub OAuth Device Flow doğrulaması
  tui/              — Bubbletea TUI (forum, sohbet, moderasyon paneli, ayarlar)
  updater/          — otomatik güncelleme
```

Genel bağımlılık kuralları:

- `internal/` paketleri yalnızca `cmd/` ve diğer `internal/` paketleri tarafından kullanılır.
- `pluginapi` paketi eklenti binary'leri tarafından da (`Eklentiler/*`) kullanılır.
- Döngüsel bağımlılık yasaktır.

---

## Kod Standartları

### Biçimlendirme

- `gofmt` veya `goimports` ile biçimlendir; CI bunu zorunlu kılar.
- `go vet` sıfır uyarı vermelidir.

### Yorum

- Yorum yalnızca **neden** sorusuna cevap veriyorsa yaz; **ne** yapıldığını iyi isimlendirilmiş kod zaten anlatır.
- Hata mesajları küçük harfle başlar, noktalama işareti ile bitmez.

### Güvenlik

- Kullanıcıdan gelen tüm veriler sisteme girmeden doğrulanmalıdır.
- İmza doğrulamasını hiçbir yerde atlama.
- Yeni kriptografik ilkel kullanmadan önce mevcut Ed25519 altyapısının yeterli olup olmadığını değerlendir.
- Hata durumlarını sessizce yutma; döndür veya logla.

### Eşzamanlılık

- Paylaşılan state'e her erişimde uygun mutex kullan.
- Her goroutine'nin nasıl kapandığı net olmalı; goroutine sızıntısı yaratma.
- Context iptalini dinleyen select bloğu ekle.

### Test

- Yeni fonksiyonlar için birim testi yaz.
- Tablo tabanlı testleri (`table-driven tests`) tercih et.
- Test isimleri `Test<FonksiyonAdı>_<senaryo>` biçiminde olmalı.
- Geçici dosyalar için `t.TempDir()` kullan.
- Ağ veya libp2p bağımlılığı gerektiren testler için gerçek düğüm yerine mock backend kullan.

---

## Pull Request Süreci

### 1. Fork yap ve branch oluştur

```bash
git checkout -b ozellik/kisa-aciklama
```

Branch adları:

| Önek | Kullanım |
|------|----------|
| `ozellik/` | Yeni özellik |
| `duzelt/` | Hata düzeltme |
| `refactor/` | Yeniden yapılandırma |
| `dokuman/` | Yalnızca belge değişikliği |
| `guvenlik/` | Güvenlik düzeltmesi |

### 2. Değişikliklerini yap

- Kod standartlarına uy.
- İlgili testleri ekle veya güncelle.
- `go build ./...` ve `go test ./...` başarıyla geçmeli.
- Eklenti değişikliği içeriyorsa ilgili `README.md`'yi güncelle.

### 3. PR aç

- Başlık kısa ve açıklayıcı olsun (70 karakter altı).
- Açıklamada: ne değişti, neden değişti, nasıl test edildi.
- İlgili issue varsa `Closes #123` ile bağla.

### 4. İnceleme süreci

- En az bir onay gerekir.
- İstenen değişiklikleri yap; tartışmalı noktalarda gerekçeni açıkla.
- CI geçmelidir.

### 5. Merge

Squash merge tercih edilir; temiz commit geçmişi tutulur.

---

## Eklenti Katkısı

### Yeni bir eklenti eklemek

Yeni bir eklentinin AND deposunda olması gerekmez: `and eklenti yeni <ad>` kendi Go modülünde, herkese
açık SDK'yla derlenen bir proje kurar; kendi deponda yayımlayıp `and eklenti kur` ile dağıtabilirsin.
Rehber: [EKLENTILER.md](EKLENTILER.md) (English: [PLUGINS.md](PLUGINS.md)).

AND'la birlikte gelecek bir eklenti öneriyorsan:

1. `Eklentiler/<ad>/` altında `plugin.json`, `main.go`, `ceviri.json` ve testlerle başla (iskelet
   `and eklenti yeni <ad> Eklentiler/<ad>` ile kurulabilir; `go.mod`'u sil, eklenti AND'ın modülüne katılır).
2. Program adı `and-plugin-<ad>[.exe]` olmalı ve `plugin.json`'ın yanına derlenmeli.
3. Yalnızca kullandığın izinleri iste; ağdan gelen metni `pluginui.Safe`'ten geçir.
4. `Eklentiler/<ad>/README.md` yaz ve eklentiyi `.github/workflows/release.yml`'deki listeye ekle.

### Herkese açık SDK

`pluginapi`, `pluginapi/pluginapitest`, `ui`, `pluginui`, `dil` ve `protokol` AND deposunun dışındaki
eklentiler tarafından içe aktarılır. Bu paketlerdeki dışa açık adları kaldırma ya da anlamını değiştirme;
yalnızca ekle. Eklenti API'sine uç nokta ya da izin eklersen `pluginapi.APIVersion`'ı artır ve
`EKLENTILER.md` ile `PLUGINS.md`'yi güncelle.

### Mevcut eklentileri değiştirmek

- `Eklentiler/admin/`, `Eklentiler/forum/`, `Eklentiler/ozel_chat/` içindeki `main.go` dosyalarını düzenle.
- Manifest'teki `version` alanını semantik versiyonlama ile güncelle.
- İlgili `Eklentiler/<isim>/README.md`'yi güncelle.

---

## Lisans ve Bağımlılıklar

- AND, [GNU AGPL-3.0](LICENSE) ile lisanslıdır. Bir katkı gönderdiğinde katkını aynı lisansla
  sunmuş sayılırsın.
- Başkasına ait kod kopyalayacaksan lisansının AGPL-3.0 ile uyumlu olduğundan emin ol ve
  kaynağını belirt.
- Yeni bir Go bağımlılığı eklediğinde ya da bir bağımlılığın sürümünü değiştirdiğinde lisans
  bildirimlerini yeniden üret ve üretilen dosyaları değişikliğinle birlikte gönder:

  ```bash
  go generate ./internal/lisans
  ```

  `internal/lisans` testleri bildirimin `go.mod` ile aynı modülleri ve sürümleri taşıdığını, her
  bağımlılığın lisansının AGPL-3.0 ile birlikte dağıtılabilir olduğunu (MIT, BSD, Apache-2.0, ISC,
  MPL-2.0 …) denetler; CI üretilen dosyaların güncel olduğunu ayrıca doğrular. Üretici lisansını
  tanıyamadığı bir bağımlılıkta durur: o bağımlılığın lisansını elle doğrulayıp
  `internal/lisans/uret`'teki `elleDogrulanan` tablosuna ekle ya da başka bir bağımlılık seç.
- [GIZLILIK.md](GIZLILIK.md) ya da [KULLANIM_KOSULLARI.md](KULLANIM_KOSULLARI.md)'de kullanıcıyı
  etkileyen bir değişiklik yaparsan belgedeki sürüm numarasını ve `internal/tui/hakkinda.go`'daki
  `kurallarSurumu`'nu birlikte artır; uygulamadaki özetleri de (`gizlilikMaddeleri`,
  `kuralMaddeleri`) güncelle.

---

## Commit Mesajları

```
<tür>: <kısa özet> (70 karakter altı)

<isteğe bağlı gövde: neden, ne değişti, bağlam>
```

### Tür tablosu

| Tür | Ne zaman |
|-----|----------|
| `feat` | Yeni özellik |
| `fix` | Hata düzeltme |
| `refactor` | Davranış değiştirmeyen yeniden yapılandırma |
| `test` | Test ekle veya düzelt |
| `docs` | Yalnızca dokümantasyon |
| `chore` | Bağımlılık güncelleme, araç yapılandırması |
| `security` | Güvenlik düzeltmesi |

### Örnekler

```
feat: and-plugin-ozel-chat long-poll ile gelen DM desteği

fix: pluginmgr — and-plugin- öneki olmayan dosyaları atla

security: DM paketi 16 KB ile sınırlandırıldı

docs: eklenti geliştirme rehberi yeni binary sistemi için güncellendi
```

---

Katkın için şimdiden teşekkürler.
