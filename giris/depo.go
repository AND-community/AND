package giris

import (
	"sync"
	"time"
)

// Kayıt durumları.
const (
	DurumBekliyor   = "bekliyor"   // istek üretildi, belge gelmedi
	DurumTamam      = "tamam"      // AND'ın belgesi doğrulandı (yol 1), tarayıcı henüz almadı
	DurumKullanildi = "kullanildi" // giriş yapıldı; istek bir daha kullanılamaz
)

// Kayit, sitenin bir giriş isteği için sakladığıdır.
type Kayit struct {
	Istek         Istek      `json:"istek"`
	TarayiciOzeti string     `json:"tarayici_ozeti"` // and_giris çerezinin SHA-256'sı (hex)
	Durum         string     `json:"durum"`
	Kullanici     *Kullanici `json:"kullanici,omitempty"`
	Denemeler     int        `json:"denemeler"` // koda göre getirme sayısı
}

// Depo, giriş isteklerini saklar. Çok sunuculu siteler kendi deposunu
// (veritabanı, Redis…) bu arayüzle verir; kod, Istek.Kod'un KodNormalize
// edilmiş hâlidir.
type Depo interface {
	Kaydet(Kayit) error
	ID(id string) (Kayit, bool)
	Kod(kod string) (Kayit, bool)
	Guncelle(Kayit) error
}

// bellekDepoSiniri, bellek deposunun en çok tuttuğu kayıt sayısıdır; aşılınca
// en eski kayıt düşer (sel saldırısında bellek sınırlı kalır).
const bellekDepoSiniri = 10000

type bellekDepo struct {
	mu      sync.Mutex
	idIle   map[string]Kayit
	kodIle  map[string]string
	eklendi map[string]time.Time
	sira    []string // eklenme sırasıyla kimlikler (en eski başta)
}

// BellekDepo, tek süreçli siteler için bellek içi depodur. Eklenmesinin
// üzerinden iki istek ömrü geçen kayıtları her kayıtta ayıklar (gerçek saate
// göre; sitenin Ayar.Saat'i ne olursa olsun) ve en çok bellekDepoSiniri
// kayıt tutar: dolunca en eski kayıt düşer.
func BellekDepo() Depo {
	return &bellekDepo{idIle: map[string]Kayit{}, kodIle: map[string]string{}, eklendi: map[string]time.Time{}}
}

func (d *bellekDepo) Kaydet(k Kayit) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	simdi := time.Now()
	// Kayıtlar eklenme sırasıyla eskir: baştan, eskimemiş ilk kayda dek ayıkla.
	for len(d.sira) > 0 {
		id := d.sira[0]
		if simdi.Sub(d.eklendi[id]) <= 2*IstekOmru && len(d.idIle) < bellekDepoSiniri {
			break
		}
		if n, ok := KodNormalize(d.idIle[id].Istek.Kod); ok && d.kodIle[n] == id {
			delete(d.kodIle, n)
		}
		delete(d.idIle, id)
		delete(d.eklendi, id)
		d.sira = d.sira[1:]
	}
	if _, vardi := d.idIle[k.Istek.ID]; !vardi {
		d.sira = append(d.sira, k.Istek.ID)
		d.eklendi[k.Istek.ID] = simdi
	}
	d.idIle[k.Istek.ID] = k
	if n, ok := KodNormalize(k.Istek.Kod); ok {
		d.kodIle[n] = k.Istek.ID
	}
	return nil
}
func (d *bellekDepo) ID(id string) (Kayit, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	k, ok := d.idIle[id]
	return k, ok
}

func (d *bellekDepo) Kod(kod string) (Kayit, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	id, ok := d.kodIle[kod]
	if !ok {
		return Kayit{}, false
	}
	k, ok := d.idIle[id]
	return k, ok
}

func (d *bellekDepo) Guncelle(k Kayit) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.idIle[k.Istek.ID] = k
	return nil
}
