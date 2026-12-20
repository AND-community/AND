//go:build darwin

package bildirim

import (
	"context"
	"os/exec"
)

func sistemGonder(ctx context.Context, sec SistemSecenekleri, b Bildirim) error {
	yol, err := exec.LookPath("osascript")
	if err != nil {
		return nil
	}
	tctx, iptal := context.WithTimeout(ctx, sistemZamanAsimi)
	defer iptal()

	betik := `on run argv
	display notification (item 2 of argv) with title (item 1 of argv) subtitle (item 3 of argv)
end run`
	if !sistemSessizMi(ctx) {
		betik = `on run argv
	display notification (item 2 of argv) with title (item 1 of argv) subtitle (item 3 of argv) sound name "default"
end run`
	}
	return exec.CommandContext(tctx, yol, "-e", betik,
		sec.UygulamaAdi, b.Metin, sistemKaynakEtiketi(b)+" · "+sistemBaslik(b)).Run()
}
