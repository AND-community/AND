package main

// webgiris.go — "AND ile Giriş": web sitelerindeki "AND ile kaydol / giriş
// yap" düğmesi (bkz. internal/webgiris, giris/PROTOKOL.md). Tarayıcı
// and:// bağlantısını "and --giris <bağlantı>" ile açar; AND zaten açıksa
// bağlantı ona devredilir.

import (
	"context"
	"log"
	"os"
	"path"
	"strings"

	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/webgiris"
)

// girisBaglantisi, argümanlardaki "--giris <bağlantı>" ya da
// "--giris=<bağlantı>" değeridir; yoksa boştur.
func girisBaglantisi(args []string) string {
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--giris="); ok {
			return v
		}
		if a == "--giris" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// webGirisKur, AND ile Giriş servisini kurar ve yerel köprüyü kimlik
// açılmadan başlatır: giriş ekranındayken tarayıcılar "kilitli" yanıtı alır
// ve tarayıcının açtığı ikinci AND süreci bağlantıyı bu sürece devredebilir.
// baglanti doluysa kimlik açılınca işlenir. portlar boşsa köprü varsayılan
// portları dener (testler kendi portlarını verir). Servis kurulamazsa nil
// döner; AND onsuz açılır.
func webGirisKur(ctx context.Context, dir, baglanti string, portlar ...int) *webgiris.Servis {
	s, err := webgiris.Yeni(dir, updater.Version, portlar...)
	if err != nil {
		log.Printf("AND ile Giriş kurulamadı: %v", err)
		return nil
	}
	if err := s.Baslat(ctx); err != nil {
		// Köprü portları doluysa yalnızca tarayıcıdan doğrudan giriş
		// çalışmaz; and:// ve kodla giriş çalışır.
		log.Printf("AND ile Giriş köprüsü açılamadı: %v", err)
	}
	if baglanti != "" {
		_ = s.BaglantiAc(ctx, baglanti) // kimlik açılana dek sırada bekler
	}
	return s
}

// webGirisSema, and:// şemasını bu AND'a kaydeder (acik) ya da kaydı siler.
func webGirisSema(acik bool) {
	if !acik {
		if err := webgiris.SemaSil(); err != nil {
			log.Printf("and:// kaydı silinemedi: %v", err)
		}
		return
	}
	exe, err := os.Executable()
	if err != nil || !semaKaydedilsin(exe) {
		return
	}
	if err := webgiris.SemaKaydet(exe); err != nil {
		log.Printf("and:// kaydedilemedi: %v", err)
	}
}

// semaKaydedilsin, and:// şemasının bu çalıştırılabilir dosyaya kaydedilip
// kaydedilmeyeceğidir: "go run" ve "go test"in geçici derlemeleri kurulu
// AND'ın kaydını ezmez.
func semaKaydedilsin(exe string) bool {
	if exe == "" {
		return false
	}
	yol := strings.ReplaceAll(exe, `\`, "/")
	ad := strings.TrimSuffix(path.Base(yol), ".exe")
	return !strings.Contains(yol, "/go-build") && !strings.HasSuffix(ad, ".test")
}
