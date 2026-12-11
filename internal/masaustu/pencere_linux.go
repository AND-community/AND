//go:build linux && !android

package masaustu

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
)

// MevcutPencereyiGoster, Linux'ta yerel pencere tek süreçte yönetildiği için
// false döner.
func MevcutPencereyiGoster() bool { return false }

// tarayicidaAc, adresi varsayılan sistem tarayıcısında açar.
func tarayicidaAc(adres string) error {
	cmd := exec.Command("xdg-open", adres)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// pencereAc, Linux'ta önce CGo'suz GTK3 + WebKit2GTK yerli penceresini dener;
// kütüphane ya da grafik oturum yoksa Chromium --app penceresine düşer.
func pencereAc(adres, veriDizini string, zemin [3]uint8) (pencere, error) {
	if p, err := webkitPencereAc(adres, veriDizini, zemin); err == nil {
		return p, nil
	}
	return tarayiciUygulamaPenceresiAc(adres, veriDizini)
}

type gdkRGBA struct {
	Red   float64
	Green float64
	Blue  float64
	Alpha float64
}

type webkitBaglama struct {
	gSetPrgname               func(string)
	gSetApplicationName       func(string)
	gIdleAdd                  func(fn, data uintptr) uint32
	gSignalConnectData        func(instance uintptr, signal string, handler, data, destroy uintptr, flags uint32) uintptr
	gdkSetProgramClass        func(string)
	gdkScreenGetDefault       func() uintptr
	gtkInitCheck              func(argc, argv uintptr) int32
	gtkWindowNew              func(kind int32) uintptr
	gtkWindowSetTitle         func(win uintptr, title string)
	gtkWindowSetDefaultSize   func(win uintptr, w, h int32)
	gtkWindowMaximize         func(win uintptr)
	gtkWindowSetIconFromFile  func(win uintptr, file string, errPtr uintptr) int32
	gtkWindowPresent          func(win uintptr)
	gtkContainerAdd           func(container, widget uintptr)
	gtkWidgetShowAll          func(widget uintptr)
	gtkWidgetDestroy          func(widget uintptr)
	gtkMain                   func()
	gtkMainQuit               func()
	gtkCSSProviderNew         func() uintptr
	gtkCSSProviderLoadData    func(prov uintptr, data string, length int, errPtr uintptr) int32
	gtkStyleAddProviderScreen func(screen, prov uintptr, priority uint32)
	webkitWebViewNew          func() uintptr
	webkitWebViewLoadURI      func(view uintptr, uri string)
	webkitWebViewSetBGColor   func(view uintptr, rgba *gdkRGBA)
	webkitWebViewGetSettings  func(view uintptr) uintptr
	webkitSettingsDevExtras   func(settings uintptr, enabled int32)
	webkitSettingsSmooth      func(settings uintptr, enabled int32)
}

type webkitIs struct {
	adres      string
	veriDizini string
	zemin      [3]uint8
	sonuc      chan webkitBaslatSonuc
}

type webkitBaslatSonuc struct {
	p   *webkitPencere
	err error
}

type webkitPencere struct {
	id        uintptr
	win       uintptr
	b         *webkitBaglama
	kapandiCh chan struct{}
	kapandiO  sync.Once
	kapatOnce sync.Once
	kapali    atomic.Bool
}

var (
	wkBagOnce sync.Once
	wkBag     *webkitBaglama
	wkBagErr  error

	wkLoopOnce sync.Once
	wkIsler    chan webkitIs

	wkPencereMu  sync.Mutex
	wkPencereSay uintptr
	wkPencereler = map[uintptr]*webkitPencere{}

	wkDestroyCB     uintptr
	wkIdlePresentCB uintptr
	wkIdleDestroyCB uintptr
)

func webkitKutuphaneYukle() (*webkitBaglama, error) {
	wkBagOnce.Do(func() {
		gobject, err := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			wkBagErr = err
			return
		}
		glib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			wkBagErr = err
			return
		}
		gdk, err := purego.Dlopen("libgdk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			wkBagErr = err
			return
		}
		gtk, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			wkBagErr = err
			return
		}
		webkit, err := purego.Dlopen("libwebkit2gtk-4.1.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			webkit, err = purego.Dlopen("libwebkit2gtk-4.0.so.37", purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				wkBagErr = err
				return
			}
		}

		b := &webkitBaglama{}
		purego.RegisterLibFunc(&b.gSetPrgname, glib, "g_set_prgname")
		purego.RegisterLibFunc(&b.gSetApplicationName, glib, "g_set_application_name")
		purego.RegisterLibFunc(&b.gIdleAdd, glib, "g_idle_add")
		purego.RegisterLibFunc(&b.gSignalConnectData, gobject, "g_signal_connect_data")
		purego.RegisterLibFunc(&b.gdkSetProgramClass, gdk, "gdk_set_program_class")
		purego.RegisterLibFunc(&b.gdkScreenGetDefault, gdk, "gdk_screen_get_default")
		purego.RegisterLibFunc(&b.gtkInitCheck, gtk, "gtk_init_check")
		purego.RegisterLibFunc(&b.gtkWindowNew, gtk, "gtk_window_new")
		purego.RegisterLibFunc(&b.gtkWindowSetTitle, gtk, "gtk_window_set_title")
		purego.RegisterLibFunc(&b.gtkWindowSetDefaultSize, gtk, "gtk_window_set_default_size")
		purego.RegisterLibFunc(&b.gtkWindowMaximize, gtk, "gtk_window_maximize")
		purego.RegisterLibFunc(&b.gtkWindowSetIconFromFile, gtk, "gtk_window_set_icon_from_file")
		purego.RegisterLibFunc(&b.gtkWindowPresent, gtk, "gtk_window_present")
		purego.RegisterLibFunc(&b.gtkContainerAdd, gtk, "gtk_container_add")
		purego.RegisterLibFunc(&b.gtkWidgetShowAll, gtk, "gtk_widget_show_all")
		purego.RegisterLibFunc(&b.gtkWidgetDestroy, gtk, "gtk_widget_destroy")
		purego.RegisterLibFunc(&b.gtkMain, gtk, "gtk_main")
		purego.RegisterLibFunc(&b.gtkMainQuit, gtk, "gtk_main_quit")
		purego.RegisterLibFunc(&b.gtkCSSProviderNew, gtk, "gtk_css_provider_new")
		purego.RegisterLibFunc(&b.gtkCSSProviderLoadData, gtk, "gtk_css_provider_load_from_data")
		purego.RegisterLibFunc(&b.gtkStyleAddProviderScreen, gtk, "gtk_style_context_add_provider_for_screen")
		purego.RegisterLibFunc(&b.webkitWebViewNew, webkit, "webkit_web_view_new")
		purego.RegisterLibFunc(&b.webkitWebViewLoadURI, webkit, "webkit_web_view_load_uri")
		purego.RegisterLibFunc(&b.webkitWebViewSetBGColor, webkit, "webkit_web_view_set_background_color")
		purego.RegisterLibFunc(&b.webkitWebViewGetSettings, webkit, "webkit_web_view_get_settings")
		purego.RegisterLibFunc(&b.webkitSettingsDevExtras, webkit, "webkit_settings_set_enable_developer_extras")
		purego.RegisterLibFunc(&b.webkitSettingsSmooth, webkit, "webkit_settings_set_enable_smooth_scrolling")

		wkDestroyCB = purego.NewCallback(func(_ uintptr, id uintptr) {
			wkPencereMu.Lock()
			p := wkPencereler[id]
			delete(wkPencereler, id)
			wkPencereMu.Unlock()
			if p != nil {
				p.kapali.Store(true)
				p.kapandiO.Do(func() { close(p.kapandiCh) })
			}
			b.gtkMainQuit()
		})
		wkIdlePresentCB = purego.NewCallback(func(id uintptr) uintptr {
			wkPencereMu.Lock()
			p := wkPencereler[id]
			wkPencereMu.Unlock()
			if p != nil && !p.kapali.Load() && p.win != 0 {
				b.gtkWindowPresent(p.win)
			}
			return 0
		})
		wkIdleDestroyCB = purego.NewCallback(func(id uintptr) uintptr {
			wkPencereMu.Lock()
			p := wkPencereler[id]
			wkPencereMu.Unlock()
			if p != nil && !p.kapali.Load() && p.win != 0 {
				b.gtkWidgetDestroy(p.win)
			}
			return 0
		})

		wkBag = b
	})
	return wkBag, wkBagErr
}

func webkitDongusuBaslat() {
	wkLoopOnce.Do(func() {
		wkIsler = make(chan webkitIs)
		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			for is := range wkIsler {
				webkitIsCalistir(is)
			}
		}()
	})
}

func webkitIsCalistir(is webkitIs) {
	b, err := webkitKutuphaneYukle()
	if err != nil {
		is.sonuc <- webkitBaslatSonuc{err: err}
		return
	}
	b.gSetPrgname("and")
	b.gSetApplicationName("AND")
	if b.gtkInitCheck(0, 0) == 0 {
		is.sonuc <- webkitBaslatSonuc{err: errors.New("masaustu: GTK başlatılamadı")}
		return
	}
	b.gdkSetProgramClass("AND")

	win := b.gtkWindowNew(0) // GTK_WINDOW_TOPLEVEL
	if win == 0 {
		is.sonuc <- webkitBaslatSonuc{err: errors.New("masaustu: GTK penceresi oluşturulamadı")}
		return
	}
	b.gtkWindowSetTitle(win, "AND")
	b.gtkWindowSetDefaultSize(win, 1280, 820)
	b.gtkWindowMaximize(win)

	if simge := LogoBaytlari(); len(simge) > 0 && is.veriDizini != "" {
		_ = os.MkdirAll(is.veriDizini, 0o700)
		simgeYol := filepath.Join(is.veriDizini, "icon.png")
		if os.WriteFile(simgeYol, simge, 0o600) == nil {
			b.gtkWindowSetIconFromFile(win, simgeYol, 0)
		}
	}

	if screen := b.gdkScreenGetDefault(); screen != 0 {
		prov := b.gtkCSSProviderNew()
		if prov != 0 {
			css := fmt.Sprintf("window, webview { background-color: #%02x%02x%02x; }", is.zemin[0], is.zemin[1], is.zemin[2])
			b.gtkCSSProviderLoadData(prov, css, -1, 0)
			b.gtkStyleAddProviderScreen(screen, prov, 600)
		}
	}

	view := b.webkitWebViewNew()
	if view == 0 {
		b.gtkWidgetDestroy(win)
		is.sonuc <- webkitBaslatSonuc{err: errors.New("masaustu: WebKitWebView oluşturulamadı")}
		return
	}

	rgba := gdkRGBA{
		Red:   float64(is.zemin[0]) / 255.0,
		Green: float64(is.zemin[1]) / 255.0,
		Blue:  float64(is.zemin[2]) / 255.0,
		Alpha: 1.0,
	}
	b.webkitWebViewSetBGColor(view, &rgba)
	if settings := b.webkitWebViewGetSettings(view); settings != 0 {
		b.webkitSettingsSmooth(settings, 1)
		b.webkitSettingsDevExtras(settings, 0)
	}

	wkPencereMu.Lock()
	wkPencereSay++
	id := wkPencereSay
	p := &webkitPencere{
		id:        id,
		win:       win,
		b:         b,
		kapandiCh: make(chan struct{}),
	}
	wkPencereler[id] = p
	wkPencereMu.Unlock()

	b.gSignalConnectData(win, "destroy", wkDestroyCB, id, 0, 0)
	b.gtkContainerAdd(win, view)
	b.gtkWidgetShowAll(win)
	b.webkitWebViewLoadURI(view, is.adres)

	is.sonuc <- webkitBaslatSonuc{p: p}
	b.gtkMain()
}

func webkitPencereAc(adres, veriDizini string, zemin [3]uint8) (pencere, error) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil, errors.New("masaustu: grafik ekran (DISPLAY/WAYLAND_DISPLAY) yok")
	}
	if os.Getenv("WEBKIT_DISABLE_DMABUF_RENDERER") == "" {
		_ = os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
	}
	webkitDongusuBaslat()
	ch := make(chan webkitBaslatSonuc, 1)
	wkIsler <- webkitIs{
		adres:      adres,
		veriDizini: veriDizini,
		zemin:      zemin,
		sonuc:      ch,
	}
	sonuc := <-ch
	if sonuc.err != nil {
		return nil, sonuc.err
	}
	return sonuc.p, nil
}

func (p *webkitPencere) kapandi() <-chan struct{} { return p.kapandiCh }

func (p *webkitPencere) kapat() {
	if p.kapali.Load() || p.b == nil {
		return
	}
	p.kapatOnce.Do(func() {
		p.b.gIdleAdd(wkIdleDestroyCB, p.id)
	})
	select {
	case <-p.kapandiCh:
	case <-time.After(1 * time.Second):
	}
}

func (p *webkitPencere) oneGetir() {
	if p.kapali.Load() || p.b == nil {
		return
	}
	p.b.gIdleAdd(wkIdlePresentCB, p.id)
}
