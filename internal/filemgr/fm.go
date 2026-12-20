package filemgr

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	libp2pnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"

	"github.com/lucian95511/and/internal/dosya"
	"github.com/lucian95511/and/internal/guvenli"
	"github.com/lucian95511/and/internal/moderation"
	"github.com/lucian95511/and/internal/network"
	"github.com/lucian95511/and/pluginapi"
)

// Protocol /and/file/2.0.0 — chunked transfer with resume.
//
// Message flow:
//
//	Sender                   Receiver
//	  INIT  ──────────────►
//	        ◄──────────────  RESUME (nextChunk=0 or N)
//	  CHUNK ──────────────►
//	        ◄──────────────  ACK
//	  CHUNK ──────────────►  (repeats; receiver writes each chunk to disk)
//	        ◄──────────────  ACK
//	  DONE  ──────────────►  (receiver renames .part → final file)
//
// On reconnect, receiver loads its state file and sends RESUME with the
// next missing chunk; sender seeks to that offset and continues.
//
// Peak memory = one chunk buffer (512 KB) regardless of file size.

const (
	chunkBytes     = 512 * 1024       // 512 KB per chunk — low memory, fine-grained resume
	chunkTimeout   = 60 * time.Second // per-operation deadline; extended before each read/write
	pipelineWindow = 4                // 4 × 512 KB = 2 MB in flight for high-latency/relay links
	stateSaveEvery = 2 * time.Second  // throttle .state atomic rewrites during active transfer

	msgINIT   uint8 = 0x01
	msgRESUME uint8 = 0x02
	msgCHUNK  uint8 = 0x03
	msgACK    uint8 = 0x04
	msgDONE   uint8 = 0x05
)

type Broker struct {
	node             *network.Node
	saveDir          string
	rateKBPS         uint64 // 0 = unlimited; set via AND_FILE_RATE_KBPS
	mu               sync.Mutex
	subs             []chan pluginapi.FileMsg
	consentSubs      []chan pluginapi.FileConsentReq
	consentObservers []chan pluginapi.FileConsentReq
	consentPend      map[string]chan bool // transferID → response channel
	pendingFiles     []pluginapi.FileMsg
	lastFileSub      time.Time
	lastConsentSub   time.Time
	mod              atomic.Pointer[moderation.Moderator]
}

// SetModerator bağlar (veya nil ile çözer) bir *moderation.Moderator'ı bu
// Broker'a — bağlıysa handleStream, banlı bir peer'dan gelen dosya
// transferi isteklerini bağlantı gater'ından (InterceptSecured) bağımsız
// olarak da reddeder (bkz. dmmgr.Broker.SetModerator'ın aynı gerekçeli doc
// yorumu) — üstelik kullanıcıya hiç onay isteği göstermeden, ban öncesi
// kurulmuş bir bağlantı üzerinden bile. Ayarlanmazsa davranış eskisiyle
// aynıdır.
func (b *Broker) SetModerator(mod *moderation.Moderator) {
	b.mod.Store(mod)
}

func (b *Broker) authorBanned(pid peer.ID) bool {
	mod := b.mod.Load()
	return mod != nil && mod.IsBanned(pid)
}

// recvState persists receive progress across reconnects.
type recvState struct {
	TransferID  string `json:"transfer_id"`
	Filename    string `json:"filename"`
	TotalSize   int64  `json:"total_size"`
	ChunkSize   uint32 `json:"chunk_size"`
	TotalChunks uint32 `json:"total_chunks"`
	NextChunk   uint32 `json:"next_chunk"`
	PartPath    string `json:"part_path"`
	SenderName  string `json:"sender_name"`
	ReceivedAt  int64  `json:"received_at_nano"`
}

func New(node *network.Node, saveDir string) *Broker {
	var rate uint64
	if s := os.Getenv("AND_FILE_RATE_KBPS"); s != "" {
		if v, err := strconv.ParseUint(s, 10, 64); err == nil && v > 0 {
			rate = v
		}
	}
	b := &Broker{node: node, saveDir: saveDir, rateKBPS: rate, consentPend: make(map[string]chan bool)}
	node.Host.SetStreamHandler(pluginapi.FileProtocol, b.handleStream)
	return b
}

func (b *Broker) Subscribe() chan pluginapi.FileMsg {
	ch := make(chan pluginapi.FileMsg, 32)
	b.mu.Lock()
	b.lastFileSub = time.Now()
	b.subs = append(b.subs, ch)
	if len(b.pendingFiles) > 0 {
		for _, msg := range b.pendingFiles {
			select {
			case ch <- msg:
			default:
			}
		}
		b.pendingFiles = nil
	}
	b.mu.Unlock()
	return ch
}

func (b *Broker) Unsubscribe(ch chan pluginapi.FileMsg) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastFileSub = time.Now()
	for i, c := range b.subs {
		if c == ch {
			b.subs = append(b.subs[:i], b.subs[i+1:]...)
			close(ch)
			return
		}
	}
}

func (b *Broker) deliver(msg pluginapi.FileMsg) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.subs) == 0 {
		if !b.lastFileSub.IsZero() && time.Since(b.lastFileSub) < 15*time.Second {
			if len(b.pendingFiles) >= 32 {
				copy(b.pendingFiles, b.pendingFiles[1:])
				b.pendingFiles = b.pendingFiles[:31]
			}
			b.pendingFiles = append(b.pendingFiles, msg)
		}
		return
	}
	for _, ch := range b.subs {
		select {
		case ch <- msg:
		default:
		}
	}
}

func (b *Broker) SubscribeConsent() chan pluginapi.FileConsentReq {
	ch := make(chan pluginapi.FileConsentReq, 4)
	b.mu.Lock()
	b.lastConsentSub = time.Now()
	b.consentSubs = append(b.consentSubs, ch)
	b.mu.Unlock()
	return ch
}

func (b *Broker) UnsubscribeConsent(ch chan pluginapi.FileConsentReq) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastConsentSub = time.Now()
	for i, c := range b.consentSubs {
		if c == ch {
			b.consentSubs = append(b.consentSubs[:i], b.consentSubs[i+1:]...)
			close(ch)
			return
		}
	}
}

// SubscribeConsentObserver, gelen dosya onay isteklerini yalnızca bildirim
// amaçlı izler; onay verebilecek etkin bir eklenti olarak sayılmaz.
func (b *Broker) SubscribeConsentObserver() chan pluginapi.FileConsentReq {
	ch := make(chan pluginapi.FileConsentReq, 4)
	b.mu.Lock()
	b.consentObservers = append(b.consentObservers, ch)
	b.mu.Unlock()
	return ch
}

func (b *Broker) UnsubscribeConsentObserver(ch chan pluginapi.FileConsentReq) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i, c := range b.consentObservers {
		if c == ch {
			b.consentObservers = append(b.consentObservers[:i], b.consentObservers[i+1:]...)
			close(ch)
			return
		}
	}
}

func (b *Broker) RespondConsent(transferID string, accept bool) {
	b.mu.Lock()
	ch, ok := b.consentPend[transferID]
	if ok {
		delete(b.consentPend, transferID)
	}
	b.mu.Unlock()
	if ok {
		select {
		case ch <- accept:
		default:
		}
	}
}

func (b *Broker) deliverConsent(req pluginapi.FileConsentReq) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.consentSubs {
		select {
		case ch <- req:
		default:
		}
	}
	for _, ch := range b.consentObservers {
		select {
		case ch <- req:
		default:
		}
	}
}

// SendFile streams localPath to peerIDStr in 512 KB chunks.
// Each chunk is confirmed with an ACK before the next is sent — this
// prevents overwhelming slow receivers and limits memory to one chunk.
// If the transfer was interrupted, the receiver reports how many chunks
// it already has and the sender resumes from that offset automatically.
func (b *Broker) SendFile(ctx context.Context, peerIDStr, senderName, localPath string) error {
	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("dosya açılamadı: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("dosya bilgisi alınamadı: %w", err)
	}
	size := info.Size()
	if size == 0 {
		return fmt.Errorf("dosya boş")
	}
	if size > int64(pluginapi.MaxFileBytes) {
		return fmt.Errorf("dosya çok büyük: %.1f GB (limit %.0f GB)",
			float64(size)/float64(1<<30), float64(pluginapi.MaxFileBytes)/float64(1<<30))
	}

	pid, err := peer.Decode(peerIDStr)
	if err != nil {
		return fmt.Errorf("geçersiz peer ID: %w", err)
	}

	filename := filepath.Base(localPath)
	tid := makeTransferID(senderName, filename, size)
	totalChunks := uint32((size + int64(chunkBytes) - 1) / int64(chunkBytes))

	stream, nextChunk, err := b.aktarimiBaslat(ctx, pid, tid, filename, size, totalChunks)
	if err != nil {
		return err
	}
	defer stream.Close()
	if nextChunk >= totalChunks {
		return nil // karşı tarafda dosya zaten tam
	}

	if nextChunk > 0 {
		if _, err := f.Seek(int64(nextChunk)*int64(chunkBytes), io.SeekStart); err != nil {
			return fmt.Errorf("dosya konumu ayarlanamadı: %w", err)
		}
	}

	// ── CHUNKs ────────────────────────────────────────────────────────────
	// Frame buffer holds the 9-byte CHUNK header + payload so each chunk is
	// read and written in a single allocation-free syscall pair.
	frame := make([]byte, 9+chunkBytes)
	frame[0] = msgCHUNK
	writeChunkFrame := func(i uint32, n int) error {
		binary.BigEndian.PutUint32(frame[1:5], i)
		binary.BigEndian.PutUint32(frame[5:9], uint32(n))
		touchWrite(stream)
		_, err := stream.Write(frame[:9+n])
		return err
	}

	if b.rateKBPS == 0 && totalChunks-nextChunk > 1 {
		sem := make(chan struct{}, pipelineWindow)
		ackErr := make(chan error, 1)
		go func() {
			for expected := nextChunk; expected < totalChunks; expected++ {
				touchRead(stream)
				acked, err := readACK(stream)
				if err != nil {
					ackErr <- fmt.Errorf("ACK okunamadı (parça %d): %w", expected, err)
					return
				}
				if acked != expected {
					ackErr <- fmt.Errorf("yanlış ACK: beklenen %d, alınan %d", expected, acked)
					return
				}
				<-sem
			}
			ackErr <- nil
		}()

		for i := nextChunk; i < totalChunks; i++ {
			n, err := io.ReadFull(f, frame[9:9+chunkBytes])
			if err != nil && err != io.ErrUnexpectedEOF {
				_ = stream.Reset()
				<-ackErr
				return fmt.Errorf("dosya okunamadı (parça %d): %w", i, err)
			}
			select {
			case sem <- struct{}{}:
			case err := <-ackErr:
				return err
			case <-ctx.Done():
				_ = stream.Reset()
				<-ackErr
				return ctx.Err()
			}
			if err := writeChunkFrame(i, n); err != nil {
				_ = stream.Reset()
				<-ackErr
				return fmt.Errorf("CHUNK yazılamadı (parça %d): %w", i, err)
			}
		}
		if err := <-ackErr; err != nil {
			return err
		}
	} else {
		for i := nextChunk; i < totalChunks; i++ {
			chunkStart := time.Now()

			n, err := io.ReadFull(f, frame[9:9+chunkBytes])
			if err != nil && err != io.ErrUnexpectedEOF {
				return fmt.Errorf("dosya okunamadı (parça %d): %w", i, err)
			}

			if err := writeChunkFrame(i, n); err != nil {
				return fmt.Errorf("CHUNK yazılamadı (parça %d): %w", i, err)
			}

			touchRead(stream)
			acked, err := readACK(stream)
			if err != nil {
				return fmt.Errorf("ACK okunamadı (parça %d): %w", i, err)
			}
			if acked != i {
				return fmt.Errorf("yanlış ACK: beklenen %d, alınan %d", i, acked)
			}

			b.throttle(stream, n, chunkStart)
		}
	}

	// ── DONE ──────────────────────────────────────────────────────────────
	touchWrite(stream)
	return writeDONE(stream)
}

// aktarimiBaslat, pid'le bir aktarım akışı açar, INIT yazar ve RESUME'u
// okur; akışı ve alıcının istediği ilk parçayı döndürür.
//
// Aynı hesap birden çok cihazda açık olabilir (Peer ID kimlik anahtarından
// türer): pid'e birden çok doğrudan bağlantı varsa dosyayı kabul eden ilk
// cihaz seçilir. Onayı gösterecek eklentisi olmayan (ör. DeltaX'siz bir
// telefon) ya da aktarımı reddeden cihaz akışı RESUME göndermeden kapatır;
// o zaman sıradaki bağlantı denenir. Eskiden libp2p'nin seçtiği tek
// bağlantı reddeden cihaza gidince aktarım hiç ulaşmıyordu.
func (b *Broker) aktarimiBaslat(ctx context.Context, pid peer.ID, tid, filename string, size int64, totalChunks uint32) (libp2pnet.Stream, uint32, error) {
	baslat := func(s libp2pnet.Stream) (uint32, error) {
		// ── INIT ──────────────────────────────────────────────────────────
		touch(s)
		if err := writeINIT(s, tid, filename, size, chunkBytes, totalChunks, time.Now().UTC()); err != nil {
			return 0, fmt.Errorf("INIT yazılamadı: %w", err)
		}
		// ── RESUME ────────────────────────────────────────────────────────
		touch(s)
		next, err := readRESUME(s)
		if err != nil {
			return 0, fmt.Errorf("RESUME okunamadı: %w", err)
		}
		return next, nil
	}

	// Önce doğrudan bağlantılar denenir; yoksa ya da hepsi başarısız olursa
	// röle (circuit relay) üzerinden aktarım denenir.
	if baglantilar := b.node.AcikBaglantilar(pid, false); len(baglantilar) > 0 {
		var sonHata error
		for _, c := range baglantilar {
			s, err := network.BaglantidanAkisAc(ctx, c, protocol.ID(pluginapi.FileProtocol))
			if err != nil {
				sonHata = err
				continue
			}
			next, err := baslat(s)
			if err == nil {
				return s, next, nil
			}
			_ = s.Reset()
			sonHata = err
			if ctx.Err() != nil {
				return nil, 0, sonHata
			}
		}
		// Doğrudan denemeler başarısız olduysa röle (limited) bağlantıyı da dene.
		_ = sonHata
	}

	b.node.AdresleriHatirla(pid)
	var stream libp2pnet.Stream
	var err error
	for attempt := range 2 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, 0, ctx.Err()
			case <-time.After(1 * time.Second):
			}
		}
		stream, err = b.node.Host.NewStream(libp2pnet.WithAllowLimitedConn(ctx, "file-transfer"), pid, pluginapi.FileProtocol)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, 0, fmt.Errorf("peer'a bağlanılamadı: %w", err)
	}
	next, err := baslat(stream)
	if err != nil {
		_ = stream.Reset()
		return nil, 0, err
	}
	return stream, next, nil
}

func (b *Broker) handleStream(s libp2pnet.Stream) {
	defer s.Close()
	// Eşin gönderdiği veri işleyicide bir hatayı tetiklerse yalnızca bu akış
	// kapanır; düğüm çökmez (bkz. guvenli).
	defer guvenli.Kurtar("dosya akışı", func() { _ = s.Reset() })

	if b.authorBanned(s.Conn().RemotePeer()) {
		return
	}

	// ── INIT ──────────────────────────────────────────────────────────────
	touch(s)
	tid, filename, totalSize, cs, totalChunks, at, err := readINIT(s)
	if err != nil {
		return
	}
	// Gönderenin bildirdiği her şey doğrulanır (bkz. guvenlik.go): ad hem onay
	// penceresinde hem diskte güvenli hale getirilir; tutarsız bir parça
	// düzeni, onaylanan boyutun ötesine yazmanın yolu olurdu.
	name := safeFilename(filename)
	if !validChunkLayout(totalSize, cs, totalChunks) {
		return
	}
	senderName := s.Conn().RemotePeer().String()

	if err := os.MkdirAll(b.saveDir, 0o700); err != nil {
		return
	}

	// Reject the transfer if the disk cannot fit the file plus a 512 MB safety buffer.
	// freeBytesAt failure (e.g. unsupported FS) is ignored — we proceed optimistically.
	const diskBuffer = 512 * 1024 * 1024
	if free, err := freeBytesAt(b.saveDir); err == nil {
		if free < uint64(totalSize)+diskBuffer {
			return
		}
	}

	// ── Kullanıcı onayı ──────────────────────────────────────────────────────
	// Onay isteği gönderilir ve yanıt beklenir (30 sn). Onayı gösterecek
	// hiçbir eklenti dinlemiyorsa (hasSubs=false) dosya ASLA sessizce kabul
	// edilmez — kimse onaylayamayacağı için transfer reddedilir; "dinleyen
	// yoksa otomatik kabul" davranışı onaysız yazmaya izin veren bir güvenlik
	// açığıydı.
	b.mu.Lock()
	hasSubs := len(b.consentSubs) > 0
	yakinDinleyici := !b.lastConsentSub.IsZero() && time.Since(b.lastConsentSub) < 15*time.Second
	b.mu.Unlock()
	if !hasSubs && yakinDinleyici {
		// Uzun yoklama (long-poll) istekleri arasındaki kısa boşlukta gelen
		// aktarımı kaçırmamak için en fazla 2 saniye yeni dinleyiciyi bekle.
		son := time.Now().Add(2 * time.Second)
		for time.Now().Before(son) {
			time.Sleep(25 * time.Millisecond)
			b.mu.Lock()
			hasSubs = len(b.consentSubs) > 0
			b.mu.Unlock()
			if hasSubs {
				break
			}
		}
	}
	if !hasSubs {
		return
	}
	ch := make(chan bool, 1)
	b.mu.Lock()
	b.consentPend[tid] = ch
	b.mu.Unlock()

	b.deliverConsent(pluginapi.FileConsentReq{
		TransferID: tid,
		SenderID:   senderName,
		Filename:   name,
		Size:       totalSize,
	})

	accepted := false
	select {
	case accepted = <-ch:
	case <-time.After(30 * time.Second):
	}
	if !accepted {
		b.mu.Lock()
		delete(b.consentPend, tid)
		b.mu.Unlock()
		return
	}

	state, err := b.loadOrCreateState(tid, name, senderName, totalSize, cs, totalChunks, at)
	if err != nil {
		return
	}

	// ── RESUME ────────────────────────────────────────────────────────────
	touch(s)
	if err := writeRESUME(s, state.NextChunk); err != nil {
		return
	}

	// ── Receive chunks ────────────────────────────────────────────────────
	partFile, err := os.OpenFile(state.PartPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return
	}

	finalPath, complete := b.receiveChunks(s, state, partFile)
	partFile.Close()

	if !complete {
		return // bağlantı kesildi; state + .part dosyası kaldı, sonraki bağlantıda devam eder
	}

	// ── Finalize ──────────────────────────────────────────────────────────
	if err := os.Rename(state.PartPath, finalPath); err != nil {
		return
	}
	b.deleteState(state.TransferID)
	b.deliver(pluginapi.FileMsg{
		From:       state.SenderName,
		Filename:   name,
		Size:       totalSize,
		SavePath:   finalPath,
		ReceivedAt: time.Unix(0, state.ReceivedAt).UTC(),
	})
}

// receiveChunks handles the CHUNK/ACK loop until DONE.
// Returns (finalPath, true) on success, ("", false) on interrupted transfer.
func (b *Broker) receiveChunks(s libp2pnet.Stream, state *recvState, f *os.File) (string, bool) {
	cs := state.ChunkSize
	buf := make([]byte, chunkBytes)
	lastSave := time.Now()
	dirty := false
	defer func() {
		if dirty {
			b.saveState(state)
		}
	}()
	for {
		touchRead(s)
		mtype, err := readByte(s)
		if err != nil {
			return "", false
		}

		switch mtype {
		case msgDONE:
			// Gönderen "bitti" dese de dosya ancak bütün parçalar geldiyse ve
			// boyutu onaylanan boyuta eşitse tamamlanmış sayılır.
			if state.NextChunk != state.TotalChunks {
				return "", false
			}
			if info, err := f.Stat(); err != nil || info.Size() != state.TotalSize {
				return "", false
			}
			dirty = false
			return b.uniquePath(state.Filename), true

		case msgCHUNK:
			idx, data, err := readCHUNKBodyInto(s, buf)
			if err != nil || idx != state.NextChunk || !chunkFits(state, idx, uint32(len(data))) {
				return "", false
			}

			offset := int64(idx) * int64(cs)
			if _, err := f.WriteAt(data, offset); err != nil {
				return "", false
			}

			state.NextChunk = idx + 1
			dirty = true
			if time.Since(lastSave) >= stateSaveEvery {
				b.saveState(state)
				lastSave = time.Now()
				dirty = false
			}

			touchWrite(s)
			if err := writeACK(s, idx); err != nil {
				return "", false
			}

		default:
			return "", false
		}
	}
}

// ── State management ──────────────────────────────────────────────────────────

func (b *Broker) statePath(tid string) string {
	return filepath.Join(b.saveDir, tid+".state")
}

func (b *Broker) loadOrCreateState(tid, filename, senderName string, totalSize int64, cs, totalChunks uint32, at time.Time) (*recvState, error) {
	path := b.statePath(tid)
	if raw, err := os.ReadFile(path); err == nil {
		var st recvState
		// Yalnızca AYNI gönderenin AYNI aktarımı kaldığı yerden sürdürülür
		// (bkz. recvState.matches).
		if json.Unmarshal(raw, &st) == nil && st.NextChunk > 0 && st.NextChunk <= st.TotalChunks &&
			st.matches(filename, senderName, totalSize, cs, totalChunks) {
			// Validate: .part dosyası en az yazılmış kadar büyük olmalı
			if info, err := os.Stat(st.PartPath); err == nil {
				expected := int64(st.NextChunk) * int64(st.ChunkSize)
				if info.Size() >= expected {
					return &st, nil // geçerli devam noktası
				}
			}
			// Tutarsız durum — sıfırdan başla
			_ = os.Remove(st.PartPath)
		}
	}

	st := &recvState{
		TransferID:  tid,
		Filename:    filename,
		TotalSize:   totalSize,
		ChunkSize:   cs,
		TotalChunks: totalChunks,
		NextChunk:   0,
		PartPath:    filepath.Join(b.saveDir, tid+".part"),
		SenderName:  senderName,
		ReceivedAt:  at.UnixNano(),
	}
	// Sıfırdan başlanıyor: aynı kimlikle kalmış eski (başka bir aktarıma ait
	// olabilecek) bir .part dosyası silinir — üzerine yazılsaydı, eski dosya
	// daha uzunsa sonunda artık baytlar kalırdı.
	_ = os.Remove(st.PartPath)
	b.saveState(st)
	return st, nil
}

func (b *Broker) saveState(st *recvState) {
	raw, _ := json.Marshal(st)
	_ = dosya.HizliAtomikYaz(b.statePath(st.TransferID), raw, 0o600)
}

func (b *Broker) deleteState(tid string) {
	_ = os.Remove(b.statePath(tid))
}

func (b *Broker) uniquePath(filename string) string {
	dest := filepath.Join(b.saveDir, filename)
	if _, err := os.Stat(dest); os.IsNotExist(err) {
		return dest
	}
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	for i := 1; i < 1000; i++ {
		candidate := filepath.Join(b.saveDir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return filepath.Join(b.saveDir, fmt.Sprintf("%s_%d%s", base, time.Now().UnixNano(), ext))
}

// ── Protocol helpers ──────────────────────────────────────────────────────────

// touch extends the per-operation deadline; called before each send or receive
// so a slow connection never triggers a false timeout between chunks.
func touch(s libp2pnet.Stream) {
	s.SetDeadline(time.Now().Add(chunkTimeout)) //nolint:errcheck
}

func touchRead(s libp2pnet.Stream) {
	s.SetReadDeadline(time.Now().Add(chunkTimeout)) //nolint:errcheck
}

func touchWrite(s libp2pnet.Stream) {
	s.SetWriteDeadline(time.Now().Add(chunkTimeout)) //nolint:errcheck
}

// throttle sleeps after a chunk so the transfer stays within rateKBPS.
// Sleep is capped at 55 s so the receiver's 60 s deadline is never exceeded;
// touch is called after the sleep to extend the deadline for the next chunk.
func (b *Broker) throttle(s libp2pnet.Stream, n int, chunkStart time.Time) {
	if b.rateKBPS == 0 {
		return
	}
	expected := time.Duration(float64(n) / float64(b.rateKBPS*1024) * float64(time.Second))
	if sleep := expected - time.Since(chunkStart); sleep > 0 {
		if sleep > 55*time.Second {
			sleep = 55 * time.Second
		}
		time.Sleep(sleep)
		touch(s)
	}
}

// makeTransferID produces a deterministic 32-char hex ID from sender+filename+size.
// The same file sent by the same sender always gets the same ID, which lets
// the receiver automatically resume without out-of-band coordination.
func makeTransferID(senderName, filename string, size int64) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d", senderName, filename, size)))
	return hex.EncodeToString(h[:16])
}

func readByte(r io.Reader) (uint8, error) {
	var b [1]byte
	_, err := io.ReadFull(r, b[:])
	return b[0], err
}

// Wire layout — INIT:
// [1 msgINIT] [16 tidBytes] [2 nameLen] [N name] [8 totalSize] [4 chunkSize] [4 totalChunks] [8 unixNano]
func writeINIT(w io.Writer, tid, filename string, totalSize int64, cs, totalChunks uint32, at time.Time) error {
	tidB, _ := hex.DecodeString(tid) // always 16 bytes
	nameB := []byte(filename)
	if len(nameB) > 512 {
		return fmt.Errorf("dosya adı çok uzun (max 512 bayt)")
	}
	var buf bytes.Buffer
	buf.WriteByte(msgINIT)
	buf.Write(tidB)
	binary.Write(&buf, binary.BigEndian, uint16(len(nameB))) //nolint:errcheck
	buf.Write(nameB)
	binary.Write(&buf, binary.BigEndian, totalSize)     //nolint:errcheck
	binary.Write(&buf, binary.BigEndian, cs)            //nolint:errcheck
	binary.Write(&buf, binary.BigEndian, totalChunks)   //nolint:errcheck
	binary.Write(&buf, binary.BigEndian, at.UnixNano()) //nolint:errcheck
	_, err := w.Write(buf.Bytes())
	return err
}

func readINIT(r io.Reader) (tid, filename string, totalSize int64, cs, totalChunks uint32, at time.Time, err error) {
	var mtype [1]byte
	if _, err = io.ReadFull(r, mtype[:]); err != nil {
		return
	}
	if mtype[0] != msgINIT {
		err = fmt.Errorf("INIT beklendi, tip=%d alındı", mtype[0])
		return
	}

	tidB := make([]byte, 16)
	if _, err = io.ReadFull(r, tidB); err != nil {
		return
	}
	tid = hex.EncodeToString(tidB)

	var nameLen uint16
	if err = binary.Read(r, binary.BigEndian, &nameLen); err != nil {
		return
	}
	if nameLen > 512 {
		err = fmt.Errorf("dosya adı çok uzun")
		return
	}
	nameB := make([]byte, nameLen)
	if _, err = io.ReadFull(r, nameB); err != nil {
		return
	}
	filename = string(nameB)

	if err = binary.Read(r, binary.BigEndian, &totalSize); err != nil {
		return
	}
	if totalSize <= 0 || totalSize > int64(pluginapi.MaxFileBytes) {
		err = fmt.Errorf("geçersiz dosya boyutu: %d", totalSize)
		return
	}
	if err = binary.Read(r, binary.BigEndian, &cs); err != nil {
		return
	}
	if err = binary.Read(r, binary.BigEndian, &totalChunks); err != nil {
		return
	}
	var tsNano int64
	if err = binary.Read(r, binary.BigEndian, &tsNano); err != nil {
		return
	}
	at = time.Unix(0, tsNano).UTC()
	return
}

// Wire layout — RESUME: [1 msgRESUME] [4 nextChunk]
func writeRESUME(w io.Writer, nextChunk uint32) error {
	var buf bytes.Buffer
	buf.WriteByte(msgRESUME)
	binary.Write(&buf, binary.BigEndian, nextChunk) //nolint:errcheck
	_, err := w.Write(buf.Bytes())
	return err
}

func readRESUME(r io.Reader) (uint32, error) {
	mtype, err := readByte(r)
	if err != nil {
		return 0, err
	}
	if mtype != msgRESUME {
		return 0, fmt.Errorf("RESUME beklendi, tip=%d alındı", mtype)
	}
	var next uint32
	if err := binary.Read(r, binary.BigEndian, &next); err != nil {
		return 0, err
	}
	return next, nil
}

// Wire layout — CHUNK: [1 msgCHUNK] [4 idx] [4 dataLen] [N data]
func writeCHUNK(w io.Writer, idx uint32, data []byte) error {
	var buf bytes.Buffer
	buf.WriteByte(msgCHUNK)
	binary.Write(&buf, binary.BigEndian, idx)               //nolint:errcheck
	binary.Write(&buf, binary.BigEndian, uint32(len(data))) //nolint:errcheck
	buf.Write(data)
	_, err := w.Write(buf.Bytes())
	return err
}

func readCHUNKBody(r io.Reader) (idx uint32, data []byte, err error) {
	return readCHUNKBodyInto(r, nil)
}

func readCHUNKBodyInto(r io.Reader, buf []byte) (idx uint32, data []byte, err error) {
	if err = binary.Read(r, binary.BigEndian, &idx); err != nil {
		return
	}
	var dataLen uint32
	if err = binary.Read(r, binary.BigEndian, &dataLen); err != nil {
		return
	}
	if dataLen > uint32(chunkBytes)*2 {
		err = fmt.Errorf("parça çok büyük: %d bayt", dataLen)
		return
	}
	if int(dataLen) <= len(buf) {
		data = buf[:dataLen]
	} else {
		data = make([]byte, dataLen)
	}
	_, err = io.ReadFull(r, data)
	return
}

// Wire layout — ACK: [1 msgACK] [4 idx]
func writeACK(w io.Writer, idx uint32) error {
	var buf bytes.Buffer
	buf.WriteByte(msgACK)
	binary.Write(&buf, binary.BigEndian, idx) //nolint:errcheck
	_, err := w.Write(buf.Bytes())
	return err
}

func readACK(r io.Reader) (uint32, error) {
	mtype, err := readByte(r)
	if err != nil {
		return 0, err
	}
	if mtype != msgACK {
		return 0, fmt.Errorf("ACK beklendi, tip=%d alındı", mtype)
	}
	var idx uint32
	if err := binary.Read(r, binary.BigEndian, &idx); err != nil {
		return 0, err
	}
	return idx, nil
}

// Wire layout — DONE: [1 msgDONE]
func writeDONE(w io.Writer) error {
	_, err := w.Write([]byte{msgDONE})
	return err
}
