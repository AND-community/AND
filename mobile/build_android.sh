#!/usr/bin/env bash
# AND Android derleme betiği (Linux / macOS)
# Gerekenler: Go 1.26+, JDK 17+, Android SDK + NDK, gomobile
set -euo pipefail

KOK="$(cd "$(dirname "$0")/.." && pwd)"
LIBS="$KOK/mobile/android/app/libs"
mkdir -p "$LIBS"

if ! command -v gomobile >/dev/null 2>&1; then
  echo "hata: gomobile bulunamadı (go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init)" >&2
  exit 1
fi

# DeltaX (ayrı depo) Eklentiler/DeltaX'e klonluysa telefondaki resmi
# eklentilere katılır (bkz. mobile/eklentiler_deltax.go).
ETIKETLER=""
if [ -d "$KOK/Eklentiler/DeltaX/eklenti" ]; then ETIKETLER="deltax"; fi

echo "[1/2] Go çekirdeği Android .aar kütüphanesine derleniyor..."
(cd "$KOK" && go get -tool golang.org/x/mobile/cmd/gobind && go get golang.org/x/mobile/bind && gomobile bind -tags "$ETIKETLER" -target=android/arm64,android/arm -androidapi 26 -ldflags="-checklinkname=0" -o "$LIBS/andmobile.aar" ./mobile)

echo "[2/2] andmobile.aar oluşturuldu: $LIBS/andmobile.aar"
echo "APK üretmek için Android Studio ile mobile/android klasörünü açın ya da gradle assembleDebug çalıştırın."
