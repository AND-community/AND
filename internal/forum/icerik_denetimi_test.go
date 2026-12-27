package forum

// Ağdan gelen içeriğin saklanmadan önceki denetimi (bkz. denetim.go): bir eş,
// eşitleme yanıtında ya da canlı yayında ne gönderirse göndersin öbür
// konuların gelmesini engelleyememeli ve bu düğümün eşitlemesini bozamamalı.

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func imzala(p *Post, priv ed25519.PrivateKey) *Post {
	p.Sig = hex.EncodeToString(ed25519.Sign(priv, postPayload(p)))
	return p
}

// TestSahteKimlikliKonu: imza yalnızca konunun yazdığı kimliği kapsar.
// Kimliğin içerikten türediği denetlenmezse biri, başkasının konusunun
// kimliğiyle kendi konusunu imzalayıp gerçeğinden önce ulaştırır ve gerçek
// konu "zaten var" diye reddedilir.
func TestSahteKimlikliKonu(t *testing.T) {
	kurbanPub, kurbanPriv := genPostKey(t)
	saldirganPub, saldirganPriv := genPostKey(t)
	for _, yol := range []string{"canlı", "senkron"} {
		t.Run(yol, func(t *testing.T) {
			f := newTestForum(t)
			gercek := newSignedPost(kurbanPriv, kurbanPub, "Go", "gerçek "+yol, "gövde")
			sahte := newSignedPost(saldirganPriv, saldirganPub, "Go", "sahte", "başka gövde")
			sahte.ID = gercek.ID
			imzala(sahte, saldirganPriv)

			ver := func(p *Post) {
				if yol == "canlı" {
					f.handleMessage(envJSON(t, envelope{Type: "post", Post: p}))
				} else {
					f.senkronYanitiUygula(syncResponse{Posts: []*Post{p}})
				}
			}
			ver(sahte)
			ver(gercek)
			if p := f.PostByID(gercek.ID); p == nil || p.Title != gercek.Title {
				t.Fatalf("gerçek konu saklanmalı, saklanan: %+v", p)
			}
		})
	}
}

func TestSahteKimlikliYanit(t *testing.T) {
	kurbanPub, kurbanPriv := genPostKey(t)
	saldirganPub, saldirganPriv := genPostKey(t)
	for _, yol := range []string{"canlı", "senkron"} {
		t.Run(yol, func(t *testing.T) {
			f := newTestForum(t)
			konu := newSignedPost(kurbanPriv, kurbanPub, "Go", "konu", "gövde")
			f.storePost(konu)
			gercek := newSignedReply(kurbanPriv, kurbanPub, konu.ID, "gerçek yanıt")
			sahte := newSignedReply(saldirganPriv, saldirganPub, konu.ID, "sahte yanıt")
			sahte.ID = gercek.ID
			sahte.Sig = hex.EncodeToString(ed25519.Sign(saldirganPriv, replyPayload(sahte)))
			ver := func(r *Reply) {
				if yol == "canlı" {
					f.handleMessage(envJSON(t, envelope{Type: "reply", Reply: r}))
				} else {
					f.senkronYanitiUygula(syncResponse{Replies: map[string][]*Reply{konu.ID: {r}}})
				}
			}
			ver(sahte)
			ver(gercek)
			ys := f.Replies(konu.ID)
			if len(ys) != 1 || ys[0].Body != gercek.Body {
				t.Fatalf("yalnızca gerçek yanıt saklanmalı: %+v", ys)
			}
		})
	}
}

// TestSenkron_IcerikSinirlari: canlı alımda zorunlu olan sınırlar eşitlemede
// de geçerlidir; yoksa tek bir eş 40 MB'lık bir konuyu bütün ağa yayardı.
func TestSenkron_IcerikSinirlari(t *testing.T) {
	pub, priv := genPostKey(t)
	durumlar := map[string]func(p *Post){
		"gövde çok uzun":       func(p *Post) { p.Body = strings.Repeat("a", rlMaxBodyBytes+1) },
		"başlık çok uzun":      func(p *Post) { p.Title = strings.Repeat("a", 513) },
		"ad çok uzun":          func(p *Post) { p.AuthorName = strings.Repeat("a", 1<<20) },
		"bilinmeyen konu":      func(p *Post) { p.Category = "yok böyle bir kategori" },
		"gelecekten":           func(p *Post) { p.CreatedAt = time.Now().UTC().Add(48 * time.Hour) },
		"süresi çoktan bitmiş": func(p *Post) { p.CreatedAt = time.Now().UTC().Add(-postTTL - time.Minute) },
	}
	for ad, boz := range durumlar {
		for _, yol := range []string{"canlı", "senkron"} {
			t.Run(ad+"/"+yol, func(t *testing.T) {
				f := newTestForum(t)
				p := newSignedPost(priv, pub, "Go", "başlık", "gövde")
				boz(p)
				p.ID = derivePostID(p)
				imzala(p, priv)
				if yol == "canlı" {
					f.handleMessage(envJSON(t, envelope{Type: "post", Post: p}))
				} else {
					f.senkronYanitiUygula(syncResponse{Posts: []*Post{p}})
				}
				if f.TotalPosts() != 0 {
					t.Fatal("konu reddedilmeliydi")
				}
			})
		}
	}
	t.Run("yanıt gövdesi çok uzun", func(t *testing.T) {
		f := newTestForum(t)
		konu := newSignedPost(priv, pub, "Go", "başlık", "gövde")
		f.storePost(konu)
		r := newSignedReply(priv, pub, konu.ID, strings.Repeat("a", rlMaxBodyBytes+1))
		f.senkronYanitiUygula(syncResponse{Replies: map[string][]*Reply{konu.ID: {r}}})
		if n := f.ReplyCount(konu.ID); n != 0 {
			t.Fatalf("yanıt reddedilmeliydi, %d yanıt var", n)
		}
	})
}

// TestSenkron_9999YiliEsitlemeyiBozmaz: 9999 yılının sonunda yazılmış
// görünen bir konunun bitişi 10000 yılına düşer ve encoding/json o tarihi
// yazamaz: düğümün verdiği bütün eşitleme yanıtları bozulurdu.
func TestSenkron_9999YiliEsitlemeyiBozmaz(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	saldiri := newSignedPost(priv, pub, "Go", "sonsuz", "gövde")
	saldiri.CreatedAt = time.Date(9999, 12, 31, 12, 0, 0, 0, time.UTC)
	saldiri.ID = derivePostID(saldiri)
	imzala(saldiri, priv)
	f.senkronYanitiUygula(syncResponse{Posts: []*Post{saldiri}})
	f.handleMessage(envJSON(t, envelope{Type: "post", Post: saldiri}))

	if _, err := json.Marshal(f.senkronYanitiHazirla(syncRequest{}, maxSyncPosts)); err != nil {
		t.Fatalf("eşitleme yanıtı kodlanabilmeli: %v", err)
	}
}

// TestKonununBitisiAgdanAlinmaz: bitiş zamanı imzalı değildir; aradaki bir
// eş onu değiştirerek konuyu hemen sildirebilir ya da kalıcı yapabilirdi.
func TestKonununBitisiAgdanAlinmaz(t *testing.T) {
	pub, priv := genPostKey(t)
	for ad, bitis := range map[string]time.Time{
		"geçmiş":  time.Now().Add(-time.Hour),
		"gelecek": time.Now().Add(1000 * 24 * time.Hour),
	} {
		t.Run(ad, func(t *testing.T) {
			f := newTestForum(t)
			p := newSignedPost(priv, pub, "Go", "başlık", "gövde")
			p.ExpiresAt = bitis
			f.senkronYanitiUygula(syncResponse{Posts: []*Post{p}})
			s := f.PostByID(p.ID)
			if s == nil || !s.ExpiresAt.Equal(p.CreatedAt.Add(postTTL)) {
				t.Fatalf("bitiş, yazılma zamanından hesaplanmalı: %+v", s)
			}
		})
	}
}

// TestSenkron_BosKayitlarAtlanir: "posts":[null] işleyiciyi durdurmamalı,
// arkasından gelen geçerli konular yine alınmalı.
func TestSenkron_BosKayitlarAtlanir(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	p := newSignedPost(priv, pub, "Go", "başlık", "gövde")
	r := newSignedReply(priv, pub, p.ID, "yanıt")
	f.senkronYanitiUygula(syncResponse{Posts: []*Post{nil, p}, Replies: map[string][]*Reply{p.ID: {nil, r}}})
	if f.TotalPosts() != 1 || f.ReplyCount(p.ID) != 1 {
		t.Fatalf("geçerli konu ve yanıt alınmalı: %d konu, %d yanıt", f.TotalPosts(), f.ReplyCount(p.ID))
	}
}

// TestSilmeKaydiSisirilemez: silme kaydı ağdan geldiği gibi değil, yalnızca
// bilinen alanlarıyla saklanır. Yoksa imzalı bir silmeye eklenen megabaytlarca
// dolgu bütün düğümlere yayılır ve eşitleme isteklerini sınırın üstüne çıkarır.
func TestSilmeKaydiSisirilemez(t *testing.T) {
	for _, yol := range []string{"istek", "yanıt"} {
		t.Run(yol, func(t *testing.T) {
			f := newTestForum(t)
			pub, priv := genPostKey(t)
			p := newSignedPost(priv, pub, "Go", "başlık", "gövde")
			f.storePost(p)
			d := newSignedDelete(t, priv, hex.EncodeToString(pub), p.ID)
			js, _ := json.Marshal(d)
			sisik := strings.TrimSuffix(string(js), "}") + `,"dolgu":"` + strings.Repeat("x", 100_000) + `"}`
			if yol == "istek" {
				f.senkronYanitiHazirla(syncRequest{Tombstones: []string{sisik}}, maxSyncPosts)
			} else {
				f.senkronYanitiUygula(syncResponse{Tombstones: []string{sisik}})
			}
			if f.TotalPosts() != 0 {
				t.Fatal("silme uygulanmalı")
			}
			kayitlar, err := f.db.AllTombstoneJSON()
			if err != nil || len(kayitlar) != 1 {
				t.Fatalf("tek silme kaydı olmalı: %d, %v", len(kayitlar), err)
			}
			if len(kayitlar[0]) > 1024 {
				t.Fatalf("silme kaydı %d bayt saklandı", len(kayitlar[0]))
			}
			if id, gecerli := saklananSilmeyiDogrula([]byte(kayitlar[0])); id != p.ID || !gecerli {
				t.Fatal("saklanan silme doğrulanabilir kalmalı")
			}
		})
	}
}

// TestSenkronIstegiSiniriAsmaz: eşler 2000'den çok konu ya da 20000'den çok
// yanıt kimliği ve 2 MB'tan büyük istek taşıyan bağlantıyı keser; büyük bir
// forumu olan düğüm hiç eşitlenemezdi. İstekte en yeniler gider.
func TestSenkronIstegiSiniriAsmaz(t *testing.T) {
	f := newTestForum(t)
	basla := time.Now().UTC().Add(-time.Hour)
	f.mu.Lock()
	for i := range maxSyncPosts*4 + 300 {
		p := &Post{ID: fmt.Sprintf("%032x", i), CreatedAt: basla.Add(time.Duration(i) * time.Millisecond)}
		f.posts = append(f.posts, p)
		f.byID[p.ID] = p
		for j := range 11 {
			f.replies[p.ID] = append(f.replies[p.ID], &Reply{ID: fmt.Sprintf("%030x%02x", i, j), PostID: p.ID, CreatedAt: p.CreatedAt})
		}
	}
	sonID := f.posts[len(f.posts)-1].ID
	f.mu.Unlock()
	for i := range 9000 {
		js := fmt.Sprintf(`{"post_id":"%032x","author_key":"%064x","deleted_at":"2026-12-20T10:00:00Z","sig":"%0128x"}`, i, i, i)
		if err := f.db.InsertTombstone(fmt.Sprintf("%032x", i), js); err != nil {
			t.Fatal(err)
		}
	}
	req := f.senkronIstegiHazirla()
	if len(req.PostIDs) != maxSyncPosts*4 || len(req.ReplyIDs) != maxSyncPosts*40 {
		t.Fatalf("istek sınırda kalmalı: %d konu, %d yanıt", len(req.PostIDs), len(req.ReplyIDs))
	}
	varMi := false
	for _, id := range req.PostIDs {
		varMi = varMi || id == sonID
	}
	if !varMi {
		t.Fatal("en yeni konu istekte olmalı")
	}
	b, err := json.Marshal(req)
	if err != nil || len(b) > maxSyncRequestBytes {
		t.Fatalf("istek %d bayt (sınır %d), %v", len(b), maxSyncRequestBytes, err)
	}
	if len(req.Tombstones) == 0 {
		t.Fatal("silme kayıtları tamamen düşmemeli")
	}
}

// TestSenkronYanitiSiniriAsmaz: yanıt, alıcının okuduğu en büyük boyutu
// aşarsa alıcı onu hiç çözemez ve o düğümle hiç eşitlenemez.
func TestSenkronYanitiSiniriAsmaz(t *testing.T) {
	f := newTestForum(t)
	govde := strings.Repeat("<", rlMaxBodyBytes) // JSON'da altı kat uzar
	f.mu.Lock()
	for i := range maxSyncPosts {
		p := &Post{ID: fmt.Sprintf("%032x", i), Body: govde, CreatedAt: time.Now().UTC()}
		f.posts = append(f.posts, p)
		f.byID[p.ID] = p
		for j := range 4 {
			f.replies[p.ID] = append(f.replies[p.ID], &Reply{ID: fmt.Sprintf("%030x%02x", i, j), PostID: p.ID, Body: govde})
		}
	}
	f.mu.Unlock()
	b, err := json.Marshal(f.senkronYanitiHazirla(syncRequest{}, maxSyncPosts))
	if err != nil || len(b) > maxSyncResponseBytes {
		t.Fatalf("yanıt %d bayt (sınır %d), %v", len(b), maxSyncResponseBytes, err)
	}
	if len(b) < maxSyncResponseBytes/4 {
		t.Fatalf("yanıt gereksiz küçük: %d bayt", len(b))
	}
}

// TestSenkron_KotaBosaHarcanmaz: bilinen konular ve bu düğümde olmayan
// konulara yazılmış yanıtlar saatlik eşitleme kotasından düşmez; yoksa bir eş
// uydurma yanıtlarla kotayı doldurup gerçeklerini bir saat engellerdi.
func TestSenkron_KotaBosaHarcanmaz(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	p := newSignedPost(priv, pub, "Go", "başlık", "gövde")
	yetim := map[string][]*Reply{}
	for i := range 50 {
		r := newSignedReply(priv, pub, fmt.Sprintf("%032x", i), "yetim yanıt")
		yetim[r.PostID] = append(yetim[r.PostID], r)
	}
	for range rlMaxPosts + 5 {
		f.senkronYanitiUygula(syncResponse{Posts: []*Post{p}, Replies: yetim})
	}
	r := newSignedReply(priv, pub, p.ID, "gerçek yanıt")
	p2 := newSignedPost(priv, pub, "Go", "ikinci", "gövde")
	f.senkronYanitiUygula(syncResponse{Posts: []*Post{p2}, Replies: map[string][]*Reply{p.ID: {r}}})
	if f.TotalPosts() != 2 || f.ReplyCount(p.ID) != 1 {
		t.Fatalf("yeni içerik alınmalı: %d konu, %d yanıt", f.TotalPosts(), f.ReplyCount(p.ID))
	}
}

// TestCanliYanit_ToplamSinir: yeni kimlik üretmek bedava olduğundan yazar
// başına sınır yetmez; konular gibi yanıtların da ağ genelinde bir tavanı var.
func TestCanliYanit_ToplamSinir(t *testing.T) {
	rl := newRateLimiter("")
	kabul := 0
	for i := range rlGlobalMaxReplies + 50 {
		if rl.allowReply(fmt.Sprintf("yazar-%d", i), true) {
			kabul++
		}
	}
	if kabul != rlGlobalMaxReplies {
		t.Fatalf("saatte en çok %d yanıt kabul edilmeli, %d kabul edildi", rlGlobalMaxReplies, kabul)
	}
}

// TestHizKayitlari_BellekSiniri: görülen her kimlik için tutulan kayıt,
// süresi dolunca bellekten de kalkar.
func TestHizKayitlari_BellekSiniri(t *testing.T) {
	rl := newRateLimiter(t.TempDir())
	eski := time.Now().Add(-3 * time.Hour)
	for i := range enFazlaBosYazar + 500 {
		rl.authors[fmt.Sprintf("yazar-%d", i)] = &authorBucket{FirstSeen: eski, ReplyTimes: []time.Time{eski}}
	}
	etkin := &authorBucket{FirstSeen: eski, ReplyTimes: []time.Time{time.Now()}}
	rl.authors["etkin"] = etkin
	rl.save()
	if n := len(rl.authors); n > enFazlaBosYazar {
		t.Fatalf("bellekte %d yazar kaldı", n)
	}
	if rl.authors["etkin"] != etkin {
		t.Fatal("etkin yazarın kaydı kalmalı")
	}
}

// TestYukleme_BozukKayitlariAyiklar: denetim gelmeden önce saklanmış bozuk
// konular açılışta silinir; yoksa süreleri dolana dek (bitişleri de
// ağdan geldiği için belki hiç) yayılmaya devam ederlerdi.
func TestYukleme_BozukKayitlariAyiklar(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	iyi := newSignedPost(priv, pub, "Go", "iyi", "gövde")
	f.storePost(iyi)
	kotu := newSignedPost(priv, pub, "Go", "kötü", "gövde")
	kotu.Body = strings.Repeat("a", rlMaxBodyBytes+1)
	kotu.ID = derivePostID(kotu)
	f.storePost(imzala(kotu, priv))

	f2 := &Forum{byID: map[string]*Post{}, replies: map[string][]*Reply{}, deleted: map[string]struct{}{},
		authorStats: map[string]*authorAgg{}, db: f.db}
	if err := f2.load(); err != nil {
		t.Fatal(err)
	}
	if f2.PostByID(iyi.ID) == nil || f2.PostByID(kotu.ID) != nil {
		t.Fatalf("yalnızca geçerli konu yüklenmeli: %d konu", f2.TotalPosts())
	}
	kalan, _ := f.db.AllPosts()
	if len(kalan) != 1 {
		t.Fatalf("bozuk konu veritabanından da silinmeli, %d konu kaldı", len(kalan))
	}
}

// TestYukleme_SaatGeriKalmissaKonuSilinmez: pili bitmiş bir bilgisayarın saati
// yıllarca geriye düşebilir. O sırada bütün konular "gelecekten" görünür;
// gösterilmezler ama veritabanından silinmezler, saat düzelince geri gelirler.
func TestYukleme_SaatGeriKalmissaKonuSilinmez(t *testing.T) {
	f := newTestForum(t)
	pub, priv := genPostKey(t)
	p := newSignedPost(priv, pub, "Go", "iyi", "gövde")
	p.CreatedAt = time.Now().UTC().Add(3 * 365 * 24 * time.Hour)
	p.ID = derivePostID(p)
	f.storePost(imzala(p, priv))

	f2 := &Forum{byID: map[string]*Post{}, replies: map[string][]*Reply{}, deleted: map[string]struct{}{},
		authorStats: map[string]*authorAgg{}, db: f.db}
	if err := f2.load(); err != nil {
		t.Fatal(err)
	}
	if f2.TotalPosts() != 0 {
		t.Fatal("ileri tarihli konu gösterilmemeli")
	}
	if kalan, _ := f.db.AllPosts(); len(kalan) != 1 {
		t.Fatalf("konu veritabanında kalmalı, %d konu var", len(kalan))
	}
}
