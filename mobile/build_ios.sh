#!/usr/bin/env bash
# AND iOS XCFramework derleme betiği (macOS + Xcode gereklidir)
# Gerekenler: Go 1.26+, Xcode, gomobile
set -euo pipefail

if [ "$(uname -s)" != "Darwin" ]; then
  echo "hata: iOS XCFramework derlemesi için macOS ve Xcode gereklidir." >&2
  exit 1
fi

KOK="$(cd "$(dirname "$0")/.." && pwd)"
HEDEF="$KOK/mobile/ios/Frameworks"
mkdir -p "$HEDEF"

if ! command -v gomobile >/dev/null 2>&1; then
  echo "hata: gomobile bulunamadı (go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init)" >&2
  exit 1
fi

echo "[1/2] Go çekirdeği iOS AndMobile.xcframework kütüphanesine derleniyor..."
(
  cd "$KOK"
  go get -tool golang.org/x/mobile/cmd/gobind
  go get golang.org/x/mobile/bind
  gomobile bind -target=ios -ldflags="-s -w" -o "$HEDEF/AndMobile.xcframework" ./mobile
)

echo "[2/2] AndMobile.xcframework oluşturuldu: $HEDEF/AndMobile.xcframework"
echo "Xcode'da mobile/ios/README.md adımlarını izleyerek iOS uygulamasını imzalayıp derleyebilirsiniz."
