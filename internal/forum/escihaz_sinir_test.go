package forum

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
)

// TestEsCihaz_BaglantiTavani: kendi cihazların eşitleme kapısı yerel ağdaki
// herkese açıktır. Bir adres en çok esCihazAdresBasina bağlantı tutabilir;
// fazlası el sıkışma beklenmeden kapanır, yer açılınca eşitleme sürer.
func TestEsCihaz_BaglantiTavani(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	var es []*EsCihazSenkron
	for i := range 2 {
		f, err := New(id, nil, filepath.Join(t.TempDir(), fmt.Sprint(i, ".db")))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		e, err := f.EsCihazSenkronBaslat(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer e.Close()
		es = append(es, e)
	}
	adres := fmt.Sprintf("127.0.0.1:%d", es[0].Port())
	var tutulan []net.Conn
	for range esCihazAdresBasina {
		c, err := net.Dial("tcp4", adres)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		tutulan = append(tutulan, c)
	}
	time.Sleep(200 * time.Millisecond)
	fazla, err := net.Dial("tcp4", adres)
	if err != nil {
		t.Fatal(err)
	}
	defer fazla.Close()
	_ = fazla.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := fazla.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("fazla bağlantı hemen kapatılmalı: %v", err)
	}
	for _, c := range tutulan {
		_ = c.Close()
	}
	time.Sleep(200 * time.Millisecond)
	if err := es[1].Senkronla(ctx, adres); err != nil {
		t.Fatalf("yer açılınca eşitleme çalışmalı: %v", err)
	}
}
