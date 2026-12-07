package moderation

// sertifika.go — moderatör sertifikalarının ağ üzerinden dağıtımı.
//
// Kurucu birini moderatör yaptığında sertifika "grant" mesajıyla moderasyon
// kanalına yayımlanır. Her düğüm kurucu imzasını doğrular, sertifikayı
// bans/mod_<anahtar>.json olarak saklar: sertifika kendisine verilmişse
// moderasyon yetkisi (FindModCert) böylece gelir, başkasınınsa o kişinin rolü
// bilinir (KnownCert). Sertifika tek başına bir yetki taşımaz: kullanmak
// için moderatörün kendi özel anahtarıyla imza atması gerekir; bu yüzden
// yayımlanması güvenlidir.
//
// Kurucu ve moderatör o an çevrimiçi olmayabilir: kurucunun düğümü bildiği
// sertifikaları ve iptalleri, moderatörün düğümü de kendi sertifikasını
// düzenli olarak yeniden yayımlar (grantRepublishLoop). Eski sürümler "grant"
// türünü tanımaz ve yok sayar.

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/network"
)

// Yeniden yayımlamanın ilk gecikmesi ve aralığı; testler değiştirir.
var (
	grantRepublishDelay    = 20 * time.Second
	grantRepublishInterval = 10 * time.Minute
)

// SetSelfKey, bu düğümün genel anahtarını (hex) bildirir; yeniden yayımlama
// neyin yayımlanacağına buna göre karar verir.
func (m *Moderator) SetSelfKey(pubHex string) {
	m.mu.Lock()
	m.selfKey = strings.ToLower(pubHex)
	m.mu.Unlock()
}

// KnownCert, key'e verilmiş, şu an geçerli (süresi dolmamış, iptal
// edilmemiş) bir moderatör sertifikası biliniyorsa onun kopyasını döner.
func (m *Moderator) KnownCert(key string) *ModeratorCert {
	m.mu.RLock()
	c, ok := m.certs[strings.ToLower(key)]
	m.mu.RUnlock()
	if !ok || !m.verifyCert(c) {
		return nil
	}
	return &c
}

// PublishGrant, cert'i moderasyon kanalına yayımlar.
func (m *Moderator) PublishGrant(ctx context.Context, topic *network.Topic, cert ModeratorCert) error {
	if topic == nil {
		return fmt.Errorf("moderation: moderasyon kanalı yok")
	}
	data, err := json.Marshal(Envelope{Type: "grant", Grant: &cert})
	if err != nil {
		return err
	}
	return topic.Publish(ctx, data)
}

// GrantAndPublish, IssueGrant gibi sertifikayı imzalayıp kaydeder, sonra
// ağda yayımlar: sertifika kişiye elle iletilmeden ulaşır.
func (m *Moderator) GrantAndPublish(ctx context.Context, topic *network.Topic, founderPriv ed25519.PrivateKey,
	targetKeyHex string, expiresAt time.Time, permanent bool) (ModeratorCert, string, error) {
	cert, path, err := m.IssueGrant(founderPriv, targetKeyHex, expiresAt, permanent)
	if err != nil {
		return ModeratorCert{}, "", err
	}
	m.applyGrant(&cert)
	if err := m.PublishGrant(ctx, topic, cert); err != nil {
		return cert, path, fmt.Errorf("moderation: sertifika yayımlanamadı: %w", err)
	}
	return cert, path, nil
}

// applyGrant, kurucu imzalı geçerli bir sertifikayı bilinenlere ekler ve
// saklar; aynı kişi için daha yeni bir sertifika varsa eskisini yok sayar.
// Sertifika geçerliyse (yeni ya da zaten biliniyor) true döner.
func (m *Moderator) applyGrant(cert *ModeratorCert) bool {
	if cert == nil || len(cert.ModeratorKey) != 2*ed25519.PublicKeySize || len(cert.Sig) != 2*ed25519.SignatureSize {
		return false
	}
	key := strings.ToLower(cert.ModeratorKey)
	m.mu.RLock()
	eski, var_ := m.certs[key]
	m.mu.RUnlock()
	if var_ && eski.Sig == cert.Sig {
		return true
	}
	if var_ && !cert.IssuedAt.After(eski.IssuedAt) {
		return false
	}
	if !m.verifyCert(*cert) {
		return false
	}
	m.mu.Lock()
	if eski, ok := m.certs[key]; ok && !cert.IssuedAt.After(eski.IssuedAt) {
		m.mu.Unlock()
		return true
	}
	m.certs[key] = *cert
	m.mu.Unlock()
	m.saveJSON("mod_"+key+".json", cert)
	m.invalidateCertCache()
	return true
}

// saveRevokeMsg, imzalı bir iptali bans/revoke_<anahtar>.json olarak saklar;
// açılışta PublishSavedBans ve yeniden yayımlama onu yeniden duyurur.
func (m *Moderator) saveRevokeMsg(rev RevokeMsg) {
	m.saveJSON("revoke_"+strings.ToLower(rev.ModeratorKey)+".json", rev)
}

func (m *Moderator) saveJSON(ad string, v any) {
	if m.dataDir == "" {
		return
	}
	dir := filepath.Join(m.dataDir, "bans")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	if data, err := json.MarshalIndent(v, "", "  "); err == nil {
		_ = dosya.AtomikYaz(filepath.Join(dir, ad), data, 0o600)
	}
}

// invalidateCertCache, FindOwnCert'in önbelleğini boşaltır: yeni gelen bir
// sertifika ya da iptal hemen etkili olsun.
func (m *Moderator) invalidateCertCache() {
	m.certCacheMu.Lock()
	m.certCache = nil
	m.certCacheMu.Unlock()
}

// loadSavedCerts, bans/ altındaki imzalı iptalleri ve sertifikaları okur.
// Önce iptaller: bir sertifikanın geçerliliği onlara bağlıdır.
func (m *Moderator) loadSavedCerts() {
	if m.dataDir == "" || m.isDisabled() {
		return
	}
	dir := filepath.Join(m.dataDir, "bans")
	girdiler, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	oku := func(ad string, v any) bool {
		veri, err := os.ReadFile(filepath.Join(dir, ad))
		return err == nil && len(veri) <= 4096 && json.Unmarshal(veri, v) == nil
	}
	for _, g := range girdiler {
		ad := g.Name()
		if g.IsDir() || !strings.HasPrefix(ad, "revoke_") || !strings.HasSuffix(ad, ".json") {
			continue
		}
		var rev RevokeMsg
		if !oku(ad, &rev) || rev.ModeratorKey == "" {
			continue
		}
		sig, err := hex.DecodeString(rev.Sig)
		if err != nil || !ed25519.Verify(m.founder, fmt.Appendf(nil, "revoke|%s|%d", rev.ModeratorKey, rev.IssuedAt.Unix()), sig) {
			continue
		}
		key := strings.ToLower(rev.ModeratorKey)
		if eski, ok := m.revokeMsgs[key]; !ok || rev.IssuedAt.After(eski.IssuedAt) {
			m.revokeMsgs[key] = rev
		}
		if eski, ok := m.revoked[rev.ModeratorKey]; !ok || rev.IssuedAt.After(eski) {
			m.revoked[rev.ModeratorKey] = rev.IssuedAt
		}
	}
	for _, g := range girdiler {
		ad := g.Name()
		if g.IsDir() || !strings.HasPrefix(ad, "mod_") || !strings.HasSuffix(ad, ".json") {
			continue
		}
		var cert ModeratorCert
		if !oku(ad, &cert) || !m.verifyCert(cert) {
			continue
		}
		key := strings.ToLower(cert.ModeratorKey)
		if eski, ok := m.certs[key]; !ok || cert.IssuedAt.After(eski.IssuedAt) {
			m.certs[key] = cert
		}
	}
}

// grantRepublishLoop, sertifikaları ve iptalleri kısa bir gecikmeden sonra
// ve ardından düzenli aralıklarla yeniden yayımlar.
func (m *Moderator) grantRepublishLoop(ctx context.Context, topic *network.Topic) {
	zamanlayici := time.NewTimer(grantRepublishDelay)
	defer zamanlayici.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-zamanlayici.C:
			m.republishGrants(ctx, topic)
			zamanlayici.Reset(grantRepublishInterval)
		}
	}
}

// republishGrants: kurucunun düğümü bildiği bütün geçerli sertifikaları ve
// iptalleri, moderatörün düğümü yalnızca kendi sertifikasını yayımlar.
// Başkaları yayımlamaz; ağdaki mesaj sayısı moderatör sayısıyla sınırlı kalır.
func (m *Moderator) republishGrants(ctx context.Context, topic *network.Topic) {
	if topic == nil || m.isDisabled() {
		return
	}
	m.mu.RLock()
	self := m.selfKey
	kurucu := self != "" && strings.EqualFold(self, hex.EncodeToString(m.founder))
	var certs []ModeratorCert
	for key, c := range m.certs {
		if kurucu || key == self {
			certs = append(certs, c)
		}
	}
	var iptaller []RevokeMsg
	if kurucu {
		for _, r := range m.revokeMsgs {
			iptaller = append(iptaller, r)
		}
	}
	m.mu.RUnlock()
	for _, c := range certs {
		if m.verifyCert(c) {
			_ = m.PublishGrant(ctx, topic, c)
		}
	}
	for _, r := range iptaller {
		_ = m.PublishRevoke(ctx, topic, r)
	}
}
