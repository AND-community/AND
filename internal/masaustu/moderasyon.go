package masaustu

// moderasyon.go — kurucu ve moderatörlerin forumdaki yetkileri: herhangi bir
// konuyu ya da yanıtı silmek ve (yalnızca kurucu) moderatör atamak ya da
// moderatörlüğü almak. Silme imzalı bir ModDeleteMsg olarak, atama da ağda
// yayımlanan bir sertifika olarak bütün düğümlere yayılır (bkz.
// forum.IssueModDelete, moderation.GrantAndPublish).

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lucian95511/and/dil"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
)

// Moderasyon, masaüstü arayüzünün moderasyon işlemleridir. Sıfır değeri ya da
// nil işaretçisi hiçbir yetki vermez.
type Moderasyon struct {
	veriDizini string
	mod        *moderation.Moderator
	konu       *network.Topic
	kimlik     *stdcrypto.Identity
	forum      *forum.Forum
	kurucu     bool
	anahtar    string
}

// YeniModerasyon, moderasyon işlemlerini kurar. konu (moderasyon kanalı) nil
// olabilir: o zaman silme yine çalışır, moderatör atanamaz.
func YeniModerasyon(veriDizini string, mod *moderation.Moderator, konu *network.Topic,
	kimlik *stdcrypto.Identity, kurucu bool, f *forum.Forum) *Moderasyon {
	if mod == nil || kimlik == nil {
		return nil
	}
	return &Moderasyon{
		veriDizini: veriDizini, mod: mod, konu: konu, kimlik: kimlik, forum: f, kurucu: kurucu,
		anahtar: hex.EncodeToString(kimlik.PublicKey()),
	}
}

// yetki, bu düğümün şu an kurucu ya da geçerli bir moderatör olup olmadığını
// ve moderatörse sertifikasını döner.
func (m *Moderasyon) yetki() (bool, *moderation.ModeratorCert) {
	if m == nil {
		return false, nil
	}
	return moderation.ResolveAuthority(m.veriDizini, m.mod, m.kurucu, m.anahtar)
}

// silebilir, yazarAnahtar'ın konusunu ya da yanıtını bu düğümün moderasyon
// yetkisiyle silip silemeyeceğini söyler. Moderatörler kurucunun içeriğini
// silemez.
func (m *Moderasyon) silebilir(yazarAnahtar string) bool {
	yetkili, _ := m.yetki()
	if !yetkili {
		return false
	}
	return m.kurucu || !strings.EqualFold(yazarAnahtar, moderation.FounderPubKeyHex)
}

// sil, id'li konuyu ya da yanıtı moderasyon yetkisiyle ağ genelinde siler.
func (m *Moderasyon) sil(ctx context.Context, id string) error {
	yetkili, cert := m.yetki()
	if !yetkili || m.forum == nil {
		return errors.New(dil.T("Bunun için yetkin yok."))
	}
	return m.forum.IssueModDelete(ctx, id, "", m.kurucu, cert)
}

// moderatorMu, anahtar'ın geçerli bir moderatör olduğunun bilinip
// bilinmediğini söyler.
func (m *Moderasyon) moderatorMu(anahtar string) bool {
	return m != nil && m.mod.KnownCert(anahtar) != nil
}

// atayabilir, bu düğümün anahtar'a moderatörlük verip alabileceğini söyler:
// yalnızca kurucu, kendisi dışındakilere.
func (m *Moderasyon) atayabilir(anahtar string) bool {
	if m == nil || !m.kurucu || strings.EqualFold(anahtar, m.anahtar) {
		return false
	}
	raw, err := hex.DecodeString(anahtar)
	return err == nil && len(raw) == 32
}

// ata, anahtar'ı süresiz moderatör yapar ya da (ver false ise) moderatörlüğünü
// alır.
func (m *Moderasyon) ata(ctx context.Context, anahtar string, ver bool) error {
	if !m.atayabilir(anahtar) {
		return errors.New(dil.T("Bunun için yetkin yok."))
	}
	if m.konu == nil {
		return errors.New(dil.T("Moderasyon kanalına bağlanılamadı; biraz sonra yeniden dene."))
	}
	anahtar = strings.ToLower(anahtar)
	if ver {
		_, _, err := m.mod.GrantAndPublish(ctx, m.konu, m.kimlik.PrivateKey(), anahtar, time.Time{}, true)
		return err
	}
	return m.mod.IssueRevoke(ctx, m.konu, moderation.SignRevoke(m.kimlik.PrivateKey(), anahtar))
}

// moderatorAta, POST /api/moderator: {"anahtar": "...", "ver": true|false}.
func (u *Uygulama) moderatorAta(w http.ResponseWriter, r *http.Request, d *cekirdek) {
	var istek struct {
		Anahtar string `json:"anahtar"`
		Ver     bool   `json:"ver"`
	}
	if jsonOku(r, &istek) != nil || istek.Anahtar == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if !d.Moderasyon.atayabilir(istek.Anahtar) {
		hataYaz(w, http.StatusForbidden, dil.T("Bunun için yetkin yok."))
		return
	}
	if err := d.Moderasyon.ata(r.Context(), istek.Anahtar, istek.Ver); err != nil {
		hataYaz(w, http.StatusBadGateway, err.Error())
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true, "moderator": d.Moderasyon.moderatorMu(istek.Anahtar)})
}

// yanitSilIstegi, konuSil'in yanıt kimliği alan dalıdır: yanıtı yalnızca
// kurucu ve moderatörler silebilir.
func (u *Uygulama) yanitSilIstegi(w http.ResponseWriter, r *http.Request, d *cekirdek, y *forum.Reply) {
	if !d.Moderasyon.silebilir(y.AuthorKey) {
		hataYaz(w, http.StatusForbidden, dil.T("Bunun için yetkin yok."))
		return
	}
	if err := d.Moderasyon.sil(r.Context(), y.ID); err != nil {
		hataYaz(w, http.StatusBadGateway, err.Error())
		return
	}
	u.yayin.gonder("forum", map[string]string{"tur": "yanit", "konu": y.PostID})
	jsonYaz(w, map[string]bool{"tamam": true})
}
