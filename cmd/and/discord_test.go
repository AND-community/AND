package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/discord"
	"github.com/lucian95511/and/internal/updater"
)

// Her arayüz dilinin kart metni vardır ve Discord'un sınırlarına sığar:
// sığmayan bir metin kırpılır ya da (düğmede) atılır, tek karakterlik bir
// metin bütün kartı reddettirir.
func TestDiscordCevirileri(t *testing.T) {
	for _, d := range dil.Diller {
		m, ok := discordCevirileri[d.Kod]
		if !ok {
			t.Errorf("%s: Discord kartı çevirisi yok", d.Kod)
			continue
		}
		for ad, s := range map[string]string{"Ayrinti": m.Ayrinti, "EsTek": m.EsTek, "EsCok": m.EsCok, "AgTek": m.AgTek, "AgCok": m.AgCok, "EsYok": m.EsYok} {
			if n := utf8.RuneCountInString(s); n < 2 || n > 128 {
				t.Errorf("%s.%s %d karakter (2–128 olmalı)", d.Kod, ad, n)
			}
		}
		if n := utf8.RuneCountInString(m.Indir); n < 2 || n > 32 {
			t.Errorf("%s.Indir %d karakter (2–32 olmalı)", d.Kod, n)
		}
		if strings.Count(m.EsCok, "%d") != 1 || strings.Contains(m.EsTek, "%") {
			t.Errorf("%s: eş sayısı biçimi yanlış: %q / %q", d.Kod, m.EsCok, m.EsTek)
		}
		if strings.Count(m.AgCok, "%d") != 1 || strings.Contains(m.AgTek, "%") {
			t.Errorf("%s: ağ düğüm sayısı biçimi yanlış: %q / %q", d.Kod, m.AgCok, m.AgTek)
		}
	}
}

func TestDiscordEtkinligi(t *testing.T) {
	basla := time.Unix(1_800_000_000, 0)
	e := discordEtkinligi("tr", 12, 40, basla, "v1.2.3")
	if e.Tur != discord.Izliyor || e.Ayrinti != "Sunucusuz, eşler arası iletişim" || e.Durum != "12 AND eşine bağlı" {
		t.Errorf("Türkçe kart yanlış: %+v", e)
	}
	if !e.Baslangic.Equal(basla) || e.BuyukResim != discordLogo || e.BuyukResimYazisi != "AND v1.2.3" {
		t.Errorf("süre/görsel yanlış: %+v", e)
	}
	if len(e.Dugmeler) != 2 ||
		e.Dugmeler[0] != (discord.Dugme{Etiket: "Uygulamayı İndir", URL: "https://and-community.vercel.app/tr/"}) ||
		e.Dugmeler[1].URL != discordGitHub {
		t.Errorf("düğmeler yanlış: %+v", e.Dugmeler)
	}

	if d := discordEtkinligi("tr", 1, 10, basla, "").Durum; d != "1 AND eşine bağlı" {
		t.Errorf("tek AND eşi: %q", d)
	}
	if d := discordEtkinligi("tr", 0, 1, basla, "").Durum; d != "P2P ağına bağlı · 1 düğüm" {
		t.Errorf("tek ağ düğümü: %q", d)
	}
	if d := discordEtkinligi("tr", 0, 24, basla, "").Durum; d != "P2P ağına bağlı · 24 düğüm" {
		t.Errorf("çoklu ağ düğümü: %q", d)
	}
	if d := discordEtkinligi("tr", 0, 0, basla, "").Durum; d != "Eş aranıyor…" {
		t.Errorf("eş yok: %q", d)
	}
	if e := discordEtkinligi("tr", 0, 0, basla, ""); e.BuyukResimYazisi != "AND" {
		t.Errorf("sürümsüz görsel yazısı: %q", e.BuyukResimYazisi)
	}
	// Bilinmeyen dil İngilizceye düşer; İngilizce site kök adrestedir.
	en := discordEtkinligi("xx", 3, 12, basla, "")
	if en.Durum != "Connected to 3 AND peers" || en.Dugmeler[0].URL != discordWebSite {
		t.Errorf("İngilizce kart yanlış: %+v", en)
	}
	enAg := discordEtkinligi("en", 0, 15, basla, "")
	if enAg.Durum != "Connected to P2P · 15 nodes" {
		t.Errorf("İngilizce ağ düğümü yanlış: %q", enAg.Durum)
	}
}

func TestDiscordUygulamasi(t *testing.T) {
	ortam := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if k := discordUygulamasi(ortam(nil)); k != discordUygulamaKimligi {
		t.Errorf("varsayılan kimlik: %q", k)
	}
	if k := discordUygulamasi(ortam(map[string]string{"AND_DISCORD": "0", "AND_DISCORD_UYGULAMA": "123456789012345678"})); k != "" {
		t.Errorf("AND_DISCORD=0 kartı kapatmalı: %q", k)
	}
	if k := discordUygulamasi(ortam(map[string]string{"AND_DISCORD_UYGULAMA": " 123456789012345678 "})); k != "123456789012345678" {
		t.Errorf("AND_DISCORD_UYGULAMA: %q", k)
	}
}

// Gömülü kimlik ya boştur (kart kapalı) ya da bir Discord kimliğidir.
func TestDiscordUygulamaKimligiBicimi(t *testing.T) {
	k := discordUygulamaKimligi
	if k == "" {
		return
	}
	if len(k) < 17 || len(k) > 20 || strings.Trim(k, "0123456789") != "" {
		t.Fatalf("discordUygulamaKimligi bir Discord kimliği değil: %q", k)
	}
}

// TestDiscordCanli, kartı bu bilgisayarda açık olan gerçek Discord'da
// gösterir (elle deneme içindir; ağ ya da Discord gerektirdiği için
// varsayılan olarak atlanır):
//
//	AND_DISCORD_CANLI=1 go test ./cmd/and -run TestDiscordCanli -v
//
// Kart, AND_DISCORD_CANLI_SURE (varsayılan 45 sn) boyunca görünür; bu sırada
// Discord'da profiline bakarak "Oynuyor: AND" kartını görebilirsin.
func TestDiscordCanli(t *testing.T) {
	if os.Getenv("AND_DISCORD_CANLI") != "1" {
		t.Skip("gerçek Discord denemesi: AND_DISCORD_CANLI=1 ile çalıştır")
	}
	kimlik := discordUygulamasi(os.Getenv)
	if kimlik == "" {
		t.Fatal("uygulama kimliği yok (AND_DISCORD=0 mı?)")
	}
	sure := 45 * time.Second
	if s, err := time.ParseDuration(os.Getenv("AND_DISCORD_CANLI_SURE")); err == nil && s > 0 {
		sure = s
	}
	ctx, iptal := context.WithTimeout(context.Background(), sure+10*time.Second)
	defer iptal()
	i, err := discord.Baglan(ctx, kimlik)
	if err != nil {
		t.Fatalf("Discord'a bağlanılamadı: %v", err)
	}
	defer i.Kapat()
	kart := discordEtkinligi("tr", 0, 18, time.Now().Add(-36*time.Minute), updater.Version)
	if err := i.Ayarla(ctx, &kart); err != nil {
		t.Fatalf("kart reddedildi: %v", err)
	}
	t.Logf("kart gösteriliyor (%s): %s / %s", sure, kart.Ayrinti, kart.Durum)
	select {
	case <-time.After(sure):
	case <-i.Bitti():
		t.Fatalf("Discord bağlantıyı kapattı: %v", i.Hata())
	}
	if err := i.Ayarla(ctx, nil); err != nil {
		t.Errorf("kart kaldırılamadı: %v", err)
	}
}
