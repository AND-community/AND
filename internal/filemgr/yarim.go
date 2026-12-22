package filemgr

// yarim.go — tamamlanmamış aktarımların diskteki hali. Parçalar ve devam
// kayıtları, alınan dosyaların durduğu dizinde değil altındaki .yarim
// dizinindedir: alınan dosyanın adını gönderen seçer ve "<kimlik>.state"
// adlı bir dosya devam kaydı sanılabilirdi.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/lucian95511/and/internal/dosya"
)

// yarimOmru, sürdürülmeyen bir yarım aktarımın diskte kalma süresidir.
const yarimOmru = 14 * 24 * time.Hour

var reYarimAd = regexp.MustCompile(`^[0-9a-f]{32}\.(part|state)`)

// recvState persists receive progress across reconnects.
type recvState struct {
	TransferID  string `json:"transfer_id"`
	Filename    string `json:"filename"`
	TotalSize   int64  `json:"total_size"`
	ChunkSize   uint32 `json:"chunk_size"`
	TotalChunks uint32 `json:"total_chunks"`
	NextChunk   uint32 `json:"next_chunk"`
	SenderName  string `json:"sender_name"`
	ReceivedAt  int64  `json:"received_at_nano"`
}

func (b *Broker) yarimDizini() string { return filepath.Join(b.saveDir, ".yarim") }

func (b *Broker) statePath(kimlik string) string {
	return filepath.Join(b.yarimDizini(), kimlik+".state")
}

// partPath her zaman kimlikten hesaplanır; diskteki kayıttan okunan bir yola
// yazılmaz.
func (b *Broker) partPath(kimlik string) string {
	return filepath.Join(b.yarimDizini(), kimlik+".part")
}

// kayitliDurum, diskteki kaydın aranan aktarımı sürdürüp sürdüremeyeceğidir;
// sürdüremiyorsa nil.
func (b *Broker) kayitliDurum(kimlik, filename, senderName string, totalSize int64, cs, totalChunks uint32) *recvState {
	raw, err := os.ReadFile(b.statePath(kimlik))
	if err != nil {
		return nil
	}
	var st recvState
	if json.Unmarshal(raw, &st) != nil || st.NextChunk == 0 || st.NextChunk > st.TotalChunks ||
		!st.matches(filename, senderName, totalSize, cs, totalChunks) {
		return nil
	}
	// .part dosyası en az yazılmış kadar büyük olmalı.
	info, err := os.Stat(b.partPath(kimlik))
	if err != nil || info.Size() < min(int64(st.NextChunk)*int64(st.ChunkSize), st.TotalSize) {
		return nil
	}
	st.TransferID = kimlik
	return &st
}

func (b *Broker) loadOrCreateState(kimlik, filename, senderName string, totalSize int64, cs, totalChunks uint32, at time.Time) (*recvState, error) {
	if st := b.kayitliDurum(kimlik, filename, senderName, totalSize, cs, totalChunks); st != nil {
		// Bütün parçalar gelmiş ama "bitti" gelmeden bağlantı kopmuşsa son
		// parça yeniden istenir. Eski gönderenler (v1.3.9'a kadar) istenecek
		// parça kalmadığını görünce "bitti" demeden çıkıyor, dosya hiç
		// tamamlanmıyordu.
		st.NextChunk = min(st.NextChunk, st.TotalChunks-1)
		return st, nil
	}
	if err := os.MkdirAll(b.yarimDizini(), 0o700); err != nil {
		return nil, err
	}
	st := &recvState{
		TransferID:  kimlik,
		Filename:    filename,
		TotalSize:   totalSize,
		ChunkSize:   cs,
		TotalChunks: totalChunks,
		SenderName:  senderName,
		ReceivedAt:  at.UnixNano(),
	}
	// Sıfırdan başlanıyor: eski parça dosyası daha uzunsa üzerine yazmak
	// sonunda artık baytlar bırakırdı.
	if err := os.Remove(b.partPath(kimlik)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	b.saveState(st)
	return st, nil
}

func (b *Broker) saveState(st *recvState) {
	raw, _ := json.Marshal(st)
	_ = dosya.HizliAtomikYaz(b.statePath(st.TransferID), raw, 0o600)
}

// ilerlemeyiKaydet, devam noktasını ancak o noktaya kadarki veri diske
// işlendikten sonra yazar. Tersi olsaydı elektrik kesintisinden sonra kayıt
// "bu parçalar tamam" derken dosyada sıfırlar durabilir, aktarım bozuk bir
// dosyayla tamamlanırdı.
func (b *Broker) ilerlemeyiKaydet(st *recvState, f *os.File) error {
	if err := f.Sync(); err != nil {
		return err
	}
	b.saveState(st)
	return nil
}

func (b *Broker) deleteState(kimlik string) {
	_ = os.Remove(b.statePath(kimlik))
}

// tamamla, parça dosyasını son yerine taşır ve yolunu döndürür.
func (b *Broker) tamamla(st *recvState) (string, error) {
	hedef, err := b.uniquePath(st.Filename)
	if err != nil {
		return "", err
	}
	if err := dosya.Tasi(b.partPath(st.TransferID), hedef); err != nil {
		_ = os.Remove(hedef) // uniquePath'in ayırdığı boş dosya
		return "", err
	}
	b.deleteState(st.TransferID)
	return hedef, nil
}

// uniquePath, filename için kayıt dizininde boş bir ad ayırır: dosyayı boş
// olarak oluşturur, böylece aynı anda biten aynı adlı iki aktarım birbirinin
// üzerine yazamaz.
func (b *Broker) uniquePath(filename string) (string, error) {
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	for i := range 1001 {
		ad := filename
		switch {
		case i == 1000:
			ad = fmt.Sprintf("%s_%d%s", base, time.Now().UnixNano(), ext)
		case i > 0:
			ad = fmt.Sprintf("%s_%d%s", base, i, ext)
		}
		yol := filepath.Join(b.saveDir, ad)
		f, err := os.OpenFile(yol, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			return yol, f.Close()
		}
		if _, serr := os.Lstat(yol); serr != nil {
			return "", err // ad dolu değil: dizine yazılamıyor
		}
	}
	return "", fs.ErrExist
}

// eskiYarimlariSil, yarimOmru'ndan uzun süredir dokunulmamış yarım
// aktarımları siler; yoksa hiç sürdürülmeyen büyük bir aktarım diski sonsuza
// dek kaplardı. Açılışta, aktarım başlamadan çağrılır.
func (b *Broker) eskiYarimlariSil(simdi time.Time) {
	eski := func(yol string) bool {
		info, err := os.Lstat(yol)
		return err == nil && info.Mode().IsRegular() && simdi.Sub(info.ModTime()) > yarimOmru
	}
	girdiler, _ := os.ReadDir(b.yarimDizini())
	for _, g := range girdiler {
		if yol := filepath.Join(b.yarimDizini(), g.Name()); reYarimAd.MatchString(g.Name()) && eski(yol) {
			_ = os.Remove(yol)
		}
	}
	// v1.3.9'a kadar yarım aktarımlar kayıt dizinindeydi. Orada kullanıcının
	// dosyaları da durduğundan yalnızca gerçekten devam kaydı olan silinir.
	girdiler, _ = os.ReadDir(b.saveDir)
	for _, g := range girdiler {
		kimlik, ok := strings.CutSuffix(g.Name(), ".state")
		yol := filepath.Join(b.saveDir, g.Name())
		if !ok || !reYarimAd.MatchString(g.Name()) || !eski(yol) {
			continue
		}
		raw, err := os.ReadFile(yol)
		var st recvState
		if err != nil || json.Unmarshal(raw, &st) != nil || st.TransferID != kimlik {
			continue
		}
		_ = os.Remove(yol)
		if p := filepath.Join(b.saveDir, kimlik+".part"); eski(p) {
			_ = os.Remove(p)
		}
	}
}
