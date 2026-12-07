package hesap

// kimlik_yanit.go — AND açıkken bu cihazın, kimliği kurtarma koduyla geri
// yükleyen yeni bir cihaza (ör. telefona) adı ve şifreli kimlik dosyasını
// vermesi (protokol: esle/kimlik.go). Yeni cihaz ancak aynı kimliğin özel
// anahtarıyla kanıt üretebildiğinde paket gider; onay sorulmaz.

import (
	"os"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/esle"
)

// KimlikYanitlayici, id için yanıtlayıcıyı açar; paket her istekte
// dosya'daki (bu cihazdaki identity.dat) şifreli kimliği, kimliğin o anki
// adını ve bu cihazın adını taşır. ayarla (nil olabilir) testlerin
// dinleme adresini ve keşfi değiştirmesi içindir. Çağıran, AND kapanırken
// Kapat'ı çağırır.
func KimlikYanitlayici(id *stdcrypto.Identity, dosya string, ayarla func(*esle.KimlikAyar)) (*esle.KimlikYanitlayici, error) {
	cihaz := CihazAdi()
	ayar := esle.KimlikAyar{Anahtar: id.PrivateKey(), CihazAdi: cihaz, Paket: func() (esle.Paket, error) {
		blob, err := os.ReadFile(dosya)
		if err != nil {
			return esle.Paket{}, err
		}
		return esle.Paket{Kimlik: blob, Ad: id.Name(), Gonderen: cihaz}, nil
	}}
	if ayarla != nil {
		ayarla(&ayar)
	}
	return esle.KimlikYanitlayiciBaslat(ayar)
}
