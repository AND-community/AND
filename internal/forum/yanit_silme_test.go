package forum

// yanit_silme_test.go — kurucu ve moderatörün yanıt (yorum) silmesi: aynı
// ModDeleteMsg, kimliği bir yanıtınki olduğunda o yanıtı kaldırır.

import (
	"crypto/ed25519"
	"encoding/hex"
	"path/filepath"
	"testing"
	"time"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/moderation"

	"github.com/libp2p/go-libp2p/core/peer"
)

func newSignedReply(priv ed25519.PrivateKey, pub ed25519.PublicKey, postID, body string) *Reply {
	r := &Reply{
		PostID:     postID,
		AuthorName: "yanitlayan",
		AuthorKey:  hex.EncodeToString(pub),
		Body:       body,
		CreatedAt:  time.Now().UTC(),
	}
	r.ID = deriveReplyID(r)
	r.Sig = hex.EncodeToString(ed25519.Sign(priv, replyPayload(r)))
	return r
}

func TestApplyModDelete_KurucuYanitSiler(t *testing.T) {
	_, kurucuPriv := withTestFounderKey(t)
	f := newTestForumWithModerator(t)
	yazarPub, yazarPriv := genPostKey(t)
	p := storeTestPost(f, yazarPub, yazarPriv)
	digerPub, digerPriv := genPostKey(t)
	r := newSignedReply(digerPriv, digerPub, p.ID, "kötü yorum")
	kalan := newSignedReply(yazarPriv, yazarPub, p.ID, "iyi yorum")
	f.storeReply(r)
	f.storeReply(kalan)

	d := SignFounderDelete(kurucuPriv, r.ID, "")
	if !f.applyModDelete(&d) {
		t.Fatal("kurucunun yanıt silmesi kabul edilmeliydi")
	}
	if f.PostByID(p.ID) == nil {
		t.Fatal("yanıt silinirken konu silinmemeli")
	}
	yanitlar := f.Replies(p.ID)
	if len(yanitlar) != 1 || yanitlar[0].ID != kalan.ID {
		t.Fatalf("yalnızca silinen yanıt kalkmalıydı, kalanlar: %d", len(yanitlar))
	}
	if f.ReplyByID(r.ID) != nil {
		t.Fatal("silinen yanıt hâlâ bulunuyor")
	}
	select {
	case s := <-f.SilinenYanitlar():
		if s.ID != r.ID || s.PostID != p.ID {
			t.Fatalf("yanlış silme bildirimi: %+v", s)
		}
	default:
		t.Fatal("silinen yanıt bildirilmeliydi")
	}
	if _, yanitSayisi, _ := f.AuthorStats(r.AuthorKey); yanitSayisi != 0 {
		t.Fatalf("yazarın yanıt sayısı düşmeliydi, oldu: %d", yanitSayisi)
	}

	// Ağdan ya da senkrondan yeniden gelen yanıt saklanmamalı.
	f.storeReply(r)
	f.handleMessage(envJSON(t, envelope{Type: "reply", Reply: r}))
	if f.ReplyByID(r.ID) != nil {
		t.Fatal("silinen yanıt yeniden saklanmamalı")
	}
}

func TestApplyModDelete_ModeratorYanitSiler(t *testing.T) {
	_, kurucuPriv := withTestFounderKey(t)
	f := newTestForumWithModerator(t)
	yazarPub, yazarPriv := genPostKey(t)
	p := storeTestPost(f, yazarPub, yazarPriv)
	r := newSignedReply(yazarPriv, yazarPub, p.ID, "yorum")
	f.storeReply(r)

	modPub, modPriv := genPostKey(t)
	cert := moderation.SignModeratorCert(kurucuPriv, hex.EncodeToString(modPub), time.Time{}, true)
	d := SignModeratorDelete(modPriv, cert, r.ID, "")
	if !f.applyModDelete(&d) {
		t.Fatal("moderatörün yanıt silmesi kabul edilmeliydi")
	}
	if f.ReplyByID(r.ID) != nil {
		t.Fatal("yanıt silinmeliydi")
	}
}

func TestApplyModDelete_SertifikasizYanitSilemez(t *testing.T) {
	withTestFounderKey(t)
	f := newTestForumWithModerator(t)
	yazarPub, yazarPriv := genPostKey(t)
	p := storeTestPost(f, yazarPub, yazarPriv)
	r := newSignedReply(yazarPriv, yazarPub, p.ID, "yorum")
	f.storeReply(r)

	_, sahtePriv := genPostKey(t)
	d := SignFounderDelete(sahtePriv, r.ID, "")
	if f.applyModDelete(&d) {
		t.Fatal("kurucu olmayanın silmesi reddedilmeliydi")
	}
	if f.ReplyByID(r.ID) == nil {
		t.Fatal("yanıt yerinde kalmalıydı")
	}
}

// Silinen yanıt yeniden açılışta veritabanından geri gelmemeli; tombstone
// yanıttan önce ulaşmışsa yanıt hiç saklanmamalı.
func TestYanitSilme_KaliciVeOnceGelenTombstone(t *testing.T) {
	_, kurucuPriv := withTestFounderKey(t)
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	dbYolu := filepath.Join(t.TempDir(), "forum.db")
	f, err := New(id, nil, dbYolu)
	if err != nil {
		t.Fatal(err)
	}
	mod, err := moderation.New(t.TempDir(), peer.ID(""))
	if err != nil {
		t.Fatal(err)
	}
	f.SetModerator(mod)
	yazarPub, yazarPriv := genPostKey(t)
	p := storeTestPost(f, yazarPub, yazarPriv)
	r := newSignedReply(yazarPriv, yazarPub, p.ID, "silinecek")
	once := newSignedReply(yazarPriv, yazarPub, p.ID, "tombstone önce gelir")
	f.storeReply(r)

	d1 := SignFounderDelete(kurucuPriv, r.ID, "")
	d2 := SignFounderDelete(kurucuPriv, once.ID, "")
	if !f.applyModDelete(&d1) || !f.applyModDelete(&d2) {
		t.Fatal("silmeler kabul edilmeliydi")
	}
	f.storeReply(once)
	if f.ReplyByID(once.ID) != nil {
		t.Fatal("tombstone'u önceden gelen yanıt saklanmamalı")
	}
	_ = f.db.Close()

	f2, err := New(id, nil, dbYolu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f2.db.Close() })
	if f2.PostByID(p.ID) == nil {
		t.Fatal("konu yeniden açılışta yerinde olmalı")
	}
	if len(f2.Replies(p.ID)) != 0 {
		t.Fatal("silinen yanıtlar yeniden açılışta geri gelmemeli")
	}
}
