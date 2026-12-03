package giris

import (
	"regexp"
	"testing"
)

func TestKodUret_Bicim(t *testing.T) {
	re := regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{4}-[0-9A-HJKMNP-TV-Z]{4}$`)
	gorulen := map[string]bool{}
	for range 200 {
		k := KodUret()
		if !re.MatchString(k) {
			t.Fatalf("kod biçimi: %q", k)
		}
		gorulen[k] = true
	}
	if len(gorulen) < 199 {
		t.Errorf("200 koddan yalnızca %d tanesi farklı", len(gorulen))
	}
}

func TestKodNormalize(t *testing.T) {
	for _, v := range []struct {
		girdi, normal string
		ok            bool
	}{
		{"k7q4 m2xd", "K7Q4M2XD", true},
		{"K7Q4-M2XD", "K7Q4M2XD", true},
		{"O0I1-L000", "00111000", true},
		{"o0il-l000", "00111000", true},
		{"K7Q4-M2X", "", false},
		{"K7Q4-M2XD9", "", false},
		{"K7Q4-M2XU", "", false}, // U Crockford alfabesinde yok
		{"", "", false},
	} {
		n, ok := KodNormalize(v.girdi)
		if n != v.normal || ok != v.ok {
			t.Errorf("KodNormalize(%q) = %q, %v; beklenen %q, %v", v.girdi, n, ok, v.normal, v.ok)
		}
	}
	// Üretilen her kod normalleşir.
	k := KodUret()
	if n, ok := KodNormalize(k); !ok || len(n) != 8 {
		t.Errorf("üretilen kod normalleşmedi: %q → %q %v", k, n, ok)
	}
}
