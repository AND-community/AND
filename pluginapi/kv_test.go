package pluginapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestKV_DepolamaVeEklentiYalitimi(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)
	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}

	tokA, geriA, err := srv.EklentiAnahtari("notlar", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer geriA()
	tokB, geriB, err := srv.EklentiAnahtari("oyun", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer geriB()

	cA := NewClient(addr, tokA)
	cB := NewClient(addr, tokB)

	var setResp KVSetResp
	if err := cA.postJSON("/api/v1/kv/set", KVSetReq{Key: "cfg/tema", Value: "gece"}, &setResp); err != nil {
		t.Fatalf("kv/set A: %v", err)
	}
	if !setResp.OK {
		t.Fatalf("kv/set OK=false")
	}
	if err := cA.postJSON("/api/v1/kv/set", KVSetReq{Key: "not/1", Value: "merhaba"}, &setResp); err != nil {
		t.Fatalf("kv/set A2: %v", err)
	}

	var gotA KVGetResp
	if err := cA.get("/api/v1/kv/get?key=cfg/tema", &gotA); err != nil {
		t.Fatalf("kv/get A: %v", err)
	}
	if !gotA.Found || gotA.Value != "gece" {
		t.Fatalf("kv/get A = %+v; gece beklenirdi", gotA)
	}

	// Farklı eklenti (oyun) aynı anahtarı okuyamamalı (yalıtılmış alan).
	var gotB KVGetResp
	if err := cB.get("/api/v1/kv/get?key=cfg/tema", &gotB); err != nil {
		t.Fatalf("kv/get B: %v", err)
	}
	if gotB.Found {
		t.Fatalf("eklenti B, eklenti A'nın KV kaydını görmemeliydi: %+v", gotB)
	}

	// Prefix listeleme.
	var listResp KVListResp
	if err := cA.get("/api/v1/kv/list?prefix=not/", &listResp); err != nil {
		t.Fatalf("kv/list: %v", err)
	}
	if len(listResp.Keys) != 1 || listResp.Keys[0].Key != "not/1" {
		t.Fatalf("kv/list(not/) = %+v", listResp)
	}

	// Silme.
	var delResp KVDeleteResp
	if err := cA.postJSON("/api/v1/kv/delete", KVDeleteReq{Key: "cfg/tema"}, &delResp); err != nil {
		t.Fatalf("kv/delete: %v", err)
	}
	if !delResp.OK || !delResp.Deleted {
		t.Fatalf("kv/delete = %+v", delResp)
	}
	if err := cA.get("/api/v1/kv/get?key=cfg/tema", &gotA); err != nil || gotA.Found {
		t.Fatalf("silindikten sonra bulunmamalı: %+v err=%v", gotA, err)
	}

	// Geçersiz anahtar ve boyut sınırı.
	if err := cA.postJSON("/api/v1/kv/set", KVSetReq{Key: "bad\nkey", Value: "x"}, &setResp); durumKodu(err) != http.StatusBadRequest {
		t.Fatalf("kontrol karakterli anahtar 400 dönmeli, gelen: %v", err)
	}
	if err := cA.postJSON("/api/v1/kv/set", KVSetReq{Key: "k", Value: strings.Repeat("a", kvEnBuyukDeger+1)}, &setResp); durumKodu(err) != http.StatusBadRequest {
		t.Fatalf("aşırı büyük değer 400 dönmeli, gelen: %v", err)
	}
}
