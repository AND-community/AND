package forum

// kurucu_korumasi_test.go — moderatörler kurucunun konularını ve yanıtlarını
// ağ düzeyinde de silemez; hedefi henüz gelmemiş moderatör silmesi, yazar
// belli olana dek bekletilir.

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"

	"github.com/lucian95511/and/internal/moderation"
)

// kurucuVeModerator, kurucu anahtarını ayarlar ve bir moderatör kimliğiyle
// sertifikasını döner.
func kurucuVeModerator(t *testing.T) (kurucuPub ed25519.PublicKey, kurucuPriv, modPriv ed25519.PrivateKey, cert moderation.ModeratorCert) {
	t.Helper()
	kurucuPub, kurucuPriv = withTestFounderKey(t)
	modPub, modPriv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	cert = moderation.SignModeratorCert(kurucuPriv, hex.EncodeToString(modPub), time.Time{}, true)
	return kurucuPub, kurucuPriv, modPriv, cert
}

func TestModeratorKurucununKonusunuSilemez(t *testing.T) {
	kurucuPub, kurucuPriv, modPriv, cert := kurucuVeModerator(t)
	f := newTestForumWithModerator(t)
	p := storeTestPost(f, kurucuPub, kurucuPriv)
	r := newSignedReply(kurucuPriv, kurucuPub, p.ID, "kurucunun yanıtı")
	f.storeReply(r)

	for _, id := range []string{r.ID, p.ID} {
		d := SignModeratorDelete(modPriv, cert, id, "")
		if f.applyModDelete(&d) {
			t.Fatalf("moderatör kurucunun içeriğini (%s) silememeli", id)
		}
	}
	if f.PostByID(p.ID) == nil || f.ReplyByID(r.ID) == nil {
		t.Fatal("kurucunun konusu ve yanıtı yerinde kalmalıydı")
	}

	// Kurucunun kendisi silebilir.
	d := SignFounderDelete(kurucuPriv, r.ID, "")
	if !f.applyModDelete(&d) || f.ReplyByID(r.ID) != nil {
		t.Fatal("kurucu kendi yanıtını silebilmeli")
	}
}

// Hedef henüz gelmemişken gelen moderatör silmesi: içerik kurucununsa
// saklanır, başkasınınsa hiç saklanmaz.
func TestModeratorSilmesiHedefGelenceBekler(t *testing.T) {
	kurucuPub, kurucuPriv, modPriv, cert := kurucuVeModerator(t)
	f := newTestForumWithModerator(t)

	uyePub, uyePriv := genPostKey(t)
	uyeninKonusu := newSignedPost(uyePriv, uyePub, "Genel", "üye", "gövde")
	kurucununKonusu := newSignedPost(kurucuPriv, kurucuPub, "Genel", "kurucu", "gövde")

	for _, id := range []string{uyeninKonusu.ID, kurucununKonusu.ID} {
		d := SignModeratorDelete(modPriv, cert, id, "")
		if !f.applyModDelete(&d) {
			t.Fatalf("hedefi bilinmeyen moderatör silmesi bekletilmek üzere kabul edilmeliydi (%s)", id)
		}
	}
	f.storePost(kurucununKonusu)
	f.storePost(uyeninKonusu)
	if f.PostByID(kurucununKonusu.ID) == nil {
		t.Fatal("moderatör silmesi sonradan gelen kurucu konusunu engellememeli")
	}
	if f.PostByID(uyeninKonusu.ID) != nil {
		t.Fatal("bekleyen moderatör silmesi sonradan gelen üye konusuna uygulanmalıydı")
	}
	f.mu.RLock()
	_, tombstone := f.deleted[uyeninKonusu.ID]
	_, kurucuTombstone := f.deleted[kurucununKonusu.ID]
	f.mu.RUnlock()
	if !tombstone || kurucuTombstone {
		t.Fatalf("tombstone yalnızca üye konusunda olmalı (üye=%v kurucu=%v)", tombstone, kurucuTombstone)
	}

	// Yanıt için de aynı.
	y := newSignedReply(uyePriv, uyePub, kurucununKonusu.ID, "üyenin yanıtı")
	d := SignModeratorDelete(modPriv, cert, y.ID, "")
	f.applyModDelete(&d)
	f.storeReply(y)
	if f.ReplyByID(y.ID) != nil {
		t.Fatal("bekleyen moderatör silmesi sonradan gelen yanıta uygulanmalıydı")
	}
}

// Bekletilen silmenin sertifikası içerik gelmeden iptal edilirse silme
// uygulanmaz.
func TestBekleyenModSilmesiIptaldenSonraUygulanmaz(t *testing.T) {
	_, kurucuPriv, modPriv, cert := kurucuVeModerator(t)
	f := newTestForumWithModerator(t)
	uyePub, uyePriv := genPostKey(t)
	p := newSignedPost(uyePriv, uyePub, "Genel", "üye", "gövde")

	d := SignModeratorDelete(modPriv, cert, p.ID, "")
	f.applyModDelete(&d)
	topic, ctx := newSoloTopic(t, "test/bekleyen-iptal")
	if err := f.mod.Load().IssueRevoke(ctx, topic, moderation.SignRevoke(kurucuPriv, cert.ModeratorKey)); err != nil {
		t.Fatalf("iptal uygulanmalıydı: %v", err)
	}
	f.storePost(p)
	if f.PostByID(p.ID) == nil {
		t.Fatal("iptal edilmiş moderatörün bekleyen silmesi uygulanmamalı")
	}
}

// Açılışta silme kayıtları yeniden doğrulanır: ağın kurucusuna dayanmayan
// bir "kurucu" silmesi (eski sürümlerde herkes kendi düğümünde kurucuydu)
// atılır; geçerli kurucu, moderatör ve yazar silmeleri kalır.
func TestYuklemedeGecersizKurucuSilmesiAtilir(t *testing.T) {
	_, kurucuPriv, modPriv, cert := kurucuVeModerator(t)
	_, sahteKurucuPriv := genPostKey(t)
	yazarPub, yazarPriv := genPostKey(t)

	sahte := SignFounderDelete(sahteKurucuPriv, "sahte-konu", "")
	gercek := SignFounderDelete(kurucuPriv, "kurucu-sildi", "")
	moderator := SignModeratorDelete(modPriv, cert, "moderator-sildi", "")
	kendi := &DeleteMsg{PostID: "yazar-sildi", AuthorKey: hex.EncodeToString(yazarPub), DeletedAt: time.Now().UTC()}
	kendi.Sig = hex.EncodeToString(ed25519.Sign(yazarPriv, deleteMsgPayload(kendi)))

	f := newTestForum(t)
	for _, v := range []any{sahte, gercek, moderator, kendi} {
		js, _ := json.Marshal(v)
		var id struct {
			PostID string `json:"post_id"`
		}
		_ = json.Unmarshal(js, &id)
		if err := f.db.InsertTombstone(id.PostID, string(js)); err != nil {
			t.Fatal(err)
		}
	}
	f.mu.Lock()
	f.deleted = map[string]struct{}{}
	f.posts, f.byID, f.replies = nil, map[string]*Post{}, map[string][]*Reply{}
	f.mu.Unlock()
	if err := f.load(); err != nil {
		t.Fatal(err)
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if _, ok := f.deleted["sahte-konu"]; ok {
		t.Fatal("kurucuya dayanmayan silme atılmalıydı")
	}
	for _, id := range []string{"kurucu-sildi", "moderator-sildi", "yazar-sildi"} {
		if _, ok := f.deleted[id]; !ok {
			t.Fatalf("geçerli silme (%s) korunmalıydı", id)
		}
	}
	kalan, _ := f.db.AllTombstoneJSON()
	if len(kalan) != 3 {
		t.Fatalf("veritabanında 3 geçerli silme kalmalıydı, var: %d", len(kalan))
	}
}
