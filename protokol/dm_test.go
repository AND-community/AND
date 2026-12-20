package protokol

import "testing"

func TestMakineIletisiMi(t *testing.T) {
	for metin, beklenen := range map[string]bool{
		"AND-PROJEAG/1|eyJ0aXAiOiJkYXZldCJ9": true,
		"AND-PROJEAG/2|":                     true, // sonraki sürümler de makine mesajıdır
		"merhaba":                            false,
		"":                                   false,
		" AND-PROJEAG/1|x":                   false, // başında boşluk: bir insan yazmış
		"and-projeag/1|x":                    false,
		"AND-PROJEAG":                        false,
	} {
		if got := MakineIletisiMi(metin); got != beklenen {
			t.Errorf("MakineIletisiMi(%q) = %v; %v beklenirdi", metin, got, beklenen)
		}
	}
}

func TestMakineDosyasiMi(t *testing.T) {
	for ad, beklenen := range map[string]bool{
		"projeag-d7dd96b89b5020d1-4210c5e1d65ce659-17977813565285d6da2fb.pack": true,
		"projeacik-abc-def.pack":                                                true,
		"aynaya-0123456789abcdef-fedcba9876543210.pack":                         true,
		"aynadan-0123456789abcdef-fedcba9876543210.pack":                        true,
		`C:\tmp\projeag-g1-p1-1.pack`:                                           true,
		"/tmp/aynadan-g1-1.pack":                                                true,
		"rapor.pdf":                                                             false,
		"projeag-not.txt":                                                       false,
		"foto.pack":                                                             false,
		"":                                                                      false,
	} {
		if got := MakineDosyasiMi(ad); got != beklenen {
			t.Errorf("MakineDosyasiMi(%q) = %v; %v beklenirdi", ad, got, beklenen)
		}
	}
}
