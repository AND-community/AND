package forum

// yeni_dugum_silme_test.go — ağa yeni katılan bir düğüm ilk eşitlemede
// yazarın bütün eski silme kayıtlarını birden alır. Bunlar çoğunlukla bu
// düğüme hiç gelmemiş konulara aittir; yazarın saatlik silme kotasını
// doldurup az sonra yapılan GERÇEK bir silmeyi engellememeli.
//
// Kullanıcının yaşadığı: sanal makinede yeni açılan bir hesap ilk eşitlemede
// kurucunun 37 eski silmesini aldı; 20'si kotayı doldurdu ve kurucunun birkaç
// dakika sonra sildiği kendi konusu sanal makinede görünmeye devam etti.

import (
	"encoding/json"
	"fmt"
	"testing"
)

// gecmisSilmeler, yazarın bu düğüme hiç gelmemiş n konusunun silme kayıtları.
func gecmisSilmeler(t *testing.T, y silmeYazari, n int) []string {
	t.Helper()
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		_, js := y.konuVeSilme(t, i)
		out = append(out, js)
	}
	return out
}

func TestYeniDugum_GecmisSilmelerYeniSilmeyiEngellemez(t *testing.T) {
	yollar := []struct {
		ad   string
		ilet func(t *testing.T, f *Forum, d *DeleteMsg, js string)
	}{
		{"eşitleme, isteyen taraf", func(t *testing.T, f *Forum, d *DeleteMsg, js string) {
			f.senkronYanitiUygula(syncResponse{Tombstones: []string{js}})
		}},
		{"eşitleme, yanıtlayan taraf", func(t *testing.T, f *Forum, d *DeleteMsg, js string) {
			f.senkronYanitiHazirla(syncRequest{Tombstones: []string{js}}, 0)
		}},
		{"gossip", func(t *testing.T, f *Forum, d *DeleteMsg, js string) {
			f.handleMessage(envJSON(t, envelope{Type: "delete", Delete: d}))
		}},
	}
	for _, yol := range yollar {
		t.Run(yol.ad, func(t *testing.T) {
			f := newTestForum(t)
			y := yeniSilmeYazari(t)
			// İlk eşitleme: yazarın 37 eski silmesi, konuları bu düğümde yok.
			f.senkronYanitiUygula(syncResponse{Tombstones: gecmisSilmeler(t, y, 37)})

			p, js := y.konuVeSilme(t, 1000)
			f.storePost(p)
			var d DeleteMsg
			if err := json.Unmarshal([]byte(js), &d); err != nil {
				t.Fatal(err)
			}
			yol.ilet(t, f, &d, js)
			if f.PostByID(p.ID) != nil {
				t.Fatal("yazarın sildiği konu kaldı: eski silmeler kotayı doldurdu")
			}
			if f.rl.muted(y.key) {
				t.Fatal("yazar kendi konusunu sildiği için susturuldu")
			}
		})
	}
}

// Kurucu silmeleri ayrı bir kotaya ("mod:") sayılır ama aynı sorun vardı:
// kurucunun 20'den fazla eski silmesini ilk eşitlemede alan düğüm, kurucunun
// yeni silmesini bir saat boyunca reddediyordu.
func TestYeniDugum_GecmisKurucuSilmeleriYeniSilmeyiEngellemez(t *testing.T) {
	_, kurucuOzel := withTestFounderKey(t)
	f := newTestForumWithModerator(t)
	var gecmis []string
	for i := 0; i < 30; i++ {
		d := SignFounderDelete(kurucuOzel, fmt.Sprintf("%032x", i), "temizlik")
		js, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		gecmis = append(gecmis, string(js))
	}
	f.senkronYanitiUygula(syncResponse{Tombstones: gecmis})

	yazarPub, yazarOzel := genPostKey(t)
	p := storeTestPost(f, yazarPub, yazarOzel)
	d := SignFounderDelete(kurucuOzel, p.ID, "kural ihlali")
	f.handleMessage(envJSON(t, envelope{Type: "mod_delete", ModDelete: &d}))
	if f.PostByID(p.ID) != nil {
		t.Fatal("kurucunun sildiği konu kaldı: eski kurucu silmeleri kotayı doldurdu")
	}
}
