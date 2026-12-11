package masaustu

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/internal/pluginmgr"
	"github.com/lucian95511/and/pluginapi"
)

func TestZamanlayiciAdim_ArkaPlanIzniniVeAraligiUygular(t *testing.T) {
	u, err := yeniUygulama(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer u.sv.kapat()
	defer u.arayuz.hepsiniDurdur()

	wasmIzinli := filepath.Join(t.TempDir(), "ozetci.wasm")
	_ = os.WriteFile(wasmIzinli, []byte("\x00asm\x01\x00\x00\x00"), 0o600)
	wasmIzinsiz := filepath.Join(t.TempDir(), "izinsiz.wasm")
	_ = os.WriteFile(wasmIzinsiz, []byte("\x00asm\x01\x00\x00\x00"), 0o600)

	plIzinli := pluginmgr.Plugin{
		Manifest: pluginapi.Manifest{
			Name:            "ozetci",
			UI:              1,
			ScheduleSeconds: 60,
			Permissions:     []string{pluginapi.IzinArkaPlan},
		},
		ExePath: wasmIzinli,
		Enabled: true,
	}
	plIzinsiz := pluginmgr.Plugin{
		Manifest: pluginapi.Manifest{
			Name:            "izinsiz",
			UI:              1,
			ScheduleSeconds: 60,
			Permissions:     []string{pluginapi.IzinArkaPlan},
		},
		ExePath: wasmIzinsiz,
		Enabled: true,
	}
	if err := pluginmgr.IzinOnayla(u.dir, "ozetci", []string{pluginapi.IzinArkaPlan}); err != nil {
		t.Fatal(err)
	}

	rIn, wIn := io.Pipe()
	oIzinli := &arayuzOturumu{
		id:     "ot1",
		ad:     "ozetci",
		giris:  wIn,
		kuyruk: make(chan []byte, 4),
		bittiC: make(chan struct{}),
	}
	oIzinsiz := &arayuzOturumu{
		id:     "ot2",
		ad:     "izinsiz",
		kuyruk: make(chan []byte, 4),
		bittiC: make(chan struct{}),
	}
	u.arayuz.mu.Lock()
	u.arayuz.liste[oIzinli.id] = oIzinli
	u.arayuz.liste[oIzinsiz.id] = oIzinsiz
	u.arayuz.mu.Unlock()
	go func() {
		defer close(oIzinli.bittiC)
		oIzinli.yazici()
	}()
	t.Cleanup(func() {
		oIzinli.girisiKapat()
		oIzinsiz.girisiKapat()
		close(oIzinsiz.bittiC)
		_ = rIn.Close()
	})

	d := yeniCekirdek(u.dir, Cekirdek{
		APIAdresi:  "http://127.0.0.1:0",
		Eklentiler: []pluginmgr.Plugin{plIzinli, plIzinsiz},
	})
	sonCalisma := map[string]time.Time{}
	t0 := time.Now()

	u.zamanlayiciAdim(d, t0, sonCalisma)

	// İzinli oturumun borusuna olay yazılmalı.
	satirCh := make(chan arayuz.AndMesaji, 1)
	go func() {
		var m arayuz.AndMesaji
		if json.NewDecoder(rIn).Decode(&m) == nil {
			satirCh <- m
		}
	}()
	select {
	case m := <-satirCh:
		if m.Tur != "olay" || m.Olay != arayuz.OlayZamanlayici {
			t.Fatalf("beklenmeyen mesaj: %+v", m)
		}
	case <-time.After(time.Second):
		t.Fatal("zamanlayıcı olayı izinli eklentiye gönderilmedi")
	}

	// İzinsiz eklentiye olay gitmemeli.
	if len(oIzinsiz.kuyruk) != 0 {
		t.Fatalf("izinsiz eklentiye zamanlayıcı olayı gitmemeliydi")
	}

	// Aralık dolmadan tekrar tetiklenmemeli.
	u.zamanlayiciAdim(d, t0.Add(30*time.Second), sonCalisma)
	if len(oIzinli.kuyruk) != 0 {
		t.Fatalf("aralık dolmadan ikinci olay gönderilmemeliydi")
	}

	// Güncelleme sonrası onaylanmamış yeni izin eklenen eklenti çalıştırılmamalı.
	plYeniIzinli := plIzinli
	plYeniIzinli.Manifest.Permissions = []string{pluginapi.IzinArkaPlan, pluginapi.IzinAg}
	d.mu.Lock()
	d.eklentiler = []pluginmgr.Plugin{plYeniIzinli}
	d.mu.Unlock()
	u.zamanlayiciAdim(d, t0.Add(2*time.Minute), map[string]time.Time{})
	if len(oIzinli.kuyruk) != 0 {
		t.Fatalf("yeni onaylanmamış izin eklenen eklentiye zamanlayıcı olayı gönderilmemeliydi")
	}
}
