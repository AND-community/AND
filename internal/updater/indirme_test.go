package updater

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// durmaSuresiKur, testte indirmenin "durdu" sayılacağı süreyi kısaltır.
func durmaSuresiKur(t *testing.T, d time.Duration) {
	t.Helper()
	eski := indirmeDurmaSuresi
	indirmeDurmaSuresi = d
	t.Cleanup(func() { indirmeDurmaSuresi = eski })
}

// Bir süre hiç veri gelmeyen indirme beklenmeden kesilir; kalan süre
// boşa harcanmaz ve hata durduğunu söyler.
func TestDownloadFile_DuranIndirmeKesilir(t *testing.T) {
	durmaSuresiKur(t, 200*time.Millisecond)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("baslangic"))
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	}))
	defer srv.Close()

	hedef := filepath.Join(t.TempDir(), "and.exe.new")
	bas := time.Now()
	err := downloadFile(context.Background(), srv.URL, hedef)
	if !errors.Is(err, errIndirmeDurdu) {
		t.Fatalf("hata %v; indirmenin durduğu söylenmeliydi", err)
	}
	if gecen := time.Since(bas); gecen > 3*time.Second {
		t.Fatalf("duran indirme %v sonra kesildi; durma süresinden hemen sonra kesilmeliydi", gecen)
	}
}

// Yavaş ama sürekli ilerleyen bir indirme, toplam süresi durma süresini
// kat kat aşsa da tamamlanır. Eskiden tüm güncelleme 5 dakikaya sığmak
// zorundaydı; yavaş bir bağlantıda AND hiç güncellenemiyordu.
func TestDownloadFile_YavasAmaIlerleyenIndirmeBiter(t *testing.T) {
	durmaSuresiKur(t, 300*time.Millisecond)
	const parca = 12
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for range parca {
			_, _ = w.Write([]byte("x"))
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
		}
	}))
	defer srv.Close()

	hedef := filepath.Join(t.TempDir(), "and.exe.new")
	if err := downloadFile(context.Background(), srv.URL, hedef); err != nil {
		t.Fatalf("yavaş indirme yarıda kesildi: %v", err)
	}
	veri, err := os.ReadFile(hedef)
	if err != nil || len(veri) != parca {
		t.Fatalf("indirilen %d bayt (%v); %d beklenirdi", len(veri), err, parca)
	}
}

// Küçük dosyalar (özet dosyası, imza, manifest) da takılan bağlantıda
// beklenmeden kesilir: kurulumun üst sınırı artık 30 dakika olduğundan,
// takılan bir özet isteği arayüzü o kadar bekletmemeli.
func TestFetchSmall_DuranIstekKesilir(t *testing.T) {
	durmaSuresiKur(t, 200*time.Millisecond)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("baslangic"))
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	}))
	defer srv.Close()

	bas := time.Now()
	_, err := fetchSmall(context.Background(), srv.URL, 1<<16)
	if !errors.Is(err, errIndirmeDurdu) {
		t.Fatalf("hata %v; isteğin durduğu söylenmeliydi", err)
	}
	if gecen := time.Since(bas); gecen > 3*time.Second {
		t.Fatalf("duran istek %v sonra kesildi; durma süresinden hemen sonra kesilmeliydi", gecen)
	}
}

// Program indirmesinin ilerleyişi, bağlama konan işleve bildirilir: arayüz
// yavaş bir bağlantıda "Kuruluyor… %37" gösterebilsin.
func TestDownloadFile_IlerlemeBildirilir(t *testing.T) {
	const boyut = 256 << 10
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "262144")
		parca := make([]byte, 16<<10)
		for range boyut / len(parca) {
			_, _ = w.Write(parca)
			w.(http.Flusher).Flush()
		}
	}))
	defer srv.Close()

	var inenler []int64
	var toplamlar []int64
	ctx := IlerlemeIle(context.Background(), func(inen, toplam int64) {
		inenler = append(inenler, inen)
		toplamlar = append(toplamlar, toplam)
	})
	if err := downloadFile(ctx, srv.URL, filepath.Join(t.TempDir(), "x.new")); err != nil {
		t.Fatal(err)
	}
	if len(inenler) < 2 {
		t.Fatalf("ilerleme %d kez bildirildi; indirme boyunca bildirilmeliydi", len(inenler))
	}
	for i := range inenler {
		if toplamlar[i] != boyut {
			t.Fatalf("toplam %d bildirildi; %d olmalıydı", toplamlar[i], boyut)
		}
		if i > 0 && inenler[i] < inenler[i-1] {
			t.Fatalf("inen bayt geriye gitti: %v", inenler)
		}
	}
	if son := inenler[len(inenler)-1]; son != boyut {
		t.Fatalf("son bildirim %d bayt; %d olmalıydı", son, boyut)
	}

	// Küçük dosyalar ilerleme bildirmez (arayüzdeki yüzde programınkidir).
	onceki := len(inenler)
	if _, err := fetchSmall(ctx, srv.URL, 1<<20); err != nil {
		t.Fatal(err)
	}
	if len(inenler) != onceki {
		t.Fatal("küçük dosya indirmesi ilerleme bildirmemeli")
	}
}

// Sunucu yanıt başlığını hiç göndermezse de durma süresi işler.
func TestDownloadFile_YanitVermeyenSunucu(t *testing.T) {
	durmaSuresiKur(t, 200*time.Millisecond)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	}))
	defer srv.Close()

	bas := time.Now()
	err := downloadFile(context.Background(), srv.URL, filepath.Join(t.TempDir(), "x"))
	if !errors.Is(err, errIndirmeDurdu) {
		t.Fatalf("hata %v; indirmenin durduğu söylenmeliydi", err)
	}
	if gecen := time.Since(bas); gecen > 3*time.Second {
		t.Fatalf("yanıt vermeyen sunucu %v beklendi", gecen)
	}
}
