package masaustu

// webui.go — .and eklentilerinin isteğe bağlı zengin HTML/CSS/JS arayüzü
// (/assets/ui/) ve AND aracılı güvenli dosya aç/kaydet köprüsü.
//
// Güvenlik sınırları:
//   - Eklenti HTML/JS varlıkları <iframe sandbox="allow-scripts"> içinde
//     (allow-same-origin OLMADAN, opak "null" kökenle) çalışır; AND çerezine,
//     localStorage'ına, DOM'una ve /api/* uç noktalarına erişemez.
//   - Sunulan varlıklarda sıkı CSP vardır: connect-src 'none' (ağ erişimi
//     sıfır), frame-ancestors 'self', yalnızca kendi token yolundaki dosyalar.
//   - İletişim yalnızca window.postMessage ↔ AND ana kabuğu ↔ plugin.wasm
//     üzerinden akar; tema değişkenleri, dil ve güvenli dosya seçici de
//     bu köprüyle sunulur.

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/lucian95511/and/arayuz"
	"github.com/lucian95511/and/dil"
	"github.com/lucian95511/and/pluginui"
)

const eklentiWebSDKJS = `(function(){
  "use strict";
  var msgListeners = [];
  var pendingMsgs = [];
  var themeListeners = [];
  var langListeners = [];
  var langKnown = false;
  var fileWaiters = Object.create(null);
  var reqSeq = 0;
  var currentLang = "tr";
  var lastTheme = null;

  function applyVars(vars) {
    if (!vars || typeof vars !== "object") return;
    var st = document.documentElement && document.documentElement.style;
    if (!st) return;
    var keys = Object.keys(vars);
    for (var i = 0; i < keys.length; i++) {
      var k = keys[i];
      if (k.indexOf("--") === 0 && typeof vars[k] === "string") {
        st.setProperty(k, vars[k]);
      }
    }
  }

  function encodeTextBase64(text) {
    var bytes = new TextEncoder().encode(String(text));
    var parcalar = [];
    for (var i = 0; i < bytes.length; i += 0x8000) {
      parcalar.push(String.fromCharCode.apply(null, bytes.subarray(i, i + 0x8000)));
    }
    return btoa(parcalar.join(""));
  }

  window.addEventListener("message", function(ev) {
    if (ev.source !== window.parent) return;
    var d = ev.data;
    if (!d || typeof d !== "object" || d.andBridge !== 1) return;
    if (d.tur === "mesaj") {
      if (msgListeners.length === 0) {
        if (pendingMsgs.length >= 64) pendingMsgs.shift();
        pendingMsgs.push(d.veri);
        return;
      }
      for (var i = 0; i < msgListeners.length; i++) {
        try { msgListeners[i](d.veri); } catch (_) {}
      }
    } else if (d.tur === "tema") {
      var langChanged = false;
      if (typeof d.dil === "string" && d.dil) {
        langChanged = !langKnown || d.dil !== currentLang;
        currentLang = d.dil;
        langKnown = true;
      }
      applyVars(d.degiskenler);
      lastTheme = { degiskenler: d.degiskenler || {}, dil: currentLang };
      for (var j = 0; j < themeListeners.length; j++) {
        try { themeListeners[j](lastTheme); } catch (_) {}
      }
      for (var l = 0; langChanged && l < langListeners.length; l++) {
        try { langListeners[l](currentLang); } catch (_) {}
      }
    } else if (d.tur === "dosyaSonuc" && d.istekId && fileWaiters[d.istekId]) {
      var resolve = fileWaiters[d.istekId];
      delete fileWaiters[d.istekId];
      resolve(d.sonuc || { iptal: true });
    }
  });

  window.AND = Object.freeze({
    send: function(veri) {
      window.parent.postMessage({ andBridge: 1, tur: "mesaj", veri: veri }, "*");
    },
    onMessage: function(fn) {
      if (typeof fn !== "function") return function() {};
      msgListeners.push(fn);
      if (pendingMsgs.length > 0) {
        var bekleyen = pendingMsgs.splice(0, pendingMsgs.length);
        for (var k = 0; k < bekleyen.length; k++) {
          try { fn(bekleyen[k]); } catch (_) {}
        }
      }
      return function() {
        var idx = msgListeners.indexOf(fn);
        if (idx >= 0) msgListeners.splice(idx, 1);
      };
    },
    onTheme: function(fn) {
      if (typeof fn !== "function") return function() {};
      themeListeners.push(fn);
      if (lastTheme) {
        try { fn(lastTheme); } catch (_) {}
      }
      return function() {
        var idx = themeListeners.indexOf(fn);
        if (idx >= 0) themeListeners.splice(idx, 1);
      };
    },
    onLang: function(fn) {
      if (typeof fn !== "function") return function() {};
      langListeners.push(fn);
      if (langKnown) {
        try { fn(currentLang); } catch (_) {}
      }
      return function() {
        var idx = langListeners.indexOf(fn);
        if (idx >= 0) langListeners.splice(idx, 1);
      };
    },
    openFile: function(opts) {
      opts = opts || {};
      var id = "f" + (++reqSeq) + "_" + Date.now();
      return new Promise(function(resolve) {
        fileWaiters[id] = resolve;
        window.parent.postMessage({
          andBridge: 1,
          tur: "dosyaAc",
          istekId: id,
          baslik: typeof opts.title === "string" ? opts.title : (typeof opts.baslik === "string" ? opts.baslik : ""),
          kabul: typeof opts.accept === "string" ? opts.accept : (typeof opts.kabul === "string" ? opts.kabul : ""),
          enBuyuk: typeof opts.maxBytes === "number" ? opts.maxBytes : (typeof opts.enBuyuk === "number" ? opts.enBuyuk : 0)
        }, "*");
      });
    },
    saveFile: function(opts) {
      opts = opts || {};
      var b64 = typeof opts.base64 === "string" ? opts.base64 : (typeof opts.veriBase64 === "string" ? opts.veriBase64 : "");
      if (!b64 && typeof opts.text === "string") b64 = encodeTextBase64(opts.text);
      window.parent.postMessage({
        andBridge: 1,
        tur: "dosyaKaydet",
        ad: typeof opts.name === "string" ? opts.name : (typeof opts.ad === "string" ? opts.ad : "dosya.bin"),
        turMime: typeof opts.mime === "string" ? opts.mime : (typeof opts.turMime === "string" ? opts.turMime : "application/octet-stream"),
        veriBase64: b64
      }, "*");
    },
    notify: function(metin, durum) {
      window.parent.postMessage({
        andBridge: 1,
        tur: "bildirim",
        metin: String(metin || ""),
        durum: String(durum || "bilgi")
      }, "*");
    },
    copy: function(metin) {
      window.parent.postMessage({ andBridge: 1, tur: "kopyala", metin: String(metin == null ? "" : metin) }, "*");
    },
    lang: function() { return currentLang; }
  });

  window.parent.postMessage({ andBridge: 1, tur: "hazir" }, "*");
})();
`

var webUIMimeTurleri = map[string]string{
	".html":  "text/html; charset=utf-8",
	".htm":   "text/html; charset=utf-8",
	".js":    "application/javascript; charset=utf-8",
	".mjs":   "application/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json; charset=utf-8",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".webp":  "image/webp",
	".gif":   "image/gif",
	".ico":   "image/x-icon",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".txt":   "text/plain; charset=utf-8",
}

func (u *Uygulama) eklentiUIHizmeti(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	yol := r.PathValue("yol")
	o := u.arayuz.uiTokenBul(token)
	uiDizin := ""
	if o != nil {
		uiDizin = o.webUIDizinAl()
	}
	if o == nil || o.bittiMi() || uiDizin == "" {
		http.NotFound(w, r)
		return
	}
	if yol == "" || strings.Contains(yol, "\\") || strings.ContainsRune(yol, 0) || strings.HasPrefix(yol, "/") {
		http.NotFound(w, r)
		return
	}
	temizYol := path.Clean(yol)
	if temizYol == "" || temizYol == "." || temizYol == ".." || strings.HasPrefix(temizYol, "../") || strings.HasPrefix(temizYol, "/") {
		http.NotFound(w, r)
		return
	}

	b := w.Header()
	// İzin verilen kaynaklar yalnızca bu eklenti oturumunun token'lı yolu;
	// HTTP CSP düzeyinde de `sandbox allow-scripts` zorlanır ki üst düzey açılışta
	// bile aynı-köken çerezi/localStorage erişimi tamamen imkânsız kalsın.
	ext := strings.ToLower(path.Ext(temizYol))
	prefix := "http://" + u.sv.adres + "/eklenti-ui/" + token + "/"
	var csp string
	if ext == ".svg" {
		csp = "default-src 'none'; style-src 'unsafe-inline'; sandbox; frame-ancestors 'self'"
	} else {
		csp = "default-src 'none'; " +
			"script-src " + prefix + " 'unsafe-inline'; " +
			"style-src " + prefix + " 'unsafe-inline'; " +
			"img-src " + prefix + " data: blob:; " +
			"font-src " + prefix + " data:; " +
			"media-src " + prefix + " data: blob:; " +
			"connect-src 'none'; worker-src 'none'; child-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'; sandbox allow-scripts"
	}
	b.Set("Content-Security-Policy", csp)
	b.Set("X-Frame-Options", "SAMEORIGIN")
	b.Set("Cross-Origin-Resource-Policy", "cross-origin")
	b.Set("Cross-Origin-Opener-Policy", "same-origin")

	if temizYol == "_and/sdk.js" {
		b.Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write([]byte(eklentiWebSDKJS))
		return
	}

	root, err := os.OpenRoot(uiDizin)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()

	f, err := root.Open(filepath.FromSlash(temizYol))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 16<<20 {
		http.NotFound(w, r)
		return
	}
	// OS kayıt defteri / sistem MIME eşlemesine güvenmeyip yalnızca güvenli
	// sabit web MIME listesi kullanılır; bilinmeyen türler octet-stream olur.
	ct := webUIMimeTurleri[ext]
	if ct == "" {
		ct = "application/octet-stream"
	}
	b.Set("Content-Type", ct)
	http.ServeContent(w, r, st.Name(), st.ModTime(), f)
}

func (u *Uygulama) arayuzWebMesaj(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		ID   string          `json:"id"`
		Veri json.RawMessage `json:"veri"`
	}
	if jsonOku(r, &istek) != nil || len(istek.Veri) == 0 || !json.Valid(istek.Veri) {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if len(istek.Veri) > arayuz.WebMesajSiniri {
		hataYaz(w, http.StatusRequestEntityTooLarge, dil.T("Web UI mesajı çok büyük."))
		return
	}
	o := u.arayuz.bul(istek.ID)
	if o == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	err := o.gonder(arayuz.AndMesaji{Tur: arayuz.TurWebMesaj, Veri: istek.Veri})
	switch {
	case errors.Is(err, errEklentiYanitVermiyor) && !o.bittiMi():
		hataYaz(w, http.StatusServiceUnavailable, dil.T("Eklenti yanıt vermiyor."))
		return
	case err != nil || o.bittiMi():
		hataYaz(w, http.StatusConflict, dil.T("Eklenti kapandı."))
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

func (u *Uygulama) arayuzDosyaSonuc(w http.ResponseWriter, r *http.Request) {
	var istek struct {
		ID         string `json:"id"`
		IstekID    string `json:"istekId"`
		Ad         string `json:"ad"`
		TurMime    string `json:"turMime"`
		Boyut      int64  `json:"boyut"`
		VeriBase64 string `json:"veriBase64"`
		Iptal      bool   `json:"iptal"`
		Hata       string `json:"hata"`
	}
	if jsonOku(r, &istek) != nil || istek.ID == "" {
		hataYaz(w, http.StatusBadRequest, "")
		return
	}
	if !istek.Iptal && istek.Hata == "" && istek.VeriBase64 != "" {
		ham, err := base64.StdEncoding.DecodeString(istek.VeriBase64)
		if err != nil {
			hataYaz(w, http.StatusBadRequest, "")
			return
		}
		if len(ham) > arayuz.DosyaSecSiniri {
			hataYaz(w, http.StatusRequestEntityTooLarge, dil.T("Seçilen dosya çok büyük."))
			return
		}
	}
	o := u.arayuz.bul(istek.ID)
	if o == nil {
		hataYaz(w, http.StatusNotFound, "")
		return
	}
	err := o.gonder(arayuz.AndMesaji{
		Tur: "dosyaSecildi",
		Dosya: &arayuz.DosyaSecildi{
			ID:         sinirliSafe(istek.IstekID, 128),
			Ad:         sinirliSafe(istek.Ad, 128),
			TurMime:    sinirliSafe(istek.TurMime, 96),
			Boyut:      istek.Boyut,
			VeriBase64: istek.VeriBase64,
			Iptal:      istek.Iptal,
			Hata:       sinirliSafe(istek.Hata, 256),
		},
	})
	switch {
	case errors.Is(err, errEklentiYanitVermiyor) && !o.bittiMi():
		hataYaz(w, http.StatusServiceUnavailable, dil.T("Eklenti yanıt vermiyor."))
		return
	case err != nil || o.bittiMi():
		hataYaz(w, http.StatusConflict, dil.T("Eklenti kapandı."))
		return
	}
	jsonYaz(w, map[string]bool{"tamam": true})
}

func sinirliSafe(s string, maxRune int) string {
	temiz := strings.TrimSpace(pluginui.Safe(s))
	if r := []rune(temiz); len(r) > maxRune {
		return strings.TrimSpace(string(r[:maxRune]))
	}
	return temiz
}
