//go:build windows

package bildirim

import (
	"context"
	"fmt"
	"hash/fnv"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/windows/registry"
)

const (
	windowsAUMID      = "AND.Community.App"
	createNoWindow    = 0x08000000
	windowsToastBetik = `
$ErrorActionPreference = 'Stop'
[void][Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime]
[void][Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime]

function Esc([string]$s) {
  if ([string]::IsNullOrEmpty($s)) { return '' }
  return [System.Security.SecurityElement]::Escape($s)
}

$aumid      = $env:AND_BILDIRIM_AUMID
$baslik     = Esc $env:AND_BILDIRIM_BASLIK
$metin      = Esc $env:AND_BILDIRIM_METIN
$altBilgi   = Esc $env:AND_BILDIRIM_ALTBILGI
$logo       = $env:AND_BILDIRIM_LOGO
$logoKirp   = $env:AND_BILDIRIM_LOGO_KIRP
$avatarYol  = $env:AND_BILDIRIM_AVATAR_YOL
$avatarHarf = $env:AND_BILDIRIM_AVATAR_HARF
$avatarRenk = $env:AND_BILDIRIM_AVATAR_RENK
$durumRenk  = $env:AND_BILDIRIM_DURUM_RENK
$tag        = $env:AND_BILDIRIM_TAG
$grup       = $env:AND_BILDIRIM_GRUP
$sure       = $env:AND_BILDIRIM_SURE
$sessiz     = $env:AND_BILDIRIM_SESSIZ

if ([string]::IsNullOrEmpty($sure)) { $sure = 'short' }

# Discord tarzı dairesel avatar (önbellekte yoksa GDI+ ile keskin Segoe UI Bold)
if (-not [string]::IsNullOrEmpty($avatarYol) -and -not [string]::IsNullOrEmpty($avatarHarf)) {
  if (-not (Test-Path -LiteralPath $avatarYol)) {
    try {
      Add-Type -AssemblyName System.Drawing
      $dizin = [System.IO.Path]::GetDirectoryName($avatarYol)
      if (-not (Test-Path -LiteralPath $dizin)) { [void][System.IO.Directory]::CreateDirectory($dizin) }
      $boyut = 128
      $bmp = New-Object System.Drawing.Bitmap($boyut, $boyut)
      $g = [System.Drawing.Graphics]::FromImage($bmp)
      $g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
      $g.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::AntiAliasGridFit
      $g.Clear([System.Drawing.Color]::Transparent)

      # Ana dairesel avatar zemini
      $renk = [System.Drawing.ColorTranslator]::FromHtml($avatarRenk)
      $firca = New-Object System.Drawing.SolidBrush($renk)
      $g.FillEllipse($firca, 4, 4, 120, 120)

      # Ortalanmış baş harf
      $font = New-Object System.Drawing.Font('Segoe UI', 52, [System.Drawing.FontStyle]::Bold, [System.Drawing.GraphicsUnit]::Pixel)
      $sf = New-Object System.Drawing.StringFormat
      $sf.Alignment = [System.Drawing.StringAlignment]::Center
      $sf.LineAlignment = [System.Drawing.StringAlignment]::Center
      $yaziFirca = New-Object System.Drawing.SolidBrush([System.Drawing.Color]::White)
      $rect = New-Object System.Drawing.RectangleF(4, 2, 120, 124)
      $g.DrawString($avatarHarf, $font, $yaziFirca, $rect, $sf)

      # Sağ alt köşede Discord tarzı durum rozeti
      if (-not [string]::IsNullOrEmpty($durumRenk)) {
        $halkaFirca = New-Object System.Drawing.SolidBrush([System.Drawing.ColorTranslator]::FromHtml('#1E1F22'))
        $g.FillEllipse($halkaFirca, 84, 84, 38, 38)
        $noktaFirca = New-Object System.Drawing.SolidBrush([System.Drawing.ColorTranslator]::FromHtml($durumRenk))
        $g.FillEllipse($noktaFirca, 91, 91, 24, 24)
        $halkaFirca.Dispose()
        $noktaFirca.Dispose()
      }

      $bmp.Save($avatarYol, [System.Drawing.Imaging.ImageFormat]::Png)
      $yaziFirca.Dispose(); $sf.Dispose(); $font.Dispose(); $firca.Dispose(); $g.Dispose(); $bmp.Dispose()
    } catch {
      # Avatar üretilemezse AND logosuna düşer
    }
  }
  if (Test-Path -LiteralPath $avatarYol) {
    $logo = $avatarYol
    $logoKirp = 'none'
  }
}

$logoXml = ''
if (-not [string]::IsNullOrEmpty($logo)) {
  $logoUri = Esc (([System.Uri]$logo).AbsoluteUri)
  $kirp = if ($logoKirp -eq 'circle') { " hint-crop='circle'" } else { " hint-crop='none'" }
  $logoXml = "<image placement='appLogoOverride'$kirp src='$logoUri'/>"
}

$metinXml = ''
if (-not [string]::IsNullOrEmpty($metin)) {
  $metinXml = "<text hint-maxLines='2'>$metin</text>"
}

$altXml = ''
if (-not [string]::IsNullOrEmpty($altBilgi)) {
  $altXml = "<text placement='attribution'>$altBilgi</text>"
}

$sesXml = if ($sessiz -eq '1') { "<audio silent='true'/>" } else { "<audio src='ms-winsoundevent:Notification.Default'/>" }
$xmlStr = @"
<toast duration='$sure'>
  <visual>
    <binding template='ToastGeneric'>
      $logoXml
      <text hint-maxLines='1'>$baslik</text>
      $metinXml
      $altXml
    </binding>
  </visual>
  $sesXml
</toast>
"@

$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml($xmlStr)
$toast = New-Object Windows.UI.Notifications.ToastNotification $xml
if (-not [string]::IsNullOrEmpty($tag))  { $toast.Tag   = $tag }
if (-not [string]::IsNullOrEmpty($grup)) { $toast.Group = $grup }
$toast.ExpirationTime = [DateTimeOffset]::Now.AddHours(24)

$notifier = [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($aumid)
$notifier.Show($toast)
`
)

// Discord esinli yüksek kontrastlı avatar paleti.
var discordAvatarPaleti = []string{
	"#5865F2", // Blurple
	"#3BA55C", // Yeşil
	"#EB459E", // Fuşya
	"#00A8FC", // Gökyüzü
	"#9B59B6", // Mor
	"#E67E22", // Turuncu
	"#1ABC9C", // Turkuaz
	"#F0B232", // Altın
}

var windowsKayitOnce sync.Once

// windowsAUMIDKaydet, HKCU altına AND'ın AppUserModelId kaydını ekler.
func windowsAUMIDKaydet(sec SistemSecenekleri) {
	windowsKayitOnce.Do(func() {
		k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\`+windowsAUMID, registry.SET_VALUE)
		if err == nil {
			_ = k.SetStringValue("DisplayName", sec.UygulamaAdi)
			_ = k.SetStringValue("IconBackgroundColor", "FF1E1F22")
			_ = k.SetDWordValue("ShowInSettings", 1)
			if sec.LogoYolu != "" {
				if abs, err := filepath.Abs(sec.LogoYolu); err == nil {
					if _, err := os.Stat(abs); err == nil {
						_ = k.SetStringValue("IconUri", abs)
					}
				}
			}
			_ = k.Close()
		}
		nk, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Notifications\Settings\`+windowsAUMID, registry.SET_VALUE)
		if err == nil {
			_ = nk.SetDWordValue("ShowInActionCenter", 1)
			_ = nk.Close()
		}
	})
}

func avatarBasHarfi(b Bildirim) string {
	for _, aday := range []string{b.Baslik, b.KaynakEtiket, b.Kaynak} {
		aday = strings.TrimSpace(aday)
		for _, r := range aday {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return strings.ToUpper(string(r))
			}
		}
	}
	if r, _ := utf8.DecodeRuneInString(b.Baslik); r != utf8.RuneError && r != 0 {
		return strings.ToUpper(string(r))
	}
	return "A"
}

func avatarRengi(anahtar string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(anahtar))
	return discordAvatarPaleti[int(h.Sum32())%len(discordAvatarPaleti)]
}

func durumNoktaRengi(tur string) string {
	switch tur {
	case TurIyi:
		return "#23A55A"
	case TurUyari:
		return "#F0B232"
	case TurHata:
		return "#F23F43"
	default:
		return "#23A55A"
	}
}

func sistemGonder(ctx context.Context, sec SistemSecenekleri, b Bildirim) error {
	windowsAUMIDKaydet(sec)

	tctx, iptal := context.WithTimeout(ctx, sistemZamanAsimi)
	defer iptal()

	logoYolu := ""
	if sec.LogoYolu != "" {
		if abs, err := filepath.Abs(sec.LogoYolu); err == nil {
			if _, err := os.Stat(abs); err == nil {
				logoYolu = abs
			}
		}
	}

	// Eklenti/kişi bildirimlerinde Discord gibi dairesel baş-harf + durum
	// rozetli avatar üret; AND çekirdek bildirimlerinde AND logosunu göster.
	avatarYol := ""
	avatarHarf := ""
	avatarRenk := ""
	durumRenk := ""
	if b.Kaynak != "" && b.Kaynak != KaynakAND {
		avatarHarf = avatarBasHarfi(b)
		renkAnahtari := b.Grup
		if renkAnahtari == "" {
			renkAnahtari = b.Baslik
		}
		avatarRenk = avatarRengi(renkAnahtari)
		durumRenk = durumNoktaRengi(b.Tur)
		avatarDosya := kisaOzet("v1:"+avatarHarf+":"+avatarRenk+":"+durumRenk) + ".png"
		avatarYol = filepath.Join(os.TempDir(), "and-bildirim-avatar", avatarDosya)
	}

	tag := ""
	grup := ""
	if b.Grup != "" {
		tag = kisaOzet(b.Kaynak + ":" + b.Grup)
		grup = kisaOzet(b.Kaynak)
	} else if b.ID != "" {
		tag = kisaOzet(b.ID)
		grup = kisaOzet(b.Kaynak)
	}

	sure := "short"
	if b.Tur == TurHata {
		sure = "long"
	}

	cmd := exec.CommandContext(tctx, "powershell.exe",
		"-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass", "-Command", windowsToastBetik)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	cmd.Env = append(os.Environ(),
		"AND_BILDIRIM_AUMID="+windowsAUMID,
		"AND_BILDIRIM_BASLIK="+sistemBaslik(b),
		"AND_BILDIRIM_METIN="+b.Metin,
		"AND_BILDIRIM_ALTBILGI="+sistemAltBilgi(sec, b),
		"AND_BILDIRIM_LOGO="+logoYolu,
		"AND_BILDIRIM_LOGO_KIRP=none",
		"AND_BILDIRIM_AVATAR_YOL="+avatarYol,
		"AND_BILDIRIM_AVATAR_HARF="+avatarHarf,
		"AND_BILDIRIM_AVATAR_RENK="+avatarRenk,
		"AND_BILDIRIM_DURUM_RENK="+durumRenk,
		"AND_BILDIRIM_TAG="+tag,
		"AND_BILDIRIM_GRUP="+grup,
		"AND_BILDIRIM_SURE="+sure,
		"AND_BILDIRIM_SESSIZ="+func() string {
			if sistemSessizMi(ctx) {
				return "1"
			}
			return "0"
		}(),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("windows bildirim: %w: %s", err, msg)
		}
		return fmt.Errorf("windows bildirim: %w", err)
	}
	return nil
}
