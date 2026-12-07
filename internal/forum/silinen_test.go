package forum

// silinen_test.go — DeletedPosts kanalı: bir konu bu düğümden hangi yoldan
// kaldırılırsa kaldırılsın (yazarın ağdan gelen silmesi, moderatör silmesi,
// yerel kaldırma, süre dolumu) kimliği kanala düşer. Masaüstü/telefon
// arayüzü ve TUI silinen konuyu bu sayede yenileme beklemeden kaldırır.
// (Eskiden yalnızca yeni konu ve yanıt bildiriliyordu: bir cihazda silinen
// konu diğer cihazın ekranında elle yenilenene dek kalıyordu.)

import (
	"encoding/hex"
	"testing"
	"time"
)

func silinenBekle(t *testing.T, f *Forum, id string) {
	t.Helper()
	select {
	case got := <-f.DeletedPosts():
		if got != id {
			t.Fatalf("silinen konu = %q, %q bekleniyordu", got, id)
		}
	default:
		t.Fatalf("%q kaldırıldı ama DeletedPosts'a bildirilmedi", id)
	}
}

func silinenYok(t *testing.T, f *Forum) {
	t.Helper()
	select {
	case got := <-f.DeletedPosts():
		t.Fatalf("hiçbir konu kaldırılmadı ama %q bildirildi", got)
	default:
	}
}

func TestDeletedPosts_YazarinAgdanGelenSilmesi(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	p := newSignedPost(priv, pub, "Go", "Başlık", "İçerik")
	f.handleMessage(envJSON(t, envelope{Type: "post", Post: p}))

	d := newSignedDelete(t, priv, hex.EncodeToString(pub), p.ID)
	f.handleMessage(envJSON(t, envelope{Type: "delete", Delete: d}))

	silinenBekle(t, f, p.ID)
	// Aynı silme tekrar gelirse (gossip yankısı, senkron) yeniden bildirilmez.
	f.handleMessage(envJSON(t, envelope{Type: "delete", Delete: d}))
	silinenYok(t, f)
}

func TestDeletedPosts_ModeratorSilmesi(t *testing.T) {
	_, founderPriv := withTestFounderKey(t)
	f := newTestForumWithModerator(t)
	authorPub, authorPriv := genPostKey(t)
	p := storeTestPost(f, authorPub, authorPriv)

	md := SignFounderDelete(founderPriv, p.ID, "kötüye kullanım")
	if !f.applyModDelete(&md) {
		t.Fatal("kurucu silmesi kabul edilmeliydi")
	}
	silinenBekle(t, f, p.ID)
}

func TestDeletedPosts_YerelKaldirma(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	p := storeTestPost(f, pub, priv)

	if err := f.DeletePost(p.ID); err != nil {
		t.Fatal(err)
	}
	silinenBekle(t, f, p.ID)
}

func TestDeletedPosts_SuresiDolanKonu(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	p := newSignedPost(priv, pub, "Go", "Eski", "İçerik")
	p.ExpiresAt = time.Now().Add(-time.Minute)
	f.storePost(p)

	f.cleanup()

	if f.PostByID(p.ID) != nil {
		t.Fatal("süresi dolan konu temizlenmeliydi")
	}
	silinenBekle(t, f, p.ID)
}

// Henüz gelmemiş bir konu için silme talebi ve tombstone'lu konunun geç
// gelmesi ekrandan hiçbir şey kaldırmaz: bildirim de olmamalı.
func TestDeletedPosts_GorunmeyenKonuBildirilmez(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	p := newSignedPost(priv, pub, "Go", "Başlık", "İçerik")

	d := newSignedDelete(t, priv, hex.EncodeToString(pub), p.ID)
	f.handleMessage(envJSON(t, envelope{Type: "delete", Delete: d}))
	f.handleMessage(envJSON(t, envelope{Type: "post", Post: p}))

	if f.PostByID(p.ID) != nil {
		t.Fatal("silme talebi önce gelen konu saklanmamalı")
	}
	silinenYok(t, f)
}
