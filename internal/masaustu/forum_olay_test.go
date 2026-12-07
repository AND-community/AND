package masaustu

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// TestOlaylar_BaskaCihazdaSilinenKonuArayuzeIletilir: konu bu cihazın
// arayüzünden değil de ağdan (aynı hesabın telefonu, yazarı ya da bir
// moderatör) silinince de arayüze anında "forum/silindi" olayı gider;
// telefon ve bilgisayar ekranı yenilenmeden konu listeden kalkar. (Eskiden
// yalnızca yeni konu ve yanıt iletiliyordu: silinen konu, ekran elle
// yenilenene dek listede kalıyordu.)
func TestOlaylar_BaskaCihazdaSilinenKonuArayuzeIletilir(t *testing.T) {
	d, f := cekirdekli(t)
	c := d.u.yayin.abone()
	defer d.u.yayin.birak(c)
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()
	go d.u.olaylariIlet(ctx, d.u.cek.Load())

	p, err := f.CreatePost(ctx, "Genel", "Silinecek konu", "metin")
	if err != nil {
		t.Fatal(err)
	}
	// Arayüzün silme ucu kullanılmaz: silme ağdan gelmiş gibi doğrudan
	// forumdan kaldırılır.
	if err := f.DeletePost(p.ID); err != nil {
		t.Fatal(err)
	}

	zaman := time.After(3 * time.Second)
	for {
		select {
		case o := <-c:
			if o.tur != "forum" {
				continue
			}
			var v map[string]string
			if err := json.Unmarshal(o.veri, &v); err != nil {
				t.Fatal(err)
			}
			if v["tur"] == "silindi" {
				if v["konu"] != p.ID {
					t.Fatalf("silindi olayı yanlış konu için: %v", v)
				}
				return
			}
		case <-zaman:
			t.Fatal("ağdan silinen konu için arayüze silindi olayı gelmedi")
		}
	}
}
