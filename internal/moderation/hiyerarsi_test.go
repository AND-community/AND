package moderation

// hiyerarsi_test.go — moderatörler kurucunun yasaklarını kaldıramaz,
// kısaltamaz; moderatörün kaldırması kurucunun yasağını ağa sonradan katılan
// düğümlerde de engelleyemez.

import (
	"encoding/hex"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
)

func TestModeratorKurucuYasaginiKaldiramaz(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	mod := newTestMod(t, kurucuPub)
	modPub, modPriv := genKey(t)
	cert := signedModCert(t, kurucuPriv, modPub)
	hedef := randomPeerID(t)

	ban := SignFounderBan(kurucuPriv, hedef.String(), "kurucu yasağı", time.Time{}, true)
	if !mod.applyBan(&ban) {
		t.Fatal("kurucu yasağı uygulanmalıydı")
	}
	u := SignModeratorUnban(modPriv, cert, hedef.String())
	if mod.applyUnban(&u) || !mod.IsBanned(hedef) {
		t.Fatal("moderatör kurucunun yasağını kaldıramamalı")
	}
	kisa := SignModeratorBan(modPriv, cert, hedef.String(), "kısa", time.Now().Add(time.Hour), false)
	if mod.applyBan(&kisa) {
		t.Fatal("moderatörün yasağı kurucunun kalıcı yasağının yerine geçmemeli")
	}
	if info, ok := mod.PeerBanInfo(hedef); !ok || !info.Permanent {
		t.Fatalf("yasak kalıcı kalmalıydı: %+v", info)
	}

	k := SignFounderUnban(kurucuPriv, hedef.String())
	if !mod.applyUnban(&k) || mod.IsBanned(hedef) {
		t.Fatal("kurucu kendi yasağını kaldırabilmeli")
	}
}

// Ağa yeni katılan bir düğüm önce moderatörün kaldırmasını, sonra
// kurucunun (daha önce verilmiş) yasağını alırsa yasak yine uygulanır.
func TestModeratorKaldirmasiKurucuYasaginiEngellemez(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	dir := t.TempDir()
	mod := newDirMod(t, kurucuPub, dir)
	modPub, modPriv := genKey(t)
	cert := signedModCert(t, kurucuPriv, modPub)
	hedef := randomPeerID(t)

	ban := SignFounderBan(kurucuPriv, hedef.String(), "kurucu yasağı", time.Time{}, true)
	time.Sleep(1100 * time.Millisecond) // kaldırma yasaktan sonra imzalansın
	u := SignModeratorUnban(modPriv, cert, hedef.String())
	mod.applyUnban(&u)
	if !mod.applyBan(&ban) || !mod.IsBanned(hedef) {
		t.Fatal("moderatörün kaldırması kurucunun yasağını engellememeli")
	}

	// Kurucunun kaldırması ise kalıcı olarak (yeniden açılışta da) engeller.
	k := SignFounderUnban(kurucuPriv, hedef.String())
	if !mod.applyUnban(&k) {
		t.Fatal("kurucunun kaldırması uygulanmalıydı")
	}
	mod2, err := New(dir, peer.ID(""))
	if err != nil {
		t.Fatal(err)
	}
	if mod2.applyBan(&ban) {
		t.Fatal("kurucunun kaldırmasından önce imzalanmış yasak yeniden uygulanmamalı")
	}
}

// Kurucu bir moderatörün yetkisini alınca onun iptalden önce verdiği
// yasaklar hemen düşer; yetkisi geri verildikten sonra verdiği yasaklar
// yeniden başlatmada da kalır.
func TestIptalModeratorunYasaklariniTutarliDusurur(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	dir := t.TempDir()
	mod := newDirMod(t, kurucuPub, dir)
	modPub, modPriv := genKey(t)
	modKey := hexKey(modPub)
	eskiHedef, yeniHedef := randomPeerID(t), randomPeerID(t)

	simdi := time.Now()
	ilkCert := signCertIssuedAt(kurucuPriv, modKey, true, simdi.Add(-3*time.Hour), time.Time{})
	eskiYasak := SignModeratorBan(modPriv, ilkCert, eskiHedef.String(), "eski", time.Time{}, true)
	if !mod.applyBan(&eskiYasak) {
		t.Fatal("moderatörün yasağı uygulanmalıydı")
	}
	// İptal yasaktan sonra imzalanır.
	iptal := signRevokeAt(kurucuPriv, modKey, time.Now().Add(time.Second))
	if !mod.applyRevoke(&iptal) {
		t.Fatal("iptal uygulanmalıydı")
	}
	if mod.IsBanned(eskiHedef) {
		t.Fatal("iptal edilen moderatörün yasağı hemen düşmeliydi")
	}

	time.Sleep(1100 * time.Millisecond)
	yeniCert := signCert(kurucuPriv, modKey, true, time.Time{})
	if !mod.applyGrant(&yeniCert) {
		t.Fatal("yeniden verilen sertifika geçerli olmalı")
	}
	time.Sleep(1100 * time.Millisecond)
	yeniYasak := SignModeratorBan(modPriv, yeniCert, yeniHedef.String(), "yeni", time.Time{}, true)
	if !mod.applyBan(&yeniYasak) {
		t.Fatal("yetkisi geri verilen moderatörün yasağı uygulanmalıydı")
	}
	mod2, err := New(dir, peer.ID(""))
	if err != nil {
		t.Fatal(err)
	}
	if !mod2.IsBanned(yeniHedef) {
		t.Fatal("yeniden yetkilendirmeden sonraki yasak yeniden başlatmada kalmalıydı")
	}
	if mod2.IsBanned(eskiHedef) {
		t.Fatal("iptalden önceki yasak geri gelmemeli")
	}
}

func hexKey(pub []byte) string { return hex.EncodeToString(pub) }
