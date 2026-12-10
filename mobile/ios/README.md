# AND iOS Uygulaması (Xcode & Otomatik IPA)

Bu klasör, Go çekirdeğini (`mobile/`) `AndMobile.xcframework` olarak sarıp
`WKWebView` içinde çalıştıran SwiftUI iOS projesini (`project.yml` + `AndApp/`)
içerir.

GitHub Actions (`.github/workflows/ios.yml`), `macos-latest` üzerinde XcodeGen +
`xcodebuild` kullanarak her sürümde imzasız **`AND-ios-unsigned.ipa`** paketini
otomatik üretir (AltStore, SideStore, Sideloadly veya kendi Apple geliştirici
hesabınızla imzalayarak yüklenebilir).

## Yerel Derleme (macOS + Xcode)

```bash
brew install xcodegen
go install golang.org/x/mobile/cmd/gomobile@latest
gomobile init
./mobile/build_ios.sh
(cd mobile/ios && xcodegen generate)
open mobile/ios/AND.xcodeproj
```

Xcode açıldıktan sonra **Signing & Capabilities** bölümünde kendi Apple Developer
Team kimliğinizi seçip doğrudan cihazınıza veya simülatöre derleyebilirsiniz.

## Özellikler

- `project.yml`: XcodeGen ile tek komutta `AND.xcodeproj` üretir.
- `Info.plist`: `127.0.0.1` yerel ağ izni (App Transport Security), `and://`
  giriş bağlantısı ve `.and` eklenti paketi dosya ilişkilendirmesi.
- `AndApp.swift`: `and://` bağlantıları ve `.and` dosyaları için `.onOpenURL`
  yönlendirmesi (`GirisBaglantisi`, `EklentiPaketiAc`), kapanışta `Kapat()`.
- `ContentView.swift`: `NWPathMonitor` ile ağ değişimi (`AgDegisti()`),
  `UNUserNotificationCenter` ile yerel bildirimler ve tam ekran `WKWebView`.
