package hesap

// ad.go — kurtarma koduyla adsız geri yüklenen bir kimliğin görünen adını
// ağdan öğrenmek. Ad, kimlik dosyasında şifreli durur; profilde yoktur ama
// her konu ve yanıtla (AuthorName) imzalı olarak yayılır. Yeni bir cihazda
// kimlik geri yüklenince forum eşlendikçe kendi eski konu ve yanıtlarımız
// gelir; en yenisindeki ad kullanılır.

import (
	"context"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
)

// ForumAdlari, forumdaki (bellekteki) konu ve yanıtlardan anahtarı (hex
// genel anahtar) bu kimliğe ait olanların adlarıdır.
func ForumAdlari(f *forum.Forum, anahtar string) []AdAdayi {
	if f == nil || anahtar == "" {
		return nil
	}
	var out []AdAdayi
	for _, p := range f.AllInMemoryPosts() {
		if p.AuthorKey == anahtar {
			out = append(out, AdAdayi{Ad: p.AuthorName, Zaman: p.CreatedAt})
		}
		for _, r := range f.Replies(p.ID) {
			if r.AuthorKey == anahtar {
				out = append(out, AdAdayi{Ad: r.AuthorName, Zaman: r.CreatedAt})
			}
		}
	}
	return out
}

// AdOgren, kimliğin adı yoksa adaylar'a aralık aralık bakar; bir ad bulunca
// kimliğe yazar (yalnızca bellekte; dosyaya bir sonraki kilit açmada, şifre
// bilinirken yazılır) ve döndürür. ctx biterse boş döner. Kimliğin adı
// zaten varsa hemen onu döndürür.
func AdOgren(ctx context.Context, id *stdcrypto.Identity, adaylar func() []AdAdayi, aralik time.Duration) string {
	if id == nil {
		return ""
	}
	if ad := id.Name(); ad != "" {
		return ad
	}
	t := time.NewTicker(aralik)
	defer t.Stop()
	for {
		if ad := AdSec(adaylar()); ad != "" {
			id.SetName(ad)
			return ad
		}
		select {
		case <-ctx.Done():
			return ""
		case <-t.C:
		}
	}
}
