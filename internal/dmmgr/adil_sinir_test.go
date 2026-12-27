package dmmgr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lucian95511/and/internal/hizsiniri"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/protokol"
)

func sayac(b *Broker) map[string]int {
	m := map[string]int{}
	for _, r := range b.History() {
		m[r.PeerID]++
	}
	return m
}

// TestGecmis_YabanciGercekKonusmalariSilemez: herkes herkese özel mesaj
// yazabilir. Geçmiş dolunca en eski kayıt düşseydi, tanınmayan biri 500
// mesajla kullanıcının bütün konuşmalarını silebilirdi.
func TestGecmis_YabanciGercekKonusmalariSilemez(t *testing.T) {
	for ad, onEk := range map[string]string{"insan": "", "makine": protokol.DeltaXOnEki + "1|"} {
		t.Run(ad+"/tek yabancı", func(t *testing.T) {
			b := newBrokerForTest()
			t0 := time.Now().UTC()
			for i := range 100 {
				b.record(pluginapi.DMRecord{PeerID: "arkadas", Text: fmt.Sprint(onEk, i), At: t0, Outgoing: i == 0})
			}
			for i := range 2 * historyLimit {
				b.record(pluginapi.DMRecord{PeerID: "yabanci", Text: fmt.Sprint(onEk, i), At: t0})
			}
			if n := sayac(b)["arkadas"]; n != 100 {
				t.Fatalf("arkadaşla konuşmanın 100 mesajı kalmalı, %d kaldı", n)
			}
		})
		t.Run(ad+"/çok yabancı", func(t *testing.T) {
			b := newBrokerForTest()
			t0 := time.Now().UTC()
			sinir := historyLimit
			if onEk != "" {
				sinir = makineGecmisLimiti
			}
			eski := sinir - yabanciPayi
			for i := range eski {
				b.record(pluginapi.DMRecord{PeerID: "arkadas", Text: fmt.Sprint(onEk, i), At: t0, Outgoing: i%2 == 0})
			}
			for i := range 2 * historyLimit {
				b.record(pluginapi.DMRecord{PeerID: fmt.Sprint("yabanci", i), Text: onEk + "merhaba", At: t0})
			}
			s := sayac(b)
			if s["arkadas"] != eski {
				t.Fatalf("arkadaşla konuşmanın %d mesajı kalmalı, %d kaldı", eski, s["arkadas"])
			}
			if s[fmt.Sprint("yabanci", 2*historyLimit-1)] != 1 {
				t.Fatal("en son yabancının mesajı görünmeli")
			}
		})
	}
}

// TestGecmis_CokYazanDigerKonusmayiSilmez: tanıdıklar arasında da yer, en çok
// kaydı olan konuşmadan açılır.
func TestGecmis_CokYazanDigerKonusmayiSilmez(t *testing.T) {
	b := newBrokerForTest()
	t0 := time.Now().UTC()
	b.record(pluginapi.DMRecord{PeerID: "az", Text: "selam", At: t0, Outgoing: true})
	b.record(pluginapi.DMRecord{PeerID: "cok", Text: "selam", At: t0, Outgoing: true})
	for i := range 2 * historyLimit {
		b.record(pluginapi.DMRecord{PeerID: "cok", Text: fmt.Sprint(i), At: t0, Outgoing: i%10 == 0})
	}
	if sayac(b)["az"] != 1 {
		t.Fatal("az yazılan konuşma silinmemeli")
	}
}

// TestGelen_EsBasinaHizSiniri: bir eş hakkı bitince mesajları kaydedilmez;
// öbür eşler etkilenmez.
func TestGelen_EsBasinaHizSiniri(t *testing.T) {
	alici := newTestNode(t)
	bb := New(alici)
	bb.gelenSinir = hizsiniri.YeniKova(3, time.Hour)
	for g := range 2 {
		gonderen := newTestNode(t)
		if err := gonderen.Host.Connect(context.Background(), alici.Host.Peerstore().PeerInfo(alici.Host.ID())); err != nil {
			t.Fatal(err)
		}
		bg := New(gonderen)
		for i := range 6 {
			if err := bg.SendDM(context.Background(), alici.Host.ID().String(), "g", fmt.Sprintf("%d-%d", g, i)); err != nil && i < 3 {
				t.Fatal(err)
			}
		}
	}
	son := time.Now().Add(5 * time.Second)
	for len(bb.History()) < 6 && time.Now().Before(son) {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	if n := len(bb.History()); n != 6 {
		t.Fatalf("her göndericiden 3 mesaj kaydedilmeli, toplam %d", n)
	}
}

// TestKaydet_BirikenYazimlarBirlesir: bütün geçmiş her değişiklikte yeniden
// şifrelenip diske yazılır. Yazım sürerken biriken istekler tek yazımda
// birleşmeli, ama kayıt döndüğünde mesaj diskte olmalıdır.
func TestKaydet_BirikenYazimlarBirlesir(t *testing.T) {
	yol := filepath.Join(t.TempDir(), "dm.bin")
	anahtar := testAnahtari(t)
	b := New(newTestNode(t))
	if err := b.KaliciAc(yol, anahtar); err != nil {
		t.Fatal(err)
	}
	var yazim atomic.Int32
	eski := dosyayaYaz
	dosyayaYaz = func(yol string, veri []byte, izin os.FileMode) error {
		yazim.Add(1)
		return eski(yol, veri, izin)
	}
	t.Cleanup(func() { dosyayaYaz = eski })

	b.kayitMu.Lock() // süren bir yazım
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			b.record(pluginapi.DMRecord{PeerID: "p", Text: fmt.Sprint(i), At: time.Now()})
		})
	}
	for len(b.History()) < 50 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	b.kayitMu.Unlock()
	wg.Wait()
	if n := yazim.Load(); n > 5 {
		t.Fatalf("biriken 50 kayıt birkaç yazımda birleşmeli, %d yazım yapıldı", n)
	}
	b2 := New(newTestNode(t))
	if err := b2.KaliciAc(yol, anahtar); err != nil {
		t.Fatal(err)
	}
	if n := len(b2.History()); n != 50 {
		t.Fatalf("bütün mesajlar diskte olmalı: %d", n)
	}
}
