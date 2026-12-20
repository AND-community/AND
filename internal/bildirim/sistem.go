package bildirim

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/lucian95511/and/dil"
)

// SistemSecenekleri, işletim sisteminin yerel bildirim sistemine (Windows
// Bildirim Merkezi, Linux notify-send, macOS Notification Center) bağlanırken
// kullanılan ayarlardır.
type SistemSecenekleri struct {
	// UygulamaAdi, işletim sisteminin bildirim başlığında gösterdiği addır
	// (boşsa "AND").
	UygulamaAdi string
	// LogoYolu, bildirimde gösterilecek PNG/ICO dosyasının mutlak yoludur
	// (isteğe bağlı).
	LogoYolu string
}

// SistemGonderici, tek bir bildirimi işletim sisteminin yerel bildirim
// merkezine ileten işlevdir.
type SistemGonderici func(ctx context.Context, b Bildirim) error

// SistemGondericiOlustur, geçerli işletim sistemine uygun yerel bildirim
// göndericisini döndürür.
func SistemGondericiOlustur(sec SistemSecenekleri) SistemGonderici {
	if strings.TrimSpace(sec.UygulamaAdi) == "" {
		sec.UygulamaAdi = "AND"
	}
	return func(ctx context.Context, b Bildirim) error {
		return sistemGonder(ctx, sec, b)
	}
}

// sistemBaslik, işletim sistemi bildiriminde gösterilecek başlığı (varsa
// birleştirilmiş sayaçla birlikte) üretir.
func sistemBaslik(b Bildirim) string {
	if b.Sayac > 1 {
		return fmt.Sprintf("%s (%d)", b.Baslik, b.Sayac)
	}
	return b.Baslik
}

// sistemKaynakEtiketi, bildirimde hangi eklentiden/kaynaktan geldiğini gösterir.
func sistemKaynakEtiketi(b Bildirim) string {
	if strings.TrimSpace(b.KaynakEtiket) != "" {
		return b.KaynakEtiket
	}
	if b.Kaynak == "" || b.Kaynak == KaynakAND {
		return "AND"
	}
	return b.Kaynak
}

// sistemAltBilgi, bildirimin alt satırındaki kısa kaynak/durum bilgisidir.
func sistemAltBilgi(sec SistemSecenekleri, b Bildirim) string {
	kaynak := sistemKaynakEtiketi(b)
	parcalar := []string{}
	if kaynak != "" && kaynak != sec.UygulamaAdi {
		parcalar = append(parcalar, kaynak)
	} else {
		parcalar = append(parcalar, sec.UygulamaAdi)
	}
	switch b.Tur {
	case TurUyari:
		parcalar = append(parcalar, dil.T("Uyarı"))
	case TurHata:
		parcalar = append(parcalar, dil.T("Hata"))
	}
	if b.Sayac > 1 {
		parcalar = append(parcalar, fmt.Sprintf("×%d", b.Sayac))
	}
	return strings.Join(parcalar, " · ")
}

// kisaOzet, WinRT ToastNotification Tag/Group alanları için güvenli 16 haneli
// ASCII tanımlayıcı üretir.
func kisaOzet(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

const sistemZamanAsimi = 10 * time.Second

type sistemSessizAnahtari struct{}

func sistemSessizContext(ctx context.Context, sessiz bool) context.Context {
	return context.WithValue(ctx, sistemSessizAnahtari{}, sessiz)
}

func sistemSessizMi(ctx context.Context) bool {
	v, _ := ctx.Value(sistemSessizAnahtari{}).(bool)
	return v
}
