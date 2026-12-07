package hesap

import (
	"errors"
	"testing"
)

func TestGuc(t *testing.T) {
	durumlar := []struct {
		sifre string
		puan  int
	}{
		{"", 0},
		{"kisa", 1},
		{"abcdefgh", 1},
		{"abcdefghijkl", 2},
		{"Abcdef12", 2},
		{"abcdefghijklmnop", 3},
		{"Abcdefghij12!xyz", 4},
	}
	for _, d := range durumlar {
		if p, _ := Guc(d.sifre); p != d.puan {
			t.Errorf("Guc(%q) = %d, beklenen %d", d.sifre, p, d.puan)
		}
	}
}

func TestYeniSifreDenetle(t *testing.T) {
	durumlar := []struct {
		sifre, tekrar, ad string
		hata              error
	}{
		{"", "", "", SifreBos},
		{"Ab1!", "Ab1!", "", SifreKisa},
		{"Umut1234!", "Umut1234?", "", SifreEslesmiyor},
		{"abcdxyzq", "abcdxyzq", "", SifreZayif},
		{"12345678", "12345678", "", SifreZayif},
		{"123456789012", "123456789012", "", SifreYaygin},
		{"qwertyuiopas", "qwertyuiopas", "", SifreYaygin},
		{"aaaaaaaaaaaa", "aaaaaaaaaaaa", "", SifreYaygin},
		{"Password123!", "Password123!", "", SifreYaygin},
		{"P@ssw0rd2024", "P@ssw0rd2024", "", SifreYaygin},
		{"Galatasaray1905", "Galatasaray1905", "", SifreYaygin},
		{"Abc12345", "Abc12345", "", SifreYaygin},
		{"Mehmet.Kaya42", "Mehmet.Kaya42", "mehmet", SifreAdIceriyor},
		{"Umut1234!", "Umut1234!", "Deneme", nil},
		{"mavi deniz kenari", "mavi deniz kenari", "Umut", nil},
		{"Kx9!vRt2", "Kx9!vRt2", "", nil},
	}
	for _, d := range durumlar {
		err := YeniSifreDenetle(d.sifre, d.tekrar, d.ad)
		if !errors.Is(err, d.hata) {
			t.Errorf("YeniSifreDenetle(%q, ad %q) = %v, beklenen %v", d.sifre, d.ad, err, d.hata)
		}
	}
}

func TestSifreHatasiMetni(t *testing.T) {
	for _, h := range []SifreHatasi{SifreBos, SifreKisa, SifreEslesmiyor, SifreZayif, SifreYaygin, SifreAdIceriyor} {
		if h.Error() == "" {
			t.Errorf("%d: boş metin", h)
		}
	}
}

// TestVarOlanSifreDenetle: diğer cihazda zaten kullanılan şifre için güç
// kuralı aranmaz (o şifre kural gelmeden belirlenmiş olabilir); yalnızca
// eski kural (en az 8 karakter) ve tekrarıyla aynı olması.
func TestVarOlanSifreDenetle(t *testing.T) {
	durumlar := []struct {
		sifre, tekrar string
		hata          error
	}{
		{"", "", SifreBos},
		{"Ab1!", "Ab1!", SifreKisa},
		{"umut1995", "umut1996", SifreEslesmiyor},
		{"umut1995", "umut1995", nil},
		{"12345678", "12345678", nil},
		{"Kx9!vRt2", "Kx9!vRt2", nil},
	}
	for _, d := range durumlar {
		if err := VarOlanSifreDenetle(d.sifre, d.tekrar); !errors.Is(err, d.hata) {
			t.Errorf("VarOlanSifreDenetle(%q, %q) = %v, beklenen %v", d.sifre, d.tekrar, err, d.hata)
		}
	}
}
