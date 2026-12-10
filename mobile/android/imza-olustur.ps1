# AND Android kalıcı yayın imzalama anahtarı oluşturur (repo DIŞINDA tutulmalıdır).
param(
    [string]$OutDir = (Join-Path (Resolve-Path "$PSScriptRoot\..\..\..").Path "AND-android-imza"),
    [string]$Alias = "and-release"
)

$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force $OutDir | Out-Null

$bytes = New-Object byte[] 24
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
$pass = [Convert]::ToBase64String($bytes) -replace '[^A-Za-z0-9]', '' | ForEach-Object { $_.Substring(0, [Math]::Min(24, $_.Length)) }

$keytoolCmd = Get-Command keytool -ErrorAction SilentlyContinue
$opensslCmd = Get-Command openssl -ErrorAction SilentlyContinue
$openssl = $null
if ($opensslCmd) {
    $openssl = $opensslCmd.Source
} elseif (Test-Path "C:\Program Files\Git\usr\bin\openssl.exe") {
    $openssl = "C:\Program Files\Git\usr\bin\openssl.exe"
}

$p12Path = Join-Path $OutDir "and-release.p12"
if ($keytoolCmd) {
    & $keytoolCmd.Source -genkeypair -v -keystore $p12Path -storetype PKCS12 `
        -keyalg RSA -keysize 2048 -validity 10000 -alias $Alias `
        -storepass $pass -keypass $pass -dname "CN=AND Community, O=AND, C=TR"
} elseif ($openssl) {
    $keyTmp = Join-Path $OutDir "_tmp_key.pem"
    $crtTmp = Join-Path $OutDir "_tmp_crt.pem"
    & $openssl req -x509 -newkey rsa:2048 -nodes -keyout $keyTmp -out $crtTmp -days 10000 -subj "/CN=AND Community/O=AND/C=TR"
    if ($LASTEXITCODE -ne 0) { throw "openssl req başarısız." }
    & $openssl pkcs12 -export -in $crtTmp -inkey $keyTmp -name $Alias -out $p12Path -passout "pass:$pass"
    $rc = $LASTEXITCODE
    Remove-Item -Force $keyTmp, $crtTmp -ErrorAction SilentlyContinue
    if ($rc -ne 0) { throw "openssl pkcs12 başarısız." }
} else {
    throw "keytool veya openssl bulunamadi."
}

$b64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes($p12Path))
$secretsFile = Join-Path $OutDir "GITHUB_SECRETS.txt"
@"
GitHub Repo Settings -> Secrets and variables -> Actions altına ekleyin:

ANDROID_KEYSTORE_BASE64=$b64
ANDROID_KEYSTORE_PASSWORD=$pass
ANDROID_KEY_ALIAS=$Alias
ANDROID_KEY_PASSWORD=$pass
"@ | Set-Content -Encoding UTF8 $secretsFile

Write-Host "Keystore oluşturuldu: $p12Path"
Write-Host "GitHub Secrets dosyası: $secretsFile"
