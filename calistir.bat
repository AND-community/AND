@echo off
cd /d "%~dp0"
rem Surum git etiketinden turetilir (or. v1.1.2-2-gb689759-dirty: v1.1.2
rem etiketinden 2 commit sonrasi, kaydedilmemis degisikliklerle). Git yoksa
rem varsayilan surum kalir. Imza anahtari gomulmez: kaynaktan derlenen AND
rem kendini otomatik guncellemez.
set SURUM=
for /f "delims=" %%v in ('git describe --tags --dirty 2^>nul') do set SURUM=%%v
if defined SURUM (
    go build -ldflags "-X github.com/lucian95511/and/internal/updater.Version=%SURUM%" -o and.exe ./cmd/and
) else (
    go build -o and.exe ./cmd/and
)
if %errorlevel% neq 0 (
    echo Derleme hatasi!
    pause
    exit /b 1
)
and.exe
