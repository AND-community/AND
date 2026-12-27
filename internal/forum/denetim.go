package forum

import (
	"encoding/json"
	"time"
)

// Ağdan gelen içeriğin saklanmadan önceki denetimi. İmza yalnızca içeriği o
// anahtarın yazdığını gösterir; anahtar üretmek bedava olduğundan imzalı içerik
// de düşmanca olabilir. Aynı sınırlar canlı yayında, eşitlemede ve açılışta
// uygulanır: biri gevşek kalırsa kötü içerik oradan girip bütün ağa yayılır.
const (
	enUzunBaslik   = 512
	enUzunYazarAdi = 256
	enUzunKimlik   = 64

	// enUzunSilmeKaydi: moderatör sertifikası ve 256 baytlık gerekçesiyle en
	// uzun geçerli kayıt 3 KB'ı bulmaz.
	enUzunSilmeKaydi = 4096

	// saatSapmasi, saati yanlış bir yazarın içeriğinin ne kadar ileri tarihli
	// olabileceğidir. Saat dilimi yanlış ayarlanmış bir bilgisayar en çok bir
	// güne yakın şaşar; onun yazdıkları reddedilmez.
	saatSapmasi = 24 * time.Hour
)

// tarihGecerli: içerik gelecekten gelmiş ya da saklama süresini çoktan doldurmuş
// olamaz. Tarihler veritabanından UTC okunur ve kimlik ile imza tarihin
// yazılışını kapsar; başka dilimle yazılmış içerik yeniden başlatınca
// doğrulanamaz olurdu.
func tarihGecerli(t, simdi time.Time) bool {
	return t.Location() == time.UTC && t.Before(simdi.Add(saatSapmasi)) && t.After(simdi.Add(-postTTL))
}

// konuGecerli, konunun boyutlarını, kategorisini, tarihini ve kimliğinin
// içeriğinden türediğini denetler (imzayı verifyPost denetler). Kimlik
// denetlenmezse biri, başkasının konusunun kimliğini taşıyan bir konu imzalayıp
// gerçeğinin önüne geçebilir: aynı kimlikli ikinci konu saklanmaz.
func konuGecerli(p *Post, simdi time.Time) bool {
	return p != nil &&
		len(p.Body) <= rlMaxBodyBytes && len(p.Title) <= enUzunBaslik && len(p.AuthorName) <= enUzunYazarAdi &&
		ValidCategory(p.Category) && tarihGecerli(p.CreatedAt, simdi) && p.ID == derivePostID(p)
}

// yanitGecerli, konuGecerli'nin yanıt karşılığıdır.
func yanitGecerli(r *Reply, simdi time.Time) bool {
	return r != nil &&
		len(r.Body) <= rlMaxBodyBytes && len(r.AuthorName) <= enUzunYazarAdi &&
		tarihGecerli(r.CreatedAt, simdi) && r.ID == deriveReplyID(r)
}

// silmeGecerli, kendi silme kaydının imzasını ve kimliğinin boyunu denetler.
func silmeGecerli(d *DeleteMsg) bool {
	return len(d.PostID) <= enUzunKimlik && verifyDeleteMsg(d)
}

// konuBiliniyor, konunun bu düğümde olduğunu ya da silindiğini söyler.
func (f *Forum) konuBiliniyor(id string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	_, var_ := f.byID[id]
	_, silindi := f.deleted[id]
	return var_ || silindi
}

// yanitGerekmez, yanıtın konusunun bu düğümde olmadığını ya da yanıtın zaten
// bilindiğini (silinmiş olanlar dahil) söyler.
func (f *Forum) yanitGerekmez(r *Reply) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	if _, konuVar := f.byID[r.PostID]; !konuVar {
		return true
	}
	if _, silindi := f.deleted[r.ID]; silindi {
		return true
	}
	for _, ex := range f.replies[r.PostID] {
		if ex.ID == r.ID {
			return true
		}
	}
	return false
}

// silmeKaydiniUygula, eşitlemeyle gelen bir silme kaydını uygular. Kayıt önce
// kendi silmesi (DeleteMsg), doğrulanamazsa moderatör ya da kurucu silmesi
// (ModDeleteMsg) olarak denenir: imza payload'ları kesişmediğinden (bkz.
// deleteMsgPayload, ModDeletePayload, FounderDeletePayload) biri diğeri
// gibi kabul edilemez. Saklanan ve yayılan, gelen metin değil kaydın yeniden
// kodlanmış halidir; yoksa imzalı bir silmeye eklenen dolgu bütün düğümlere
// yayılıp eşitleme isteklerini sınırın üstüne çıkarırdı.
func (f *Forum) silmeKaydiniUygula(js string) {
	var d DeleteMsg
	if json.Unmarshal([]byte(js), &d) == nil && silmeGecerli(&d) {
		if f.rl.muted(d.AuthorKey) || f.authorBanned(d.AuthorKey) {
			return
		}
		// Bilinen silme kotadan düşmez (bkz. silmeBiliniyor).
		if f.silmeBiliniyor(d.PostID, d.AuthorKey) || !f.silmeKotasiIzin(d.PostID, d.AuthorKey) {
			return
		}
		if yalin, err := json.Marshal(&d); err == nil {
			f.applyDelete(d.PostID, d.AuthorKey, yalin)
		}
		return
	}
	var md ModDeleteMsg
	if json.Unmarshal([]byte(js), &md) == nil && len(md.PostID) <= enUzunKimlik {
		f.applyModDelete(&md)
	}
}

// jsonBoyu, v'nin JSON olarak kaç bayt tuttuğunu döner; v kodlanamıyorsa -1.
func jsonBoyu(v any) int {
	b, err := json.Marshal(v)
	if err != nil {
		return -1
	}
	return len(b) + 1 // aradaki virgül
}

// butce, bir eşitleme mesajının kalan bayt hakkıdır.
type butce int

// al, v sığıyorsa payını düşer ve true döner. Kodlanamayan bir kayıt sığmaz
// sayılır: tek bozuk kayıt bütün mesajı kodlanamaz yapmasın.
func (b *butce) al(v any) bool {
	n := jsonBoyu(v)
	if n < 0 || n > int(*b) {
		return false
	}
	*b -= butce(n)
	return true
}

// sigdir, silme kayıtlarının sondan (en son eklenenlerden) başlayarak toplam
// sinir bayta sığanlarını döner.
func sigdir(kayitlar []string, sinir butce) []string {
	i := len(kayitlar)
	for i > 0 && sinir.al(kayitlar[i-1]) {
		i--
	}
	return kayitlar[i:]
}
