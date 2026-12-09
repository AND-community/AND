//go:build windows

package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/internal/masaustu"
	"github.com/lucian95511/and/internal/updater"
	"github.com/lucian95511/and/internal/uygulama"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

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
	pLoadImageW                    = user32.NewProc("LoadImageW")
	pLoadIconW                     = user32.NewProc("LoadIconW")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pMessageBoxW                   = user32.NewProc("MessageBoxW")
	pDwmSetWindowAttribute         = dwmapi.NewProc("DwmSetWindowAttribute")
	pGetModuleHandleW              = kernel32.NewProc("GetModuleHandleW")
)

func main() {
	if yol, err := os.UserConfigDir(); err == nil {
		dil.Baslat(filepath.Join(yol, "and"))
	}
	sessiz := slices.Contains(os.Args[1:], "--sessiz") || slices.Contains(os.Args[1:], "--silent")
	if sessiz {
		if err := kurVeBaslat(uygulama.KurSecenekleri{Masaustu: true}); err != nil {
			hataKutusu(err.Error())
			os.Exit(1)
		}
		return
	}

	if len(paketZip) < 100 {
		hataKutusu(dil.T("Bu kurulum dosyası paketlenmemiş; sürüm sayfasından resmi kurulum dosyasını indir."))
		os.Exit(1)
	}

	if surum, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); err != nil || surum == "" {
		if !onaySor(dil.T("AND Kurulum"), dil.T("AND bilgisayarınıza kurulsun ve Başlat Menüsü ile Masaüstü kısayolu oluşturulsun mu?")) {
			return
		}
		if err := kurVeBaslat(uygulama.KurSecenekleri{Masaustu: true}); err != nil {
			hataKutusu(err.Error())
			os.Exit(1)
		}
		return
	}

	if err := pencereCalistir(); err != nil {
		hataKutusu(err.Error())
		os.Exit(1)
	}
}

func kurVeBaslat(sec uygulama.KurSecenekleri) error {
	if err := uygulama.KurZip(paketZip, updater.Version, sec); err != nil {
		return err
	}
	return uygulama.Baslat()
}

func hataKutusu(mesaj string) {
	mPtr, _ := windows.UTF16PtrFromString(mesaj)
	bPtr, _ := windows.UTF16PtrFromString("AND")
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(bPtr)), 0x10)
}

func onaySor(baslik, mesaj string) bool {
	mPtr, _ := windows.UTF16PtrFromString(mesaj)
	bPtr, _ := windows.UTF16PtrFromString(baslik)
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(bPtr)), 0x04|0x20)
	return r == 6
}

type kurulumApp struct {
	hwnd     uintptr
	chromium *edge.Chromium
	kod      string
	mu       sync.Mutex
	kuruldu  bool
}

var aktifApp *kurulumApp

func pencereCalistir() error {
	var rast [16]byte
	_, _ = rand.Read(rast[:])
	kod := hex.EncodeToString(rast[:])

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()

	app := &kurulumApp{kod: kod}
	aktifApp = app

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("kod") != kod {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(sayfaHTML(kod)))
	})
	mux.HandleFunc("POST /kur", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-AND-KUR") != kod {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		var req struct {
			Masaustu  bool `json:"masaustu"`
			Baslangic bool `json:"baslangic"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		app.mu.Lock()
		defer app.mu.Unlock()
		if !app.kuruldu {
			if err := kurVeBaslat(uygulama.KurSecenekleri{
				Masaustu:          req.Masaustu,
				BaslangicDegistir: true,
				Baslangic:         req.Baslangic,
			}); err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{"hata": err.Error()})
				return
			}
			app.kuruldu = true
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tamam":true}`))
		go func() {
			if app.hwnd != 0 {
				pPostMessageW.Call(app.hwnd, 0x0010, 0, 0) // WM_CLOSE
			}
		}()
	})

	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Shutdown(context.Background()) }()

	runtime.LockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil &&
		!errorsIs(err, syscall.Errno(windows.S_FALSE)) {
		return err
	}
	defer windows.CoUninitialize()

	if pSetProcessDpiAwarenessContext.Find() == nil {
		pSetProcessDpiAwarenessContext.Call(^uintptr(3))
	}

	hwnd, err := pencereOlustur()
	if err != nil {
		return err
	}
	app.hwnd = hwnd

	ch := edge.NewChromium()
	if dir, uerr := os.MkdirTemp("", "and-kur-wv-*"); uerr == nil {
		ch.DataPath = dir
		defer os.RemoveAll(dir)
	}
	if !ch.Embed(hwnd) {
		pDestroyWindow.Call(hwnd)
		return fmt.Errorf("WebView2 başlatılamadı")
	}
	app.chromium = ch
	if ayar, err := ch.GetSettings(); err == nil {
		_ = ayar.PutAreDevToolsEnabled(false)
		_ = ayar.PutIsStatusBarEnabled(false)
		_ = ayar.PutAreHostObjectsAllowed(false)
	}
	ch.SetBackgroundColour(13, 13, 18, 255)
	boyutla(hwnd, ch)
	_ = ch.Show()
	ch.Navigate(fmt.Sprintf("http://%s/?kod=%s", ln.Addr().String(), kod))

	pShowWindow.Call(hwnd, 1)
	pUpdateWindow.Call(hwnd)

	var m struct {
		hwnd    windows.HWND
		message uint32
		wParam  uintptr
		lParam  uintptr
		time    uint32
		pt      struct{ x, y int32 }
		priv    uint32
	}
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func errorsIs(err error, target syscall.Errno) bool {
	return err == target
}

func pencereOlustur() (uintptr, error) {
	sinif := windows.StringToUTF16Ptr("ANDKurulum")
	hInst, _, _ := pGetModuleHandleW.Call(0)
	hIcon, _, _ := pLoadImageW.Call(hInst, 1, 1, 0, 0, 0x0040|0x8000)
	if hIcon == 0 {
		hIcon, _, _ = pLoadIconW.Call(0, 32512)
	}
	hCursor, _, _ := pLoadCursorW.Call(0, 32512)
	wc := struct {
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
	}{
		lpfnWndProc:   windows.NewCallback(wndProc),
		hInstance:     windows.Handle(hInst),
		hIcon:         windows.Handle(hIcon),
		hIconSm:       windows.Handle(hIcon),
		hCursor:       windows.Handle(hCursor),
		lpszClassName: sinif,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	w, h := uintptr(470), uintptr(420)
	x := (sw - w) / 2
	y := (sh - h) / 2

	const wsPopupBorder = 0x00C80000 // WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX -> 0x00CA0000
	baslik := windows.StringToUTF16Ptr(dil.T("AND Kurulum"))
	hwnd, _, err := pCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(sinif)),
		uintptr(unsafe.Pointer(baslik)),
		0x00CA0000,
		x, y, w, h,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return 0, err
	}
	var koyu int32 = 1
	pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&koyu)), 4)
	if pGetDpiForWindow.Find() == nil {
		dpi, _, _ := pGetDpiForWindow.Call(hwnd)
		if dpi > 96 {
			nw := w * dpi / 96
			nh := h * dpi / 96
			user32.NewProc("SetWindowPos").Call(hwnd, 0, (sw-nw)/2, (sh-nh)/2, nw, nh, 0x0004)
		}
	}
	return hwnd, nil
}

func boyutla(hwnd uintptr, ch *edge.Chromium) {
	if ch == nil {
		return
	}
	ctrl := ch.GetController()
	if ctrl == nil {
		return
	}
	var r edge.Rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	_ = ctrl.PutBounds(r)
}

func wndProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case 0x0005: // WM_SIZE
		if aktifApp != nil {
			boyutla(hwnd, aktifApp.chromium)
		}
	case 0x0010: // WM_CLOSE
		pDestroyWindow.Call(hwnd)
		return 0
	case 0x0002: // WM_DESTROY
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
	return r
}

func sayfaHTML(kod string) string {
	d := uygulama.Durum()
	dugme := dil.T("AND'ı Kur ve Başlat")
	if d.Kurulu {
		dugme = dil.T("AND'ı Güncelle ve Başlat")
	}
	logoB64 := base64.StdEncoding.EncodeToString(masaustu.LogoBaytlari())
	surum := strings.TrimSpace(updater.Version)
	return fmt.Sprintf(`<!doctype html>
<html lang="%s">
<head>
<meta charset="utf-8">
<title>%s</title>
<style>
  :root { color-scheme: dark; }
  * { box-sizing: border-box; font-family: "Segoe UI", system-ui, sans-serif; }
  body {
    margin: 0; min-height: 100vh; display: flex; align-items: center; justify-content: center;
    background: radial-gradient(circle at top right, #1f1635, #0b0b10 62%%);
    color: #f3f3f7; padding: 24px; user-select: none;
  }
  .kart { width: 100%%; max-width: 390px; display: flex; flex-direction: column; gap: 18px; }
  .ust { display: flex; align-items: center; gap: 14px; }
  .ust img { width: 52px; height: 52px; border-radius: 14px; }
  h1 { margin: 0; font-size: 22px; font-weight: 700; display: flex; align-items: center; gap: 8px; }
  .surum { font-size: 11px; font-weight: 600; padding: 3px 8px; border-radius: 999px; background: rgba(139,92,246,.2); color: #c4b5fd; border: 1px solid rgba(139,92,246,.4); }
  .alt { margin: 4px 0 0; font-size: 13px; color: #a1a1b5; line-height: 1.45; }
  .secenekler { display: flex; flex-direction: column; gap: 10px; padding: 14px; border-radius: 12px; background: rgba(255,255,255,.035); border: 1px solid rgba(255,255,255,.08); }
  label { display: flex; align-items: center; gap: 10px; font-size: 13.5px; cursor: pointer; }
  input[type=checkbox] { width: 16px; height: 16px; accent-color: #7c3aed; }
  button {
    height: 44px; border: 0; border-radius: 10px; cursor: pointer;
    background: #7c3aed; color: #fff; font-size: 14.5px; font-weight: 600;
    box-shadow: 0 6px 20px rgba(124,58,237,.35); transition: background .15s, transform .1s;
  }
  button:hover { background: #6d28d9; }
  button:active { transform: scale(.985); }
  button:disabled { opacity: .65; cursor: wait; }
  .hata { font-size: 12.5px; color: #fda4af; background: rgba(244,63,94,.12); border: 1px solid rgba(244,63,94,.3); padding: 10px 12px; border-radius: 9px; display: none; }
</style>
</head>
<body>
<div class="kart">
  <div class="ust">
    <img src="data:image/png;base64,%s" alt="AND">
    <div>
      <h1>AND <span class="surum">%s</span></h1>
      <p class="alt">%s</p>
    </div>
  </div>
  <div class="secenekler">
    <label><input type="checkbox" id="masaustu" checked> <span>%s</span></label>
    <label><input type="checkbox" id="baslangic" %s> <span>%s</span></label>
  </div>
  <div class="hata" id="hata"></div>
  <button id="kur">%s</button>
</div>
<script>
const btn = document.getElementById('kur');
const hata = document.getElementById('hata');
btn.addEventListener('click', async () => {
  btn.disabled = true;
  btn.textContent = %q;
  hata.style.display = 'none';
  try {
    const r = await fetch('/kur', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-AND-KUR': %q },
      body: JSON.stringify({
        masaustu: document.getElementById('masaustu').checked,
        baslangic: document.getElementById('baslangic').checked
      })
    });
    const d = await r.json();
    if (!r.ok || d.hata) throw new Error(d.hata || 'Kurulum hatası');
  } catch (e) {
    hata.textContent = e.message;
    hata.style.display = 'block';
    btn.disabled = false;
    btn.textContent = %q;
  }
});
</script>
</body>
</html>`,
		html.EscapeString(dil.Etkin()),
		html.EscapeString(dil.T("AND Kurulum")),
		logoB64,
		html.EscapeString(surum),
		html.EscapeString(dil.T("Klasörlerle uğraşmadan tek tıkla bilgisayarına uygulama olarak kur.")),
		html.EscapeString(dil.T("Masaüstüne kısayol ekle")),
		ternary(d.Baslangic, "checked", ""),
		html.EscapeString(dil.T("Bilgisayar açıldığında başlat")),
		html.EscapeString(dugme),
		dil.T("Kuruluyor…"),
		kod,
		dugme,
	)
}

func ternary(ok bool, a, b string) string {
	if ok {
		return a
	}
	return b
}
