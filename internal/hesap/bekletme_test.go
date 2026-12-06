package hesap

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// sahteSaat, testte elle ilerletilen saattir.
type sahteSaat struct{ t time.Time }

func (s *sahteSaat) simdi() time.Time { return s.t }

func yeniTestBekletme(dir string, s *sahteSaat) *Bekletme {
	b := YeniBekletme(dir)
	b.simdi = s.simdi
	return b
}

func TestBekletmeSureleri(t *testing.T) {
	s := &sahteSaat{t: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)}
	b := yeniTestBekletme(t.TempDir(), s)
	beklenen := []time.Duration{0, 0, 0, 30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute,
		8 * time.Minute, 15 * time.Minute, 15 * time.Minute}
	for i, want := range beklenen {
		if got := b.Hata(); got != want {
			t.Fatalf("%d. hata: bekleme %v, beklenen %v", i+1, got, want)
		}
		if err := b.Denetle(); (want > 0) != (err != nil) {
			t.Fatalf("%d. hata: Denetle = %v", i+1, err)
		}
	}
}

func TestBekletmeZamanlaBiter(t *testing.T) {
	s := &sahteSaat{t: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)}
	b := yeniTestBekletme(t.TempDir(), s)
	for range 4 {
		b.Hata()
	}
	s.t = s.t.Add(20 * time.Second)
	var bh *BekleHatasi
	if err := b.Denetle(); !errors.As(err, &bh) || bh.Kalan != 10*time.Second {
		t.Fatalf("20 sn sonra Denetle = %v, beklenen 10 sn kaldı", err)
	}
	s.t = s.t.Add(11 * time.Second)
	if err := b.Denetle(); err != nil {
		t.Fatalf("süre dolunca Denetle = %v", err)
	}
}

func TestBekletmeKalici(t *testing.T) {
	dir := t.TempDir()
	s := &sahteSaat{t: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)}
	b := yeniTestBekletme(dir, s)
	for range 4 {
		b.Hata()
	}
	yeni := yeniTestBekletme(dir, s)
	if k := yeni.Kalan(); k != 30*time.Second {
		t.Fatalf("yeniden açılınca kalan %v, beklenen 30 sn", k)
	}
	yeni.Sifirla()
	if k := yeniTestBekletme(dir, s).Kalan(); k != 0 {
		t.Fatalf("sıfırlandıktan sonra kalan %v", k)
	}
	if b.Hata() != 0 {
		t.Fatal("sıfırlandıktan sonraki ilk hata bekletmemeli")
	}
}

func TestBekletmeBozukDosya(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, bekletmeDosyasi), []byte("{bozuk"), 0o600); err != nil {
		t.Fatal(err)
	}
	b := YeniBekletme(dir)
	if err := b.Denetle(); err != nil {
		t.Fatalf("bozuk sayaç dosyası kilitlememeli: %v", err)
	}
}

func TestBekletmeSaatGeriAlinirsa(t *testing.T) {
	s := &sahteSaat{t: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)}
	b := yeniTestBekletme(t.TempDir(), s)
	for range 4 {
		b.Hata()
	}
	s.t = s.t.Add(-24 * time.Hour)
	if k := b.Kalan(); k > 30*time.Second {
		t.Fatalf("saat geri alınınca kalan %v; bekleme süresini aşmamalı", k)
	}
}

func TestBekletmeDizinsiz(t *testing.T) {
	b := YeniBekletme("")
	for range 4 {
		b.Hata()
	}
	if b.Kalan() == 0 {
		t.Fatal("dizinsiz bekletme bellekte saymalı")
	}
}

func TestSureYazi(t *testing.T) {
	for d, want := range map[time.Duration]string{
		30 * time.Second:                "30 sn",
		2 * time.Minute:                 "2 dk",
		time.Minute + 30*time.Second:    "1 dk 30 sn",
		1500 * time.Millisecond:         "2 sn",
		14*time.Minute + 59*time.Second: "14 dk 59 sn",
	} {
		if got := SureYazi(d); got != want {
			t.Errorf("SureYazi(%v) = %q, beklenen %q", d, got, want)
		}
	}
}
