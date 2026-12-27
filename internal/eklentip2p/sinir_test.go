package eklentip2p

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func imzaliIleti(t *testing.T, priv ed25519.PrivateKey, yuk string) []byte {
	t.Helper()
	z := zarf{Namespace: "alan", Channel: "oda", FromKey: hex.EncodeToString(priv.Public().(ed25519.PublicKey)),
		Payload: []byte(yuk), SentAtUnix: time.Now().Unix()}
	z.Sig = ed25519.Sign(priv, imzaMesaji(z))
	b, err := json.Marshal(z)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestKopru_GonderenBasinaHizSiniri: bir gönderici, uygulamanın ileti
// tamponunu tek başına doldurup öbürlerinin iletilerini düşüremez.
func TestKopru_GonderenBasinaHizSiniri(t *testing.T) {
	k := Yeni(context.Background(), nil, nil, nil)
	defer k.Close()
	_, iyi, _ := ed25519.GenerateKey(nil)
	_, kotu, _ := ed25519.GenerateKey(nil)
	k.iletiIsle(imzaliIleti(t, iyi, "merhaba"), "alan", "oda", false, "")
	for i := range 2 * alanBasiTampon {
		k.iletiIsle(imzaliIleti(t, kotu, fmt.Sprint("sel ", i)), "alan", "oda", false, "")
	}
	k.iletiIsle(imzaliIleti(t, iyi, "orada mısın"), "alan", "oda", false, "")
	mesajlar, _ := k.PollAppMessages("alan", 0)
	var iyiler []string
	for _, m := range mesajlar {
		if m.FromKey == hex.EncodeToString(iyi.Public().(ed25519.PublicKey)) {
			iyiler = append(iyiler, m.Payload)
		}
	}
	if len(iyiler) != 2 {
		t.Fatalf("öbür göndericinin iki iletisi de durmalı: %q", iyiler)
	}
	if len(mesajlar) > 100 {
		t.Fatalf("tek göndericiden kısa sürede %d ileti kabul edildi", len(mesajlar))
	}
}

// TestKopru_GorulenSiniri: yinelenen ayıklaması için tutulan kimlikler sel
// altında da sınırlı kalır.
func TestKopru_GorulenSiniri(t *testing.T) {
	k := Yeni(context.Background(), nil, nil, nil)
	defer k.Close()
	for i := range alanBasiGorulenSinir + 1000 {
		_, priv, _ := ed25519.GenerateKey(nil)
		k.iletiIsle(imzaliIleti(t, priv, fmt.Sprint(i)), "alan", "oda", false, "")
	}
	if n := len(k.alanlar["alan"].gorulen); n > alanBasiGorulenSinir {
		t.Fatalf("en çok %d kimlik tutulmalı, %d tutuluyor", alanBasiGorulenSinir, n)
	}
}
