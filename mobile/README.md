# AND Mobile (Android & iOS)

The `mobile` package exposes AND's pure-Go core (`go-libp2p`, `modernc.org/sqlite`, forum, public chat, private messages, notification center, in-process built-in plugins, and the local responsive web UI server) through a **`gomobile bind`**-compatible API for Android and iOS.

## Architecture

- **Single process, no subprocesses:** Mobile OSes prohibit spawning external plugin binaries. Built-in plugins (**Forum** and **Private Chat**) run in-process via `arayuz.CalistirBoru` over in-memory `io.Pipe()` channels while still using scoped `pluginapi` tokens.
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

Then open `mobile/android` in Android Studio or run `gradle assembleDebug` inside `mobile/android`.

## Building for iOS (macOS + Xcode)

```sh
gomobile bind -target=ios -o mobile/ios/AndMobile.xcframework ./mobile
```
