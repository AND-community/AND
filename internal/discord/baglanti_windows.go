//go:build windows

package discord

import (
	"context"
	"fmt"
	"net"
	"time"

	winio "github.com/Microsoft/go-winio"
)

// ipcBaglan, Discord'un named pipe'ını bulur. Birden çok Discord (kararlı,
// PTB, Canary) açıksa her biri sıradaki numarayı alır; ilk bulunan kullanılır.
//
// Pipe'ı başka bir süreç de açmış olabilir (Discord taklidi): bu bağlantıdan
// yalnızca çağıranın verdiği kart gider, karşı taraftan gelenle hiçbir şey
// yapılmaz; bu yüzden ek bir doğrulama gerekmez.
func ipcBaglan(ctx context.Context) (net.Conn, error) {
	var sonHata error
	for n := 0; n < 10; n++ {
		yol := fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, n)
		// Var olmayan pipe hemen hata verir; yalnızca meşgul bir pipe
		// beklenir.
		dctx, iptal := context.WithTimeout(ctx, 2*time.Second)
		c, err := winio.DialPipeContext(dctx, yol)
		iptal()
		if err == nil {
			return c, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		sonHata = err
	}
	return nil, fmt.Errorf("%w (%v)", ErrDiscordYok, sonHata)
}
