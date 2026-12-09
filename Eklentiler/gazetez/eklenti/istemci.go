package eklenti

// istemci.go — Gazetez (https://gazetez.web.app) için saf Go Firestore REST
// istemcisi ve İstanbul (UTC+3) baskı takvimi hesapları. Okuma uçları herkese
// açıktır; harici kütüphane gerektirmez.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lucian95511/and/dil"
)

const (
	varsayilanFirestoreTaban = "https://firestore.googleapis.com/v1/projects/gazetez/databases/default/documents"
	gazetezWebTaban          = "https://gazetez.web.app"
	enBuyukYanit             = 4 << 20 // 4 MiB
)

// istanbulSaatFarki, Gazetez'in baskı gününü belirlediği sabit UTC+3 ofsetidir.
const istanbulSaatFarki = 3 * 3600

// ilkSayiYayinGunu, Gazetez Sayı 1'in yayın günüdür (2026-11-28, UTC+3).
var ilkSayiYayinGunu = isoGunNo("2026-11-28")

// Bolum, gazetenin bir bölümüdür.
type Bolum struct {
	Kod    string
	Etiket string
}

// Bolumler, Gazetez'in yerleşik bölümleridir (js/sections.js sırasıyla).
var Bolumler = []Bolum{
	{Kod: "gundem", Etiket: dil.K("Gündem")},
	{Kod: "gunluk", Etiket: dil.K("Günlük")},
	{Kod: "hikaye-siir", Etiket: dil.K("Hikâye & Şiir")},
	{Kod: "kultur-sanat", Etiket: dil.K("Kültür-Sanat")},
	{Kod: "mizah", Etiket: dil.K("Mizah")},
	{Kod: "serbest", Etiket: dil.K("Serbest Kürsü")},
}

// BolumAdi, bölüm kodunun çevrilmiş adını döner; boşsa "Serbest Kürsü".
func BolumAdi(kod string) string {
	for _, b := range Bolumler {
		if b.Kod == kod {
			return dil.T(b.Etiket)
		}
	}
	return dil.T("Serbest Kürsü")
}

// TepkiTuru, bir habere verilen emoji tepkisidir.
type TepkiTuru struct {
	Kod   string
	Simge string
}

var Tepkiler = []TepkiTuru{
	{Kod: "like", Simge: "👍"},
	{Kod: "love", Simge: "❤️"},
	{Kod: "haha", Simge: "😂"},
	{Kod: "wow", Simge: "😮"},
	{Kod: "sad", Simge: "😢"},
	{Kod: "clap", Simge: "👏"},
}

// Haber, Gazetez'de yayımlanmış tek bir yazıdır.
type Haber struct {
	ID          string
	UID         string
	Yazar       string
	YazimGunu   int
	Baslik      string
	Govde       string
	Bolum       string
	Gorselli    bool
	KoseYazari  bool
	KupurSayisi int
	Olusturma   time.Time
	Tepkiler    map[string]int
}

// TepkiToplami, habere verilen tüm emoji tepkilerinin toplamıdır.
func (h Haber) TepkiToplami() int {
	n := 0
	for _, v := range h.Tepkiler {
		n += v
	}
	return n
}

// TepkiOzeti, tepkileri "❤️ 2 · 👏 1" biçiminde kısa metne çevirir.
func (h Haber) TepkiOzeti() string {
	var parcalar []string
	for _, t := range Tepkiler {
		if n := h.Tepkiler[t.Kod]; n > 0 {
			parcalar = append(parcalar, fmt.Sprintf("%s %d", t.Simge, n))
		}
	}
	return strings.Join(parcalar, "  ·  ")
}

// Mektup, okurların bir önceki gün gönderdiği ve 00:00'da yayımlanan okur
// mektubudur (comments koleksiyonu).
type Mektup struct {
	ID          string
	Yazar       string
	YazimGunu   int
	HaberID     string
	HaberBaslik string
	HaberYazar  string
	Metin       string
	Olusturma   time.Time
}

// BaskiOzeti, arşivdeki tek bir baskının özet satırıdır (days koleksiyonu).
type BaskiOzeti struct {
	YazimGunu   int
	YayinGunu   int
	SayiNo      int
	HaberSayisi int
	Begeni      int
}

// Baski, tek bir günün gazete sayısıdır.
type Baski struct {
	IstekYazimGunu int    // kullanıcının istediği gün
	YazimGunu      int    // gerçekte gösterilen yazım günü (yeniden baskıda farklı olabilir)
	YayinGunu      int    // gazetenin kapağındaki yayın günü (IstekYazimGunu + 1)
	SayiNo         int    // Sayı N
	YenidenBaski   bool   // o gün yazı yoksa arşivden seçilen yeniden baskı
	Begeni         int    // baskı beğeni sayısı
	BekleyenYarin  int    // yarın 00:00 baskısı için bugün yazılan haber sayısı
	Duyuru         string // site/announcement metni
	Haberler       []Haber
	Mektuplar      []Mektup
}

// ── Tarih ve baskı takvimi (İstanbul UTC+3) ─────────────────────────────────

// gunNo, t anının İstanbul (UTC+3) takvim gün numarasıdır (Unix epoch'tan).
func gunNo(t time.Time) int {
	s := t.Unix() + istanbulSaatFarki
	if s < 0 {
		return int((s - 86399) / 86400)
	}
	return int(s / 86400)
}

func isoGunNo(iso string) int {
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return 0
	}
	return int(t.Unix() / 86400)
}

// gunISO, gün numarasını "YYYY-MM-DD" biçimine çevirir.
func gunISO(g int) string {
	return time.Unix(int64(g)*86400, 0).UTC().Format("2006-01-02")
}

// gunZamani, gün numarasının UTC 00:00 zamanıdır (dil.Tarih ile biçimlenir).
func gunZamani(g int) time.Time {
	return time.Unix(int64(g)*86400, 0).UTC()
}

// sayiNo, bir yayın gününün gazete sayı numarasıdır (en az 1).
func sayiNo(yayinGunu int) int {
	n := yayinGunu - ilkSayiYayinGunu + 1
	if n < 1 {
		return 1
	}
	return n
}

// sonrakiBaskiKalan, İstanbul (UTC+3) gece yarısı 00:00 baskısına kalan süreyi
// "HH:MM:SS" biçiminde döner.
func sonrakiBaskiKalan(simdi time.Time) string {
	s := simdi.Unix() + istanbulSaatFarki
	kalan := 86400 - (s % 86400)
	if kalan == 86400 {
		kalan = 0
	}
	saat := kalan / 3600
	dk := (kalan % 3600) / 60
	sn := kalan % 60
	return fmt.Sprintf("%02d:%02d:%02d", saat, dk, sn)
}

// baskiWebAdresi, bir yayın gününün Gazetez web bağlantısıdır.
func baskiWebAdresi(yayinGunu int) string {
	return gazetezWebTaban + "/#/gazete/" + gunISO(yayinGunu)
}

// haberWebAdresi, belirli bir haberin doğrudan Gazetez bağlantısıdır.
func haberWebAdresi(yayinGunu int, haberID string) string {
	if haberID == "" {
		return baskiWebAdresi(yayinGunu)
	}
	return baskiWebAdresi(yayinGunu) + "?haber=" + haberID
}

// ── Veri kaynağı arayüzü ────────────────────────────────────────────────────

// kaynak, Gazetez verilerini getiren arayüzdür (gerçek Firestore istemcisi ya
// da --deneme / test sahtesi).
type kaynak interface {
	BaskiGetir(ctx context.Context, yazimGunu, bugunGunu int) (Baski, error)
	ArsivGetir(ctx context.Context, bugunGunu int) ([]BaskiOzeti, error)
}

// firestoreIstemci, Gazetez'in herkese açık Firestore REST uçlarını okur.
type firestoreIstemci struct {
	taban string
	http  *http.Client
}

func yeniFirestoreIstemci(taban string) *firestoreIstemci {
	if taban == "" {
		taban = varsayilanFirestoreTaban
	}
	return &firestoreIstemci{
		taban: strings.TrimRight(taban, "/"),
		http:  &http.Client{Timeout: 12 * time.Second},
	}
}

// Firestore REST v1 belge biçimleri.
type fsDoc struct {
	Name   string             `json:"name"`
	Fields map[string]fsValue `json:"fields"`
}

type fsValue struct {
	StringValue    *string   `json:"stringValue,omitempty"`
	IntegerValue   *string   `json:"integerValue,omitempty"`
	DoubleValue    *float64  `json:"doubleValue,omitempty"`
	BooleanValue   *bool     `json:"booleanValue,omitempty"`
	TimestampValue *string   `json:"timestampValue,omitempty"`
	MapValue       *fsMapVal `json:"mapValue,omitempty"`
}

type fsMapVal struct {
	Fields map[string]fsValue `json:"fields"`
}

type fsQueryRow struct {
	Document *fsDoc `json:"document,omitempty"`
}

func docID(name string) string {
	if i := strings.LastIndex(name, "/"); i >= 0 {
		return name[i+1:]
	}
	return name
}

func fsStr(f map[string]fsValue, k string) string {
	if v, ok := f[k]; ok && v.StringValue != nil {
		return *v.StringValue
	}
	return ""
}

func fsInt(f map[string]fsValue, k string) int {
	v, ok := f[k]
	if !ok {
		return 0
	}
	if v.IntegerValue != nil {
		n, _ := strconv.Atoi(*v.IntegerValue)
		return n
	}
	if v.DoubleValue != nil {
		return int(*v.DoubleValue)
	}
	return 0
}

func fsBool(f map[string]fsValue, k string) bool {
	if v, ok := f[k]; ok && v.BooleanValue != nil {
		return *v.BooleanValue
	}
	return false
}

func fsTime(f map[string]fsValue, k string) time.Time {
	if v, ok := f[k]; ok && v.TimestampValue != nil {
		t, err := time.Parse(time.RFC3339Nano, *v.TimestampValue)
		if err == nil {
			return t
		}
	}
	return time.Time{}
}

var errBulunamadi = errors.New("belge bulunamadı")

func (c *firestoreIstemci) belgeOku(ctx context.Context, yol string) (fsDoc, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.taban+"/"+strings.TrimLeft(yol, "/"), nil)
	if err != nil {
		return fsDoc{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fsDoc{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return fsDoc{}, errBulunamadi
	}
	if resp.StatusCode != http.StatusOK {
		return fsDoc{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var d fsDoc
	if err := json.NewDecoder(io.LimitReader(resp.Body, enBuyukYanit)).Decode(&d); err != nil {
		return fsDoc{}, err
	}
	return d, nil
}

func (c *firestoreIstemci) sorgula(ctx context.Context, sorgu any) ([]fsDoc, error) {
	veri, err := json.Marshal(map[string]any{"structuredQuery": sorgu})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.taban+":runQuery", bytes.NewReader(veri))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var satirlar []fsQueryRow
	if err := json.NewDecoder(io.LimitReader(resp.Body, enBuyukYanit)).Decode(&satirlar); err != nil {
		return nil, err
	}
	var docs []fsDoc
	for _, r := range satirlar {
		if r.Document != nil {
			docs = append(docs, *r.Document)
		}
	}
	return docs, nil
}

func gunFiltresi(koleksiyon string, gun int) map[string]any {
	return map[string]any{
		"from": []map[string]string{{"collectionId": koleksiyon}},
		"where": map[string]any{
			"fieldFilter": map[string]any{
				"field": map[string]string{"fieldPath": "dayNum"},
				"op":    "EQUAL",
				"value": map[string]string{"integerValue": strconv.Itoa(gun)},
			},
		},
	}
}

func haberCoz(d fsDoc, tepkiler map[string]map[string]int) Haber {
	id := docID(d.Name)
	bolum := fsStr(d.Fields, "section")
	if bolum == "" {
		bolum = "serbest"
	}
	return Haber{
		ID:          id,
		UID:         fsStr(d.Fields, "uid"),
		Yazar:       fsStr(d.Fields, "username"),
		YazimGunu:   fsInt(d.Fields, "dayNum"),
		Baslik:      strings.TrimSpace(fsStr(d.Fields, "title")),
		Govde:       strings.TrimSpace(fsStr(d.Fields, "body")),
		Bolum:       bolum,
		Gorselli:    fsBool(d.Fields, "hasImage"),
		KoseYazari:  fsInt(d.Fields, "cornerSince") > 0,
		KupurSayisi: fsInt(d.Fields, "clipCount"),
		Olusturma:   fsTime(d.Fields, "createdAt"),
		Tepkiler:    tepkiler[id],
	}
}

func mektupCoz(d fsDoc) Mektup {
	return Mektup{
		ID:          docID(d.Name),
		Yazar:       fsStr(d.Fields, "username"),
		YazimGunu:   fsInt(d.Fields, "dayNum"),
		HaberID:     fsStr(d.Fields, "articleId"),
		HaberBaslik: strings.TrimSpace(fsStr(d.Fields, "articleTitle")),
		HaberYazar:  fsStr(d.Fields, "articleAuthor"),
		Metin:       strings.TrimSpace(fsStr(d.Fields, "text")),
		Olusturma:   fsTime(d.Fields, "createdAt"),
	}
}

func tepkileriCoz(d fsDoc) map[string]map[string]int {
	out := map[string]map[string]int{}
	for haberID, val := range d.Fields {
		if val.MapValue == nil {
			continue
		}
		m := map[string]int{}
		for k, mv := range val.MapValue.Fields {
			if mv.IntegerValue != nil {
				if n, err := strconv.Atoi(*mv.IntegerValue); err == nil && n > 0 {
					m[k] = n
				}
			}
		}
		if len(m) > 0 {
			out[haberID] = m
		}
	}
	return out
}

// haberPuani, Gazetez ön sayfa önceliğini yaklaşık olarak yansıtır: köşe
// yazıları, zengin gövdeler, görselli yazılar ve yüksek tepkiler üstte.
func haberPuani(h Haber) int {
	p := len([]rune(h.Govde)) / 25
	if p > 80 {
		p = 80
	}
	if h.Gorselli {
		p += 18
	}
	if h.KoseYazari {
		p += 12
	}
	p += h.TepkiToplami() * 6
	p += h.KupurSayisi * 4
	return p
}

func (c *firestoreIstemci) gunVerisiOku(ctx context.Context, yazimGunu int) (haberler []Haber, mektuplar []Mektup, begeni int, err error) {
	var (
		wg          sync.WaitGroup
		haberDocs   []fsDoc
		mektupDocs  []fsDoc
		tepkiHarita map[string]map[string]int
		haberErr    error
	)
	wg.Add(4)
	go func() {
		defer wg.Done()
		haberDocs, haberErr = c.sorgula(ctx, gunFiltresi("news", yazimGunu))
	}()
	go func() {
		defer wg.Done()
		if d, e := c.sorgula(ctx, gunFiltresi("comments", yazimGunu)); e == nil {
			mektupDocs = d
		}
	}()
	go func() {
		defer wg.Done()
		if d, e := c.belgeOku(ctx, "editionReactions/"+strconv.Itoa(yazimGunu)); e == nil {
			tepkiHarita = tepkileriCoz(d)
		}
	}()
	go func() {
		defer wg.Done()
		if d, e := c.belgeOku(ctx, "days/"+strconv.Itoa(yazimGunu)); e == nil {
			begeni = fsInt(d.Fields, "likes")
		}
	}()
	wg.Wait()
	if haberErr != nil {
		return nil, nil, 0, haberErr
	}
	for _, d := range haberDocs {
		haberler = append(haberler, haberCoz(d, tepkiHarita))
	}
	slices.SortFunc(haberler, func(a, b Haber) int {
		pa, pb := haberPuani(a), haberPuani(b)
		if pa != pb {
			return pb - pa
		}
		if a.Olusturma.Before(b.Olusturma) {
			return -1
		}
		if a.Olusturma.After(b.Olusturma) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	for _, d := range mektupDocs {
		mektuplar = append(mektuplar, mektupCoz(d))
	}
	slices.SortFunc(mektuplar, func(a, b Mektup) int {
		if a.Olusturma.Before(b.Olusturma) {
			return -1
		}
		if a.Olusturma.After(b.Olusturma) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return haberler, mektuplar, begeni, nil
}

// BaskiGetir, belirtilen yazım gününün gazetesini, okur mektuplarını, yazı
// işleri duyurusunu ve yarınki baskı için bekleyen haber sayısını getirir.
func (c *firestoreIstemci) BaskiGetir(ctx context.Context, yazimGunu, bugunGunu int) (Baski, error) {
	yayin := yazimGunu + 1
	b := Baski{
		IstekYazimGunu: yazimGunu,
		YazimGunu:      yazimGunu,
		YayinGunu:      yayin,
		SayiNo:         sayiNo(yayin),
	}

	var (
		wg       sync.WaitGroup
		haberler []Haber
		mektup   []Mektup
		begeni   int
		anaErr   error
		duyuru   string
		bekleyen int
	)
	wg.Add(3)
	go func() {
		defer wg.Done()
		haberler, mektup, begeni, anaErr = c.gunVerisiOku(ctx, yazimGunu)
	}()
	go func() {
		defer wg.Done()
		if d, e := c.belgeOku(ctx, "site/announcement"); e == nil {
			duyuru = strings.TrimSpace(fsStr(d.Fields, "text"))
		}
	}()
	go func() {
		defer wg.Done()
		if d, e := c.belgeOku(ctx, "days/"+strconv.Itoa(bugunGunu)); e == nil {
			bekleyen = fsInt(d.Fields, "pending")
		}
	}()
	wg.Wait()
	if anaErr != nil {
		return Baski{}, anaErr
	}

	// Bugünün sayısında hiç yazı yoksa Gazetez yeniden baskı (reruns/{pubDay})
	// yayımlar; onu dene.
	if len(haberler) == 0 && yazimGunu == bugunGunu-1 {
		if rd, e := c.belgeOku(ctx, "reruns/"+strconv.Itoa(yayin)); e == nil {
			if rerunGun := fsInt(rd.Fields, "dayNum"); rerunGun > 0 && rerunGun != yazimGunu {
				if rh, rm, rb, re := c.gunVerisiOku(ctx, rerunGun); re == nil && len(rh) > 0 {
					b.YazimGunu = rerunGun
					b.YenidenBaski = true
					haberler, mektup, begeni = rh, rm, rb
				}
			}
		}
	}

	b.Haberler = haberler
	b.Mektuplar = mektup
	b.Begeni = begeni
	b.Duyuru = duyuru
	b.BekleyenYarin = bekleyen
	return b, nil
}

// ArsivGetir, yayımlanmış tüm geçmiş baskıları (days koleksiyonu) getirir.
func (c *firestoreIstemci) ArsivGetir(ctx context.Context, bugunGunu int) ([]BaskiOzeti, error) {
	sorgu := map[string]any{
		"from": []map[string]string{{"collectionId": "days"}},
		"orderBy": []map[string]any{
			{"field": map[string]string{"fieldPath": "dayNum"}, "direction": "DESCENDING"},
		},
		"limit": 120,
	}
	docs, err := c.sorgula(ctx, sorgu)
	if err != nil {
		return nil, err
	}
	var out []BaskiOzeti
	for _, d := range docs {
		g := fsInt(d.Fields, "dayNum")
		if g == 0 {
			g, _ = strconv.Atoi(docID(d.Name))
		}
		// Henüz 00:00'da yayımlanmamış bugünün yazım gününü arşivden çıkar.
		if g <= 0 || g >= bugunGunu {
			continue
		}
		yayin := g + 1
		out = append(out, BaskiOzeti{
			YazimGunu:   g,
			YayinGunu:   yayin,
			SayiNo:      sayiNo(yayin),
			HaberSayisi: fsInt(d.Fields, "pending"),
			Begeni:      fsInt(d.Fields, "likes"),
		})
	}
	return out, nil
}

// ── --deneme sahte kaynağı (çevrimdışı önizleme ve testler için) ────────────

type denemeKaynagi struct{}

func (denemeKaynagi) BaskiGetir(_ context.Context, yazimGunu, bugunGunu int) (Baski, error) {
	yayin := yazimGunu + 1
	t0 := gunZamani(yazimGunu).Add(18 * time.Hour)
	return Baski{
		IstekYazimGunu: yazimGunu,
		YazimGunu:      yazimGunu,
		YayinGunu:      yayin,
		SayiNo:         sayiNo(yayin),
		Begeni:         5,
		BekleyenYarin:  10,
		Duyuru:         "Bugün yaz, yarın 00:00'da gazetede oku.",
		Haberler: []Haber{
			{
				ID:         "deneme_1",
				Yazar:      "gazetez",
				YazimGunu:  yazimGunu,
				Baslik:     "Gece yarısı baskısı hazır: okurların kaleminden yeni sayı",
				Govde:      "Gazetez'de gün boyunca yazılan bütün yazılar gece 00:00'da tek bir gazete sayısında buluşuyor.\n\nBu eklenti sayesinde bugünün sayısını, bölümlere göre süzülmüş yazıları, okur mektuplarını ve geçmiş sayıları doğrudan AND içinden okuyabilirsin.\n\nDaha fazlası için: https://gazetez.web.app/",
				Bolum:      "gundem",
				Gorselli:   true,
				KoseYazari: true,
				Olusturma:  t0,
				Tepkiler:   map[string]int{"love": 3, "clap": 2},
			},
			{
				ID:        "deneme_2",
				Yazar:     "elif",
				YazimGunu: yazimGunu,
				Baslik:    "Akşamüstü kahvesi ve küçük bir hikâye",
				Govde:     "Pencerenin kenarında yağmur dinlerken deftere düşülen kısa bir not: kelimeler bir gün sonra başkasının sabahına eşlik edebiliyor.",
				Bolum:     "hikaye-siir",
				Olusturma: t0.Add(40 * time.Minute),
				Tepkiler:  map[string]int{"like": 2},
			},
		},
		Mektuplar: []Mektup{
			{
				ID:          "mektup_1",
				Yazar:       "can",
				YazimGunu:   yazimGunu,
				HaberID:     "deneme_1",
				HaberBaslik: "Gece yarısı baskısı hazır: okurların kaleminden yeni sayı",
				HaberYazar:  "gazetez",
				Metin:       "Her sabah yeni sayıyı açmak harika bir alışkanlık oldu, elinize sağlık!",
				Olusturma:   t0.Add(2 * time.Hour),
			},
		},
	}, nil
}

func (denemeKaynagi) ArsivGetir(_ context.Context, bugunGunu int) ([]BaskiOzeti, error) {
	var out []BaskiOzeti
	for i := 1; i <= 5; i++ {
		g := bugunGunu - i
		yayin := g + 1
		out = append(out, BaskiOzeti{
			YazimGunu:   g,
			YayinGunu:   yayin,
			SayiNo:      sayiNo(yayin),
			HaberSayisi: 2 + (i % 4),
			Begeni:      6 - i,
		})
	}
	return out, nil
}
