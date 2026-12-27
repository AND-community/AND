package main

// webgiris.go — "AND ile Giriş": web sitelerindeki "AND ile kaydol / giriş
// yap" düğmesi (bkz. internal/webgiris, giris/PROTOKOL.md). Tarayıcı
// and:// bağlantısını "and --giris <bağlantı>" ile açar; AND zaten açıksa
// bağlantı ona devredilir.

import (
	"context"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/uygulama"
	"github.com/lucian95511/and/internal/webgiris"
)

// girisBaglantisi, argümanlardaki "--giris <bağlantı>", "--giris=<bağlantı>"
// ya da doğrudan verilen "and://..." değeridir; yoksa boştur.
func girisBaglantisi(args []string) string {
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--giris="); ok {
			return v
		}
		if a == "--giris" && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(strings.ToLower(a), "and://") {
			return a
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

// İşletim sistemine dokunan çağrılar; testler değiştirir.
var (
	semaKaydet       = webgiris.SemaKaydet
	semaSil          = webgiris.SemaSil
	uzantiKaydet     = uygulama.UzantiKaydet
	menuKaydet       = uygulama.MenuKisayoluKaydet
	calistirilabilir = os.Executable
)

// eklentiUzantiKaydet, .and eklenti paketi uzantısını (Windows/Linux) bu AND
// çalıştırılabilir dosyasına kaydeder; go run/test geçici derlemelerine dokunmaz.
func eklentiUzantiKaydet() {
	exe, err := calistirilabilir()
	if err != nil || !semaKaydedilsin(exe) {
		return
	}
	if err := uzantiKaydet(exe); err != nil {
		log.Printf(".and uzantısı kaydedilemedi: %v", err)
	}
}

// menuKisayoluKaydet, AND'ı uygulama menüsüne ekler (yalnızca Linux); go
// run/test geçici derlemelerine dokunmaz.
func menuKisayoluKaydet() {
	exe, err := calistirilabilir()
	if err != nil || !semaKaydedilsin(exe) {
		return
	}
	if err := menuKaydet(exe); err != nil {
		log.Printf("menü kısayolu eklenemedi: %v", err)
	}
}

// eklentiPaketiArgumani, komut satırındaki "--eklenti-ac <dosya>" ya da doğrudan
// verilen .and paketi (veya file://...*.and URI) yolunu döndürür.
func eklentiPaketiArgumani(args []string) string {
	var aday string
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--eklenti-ac="); ok {
			aday = v
			break
		}
		if a == "--eklenti-ac" && i+1 < len(args) {
			aday = args[i+1]
			break
		}
		if strings.HasPrefix(strings.ToLower(a), "file://") {
			if u, err := url.Parse(a); err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".and") {
				aday = u.Path
				break
			}
			continue
		}
		if !strings.HasPrefix(a, "-") && strings.HasSuffix(strings.ToLower(a), ".and") {
			aday = a
			break
		}
	}
	aday = strings.TrimSpace(aday)
	if aday == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(aday), "file://") {
		if u, err := url.Parse(aday); err == nil && u.Path != "" {
			aday = u.Path
		}
	}
	if mutlak, err := filepath.Abs(aday); err == nil {
		return mutlak
	}
	return aday
}

// webGirisSema, and:// şemasını bu AND'a kaydeder (acik) ya da kaydı siler.
// "go run"/"go test" derlemeleri kayda hiç dokunmaz (bkz. semaKaydedilsin).
func webGirisSema(acik bool) {
	exe, err := calistirilabilir()
	if err != nil || !semaKaydedilsin(exe) {
		return
	}
	if !acik {
		if err := semaSil(); err != nil {
			log.Printf("and:// kaydı silinemedi: %v", err)
		}
		return
	}
	if err := semaKaydet(exe); err != nil {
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
