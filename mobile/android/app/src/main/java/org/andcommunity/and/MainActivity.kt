package org.andcommunity.and

import android.Manifest
import android.annotation.SuppressLint
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.ServiceConnection
import android.content.pm.PackageManager
import android.graphics.Color
import android.os.Build
import android.os.Bundle
import android.os.IBinder
import android.view.View
import android.view.ViewGroup
import android.webkit.WebResourceRequest
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.FrameLayout
import androidx.activity.OnBackPressedCallback
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import org.json.JSONObject

/**
 * AND mobil uygulamasının ana ekranı: AndService içindeki yerel 127.0.0.1
 * sunucusunu tam ekran WebView ile açar, dış bağlantıları sistem tarayıcısına
 * yönlendirir ve Android geri tuşunu AND arayüzüne iletir.
 */
class MainActivity : AppCompatActivity() {

    private lateinit var webView: WebView
    private var servis: AndService? = null
    private var bagli = false
    private var yuklendi = false
    private var bekleyenKaynak: String? = null
    private var bekleyenHedef: String? = null

    private val bildirimIzniIste = registerForActivityResult(
        ActivityResultContracts.RequestPermission()
    ) { /* izin sonucu kullanıcı tercihine göre uygulanır */ }

    private val baglanti = object : ServiceConnection {
        override fun onServiceConnected(name: ComponentName?, binder: IBinder?) {
            val s = (binder as? AndService.YerelBaglayici)?.servis() ?: return
            servis = s
            bagli = true
            arayuzuYukle(s)
        }

        override fun onServiceDisconnected(name: ComponentName?) {
            servis = null
            bagli = false
        }
    }

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        WindowCompat.setDecorFitsSystemWindows(window, false)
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
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(
                    view: WebView?,
                    request: WebResourceRequest?
                ): Boolean {
                    val uri = request?.url ?: return false
                    val yerelHost = servis?.adres()?.substringBefore(":") ?: "127.0.0.1"
                    if (uri.host == yerelHost || uri.host == "127.0.0.1") {
                        return false
                    }
                    if (uri.scheme == "http" || uri.scheme == "https") {
                        startActivity(Intent(Intent.ACTION_VIEW, uri))
                    }
                    return true
                }

                override fun onPageFinished(view: WebView?, url: String?) {
                    super.onPageFinished(view, url)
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
            val sistem = kenarlar.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout()
            )
            val klavye = kenarlar.getInsets(WindowInsetsCompat.Type.ime())
            gorunum.setPadding(
                sistem.left,
                sistem.top,
                sistem.right,
                maxOf(sistem.bottom, klavye.bottom)
            )
            WindowInsetsCompat.CONSUMED
        }
        setContentView(kokKap)
        ViewCompat.requestApplyInsets(kokKap)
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
        bildirimHedefiniOku(intent)
        bekleyenBildirimiAc()
    }

    private fun bildirimHedefiniOku(intent: Intent?) {
        val kaynak = intent?.getStringExtra(AndService.EXTRA_KAYNAK)
        if (!kaynak.isNullOrEmpty()) {
            bekleyenKaynak = kaynak
            bekleyenHedef = intent.getStringExtra(AndService.EXTRA_HEDEF).orEmpty()
        }
    }

    private fun bekleyenBildirimiAc() {
        val kaynak = bekleyenKaynak ?: return
        if (!yuklendi) return
        val hedef = bekleyenHedef.orEmpty()
        val js = "window.andAc && window.andAc(${JSONObject.quote(kaynak)}, ${JSONObject.quote(hedef)})"
        webView.evaluateJavascript(js) { sonuc ->
            if (sonuc == "true") {
                bekleyenKaynak = null
                bekleyenHedef = null
            }
        }
    }

    override fun onDestroy() {
        if (bagli) {
            unbindService(baglanti)
            bagli = false
        }
        webView.destroy()
        super.onDestroy()
    }

    private fun arayuzuYukle(s: AndService) {
        if (yuklendi) return
        val adres = s.acilisAdresi() ?: return
        yuklendi = true
        webView.loadUrl(adres)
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
