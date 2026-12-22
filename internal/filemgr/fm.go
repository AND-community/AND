package filemgr

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	libp2pnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/libp2p/go-libp2p/p2p/protocol/circuitv2/client"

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
//	  DONE  ──────────────►  (receiver syncs, then moves .part → final file)
//	        ◄──────────────  stream closed (saved) or reset (not saved)
//
// On reconnect, receiver loads its state file and sends RESUME with the
// next missing chunk; sender seeks to that offset and continues.
//
// The receiver answers a declined transfer by closing the stream instead of
// sending RESUME.

const (
	chunkBytes     = 512 * 1024       // 512 KB per chunk — low memory, fine-grained resume
	chunkTimeout   = 60 * time.Second // per-operation deadline; extended before each read/write
	pipelineWindow = 4                // 4 × 512 KB = 2 MB in flight for high-latency/relay links
	stateSaveEvery = 2 * time.Second  // throttle fsync + .state rewrites during active transfer

	// doneTimeout, gönderenin "bitti"den sonra alıcının dosyayı diske işleyip
	// akışı kapatmasını beklediği süredir; büyük bir dosyanın fsync'i yavaş
	// bir diskte parça süresinden uzun sürebilir.
	doneTimeout = 3 * time.Minute
	// dogrudanSuresi, dosya röleye sığmadığında alıcıya doğrudan bağlanma
	// denemesinin en uzun süresidir.
	dogrudanSuresi = 10 * time.Second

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
	consentPend      map[string]*bekleyenOnay // onay kimliği → bekleyen aktarım
	redler           map[string]time.Time     // gönderen+aktarım → son red (bkz. redHatirlama)
	aktif            map[string]*aktifAktarim // yerel kimlik → parçaları yazan akış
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

func New(node *network.Node, saveDir string) *Broker {
	var rate uint64
	if s := os.Getenv("AND_FILE_RATE_KBPS"); s != "" {
		if v, err := strconv.ParseUint(s, 10, 64); err == nil && v > 0 {
			rate = v
		}
	}
	b := &Broker{node: node, saveDir: saveDir, rateKBPS: rate,
		consentPend: map[string]*bekleyenOnay{}, redler: map[string]time.Time{}, aktif: map[string]*aktifAktarim{}}
	b.eskiYarimlariSil(time.Now())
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
	ch := make(chan pluginapi.FileConsentReq, onayKanalBoyu)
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
	ch := make(chan pluginapi.FileConsentReq, onayKanalBoyu)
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

// SendFile streams localPath to peerIDStr in 512 KB chunks, a few of which
// are in flight at a time; each one is acknowledged by the receiver. If the
// transfer was interrupted, the receiver reports how many chunks it already
// has and the sender resumes from that offset automatically.
//
// nil, alıcının dosyayı diske kaydettiği anlamına gelir. ctx iptal edilince
// gönderim hangi aşamada olursa olsun durur.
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
	tid := makeTransferID(senderName, filename, size, info.ModTime())
	totalChunks := uint32((size + int64(chunkBytes) - 1) / int64(chunkBytes))

	stream, nextChunk, err := b.aktarimiBaslat(ctx, pid, tid, filename, size, totalChunks)
	if err != nil {
		return err
	}
	defer stream.Close()
	defer iptaldeSifirla(ctx, stream)()

	err = b.parcalariGonder(ctx, stream, f, nextChunk, totalChunks)
	if err == nil {
		// Okuma sırasında değişen bir dosyanın parçaları birbirini tutmaz:
		// alıcı onu tamamlamamalı.
		if son, serr := f.Stat(); serr != nil || son.Size() != size || !son.ModTime().Equal(info.ModTime()) {
			err = ErrDosyaDegisti
		} else {
			err = bitir(stream)
		}
	}
	if err != nil {
		_ = stream.Reset()
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return err
}

// iptaldeSifirla, ctx iptal edilince akışı sıfırlar: bloklanmış okuma ve
// yazmalar hemen döner. Dönen işlev izlemeyi bırakır.
func iptaldeSifirla(ctx context.Context, s libp2pnet.Stream) func() {
	birak := context.AfterFunc(ctx, func() { _ = s.Reset() })
	return func() { birak() }
}

// parcalariGonder, next'ten başlayarak kalan parçaları gönderir ve hepsinin
// onayını bekler.
func (b *Broker) parcalariGonder(ctx context.Context, stream libp2pnet.Stream, f *os.File, next, total uint32) error {
	if next > total {
		return fmt.Errorf("geçersiz devam noktası: %d/%d", next, total)
	}
	if next == total {
		return nil // alıcıda bütün parçalar var, yalnızca "bitti" eksik
	}
	if _, err := f.Seek(int64(next)*int64(chunkBytes), io.SeekStart); err != nil {
		return fmt.Errorf("dosya konumu ayarlanamadı: %w", err)
	}

	// Frame buffer holds the 9-byte CHUNK header + payload so each chunk is
	// read and written in a single allocation-free syscall pair.
	frame := make([]byte, 9+chunkBytes)
	frame[0] = msgCHUNK
	parcaGonder := func(i uint32) (int, error) {
		n, err := io.ReadFull(f, frame[9:])
		if err != nil && (err != io.ErrUnexpectedEOF || i != total-1) {
			return 0, fmt.Errorf("dosya okunamadı (parça %d): %w", i, err)
		}
		binary.BigEndian.PutUint32(frame[1:5], i)
		binary.BigEndian.PutUint32(frame[5:9], uint32(n))
		touchWrite(stream)
		if _, err := stream.Write(frame[:9+n]); err != nil {
			return 0, fmt.Errorf("CHUNK yazılamadı (parça %d): %w", i, err)
		}
		return n, nil
	}
	onayBekle := func(i uint32) error {
		touchRead(stream)
		acked, err := readACK(stream)
		if err != nil {
			return fmt.Errorf("ACK okunamadı (parça %d): %w", i, err)
		}
		if acked != i {
			return fmt.Errorf("yanlış ACK: beklenen %d, alınan %d", i, acked)
		}
		return nil
	}

	if b.rateKBPS > 0 {
		for i := next; i < total; i++ {
			basla := time.Now()
			n, err := parcaGonder(i)
			if err != nil {
				return err
			}
			if err := onayBekle(i); err != nil {
				return err
			}
			b.throttle(ctx, n, basla)
		}
		return nil
	}

	yolda := make(chan struct{}, pipelineWindow)
	onaylar := make(chan error, 1)
	go func() {
		for i := next; i < total; i++ {
			if err := onayBekle(i); err != nil {
				_ = stream.Reset() // yazma beklemede kalmasın
				onaylar <- err
				return
			}
			<-yolda
		}
		onaylar <- nil
	}()
	for i := next; i < total; i++ {
		select {
		case yolda <- struct{}{}:
		case err := <-onaylar:
			return err
		}
		if _, err := parcaGonder(i); err != nil {
			_ = stream.Reset()
			<-onaylar
			return err
		}
	}
	return <-onaylar
}

// bitir, "bitti" iletisini gönderir ve alıcının dosyayı kaydetmesini bekler:
// alıcı kaydedince akışı kapatır, kaydedemezse sıfırlar. Eski alıcılar iki
// durumda da kapatır.
func bitir(s libp2pnet.Stream) error {
	touchWrite(s)
	if err := writeDONE(s); err != nil {
		return fmt.Errorf("%w: %w", ErrDogrulanmadi, err)
	}
	_ = s.CloseWrite()
	_ = s.SetReadDeadline(time.Now().Add(doneTimeout))
	switch _, err := readByte(s); {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return fmt.Errorf("%w: %w", ErrDogrulanmadi, err)
	default:
		return ErrDogrulanmadi
	}
}

// aktarimiBaslat, pid'le bir aktarım akışı açar, INIT yazar ve RESUME'u
// okur; akışı ve alıcının istediği ilk parçayı döndürür.
//
// Aynı hesap birden çok cihazda açık olabilir (Peer ID kimlik anahtarından
// türer): pid'e birden çok bağlantı varsa dosyayı kabul eden ilk cihaz
// seçilir. Onayı gösterecek eklentisi olmayan (ör. DeltaX'siz bir telefon)
// ya da aktarımı reddeden cihaz akışı RESUME göndermeden kapatır; o zaman
// sıradaki bağlantı denenir. Yanıt vermiş bir bağlantı yeniden denenmez:
// kullanıcı reddettiği dosyayı ikinci kez görürdü.
//
// Önce doğrudan bağlantılar, sonra dosya sığıyorsa röle bağlantıları
// denenir. Hiçbirinden yanıt alınamazsa eş bir kez yeniden çevrilir.
func (b *Broker) aktarimiBaslat(ctx context.Context, pid peer.ID, tid, filename string, size int64, totalChunks uint32) (libp2pnet.Stream, uint32, error) {
	ctx = libp2pnet.WithAllowLimitedConn(ctx, "file-transfer")
	baslat := func(c libp2pnet.Conn) (libp2pnet.Stream, uint32, error) {
		s, err := network.BaglantidanAkisAc(ctx, c, protocol.ID(pluginapi.FileProtocol))
		if err != nil {
			return nil, 0, err
		}
		defer iptaldeSifirla(ctx, s)()
		touch(s)
		if err := writeINIT(s, tid, filename, size, chunkBytes, totalChunks, time.Now().UTC()); err != nil {
			_ = s.Reset()
			return nil, 0, fmt.Errorf("INIT yazılamadı: %w", err)
		}
		touch(s)
		next, err := readRESUME(s)
		if err != nil {
			_ = s.Reset()
			if errors.Is(err, io.EOF) {
				return nil, 0, ErrKabulEdilmedi
			}
			return nil, 0, fmt.Errorf("RESUME okunamadı: %w", err)
		}
		return s, next, nil
	}

	var sonHata error
	yanitladi := map[string]bool{}
	for tur := range 3 {
		sigmadi := false
		baglantilar := b.node.AcikBaglantilar(pid, true)
		slices.SortStableFunc(baglantilar, func(x, y libp2pnet.Conn) int {
			return sinirliSirasi(x) - sinirliSirasi(y)
		})
		for _, c := range baglantilar {
			if yanitladi[c.ID()] {
				continue
			}
			if !roleyeSigar(c.Stat(), size) {
				sigmadi = true
				continue
			}
			s, next, err := baslat(c)
			if err == nil {
				return s, next, nil
			}
			if ctx.Err() != nil {
				return nil, 0, ctx.Err()
			}
			sonHata = err
			yanitladi[c.ID()] = errors.Is(err, ErrKabulEdilmedi)
		}
		if errors.Is(sonHata, ErrKabulEdilmedi) {
			return nil, 0, sonHata
		}
		if sigmadi {
			sonHata = ErrRoleSiniri
		}
		if tur == 2 || (tur == 1 && !sigmadi) {
			break
		}
		if err := b.baglan(ctx, pid, sigmadi); err != nil {
			if ctx.Err() != nil {
				return nil, 0, ctx.Err()
			}
			if !sigmadi {
				sonHata = fmt.Errorf("peer'a bağlanılamadı: %w", err)
			}
			break
		}
	}
	if sonHata == nil {
		sonHata = fmt.Errorf("peer'a bağlanılamadı")
	}
	return nil, 0, sonHata
}

// baglan, pid'e bağlantı kurar. dogrudan ise açık röle bağlantısına
// bakılmaz, rölesiz bir bağlantı denenir.
func (b *Broker) baglan(ctx context.Context, pid peer.ID, dogrudan bool) error {
	if dogrudan {
		dctx, iptal := context.WithTimeout(libp2pnet.WithForceDirectDial(ctx, "file-transfer"), dogrudanSuresi)
		defer iptal()
		return b.node.Host.Connect(dctx, peer.AddrInfo{ID: pid})
	}
	b.node.AdresleriHatirla(pid)
	err := b.node.Host.Connect(ctx, peer.AddrInfo{ID: pid})
	if err == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Second):
	}
	return b.node.Host.Connect(ctx, peer.AddrInfo{ID: pid})
}

func sinirliSirasi(c libp2pnet.Conn) int {
	if c.Stat().Limited {
		return 1
	}
	return 0
}

// roleyeSigar, size baytlık bir dosyanın bağlantıdan geçip geçemeyeceğidir.
// Röleler bir bağlantıdan yön başına belli miktarda veri geçirir (libp2p'nin
// varsayılanı 128 KiB) ve aşılınca bağlantıyı özel mesajlarla birlikte
// keser. Çerçeveler, şifreleme ve el sıkışma için pay bırakılır.
func roleyeSigar(st libp2pnet.ConnStats, size int64) bool {
	sinir, ok := st.Extra[client.StatLimitData].(uint64)
	if !st.Limited || !ok || sinir == 0 {
		return true
	}
	return uint64(size)+uint64(size)/32+8<<10 <= sinir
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
	gonderen := s.Conn().RemotePeer()
	senderName := gonderen.String()
	kimlik := yerelKimlik(gonderen, tid)

	if err := os.MkdirAll(b.saveDir, 0o700); err != nil {
		return
	}

	// Reject the transfer if the disk cannot fit what is left of the file plus
	// a 512 MB safety buffer. freeBytesAt failure (e.g. unsupported FS) is
	// ignored — we proceed optimistically. Sürdürülen aktarımın diskteki
	// parçaları zaten yer kaplıyor: yalnızca kalanı aranır.
	const diskBuffer = 512 * 1024 * 1024
	kalan := totalSize
	if st := b.kayitliDurum(kimlik, name, senderName, totalSize, cs, totalChunks); st != nil {
		kalan = max(0, totalSize-int64(st.NextChunk)*int64(cs))
	}
	if free, err := freeBytesAt(b.saveDir); err == nil && free < uint64(kalan)+diskBuffer {
		log.Printf("dosya aktarımı reddedildi: diskte %d bayt boş, gereken %d", free, uint64(kalan)+diskBuffer)
		return
	}

	if !b.onayIste(gonderen, tid, name, totalSize) {
		return
	}

	birak, ok := b.aktarimiDevral(kimlik, func() { _ = s.Reset() })
	if !ok {
		return
	}
	defer birak()

	state, err := b.loadOrCreateState(kimlik, name, senderName, totalSize, cs, totalChunks, at)
	if err != nil {
		log.Printf("dosya aktarımı başlatılamadı: %v", err)
		return
	}
	partFile, err := os.OpenFile(b.partPath(kimlik), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		log.Printf("dosya aktarımı başlatılamadı: %v", err)
		return
	}

	// ── RESUME ────────────────────────────────────────────────────────────
	touch(s)
	if err := writeRESUME(s, state.NextChunk); err != nil {
		partFile.Close()
		return
	}

	// ── Receive chunks ────────────────────────────────────────────────────
	complete := b.receiveChunks(s, state, partFile)
	if cerr := partFile.Close(); !complete || cerr != nil {
		// state + .part dosyası kaldı, sonraki bağlantıda devam eder. Akış
		// kapatılmaz, sıfırlanır: temiz kapanış "kaydedildi" demektir.
		_ = s.Reset()
		return
	}

	// ── Finalize ──────────────────────────────────────────────────────────
	finalPath, err := b.tamamla(state)
	if err != nil {
		log.Printf("alınan dosya kaydedilemedi: %v", err)
		_ = s.Reset()
		return
	}
	b.deliver(pluginapi.FileMsg{
		From:       state.SenderName,
		Filename:   name,
		Size:       totalSize,
		SavePath:   finalPath,
		ReceivedAt: time.Unix(0, state.ReceivedAt).UTC(),
	})
}

// receiveChunks handles the CHUNK/ACK loop until DONE. true, bütün
// parçaların gelip diske işlendiği anlamına gelir.
func (b *Broker) receiveChunks(s libp2pnet.Stream, state *recvState, f *os.File) bool {
	cs := state.ChunkSize
	buf := make([]byte, chunkBytes)
	lastSave := time.Now()
	dirty := false
	defer func() {
		if dirty {
			_ = b.ilerlemeyiKaydet(state, f)
		}
	}()
	for {
		touchRead(s)
		mtype, err := readByte(s)
		if err != nil {
			return false
		}

		switch mtype {
		case msgDONE:
			// Gönderen "bitti" dese de dosya ancak bütün parçalar geldiyse ve
			// boyutu onaylanan boyuta eşitse tamamlanmış sayılır.
			if state.NextChunk != state.TotalChunks {
				return false
			}
			if info, err := f.Stat(); err != nil || info.Size() != state.TotalSize {
				return false
			}
			return f.Sync() == nil

		case msgCHUNK:
			idx, data, err := readCHUNKBodyInto(s, buf)
			if err != nil || idx != state.NextChunk || !chunkFits(state, idx, uint32(len(data))) {
				return false
			}

			offset := int64(idx) * int64(cs)
			if _, err := f.WriteAt(data, offset); err != nil {
				return false
			}

			state.NextChunk = idx + 1
			dirty = true
			if time.Since(lastSave) >= stateSaveEvery {
				if err := b.ilerlemeyiKaydet(state, f); err != nil {
					return false
				}
				lastSave = time.Now()
				dirty = false
			}

			touchWrite(s)
			if err := writeACK(s, idx); err != nil {
				return false
			}

		default:
			return false
		}
	}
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
// it ends early when ctx is cancelled.
func (b *Broker) throttle(ctx context.Context, n int, chunkStart time.Time) {
	expected := time.Duration(float64(n) / float64(b.rateKBPS*1024) * float64(time.Second))
	sleep := min(expected-time.Since(chunkStart), 55*time.Second)
	if sleep <= 0 {
		return
	}
	select {
	case <-ctx.Done():
	case <-time.After(sleep):
	}
}

// makeTransferID produces a deterministic 32-char hex ID from sender, filename,
// size and modification time. The same file sent by the same sender always
// gets the same ID, which lets the receiver automatically resume without
// out-of-band coordination. Değişiklik zamanı da katılır: boyutu aynı kalan
// ama içeriği değişen bir dosya, eski içeriğin yarım kalan aktarımını
// sürdürmemeli.
func makeTransferID(senderName, filename string, size int64, degisim time.Time) string {
	h := sha256.Sum256(fmt.Appendf(nil, "%s|%s|%d|%d", senderName, filename, size, degisim.UnixNano()))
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
