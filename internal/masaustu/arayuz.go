package masaustu

// arayuz.go — arayüz kipindeki eklentiler: eklenti ekranını bir bileşen
// ağacı olarak anlatır (bkz. paket arayuz), AND onu doğrulayıp temizler ve
// pencereye iletir; pencere onu AND'ın kendi bileşenleriyle çizer. Eklenti
// standart girdi/çıktısı borularla AND'a bağlı, konsolsuz çalışır. Ekranlar
// kendi olay akışıyla (/api/arayuz/akis) gider; kullanıcının olayları
// /api/arayuz/olay ile eklentinin standart girdisine yazılır.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"maps"
	"net/http"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/wasmeklenti"
)

const (
	// yayinAraligi, bir eklentinin ekranlarının pencereye en sık iletilme
	// aralığıdır; arada gelenlerden yalnız sonuncusu gider.
	yayinAraligi = 50 * time.Millisecond
	// durdurmaSuresi, standart girdisi kapatılan eklentinin kendiliğinden
	// çıkması için beklenen süredir; sonra süreç öldürülür.
	durdurmaSuresi = 2 * time.Second
	// kuyrukBoyu, eklentiye yazılmayı bekleyen en çok satırdır. Eklenti
	// girdisini okumazsa (takıldıysa) yeni olaylar beklemeden reddedilir.
	kuyrukBoyu = 256
)

// errEklentiYanitVermiyor, eklentinin girdisini okumadığı için olayın
// kuyruğa sığmadığında döner.
var errEklentiYanitVermiyor = errors.New("masaustu: eklenti girdisini okumuyor")

type arayuzOturumu struct {
	id, ad, etiket string
	cmd            *exec.Cmd
	iptal          func()
	geriAl         func()
	bittiC         chan struct{}
	wasmBellek     *atomic.Uint64

	// Eklentiye giden satırlar kuyruktan tek bir yazıcı goroutine'iyle
	// yazılır (bkz. yazici): eklenti girdisini okumasa da gönderen hiçbir
	// zaman bloklanmaz. yazMu yalnızca kuyruğun kapatılmasını korur.
	yazMu   sync.Mutex
	giris   io.WriteCloser
	kuyruk  chan []byte
	kapandi bool

	mu          sync.Mutex
	ekran       json.RawMessage
	surum       int64
	bitti       bool
	kod         int
	sonYayin    time.Time
	zamanlayici *time.Timer
	// menu, eklentinin son bildirdiği menüdür (sürüm 2; bkz. arayuz.TurMenu).
	menu []arayuz.MenuOgesi
	// dil, eklentinin ekranının dilidir: açıldığı ya da en son onayladığı dil
	// (bkz. eklenti_dil.go).
	dil string
	// bilinmeyenGunlendi: tanınmayan mesaj türü bu oturumda bir kez günlüklendi.
	bilinmeyenGunlendi bool

	webUIDizin, webUIGiris, webUIToken string
	// webUIBul (nil olabilir), manifest'inde web_ui olan ama dosyaları oturum
	// başlarken henüz bulunmayan eklentinin Web UI'sini arar (eklenti
	// dosyalarını açılışta kendisi çıkarabilir); bulununca ekranGeldi bağlar.
	webUIBul func() (dizin, giris string, ok bool)
}

type arayuzler struct {
	mu         sync.Mutex
	liste      map[string]*arayuzOturumu
	uiTokenlar map[string]*arayuzOturumu
	yayin      *yayin
}

func yeniArayuzler() *arayuzler {
	return &arayuzler{
		liste:      map[string]*arayuzOturumu{},
		uiTokenlar: map[string]*arayuzOturumu{},
		yayin:      yeniYayin(),
	}
}

// baslat, cmd'yi arayüz kipinde başlatır ve ilk satır olarak merhaba yazar.
// geriAl (nil olabilir), eklenti çıkınca çağrılır.
func (y *arayuzler) baslat(ad, etiket string, cmd *exec.Cmd, geriAl func()) (*arayuzOturumu, error) {
	penceresizHazirla(cmd)
	giris, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	cikis, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = sinirliGunluk(ad)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	o := &arayuzOturumu{id: hex.EncodeToString(b[:]), ad: ad, etiket: etiket, cmd: cmd, geriAl: geriAl, dil: dil.Etkin(),
		giris: giris, bittiC: make(chan struct{}), kuyruk: make(chan []byte, kuyrukBoyu)}
	go o.yazici()
	y.mu.Lock()
	y.liste[o.id] = o
	y.mu.Unlock()
	_ = o.gonder(arayuz.AndMesaji{Tur: "merhaba", Surum: arayuz.Surum, Dil: dil.Etkin()})
	go y.oku(o, cikis)
	return o, nil
}

// icBaslat, arayuz.Model uygulayan bir eklentiyi alt süreç açmadan aynı
// sürecin içinde (io.Pipe üzerinden) başlatır; mobil platformlarda yerleşik
// eklentiler bu yolla çalışır.
func (y *arayuzler) icBaslat(ad, etiket string, m arayuz.Model, geriAl func()) (*arayuzOturumu, error) {
	eklentiOkur, andYazar := io.Pipe()
	andOkur, eklentiYazar := io.Pipe()

	var b [8]byte
	_, _ = rand.Read(b[:])
	o := &arayuzOturumu{
		id: hex.EncodeToString(b[:]), ad: ad, etiket: etiket, geriAl: geriAl, dil: dil.Etkin(),
		giris: andYazar, bittiC: make(chan struct{}), kuyruk: make(chan []byte, kuyrukBoyu),
	}
	go o.yazici()
	y.mu.Lock()
	y.liste[o.id] = o
	y.mu.Unlock()
	_ = o.gonder(arayuz.AndMesaji{Tur: "merhaba", Surum: arayuz.Surum, Dil: dil.Etkin()})

	errC := make(chan error, 1)
	go func() {
		err := arayuz.CalistirBoru(m, eklentiOkur, eklentiYazar)
		_ = eklentiYazar.Close()
		_ = eklentiOkur.Close()
		errC <- err
	}()
	go y.okuBoru(o, andOkur, errC)
	return o, nil
}

// wasmBaslat, taşınabilir (.and / WebAssembly) bir eklentiyi korumalı
// wazero sanal alanında ve bellek içi borular (io.Pipe) üzerinden başlatır.
func (y *arayuzler) wasmBaslat(ad, etiket string, ayar wasmeklenti.OturumAyar, geriAl func()) (*arayuzOturumu, error) {
	eklentiOkur, andYazar := io.Pipe()
	andOkur, eklentiYazar := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())

	var b [8]byte
	_, _ = rand.Read(b[:])
	mem := &atomic.Uint64{}
	o := &arayuzOturumu{
		id: hex.EncodeToString(b[:]), ad: ad, etiket: etiket,
		iptal: cancel, geriAl: geriAl, wasmBellek: mem, dil: dil.Etkin(),
		giris: andYazar, bittiC: make(chan struct{}), kuyruk: make(chan []byte, kuyrukBoyu),
	}
	ayar.BellekBayt = mem
	go o.yazici()
	y.mu.Lock()
	y.liste[o.id] = o
	y.mu.Unlock()
	_ = o.gonder(arayuz.AndMesaji{Tur: "merhaba", Surum: arayuz.Surum, Dil: dil.Etkin()})

	ayar.Girdi = eklentiOkur
	ayar.Cikti = eklentiYazar
	ayar.Hata = sinirliGunluk(ad)

	errC := make(chan error, 1)
	go func() {
		err := wasmeklenti.Calistir(ctx, ayar)
		_ = eklentiYazar.Close()
		_ = eklentiOkur.Close()
		errC <- err
	}()
	go y.okuBoru(o, andOkur, errC)
	return o, nil
}

func (y *arayuzler) okuBoru(o *arayuzOturumu, cikis io.ReadCloser, errC <-chan error) {
	r := bufio.NewReaderSize(cikis, 64<<10)
	for {
		satir, asti, err := satirOku(r, arayuz.SatirSiniri)
		if asti {
			y.hata(o, arayuz.ErrSinir)
		} else if len(bytes.TrimSpace(satir)) > 0 {
			y.isle(o, satir)
		}
		if err != nil {
			break
		}
	}
	_ = cikis.Close()
	o.girisiKapat()
	kod := 0
	if err := <-errC; err != nil {
		kod = 1
		log.Printf("masaüstü: gömülü eklenti %s: %v", o.ad, err)
	}
	o.mu.Lock()
	o.bitti, o.kod = true, kod
	o.mu.Unlock()
	y.uiTokenSil(o)
	close(o.bittiC)
	if o.geriAl != nil {
		o.geriAl()
	}
	y.yayin.gonder("bitti", map[string]any{"id": o.id, "kod": kod})
}

// oku, eklentinin satırlarını eklenti çıkana dek okur.
func (y *arayuzler) oku(o *arayuzOturumu, cikis io.Reader) {
	r := bufio.NewReaderSize(cikis, 64<<10)
	for {
		satir, asti, err := satirOku(r, arayuz.SatirSiniri)
		if asti {
			y.hata(o, arayuz.ErrSinir)
		} else if len(bytes.TrimSpace(satir)) > 0 {
			y.isle(o, satir)
		}
		if err != nil {
			break
		}
	}
	o.girisiKapat()
	err := o.cmd.Wait()
	kod := 0
	var cikisHatasi *exec.ExitError
	if errors.As(err, &cikisHatasi) {
		kod = cikisHatasi.ExitCode()
	}
	o.mu.Lock()
	o.bitti, o.kod = true, kod
	o.mu.Unlock()
	y.uiTokenSil(o)
	close(o.bittiC)
	if o.geriAl != nil {
		o.geriAl()
	}
	y.yayin.gonder("bitti", map[string]any{"id": o.id, "kod": kod})
}

// satirOku, bir satırı (sonundaki '\n' olmadan) okur. Satır sinir'i aşarsa
// satırın kalanını satır sonuna dek atar ve asti true döner.
func satirOku(r *bufio.Reader, sinir int) ([]byte, bool, error) {
	var satir []byte
	asti := false
	for {
		parca, err := r.ReadSlice('\n')
		if !asti {
			if len(satir)+len(parca) > sinir+1 { // +1: satır sonu
				asti, satir = true, nil
			} else {
				satir = append(satir, parca...)
			}
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if asti {
			return nil, true, err
		}
		return bytes.TrimSuffix(satir, []byte("\n")), false, err
	}
}

func (y *arayuzler) isle(o *arayuzOturumu, satir []byte) {
	m, err := arayuz.Coz(satir)
	if errors.Is(err, arayuz.ErrBilinmeyenTur) {
		// Daha yeni bir eklentinin mesajı: yok sayılır, oturum sürer.
		o.mu.Lock()
		ilk := !o.bilinmeyenGunlendi
		o.bilinmeyenGunlendi = true
		o.mu.Unlock()
		if ilk {
			log.Printf("masaüstü: eklenti %s: %v (yok sayıldı)", o.ad, err)
		}
		return
	}
	if err != nil {
		y.hata(o, err)
		return
	}
	switch {
	case m.Ekran != nil:
		b, err := json.Marshal(m.Ekran)
		if err != nil {
			return
		}
		y.ekranGeldi(o, b)
	case m.Bildirim != nil:
		y.yayin.gonder("bildirim", map[string]any{"id": o.id, "metin": m.Bildirim.Metin, "durum": m.Bildirim.Durum})
	case m.Tur == arayuz.TurMenu:
		o.mu.Lock()
		o.menu = m.Menu
		o.mu.Unlock()
		y.yayin.gonder("menu", map[string]any{"id": o.id, "ad": o.ad, "ogeler": m.Menu})
	case m.Tur == arayuz.TurDil:
		o.mu.Lock()
		o.dil = m.Dil
		o.mu.Unlock()
	case m.Tur == arayuz.TurWebMesaj:
		y.yayin.gonder("webMesaj", map[string]any{"id": o.id, "veri": m.WebVeri})
	case m.Tur == arayuz.TurDosyaAc && m.DosyaAc != nil:
		y.yayin.gonder("dosyaAc", map[string]any{"id": o.id, "istek": m.DosyaAc})
	case m.Tur == arayuz.TurDosyaKaydet && m.DosyaKaydet != nil:
		y.yayin.gonder("dosyaKaydet", map[string]any{"id": o.id, "istek": m.DosyaKaydet})
	}
}

func (y *arayuzler) hata(o *arayuzOturumu, err error) {
	log.Printf("masaüstü: eklenti %s: %v", o.ad, err)
	y.yayin.gonder("hata", map[string]any{"id": o.id, "metin": err.Error()})
}

// ekranGeldi, eklentinin yeni ekranını saklar ve pencereye en çok
// yayinAraligi'nda bir iletir; arada gelenlerden sonuncusu gider.
func (y *arayuzler) ekranGeldi(o *arayuzOturumu, ekran json.RawMessage) {
	y.webUIGecBagla(o)
	o.mu.Lock()
	o.ekran = ekran
	o.surum++
	if o.zamanlayici != nil {
		o.mu.Unlock()
		return
	}
	if bekle := yayinAraligi - time.Since(o.sonYayin); bekle > 0 {
		o.zamanlayici = time.AfterFunc(bekle, func() {
			o.mu.Lock()
			o.zamanlayici = nil
			o.mu.Unlock()
			y.ekraniYayinla(o)
		})
		o.mu.Unlock()
		return
	}
	o.mu.Unlock()
	y.ekraniYayinla(o)
}

func (y *arayuzler) ekraniYayinla(o *arayuzOturumu) {
	o.mu.Lock()
	o.sonYayin = time.Now()
	veri := map[string]any{"id": o.id, "surum": o.surum, "ekran": o.ekran}
	if o.webUIToken != "" && o.webUIGiris != "" {
		veri["webUI"] = "/eklenti-ui/" + o.webUIToken + "/" + o.webUIGiris
	}
	o.mu.Unlock()
	y.yayin.gonder("ekran", veri)
}

// gonder, eklentinin standart girdisine yazılmak üzere bir satırı kuyruğa
// koyar; hiç beklemez. Eklenti kapandıysa ya da kuyruk doluysa hata döner.
func (o *arayuzOturumu) gonder(m arayuz.AndMesaji) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	o.yazMu.Lock()
	defer o.yazMu.Unlock()
	if o.kapandi {
		return io.ErrClosedPipe
	}
	select {
	case o.kuyruk <- append(b, '\n'):
		return nil
	default:
		return errEklentiYanitVermiyor
	}
}

// yazici, kuyruktaki satırları eklentinin girdisine yazar; kuyruk
// kapanınca (ya da yazma başarısız olunca) girdiyi kapatır: eklenti bunu
// AND'ın kapanması sayar.
func (o *arayuzOturumu) yazici() {
	for b := range o.kuyruk {
		if _, err := o.giris.Write(b); err != nil {
			break
		}
	}
	_ = o.giris.Close()
}

// girisiKapat, kuyruğu kapatır; yazıcı kalan satırları yazıp girdiyi
// kapatır. Eklenti girdisini okumuyorsa yazıcı takılı kalır; süreç
// durdurmaSuresi sonunda öldürülünce o da biter.
func (o *arayuzOturumu) girisiKapat() {
	o.yazMu.Lock()
	defer o.yazMu.Unlock()
	if !o.kapandi {
		o.kapandi = true
		close(o.kuyruk)
	}
}

func (o *arayuzOturumu) bittiMi() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.bitti
}

// durdur, eklentinin standart girdisini kapatır (arayuz.Calistir bunu
// kapanma sayar); eklenti durdurmaSuresi içinde çıkmazsa süreç öldürülür.
func (o *arayuzOturumu) durdur() {
	o.girisiKapat()
	go func() {
		select {
		case <-o.bittiC:
		case <-time.After(durdurmaSuresi):
			if o.iptal != nil {
				o.iptal()
			}
			if o.cmd != nil && o.cmd.Process != nil {
				_ = o.cmd.Process.Kill()
			}
		}
	}()
}

func (y *arayuzler) calisan(ad string) *arayuzOturumu {
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, o := range y.liste {
		if o.ad != ad {
			continue
		}
		o.mu.Lock()
		bitti := o.bitti
		o.mu.Unlock()
		if bitti {
			continue
		}
		o.yazMu.Lock()
		kapandi := o.kapandi
		o.yazMu.Unlock()
		if !kapandi {
			return o
		}
	}
	return nil
}

// oturumlar, bitmiş olanlar dahil bütün arayüz oturumlarıdır.
func (y *arayuzler) oturumlar() []*arayuzOturumu {
	y.mu.Lock()
	defer y.mu.Unlock()
	return slices.Collect(maps.Values(y.liste))
}

func (y *arayuzler) bul(id string) *arayuzOturumu {
	y.mu.Lock()
	defer y.mu.Unlock()
	return y.liste[id]
}

func (o *arayuzOturumu) webUIAdresi() string {
	if o == nil {
		return ""
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.webUIToken == "" || o.webUIGiris == "" {
		return ""
	}
	return "/eklenti-ui/" + o.webUIToken + "/" + o.webUIGiris
}

func (o *arayuzOturumu) webUIDizinAl() string {
	if o == nil {
		return ""
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.webUIDizin
}

func (y *arayuzler) webUIBagla(o *arayuzOturumu, dizin, giris string) {
	if o == nil || dizin == "" || giris == "" {
		return
	}
	var b [16]byte
	_, _ = rand.Read(b[:])
	tok := hex.EncodeToString(b[:])
	o.mu.Lock()
	if o.bitti {
		o.mu.Unlock()
		return
	}
	eski := o.webUIToken
	o.webUIDizin = dizin
	o.webUIGiris = giris
	o.webUIToken = tok
	o.mu.Unlock()
	y.mu.Lock()
	if eski != "" {
		delete(y.uiTokenlar, eski)
	}
	y.uiTokenlar[tok] = o
	y.mu.Unlock()
}

// webUIGecBagla, Web UI'si oturum başlarken bulunamayan eklentinin dosyaları
// sonradan oluştuysa (ör. eklenti gömülü sayfasını açılışta çıkardı) onları
// bağlar. Bağlanınca ya da oturum bitince bir daha aramaz.
func (y *arayuzler) webUIGecBagla(o *arayuzOturumu) {
	o.mu.Lock()
	bul := o.webUIBul
	if o.webUIToken != "" || o.bitti {
		bul, o.webUIBul = nil, nil
	}
	o.mu.Unlock()
	if bul == nil {
		return
	}
	if dizin, giris, ok := bul(); ok {
		o.mu.Lock()
		o.webUIBul = nil
		o.mu.Unlock()
		y.webUIBagla(o, dizin, giris)
	}
}

func (y *arayuzler) uiTokenBul(tok string) *arayuzOturumu {
	if tok == "" {
		return nil
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	return y.uiTokenlar[tok]
}

func (y *arayuzler) uiTokenSil(o *arayuzOturumu) {
	if o == nil {
		return
	}
	o.mu.Lock()
	tok := o.webUIToken
	o.webUIToken = ""
	o.mu.Unlock()
	if tok == "" {
		return
	}
	y.mu.Lock()
	delete(y.uiTokenlar, tok)
	y.mu.Unlock()
}

// hepsiniDurdur, AND kapanırken arayüz kipindeki eklentileri kapatır ve
// bitmelerini bekler: standart girdisi kapanınca durdurmaSuresi içinde
// çıkmayan eklenti öldürülür. Beklemeden dönseydi AND önce çıkar, girdisini
// okumayan bir eklenti yetim kalırdı.
func (y *arayuzler) hepsiniDurdur() {
	y.mu.Lock()
	liste := make([]*arayuzOturumu, 0, len(y.liste))
	for _, o := range y.liste {
		liste = append(liste, o)
	}
	y.mu.Unlock()
	for _, o := range liste {
		o.girisiKapat()
	}
	son := time.Now().Add(durdurmaSuresi)
	for _, o := range liste {
		select {
		case <-o.bittiC:
		case <-time.After(time.Until(son)):
			if o.iptal != nil {
				o.iptal()
			}
			if o.cmd != nil && o.cmd.Process != nil {
				_ = o.cmd.Process.Kill()
			}
			select {
			case <-o.bittiC:
			case <-time.After(time.Second):
			}
		}
	}
}

// ── Eklentinin standart hatası ─────────────────────────────────────────────

// sinirliGunluk, eklentinin standart hatasını AND'ın günlüğüne yazar: satır
// başına en çok 4 KiB, saniyede en çok 20 satır, "eklenti <ad>: " önekiyle.
func sinirliGunluk(ad string) io.Writer {
	return &gunlukYazici{ad: ad}
}

type gunlukYazici struct {
	mu     sync.Mutex
	ad     string
	yarim  []byte
	saniye time.Time
	sayisi int
}

func (g *gunlukYazici) Write(p []byte) (int, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.yarim = append(g.yarim, p...)
	for {
		i := slices.Index(g.yarim, '\n')
		if i < 0 {
			if len(g.yarim) > 4<<10 {
				g.yaz(g.yarim)
				g.yarim = nil
			}
			return len(p), nil
		}
		g.yaz(g.yarim[:i])
		g.yarim = g.yarim[i+1:]
	}
}

func (g *gunlukYazici) yaz(satir []byte) {
	if simdi := time.Now(); simdi.Sub(g.saniye) >= time.Second {
		g.saniye, g.sayisi = simdi, 0
	}
	if g.sayisi >= 20 {
		return
	}
	g.sayisi++
	if len(satir) > 4<<10 {
		satir = satir[:4<<10]
	}
	log.Printf("eklenti %s: %s", g.ad, strings.ToValidUTF8(string(satir), "?"))
}

// ── HTTP ───────────────────────────────────────────────────────────────────

func (u *Uygulama) arayuzEkrani(w http.ResponseWriter, r *http.Request) {
	o := u.arayuz.bul(r.URL.Query().Get("id"))
	if o == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	o.mu.Lock()
	cevap := map[string]any{"surum": o.surum, "ekran": o.ekran, "bitti": o.bitti, "kod": o.kod, "menu": o.menu}
	if o.webUIToken != "" && o.webUIGiris != "" {
		cevap["webUI"] = "/eklenti-ui/" + o.webUIToken + "/" + o.webUIGiris
	}
	o.mu.Unlock()
	jsonYaz(w, cevap)
}

func (u *Uygulama) arayuzOlayi(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		ID       string            `json:"id"`
		Olay     string            `json:"olay"`
		OID      string            `json:"oid"`
		Deger    string            `json:"deger"`
		Degerler map[string]string `json:"degerler"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	o := u.arayuz.bul(istek.ID)
	if o == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	deger, _ := json.Marshal(istek.Deger)
	err := o.gonder(arayuz.AndMesaji{Tur: "olay", Olay: istek.Olay, ID: istek.OID, Deger: deger, Degerler: istek.Degerler})
	switch {
	case errors.Is(err, errEklentiYanitVermiyor) && !o.bittiMi():
		hataYaz(w, http.StatusServiceUnavailable, dil.T("Eklenti yanıt vermiyor."))
		return
	case err != nil || o.bittiMi():
		hataYaz(w, http.StatusConflict, dil.T("Eklenti kapandı."))
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

// arayuzGit, eklentiyi bir hedefe açar (menü öğesi, Ctrl+K): eklentiye
// arayuz.Git olarak gider.
func (u *Uygulama) arayuzGit(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		ID    string `json:"id"`
		Hedef string `json:"hedef"`
	}
	if jsonOku(r, &istek) != nil || istek.Hedef == "" || len(istek.Hedef) > hedefSiniri {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	o := u.arayuz.bul(istek.ID)
	if o == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	err := o.gonder(arayuz.AndMesaji{Tur: "git", Hedef: istek.Hedef})
	switch {
	case errors.Is(err, errEklentiYanitVermiyor) && !o.bittiMi():
		hataYaz(w, http.StatusServiceUnavailable, dil.T("Eklenti yanıt vermiyor."))
		return
	case err != nil || o.bittiMi():
		hataYaz(w, http.StatusConflict, dil.T("Eklenti kapandı."))
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

// hedefSiniri, git hedefinin en uzun hâlidir (protokoldeki kimlik sınırı).
const hedefSiniri = 512

func (u *Uygulama) arayuzGorunur(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		ID      string `json:"id"`
		Gorunur bool   `json:"gorunur"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	o := u.arayuz.bul(istek.ID)
	if o == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	deger, _ := json.Marshal(istek.Gorunur)
	_ = o.gonder(arayuz.AndMesaji{Tur: "gorunur", Deger: deger})
	jsonYaz(w, map[string]bool{"tamam": true})
}

// arayuzuKapat, eklentiyi durdurur ve oturumu listeden çıkarır.
func (u *Uygulama) arayuzuKapat(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		ID string `json:"id"`
	}
	if jsonOku(r, &istek) != nil {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	u.arayuz.mu.Lock()
	o := u.arayuz.liste[istek.ID]
	delete(u.arayuz.liste, istek.ID)
	u.arayuz.mu.Unlock()
	if o == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	u.arayuz.uiTokenSil(o)
	o.durdur()
	jsonYaz(w, map[string]bool{"tamam": true})
}

// oturumBilgisi, AND'ın içinde açık bir eklentidir (terminal ya da arayüz
// kipinde).
type oturumBilgisi struct {
	ID    string `json:"id"`
	Ad    string `json:"ad"`
	Tur   string `json:"tur"`
	Bitti bool   `json:"bitti"`
	Kod   int    `json:"kod"`
	// Menu, arayüz eklentisinin menüsüdür (sürüm 2).
	Menu  []arayuz.MenuOgesi `json:"menu,omitempty"`
	WebUI string             `json:"webUI,omitempty"`
}

// eklentiOturumlari, AND'ın içinde açık bütün eklentilerdir: arayüz
// yenilenince ya da açılışta arka planda başlayanlar için kenar çubuğu
// onlara bağlanır.
func (u *Uygulama) eklentiOturumlari(w http.ResponseWriter, _ *http.Request) {
	var out []oturumBilgisi
	u.term.mu.Lock()
	terminaller := make([]*terminal, 0, len(u.term.liste))
	for _, t := range u.term.liste {
		terminaller = append(terminaller, t)
	}
	u.term.mu.Unlock()
	for _, t := range terminaller {
		b := t.bilgi()
		out = append(out, oturumBilgisi{ID: b.ID, Ad: b.Ad, Tur: "terminal", Bitti: b.Bitti, Kod: b.Kod})
	}
	u.arayuz.mu.Lock()
	for _, o := range u.arayuz.liste {
		o.mu.Lock()
		ui := ""
		if o.webUIToken != "" && o.webUIGiris != "" {
			ui = "/eklenti-ui/" + o.webUIToken + "/" + o.webUIGiris
		}
		out = append(out, oturumBilgisi{ID: o.id, Ad: o.ad, Tur: "arayuz", Bitti: o.bitti, Kod: o.kod, Menu: o.menu, WebUI: ui})
		o.mu.Unlock()
	}
	u.arayuz.mu.Unlock()
	slices.SortFunc(out, func(a, b oturumBilgisi) int {
		if c := strings.Compare(a.Ad, b.Ad); c != 0 {
			return c
		}
		if a.Bitti != b.Bitti {
			if !a.Bitti {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	if out == nil {
		out = []oturumBilgisi{}
	}
	jsonYaz(w, map[string]any{"oturumlar": out})
}
