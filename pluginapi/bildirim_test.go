package pluginapi

import (
	"context"
	"sync"
	"testing"
	"time"
)

type sahteBildirimBackend struct {
	mu    sync.Mutex
	liste []NotificationInfo
	sayac int
}

func (b *sahteBildirimBackend) AddNotification(source string, req NotifyReq) (NotifyResp, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sayac++
	id := string(rune('a' + b.sayac))
	kind := req.Kind
	if kind == "" {
		kind = BildirimBilgi
	}
	b.liste = append([]NotificationInfo{{
		ID:        id,
		Source:    source,
		Title:     req.Title,
		Body:      req.Body,
		Kind:      kind,
		Target:    req.Target,
		Group:     req.Group,
		Count:     1,
		CreatedAt: time.Now().UTC(),
	}}, b.liste...)
	return NotifyResp{ID: id, Shown: true}, nil
}

func (b *sahteBildirimBackend) ListNotifications(source string) []NotificationInfo {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []NotificationInfo
	for _, n := range b.liste {
		if source != "" && n.Source != source {
			continue
		}
		out = append(out, n)
	}
	return out
}

func (b *sahteBildirimBackend) MarkNotificationRead(source, id, group string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	degisti := false
	for i := range b.liste {
		if source != "" && b.liste[i].Source != source {
			continue
		}
		if (id != "" && b.liste[i].ID == id) || (group != "" && b.liste[i].Group == group) {
			b.liste[i].Read = true
			degisti = true
		}
	}
	return degisti
}

func (b *sahteBildirimBackend) DismissNotification(source, id, group string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	var kalan []NotificationInfo
	silindi := false
	for _, n := range b.liste {
		if (source == "" || n.Source == source) && ((id != "" && n.ID == id) || (group != "" && n.Group == group)) {
			silindi = true
			continue
		}
		kalan = append(kalan, n)
	}
	b.liste = kalan
	return silindi
}

func TestBildirimIzinVeKaynakSinirlamasi(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := NewServer(&mockID{}, &mockForum{}, nil, nil, nil, nil, nil, t.TempDir(), nil)
	srv.HariciKapat()
	bk := &sahteBildirimBackend{}
	srv.BildirimMerkeziAyarla(bk)

	addr, _, err := srv.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// İzin olmadan 403 döner.
	izinsizTok, geri1, err := srv.EklentiAnahtari("hava", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer geri1()
	izinsiz := NewClient(addr, izinsizTok)
	if _, err := izinsiz.Notify(NotifyReq{Title: "Yağmur"}); !IsForbidden(err) {
		t.Fatalf("izin olmadan 403 beklenirdi, gelen: %v", err)
	}

	// İzinli eklenti kendi kaynağını taklit edemez (Source alanı yok sayılır).
	havaTok, geri2, err := srv.EklentiAnahtari("hava", []string{IzinBildirim})
	if err != nil {
		t.Fatal(err)
	}
	defer geri2()
	hava := NewClient(addr, havaTok)

	resp, err := hava.Notify(NotifyReq{
		Title:  "Fırtına uyarısı",
		Body:   "Akşam yağış bekleniyor.",
		Kind:   BildirimUyari,
		Target: "sehir:istanbul",
		Group:  "uyari",
		Source: "and", // taklit denemesi
	})
	if err != nil {
		t.Fatalf("notify: %v", err)
	}
	if resp.ID == "" || !resp.Shown {
		t.Fatalf("beklenmeyen yanıt: %+v", resp)
	}

	liste, err := hava.Notifications()
	if err != nil {
		t.Fatalf("notifications: %v", err)
	}
	if len(liste) != 1 || liste[0].Source != "hava" {
		t.Fatalf("kaynak 'hava' olarak damgalanmalıydı: %+v", liste)
	}

	// Başka bir eklenti hava'nın bildirimlerini göremez.
	digerTok, geri3, err := srv.EklentiAnahtari("diger", []string{IzinBildirim})
	if err != nil {
		t.Fatal(err)
	}
	defer geri3()
	diger := NewClient(addr, digerTok)
	digerListe, err := diger.Notifications()
	if err != nil {
		t.Fatalf("diger notifications: %v", err)
	}
	if len(digerListe) != 0 {
		t.Fatalf("başka eklenti kendi dışındaki bildirimleri görmemeli: %+v", digerListe)
	}

	// Okundu işaretleme ve kaldırma.
	if err := hava.MarkNotificationRead(resp.ID, ""); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	liste, _ = hava.Notifications()
	if !liste[0].Read {
		t.Fatal("bildirim okundu işaretlenmedi")
	}
	if err := hava.DismissNotification("", "uyari"); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
	liste, _ = hava.Notifications()
	if len(liste) != 0 {
		t.Fatalf("bildirim kaldırılmadı: %+v", liste)
	}

	// APIVersion güncel sabit ile eşleşmeli.
	v, err := hava.APIVersion()
	if err != nil || v != APIVersion {
		t.Fatalf("APIVersion=%d beklenirdi, gelen: %d (%v)", APIVersion, v, err)
	}
}
