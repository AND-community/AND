#!/usr/bin/env bash
# AND Android kalıcı yayın imzalama anahtarı oluşturur (repo DIŞINDA tutulmalıdır).
set -euo pipefail

KOK="$(cd "$(dirname "$0")/../../.." && pwd)"
OUT_DIR="${1:-$KOK/AND-android-imza}"
ALIAS="${ANDROID_KEY_ALIAS:-and-release}"
mkdir -p "$OUT_DIR"

PASS="$(openssl rand -hex 16)"
P12="$OUT_DIR/and-release.p12"

if command -v keytool >/dev/null 2>&1; then
  keytool -genkeypair -v -keystore "$P12" -storetype PKCS12 \
    -keyalg RSA -keysize 2048 -validity 10000 -alias "$ALIAS" \
    -storepass "$PASS" -keypass "$PASS" -dname "CN=AND Community, O=AND, C=TR"
else
  KEY_TMP="$OUT_DIR/_tmp_key.pem"
  CRT_TMP="$OUT_DIR/_tmp_crt.pem"
  openssl req -x509 -newkey rsa:2048 -nodes -keyout "$KEY_TMP" -out "$CRT_TMP" -days 10000 -subj "/CN=AND Community/O=AND/C=TR"
  openssl pkcs12 -export -in "$CRT_TMP" -inkey "$KEY_TMP" -name "$ALIAS" -out "$P12" -passout "pass:$PASS"
  rm -f "$KEY_TMP" "$CRT_TMP"
fi

if base64 -w 0 /dev/null >/dev/null 2>&1; then
  B64="$(base64 -w 0 "$P12")"
else
  B64="$(base64 < "$P12" | tr -d '\n')"
fi

cat > "$OUT_DIR/GITHUB_SECRETS.txt" <<EOF
GitHub Repo Settings -> Secrets and variables -> Actions altına ekleyin:

ANDROID_KEYSTORE_BASE64=$B64
ANDROID_KEYSTORE_PASSWORD=$PASS
ANDROID_KEY_ALIAS=$ALIAS
ANDROID_KEY_PASSWORD=$PASS
EOF

echo "Keystore oluşturuldu: $P12"
echo "GitHub Secrets dosyası: $OUT_DIR/GITHUB_SECRETS.txt"
