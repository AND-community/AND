package filemgr

import "github.com/lucian95511/and/dil"

// aktarimHatasi, kullanıcıya gösterilen bir gönderim hatasıdır; metni
// gösterildiği andaki arayüz diline çevrilir.
type aktarimHatasi string

func (h aktarimHatasi) Error() string { return dil.T(string(h)) }

var (
	// ErrKabulEdilmedi: alıcı reddetti, yanıtlamadı ya da onayı gösterecek
	// bir eklentisi açık değil.
	ErrKabulEdilmedi error = aktarimHatasi(dil.K("karşı taraf dosyayı kabul etmedi"))
	// ErrRoleSiniri: alıcıya yalnızca röle üzerinden ulaşılıyor ve röle bu
	// kadar veri geçirmiyor.
	ErrRoleSiniri error = aktarimHatasi(dil.K("karşı tarafa yalnızca röle üzerinden ulaşılıyor ve dosya rölenin veri sınırını aşıyor; doğrudan bağlantı kurulunca yeniden dene"))
	// ErrDosyaDegisti: kaynak dosya okunurken değişti.
	ErrDosyaDegisti error = aktarimHatasi(dil.K("dosya gönderilirken değişti; yeniden gönder"))
	// ErrDogrulanmadi: bütün parçalar gitti ama alıcı dosyayı kaydettiğini
	// doğrulamadı.
	ErrDogrulanmadi error = aktarimHatasi(dil.K("karşı taraf dosyayı kaydettiğini doğrulamadı"))
)
