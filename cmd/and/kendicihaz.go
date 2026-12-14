package main

import (
	"crypto/ed25519"
	"log"

	"github.com/lucian95511/and/internal/hesap"
	"github.com/lucian95511/and/internal/kendicihaz"
)

// kendiCihazBaslat, kendi cihazlar kanalını (and-cihaz-v1) açar ve yerel
// keşfe verilecek portu ve ilan geri çağrısını döndürür. Açılamazsa günlüğe
// yazar ve nil döner: AND kanalsız çalışmayı sürdürür, eklentiler
// /api/v1/devices* uçlarında "etkin değil" yanıtı alır.
func kendiCihazBaslat(anahtar ed25519.PrivateKey, dir string) (*kendicihaz.Servis, int, func(string)) {
	s, err := kendicihaz.VeriKlasorundeBaslat(anahtar, dir, hesap.CihazAdi())
	if err != nil {
		log.Printf("kendi cihazlar kanalı başlatılamadı: %v", err)
		return nil, 0, nil
	}
	return s, s.Port(), s.Goruldu
}
