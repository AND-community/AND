package masaustu

// cekirdek.go — girişten sonra kurulan AND çekirdeğinin arayüze bağlanması:
// canlı olaylar (yeni ileti, konu, yanıt, ağ durumu, tema, güncelleme).

import (
	"context"
	"encoding/hex"
	"sync"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/bildirim"
	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/internal/peersync"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/internal/profile"
	"github.com/lucian95511/and/internal/tui"
	pkgvitrin "github.com/lucian95511/and/internal/vitrin"
	"github.com/lucian95511/and/internal/webgiris"
	"github.com/lucian95511/and/pluginapi"
	"github.com/lucian95511/and/ui"
)

// Cekirdek, cmd/and'ın kurduğu ve masaüstü arayüzünün kullandığı AND
// bileşenleridir; terminal arayüzüne (tui.Run) verilenlerin aynısı.
type Cekirdek struct {
	Kimlik     *stdcrypto.Identity
	Dugum      *network.Node
	Forum      *forum.Forum
	Profil     *profile.Store
	Vitrin     *pkgvitrin.Magaza
	Bildirim   *bildirim.Merkez
	Eklentiler []pluginmgr.Plugin
	// APIAdresi, eklenti API'sinin adresidir; boşsa eklentiler açılamaz.
	APIAdresi string
	// EklentiAnahtari, bir eklentiye yalnızca onaylanan izinleri taşıyan
	// API anahtarı üretir (bkz. pluginapi.Server.EklentiAnahtari).
	EklentiAnahtari func(eklenti string, izinler []string) (anahtar string, geriAl func(), err error)
	// EklentiKapsami, yeni kurulan bir eklentinin yayıncı alanını ve izinli
	// HTTPS alan adlarını çalışma anında pluginapi sunucusuna bildirir.
	EklentiKapsami func(eklenti, yayinci string, alanAdlari []string)
	// EklentiKapsamiSil, kaldırılan bir eklentinin kapsamını ve açık P2P
	// aboneliklerini kapatır.
	EklentiKapsamiSil func(eklenti string)
	Senkron           func() peersync.Status
	OkunmamisDM       func() int
	// Uyari, açılışta kullanıcıya gösterilecek bir uyarıdır (ör. veritabanı
	// onarıldı).
	Uyari  string
	Kurucu bool
	// Moderasyon, kurucu ve moderatörlerin silme ve atama işlemleridir; nil
	// ise bu düğmeler gösterilmez (bkz. YeniModerasyon).
	Moderasyon *Moderasyon
	// Guncelleme, indirilen yeni sürümü; Tema, bir tema eklentisinin
	// uyguladığı temayı bildirir. İkisi de nil olabilir.
	Guncelleme        <-chan tui.UpdateReadyMsg
	GuncellemeDenetim GuncellemeDenetim
	Tema              <-chan pluginapi.ThemeReq
	// Harici, VS Code bağlantısını (eklenti API'sinin harici dinleyicisi)
	// açıp kapatır; nil ise Ayarlar'da gösterilmez.
	Harici HariciDenetim
	// WebGiris, "AND ile Giriş"tir (web sitelerine AND kimliğiyle giriş);
	// nil ise Ayarlar'da gösterilmez. WebGirisSema, ayar açılıp kapanınca
	// and:// kaydını yapar ya da siler (nil olabilir).
	WebGiris     *webgiris.Servis
	WebGirisSema func(acik bool)
	// GomuluEklentiler, alt süreç açmadan aynı süreçte (io.Pipe ile)
	// çalıştırılacak eklentilerin kurucularıdır (mobil uygulamalar için).
	GomuluEklentiler map[string]func(istemci *pluginapi.Client, veriDizini string) arayuz.Model
	// ResmiGomulu, indirilebilir ikili olmadan Ayarlar › Resmi eklentiler
	// üzerinden kurulup kaldırılabilen gömülü resmi eklenti kataloğudur.
	ResmiGomulu []pluginmgr.Plugin
}

// cekirdek, Cekirdek'in arayüz tarafındaki çalışma durumudur.
type cekirdek struct {
	Cekirdek
	dir     string
	anahtar string // kendi genel anahtarımız (hex)
	peerID  string

	mu         sync.Mutex
	eklentiler []pluginmgr.Plugin // etkin/kapalı durumu Ayarlar'dan değişir
}

func yeniCekirdek(dir string, c Cekirdek) *cekirdek {
	d := &cekirdek{Cekirdek: c, dir: dir, eklentiler: append([]pluginmgr.Plugin(nil), c.Eklentiler...)}
	if c.Kimlik != nil {
		d.anahtar = hex.EncodeToString(c.Kimlik.PublicKey())
	}
	if c.Dugum != nil {
		d.peerID = c.Dugum.Host.ID().String()
	}
	return d
}

// rol, yazarın moderatör ya da kurucuysa etkin dildeki rol adıdır; sıradan
// üyeler için boştur.
func (d *cekirdek) rol(yazar string) string {
	if d.Profil == nil {
		return ""
	}
	r := d.Profil.RoleOf(yazar)
	if r == profile.RoleMember {
		return ""
	}
	return dil.T(r.Label())
}

// olaylariIlet, çekirdeğin olaylarını arayüze iletir; ctx bitince ya da
// pencere kapanınca durur.
func (u *Uygulama) olaylariIlet(ctx context.Context, d *cekirdek) {
	var (
		konular         <-chan *forum.Post
		yanitlar        <-chan *forum.Reply
		silinenler      <-chan string
		silinenYanitlar <-chan *forum.Reply
		bildirimler     <-chan bildirim.Olay
		vitrinDegisti   <-chan struct{}
	)
	if d.Forum != nil {
		konular, yanitlar, silinenler = d.Forum.NewPosts(), d.Forum.NewReplies(), d.Forum.DeletedPosts()
		silinenYanitlar = d.Forum.SilinenYanitlar()
	}
	if d.Bildirim != nil {
		var birak func()
		bildirimler, birak = d.Bildirim.Abone()
		defer birak()
	}
	if d.Vitrin != nil {
		vitrinDegisti = d.Vitrin.Degisti()
	}
	tik := time.NewTicker(5 * time.Second)
	defer tik.Stop()
	u.yayin.gonder("durum", u.durumOzeti(d))
	for {
		select {
		case <-ctx.Done():
			return
		case <-u.bitti:
			return
		case p, ok := <-konular:
			if !ok {
				konular = nil
				continue
			}
			u.yayin.gonder("forum", map[string]string{"tur": "konu", "konu": p.ID, "kategori": p.Category})
		case r, ok := <-yanitlar:
			if !ok {
				yanitlar = nil
				continue
			}
			u.yayin.gonder("forum", map[string]string{"tur": "yanit", "konu": r.PostID})
			if d.Bildirim != nil && d.Forum != nil && r.AuthorKey != d.anahtar {
				if p := d.Forum.PostByID(r.PostID); p != nil && p.AuthorKey == d.anahtar {
					_, _, _ = d.Bildirim.Ekle(bildirim.Girdi{
						Kaynak:       bildirim.KaynakForum,
						KaynakEtiket: dil.T("Forum"),
						Baslik:       dil.F("%s konuna yanıt yazdı", r.AuthorName),
						Metin:        p.Title,
						Tur:          bildirim.TurBilgi,
						Hedef:        "konu:" + r.PostID,
						Grup:         "forum-yanit:" + r.PostID,
					})
				}
			}
		case id, ok := <-silinenler:
			if !ok {
				silinenler = nil
				continue
			}
			u.yayin.gonder("forum", map[string]string{"tur": "silindi", "konu": id})
		case r, ok := <-silinenYanitlar:
			if !ok {
				silinenYanitlar = nil
				continue
			}
			u.yayin.gonder("forum", map[string]string{"tur": "yanit", "konu": r.PostID})
		case o, ok := <-bildirimler:
			if !ok {
				bildirimler = nil
				continue
			}
			if o.Bildirim != nil && !d.gecerliBildirimKaynagi(o.Bildirim.Kaynak) {
				continue
			}
			o.Okunmamis = d.gecerliOkunmamisSayisi()
			u.yayin.gonder("bildirim", o)
		case g, ok := <-d.Guncelleme:
			if !ok {
				d.Guncelleme = nil
				continue
			}
			metin := dil.F("%s indirildi — çıkışta otomatik yenilenir", g.Version)
			if g.Eklentiler > 0 {
				metin = dil.F("%s ve %d eklenti indirildi — çıkışta otomatik yenilenir", g.Version, g.Eklentiler)
			}
			u.guncelleme.Store(&metin)
			if gy, ok := d.GuncellemeDenetim.(*GuncellemeYoneticisi); ok {
				gy.OtomatikSurumHazir(g.Version, metin)
			}
			u.yayin.gonder("durum", u.durumOzeti(d))
			if d.Bildirim != nil {
				_, _, _ = d.Bildirim.Ekle(bildirim.Girdi{
					Kaynak:       bildirim.KaynakAND,
					KaynakEtiket: "AND",
					Baslik:       dil.T("Yeni sürüm hazır"),
					Metin:        metin,
					Tur:          bildirim.TurIyi,
					Hedef:        "ayarlar/sistem",
					Grup:         "guncelleme",
				})
			}
		case t, ok := <-d.Tema:
			if !ok {
				d.Tema = nil
				continue
			}
			tema := ui.Normalize(ui.Theme{ThemeName: t.ThemeName, Accent: t.Accent, SelBG: t.SelBG,
				SelFG: t.SelFG, Muted: t.Muted, Name: t.Name, Badge: t.Badge})
			tui.SaveTheme(u.dir, tema)
			u.yayin.gonder("tema", temaRenkleri(tema))
		case _, ok := <-vitrinDegisti:
			if !ok {
				vitrinDegisti = nil
				continue
			}
			u.yayin.gonder("vitrin", true)
		case <-tik.C:
			u.yayin.gonder("durum", u.durumOzeti(d))
		}
	}
}

// durumOzeti, kenar çubuğunun ve üst çubuğun gösterdiği anlık durumdur.
func (u *Uygulama) durumOzeti(d *cekirdek) map[string]any {
	o := map[string]any{}
	if d.Dugum != nil {
		ag := d.Dugum.Durum()
		o["esler"] = ag.BagliEs
		o["andEsler"] = ag.ANDEs + ag.SinirliEs
		o["erisim"] = erisimEtiketi(ag.Erisim)
		o["erisimDurum"] = erisimDurumu(ag.Erisim)
	}
	if d.Senkron != nil {
		s := d.Senkron()
		if !s.LastSuccess.IsZero() {
			o["senkron"] = s.LastSuccess
		}
	}
	if d.OkunmamisDM != nil && d.eklentiEtkinMi("ozel_chat") {
		o["okunmamisDM"] = d.OkunmamisDM()
	}
	if d.Bildirim != nil {
		o["okunmamisBildirim"] = d.gecerliOkunmamisSayisi()
	}
	if d.GuncellemeDenetim != nil {
		gd := d.GuncellemeDenetim.Durum()
		o["guncellemeDurumu"] = gd
		if gd.Bildirim != "" && gd.Asama == GuncellemeHazir {
			o["guncelleme"] = gd.Bildirim
		}
	}
	if g := u.guncelleme.Load(); g != nil {
		o["guncelleme"] = *g
	}
	return o
}

func (d *cekirdek) eklentiEtkinMi(ad string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, p := range d.eklentiler {
		if p.Enabled && p.Name() == ad {
			return true
		}
	}
	return false
}

func erisimEtiketi(e network.Erisilebilirlik) string {
	switch e {
	case network.ErisimAcik:
		return dil.T("erişilebilir")
	case network.ErisimRoleIle:
		return dil.T("röle üzerinden")
	case network.ErisimKapali:
		return dil.T("erişilemiyor")
	}
	return dil.T("belirleniyor")
}

func erisimDurumu(e network.Erisilebilirlik) string {
	switch e {
	case network.ErisimAcik, network.ErisimRoleIle:
		return "iyi"
	case network.ErisimKapali:
		return "uyari"
	}
	return "soluk"
}
