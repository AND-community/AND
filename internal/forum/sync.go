package forum

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"time"

	libp2phost "github.com/libp2p/go-libp2p/core/host"
	libp2pnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/lucian95511/and/internal/guvenli"
	"github.com/lucian95511/and/protokol"
)

const (
	// maxSyncPosts zaten tanımlı; bunlar bant genişliği ve bellek için boyut sınırları.
	maxSyncRequestBytes  = 2 * 1024 * 1024  // istek: postID listesi + tombstone'lar, 2 MB yeterli
	maxSyncResponseBytes = 48 * 1024 * 1024 // yanıt: max 500 post + reply, 48 MB

	// Eşler bundan çok kimlik taşıyan isteği yanıtlamadan kapatır.
	enFazlaIstekKonusu = maxSyncPosts * 4
	enFazlaIstekYaniti = maxSyncPosts * 40
	istekSilmeButcesi  = 1024 * 1024      // kimlikler en çok ~800 KB tutar
	yanitIcerikButcesi = 32 * 1024 * 1024 // konular ve yanıtlar
	yanitSilmeButcesi  = 8 * 1024 * 1024
)

// SyncProtocol is the libp2p stream protocol AND nodes use to exchange
// forum history. When a peer connects, we open a stream, send them the
// post IDs we already have, and they reply with any posts/replies we're
// missing — catching us up on everything we missed while offline.
const SyncProtocol = protokol.ForumSenkronProtokolu

// syncTimeout bounds how long a single sync exchange may take.
const syncTimeout = 30 * time.Second

// maxSyncPosts is the maximum number of posts sent in a single sync response.
// Limits memory and bandwidth for the initial sync of a new peer.
const maxSyncPosts = 500

// maxRelaySyncPosts, yalnızca röle (Limited) üzerinden bağlı bir eşe tek
// turda gönderilen en fazla konu sayısıdır: genel libp2p rölelerinin kısa
// süre ve küçük bayt sınırlarına sığar; en yeni konular önceliklidir.
const maxRelaySyncPosts = 25

type syncRequest struct {
	PostIDs    []string `json:"post_ids"`
	ReplyIDs   []string `json:"reply_ids"`
	Tombstones []string `json:"tombstones,omitempty"` // imzalı DeleteMsg JSON'ları
}

type syncResponse struct {
	Posts      []*Post             `json:"posts"`
	Replies    map[string][]*Reply `json:"replies"`
	Tombstones []string            `json:"tombstones,omitempty"` // imzalı DeleteMsg JSON'ları
}

// RegisterSync registers the forum sync stream handler on h. Call this
// once after forum.New so incoming sync requests from peers are handled.
func (f *Forum) RegisterSync(h libp2phost.Host) {
	h.SetStreamHandler(SyncProtocol, f.handleSyncStream)
}

// senkronIstegiHazirla, bu düğümün elindeki konu, yanıt ve silme kayıtlarını
// bir senkron isteği olarak paketler. Eşlerin kabul ettiği sınırlar aşılıyorsa
// en yeni konular, onların yanıtları ve son silmeler gider.
func (f *Forum) senkronIstegiHazirla() syncRequest {
	f.mu.RLock()
	ids := make([]string, 0, min(len(f.posts), enFazlaIstekKonusu))
	replyIDs := make([]string, 0)
	for i := len(f.posts) - 1; i >= 0 && len(ids) < enFazlaIstekKonusu; i-- {
		id := f.posts[i].ID
		ids = append(ids, id)
		rs := f.replies[id]
		for j := len(rs) - 1; j >= 0 && len(replyIDs) < enFazlaIstekYaniti; j-- {
			replyIDs = append(replyIDs, rs[j].ID)
		}
	}
	f.mu.RUnlock()
	myTombs, _ := f.db.AllTombstoneJSON()
	return syncRequest{PostIDs: ids, ReplyIDs: replyIDs, Tombstones: sigdir(myTombs, istekSilmeButcesi)}
}

// senkronYanitiHazirla, karşı eşin gönderdiği isteğe göre tombstone'ları
// uygular ve eşin eksik olduğu konu/yanıtları (en yeni konular öncelikli)
// en fazla postSiniri konuyla sınırlandırarak döndürür.
func (f *Forum) senkronYanitiHazirla(req syncRequest, postSiniri int) syncResponse {
	if postSiniri <= 0 || postSiniri > maxSyncPosts {
		postSiniri = maxSyncPosts
	}

	// Gelen tombstone'ları uygula: peer'ın sildiği postları biz de silelim.
	// Postlar önceden memory'de; tombstone doğrulaması author eşleşmesine bakabilir.
	for _, tsJSON := range req.Tombstones {
		f.silmeKaydiniUygula(tsJSON)
	}

	have := make(map[string]bool, len(req.PostIDs))
	for _, id := range req.PostIDs {
		have[id] = true
	}
	haveReply := make(map[string]bool, len(req.ReplyIDs))
	for _, id := range req.ReplyIDs {
		haveReply[id] = true
	}

	f.mu.Lock()
	var newPosts []*Post
	// En yeni konular önce gönderilir (f.posts kronolojik sıradadır); böylece
	// röle sınırında bile en güncel konular hemen ulaşır.
	for i := len(f.posts) - 1; i >= 0; i-- {
		p := f.posts[i]
		if !have[p.ID] {
			newPosts = append(newPosts, p)
			if len(newPosts) >= postSiniri {
				break
			}
		}
	}
	// Eksik konuların tüm yanıtlarını ve (karşı taraf mevcut konularına gelen
	// çevrimdışı yanıtları da kaçırmış olabileceğinden) sahip olunan konulardaki
	// eksik yanıtları ekle.
	newReplies := make(map[string][]*Reply, len(newPosts))
	for _, p := range newPosts {
		if rs, ok := f.replies[p.ID]; ok && len(rs) > 0 {
			newReplies[p.ID] = append([]*Reply(nil), rs...)
		}
	}
	if req.ReplyIDs != nil {
		const maxExtraReplyPosts = 64
		eklenenKonu := 0
		for i := len(f.posts) - 1; i >= 0 && eklenenKonu < maxExtraReplyPosts; i-- {
			p := f.posts[i]
			if !have[p.ID] {
				continue
			}
			rs := f.replies[p.ID]
			if len(rs) == 0 {
				continue
			}
			var eksik []*Reply
			for _, r := range rs {
				if !haveReply[r.ID] {
					eksik = append(eksik, r)
				}
			}
			if len(eksik) > 0 {
				newReplies[p.ID] = eksik
				eklenenKonu++
			}
		}
	}
	f.mu.Unlock()

	newPosts, newReplies = yanitiSigdir(newPosts, newReplies, yanitIcerikButcesi)
	slices.Reverse(newPosts) // alıcıda kronolojik (eskiden yeniye) sıra korunsun
	ourTombs, _ := f.db.AllTombstoneJSON()
	return syncResponse{Posts: newPosts, Replies: newReplies, Tombstones: sigdir(ourTombs, yanitSilmeButcesi)}
}

// yanitiSigdir, konuları (en yeniden eskiye sıralı) ve yanıtları toplam kalan
// bayta sığdırır: önce konular, sonra yanıtları, en son eşin zaten sahip olduğu
// konulardaki yanıtlar. Sığmayanlar sonraki eşitlemede gider.
func yanitiSigdir(konular []*Post, yanitlar map[string][]*Reply, kalan butce) ([]*Post, map[string][]*Reply) {
	sigan := konular[:0]
	for _, p := range konular {
		if kalan.al(p) {
			sigan = append(sigan, p)
		} else {
			delete(yanitlar, p.ID)
		}
	}
	siganYanit := make(map[string][]*Reply, len(yanitlar))
	ekle := func(id string) {
		var rs []*Reply
		for _, r := range yanitlar[id] {
			if kalan.al(r) {
				rs = append(rs, r)
			}
		}
		if len(rs) > 0 {
			siganYanit[id] = rs
		}
		delete(yanitlar, id)
	}
	for _, p := range sigan {
		ekle(p.ID)
	}
	for id := range yanitlar {
		ekle(id)
	}
	return sigan, siganYanit
}

// handleSyncStream serves an incoming sync request.
// The remote peer sends their known post IDs and tombstones; we reply with
// everything they're missing and our own tombstones.
func (f *Forum) handleSyncStream(s libp2pnet.Stream) {
	defer s.Close()
	// Eşin gönderdiği veri işleyicide bir hatayı tetiklerse yalnızca bu akış
	// kapanır; düğüm çökmez (bkz. guvenli).
	defer guvenli.Kurtar("forum senkron akışı", func() { _ = s.Reset() })
	if !f.esitlemeSinir.Izin(s.Conn().RemotePeer().String()) {
		_ = s.Reset()
		return
	}

	s.SetDeadline(time.Now().Add(syncTimeout)) //nolint:errcheck

	var req syncRequest
	if err := json.NewDecoder(io.LimitReader(s, maxSyncRequestBytes)).Decode(&req); err != nil {
		return
	}
	// Anormal büyüklükte postID listesi → bağlantıyı kes.
	if len(req.PostIDs) > enFazlaIstekKonusu || len(req.ReplyIDs) > enFazlaIstekYaniti {
		return
	}

	sinir := maxSyncPosts
	if s.Conn() != nil && s.Conn().Stat().Limited {
		sinir = maxRelaySyncPosts
	}
	resp := f.senkronYanitiHazirla(req, sinir)
	_ = json.NewEncoder(s).Encode(resp)
}

// SyncWithPeer opens a sync stream to peerID and stores any posts/replies
// we were missing. Errors are expected (peer may not support the protocol)
// and are returned so callers can log or ignore them.
func (f *Forum) SyncWithPeer(ctx context.Context, h libp2phost.Host, peerID peer.ID) error {
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()

	// Mobil operatör CGNAT'ı gibi ortamlarda delik açma başarısız kalırsa
	// bağlantı röle üzerinden (Limited) sürer; forum senkronu yine de küçük
	// paketlerle akabilsin diye sınırlı bağlantıya izin verilir.
	ctx = libp2pnet.WithAllowLimitedConn(ctx, "and-forum-sync")
	s, err := h.NewStream(ctx, peerID, SyncProtocol)
	if err != nil {
		return fmt.Errorf("sync: open stream to %s: %w", peerID.ShortString(), err)
	}
	defer s.Close()

	s.SetDeadline(time.Now().Add(syncTimeout)) //nolint:errcheck

	if err := json.NewEncoder(s).Encode(f.senkronIstegiHazirla()); err != nil {
		return fmt.Errorf("sync: send request: %w", err)
	}
	s.CloseWrite() //nolint:errcheck

	var resp syncResponse
	if err := json.NewDecoder(io.LimitReader(s, maxSyncResponseBytes)).Decode(&resp); err != nil {
		return fmt.Errorf("sync: read response: %w", err)
	}
	f.senkronYanitiUygula(resp)
	return nil
}

// senkronYanitiUygula, bir eşin senkron yanıtındaki konuları, yanıtları ve
// silmeleri doğrulayıp uygular. Geçmiş içerik canlı hız sınırlarına değil,
// yazıldığı saate göre sayan ayrı sınırlara tabidir (allowSyncedPost/
// allowSyncedReply): aksi halde yeni katılan bir düğüm büyük bir geçmişi
// saatlerce parça parça alır ve bu sırada ağdan gelen yeni konuları reddederdi.
func (f *Forum) senkronYanitiUygula(resp syncResponse) {
	// Yanıttaki post sayısını sınırla — kötü niyetli peer'a karşı savunma.
	if len(resp.Posts) > maxSyncPosts {
		resp.Posts = resp.Posts[:maxSyncPosts]
	}

	// Postları önce ekle — ardından tombstone'lar gelecek.
	// Sıralama önemli: author doğrulaması post memory'de olmasını gerektirir.
	simdi := time.Now()
	for _, p := range resp.Posts {
		// Bilinen ya da geçersiz konu kotadan düşmez.
		if !konuGecerli(p, simdi) || f.konuBiliniyor(p.ID) {
			continue
		}
		if f.rl.muted(p.AuthorKey) {
			continue
		}
		if f.authorBanned(p.AuthorKey) {
			continue
		}
		if verifyPost(p) && f.rl.allowSyncedPost(p.AuthorKey, p.CreatedAt) {
			p.ExpiresAt = p.CreatedAt.Add(postTTL) // imzalı değil: ağdan alınmaz
			f.storePost(p)
		}
	}
	for postID, replies := range resp.Replies {
		limit := 0
		for _, r := range replies {
			if limit >= 200 {
				break
			}
			if !yanitGecerli(r, simdi) || r.PostID != postID || f.yanitGerekmez(r) {
				continue
			}
			if f.rl.muted(r.AuthorKey) {
				continue
			}
			if f.authorBanned(r.AuthorKey) {
				continue
			}
			if verifyReply(r) && f.rl.allowSyncedReply(r.AuthorKey, r.CreatedAt) {
				f.storeReply(r)
				limit++
			}
		}
	}

	// Peer'ın tombstone'larını uygula (az önce eklediğimiz postlar dahil).
	for _, tsJSON := range resp.Tombstones {
		f.silmeKaydiniUygula(tsJSON)
	}
}
