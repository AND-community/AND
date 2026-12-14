//go:build deltax

package mobile

// eklentiler_deltax.go — DeltaX'i mobil resmi eklenti kataloğuna katar.
//
// DeltaX ayrı bir depodadır (AND-community/DeltaX); Eklentiler/DeltaX'e
// klonlanınca mobil derleme onu "deltax" etiketiyle AND'ın sürecine katar:
//
//	gomobile bind -tags deltax ... ./mobile
//
// Etiket olmadan (DeltaX klonlanmamışken) mobil derleme onsuz sürer.

import deltax "github.com/lucian95511/and/Eklentiler/DeltaX/eklenti"

func init() {
	mobilGomuluListesi = append(mobilGomuluListesi, mobilResmiGomulu{manifest: deltax.Manifest, fabrika: deltax.New})
}
