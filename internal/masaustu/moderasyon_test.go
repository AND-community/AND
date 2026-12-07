package masaustu

import (
	"crypto/ed25519"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/moderation"
)

// baskasininIcerigi, başka bir yazarın bir konusunu ve yanıtını içeren bir
// forum veritabanı hazırlar; dönen yolla açılan forum onları yükler.
func baskasininIcerigi(t *testing.T) (dbYolu, konu, yanit string) {
	t.Helper()
	baskasi, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	dbYolu = filepath.Join(t.TempDir(), "forum.db")
	bf, err := forum.New(baskasi, nil, dbYolu)
	if err != nil {
		t.Fatal(err)
	}
	p, err := bf.CreatePost(t.Context(), "Genel", "Başkasının konusu", "gövde")
	if err != nil {
		t.Fatal(err)
	}
	r, err := bf.CreateReply(t.Context(), p.ID, "başkasının yanıtı")
	if err != nil {
		t.Fatal(err)
	}
	if err := bf.Close(); err != nil {
		t.Fatal(err)
	}
	return dbYolu, p.ID, r.ID
}

// moderasyonlu, kurucu anahtarı kurucuHex olan bir ağda, kimliği id olan bir
// masaüstü uygulaması kurar; forumda başka bir yazarın konusu ve yanıtı vardır.
func moderasyonlu(t *testing.T, id *stdcrypto.Identity, kurucuHex string) (d *deneme, f *forum.Forum, konu, yanit string, mod *moderation.Moderator, modDizini string) {
	t.Helper()
	d = yeniDeneme(t)
	eski := moderation.FounderPubKeyHex
	moderation.FounderPubKeyHex = kurucuHex
	t.Cleanup(func() { moderation.FounderPubKeyHex = eski })
	modDizini = t.TempDir()
	mod, err := moderation.New(modDizini, peer.ID(""))
	if err != nil {
		t.Fatal(err)
	}
	dbYolu, konu, yanit := baskasininIcerigi(t)
	f, err = forum.New(id, nil, dbYolu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	f.SetModerator(mod)
	kurucu := kurucuHex == hex.EncodeToString(id.PublicKey())
	d.u.cek.Store(yeniCekirdek(d.u.dir, Cekirdek{
		Kimlik: id, Forum: f, Kurucu: kurucu,
		Moderasyon: YeniModerasyon(modDizini, mod, nil, id, kurucu, f),
	}))
	return d, f, konu, yanit, mod, modDizini
}

func yeniKimlik(t *testing.T) *stdcrypto.Identity {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestModerasyon_KurucuKonuVeYanitSiler(t *testing.T) {
	id := yeniKimlik(t)
	d, f, konu, yanit, _, _ := moderasyonlu(t, id, hex.EncodeToString(id.PublicKey()))

	o := jsonCoz(t, d.al("/api/forum/konu?id="+konu))
	if o["konu"].(map[string]any)["silinebilir"] != true {
		t.Fatalf("kurucu başkasının konusunu silebilmeli: %v", o["konu"])
	}
	yanitlar := o["yanitlar"].([]any)
	if len(yanitlar) != 1 || yanitlar[0].(map[string]any)["silinebilir"] != true {
		t.Fatalf("kurucu yanıtı silebilmeli: %v", yanitlar)
	}

	if w := d.gonder("/api/forum/sil", map[string]string{"id": yanit}); w.Code != http.StatusOK {
		t.Fatalf("yanıt sil = %d %s", w.Code, w.Body.String())
	}
	if f.ReplyByID(yanit) != nil || f.PostByID(konu) == nil {
		t.Fatal("yalnızca yanıt silinmeliydi")
	}
	if w := d.gonder("/api/forum/sil", map[string]string{"id": konu}); w.Code != http.StatusOK {
		t.Fatalf("konu sil = %d %s", w.Code, w.Body.String())
	}
	if f.PostByID(konu) != nil {
		t.Fatal("konu silinmeliydi")
	}
}

func TestModerasyon_UyeBaskasininkiniSilemez(t *testing.T) {
	kurucuPub, _, _ := ed25519.GenerateKey(nil)
	d, f, konu, yanit, _, _ := moderasyonlu(t, yeniKimlik(t), hex.EncodeToString(kurucuPub))

	o := jsonCoz(t, d.al("/api/forum/konu?id="+konu))
	if o["konu"].(map[string]any)["silinebilir"] == true {
		t.Fatal("sıradan üye başkasının konusunu silebilir görünmemeli")
	}
	for _, id := range []string{konu, yanit} {
		if w := d.gonder("/api/forum/sil", map[string]string{"id": id}); w.Code != http.StatusForbidden {
			t.Fatalf("sil(%s) = %d, 403 bekleniyordu", id, w.Code)
		}
	}
	if f.PostByID(konu) == nil || f.ReplyByID(yanit) == nil {
		t.Fatal("hiçbir şey silinmemeliydi")
	}
}

func TestModerasyon_AtamaYalnizcaKurucuya(t *testing.T) {
	kurucuPub, _, _ := ed25519.GenerateKey(nil)
	d, f, konu, _, _, _ := moderasyonlu(t, yeniKimlik(t), hex.EncodeToString(kurucuPub))
	yazar := f.PostByID(konu).AuthorKey
	o := jsonCoz(t, d.al("/api/forum/profil?anahtar="+yazar))
	if o["atayabilir"] == true {
		t.Fatal("kurucu olmayan moderatör atayamamalı")
	}
	if w := d.gonder("/api/moderator", map[string]any{"anahtar": yazar, "ver": true}); w.Code != http.StatusForbidden {
		t.Fatalf("atama = %d, 403 bekleniyordu", w.Code)
	}

	id := yeniKimlik(t)
	d, f, konu, _, _, _ = moderasyonlu(t, id, hex.EncodeToString(id.PublicKey()))
	yazar = f.PostByID(konu).AuthorKey
	o = jsonCoz(t, d.al("/api/forum/profil?anahtar="+yazar))
	if o["atayabilir"] != true || o["moderator"] == true {
		t.Fatalf("kurucu atayabilmeli: %v", o)
	}
	if o = jsonCoz(t, d.al("/api/forum/profil?anahtar="+hex.EncodeToString(id.PublicKey()))); o["atayabilir"] == true {
		t.Fatal("kurucu kendini atayamamalı")
	}
}

// Kurucunun sertifika verdiği üye başkalarının konusunu ve yanıtını
// silebilir, kurucunun içeriğini silemez; rolü profilde görünür.
func TestModerasyon_ModeratorYetkisi(t *testing.T) {
	kurucuPub, kurucuPriv, _ := ed25519.GenerateKey(nil)
	id := yeniKimlik(t)
	d, f, konu, yanit, mod, _ := moderasyonlu(t, id, hex.EncodeToString(kurucuPub))
	benimKey := hex.EncodeToString(id.PublicKey())
	if _, _, err := mod.IssueGrant(kurucuPriv, benimKey, time.Time{}, true); err != nil {
		t.Fatal(err)
	}

	o := jsonCoz(t, d.al("/api/forum/konu?id="+konu))
	if o["konu"].(map[string]any)["silinebilir"] != true {
		t.Fatal("moderatör başkasının konusunu silebilmeli")
	}
	if d.u.cek.Load().Moderasyon.silebilir(hex.EncodeToString(kurucuPub)) {
		t.Fatal("moderatör kurucunun içeriğini silememeli")
	}
	if w := d.gonder("/api/forum/sil", map[string]string{"id": yanit}); w.Code != http.StatusOK {
		t.Fatalf("moderatör yanıtı silebilmeli: %d %s", w.Code, w.Body.String())
	}
	if f.ReplyByID(yanit) != nil {
		t.Fatal("yanıt silinmeliydi")
	}
}
