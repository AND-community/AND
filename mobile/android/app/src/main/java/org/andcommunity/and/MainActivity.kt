package org.andcommunity.and

import android.Manifest
import android.annotation.SuppressLint
import android.content.ClipData
import android.content.ClipboardManager
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.ServiceConnection
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.Color
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.IBinder
import android.provider.OpenableColumns
import android.provider.Settings
import android.view.View
import android.view.ViewGroup
import android.webkit.JavascriptInterface
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.FrameLayout
import android.widget.Toast
import androidx.activity.OnBackPressedCallback
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import org.json.JSONObject
import java.io.File

/**
 * AND mobil uygulamasının ana ekranı: AndService içindeki yerel 127.0.0.1
 * sunucusunu tam ekran WebView ile açar, dış bağlantıları sistem tarayıcısına
 * yönlendirir ve Android geri tuşunu AND arayüzüne iletir.
 */
class MainActivity : AppCompatActivity() {

    private lateinit var webView: WebView
    private var servis: AndService? = null
    private var bagli = false
    private var yuklenenAdres: String? = null
    private var sonKlavyeAcik = false
    @Volatile
    private var yerelSayfa = false
    private var bekleyenKaynak: String? = null
    private var bekleyenHedef: String? = null
    private var bekleyenId: String? = null

    /**
     * Yalnızca yerel AND arayüz sunucusundan (tam şema + 127.0.0.1 + port)
     * çağrılabilen Android köprüsü: pano kopyalama, dış bağlantıları tarayıcıda
     * açma, soğuk başlangıçta bildirim yönlendirmesi ve uygulamadan çıkış.
     */
    private inner class AndKopru {
        @JavascriptInterface
        fun kopyala(metin: String?): Boolean {
            if (!yerelSayfa || metin == null) return false
            runOnUiThread {
                val pano = getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager ?: return@runOnUiThread
                pano.setPrimaryClip(ClipData.newPlainText("AND", metin))
            }
            return true
        }

        @JavascriptInterface
        fun disariAc(adres: String?): Boolean {
            if (!yerelSayfa || adres.isNullOrBlank()) return false
            val uri = try { Uri.parse(adres.trim()) } catch (_: Exception) { return false }
            val sema = uri.scheme?.lowercase()
            if ((sema != "http" && sema != "https") || uri.host.isNullOrBlank() || !uri.userInfo.isNullOrEmpty()) return false
            runOnUiThread {
                try {
                    startActivity(Intent(Intent.ACTION_VIEW, uri))
                } catch (_: Exception) {
                }
            }
            return true
        }

        @JavascriptInterface
        fun hazir() {
            if (!yerelSayfa) return
            runOnUiThread { bekleyenBildirimiAc() }
        }

        @JavascriptInterface
        fun kapat() {
            if (!yerelSayfa) return
            runOnUiThread {
                stopService(Intent(this@MainActivity, AndService::class.java))
                finishAffinity()
            }
        }

        /** Web sitesi girişine karar verildi: AND bu giriş için açıldıysa tarayıcıya dön. */
        @JavascriptInterface
        fun girisTamam() {
            if (!yerelSayfa) return
            runOnUiThread {
                if (girisIcinAcildi) {
                    girisIcinAcildi = false
                    moveTaskToBack(true)
                }
            }
        }

        /** İndirilip doğrulanan AND Android APK güncelleme paketini sistem yükleyicisiyle açar. */
        @JavascriptInterface
        fun apkYukle(yol: String?): Boolean {
            if (!yerelSayfa || yol.isNullOrBlank()) return false
            val kok = File(filesDir, "and_veri/guncelleme").canonicalFile
            val hedef = File(yol).canonicalFile
            if (!hedef.path.startsWith(kok.path + File.separator) || !hedef.isFile) return false
            runOnUiThread { apkKurulumunuBaslat(hedef) }
            return true
        }

        /** Eklentiden gelen ve kullanıcının onayladığı dosyayı SAF üzerinden kaydeder. */
        @JavascriptInterface
        fun dosyaKaydet(ad: String?, turMime: String?, veriBase64: String?): Boolean {
            if (!yerelSayfa || veriBase64.isNullOrEmpty()) return false
            val baytlar = try {
                android.util.Base64.decode(veriBase64, android.util.Base64.DEFAULT)
            } catch (_: Exception) {
                return false
            }
            if (baytlar.size > (2 shl 20)) return false
            val temizAd = (ad ?: "dosya.bin")
                .replace(Regex("[\\x00-\\x1f\\x7f/\\\\:*?\"<>|]"), "_")
                .trim()
                .ifEmpty { "dosya.bin" }
                .take(128)
            val mime = turMime?.takeIf { Regex("^[\\w.+-]+/[\\w.+-]+$").matches(it) } ?: "application/octet-stream"
            runOnUiThread {
                bekleyenKayitBayt = baytlar
                val i = Intent(Intent.ACTION_CREATE_DOCUMENT).apply {
                    addCategory(Intent.CATEGORY_OPENABLE)
                    type = mime
                    putExtra(Intent.EXTRA_TITLE, temizAd)
                }
                try {
                    dosyaKaydedici.launch(i)
                } catch (_: Exception) {
                    bekleyenKayitBayt = null
                }
            }
            return true
        }
    }

    private var bekleyenKayitBayt: ByteArray? = null

    private val dosyaKaydedici = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult()
    ) { sonuc ->
        val veri = bekleyenKayitBayt
        bekleyenKayitBayt = null
        val uri = if (sonuc.resultCode == RESULT_OK) sonuc.data?.data else null
        if (veri != null && uri != null) {
            try {
                contentResolver.openOutputStream(uri)?.use { it.write(veri) }
            } catch (_: Exception) {
            }
        }
    }

    private var bekleyenApkDosyasi: File? = null

    private val apkIzinIste = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult()
    ) {
        val dosya = bekleyenApkDosyasi ?: return@registerForActivityResult
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O || packageManager.canRequestPackageInstalls()) {
            bekleyenApkDosyasi = null
            apkKurulumunuBaslat(dosya)
        }
    }

    private fun apkKurulumunuBaslat(dosya: File) {
        if (!dosya.isFile) return
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O && !packageManager.canRequestPackageInstalls()) {
            bekleyenApkDosyasi = dosya
            val izinIntent = Intent(
                Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                Uri.parse("package:$packageName")
            )
            apkIzinIste.launch(izinIntent)
            return
        }
        val uri = FileProvider.getUriForFile(this, "$packageName.dosya", dosya)
        val kurIntent = Intent(Intent.ACTION_VIEW).apply {
            setDataAndType(uri, "application/vnd.android.package-archive")
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)
        }
        try {
            startActivity(kurIntent)
        } catch (_: Exception) {
        }
    }

    // Tarayıcının açtığı and://giris bağlantısı, servis bağlanana dek burada bekler.
    private var bekleyenGiris: String? = null
    // Telefondan açılan .and dosyası servis bağlanana dek burada bekler.
    private var bekleyenPaketYol: String? = null
    private var dosyaSecimGeriCagir: ValueCallback<Array<Uri>>? = null
    // Etkinlik bir web sitesi girişi için açıldıysa (and:// ya da giriş onayı
    // bildirimi) karardan sonra kullanıcı tarayıcıya döndürülür.
    private var girisIcinAcildi = false

    private val dosyaSecici = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult()
    ) { sonuc ->
        val geriCagir = dosyaSecimGeriCagir
        dosyaSecimGeriCagir = null
        geriCagir?.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(sonuc.resultCode, sonuc.data))
    }

    private val bildirimIzniIste = registerForActivityResult(
        ActivityResultContracts.RequestPermission()
    ) { /* izin sonucu kullanıcı tercihine göre uygulanır */ }

    private val baglanti = object : ServiceConnection {
        override fun onServiceConnected(name: ComponentName?, binder: IBinder?) {
            val s = (binder as? AndService.YerelBaglayici)?.servis() ?: return
            servis = s
            bagli = true
            arayuzuYukle(s)
            bekleyenGirisiIlet()
            bekleyenPaketiIlet()
        }

        override fun onServiceDisconnected(name: ComponentName?) {
            servis = null
            bagli = false
        }
    }

    private fun yerelUriMi(uri: Uri?): Boolean {
        if (uri == null || uri.scheme?.lowercase() != "http") return false
        val adres = servis?.adres()?.takeIf { it.isNotBlank() } ?: return false
        val yerelHost = adres.substringBefore(":")
        val yerelPort = adres.substringAfter(":", "").toIntOrNull() ?: return false
        return uri.host == yerelHost && uri.port == yerelPort
    }

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            WindowCompat.setDecorFitsSystemWindows(window, false)
        }
        WindowInsetsControllerCompat(window, window.decorView).apply {
            isAppearanceLightStatusBars = false
            isAppearanceLightNavigationBars = false
        }

        bildirimIzniKontrolEt()

        webView = WebView(this).apply {
            setBackgroundColor(Color.parseColor("#0B0B10"))
            isHorizontalScrollBarEnabled = false
            overScrollMode = View.OVER_SCROLL_NEVER
            settings.apply {
                javaScriptEnabled = true
                domStorageEnabled = true
                databaseEnabled = false
                allowFileAccess = false
                allowContentAccess = false
                mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
                useWideViewPort = true
                loadWithOverviewMode = true
                setSupportZoom(false)
            }
            addJavascriptInterface(AndKopru(), "AndKopru")
            webChromeClient = object : WebChromeClient() {
                override fun onShowFileChooser(
                    webView: WebView?,
                    filePathCallback: ValueCallback<Array<Uri>>?,
                    fileChooserParams: FileChooserParams?
                ): Boolean {
                    dosyaSecimGeriCagir?.onReceiveValue(null)
                    dosyaSecimGeriCagir = filePathCallback
                    val secimIntent = Intent(Intent.ACTION_GET_CONTENT).apply {
                        addCategory(Intent.CATEGORY_OPENABLE)
                        type = "*/*"
                        val tipler = fileChooserParams?.acceptTypes
                            ?.map { it.trim() }
                            ?.filter { it.isNotEmpty() && it.contains("/") }
                            ?.toTypedArray()
                        if (!tipler.isNullOrEmpty()) {
                            putExtra(Intent.EXTRA_MIME_TYPES, tipler)
                        }
                    }
                    return try {
                        dosyaSecici.launch(Intent.createChooser(secimIntent, getString(R.string.app_name)))
                        true
                    } catch (_: Exception) {
                        dosyaSecimGeriCagir = null
                        false
                    }
                }
            }
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(
                    view: WebView?,
                    request: WebResourceRequest?
                ): Boolean {
                    val uri = request?.url ?: return false
                    if (yerelUriMi(uri)) {
                        return false
                    }
                    if (uri.scheme == "http" || uri.scheme == "https") {
                        try {
                            startActivity(Intent(Intent.ACTION_VIEW, uri))
                        } catch (_: Exception) {
                        }
                    }
                    return true
                }

                override fun onPageStarted(view: WebView?, url: String?, favicon: Bitmap?) {
                    super.onPageStarted(view, url, favicon)
                    val uri = try { url?.let { Uri.parse(it) } } catch (_: Exception) { null }
                    yerelSayfa = yerelUriMi(uri)
                }

                override fun onPageFinished(view: WebView?, url: String?) {
                    super.onPageFinished(view, url)
                    val uri = try { url?.let { Uri.parse(it) } } catch (_: Exception) { null }
                    yerelSayfa = yerelUriMi(uri)
                    bekleyenBildirimiAc()
                }
            }
        }
        val kokKap = FrameLayout(this).apply {
            setBackgroundColor(Color.parseColor("#0B0B10"))
            addView(
                webView,
                FrameLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    ViewGroup.LayoutParams.MATCH_PARENT
                )
            )
        }
        ViewCompat.setOnApplyWindowInsetsListener(kokKap) { gorunum, kenarlar ->
            val klavye = kenarlar.getInsets(WindowInsetsCompat.Type.ime())
            val klavyeAcik = klavye.bottom > 0
            if (klavyeAcik != sonKlavyeAcik) {
                sonKlavyeAcik = klavyeAcik
                if (yerelSayfa) {
                    webView.evaluateJavascript(
                        "document.documentElement.classList.toggle('klavye-acik', $klavyeAcik);",
                        null
                    )
                }
            }
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
                val sistem = kenarlar.getInsets(
                    WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout()
                )
                gorunum.setPadding(
                    sistem.left,
                    sistem.top,
                    sistem.right,
                    maxOf(sistem.bottom, klavye.bottom)
                )
                WindowInsetsCompat.CONSUMED
            } else {
                kenarlar
            }
        }
        setContentView(kokKap)
        ViewCompat.requestApplyInsets(kokKap)

        // Sistem etkinliği yeniden kurarsa bağlantı ikinci kez işlenmez.
        if (savedInstanceState == null) {
            girisHedefiniOku(intent)
            paketHedefiniOku(intent)
        }
        bildirimHedefiniOku(intent)

        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                webView.evaluateJavascript("window.andGeri ? window.andGeri() : false") { sonuc ->
                    if (sonuc != "true") {
                        moveTaskToBack(true)
                    }
                }
            }
        })

        val servisIntent = Intent(this, AndService::class.java)
        ContextCompat.startForegroundService(this, servisIntent)
        bindService(servisIntent, baglanti, Context.BIND_AUTO_CREATE)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        girisHedefiniOku(intent)
        paketHedefiniOku(intent)
        bildirimHedefiniOku(intent)
        bekleyenBildirimiAc()
    }

    /**
     * and://giris bağlantısını servise iletir ve etkinliğin bir web sitesi
     * girişi için açılıp açılmadığını işaretler. Son kullanılanlardan yeniden
     * açılışta eski bağlantı yeniden işlenmez.
     */
    private fun girisHedefiniOku(intent: Intent?) {
        if (intent == null || (intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY) != 0) return
        val uri = intent.data
        when {
            intent.action == Intent.ACTION_VIEW && uri?.scheme == "and" && uri.host == "giris" -> {
                intent.data = null
                bekleyenGiris = uri.toString()
                girisIcinAcildi = true
                bekleyenGirisiIlet()
            }
            intent.getStringExtra(AndService.EXTRA_HEDEF) == "ayarlar/webgiris" -> girisIcinAcildi = true
            intent.action == Intent.ACTION_MAIN -> girisIcinAcildi = false
        }
    }

    private fun bekleyenGirisiIlet() {
        val baglanti = bekleyenGiris ?: return
        val s = servis ?: return
        bekleyenGiris = null
        s.girisBaglantisi(baglanti)
    }

    private fun paketHedefiniOku(intent: Intent?) {
        if (intent == null || (intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY) != 0) return
        if (intent.action != Intent.ACTION_VIEW) return
        val uri = intent.data ?: return
        val sema = uri.scheme?.lowercase()
        if (sema != "content" && sema != "file") return
        val acikcaAnd = andDosyasiMi(uri)
        val mime = contentResolver.getType(uri)?.lowercase().orEmpty()
        if (!acikcaAnd && mime != "application/octet-stream" && mime != "application/zip") return
        intent.data = null
        Thread({
            try {
                val hedef = File(cacheDir, "gelen_eklenti.and")
                contentResolver.openInputStream(uri)?.use { giris ->
                    hedef.outputStream().use { cikis ->
                        val tampon = ByteArray(16 * 1024)
                        var toplam = 0L
                        val sinir = 32L * 1024 * 1024
                        while (true) {
                            val n = giris.read(tampon)
                            if (n <= 0) break
                            toplam += n
                            if (toplam > sinir) {
                                hedef.delete()
                                runOnUiThread { Toast.makeText(this, "Paket 32 MB sınırını aşıyor.", Toast.LENGTH_SHORT).show() }
                                return@Thread
                            }
                            cikis.write(tampon, 0, n)
                        }
                    }
                } ?: return@Thread
                if (!acikcaAnd && !zipIcindeAndVarMi(hedef)) {
                    hedef.delete()
                    return@Thread
                }
                bekleyenPaketYol = hedef.absolutePath
                runOnUiThread { bekleyenPaketiIlet() }
            } catch (_: Exception) {
                if (acikcaAnd) {
                    runOnUiThread { Toast.makeText(this, ".and paketi okunamadı.", Toast.LENGTH_SHORT).show() }
                }
            }
        }, "and-paket-kopyala").start()
    }

    private fun zipIcindeAndVarMi(dosya: File): Boolean {
        return try {
            var manifest = false
            var wasm = false
            java.util.zip.ZipInputStream(dosya.inputStream().buffered()).use { zis ->
                var entry = zis.nextEntry
                while (entry != null) {
                    val ad = entry.name.lowercase()
                    if (ad == "plugin.json" || ad.endsWith("/plugin.json")) manifest = true
                    if (ad == "plugin.wasm" || ad.endsWith("/plugin.wasm")) wasm = true
                    if (manifest && wasm) return true
                    entry = zis.nextEntry
                }
            }
            false
        } catch (_: Exception) {
            false
        }
    }

    private fun andDosyasiMi(uri: Uri): Boolean {
        val mime = contentResolver.getType(uri)?.lowercase()
        if (mime == "application/vnd.and.plugin") return true
        val yol = uri.lastPathSegment?.lowercase().orEmpty()
        if (yol.endsWith(".and")) return true
        try {
            contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
                if (c.moveToFirst()) {
                    val idx = c.getColumnIndex(OpenableColumns.DISPLAY_NAME)
                    if (idx >= 0 && c.getString(idx)?.lowercase()?.endsWith(".and") == true) {
                        return true
                    }
                }
            }
        } catch (_: Exception) {
        }
        return false
    }

    private fun bekleyenPaketiIlet() {
        val yol = bekleyenPaketYol ?: return
        val s = servis ?: return
        bekleyenPaketYol = null
        Thread({ s.eklentiPaketiAc(yol) }, "and-paket-ac").start()
    }

    private fun bildirimHedefiniOku(intent: Intent?) {
        val kaynak = intent?.getStringExtra(AndService.EXTRA_KAYNAK)
        if (!kaynak.isNullOrEmpty()) {
            bekleyenKaynak = kaynak
            bekleyenHedef = intent.getStringExtra(AndService.EXTRA_HEDEF).orEmpty()
            bekleyenId = intent.getStringExtra(AndService.EXTRA_ID).orEmpty()
            intent.removeExtra(AndService.EXTRA_KAYNAK)
            intent.removeExtra(AndService.EXTRA_HEDEF)
            intent.removeExtra(AndService.EXTRA_ID)
        }
    }

    private fun bekleyenBildirimiAc() {
        val kaynak = bekleyenKaynak ?: return
        if (yuklenenAdres == null || !yerelSayfa) return
        val hedef = bekleyenHedef.orEmpty()
        val id = bekleyenId.orEmpty()
        val js = "window.andAc && window.andAc(${JSONObject.quote(kaynak)}, ${JSONObject.quote(hedef)}, ${JSONObject.quote(id)})"
        webView.evaluateJavascript(js) { sonuc ->
            if (sonuc == "true" && bekleyenKaynak == kaynak && bekleyenHedef == hedef && bekleyenId == id) {
                bekleyenKaynak = null
                bekleyenHedef = null
                bekleyenId = null
            }
        }
    }

    override fun onDestroy() {
        dosyaSecimGeriCagir?.onReceiveValue(null)
        dosyaSecimGeriCagir = null
        if (bagli) {
            unbindService(baglanti)
            bagli = false
        }
        webView.destroy()
        super.onDestroy()
    }

    private fun arayuzuYukle(s: AndService) {
        val mevcutAdres = s.adres()?.takeIf { it.isNotBlank() } ?: return
        if (yuklenenAdres == mevcutAdres) return
        val acilis = s.acilisAdresi()?.takeIf { it.isNotBlank() } ?: return
        yuklenenAdres = mevcutAdres
        webView.loadUrl(acilis)
    }

    private fun bildirimIzniKontrolEt() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            val izin = Manifest.permission.POST_NOTIFICATIONS
            if (ContextCompat.checkSelfPermission(this, izin) != PackageManager.PERMISSION_GRANTED) {
                bildirimIzniIste.launch(izin)
            }
        }
    }
}
