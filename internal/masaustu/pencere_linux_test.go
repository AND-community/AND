//go:build linux && !android

package masaustu

import (
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestLinuxWebKitPencereAcKapat(t *testing.T) {
	if os.Getenv("AND_TEST_LINUX_WINDOW") != "1" {
		t.Skip("yalnızca AND_TEST_LINUX_WINDOW=1 ve grafik ekran/xvfb altında çalışır")
	}

	var istendi atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		istendi.Store(true)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><html><body>AND Test</body></html>"))
	}))
	defer srv.Close()

	p, err := webkitPencereAc(srv.URL, t.TempDir(), [3]uint8{8, 8, 11})
	if err != nil {
		t.Fatalf("webkitPencereAc başarısız: %v", err)
	}

	son := time.Now().Add(10 * time.Second)
	for time.Now().Before(son) && !istendi.Load() {
		time.Sleep(100 * time.Millisecond)
	}
	if !istendi.Load() {
		p.kapat()
		t.Fatal("WebKitGTK penceresi verilen yerel URL'yi 10 sn içinde yüklemedi")
	}

	p.oneGetir()
	p.kapat()

	select {
	case <-p.kapandi():
	case <-time.After(5 * time.Second):
		t.Fatal("kapat() sonrası pencere 5 sn içinde kapanmadı")
	}
}
