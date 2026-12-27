//go:build windows

package masaustu

// pencere_windows.go — AND'ın Windows'taki penceresi: düz bir Win32 penceresi,
// içine gömülü WebView2 (Windows 10/11 ile gelen Edge bileşeni) ve sistem
// tepsisi (bildirim alanı) simgesi. C derleyicisi gerekmez; WebView2 yükleyicisi
// saf Go'dur (github.com/wailsapp/go-webview2).
//
// WebView2 bir COM bileşenidir: kendi OS iş parçacığında, tek iş parçacıklı
// bir COM bölmesinde (STA) kurulur ve o iş parçacığının mesaj döngüsüyle
// çalışır. Pencere bu yüzden kendi kilitli iş parçacığında açılır; öteki
// goroutine'ler pencereye yalnızca PostMessage ile dokunur.
//
// Kullanıcı kimliğini açtıktan sonra pencerenin kapatma (X) düğmesine basarsa
// uygulama kapanmaz: pencere gizlenir ve AND sağ alt sistem tepsisinde arka
// planda çalışmayı sürdürür (P2P ağı, senkronizasyon, DM ve bildirimler açık
// kalır). Tepsi simgesine tıklamak ya da and.exe'yi yeniden açmak pencereyi
// geri getirir; sağ tık menüsündeki ya da arayüzdeki Çıkış düğmesi uygulamayı
// tamamen kapatır.

import (
	"errors"
	"fmt"
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/uygulama"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	dwmapi = windows.NewLazySystemDLL("dwmapi.dll")
	shell  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pUpdateWindow                  = user32.NewProc("UpdateWindow")
	pSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	pAllowSetForegroundWindow      = user32.NewProc("AllowSetForegroundWindow")
	pFindWindowW                   = user32.NewProc("FindWindowW")
	pRegisterWindowMessageW        = user32.NewProc("RegisterWindowMessageW")
	pLoadImageW                    = user32.NewProc("LoadImageW")
	pLoadIconW                     = user32.NewProc("LoadIconW")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetDpiForSystem               = user32.NewProc("GetDpiForSystem")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pIsIconic                      = user32.NewProc("IsIconic")
	pIsWindowVisible               = user32.NewProc("IsWindowVisible")
	pFlashWindowEx                 = user32.NewProc("FlashWindowEx")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	pGetCursorPos                  = user32.NewProc("GetCursorPos")
	pCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	pAppendMenuW                   = user32.NewProc("AppendMenuW")
	pSetMenuDefaultItem            = user32.NewProc("SetMenuDefaultItem")
	pTrackPopupMenu                = user32.NewProc("TrackPopupMenu")
	pDestroyMenu                   = user32.NewProc("DestroyMenu")
	pDwmSetWindowAttribute         = dwmapi.NewProc("DwmSetWindowAttribute")
	pShellExecuteW                 = shell.NewProc("ShellExecuteW")
	pShellNotifyIconW              = shell.NewProc("Shell_NotifyIconW")
)

const (
	wmNull            = 0x0000
	wmDestroy         = 0x0002
	wmMove            = 0x0003
	wmSize            = 0x0005
	wmActivate        = 0x0006
	wmClose           = 0x0010
	wmQueryEndSession = 0x0011
	wmEndSession      = 0x0016
	wmGetMinMaxInfo   = 0x0024
	wmContextMenu     = 0x007B
	wmLButtonUp       = 0x0202
	wmLButtonDblClk   = 0x0203
	wmRButtonUp       = 0x0205
	wmDpiChanged      = 0x02E0
	wmApp             = 0x8000
	wmTepsi           = wmApp + 1 // sistem tepsisi geri çağrı mesajı
	wmTepsiEtkin      = wmApp + 2 // arka plan modu açılınca tepsi simgesi ekle
	wmGoster          = wmApp + 3 // gizli pencereyi geri getir ve öne çıkar
	wmRenk            = wmApp + 4 // başlık çubuğunun rengini değiştir (wp: COLORREF)

	sizeMinimized = 1 // WM_SIZE wParam: SIZE_MINIMIZED

	wsOverlappedWindow = 0x00CF0000
	flashwTray         = 0x2
	flashwTimerNoFG    = 0xc
	swHide             = 0
	swShowNormal       = 1
	swShowMaximized    = 3
	swShow             = 5
	swRestore          = 9
	smCxScreen         = 0
	smCyScreen         = 1
	smCxSmIcon         = 49
	smCySmIcon         = 50
	imageIcon          = 1
	lrDefaultSize      = 0x0040
	lrShared           = 0x8000
	idiApplication     = 32512
	idcArrow           = 32512
	swpNoZOrder        = 0x0004
	swpNoActivate      = 0x0010
	asfwAny            = ^uintptr(0) // ASFW_ANY (-1)

	// Sistem tepsisi (Shell_NotifyIconW) sabitleri.
	tepsiSimgeID = 1
	nimAdd       = 0x00000000
	nimModify    = 0x00000001
	nimDelete    = 0x00000002
	nifMessage   = 0x00000001
	nifIcon      = 0x00000002
	nifTip       = 0x00000004
	nifInfo      = 0x00000010
	niifInfo     = 0x00000001
	niifNoSound  = 0x00000010

	// Tepsi sağ tık menüsü sabitleri.
	mfString      = 0x00000000
	mfSeparator   = 0x00000800
	tpmRightBtn   = 0x0002
	tpmReturnCmd  = 0x0100
	tpmNoNotify   = 0x0080
	tpmBottomAlgn = 0x0020
	menuKomutAc   = 1001
	menuKomutCik  = 1002

	dwmaUseImmersiveDarkMode = 20
	dwmaCaptionColor         = 35
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	dpiPerMonitorV2 = ^uintptr(3) // (HANDLE)-4

	// Pencerenin 96 DPI'daki boyutları.
	pencereGenislik  = 1280
	pencereYukseklik = 820
	enAzGenislik     = 860
	enAzYukseklik    = 560
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     windows.Handle
	hIcon         windows.Handle
	hCursor       windows.Handle
	hbrBackground windows.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       windows.Handle
}

type nokta struct{ x, y int32 }

type mesaj struct {
	hwnd    windows.HWND
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      nokta
	private uint32
}

type dikdortgen struct{ sol, ust, sag, alt int32 }

type minMaxInfo struct {
	reserved, maxSize, maxPosition, minTrackSize, maxTrackSize nokta
}

// notifyIconDataW, Windows shellapi.h içindeki NOTIFYICONDATAW yapısının
// bire bir karşılığıdır (64-bit Windows'ta 976 bayt).
type notifyIconDataW struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            windows.Handle
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uTimeout         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         windows.GUID
	hBalloonIcon     windows.Handle
}

// winPencere, açık pencerenin durumudur. Windows'ta aynı anda tek pencere
// vardır; pencere işlevi (wndproc) ona etkin değişkeninden ulaşır.
type winPencere struct {
	hwnd       atomic.Uintptr
	chromium   *edge.Chromium
	hazir      atomic.Bool // chromium gömüldü; boyutlandırma artık güvenli
	arkaPlan   atomic.Bool // pencere X ile kapanınca tepsiye gizlen
	zorlaKapat atomic.Bool // gerçek çıkış (Çıkış düğmesi, Kapat() veya OS kapanışı)
	tepsiVar   bool        // yalnızca pencere iş parçacığından okunur/yazılır
	balonGostr bool        // ilk gizlemede tek seferlik bilgi balonu
	simge      windows.Handle
	c          chan struct{}
	once       sync.Once
	kapatOnce  sync.Once
}

var (
	etkin           atomic.Pointer[winPencere]
	sinifKaydi      sync.Once
	sinifHatasi     error
	sinifAdi        = windows.StringToUTF16Ptr("ANDMasaustu")
	pencereIslevi   = windows.NewCallback(wndproc)
	wmTaskbarCreate uintptr
)

func (p *winPencere) kapandi() <-chan struct{} { return p.c }

// flashBilgisi, FlashWindowEx'in FLASHWINFO yapısıdır.
type flashBilgisi struct {
	boyut  uint32
	hwnd   uintptr
	bayrak uint32
	sayi   uint32
	aralik uint32
}

// oneGetir, pencereyi öne getirir (ör. bir siteden giriş onayı gelince):
// sistem tepsisinde gizliyse pencere iş parçacığı geri açar (wmGoster),
// simge durumundaysa geri getirir; Windows başka bir uygulamanın önüne
// geçmeye izin vermezse görev çubuğundaki düğmesini yanıp söndürür.
func (p *winPencere) oneGetir() {
	h := p.hwnd.Load()
	if h == 0 {
		return
	}
	if g, _, _ := pIsWindowVisible.Call(h); g == 0 {
		pPostMessageW.Call(h, wmGoster, 0, 0)
		return
	}
	if kucuk(h) {
		pShowWindow.Call(h, swRestore)
	}
	if r, _, _ := pSetForegroundWindow.Call(h); r == 0 {
		f := flashBilgisi{hwnd: h, bayrak: flashwTray | flashwTimerNoFG, sayi: 3}
		f.boyut = uint32(unsafe.Sizeof(f))
		pFlashWindowEx.Call(uintptr(unsafe.Pointer(&f)))
	}
}

func (p *winPencere) kapat() {
	p.zorlaKapat.Store(true)
	if h := p.hwnd.Load(); h != 0 {
		p.kapatOnce.Do(func() {
			pPostMessageW.Call(h, wmClose, 0, 0)
		})
		// Mesaj döngüsünün WM_CLOSE işleyip sistem tepsisi simgesini temizlemesini
		// bekle; aksi halde çıkışta tepside hayalet simge kalabilir.
		select {
		case <-p.c:
		case <-time.After(2 * time.Second):
		}
	}
}

func (p *winPencere) arkaPlandaTut(etkinMi bool) {
	p.arkaPlan.Store(etkinMi)
	if h := p.hwnd.Load(); h != 0 {
		pPostMessageW.Call(h, wmTepsiEtkin, 0, 0)
	}
}

// zeminDegistir, başlık çubuğunu verilen renge geçirir (tema değişince).
func (p *winPencere) zeminDegistir(zemin [3]uint8) {
	if h := p.hwnd.Load(); h != 0 {
		pPostMessageW.Call(h, wmRenk, uintptr(renkRef(zemin)), 0)
	}
}

// renkRef, rengin Windows'taki COLORREF (0x00BBGGRR) karşılığıdır.
func renkRef(z [3]uint8) uint32 { return uint32(z[0]) | uint32(z[1])<<8 | uint32(z[2])<<16 }

// baslikRengiVer, Windows 11 başlık çubuğunun rengini ayarlar (eski
// sürümlerde yok sayılır). Pencerenin iş parçacığında çağrılır.
func baslikRengiVer(hwnd uintptr, renk uint32) {
	if pDwmSetWindowAttribute.Find() == nil {
		pDwmSetWindowAttribute.Call(hwnd, dwmaCaptionColor, uintptr(unsafe.Pointer(&renk)), unsafe.Sizeof(renk))
	}
}

// MevcutPencereyiGoster, bu bilgisayarda zaten çalışan bir AND masaüstü
// penceresi (ör. sistem tepsisinde gizli) varsa onu öne çıkarır ve true döner.
func MevcutPencereyiGoster() bool {
	h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(sinifAdi)), 0)
	if h == 0 {
		return false
	}
	pAllowSetForegroundWindow.Call(asfwAny)
	pPostMessageW.Call(h, wmGoster, 0, 0)
	return true
}

// pencereAc, pencereyi kendi iş parçacığında açar ve arayüzü (adres)
// yükler. WebView2 kurulu değilse hata döner; çağıran tarayıcıya geçer.
func pencereAc(adres, veriDizini string, zemin [3]uint8) (pencere, error) {
	if etkin.Load() != nil {
		return nil, errors.New("masaustu: pencere zaten açık")
	}
	// Gömme sırasında bir hata kütüphanede süreci sonlandırır; bu yüzden
	// WebView2'nin kurulu olduğu önceden denetlenir.
	if surum, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); err != nil || surum == "" {
		return nil, fmt.Errorf("WebView2 bulunamadı: %v", err)
	}
	p := &winPencere{c: make(chan struct{})}
	hazir := make(chan error, 1)
	go p.calistir(adres, veriDizini, zemin, hazir)
	if err := <-hazir; err != nil {
		return nil, err
	}
	return p, nil
}

func (p *winPencere) calistir(adres, veriDizini string, zemin [3]uint8, hazir chan<- error) {
	runtime.LockOSThread() // iş parçacığı goroutine'le birlikte sonlanır
	defer func() {
		etkin.CompareAndSwap(p, nil)
		p.once.Do(func() { close(p.c) })
	}()

	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil &&
		err != syscall.Errno(windows.S_FALSE) { // S_FALSE: zaten başlatılmış
		hazir <- fmt.Errorf("COM: %w", err)
		return
	}
	defer windows.CoUninitialize()

	if pSetProcessDpiAwarenessContext.Find() == nil {
		pSetProcessDpiAwarenessContext.Call(dpiPerMonitorV2)
	}
	uygulama.UygulamaKimligiAyarla()
	hwnd, simge, err := pencereYarat(zemin)
	if err != nil {
		hazir <- err
		return
	}
	p.simge = simge
	p.hwnd.Store(hwnd)
	etkin.Store(p)

	ch := edge.NewChromium()
	ch.DataPath = veriDizini
	ch.SetErrorCallback(func(err error) { log.Printf("masaüstü: WebView2: %v", err) })
	ch.NavigationCompletedCallback = func(*edge.ICoreWebView2, *edge.ICoreWebView2NavigationCompletedEventArgs) {
		log.Printf("masaüstü: sayfa yüklendi")
	}
	ch.ProcessFailedCallback = func(_ *edge.ICoreWebView2, args *edge.ICoreWebView2ProcessFailedEventArgs) {
		tur, _ := args.GetProcessFailedKind()
		log.Printf("masaüstü: WebView2 süreci çöktü (tür %d)", tur)
	}
	if !ch.Embed(hwnd) {
		pDestroyWindow.Call(hwnd)
		hazir <- errors.New("WebView2 gömülemedi")
		return
	}
	p.chromium = ch
	if ayar, err := ch.GetSettings(); err == nil {
		_ = ayar.PutAreDevToolsEnabled(false)
		_ = ayar.PutIsStatusBarEnabled(false)
		_ = ayar.PutAreHostObjectsAllowed(false)
		_ = ayar.PutIsWebMessageEnabled(false)
	}
	ch.SetBackgroundColour(zemin[0], zemin[1], zemin[2], 255)
	p.hazir.Store(true)
	p.boyutla(hwnd)
	if err := ch.Show(); err != nil {
		log.Printf("masaüstü: WebView2 gösterilemedi: %v", err)
	}
	ch.Navigate(adres)

	pShowWindow.Call(hwnd, swShowMaximized)
	p.boyutla(hwnd)
	pUpdateWindow.Call(hwnd)
	pSetForegroundWindow.Call(hwnd)
	hazir <- nil

	var m mesaj
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 { // 0: WM_QUIT, -1: hata
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	p.tepsiKaldir(hwnd)
	p.hwnd.Store(0)
}

// ── Sistem tepsisi (bildirim alanı) ─────────────────────────────────────────

func utf16Kopyala(hedef []uint16, metin string) {
	if len(hedef) == 0 {
		return
	}
	kodlar := utf16.Encode([]rune(metin))
	if len(kodlar) >= len(hedef) {
		kodlar = kodlar[:len(hedef)-1]
	}
	copy(hedef, kodlar)
	hedef[len(kodlar)] = 0
}

func (p *winPencere) tepsiEkle(hwnd uintptr) bool {
	if p.tepsiVar || hwnd == 0 {
		return p.tepsiVar
	}
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwnd
	nid.uID = tepsiSimgeID
	nid.uFlags = nifMessage | nifIcon | nifTip
	nid.uCallbackMessage = wmTepsi
	nid.hIcon = p.simge
	utf16Kopyala(nid.szTip[:], "AND")
	r, _, _ := pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	if r != 0 {
		p.tepsiVar = true
	}
	return p.tepsiVar
}

func (p *winPencere) tepsiBilgiGoster(hwnd uintptr) {
	if !p.tepsiVar || p.balonGostr || hwnd == 0 {
		return
	}
	p.balonGostr = true
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwnd
	nid.uID = tepsiSimgeID
	nid.uFlags = nifInfo
	nid.dwInfoFlags = niifInfo | niifNoSound
	utf16Kopyala(nid.szInfoTitle[:], "AND")
	utf16Kopyala(nid.szInfo[:], dil.T("AND arka planda çalışmaya devam ediyor."))
	pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (p *winPencere) tepsiKaldir(hwnd uintptr) {
	if !p.tepsiVar || hwnd == 0 {
		return
	}
	var nid notifyIconDataW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwnd
	nid.uID = tepsiSimgeID
	pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	p.tepsiVar = false
}

func (p *winPencere) pencereyiGoster(hwnd uintptr) {
	if p.hazir.Load() {
		if ctrl := p.chromium.GetController(); ctrl != nil {
			_ = ctrl.PutIsVisible(true)
		}
	}
	if kucuk(hwnd) {
		pShowWindow.Call(hwnd, swRestore)
	} else {
		pShowWindow.Call(hwnd, swShow)
	}
	pUpdateWindow.Call(hwnd)
	pSetForegroundWindow.Call(hwnd)
	if p.hazir.Load() {
		p.boyutla(hwnd)
		p.odakla(hwnd)
	}
}

func (p *winPencere) tepsiMenusuGoster(hwnd uintptr) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)

	acEtiket, _ := windows.UTF16PtrFromString(dil.T("AND'ı aç"))
	cikEtiket, _ := windows.UTF16PtrFromString(dil.T("Çıkış"))
	pAppendMenuW.Call(menu, mfString, menuKomutAc, uintptr(unsafe.Pointer(acEtiket)))
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	pAppendMenuW.Call(menu, mfString, menuKomutCik, uintptr(unsafe.Pointer(cikEtiket)))
	pSetMenuDefaultItem.Call(menu, menuKomutAc, 0)

	var pt nokta
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(hwnd)
	secim, _, _ := pTrackPopupMenu.Call(
		menu,
		tpmRightBtn|tpmReturnCmd|tpmNoNotify|tpmBottomAlgn,
		uintptr(pt.x), uintptr(pt.y), 0, hwnd, 0,
	)
	pPostMessageW.Call(hwnd, wmNull, 0, 0)
	switch secim {
	case menuKomutAc:
		p.pencereyiGoster(hwnd)
	case menuKomutCik:
		p.zorlaKapat.Store(true)
		pDestroyWindow.Call(hwnd)
	}
}

// Kütüphanenin Chromium.Resize ve Chromium.Focus işlevleri bir hata
// aldıklarında süreci sonlandırır (os.Exit). Pencere açıldıktan sonra
// onların yerine bu ikisi kullanılır: hata yalnızca günlüğe yazılır ve
// küçültülmüş pencerede (boyutu sıfırken) WebView2'ye hiç dokunulmaz.

func kucuk(hwnd uintptr) bool {
	r, _, _ := pIsIconic.Call(hwnd)
	return r != 0
}

// boyutla, WebView'ı pencerenin istemci alanına yerleştirir.
func (p *winPencere) boyutla(hwnd uintptr) {
	ctrl := p.chromium.GetController()
	if ctrl == nil || kucuk(hwnd) {
		return
	}
	var r edge.Rect
	if ok, _, _ := pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return
	}
	if err := ctrl.PutBounds(r); err != nil {
		log.Printf("masaüstü: WebView2 boyutlandırılamadı: %v", err)
	}
}

// odakla, klavye odağını WebView'a verir.
func (p *winPencere) odakla(hwnd uintptr) {
	ctrl := p.chromium.GetController()
	if ctrl == nil || kucuk(hwnd) {
		return
	}
	if err := ctrl.MoveFocus(edge.COREWEBVIEW2_MOVE_FOCUS_REASON_PROGRAMMATIC); err != nil {
		log.Printf("masaüstü: WebView2 odaklanamadı: %v", err)
	}
}

func olcekle(deger int32, dpi uintptr) int32 {
	if dpi == 0 {
		dpi = 96
	}
	return int32(int64(deger) * int64(dpi) / 96)
}

func pencereYarat(zemin [3]uint8) (uintptr, windows.Handle, error) {
	var ornek windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &ornek); err != nil {
		return 0, 0, err
	}
	// AND'ın simgesi (kaynak kimliği 1; bkz. cmd/and/winres) yoksa
	// Windows'un varsayılan uygulama simgesi kullanılır. Sistem tepsisi için
	// küçük simge boyutu (SM_CXSMICON x SM_CYSMICON) ayrıca yüklenir.
	simge, _, _ := pLoadImageW.Call(uintptr(ornek), 1, imageIcon, 0, 0, lrDefaultSize|lrShared)
	if simge == 0 {
		simge, _, _ = pLoadIconW.Call(0, idiApplication)
	}
	smG, _, _ := pGetSystemMetrics.Call(smCxSmIcon)
	smY, _, _ := pGetSystemMetrics.Call(smCySmIcon)
	kucukSimge, _, _ := pLoadImageW.Call(uintptr(ornek), 1, imageIcon, smG, smY, lrShared)
	if kucukSimge == 0 {
		kucukSimge = simge
	}
	sinifKaydi.Do(func() {
		wmTaskbarCreate, _, _ = pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("TaskbarCreated"))))
		imlec, _, _ := pLoadCursorW.Call(0, idcArrow)
		wc := wndClassEx{
			lpfnWndProc:   pencereIslevi,
			hInstance:     ornek,
			hIcon:         windows.Handle(simge),
			hIconSm:       windows.Handle(kucukSimge),
			hCursor:       windows.Handle(imlec),
			lpszClassName: sinifAdi,
		}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			sinifHatasi = fmt.Errorf("RegisterClassExW: %w", err)
		}
	})
	if sinifHatasi != nil {
		return 0, 0, sinifHatasi
	}

	var dpi uintptr = 96
	if pGetDpiForSystem.Find() == nil {
		dpi, _, _ = pGetDpiForSystem.Call()
	}
	g, y := olcekle(pencereGenislik, dpi), olcekle(pencereYukseklik, dpi)
	ekranG, _, _ := pGetSystemMetrics.Call(smCxScreen)
	ekranY, _, _ := pGetSystemMetrics.Call(smCyScreen)
	g = min(g, int32(ekranG)*9/10)
	y = min(y, int32(ekranY)*9/10)
	x, ust := (int32(ekranG)-g)/2, (int32(ekranY)-y)/2

	baslik := windows.StringToUTF16Ptr("AND")
	hwnd, _, err := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(sinifAdi)), uintptr(unsafe.Pointer(baslik)),
		wsOverlappedWindow, uintptr(x), uintptr(ust), uintptr(g), uintptr(y), 0, 0, uintptr(ornek), 0)
	if hwnd == 0 {
		return 0, 0, fmt.Errorf("CreateWindowExW: %w", err)
	}
	// Windows 11'de başlık çubuğu koyu kipe geçer ve rengi arayüzün koyu
	// zeminine uyar (eski sürümlerde yok sayılır).
	if pDwmSetWindowAttribute.Find() == nil {
		koyu := int32(1)
		pDwmSetWindowAttribute.Call(hwnd, dwmaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&koyu)), unsafe.Sizeof(koyu))
	}
	baslikRengiVer(hwnd, renkRef(zemin))
	return hwnd, windows.Handle(kucukSimge), nil
}

func wndproc(hwnd, msg, wp, lp uintptr) uintptr {
	p := etkin.Load()
	if wmTaskbarCreate != 0 && msg == wmTaskbarCreate && p != nil && p.arkaPlan.Load() {
		// Explorer yeniden başlarsa tepsi simgesini geri ekle.
		p.tepsiVar = false
		p.tepsiEkle(hwnd)
		return 0
	}
	switch msg {
	case wmTepsiEtkin:
		if p != nil {
			if p.arkaPlan.Load() {
				p.tepsiEkle(hwnd)
			} else {
				p.tepsiKaldir(hwnd)
			}
		}
		return 0
	case wmRenk:
		baslikRengiVer(hwnd, uint32(wp))
		return 0
	case wmGoster:
		if p != nil && !p.zorlaKapat.Load() {
			p.pencereyiGoster(hwnd)
		}
		return 0
	case wmTepsi:
		if p != nil {
			switch lp & 0xFFFF {
			case wmLButtonUp, wmLButtonDblClk:
				p.pencereyiGoster(hwnd)
			case wmRButtonUp, wmContextMenu:
				p.tepsiMenusuGoster(hwnd)
			}
		}
		return 0
	case wmSize:
		if p != nil && p.hazir.Load() {
			p.boyutla(hwnd)
			// Görev çubuğundan geri açılırken odak, pencere küçükken
			// verilemedi (bkz. wmActivate); pencere büyüyünce verilir.
			if wp != sizeMinimized {
				if on, _, _ := pGetForegroundWindow.Call(); on == hwnd {
					p.odakla(hwnd)
				}
			}
		}
	case wmMove:
		if p != nil && p.hazir.Load() {
			_ = p.chromium.NotifyParentWindowPositionChanged()
		}
	case wmActivate:
		// Yüksek kelime, pencerenin küçültülmüş olduğunu söyler: görev
		// çubuğundan tıklanınca Windows pencereyi küçükken etkinleştirir.
		if p != nil && p.hazir.Load() && wp&0xFFFF != 0 && wp>>16&0xFFFF == 0 {
			p.odakla(hwnd)
		}
	case wmGetMinMaxInfo:
		var dpi uintptr = 96
		if pGetDpiForWindow.Find() == nil {
			dpi, _, _ = pGetDpiForWindow.Call(hwnd)
		}
		mmi := *(**minMaxInfo)(unsafe.Pointer(&lp)) // lp, Windows'un verdiği MINMAXINFO adresi
		mmi.minTrackSize = nokta{olcekle(enAzGenislik, dpi), olcekle(enAzYukseklik, dpi)}
		return 0
	case wmDpiChanged:
		r := *(**dikdortgen)(unsafe.Pointer(&lp)) // önerilen yeni pencere dikdörtgeni
		pSetWindowPos.Call(hwnd, 0, uintptr(r.sol), uintptr(r.ust), uintptr(r.sag-r.sol), uintptr(r.alt-r.ust),
			swpNoZOrder|swpNoActivate)
		return 0
	case wmQueryEndSession:
		// Windows kapanıyor ya da oturum kapanıyor: arka planda tutma, temiz çıkışa izin ver.
		if p != nil {
			p.zorlaKapat.Store(true)
		}
		return 1
	case wmEndSession:
		if p != nil {
			if wp != 0 {
				p.zorlaKapat.Store(true)
				p.tepsiKaldir(hwnd)
				pDestroyWindow.Call(hwnd)
			} else {
				// Oturum/sistem kapatma iptal edildi: arka plan davranışını geri aç.
				p.zorlaKapat.Store(false)
			}
		}
		return 0
	case wmClose:
		if p != nil && p.arkaPlan.Load() && !p.zorlaKapat.Load() && p.tepsiEkle(hwnd) {
			if p.hazir.Load() {
				if ctrl := p.chromium.GetController(); ctrl != nil {
					_ = ctrl.PutIsVisible(false)
				}
			}
			pShowWindow.Call(hwnd, swHide)
			p.tepsiBilgiGoster(hwnd)
			return 0
		}
		if p != nil {
			p.tepsiKaldir(hwnd)
		}
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if p != nil {
			p.tepsiKaldir(hwnd)
		}
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

// tarayicidaAc, adresi varsayılan tarayıcıda açar.
func tarayicidaAc(adres string) error {
	islem := windows.StringToUTF16Ptr("open")
	hedef, err := windows.UTF16PtrFromString(adres)
	if err != nil {
		return err
	}
	r, _, _ := pShellExecuteW.Call(0, uintptr(unsafe.Pointer(islem)), uintptr(unsafe.Pointer(hedef)), 0, 0, swShowNormal)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW: %d", r)
	}
	return nil
}
