package hesap

import (
	"context"
	"encoding/hex"
	"path/filepath"
	"testing"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
)

// TestForumAdlari: kendi konu ve yanıtlarımızın adları aday olur; başkasınınki olmaz.
func TestForumAdlari(t *testing.T) {
	ben, _ := stdcrypto.GenerateIdentity()
	ben.SetName("Umut")
	f, err := forum.New(ben, nil, filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ctx := context.Background()
	p, err := f.CreatePost(ctx, "genel", "Başlık", "gövde metni")
	if err != nil {
		t.Fatal(err)
	}
	ben.SetName("Umut K.")
	if _, err := f.CreateReply(ctx, p.ID, "yanıt"); err != nil {
		t.Fatal(err)
	}
	adaylar := ForumAdlari(f, hex.EncodeToString(ben.PublicKey()))
	if len(adaylar) != 2 {
		t.Fatalf("adaylar = %+v", adaylar)
	}
	if got := AdSec(adaylar); got != "Umut K." {
		t.Fatalf("en yeni ad = %q", got)
	}
	if l := ForumAdlari(f, "baskasi"); len(l) != 0 {
		t.Fatalf("başkasının anahtarıyla aday çıkmamalı: %+v", l)
	}
}

func TestAdOgren(t *testing.T) {
	id, _ := stdcrypto.GenerateIdentity()
	var tur int
	adaylar := func() []AdAdayi {
		tur++
		if tur < 3 {
			return []AdAdayi{{Ad: "anonymous", Zaman: time.Now()}}
		}
		return []AdAdayi{{Ad: "Bulunan", Zaman: time.Now()}}
	}
	if got := AdOgren(context.Background(), id, adaylar, time.Millisecond); got != "Bulunan" || id.Name() != "Bulunan" {
		t.Fatalf("AdOgren = %q, kimlik adı %q", got, id.Name())
	}

	ctx, iptal := context.WithCancel(context.Background())
	iptal()
	bos, _ := stdcrypto.GenerateIdentity()
	if got := AdOgren(ctx, bos, func() []AdAdayi { return nil }, time.Millisecond); got != "" || bos.Name() != "" {
		t.Fatal("ctx bitince boş dönmeli")
	}

	adli, _ := stdcrypto.GenerateIdentity()
	adli.SetName("Var")
	if got := AdOgren(context.Background(), adli, func() []AdAdayi { t.Fatal("adı olan kimlik için aranmamalı"); return nil }, time.Millisecond); got != "Var" {
		t.Fatalf("adı olan kimlik = %q", got)
	}
}
