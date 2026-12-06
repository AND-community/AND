package forum

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
)

func TestEsCihazSenkron_CiftYonluAyniKimlik(t *testing.T) {
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()

	// PC ve telefon aynı Ed25519 kimliğini paylaşır.
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("kimlik üretilemedi: %v", err)
	}
	id.SetName("Lucian")

	pc, err := New(id, nil, filepath.Join(t.TempDir(), "pc.db"))
	if err != nil {
		t.Fatalf("pc forum: %v", err)
	}
	defer pc.Close()

	telefon, err := New(id, nil, filepath.Join(t.TempDir(), "tel.db"))
	if err != nil {
		t.Fatalf("telefon forum: %v", err)
	}
	defer telefon.Close()

	esPC, err := pc.EsCihazSenkronBaslat(ctx)
	if err != nil {
		t.Fatalf("pc escihaz: %v", err)
	}
	defer esPC.Close()

	esTel, err := telefon.EsCihazSenkronBaslat(ctx)
	if err != nil {
		t.Fatalf("telefon escihaz: %v", err)
	}
	defer esTel.Close()

	// PC bir konu açar, telefon başka bir konu açar.
	pPC, err := pc.CreatePost(ctx, "General", "PC konusu", "Bilgisayardan açıldı")
	if err != nil {
		t.Fatalf("pc CreatePost: %v", err)
	}
	pTel, err := telefon.CreatePost(ctx, "General", "Telefon konusu", "Telefondan açıldı")
	if err != nil {
		t.Fatalf("telefon CreatePost: %v", err)
	}

	// Tek bir Senkronla çağrısı iki yönü de eşitler.
	telAdres := fmt.Sprintf("127.0.0.1:%d", esTel.Port())
	if err := esPC.Senkronla(ctx, telAdres); err != nil {
		t.Fatalf("ilk senkron başarısız: %v", err)
	}

	if pc.PostByID(pTel.ID) == nil {
		t.Fatal("PC, telefondan açılan konuyu almadı")
	}
	if telefon.PostByID(pPC.ID) == nil {
		t.Fatal("Telefon, PC'den açılan konuyu almadı")
	}

	// Telefon, PC'nin zaten sahip olduğu konuya yanıt yazar; sonraki senkronda PC'ye gelmeli.
	yanit, err := telefon.CreateReply(ctx, pPC.ID, "Telefondan yanıt")
	if err != nil {
		t.Fatalf("telefon CreateReply: %v", err)
	}
	if err := esPC.Senkronla(ctx, telAdres); err != nil {
		t.Fatalf("yanıt senkronu başarısız: %v", err)
	}
	bulundu := false
	for _, r := range pc.Replies(pPC.ID) {
		if r.ID == yanit.ID {
			bulundu = true
			break
		}
	}
	if !bulundu {
		t.Fatal("PC, mevcut konuya telefondan yazılan yanıtı almadı")
	}

	// PC kendi konusunu siler; sonraki senkronda telefondan da silinmeli.
	if err := pc.DeleteOwnPost(ctx, pPC.ID); err != nil {
		t.Fatalf("pc DeleteOwnPost: %v", err)
	}
	if err := esPC.Senkronla(ctx, telAdres); err != nil {
		t.Fatalf("silme senkronu başarısız: %v", err)
	}
	if telefon.PostByID(pPC.ID) != nil {
		t.Fatal("Telefon, PC'den silinen konuyu kaldırmadı")
	}
}

func TestEsCihazSenkron_FarkliKimlikReddedilir(t *testing.T) {
	ctx, iptal := context.WithCancel(context.Background())
	defer iptal()

	idA, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("kimlik A: %v", err)
	}
	idB, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatalf("kimlik B: %v", err)
	}

	fA, err := New(idA, nil, filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatalf("forum A: %v", err)
	}
	defer fA.Close()

	fB, err := New(idB, nil, filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatalf("forum B: %v", err)
	}
	defer fB.Close()

	if _, err := fA.CreatePost(ctx, "General", "Gizli değil ama farklı kimlik", "içerik"); err != nil {
		t.Fatalf("CreatePost: %v", err)
	}

	esA, err := fA.EsCihazSenkronBaslat(ctx)
	if err != nil {
		t.Fatalf("esA: %v", err)
	}
	defer esA.Close()

	esB, err := fB.EsCihazSenkronBaslat(ctx)
	if err != nil {
		t.Fatalf("esB: %v", err)
	}
	defer esB.Close()

	if err := esB.Senkronla(ctx, fmt.Sprintf("127.0.0.1:%d", esA.Port())); err == nil {
		t.Fatal("farklı kimlikli cihazla eş cihaz senkronu reddedilmeliydi")
	}
	if fB.TotalPosts() != 0 {
		t.Fatalf("reddedilen cihaz hiç konu almamalıydı, aldı: %d", fB.TotalPosts())
	}
}
