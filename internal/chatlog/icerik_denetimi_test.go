package chatlog

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestSahteKimlikliMesaj: kimliği içeriğinden türemeyen mesaj reddedilir;
// yoksa biri başkasının mesajının kimliğiyle kendi mesajını imzalayıp
// gerçeğinin önüne geçebilir ve gerçek mesaj "zaten var" diye atlanırdı.
func TestSahteKimlikliMesaj(t *testing.T) {
	noRLCooldown(t)
	for _, yol := range []string{"canlı", "senkron"} {
		t.Run(yol, func(t *testing.T) {
			s, _ := newTestStore(t)
			pub, priv := genKey(t)
			gercek := signedMessage(priv, pub, "gerçek", time.Now().UTC())
			sPub, sPriv := genKey(t)
			sahte := signedMessage(sPriv, sPub, "sahte", time.Now().UTC())
			sahte.ID = gercek.ID
			sahte.Sig = hex.EncodeToString(ed25519.Sign(sPriv, payload(sahte)))
			for _, m := range []*Message{sahte, gercek} {
				if yol == "canlı" {
					s.handleMessage(mustJSON(t, m))
				} else {
					s.senkronYanitiUygula(syncResponse{Messages: []*Message{m}})
				}
			}
			if hepsi := s.All(); len(hepsi) != 1 || hepsi[0].Text != "gerçek" {
				t.Fatalf("yalnızca gerçek mesaj saklanmalı, %d mesaj var", len(hepsi))
			}
		})
	}
}

// TestUzunYazarAdi: yazar adı imzalı değildir ve eşitlemede 16 MB'a dek
// çıkabilirdi; sınırı aşan mesaj saklanmaz.
func TestUzunYazarAdi(t *testing.T) {
	s, _ := newTestStore(t)
	pub, priv := genKey(t)
	m := signedMessage(priv, pub, "metin", time.Now().UTC())
	m.AuthorName = strings.Repeat("a", 1<<20)
	s.senkronYanitiUygula(syncResponse{Messages: []*Message{m}})
	if n := len(s.All()); n != 0 {
		t.Fatal("uzun adlı mesaj reddedilmeli")
	}
}

// TestHizKayitlari_BellekSiniri: süresi dolmuş yazar kayıtları bellekten de
// kalkar.
func TestHizKayitlari_BellekSiniri(t *testing.T) {
	s, _ := newTestStore(t)
	s.dataDir = t.TempDir()
	eski := time.Now().Add(-3 * time.Hour)
	for i := range enFazlaBosYazar + 500 {
		s.authors[fmt.Sprintf("yazar-%d", i)] = &authorBucket{FirstSeen: eski, MessageTimes: []time.Time{eski}}
	}
	s.authors["etkin"] = &authorBucket{FirstSeen: eski, MessageTimes: []time.Time{time.Now()}}
	s.saveRates()
	if n := len(s.authors); n > enFazlaBosYazar || s.authors["etkin"] == nil {
		t.Fatalf("yalnızca boş kayıtlar silinmeli, %d kaldı", n)
	}
}
