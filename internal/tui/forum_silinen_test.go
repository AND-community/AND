package tui

// forum_silinen_test.go — başka bir cihazda (aynı hesabın telefonu,
// konunun yazarı ya da bir moderatör) silinen konu TUI'de de anında
// kalkar; masaüstü/telefon arayüzüyle aynı davranış (bkz.
// masaustu.TestOlaylar_BaskaCihazdaSilinenKonuArayuzeIletilir).

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	stdcrypto "github.com/lucian95511/and/internal/crypto"
	"github.com/lucian95511/and/internal/forum"
)

// silmeTestModeli, "Go" kategorisinde iki konusu olan gerçek (ağsız) bir
// forumun konu listesini açar.
func silmeTestModeli(t *testing.T) (forumModel, *forum.Forum) {
	t.Helper()
	id, err := stdcrypto.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	f, err := forum.New(id, nil, filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	for _, baslik := range []string{"Birinci konu", "İkinci konu"} {
		if _, err := f.CreatePost(context.Background(), "Go", baslik, "metin: "+baslik); err != nil {
			t.Fatal(err)
		}
	}
	fm := newForumModel(context.Background(), f, id, nil, nil, t.TempDir(), nil, nil)
	sized, _ := fm.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m := sized.(forumModel)
	m.kategori = "Go"
	m.konular = f.PostsByCategory("Go")
	m.ekran = fEkKonular
	if len(m.konular) != 2 {
		t.Fatalf("kurulum: 2 konu bekleniyordu, %d var", len(m.konular))
	}
	return m, f
}

// silinenMsgBul, cmd'yi (Batch ise her parçasını) çalıştırır ve gelen ilk
// forumKonuSilindiMsg'i döner. Kanalı dinlemeyen parçalar (zamanlayıcı,
// başka kanallar) beklenmez.
func silinenMsgBul(t *testing.T, cmd tea.Cmd) forumKonuSilindiMsg {
	t.Helper()
	if cmd == nil {
		t.Fatal("silme kanalı yeniden dinlenmiyor (cmd nil)")
	}
	sonuc := make(chan tea.Msg, 16)
	var calistir func(tea.Cmd)
	calistir = func(c tea.Cmd) {
		go func() {
			msg := c()
			if b, ok := msg.(tea.BatchMsg); ok {
				for _, alt := range b {
					if alt != nil {
						calistir(alt)
					}
				}
				return
			}
			sonuc <- msg
		}()
	}
	calistir(cmd)
	zaman := time.After(2 * time.Second)
	for {
		select {
		case msg := <-sonuc:
			if s, ok := msg.(forumKonuSilindiMsg); ok {
				return s
			}
		case <-zaman:
			t.Fatal("silinen konu bildirimi gelmedi: silme kanalı dinlenmiyor")
		}
	}
}

func silVeIsle(t *testing.T, m forumModel, f *forum.Forum, dinle tea.Cmd, p *forum.Post) (forumModel, tea.Cmd) {
	t.Helper()
	if err := f.DeletePost(p.ID); err != nil {
		t.Fatal(err)
	}
	msg := silinenMsgBul(t, dinle)
	if msg.id != p.ID {
		t.Fatalf("silinen = %q, %q bekleniyordu", msg.id, p.ID)
	}
	yeni, cmd := m.Update(msg)
	return yeni.(forumModel), cmd
}

// TestForumSilinen_ListedenKalkar: konu listesi açıkken başka cihazda
// silinen konu listeden kalkar; seçim listenin sonunu aşmaz (eskiden son
// konu silinince enter dizinin dışına çıkıp TUI'yi çökertebiliyordu).
func TestForumSilinen_ListedenKalkar(t *testing.T) {
	m, f := silmeTestModeli(t)
	m.konuIdx = 1
	sil, kalan := m.konular[1], m.konular[0]

	m, cmd := silVeIsle(t, m, f, forumDinleSilinen(f.DeletedPosts()), sil)

	if len(m.konular) != 1 || m.konular[0].ID != kalan.ID {
		t.Fatalf("liste yenilenmedi: %d konu", len(m.konular))
	}
	if m.konuIdx != 0 {
		t.Fatalf("seçim listenin dışında kaldı: konuIdx=%d", m.konuIdx)
	}
	if duz := ansi.Strip(m.View()); strings.Contains(duz, sil.Title) {
		t.Fatalf("silinen konu hâlâ listede:\n%s", duz)
	}
	m = basla(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.ekran != fEkKonu || m.aktifKonu == nil || m.aktifKonu.ID != kalan.ID {
		t.Fatalf("enter kalan konuyu açmalı: ekran=%v", m.ekran)
	}
	// Kanal yeniden dinleniyor: sonraki silme de gelir.
	_, _ = silVeIsle(t, m, f, cmd, kalan)
}

// TestForumSilinen_AcikKonuListeyeDoner: okunan konu başka cihazda
// silinirse TUI konu listesine döner ve "Konu silindi" der.
func TestForumSilinen_AcikKonuListeyeDoner(t *testing.T) {
	m, f := silmeTestModeli(t)
	m.konuIdx = 0
	acik, diger := m.konular[0], m.konular[1]
	m = basla(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.ekran != fEkKonu {
		t.Fatalf("kurulum: konu açılmadı, ekran=%v", m.ekran)
	}

	m, cmd := silVeIsle(t, m, f, forumDinleSilinen(f.DeletedPosts()), acik)

	if m.ekran != fEkKonular || m.aktifKonu != nil {
		t.Fatalf("silinen konu açık kalmamalı: ekran=%v", m.ekran)
	}
	duz := ansi.Strip(m.View())
	if !strings.Contains(duz, "Konu silindi") {
		t.Errorf("kullanıcıya konunun silindiği söylenmeli:\n%s", duz)
	}
	if strings.Contains(duz, acik.Title) {
		t.Errorf("silinen konu listede kalmamalı:\n%s", duz)
	}
	// Başka bir konunun silinmesi açık ekrana dokunmaz ama dinleme sürer.
	m = basla(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.aktifKonu == nil || m.aktifKonu.ID != diger.ID {
		t.Fatal("kurulum: kalan konu açılmadı")
	}
	m2, _ := silVeIsle(t, m, f, cmd, diger)
	if m2.ekran != fEkKonular {
		t.Fatalf("ikinci silme de işlenmeli: ekran=%v", m2.ekran)
	}
}

// TestForumSilinen_YanitYazarkenSilinirse: yanıt yazılırken konu silinirse
// yazma kutusu kapanır, liste açılır.
func TestForumSilinen_YanitYazarkenSilinirse(t *testing.T) {
	m, f := silmeTestModeli(t)
	acik := m.konular[0]
	m = basla(t, m, tea.KeyMsg{Type: tea.KeyEnter}, harfler("r"), harfler("yarım yanıt"))
	if m.ekran != fEkYanit || !m.yanitAlan.Focused() {
		t.Fatalf("kurulum: yanıt ekranı açılmadı, ekran=%v", m.ekran)
	}

	m, _ = silVeIsle(t, m, f, forumDinleSilinen(f.DeletedPosts()), acik)

	if m.ekran != fEkKonular {
		t.Fatalf("silinen konuya yanıt ekranı açık kalmamalı: ekran=%v", m.ekran)
	}
	if m.yanitAlan.Focused() {
		t.Fatal("yanıt kutusu odakta kalmamalı")
	}
}

// TestForumSilinen_ProfildenDonusListeye: konudan açılan profil ekranındayken
// konu silinirse esc silinmiş konuya değil listeye döner.
func TestForumSilinen_ProfildenDonusListeye(t *testing.T) {
	m, f := silmeTestModeli(t)
	acik := m.konular[0]
	m = basla(t, m, tea.KeyMsg{Type: tea.KeyEnter}, harfler("p"))
	if m.ekran != fEkProfil {
		t.Fatalf("kurulum: profil açılmadı, ekran=%v", m.ekran)
	}

	m, _ = silVeIsle(t, m, f, forumDinleSilinen(f.DeletedPosts()), acik)
	if m.ekran != fEkProfil {
		t.Fatalf("profil ekranı kendiliğinden kapanmamalı: ekran=%v", m.ekran)
	}
	m = basla(t, m, tusEsc)
	if m.ekran != fEkKonular {
		t.Fatalf("esc silinen konuya değil listeye dönmeli: ekran=%v", m.ekran)
	}
}

// TestForumSilinen_KendiSilmendeSecimSinirdaKalir: listenin son konusunu
// kendin silince de (x → e) seçim listenin içinde kalır; enter çökmez.
func TestForumSilinen_KendiSilmendeSecimSinirdaKalir(t *testing.T) {
	m, f := silmeTestModeli(t)
	m.konuIdx = 1
	sil := m.konular[1]
	m = basla(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if err := f.DeletePost(sil.ID); err != nil {
		t.Fatal(err)
	}
	yeni, _ := m.Update(forumSilMsg{})
	m = yeni.(forumModel)
	if m.konuIdx != 0 {
		t.Fatalf("seçim listenin dışında kaldı: konuIdx=%d, %d konu", m.konuIdx, len(m.konular))
	}
	m = basla(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.aktifKonu == nil || m.aktifKonu.ID != m.konular[0].ID {
		t.Fatal("enter kalan konuyu açmalı")
	}
}

// TestForumSilinen_InitDinler:forum ekranı açılınca silme kanalı da
// dinlenir (yeni konu ve yanıt kanallarıyla birlikte).
func TestForumSilinen_InitDinler(t *testing.T) {
	m, f := silmeTestModeli(t)
	sil := m.konular[0]
	if err := f.DeletePost(sil.ID); err != nil {
		t.Fatal(err)
	}
	if msg := silinenMsgBul(t, m.Init()); msg.id != sil.ID {
		t.Fatalf("silinen = %q, %q bekleniyordu", msg.id, sil.ID)
	}
}
