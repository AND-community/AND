package mobile

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/internal/peersync"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/profile"
	"github.com/lucian95511/and/internal/site"
	"github.com/lucian95511/and/internal/tui"
	"github.com/lucian95511/and/pluginapi"
)

type mobilKimlik struct {
	id        *stdcrypto.Identity
	node      *network.Node
	isFounder bool
	dir       string
	mod       *moderation.Moderator
}

func (a *mobilKimlik) Name() string      { return a.id.Name() }
func (a *mobilKimlik) PubKeyHex() string { return hex.EncodeToString(a.id.PublicKey()) }
func (a *mobilKimlik) PeerIDStr() string {
	if a.node == nil {
		return ""
	}
	return a.node.Host.ID().String()
}
func (a *mobilKimlik) IsFounder() bool { return a.isFounder }
func (a *mobilKimlik) IsModerator() bool {
	ok, _ := moderation.ResolveAuthority(a.dir, a.mod, a.isFounder, a.PubKeyHex())
	return ok
}
func (a *mobilKimlik) ConnectedPeers() []pluginapi.PeerInfo {
	if a.node == nil {
		return nil
	}
	peers := a.node.Host.Network().Peers()
	out := make([]pluginapi.PeerInfo, 0, len(peers))
	ps, protos := a.node.Host.Peerstore(), tui.ANDSyncProtocols()
	for _, pid := range peers {
		info := ps.PeerInfo(pid)
		addrs := make([]string, len(info.Addrs))
		for i, ma := range info.Addrs {
			addrs[i] = ma.String()
		}
		out = append(out, pluginapi.PeerInfo{
			PeerID: pid.String(),
			Addrs:  addrs,
			AND:    peersync.ProtocolSupport(ps, pid, protos...) == peersync.SupportYes,
		})
	}
	return out
}

type mobilForum struct {
	store    *forum.Forum
	profile  *profile.Store
	myPubHex string
}

func (a *mobilForum) rol(key string) string {
	switch {
	case profile.IsFounder(key):
		return pluginapi.RolKurucu
	case a.profile != nil && a.profile.RoleOf(key) == profile.RoleModerator:
		return pluginapi.RolModerator
	}
	return ""
}

func (a *mobilForum) DeletePost(_ context.Context, _, _ string) error {
	return errors.New(dil.T("forum: moderatör yetkisi bulunamadı"))
}

func (a *mobilForum) AllPosts() ([]pluginapi.PostSummary, error) {
	posts := a.store.AllInMemoryPosts()
	out := make([]pluginapi.PostSummary, 0, len(posts))
	for _, p := range posts {
		yanitlar := a.store.Replies(p.ID)
		son := p.CreatedAt
		for _, r := range yanitlar {
			if r.CreatedAt.After(son) {
				son = r.CreatedAt
			}
		}
		out = append(out, pluginapi.PostSummary{
			ID: p.ID, Category: p.Category, Title: p.Title,
			AuthorName: p.AuthorName, AuthorKey: p.AuthorKey,
			CreatedAt: p.CreatedAt, LastActivity: son,
			ReplyCount: len(yanitlar), AuthorRole: a.rol(p.AuthorKey),
		})
	}
	return out, nil
}

func (a *mobilForum) CreatePost(ctx context.Context, category, title, body string) error {
	_, err := a.store.CreatePost(ctx, category, title, body)
	return err
}

func (a *mobilForum) CreateReply(ctx context.Context, postID, body string) error {
	_, err := a.store.CreateReply(ctx, postID, body)
	return err
}

func (a *mobilForum) GetPost(id string) (*pluginapi.PostDetail, error) {
	p := a.store.PostByID(id)
	if p == nil {
		return nil, nil
	}
	replies := a.store.Replies(id)
	replyInfos := make([]pluginapi.ReplyInfo, len(replies))
	for i, r := range replies {
		replyInfos[i] = pluginapi.ReplyInfo{
			ID: r.ID, AuthorName: r.AuthorName, AuthorKey: r.AuthorKey,
			Body: r.Body, CreatedAt: r.CreatedAt, AuthorRole: a.rol(r.AuthorKey),
		}
	}
	return &pluginapi.PostDetail{
		ID: p.ID, Category: p.Category, AuthorName: p.AuthorName, AuthorKey: p.AuthorKey,
		Title: p.Title, Body: p.Body, CreatedAt: p.CreatedAt,
		Replies: replyInfos, AuthorRole: a.rol(p.AuthorKey),
	}, nil
}

func (a *mobilForum) ForumChanges(ctx context.Context, since uint64) (pluginapi.ForumChanges, error) {
	surum, konular, hepsi := a.store.Bekle(ctx, since)
	return pluginapi.ForumChanges{Surum: surum, Konular: konular, Hepsi: hepsi}, nil
}

func (a *mobilForum) DeleteOwnPost(ctx context.Context, postID string) error {
	p := a.store.PostByID(postID)
	switch {
	case p == nil:
		return fmt.Errorf("%w: %s", pluginapi.ErrBulunamadi, dil.T("Konu bulunamadı."))
	case !strings.EqualFold(p.AuthorKey, a.myPubHex):
		return fmt.Errorf("%w: %s", pluginapi.ErrYetkisiz, dil.T("Yalnızca kendi konunu silebilirsin."))
	}
	return a.store.DeleteOwnPost(ctx, postID)
}

type mobilSite struct {
	store *site.Store
	id    *stdcrypto.Identity
}

func (a *mobilSite) MyPages() ([]pluginapi.SitePageInfo, error) {
	if a.store == nil || a.id == nil {
		return nil, nil
	}
	sayfalar := a.store.PagesByAuthor(hex.EncodeToString(a.id.PublicKey()))
	out := make([]pluginapi.SitePageInfo, 0, len(sayfalar))
	for _, p := range sayfalar {
		out = append(out, pluginapi.SitePageInfo{
			Slug: p.Slug, Title: p.Title, Body: p.Body, UpdatedAt: p.UpdatedAt,
		})
	}
	return out, nil
}

func (a *mobilSite) PublishPage(ctx context.Context, slug, title, body string) error {
	if a.store == nil {
		return errors.New("site kullanılamıyor")
	}
	return a.store.PublishPage(ctx, slug, title, body)
}

func (a *mobilSite) DeletePage(ctx context.Context, slug string) error {
	if a.store == nil {
		return errors.New("site kullanılamıyor")
	}
	return a.store.DeletePage(ctx, slug)
}

type mobilBildirim struct {
	merkez     *bildirim.Merkez
	eklentiler []pluginmgr.Plugin
	izinli     func(string) bool
}

func (a *mobilBildirim) etiket(kaynak string) string {
	switch kaynak {
	case bildirim.KaynakAND:
		return "AND"
	case bildirim.KaynakForum:
		return dil.T("Forum")
	}
	for _, p := range a.eklentiler {
		if p.Name() == kaynak && p.Label() != "" {
			return dil.T(p.Label())
		}
	}
	return kaynak
}

func (a *mobilBildirim) AddNotification(source string, req pluginapi.NotifyReq) (pluginapi.NotifyResp, error) {
	if a.izinli != nil && !a.izinli(source) {
		return pluginapi.NotifyResp{}, errors.New("bildirim kaynağı etkin değil")
	}
	b, goster, err := a.merkez.Ekle(bildirim.Girdi{
		Kaynak: source, KaynakEtiket: a.etiket(source),
		Baslik: req.Title, Metin: req.Body, Tur: req.Kind, Hedef: req.Target, Grup: req.Group,
	})
	if err != nil {
		return pluginapi.NotifyResp{}, err
	}
	return pluginapi.NotifyResp{ID: b.ID, Shown: goster}, nil
}

func mobilBildirimTuruAPI(tur string) string {
	switch tur {
	case bildirim.TurIyi:
		return pluginapi.BildirimIyi
	case bildirim.TurUyari:
		return pluginapi.BildirimUyari
	case bildirim.TurHata:
		return pluginapi.BildirimHata
	default:
		return pluginapi.BildirimBilgi
	}
}

func (a *mobilBildirim) ListNotifications(source string) []pluginapi.NotificationInfo {
	liste := a.merkez.Listele(bildirim.Filtre{Kaynak: source})
	out := make([]pluginapi.NotificationInfo, 0, len(liste))
	for _, b := range liste {
		out = append(out, pluginapi.NotificationInfo{
			ID: b.ID, Source: b.Kaynak, SourceLabel: b.KaynakEtiket,
			Title: b.Baslik, Body: b.Metin, Kind: mobilBildirimTuruAPI(b.Tur),
			Target: b.Hedef, Group: b.Grup, Count: b.Sayac,
			CreatedAt: b.Zaman, Read: b.Okundu,
		})
	}
	return out
}

func (a *mobilBildirim) MarkNotificationRead(source, id, group string) bool {
	if id != "" {
		return a.merkez.OkunduIsaretle(id, source)
	}
	return a.merkez.GrupOkunduIsaretle(source, group) > 0
}

func (a *mobilBildirim) DismissNotification(source, id, group string) bool {
	if id != "" {
		return a.merkez.Sil(id, source)
	}
	return a.merkez.GrupSil(source, group) > 0
}
