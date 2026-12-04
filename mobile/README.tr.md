# AND Mobil (Android & iOS)

`mobile` paketi, AND'ın saf Go çekirdeğini (`go-libp2p`, `modernc.org/sqlite`, forum, genel sohbet, özel mesajlar, bildirim merkezi, gömülü eklentiler ve yerel mobil arayüz sunucusu) **`gomobile bind`** ile doğrudan Android ve iOS uygulamalarına gömer.

## Mimari

- **Tek süreç, alt süreç yok:** Mobil işletim sistemleri eklenti çalıştırılabilir dosyalarını (`and-plugin-*`) başlatmaya izin vermez. Bu yüzden yerleşik eklentiler (**Forum** ve **Özel Chat**) `arayuz.CalistirBoru` + bellek içi `io.Pipe` üzerinden aynı sürecin içinde çalışır.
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

Oluşan `mobile/android/app/libs/andmobile.aar` dosyasından sonra `mobile/android` klasörünü Android Studio ile açıp **Build → Build APK(s)** yapabilir ya da Gradle ile derleyebilirsiniz:

```sh
cd mobile/android
gradle assembleDebug
```

## iOS `.xcframework` Derleme (macOS + Xcode)

```sh
gomobile bind -target=ios -o mobile/ios/AndMobile.xcframework ./mobile
```

SwiftUI / UIKit tarafında `MobileBaslat(veriDizini, bildirimDinleyici, durumDinleyici)` çağrılıp dönen `dugum.acilisAdresi()` bir `WKWebView` içinde açılır.
