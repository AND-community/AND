//go:build linux

package bildirim

import (
	"context"
	"os"
	"os/exec"
)

func sistemGonder(ctx context.Context, sec SistemSecenekleri, b Bildirim) error {
	yol, err := exec.LookPath("notify-send")
	if err != nil {
		return nil // notify-send kurulu değilse sessizce atla
	}
	tctx, iptal := context.WithTimeout(ctx, sistemZamanAsimi)
	defer iptal()

	aciliyet := "normal"
	if b.Tur == TurHata {
		aciliyet = "critical"
	}
	baslik := sistemBaslik(b)
	kaynak := sistemKaynakEtiketi(b)
	if kaynak != "" && kaynak != sec.UygulamaAdi {
		baslik = kaynak + " — " + baslik
	}
	args := []string{"-a", sec.UygulamaAdi, "-u", aciliyet}
	if sistemSessizMi(ctx) {
		args = append(args, "-h", "boolean:suppress-sound:true")
	}
	if sec.LogoYolu != "" {
		if _, err := os.Stat(sec.LogoYolu); err == nil {
			args = append(args, "-i", sec.LogoYolu)
		}
	}
	args = append(args, "--", baslik, b.Metin)
	return exec.CommandContext(tctx, yol, args...).Run()
}
