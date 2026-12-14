# AND Mobil (Android & iOS)

`mobile` paketi, AND'ın saf Go çekirdeğini (`go-libp2p`, `modernc.org/sqlite`, yerleşik Forum, bildirim merkezi ve yerel mobil arayüz sunucusu) **`gomobile bind`** ile doğrudan Android ve iOS uygulamalarına gömer.

## Mimari

- **Tek süreç, yerleşik Forum:** Mobil işletim sistemleri dış eklenti çalıştırılabilir dosyalarını (`and-plugin-*`) başlatmaya izin vermez. Forum doğrudan çekirdeğe gömülü olarak gelir; ek eklentiler yalnızca kurulduğunda görünür.
- **Aynı süreçte resmi eklentiler:** admin, gazetez, ozel_chat ve site — DeltaX de, `Eklentiler/DeltaX`'e klonlanıp çekirdek `deltax` etiketiyle derlenince — uygulamanın kendi sürecinde çalışır (`io.Pipe` + `arayuz.Model`, bkz. `eklentiler.go`); Ayarlar › Eklentiler › Resmi eklentiler'den kurulunca görünür. Android'de `Baslat`, Go'nun ev ve geçici klasörlerini uygulamanın `files` klasörüne (`files/and_gecici`) çeker: eklentiler geçici dosyalarını gönderebilir, AND'ın veri klasörü yine gönderilemez.
- **Mobil duyarlı arayüz:** `internal/masaustu/web` arayüzü `720px` altında alt sekme çubuğu, açılır çekmece menü, güvenli alan (`safe-area-inset`) desteği ve Android geri tuşu köprüsüyle (`window.andGeri()`) çalışır.
- **Gerçek telefon bildirimleri:** Go tarafındaki `bildirim.Merkez`, `mobile.BildirimDinleyici` geri çağrısıyla Android `NotificationManager` / iOS `UNUserNotificationCenter`'a bağlanır.
- **Güvenlik:** Arayüz sunucusu yalnızca `127.0.0.1` üzerinde, tek kullanımlık açılış kodu ve `HttpOnly; SameSite=Strict` oturum çereziyle dinler; Android'de düz HTTP yalnızca `127.0.0.1` için açıktır (`network_security_config.xml`).

## Android APK Derleme

Gerekenler: **Go 1.26+**, **JDK 17+**, **Android SDK + NDK** (`ANDROID_HOME` ayarlı) ve `gomobile`.

```sh
go install golang.org/x/mobile/cmd/gomobile@latest
gomobile init
```

Windows PowerShell:

```powershell
.\mobile\build_android.ps1
```

Linux / macOS:

```sh
./mobile/build_android.sh
```

DeltaX `Eklentiler/DeltaX`'e klonluysa (`git clone https://github.com/AND-community/DeltaX.git Eklentiler/DeltaX`) betikler `-tags deltax` ekler ve uygulamaya DeltaX de girer.

Oluşan `mobile/android/app/libs/andmobile.aar` dosyasından sonra `mobile/android` klasörünü Android Studio ile açıp **Build → Build APK(s)** yapabilir ya da Gradle ile derleyebilirsiniz:

```sh
cd mobile/android
gradle assembleDebug
```

## iOS `.xcframework` Derleme (macOS + Xcode)

```sh
gomobile bind -target=ios -o mobile/ios/AndMobile.xcframework ./mobile
```

DeltaX'i katmak için (`Eklentiler/DeltaX`'e klonlu) `-tags deltax` ekleyin; `./mobile/build_ios.sh` bunu kendisi ekler.

SwiftUI / UIKit tarafında `MobileBaslat(veriDizini, bildirimDinleyici, durumDinleyici)` çağrılıp dönen `dugum.acilisAdresi()` bir `WKWebView` içinde açılır.
