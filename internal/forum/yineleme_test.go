package forum

// yineleme_test.go — kullanıcı aynı konuyu ya da yanıtı yeniden gönderince
// (yayım hatası, zaman aşımı, çift tıklama) ikinci bir kopya açılmaması.

import (
	"crypto/ed25519"
	"encoding/hex"
	"testing"
	"time"
)

// geriAl, p'nin oluşturulma anını bir saniye geriye alır (kimliği değişmez).
func geriAl(f *Forum, p *Post) {
	f.mu.Lock()
	p.CreatedAt = p.CreatedAt.Add(-time.Second)
	f.mu.Unlock()
}

func TestCreatePost_AyniIcerikYenidenGonderilinceAyniKonu(t *testing.T) {
	f := newTestForum(t)
	topic, ctx := newSoloTopic(t, "test/forum-yineleme-konu")
	f.topic = topic

	ilk, err := f.CreatePost(ctx, "Go", "Başlık", "Gövde")
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	// İlk gönderi bir saniye önce yapılmış gibi: Windows'un kaba saatinde
	// art arda iki time.Now() eşit çıkabilir, o zaman yineleme denetimi
	// olmadan da aynı kimlik türer ve test hiçbir şey sınamazdı.
	geriAl(f, ilk)
	ikinci, err := f.CreatePost(ctx, "Go", "Başlık", "Gövde")
	if err != nil {
		t.Fatalf("CreatePost (yineleme): %v", err)
	}
	if ikinci.ID != ilk.ID {
		t.Fatalf("yineleme yeni bir konu açtı: %s != %s", ikinci.ID, ilk.ID)
	}
	if n := f.TotalPosts(); n != 1 {
		t.Fatalf("konu sayısı = %d, 1 olmalı", n)
	}

	// İçerik farklıysa (başlık, gövde ya da kategori) yeni konudur.
	for _, k := range [][3]string{{"Go", "Başka başlık", "Gövde"}, {"Go", "Başlık", "Başka gövde"}, {"Rust", "Başlık", "Gövde"}} {
		p, err := f.CreatePost(ctx, k[0], k[1], k[2])
		if err != nil {
			t.Fatalf("CreatePost %v: %v", k, err)
		}
		if p.ID == ilk.ID {
			t.Fatalf("%v farklı içerik, ama aynı konu döndü", k)
		}
	}
	if n := f.TotalPosts(); n != 4 {
		t.Fatalf("konu sayısı = %d, 4 olmalı", n)
	}
}

func TestCreatePost_PencereDisindaAyniIcerikYeniKonu(t *testing.T) {
	f := newTestForum(t)
	topic, ctx := newSoloTopic(t, "test/forum-yineleme-pencere")
	f.topic = topic

	ilk, err := f.CreatePost(ctx, "Go", "Başlık", "Gövde")
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	f.mu.Lock()
	ilk.CreatedAt = ilk.CreatedAt.Add(-yinelemePenceresi - time.Second)
	f.mu.Unlock()

	ikinci, err := f.CreatePost(ctx, "Go", "Başlık", "Gövde")
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if ikinci.ID == ilk.ID {
		t.Fatal("pencere geçtikten sonra aynı içerik yeni bir konu olmalıydı")
	}
}

func TestCreatePost_SilinenKonununAynisiYeniKonu(t *testing.T) {
	f := newTestForum(t)
	topic, ctx := newSoloTopic(t, "test/forum-yineleme-silme")
	f.topic = topic

	ilk, err := f.CreatePost(ctx, "Go", "Başlık", "Gövde")
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if err := f.DeleteOwnPost(ctx, ilk.ID); err != nil {
		t.Fatalf("DeleteOwnPost: %v", err)
	}
	ikinci, err := f.CreatePost(ctx, "Go", "Başlık", "Gövde")
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	if ikinci.ID == ilk.ID {
		t.Fatal("silinen konunun kimliği geri döndü; silinmiş konu yeniden yayımlanamaz")
	}
	if f.PostByID(ikinci.ID) == nil {
		t.Fatal("yeni konu saklanmadı")
	}
}

func TestCreateReply_AyniIcerikYenidenGonderilinceAyniYanit(t *testing.T) {
	f := newTestForum(t)
	topic, ctx := newSoloTopic(t, "test/forum-yineleme-yanit")
	f.topic = topic

	konu, err := f.CreatePost(ctx, "Go", "Başlık", "Gövde")
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	ilk, err := f.CreateReply(ctx, konu.ID, "Yanıt")
	if err != nil {
		t.Fatalf("CreateReply: %v", err)
	}
	f.mu.Lock()
	ilk.CreatedAt = ilk.CreatedAt.Add(-time.Second)
	f.mu.Unlock()
	ikinci, err := f.CreateReply(ctx, konu.ID, "Yanıt")
	if err != nil {
		t.Fatalf("CreateReply (yineleme): %v", err)
	}
	if ikinci.ID != ilk.ID {
		t.Fatalf("yineleme yeni bir yanıt açtı: %s != %s", ikinci.ID, ilk.ID)
	}
	if n := len(f.Replies(konu.ID)); n != 1 {
		t.Fatalf("yanıt sayısı = %d, 1 olmalı", n)
	}
	if _, err := f.CreateReply(ctx, konu.ID, "Başka yanıt"); err != nil {
		t.Fatalf("CreateReply: %v", err)
	}
	if n := len(f.Replies(konu.ID)); n != 2 {
		t.Fatalf("yanıt sayısı = %d, 2 olmalı", n)
	}
}

// Yerel yazma yayımdan önce olur: yayım hata verse (ya da eklentinin isteği
// zaman aşımına uğrasa) de konu saklanmıştır. Burada o durum, CreatePost'un
// yayımdan önce yaptığı yerel kayıtla kurulur; yeniden deneme aynı imzalı
// konuyu döner (ve yayımlar), ikinci bir kopya açmaz.
func TestCreatePost_YayimHatasindanSonraYenidenDenemeKopyaAcmaz(t *testing.T) {
	f := newTestForum(t)
	topic, ctx := newSoloTopic(t, "test/forum-yineleme-hata")
	f.topic = topic

	yayimlanmadi := &Post{
		Category: "Go", AuthorName: "ben", AuthorKey: hex.EncodeToString(f.identity.PublicKey()),
		Title: "Başlık", Body: "Gövde", CreatedAt: time.Now().UTC().Add(-time.Second),
	}
	yayimlanmadi.ID = derivePostID(yayimlanmadi)
	yayimlanmadi.Sig = hex.EncodeToString(ed25519.Sign(f.identity.PrivateKey(), postPayload(yayimlanmadi)))
	f.storePost(yayimlanmadi)

	p, err := f.CreatePost(ctx, "Go", "Başlık", "Gövde")
	if err != nil {
		t.Fatalf("yeniden deneme: %v", err)
	}
	if p.ID != yayimlanmadi.ID || p.Sig != yayimlanmadi.Sig {
		t.Fatal("yeniden deneme saklanmış konuyu değil yeni bir konuyu yayımladı")
	}
	if n := f.TotalPosts(); n != 1 {
		t.Fatalf("yeniden deneme ikinci bir kopya açtı; sayı = %d", n)
	}
}
