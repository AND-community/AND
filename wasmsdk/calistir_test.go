package wasmsdk

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/lucian95511/and/arayuz"
)

type denemeUygulama struct {
	sayac   int
	gorunur bool
	hedef   string
}

func (d *denemeUygulama) Basla(o *Oturum, _ arayuz.Merhaba) {
	d.ciz(o)
	o.Menu([]arayuz.MenuOgesi{{ID: "ana", Etiket: "Ana"}})
}

func (d *denemeUygulama) Olay(o *Oturum, ev arayuz.Olay) {
	switch ev.ID {
	case "artir":
		d.sayac++
		d.ciz(o)
	case "bildir":
		o.Bildir("tamam", "iyi")
	default:
		d.ciz(o)
	}
}

func (d *denemeUygulama) Git(o *Oturum, hedef string) {
	d.hedef = hedef
	d.ciz(o)
}

func (d *denemeUygulama) Gorunurluk(o *Oturum, gorunur bool) {
	d.gorunur = gorunur
	d.ciz(o)
}

func (d *denemeUygulama) ciz(o *Oturum) {
	o.Ekran(arayuz.Ekran{
		Baslik:    strconv.Itoa(d.sayac),
		AltBaslik: o.Dil(),
		Durum:     d.hedef,
	})
}

func TestCalistirBoru_Protokol(t *testing.T) {
	gR, gW := io.Pipe()
	cR, cW := io.Pipe()
	bitti := make(chan error, 1)
	go func() {
		bitti <- CalistirBoru(&denemeUygulama{}, gR, cW)
		_ = cW.Close()
	}()

	satirlar := make(chan map[string]any, 16)
	go func() {
		r := bufio.NewReader(cR)
		for {
			b, err := r.ReadBytes('\n')
			if len(b) > 0 {
				var m map[string]any
				if json.Unmarshal(b, &m) == nil {
					satirlar <- m
				}
			}
			if err != nil {
				close(satirlar)
				return
			}
		}
	}()

	oku := func() map[string]any {
		t.Helper()
		select {
		case m, ok := <-satirlar:
			if !ok {
				t.Fatal("çıktı erken kapandı")
			}
			return m
		case <-time.After(3 * time.Second):
			t.Fatal("yanıt zaman aşımı")
			return nil
		}
	}

	_, _ = io.WriteString(gW, `{"tur":"merhaba","surum":2,"dil":"tr"}`+"\n")
	m1 := oku()
	if m1["tur"] != "ekran" || m1["ekran"].(map[string]any)["baslik"] != "0" {
		t.Fatalf("ilk ekran = %v", m1)
	}
	m2 := oku()
	if m2["tur"] != "menu" {
		t.Fatalf("menü bekleniyordu: %v", m2)
	}

	_, _ = io.WriteString(gW, `{"tur":"olay","olay":"tikla","id":"artir"}`+"\n")
	m3 := oku()
	if m3["ekran"].(map[string]any)["baslik"] != "1" {
		t.Fatalf("artır sonrası = %v", m3)
	}

	_, _ = io.WriteString(gW, `{"tur":"olay","olay":"tikla","id":"bildir"}`+"\n")
	m4 := oku()
	if m4["tur"] != "bildirim" || m4["metin"] != "tamam" {
		t.Fatalf("bildirim = %v", m4)
	}

	_, _ = io.WriteString(gW, `{"tur":"git","hedef":"konu:42"}`+"\n")
	m5 := oku()
	if m5["ekran"].(map[string]any)["durum"] != "konu:42" {
		t.Fatalf("git sonrası = %v", m5)
	}

	_ = gW.Close()
	if err := <-bitti; err != nil {
		t.Fatalf("CalistirBoru hatası: %v", err)
	}
}

func TestClient_YanitVeYetki(t *testing.T) {
	c := &Client{
		cagir: func(method, path string, body []byte) (int, []byte, error) {
			switch path {
			case "/api/v1/identity":
				return http.StatusOK, []byte(`{"name":"Ada","pub_key":"abc","peer_id":"12D3"}`), nil
			case "/api/v1/dm/send":
				return http.StatusForbidden, []byte(`{"error":"yetki yok"}`), nil
			default:
				return http.StatusNotFound, []byte(`{"error":"yok"}`), nil
			}
		},
	}
	kimlik, err := c.Identity()
	if err != nil || kimlik.Name != "Ada" {
		t.Fatalf("Identity = %+v, err=%v", kimlik, err)
	}
	err = c.SendDM("12D3", "merhaba")
	if !IsForbidden(err) {
		t.Fatalf("403 bekleniyordu, gelen: %v", err)
	}
	_, err = c.GetPost("123")
	if !IsNotFound(err) {
		t.Fatalf("404 bekleniyordu, gelen: %v", err)
	}
}

func TestSanalYolVeKota(t *testing.T) {
	t.Setenv("AND_DATA_DIR", "/data")
	t.Setenv("AND_ASSETS_DIR", "/assets")
	t.Setenv("AND_DATA_QUOTA_BYTES", "67108864")

	if DataQuota() != 64<<20 {
		t.Fatalf("DataQuota = %d", DataQuota())
	}
	if y, err := DataPath("alt", "kayit.json"); err != nil || y != "/data/alt/kayit.json" {
		t.Fatalf("DataPath = %q, err=%v", y, err)
	}
	if y, err := AssetPath("ceviri", "tr.json"); err != nil || y != "/assets/ceviri/tr.json" {
		t.Fatalf("AssetPath = %q, err=%v", y, err)
	}
	if _, err := DataPath("..", "kimlik.dat"); err == nil {
		t.Fatal("üst klasöre kaçan yol reddedilmeli")
	}
	if _, err := AssetPath("/etc/passwd"); err == nil {
		t.Fatal("mutlak yol reddedilmeli")
	}
}
