# AND Mobile (Android & iOS)

The `mobile` package exposes AND's pure-Go core (`go-libp2p`, `modernc.org/sqlite`, built-in Forum, notification center, and the local responsive web UI server) through a **`gomobile bind`**-compatible API for Android and iOS.

## Architecture

- **Single process, built-in Forum:** Mobile OSes prohibit spawning external plugin binaries. Forum is built directly into the core UI and backend (no plugin required); additional plugins appear only when installed.
- **Official plugins in the same process:** admin, gazetez, ozel_chat and site — and DeltaX, when it is cloned to `Eklentiler/DeltaX` and the core is built with the `deltax` tag — run inside the app's process (`io.Pipe` + `arayuz.Model`, see `eklentiler.go`); they appear once installed under Settings › Plugins › Official plugins. On Android, `Baslat` points Go's home and temporary folders into the app's `files` folder (`files/and_gecici`), so plugins can send their temporary files while AND's data folder stays unsendable.
- **Mobile-first UI:** `internal/masaustu/web` adapts automatically below `720px` with a bottom navigation bar, slide-over plugin drawer, safe-area insets, and hardware back-button support (`window.andGeri()`).
- **Native mobile notifications:** `bildirim.Merkez` bridges directly into `mobile.BildirimDinleyici` → Android `NotificationManager` (via `AndService`) or iOS `UNUserNotificationCenter`.
- **Security:** Local UI server binds strictly to `127.0.0.1` with a one-time bootstrap code and `HttpOnly; SameSite=Strict` cookie; Android cleartext HTTP is restricted exclusively to `127.0.0.1`.

## Building for Android

Prerequisites: **Go 1.26+**, **JDK 17+**, **Android SDK + NDK** (`ANDROID_HOME` set), and `gomobile`.

```sh
go install golang.org/x/mobile/cmd/gomobile@latest
gomobile init
```

Build the `.aar` library:

- Windows: `.\mobile\build_android.ps1`
- Linux/macOS: `./mobile/build_android.sh`

If DeltaX is cloned to `Eklentiler/DeltaX` (`git clone https://github.com/AND-community/DeltaX.git Eklentiler/DeltaX`), the scripts add `-tags deltax` and the app includes DeltaX.

Then open `mobile/android` in Android Studio or run `gradle assembleDebug` inside `mobile/android`.

## Building for iOS (macOS + Xcode)

```sh
gomobile bind -target=ios -o mobile/ios/AndMobile.xcframework ./mobile
```

Add `-tags deltax` to include DeltaX (cloned to `Eklentiler/DeltaX`); `./mobile/build_ios.sh` adds it by itself.
