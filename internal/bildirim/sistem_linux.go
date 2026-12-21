//go:build linux

package bildirim

import (
	"context"
	"os"
	"os/exec"
)

func linuxBildirimArgumanlari(sec SistemSecenekleri, b Bildirim, sessiz bool) []string {
	aciliyet := "normal"
	if b.Tur == TurHata {
		aciliyet = "critical"
	}
	baslik := sistemBaslik(b)
	kaynak := sistemKaynakEtiketi(b)
	if kaynak != "" && kaynak != sec.UygulamaAdi {
		baslik = kaynak + " — " + baslik
	}
	args := []string{
		"-a", sec.UygulamaAdi,
		"-u", aciliyet,
		"-h", "string:desktop-entry:and",
	}
	if b.Grup != "" {
		args = append(args, "-h", "string:x-canonical-private-synchronous:and-"+kisaOzet(b.Kaynak+"|"+b.Grup))
	}
	if sessiz {
		args = append(args, "-h", "boolean:suppress-sound:true")
	}
	if sec.LogoYolu != "" {
		if _, err := os.Stat(sec.LogoYolu); err == nil {
			args = append(args, "-i", sec.LogoYolu)
		} else {
			args = append(args, "-i", "and")
		}
	} else {
		args = append(args, "-i", "and")
	}
	return append(args, "--", baslik, b.Metin)
}

func sistemGonder(ctx context.Context, sec SistemSecenekleri, b Bildirim) error {
	yol, err := exec.LookPath("notify-send")
	if err != nil {
		return nil // notify-send kurulu değilse sessizce atla
	}
	tctx, iptal := context.WithTimeout(ctx, sistemZamanAsimi)
	defer iptal()

	args := linuxBildirimArgumanlari(sec, b, sistemSessizMi(ctx))
	return exec.CommandContext(tctx, yol, args...).Run()
}
