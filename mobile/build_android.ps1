#Requires -Version 5.1
# AND Android derleme betiği (Windows PowerShell)
# Gerekenler: Go 1.26+, JDK 17+, Android SDK + NDK, gomobile
# Kurulum:
#   go install golang.org/x/mobile/cmd/gomobile@latest
#   gomobile init

$ErrorActionPreference = "Stop"
$Kok = Split-Path -Parent $PSScriptRoot
$Libs = Join-Path $PSScriptRoot "android\app\libs"
New-Item -ItemType Directory -Force -Path $Libs | Out-Null

if (-not (Get-Command gomobile -ErrorAction SilentlyContinue)) {
    Write-Error "gomobile bulunamadı. Kurmak için: go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init"
}

# DeltaX (ayrı depo) Eklentiler\DeltaX'e klonluysa telefondaki resmi
# eklentilere katılır (bkz. mobile\eklentiler_deltax.go).
# Boş dize PowerShell 5.1'de yerel programa hiç geçmez; etiketler dizidir.
$Etiketler = @()
if (Test-Path (Join-Path $Kok "Eklentiler\DeltaX\eklenti")) { $Etiketler = @("-tags", "deltax") }

Write-Host "[1/2] Go çekirdeği Android .aar kütüphanesine derleniyor..." -ForegroundColor Cyan
Push-Location $Kok
try {
    go get -tool golang.org/x/mobile/cmd/gobind
    go get golang.org/x/mobile/bind
    gomobile bind @Etiketler "-target=android/arm64,android/arm" -androidapi 26 -ldflags="-checklinkname=0" -o (Join-Path $Libs "andmobile.aar") ./mobile
} finally {
    Pop-Location
}

Write-Host "[2/2] Android projesi hazır: $PSScriptRoot\android" -ForegroundColor Green
Write-Host "APK üretmek için Android Studio ile mobile\android klasörünü açın ya da Gradle çalıştırın:"
Write-Host "  cd mobile\android && gradle assembleDebug"
