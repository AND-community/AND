//go:build linux && !android

package masaustu

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/lucian95511/and/dil"
)

const (
	gTypeBoolean                 uintptr = 20
	wkPolicyDecisionNewWindow    uint32  = 1
	appIndicatorCategoryApp      int32   = 0
	appIndicatorStatusPassive    int32   = 0
	appIndicatorStatusActive     int32   = 1
	linuxEnAzGenislik            int32   = 860
	linuxEnAzYukseklik           int32   = 560
)

// MevcutPencereyiGoster, Linux'ta tek örnek pencere odaklama loopback devir
// dosyası üzerinden yapılır (bkz. MevcutPencereyiGosterDizinde).
func MevcutPencereyiGoster() bool { return false }

var linuxTarayiciAcicilar = [][]string{
	{"xdg-open"},
	{"gio", "open"},
	{"sensible-browser"},
	{"x-www-browser"},
}

func linuxTarayiciAciciSec(lookPath func(string) (string, error)) (string, []string, bool) {
	for _, aday := range linuxTarayiciAcicilar {
		if yol, err := lookPath(aday[0]); err == nil && yol != "" {
			return yol, aday[1:], true
		}
	}
	return "", nil, false
}

// tarayicidaAc, adresi varsayılan sistem tarayıcısında açar.
func tarayicidaAc(adres string) error {
	var sonErr error
	for _, aday := range linuxTarayiciAcicilar {
		yol, err := exec.LookPath(aday[0])
		if err != nil {
			continue
		}
		args := append(append([]string(nil), aday[1:]...), adres)
		cmd := exec.Command(yol, args...)
		if err := cmd.Start(); err != nil {
			sonErr = err
			continue
		}
		go func() { _ = cmd.Wait() }()
		return nil
	}
	if sonErr != nil {
		return sonErr
	}
	return errors.New("masaustu: tarayıcı açıcı (xdg-open/gio/sensible-browser) bulunamadı")
}

// pencereAc, Linux'ta önce CGo'suz GTK3 + WebKit2GTK yerli penceresini dener;
// kütüphane ya da grafik oturum yoksa Chromium --app penceresine düşer.
func pencereAc(adres, veriDizini string, zemin [3]uint8) (pencere, error) {
	if p, err := webkitPencereAc(adres, veriDizini, zemin); err == nil {
		return p, nil
	}
	return tarayiciUygulamaPenceresiAc(adres, veriDizini)
}

func koyuTemaTercihMi(zemin [3]uint8) bool {
	parlaklik := (299*int(zemin[0]) + 587*int(zemin[1]) + 114*int(zemin[2])) / 1000
	return parlaklik < 128
}

type gdkRGBA struct {
	Red   float64
	Green float64
	Blue  float64
	Alpha float64
}

type gValue struct {
	typ  uintptr
	data [2]uint64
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
	gtkWidgetSetSizeRequest   func(widget uintptr, w, h int32)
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

	// İsteğe bağlı koyu tema (GTK Settings + GObject non-variadic property setter)
	koyuTemaVar            bool
	gtkSettingsGetDefault  func() uintptr
	gObjectSetProperty     func(obj uintptr, name string, val *gValue)
	gValueInit             func(val *gValue, gtype uintptr) uintptr
	gValueSetBoolean       func(val *gValue, v int32)
	gValueUnset            func(val *gValue)

	// İsteğe bağlı dış bağlantı yönlendirmesi (decide-policy)
	disBaglantiVar                  bool
	wkNavDecisionGetAction          func(decision uintptr) uintptr
	wkNavActionGetRequest           func(action uintptr) uintptr
	wkURIRequestGetURI              func(req uintptr) string
	wkPolicyDecisionIgnore          func(decision uintptr)

	// İsteğe bağlı sistem tepsisi (AppIndicator3)
	tepsiDestekli            bool
	gtkWidgetHide            func(widget uintptr)
	gtkMenuNew               func() uintptr
	gtkMenuItemNewWithLabel  func(label string) uintptr
	gtkSeparatorMenuItemNew  func() uintptr
	gtkMenuShellAppend       func(shell, child uintptr)
	appIndicatorNew          func(id, iconName string, category int32) uintptr
	appIndicatorSetStatus    func(ind uintptr, status int32)
	appIndicatorSetIconFull  func(ind uintptr, iconName, iconDesc string)
	appIndicatorSetTitle     func(ind uintptr, title string)
	appIndicatorSetMenu      func(ind, menu uintptr)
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
	id            uintptr
	win           uintptr
	indicator     uintptr
	tepsiDestekli bool
	tepsiVar      bool // yalnızca GTK iş parçacığında okunur/yazılır
	arkaPlan      atomic.Bool
	zorlaKapat    atomic.Bool
	b             *webkitBaglama
	kapandiCh     chan struct{}
	kapandiO      sync.Once
	kapatOnce     sync.Once
	kapali        atomic.Bool
}

var (
	_ arkaPlanPenceresi = (*webkitPencere)(nil)
	_ arkaPlanKontrollu = (*webkitPencere)(nil)
)

var (
	wkBagOnce sync.Once
	wkBag     *webkitBaglama
	wkBagErr  error

	wkGTKInitOnce sync.Once
	wkGTKInitOK   bool

	wkLoopOnce sync.Once
	wkIsler    chan webkitIs

	wkPencereMu  sync.Mutex
	wkPencereSay uintptr
	wkPencereler = map[uintptr]*webkitPencere{}

	wkDestroyCB     uintptr
	wkDeleteCB      uintptr
	wkDecideCB      uintptr
	wkIdlePresentCB uintptr
	wkIdleDestroyCB uintptr
	wkIdleTepsiCB   uintptr
	wkMenuAcCB      uintptr
	wkMenuCikCB     uintptr
)

func kaydetOpsiyonel(fptr any, handle uintptr, ad string) bool {
	if _, err := purego.Dlsym(handle, ad); err != nil {
		return false
	}
	purego.RegisterLibFunc(fptr, handle, ad)
	return true
}

func tepsiKutuphaneYukle() (uintptr, error) {
	for _, ad := range []string{"libayatana-appindicator3.so.1", "libappindicator3.so.1"} {
		if h, err := purego.Dlopen(ad, purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
			return h, nil
		}
	}
	return 0, errors.New("appindicator3 bulunamadı")
}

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

		kaydetOpsiyonel(&b.gtkWidgetSetSizeRequest, gtk, "gtk_widget_set_size_request")

		b.koyuTemaVar = kaydetOpsiyonel(&b.gtkSettingsGetDefault, gtk, "gtk_settings_get_default") &&
			kaydetOpsiyonel(&b.gObjectSetProperty, gobject, "g_object_set_property") &&
			kaydetOpsiyonel(&b.gValueInit, gobject, "g_value_init") &&
			kaydetOpsiyonel(&b.gValueSetBoolean, gobject, "g_value_set_boolean") &&
			kaydetOpsiyonel(&b.gValueUnset, gobject, "g_value_unset")

		b.disBaglantiVar = kaydetOpsiyonel(&b.wkNavDecisionGetAction, webkit, "webkit_navigation_policy_decision_get_navigation_action") &&
			kaydetOpsiyonel(&b.wkNavActionGetRequest, webkit, "webkit_navigation_action_get_request") &&
			kaydetOpsiyonel(&b.wkURIRequestGetURI, webkit, "webkit_uri_request_get_uri") &&
			kaydetOpsiyonel(&b.wkPolicyDecisionIgnore, webkit, "webkit_policy_decision_ignore")

		if ind, ierr := tepsiKutuphaneYukle(); ierr == nil {
			b.tepsiDestekli = kaydetOpsiyonel(&b.gtkWidgetHide, gtk, "gtk_widget_hide") &&
				kaydetOpsiyonel(&b.gtkMenuNew, gtk, "gtk_menu_new") &&
				kaydetOpsiyonel(&b.gtkMenuItemNewWithLabel, gtk, "gtk_menu_item_new_with_label") &&
				kaydetOpsiyonel(&b.gtkSeparatorMenuItemNew, gtk, "gtk_separator_menu_item_new") &&
				kaydetOpsiyonel(&b.gtkMenuShellAppend, gtk, "gtk_menu_shell_append") &&
				kaydetOpsiyonel(&b.appIndicatorNew, ind, "app_indicator_new") &&
				kaydetOpsiyonel(&b.appIndicatorSetStatus, ind, "app_indicator_set_status") &&
				kaydetOpsiyonel(&b.appIndicatorSetIconFull, ind, "app_indicator_set_icon_full") &&
				kaydetOpsiyonel(&b.appIndicatorSetTitle, ind, "app_indicator_set_title") &&
				kaydetOpsiyonel(&b.appIndicatorSetMenu, ind, "app_indicator_set_menu")
		}

		bul := func(id uintptr) *webkitPencere {
			wkPencereMu.Lock()
			p := wkPencereler[id]
			wkPencereMu.Unlock()
			return p
		}

		wkDestroyCB = purego.NewCallback(func(_ uintptr, id uintptr) {
			wkPencereMu.Lock()
			p := wkPencereler[id]
			delete(wkPencereler, id)
			wkPencereMu.Unlock()
			if p != nil {
				if p.indicator != 0 && b.appIndicatorSetStatus != nil {
					b.appIndicatorSetStatus(p.indicator, appIndicatorStatusPassive)
				}
				p.tepsiVar = false
				p.kapali.Store(true)
				p.kapandiO.Do(func() { close(p.kapandiCh) })
			}
			b.gtkMainQuit()
		})
		wkDeleteCB = purego.NewCallback(func(_ uintptr, _ uintptr, id uintptr) uintptr {
			p := bul(id)
			if p != nil && p.arkaPlan.Load() && !p.zorlaKapat.Load() && p.tepsiVar && b.gtkWidgetHide != nil {
				b.gtkWidgetHide(p.win)
				return 1
			}
			return 0
		})
		wkDecideCB = purego.NewCallback(func(_ uintptr, decision uintptr, decisionType uint32, _ uintptr) uintptr {
			if decisionType != wkPolicyDecisionNewWindow || !b.disBaglantiVar || decision == 0 {
				return 0
			}
			action := b.wkNavDecisionGetAction(decision)
			if action == 0 {
				return 0
			}
			req := b.wkNavActionGetRequest(action)
			if req == 0 {
				return 0
			}
			uri := b.wkURIRequestGetURI(req)
			if strings.HasPrefix(uri, "http://") || strings.HasPrefix(uri, "https://") {
				b.wkPolicyDecisionIgnore(decision)
				go func(u string) { _ = tarayicidaAc(u) }(uri)
				return 1
			}
			return 0
		})
		wkIdlePresentCB = purego.NewCallback(func(id uintptr) uintptr {
			if p := bul(id); p != nil && !p.kapali.Load() && p.win != 0 {
				b.gtkWidgetShowAll(p.win)
				b.gtkWindowPresent(p.win)
			}
			return 0
		})
		wkIdleDestroyCB = purego.NewCallback(func(id uintptr) uintptr {
			if p := bul(id); p != nil && !p.kapali.Load() && p.win != 0 {
				if p.indicator != 0 && b.appIndicatorSetStatus != nil {
					b.appIndicatorSetStatus(p.indicator, appIndicatorStatusPassive)
				}
				p.tepsiVar = false
				b.gtkWidgetDestroy(p.win)
			}
			return 0
		})
		wkIdleTepsiCB = purego.NewCallback(func(id uintptr) uintptr {
			p := bul(id)
			if p == nil || p.kapali.Load() || p.indicator == 0 || b.appIndicatorSetStatus == nil {
				return 0
			}
			if p.arkaPlan.Load() && !p.zorlaKapat.Load() {
				b.appIndicatorSetStatus(p.indicator, appIndicatorStatusActive)
				p.tepsiVar = true
			} else {
				b.appIndicatorSetStatus(p.indicator, appIndicatorStatusPassive)
				p.tepsiVar = false
			}
			return 0
		})
		wkMenuAcCB = purego.NewCallback(func(_ uintptr, id uintptr) {
			if p := bul(id); p != nil && !p.kapali.Load() && p.win != 0 {
				b.gtkWidgetShowAll(p.win)
				b.gtkWindowPresent(p.win)
			}
		})
		wkMenuCikCB = purego.NewCallback(func(_ uintptr, id uintptr) {
			if p := bul(id); p != nil && !p.kapali.Load() && p.win != 0 {
				p.zorlaKapat.Store(true)
				if p.indicator != 0 && b.appIndicatorSetStatus != nil {
					b.appIndicatorSetStatus(p.indicator, appIndicatorStatusPassive)
				}
				p.tepsiVar = false
				b.gtkWidgetDestroy(p.win)
			}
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
	wkGTKInitOnce.Do(func() {
		b.gSetPrgname("and")
		b.gSetApplicationName("AND")
		wkGTKInitOK = b.gtkInitCheck(0, 0) != 0
		if wkGTKInitOK {
			b.gdkSetProgramClass("AND")
		}
	})
	if !wkGTKInitOK {
		is.sonuc <- webkitBaslatSonuc{err: errors.New("masaustu: GTK başlatılamadı")}
		return
	}

	if b.koyuTemaVar && koyuTemaTercihMi(is.zemin) {
		if ayarlar := b.gtkSettingsGetDefault(); ayarlar != 0 {
			var v gValue
			b.gValueInit(&v, gTypeBoolean)
			b.gValueSetBoolean(&v, 1)
			b.gObjectSetProperty(ayarlar, "gtk-application-prefer-dark-theme", &v)
			b.gValueUnset(&v)
		}
	}

	win := b.gtkWindowNew(0) // GTK_WINDOW_TOPLEVEL
	if win == 0 {
		is.sonuc <- webkitBaslatSonuc{err: errors.New("masaustu: GTK penceresi oluşturulamadı")}
		return
	}
	b.gtkWindowSetTitle(win, "AND")
	b.gtkWindowSetDefaultSize(win, 1280, 820)
	if b.gtkWidgetSetSizeRequest != nil {
		b.gtkWidgetSetSizeRequest(win, linuxEnAzGenislik, linuxEnAzYukseklik)
	}
	b.gtkWindowMaximize(win)

	simgeYol := ""
	if simge := LogoBaytlari(); len(simge) > 0 && is.veriDizini != "" {
		_ = os.MkdirAll(is.veriDizini, 0o700)
		yol := filepath.Join(is.veriDizini, "icon.png")
		if os.WriteFile(yol, simge, 0o600) == nil {
			simgeYol = yol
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
		id:            id,
		win:           win,
		tepsiDestekli: b.tepsiDestekli,
		b:             b,
		kapandiCh:     make(chan struct{}),
	}
	wkPencereler[id] = p
	wkPencereMu.Unlock()

	if b.tepsiDestekli {
		ikon := "and"
		if simgeYol != "" {
			ikon = simgeYol
		}
		if ind := b.appIndicatorNew("and-community", ikon, appIndicatorCategoryApp); ind != 0 {
			p.indicator = ind
			b.appIndicatorSetIconFull(ind, ikon, "AND")
			b.appIndicatorSetTitle(ind, "AND")
			if menu := b.gtkMenuNew(); menu != 0 {
				ac := b.gtkMenuItemNewWithLabel(dil.T("AND'ı aç"))
				ayir := b.gtkSeparatorMenuItemNew()
				cik := b.gtkMenuItemNewWithLabel(dil.T("Çıkış"))
				b.gSignalConnectData(ac, "activate", wkMenuAcCB, id, 0, 0)
				b.gSignalConnectData(cik, "activate", wkMenuCikCB, id, 0, 0)
				b.gtkMenuShellAppend(menu, ac)
				b.gtkMenuShellAppend(menu, ayir)
				b.gtkMenuShellAppend(menu, cik)
				b.gtkWidgetShowAll(menu)
				b.appIndicatorSetMenu(ind, menu)
			}
			b.appIndicatorSetStatus(ind, appIndicatorStatusPassive)
		} else {
			p.tepsiDestekli = false
		}
	}

	if b.disBaglantiVar {
		b.gSignalConnectData(view, "decide-policy", wkDecideCB, id, 0, 0)
	}
	b.gSignalConnectData(win, "delete-event", wkDeleteCB, id, 0, 0)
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

func (p *webkitPencere) arkaPlanDestekli() bool {
	return p != nil && p.tepsiDestekli && p.indicator != 0
}

func (p *webkitPencere) arkaPlandaTut(etkin bool) {
	if p == nil || p.b == nil || !p.tepsiDestekli {
		return
	}
	p.arkaPlan.Store(etkin)
	if !p.kapali.Load() && p.indicator != 0 {
		p.b.gIdleAdd(wkIdleTepsiCB, p.id)
	}
}

func (p *webkitPencere) kapat() {
	if p == nil {
		return
	}
	p.zorlaKapat.Store(true)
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
	if p == nil || p.kapali.Load() || p.b == nil {
		return
	}
	p.b.gIdleAdd(wkIdlePresentCB, p.id)
}
