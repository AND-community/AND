// Package hesap, kimliğin (hesabın) iki arayüzün de paylaştığı güvenlik
// kurallarıdır: yeni şifrelerin denetimi, yanlış denemelerde bekletme,
// şifre değiştirme, bağlı cihazlar listesi ve ağdan öğrenilen görünen ad.
//
// Kurallar yalnızca yeni belirlenen şifrelere uygulanır; var olan bir
// şifreyle kilit açmak hiçbir zaman reddedilmez (eski sürümlerde belirlenmiş
// kısa şifreler de açmaya devam eder).
package hesap

import (
	_ "embed"
	"strings"
	"unicode"

	"github.com/lucian95511/and/dil"
)

// Guc, bir şifrenin kabaca ne kadar güçlü olduğudur (0–4) ve etkin dildeki
// etiketi: 8 karakterden kısası 1 ("çok kısa"); 8+ karakter 1 puandan
// başlar, 12+ ve 16+ karakter ile büyük/küçük harf, rakam, simgeden en az
// üçünü kullanmak birer puan ekler. Yalnızca yol gösteren basit bir ölçüt;
// yaygın şifreleri YeniSifreDenetle ayrıca yakalar.
func Guc(s string) (puan int, etiket string) {
	r := []rune(s)
	if len(r) == 0 {
		return 0, ""
	}
	if len(r) < 8 {
		return 1, dil.T("çok kısa")
	}
	var kucuk, buyuk, rakam, diger bool
	for _, c := range r {
		switch {
		case unicode.IsLower(c):
			kucuk = true
		case unicode.IsUpper(c):
			buyuk = true
		case unicode.IsDigit(c):
			rakam = true
		default:
			diger = true
		}
	}
	cesit := 0
	for _, v := range []bool{kucuk, buyuk, rakam, diger} {
		if v {
			cesit++
		}
	}
	puan = 1
	if len(r) >= 12 {
		puan++
	}
	if len(r) >= 16 {
		puan++
	}
	if cesit >= 3 {
		puan++
	}
	puan = min(puan, 4)
	return puan, []string{"", dil.T("zayıf"), dil.T("orta"), dil.T("iyi"), dil.T("güçlü")}[puan]
}

// SifreHatasi, yeni bir şifrenin neden kabul edilmediğidir. Metni okunduğu
// anda etkin dile çevrilir.
type SifreHatasi int

const (
	SifreBos SifreHatasi = iota + 1
	SifreKisa
	SifreEslesmiyor
	SifreZayif
	SifreYaygin
	SifreAdIceriyor
)

func (h SifreHatasi) Error() string {
	switch h {
	case SifreBos:
		return dil.T("şifre boş olamaz")
	case SifreKisa:
		return dil.T("şifre en az 8 karakter olmalı")
	case SifreEslesmiyor:
		return dil.T("şifreler eşleşmiyor")
	case SifreZayif:
		return dil.T("şifre çok zayıf: en az 12 karakter kullan ya da büyük harf, küçük harf, rakam ve simgeden üçünü karıştır")
	case SifreYaygin:
		return dil.T("bu şifre çok yaygın ya da kolay tahmin edilir; başka bir şifre seç")
	case SifreAdIceriyor:
		return dil.T("şifre görünen adını içermemeli")
	}
	return dil.T("şifre kabul edilmedi")
}

// YeniSifreDenetle, yeni belirlenen bir şifreyi denetler: boş olmamalı, en
// az 8 karakter olmalı, tekrarıyla eşleşmeli, gücü en az "orta" olmalı,
// yaygın ya da kalıp bir şifre olmamalı ve görünen adı içermemeli.
func YeniSifreDenetle(sifre, tekrar, ad string) error {
	switch {
	case sifre == "":
		return SifreBos
	case len([]rune(sifre)) < 8:
		return SifreKisa
	case sifre != tekrar:
		return SifreEslesmiyor
	}
	if p, _ := Guc(sifre); p < 2 {
		return SifreZayif
	}
	if yaygin(sifre) {
		return SifreYaygin
	}
	if a := strings.ToLower(strings.TrimSpace(ad)); len([]rune(a)) >= 3 && strings.Contains(strings.ToLower(sifre), a) {
		return SifreAdIceriyor
	}
	return nil
}

// VarOlanSifreDenetle, kullanıcının diğer cihazında zaten kullandığı bir
// şifreyi bu cihazda da kullanmak istediği durumdur (kurtarma koduyla geri
// yüklerken "diğer cihazımdaki şifreyi kullan"). O şifre güç kuralı
// gelmeden belirlenmiş olabilir ve bu cihaz onu diğer cihazla
// karşılaştıramaz; bu yüzden yalnızca eski kural (en az 8 karakter) ve
// yazım hatasına karşı tekrarıyla aynı olması aranır.
func VarOlanSifreDenetle(sifre, tekrar string) error {
	switch {
	case sifre == "":
		return SifreBos
	case len([]rune(sifre)) < 8:
		return SifreKisa
	case sifre != tekrar:
		return SifreEslesmiyor
	}
	return nil
}

//go:embed yaygin.txt
var yayginMetni string

// yayginKelimeler, şifrelerde en sık kullanılan kelimelerdir (yaygin.txt);
// sonlarına rakam ya da simge eklemek onları güçlendirmez.
var yayginKelimeler = func() map[string]bool {
	m := map[string]bool{}
	for s := range strings.SplitSeq(yayginMetni, "\n") {
		if s = strings.TrimSpace(strings.ToLower(s)); s != "" && !strings.HasPrefix(s, "#") {
			m[s] = true
		}
	}
	return m
}()

// klavyeDizileri, klavyede yan yana duran tuşlardır (Q ve F klavye, ileri
// ve geri); bunların bir parçası olan şifreler kalıptır.
var klavyeDizileri = func() []string {
	ileri := []string{
		"qwertyuiopasdfghjklzxcvbnm",
		"qwertyuıopğüasdfghjklşizxcvbnmöç",
		"fgğıodrnhpqwxuieaütkmlyşjövcçzsb",
		"1qaz2wsx3edc4rfv5tgb6yhn7ujm8ik9ol0p",
		"01234567890123456789",
		"abcdefghijklmnopqrstuvwxyzabc",
	}
	var hepsi []string
	for _, s := range ileri {
		r := []rune(s)
		for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
			r[i], r[j] = r[j], r[i]
		}
		hepsi = append(hepsi, s, string(r))
	}
	return hepsi
}()

// leet, harflerin yerine konan simge ve rakamların çözümüdür (p@ssw0rd).
var leet = strings.NewReplacer("@", "a", "4", "a", "0", "o", "1", "i", "!", "i", "3", "e", "$", "s", "5", "s", "7", "t")

// yaygin, şifrenin tahmin listelerinin başında yer alan bir kalıp olup
// olmadığıdır: yaygın kelime (başında/sonunda rakam ve simgeyle de),
// klavye ya da alfabe dizisi, tek ya da iki karakterin tekrarı.
func yaygin(sifre string) bool {
	s := strings.ToLower(sifre)
	if yayginKelimeler[s] || kalip(s) {
		return true
	}
	// Baştaki ve sondaki rakam/simgeler atılır (@ ve $ harf yerine
	// geçebildiği için kalır), kalan kök çözülür: Password123!, P@ssw0rd2024.
	kok := strings.TrimFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && r != '@' && r != '$'
	})
	if kok == "" {
		return false
	}
	cozulmus := leet.Replace(kok)
	return yayginKelimeler[kok] || yayginKelimeler[cozulmus] || kalip(kok) || kalip(cozulmus)
}

// kalip, metnin tek başına bir dizi ya da tekrar olup olmadığıdır.
func kalip(s string) bool {
	r := []rune(s)
	if len(r) < 3 {
		return false
	}
	farkli := map[rune]bool{}
	for _, c := range r {
		farkli[c] = true
	}
	if len(farkli) <= 2 {
		return true
	}
	for _, d := range klavyeDizileri {
		if strings.Contains(d, s) {
			return true
		}
	}
	return false
}
