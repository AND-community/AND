package protokol

import (
	"path"
	"strings"
)

// DeltaXOnEki, DeltaX'in grup protokolü mesajlarının önekidir. Bu mesajlar
// özel mesaj (DM) olarak taşınır ama insanlar için değildir (davet, üye
// listesi, gönderim/çekme bildirimi…). Önekten sonra protokol sürümü ve "|"
// gelir ("AND-PROJEAG/1|…"); sürüm artsa da önek aynı kalır.
const DeltaXOnEki = "AND-PROJEAG/"

// MakineIletisiMi, bir DM metninin eklentiler arası bir protokol mesajı olup
// olmadığıdır. AND bunları okunmamış sayısına katmaz ve geçmişte insanların
// mesajlarından ayrı bir sınırla tutar; Özel Chat göstermez.
func MakineIletisiMi(metin string) bool {
	return strings.HasPrefix(metin, DeltaXOnEki)
}

// MakineDosyasiMi, bir dosya aktarımının insanlar arası paylaşım değil de
// eklentiler arası bir protokol paketi (ör. DeltaX grup/açık depo/ayna paketi)
// olup olmadığıdır. AND'ın bildirim merkezi ve Özel Chat bunları kullanıcıya
// "Gelen dosya isteği" olarak göstermez.
func MakineDosyasiMi(ad string) bool {
	ad = path.Base(strings.ReplaceAll(ad, "\\", "/"))
	if !strings.HasSuffix(ad, ".pack") {
		return false
	}
	for _, onek := range []string{"projeag-", "projeacik-", "aynaya-", "aynadan-"} {
		if strings.HasPrefix(ad, onek) {
			return true
		}
	}
	return false
}
