package moderation

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
)

// newDirMod, kurucu anahtarı founderPub olan ve dir'de kalıcı veri tutan bir
// Moderator kurar.
func newDirMod(t *testing.T, founderPub ed25519.PublicKey, dir string) *Moderator {
	t.Helper()
	old := FounderPubKeyHex
	FounderPubKeyHex = hex.EncodeToString(founderPub)
	t.Cleanup(func() { FounderPubKeyHex = old })
	mod, err := New(dir, peer.ID(""))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return mod
}

func signRevokeAt(founderPriv ed25519.PrivateKey, key string, at time.Time) RevokeMsg {
	at = at.UTC().Truncate(time.Second)
	sig := ed25519.Sign(founderPriv, fmt.Appendf(nil, "revoke|%s|%d", key, at.Unix()))
	return RevokeMsg{ModeratorKey: key, IssuedAt: at, Sig: hex.EncodeToString(sig)}
}

// Eski sürümler founder.key'e ilk çalıştıranın kendi anahtarını yazıyordu.
// Gömülü kurucu anahtarı o dosyadan önce gelmeli ve dosyayı düzeltmeli.
func TestLoadFounderKey_GomuluAnahtarEskiDosyayiEzer(t *testing.T) {
	dir := t.TempDir()
	kurucuPub, _ := genKey(t)
	kurucuHex := hex.EncodeToString(kurucuPub)
	benPub, _ := genKey(t)
	benHex := hex.EncodeToString(benPub)

	if err := os.WriteFile(filepath.Join(dir, FounderKeyFile), []byte(benHex), 0o600); err != nil {
		t.Fatal(err)
	}
	old := FounderPubKeyHex
	FounderPubKeyHex = kurucuHex
	defer func() { FounderPubKeyHex = old }()

	kurucuMu, err := LoadFounderKey(dir, benHex)
	if err != nil {
		t.Fatalf("LoadFounderKey: %v", err)
	}
	if kurucuMu {
		t.Fatal("eski founder.key kendi anahtarımızı gösterse de kurucu sayılmamalıydık")
	}
	if !strings.EqualFold(FounderPubKeyHex, kurucuHex) {
		t.Fatalf("FounderPubKeyHex gömülü anahtar kalmalıydı, oldu: %s", FounderPubKeyHex)
	}
	veri, _ := os.ReadFile(filepath.Join(dir, FounderKeyFile))
	if got := strings.TrimSpace(string(veri)); !strings.EqualFold(got, kurucuHex) {
		t.Fatalf("founder.key düzeltilmeliydi, içeriği: %s", got)
	}
}

func TestVarsayilanKurucuAnahtariGomulu(t *testing.T) {
	raw, err := hex.DecodeString(agKurucuAnahtari)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		t.Fatalf("agKurucuAnahtari geçerli bir Ed25519 genel anahtarı değil: %v", err)
	}
	if agKurucuAnahtari == defaultFounderPubKeyHex {
		t.Fatal("ağ kurucu anahtarı yer tutucu olmamalı")
	}
}

func TestApplyGrant_SaklanirVeYenidenYuklenir(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	dir := t.TempDir()
	mod := newDirMod(t, kurucuPub, dir)
	modPub, _ := genKey(t)
	modKey := hex.EncodeToString(modPub)
	cert := signCert(kurucuPriv, modKey, true, time.Time{})

	if !mod.applyGrant(&cert) {
		t.Fatal("geçerli sertifika kabul edilmeliydi")
	}
	if mod.KnownCert(modKey) == nil {
		t.Fatal("KnownCert sertifikayı bilmeliydi")
	}
	if FindModCert(dir, modKey) == nil {
		t.Fatal("sertifika bans/ altına yazılmalıydı (FindModCert onu bulmalıydı)")
	}
	if c := mod.FindOwnCert(modKey); c == nil {
		t.Fatal("FindOwnCert sertifikayı bulmalıydı")
	}

	mod2, err := New(dir, peer.ID(""))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if mod2.KnownCert(strings.ToUpper(modKey)) == nil {
		t.Fatal("yeniden açılışta sertifika diskten yüklenmeliydi")
	}
}

func TestApplyGrant_YanlisImzaReddedilir(t *testing.T) {
	kurucuPub, _ := genKey(t)
	mod := newDirMod(t, kurucuPub, t.TempDir())
	_, sahtePriv := genKey(t)
	modPub, _ := genKey(t)
	modKey := hex.EncodeToString(modPub)
	cert := signCert(sahtePriv, modKey, true, time.Time{})

	if mod.applyGrant(&cert) {
		t.Fatal("kurucu imzalamamış sertifika reddedilmeliydi")
	}
	if mod.KnownCert(modKey) != nil {
		t.Fatal("reddedilen sertifika bilinmemeli")
	}
	if mod.applyGrant(nil) || mod.applyGrant(&ModeratorCert{ModeratorKey: "ab", Sig: "cd"}) {
		t.Fatal("eksik sertifika reddedilmeliydi")
	}
}

func TestApplyGrant_EskiSertifikaYenisiniEzmez(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	mod := newDirMod(t, kurucuPub, t.TempDir())
	modPub, _ := genKey(t)
	modKey := hex.EncodeToString(modPub)
	simdi := time.Now()
	eski := signCertIssuedAt(kurucuPriv, modKey, true, simdi.Add(-time.Hour), time.Time{})
	yeni := signCertIssuedAt(kurucuPriv, modKey, true, simdi, time.Time{})

	mod.applyGrant(&yeni)
	if mod.applyGrant(&eski) {
		t.Fatal("daha eski sertifika yenisinin yerine geçmemeli")
	}
	if c := mod.KnownCert(modKey); c == nil || c.Sig != yeni.Sig {
		t.Fatal("bilinen sertifika en yenisi kalmalıydı")
	}
}

// İptaller yeniden yayımlandığından eskisi yenisinden sonra gelebilir; iptal
// kaydı geriye alınmamalı.
func TestApplyRevoke_EskiIptalYenisiniGeriAlmaz(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	mod := newDirMod(t, kurucuPub, t.TempDir())
	modPub, _ := genKey(t)
	modKey := hex.EncodeToString(modPub)
	simdi := time.Now()

	ilkIptal := signRevokeAt(kurucuPriv, modKey, simdi.Add(-3*time.Hour))
	arada := signCertIssuedAt(kurucuPriv, modKey, true, simdi.Add(-2*time.Hour), time.Time{})
	sonIptal := signRevokeAt(kurucuPriv, modKey, simdi.Add(-time.Hour))

	if !mod.applyRevoke(&sonIptal) || !mod.applyRevoke(&ilkIptal) {
		t.Fatal("imzalı iptaller kabul edilmeliydi")
	}
	if mod.verifyCert(arada) {
		t.Fatal("son iptalden önce verilmiş sertifika geçersiz kalmalıydı")
	}
}

func TestLoadSavedCerts_IptalEdilenSertifikaYuklenmez(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	dir := t.TempDir()
	mod := newDirMod(t, kurucuPub, dir)
	modPub, _ := genKey(t)
	modKey := hex.EncodeToString(modPub)
	cert := signCertIssuedAt(kurucuPriv, modKey, true, time.Now().Add(-time.Hour), time.Time{})
	mod.applyGrant(&cert)
	iptal := signRevokeAt(kurucuPriv, modKey, time.Now())
	mod.applyRevoke(&iptal)
	if mod.KnownCert(modKey) != nil {
		t.Fatal("iptal edilen sertifika geçerli sayılmamalı")
	}
	if _, err := os.Stat(filepath.Join(dir, "bans", "revoke_"+modKey+".json")); err != nil {
		t.Fatalf("imzalı iptal saklanmalıydı: %v", err)
	}

	// active_revocations.json olmasa bile imzalı iptal dosyası yeterli.
	_ = os.Remove(filepath.Join(dir, "active_revocations.json"))
	mod2, err := New(dir, peer.ID(""))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if mod2.KnownCert(modKey) != nil || FindModCert(dir, modKey) != nil && mod2.VerifyModeratorCert(*FindModCert(dir, modKey)) {
		t.Fatal("yeniden açılışta iptal edilmiş sertifika geçerli sayılmamalı")
	}
}

func TestGrantAndPublish_DigerDugumeUlasir(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	modA := newDirMod(t, kurucuPub, t.TempDir())
	dirB := t.TempDir()
	modB := newDirMod(t, kurucuPub, dirB)

	topicA, topicB, ctx := twoConnectedTopics(t, "test/grant-publish")
	modB.Start(ctx, topicB)
	t.Cleanup(modB.Stop)

	hedefPub, _ := genKey(t)
	hedef := hex.EncodeToString(hedefPub)
	if _, _, err := modA.GrantAndPublish(ctx, topicA, kurucuPriv, hedef, time.Time{}, true); err != nil {
		t.Fatalf("GrantAndPublish: %v", err)
	}
	if modA.KnownCert(hedef) == nil {
		t.Fatal("veren düğüm sertifikayı hemen bilmeliydi")
	}
	bekle(t, ctx, func() bool { return modB.KnownCert(hedef) != nil && FindModCert(dirB, hedef) != nil },
		"sertifika ağ üzerinden diğer düğüme ulaşıp saklanmalıydı")
}

// Moderatörün düğümü yalnızca kendi sertifikasını, kurucunun düğümü
// bildiklerinin hepsini (ve iptalleri) yeniden yayımlar.
func TestRepublishGrants(t *testing.T) {
	kurucuPub, kurucuPriv := genKey(t)
	kurucuHex := hex.EncodeToString(kurucuPub)
	benPub, _ := genKey(t)
	ben := hex.EncodeToString(benPub)
	digerPub, _ := genKey(t)
	diger := hex.EncodeToString(digerPub)
	ucuncuPub, _ := genKey(t)
	ucuncu := hex.EncodeToString(ucuncuPub)

	benimki := signCert(kurucuPriv, ben, true, time.Time{})
	digerininki := signCert(kurucuPriv, diger, true, time.Time{})
	ucuncununku := signCertIssuedAt(kurucuPriv, ucuncu, true, time.Now().Add(-time.Hour), time.Time{})
	ucuncuIptal := signRevokeAt(kurucuPriv, ucuncu, time.Now())

	t.Run("moderatör", func(t *testing.T) {
		modA := newDirMod(t, kurucuPub, t.TempDir())
		modA.SetSelfKey(ben)
		modA.applyGrant(&benimki)
		modA.applyGrant(&digerininki)
		modB := newDirMod(t, kurucuPub, t.TempDir())
		topicA, topicB, ctx := twoConnectedTopics(t, "test/republish-mod")
		modB.Start(ctx, topicB)
		t.Cleanup(modB.Stop)

		bekle(t, ctx, func() bool {
			modA.republishGrants(ctx, topicA)
			return modB.KnownCert(ben) != nil
		}, "moderatör kendi sertifikasını yeniden yayımlamalıydı")
		if modB.KnownCert(diger) != nil {
			t.Fatal("moderatör başkasının sertifikasını yayımlamamalı")
		}
	})

	t.Run("kurucu", func(t *testing.T) {
		modA := newDirMod(t, kurucuPub, t.TempDir())
		modA.SetSelfKey(kurucuHex)
		modA.applyGrant(&digerininki)
		modA.applyGrant(&ucuncununku)
		modA.applyRevoke(&ucuncuIptal)
		modB := newDirMod(t, kurucuPub, t.TempDir())
		modB.applyGrant(&ucuncununku)
		topicA, topicB, ctx := twoConnectedTopics(t, "test/republish-kurucu")
		modB.Start(ctx, topicB)
		t.Cleanup(modB.Stop)

		bekle(t, ctx, func() bool {
			modA.republishGrants(ctx, topicA)
			return modB.KnownCert(diger) != nil && modB.KnownCert(ucuncu) == nil
		}, "kurucu bildiği sertifikaları ve iptalleri yeniden yayımlamalıydı")
	})
}

// bekle, kosul doğru olana dek kısa aralıklarla dener.
func bekle(t *testing.T, ctx context.Context, kosul func() bool, mesaj string) {
	t.Helper()
	for !kosul() {
		select {
		case <-ctx.Done():
			t.Fatal(mesaj)
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// founder.key başka bir kurucuyu gösteriyorsa o kurucuya göre kurulmuş
// imzasız yasak/iptal kayıtları silinir; anahtar zaten doğruysa dokunulmaz.
func TestLoadFounderKey_EskiKurucununKayitlariSilinir(t *testing.T) {
	kurucuPub, _ := genKey(t)
	kurucuHex := hex.EncodeToString(kurucuPub)
	benPub, _ := genKey(t)
	benHex := hex.EncodeToString(benPub)
	old := FounderPubKeyHex
	FounderPubKeyHex = kurucuHex
	defer func() { FounderPubKeyHex = old }()

	kayitlariYaz := func(dir string) {
		for _, ad := range eskiKurucuDosyalari {
			if err := os.WriteFile(filepath.Join(dir, ad), []byte("[]"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	say := func(dir string) (n int) {
		for _, ad := range eskiKurucuDosyalari {
			if _, err := os.Stat(filepath.Join(dir, ad)); err == nil {
				n++
			}
		}
		return n
	}

	eskiDir := t.TempDir()
	kayitlariYaz(eskiDir)
	_ = os.WriteFile(filepath.Join(eskiDir, FounderKeyFile), []byte(benHex), 0o600)
	if _, err := LoadFounderKey(eskiDir, benHex); err != nil {
		t.Fatal(err)
	}
	if n := say(eskiDir); n != 0 {
		t.Fatalf("eski kurucunun %d kaydı kaldı", n)
	}

	dogruDir := t.TempDir()
	kayitlariYaz(dogruDir)
	_ = os.WriteFile(filepath.Join(dogruDir, FounderKeyFile), []byte(kurucuHex), 0o600)
	if _, err := LoadFounderKey(dogruDir, benHex); err != nil {
		t.Fatal(err)
	}
	if n := say(dogruDir); n != len(eskiKurucuDosyalari) {
		t.Fatalf("doğru kurucunun kayıtları silinmemeliydi, kalan: %d", n)
	}

	yeniDir := t.TempDir() // ilk kurulum: founder.key yok
	kayitlariYaz(yeniDir)
	if _, err := LoadFounderKey(yeniDir, benHex); err != nil {
		t.Fatal(err)
	}
	if n := say(yeniDir); n != len(eskiKurucuDosyalari) {
		t.Fatalf("founder.key yokken kayıtlar silinmemeliydi, kalan: %d", n)
	}
}
