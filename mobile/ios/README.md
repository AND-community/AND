# AND iOS Uygulaması (Xcode İskeleti)

Bu klasör, Go çekirdeğini (`mobile/`) `AndMobile.xcframework` olarak sarıp
`WKWebView` içinde çalıştıran SwiftUI iOS iskeletini içerir.

> Not: Apple platform SDK lisansı ve kod imzalama gereği `.ipa` derlemesi
> macOS üzerinde Xcode ile yapılır.

## 1. XCFramework Derleme (macOS)

```bash
go install golang.org/x/mobile/cmd/gomobile@latest
gomobile init
./mobile/build_ios.sh
```

Bu komut `mobile/ios/Frameworks/AndMobile.xcframework` paketini üretir.

## 2. Xcode Projesi Kurulumu

1. Xcode → **File › New › Project… › iOS › App** seçin:
   - **Product Name:** `AND`
   - **Interface:** `SwiftUI`, **Language:** `Swift`
   - **Minimum Deployments:** `iOS 15.0+`
2. Oluşan projedeki varsayılan Swift ve `Info.plist` dosyalarını bu klasördeki
   `AndApp/AndApp.swift`, `AndApp/ContentView.swift` ve `AndApp/Info.plist`
   dosyalarıyla değiştirin.
3. **Target › General › Frameworks, Libraries, and Embedded Content** bölümüne
   `Frameworks/AndMobile.xcframework` dosyasını ekleyin ve **Embed & Sign**
   seçin.
4. **Signing & Capabilities** altında kendi Apple Developer Team kimliğinizi
   seçin ve **Background Modes / Push** gerekmiyorsa yerel bildirim iznini
   uygulamanın ilk açılışında verin.

## Özellikler

- `Info.plist`: `127.0.0.1` yerel ağ izni (App Transport Security), `and://`
  giriş bağlantısı ve `.and` eklenti paketi dosya ilişkilendirmesi.
- `AndApp.swift`: `and://` bağlantıları ve `.and` dosyaları için `.onOpenURL`
  yönlendirmesi (`GirisBaglantisi`, `EklentiPaketiAc`), kapanışta `Kapat()`.
- `ContentView.swift`: `NWPathMonitor` ile ağ değişimi (`AgDegisti()`),
  `UNUserNotificationCenter` ile yerel bildirimler ve tam ekran `WKWebView`.
