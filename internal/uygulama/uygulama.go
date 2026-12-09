package uygulama

// uygulama.go — AND'ı işletim sisteminde tam bir masaüstü uygulaması
// (kurulum dizini, Başlat menüsü / masaüstü kısayolları, başlangıçta açma,
// program kaldırma ve sürüm yenileme) olarak yöneten paket. Windows dışındaki
// sistemlerde Destekli() false döner.

// AppUserModelID, Windows görev çubuğu ve bildirimlerinin AND penceresini
// Başlat Menüsü/Masaüstü kısayollarıyla doğru gruplaması için kullanılan
// uygulama kimliğidir.
const AppUserModelID = "AND.Community.AND"

// DurumBilgisi, AND masaüstü uygulamasının sistemdeki kurulum durumudur.
type DurumBilgisi struct {
	Destekli           bool   `json:"destekli"`
	Kurulu             bool   `json:"kurulu"`
	KuruluYerden       bool   `json:"kuruluYerden"`
	BaslatMenuKisayolu bool   `json:"baslatMenuKisayolu"`
	MasaustuKisayolu   bool   `json:"masaustuKisayolu"`
	Baslangic          bool   `json:"baslangic"`
	Dizin              string `json:"dizin,omitempty"`
}

// KurSecenekleri, uygulama kurulumu sırasında uygulanacak seçeneklerdir.
type KurSecenekleri struct {
	Masaustu          bool
	BaslangicDegistir bool
	Baslangic         bool
}
