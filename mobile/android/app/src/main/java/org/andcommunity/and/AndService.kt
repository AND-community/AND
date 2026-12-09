package org.andcommunity.and

import android.app.ForegroundServiceStartNotAllowedException
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.graphics.BitmapFactory
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.wifi.WifiManager
import android.os.Binder
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import mobile.BildirimDinleyici
import mobile.Dugum
import mobile.DurumDinleyici
import mobile.Mobile
import java.io.File
import java.net.Inet4Address
import java.net.InetAddress

/**
 * AND'ın Go çekirdeğini (libp2p ağı, SQLite depoları, yerel arayüz sunucusu,
 * gömülü eklentiler ve bildirim merkezi) canlı tutan Android ön plan servisi.
 */
class AndService : Service(), BildirimDinleyici, DurumDinleyici {

    companion object {
        private const val KANAL_SERVIS = "and_servis"
        private const val KANAL_BILDIRIM = "and_bildirimler"
        private const val SERVIS_BILDIRIM_ID = 1001
        const val EXTRA_KAYNAK = "kaynak"
        const val EXTRA_HEDEF = "hedef"
        const val EXTRA_ID = "id"
        private val dugumKilidi = Any()
        @Volatile
        private var kapanisIsi: Thread? = null
    }

    inner class YerelBaglayici : Binder() {
        fun servis(): AndService = this@AndService
    }

    private val baglayici = YerelBaglayici()
    @Volatile
    private var dugum: Dugum? = null
    @Volatile
    private var sonServisMetni: String = ""
    private var agIzleyiciKayitli = false
    private var multicastKilidi: WifiManager.MulticastLock? = null
    private val logoBitmap by lazy {
        BitmapFactory.decodeResource(resources, R.drawable.ic_launcher_and)
    }

    private val agCallback = object : ConnectivityManager.NetworkCallback() {
        override fun onAvailable(network: Network) {
            agBilgileriniGuncelle(network)
            dugum?.agDegisti()
        }

        override fun onCapabilitiesChanged(network: Network, caps: NetworkCapabilities) {
            multicastDurumunuGuncelle(caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI))
        }

        override fun onLinkPropertiesChanged(network: Network, linkProperties: LinkProperties) {
            linkBilgileriniIsle(linkProperties)
            dugum?.agDegisti()
        }

        override fun onLost(network: Network) {
            multicastKilidiBirak()
            dugum?.yerelYayinAyarla("")
        }
    }

    override fun onCreate() {
        super.onCreate()
        kanallariKur()
        onPlanBildirimiBaslat(getString(R.string.servis_baslatiliyor))
        dugumuBaslat()
        agIzleyiciBaslat()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        onPlanBildirimiBaslat(sonServisMetni.ifEmpty { getString(R.string.servis_baslatiliyor) })
        if (dugum == null) {
            dugumuBaslat()
        }
        return START_NOT_STICKY
    }

    override fun onBind(intent: Intent?): IBinder {
        if (dugum == null) {
            dugumuBaslat()
        }
        return baglayici
    }

    override fun onTimeout(startId: Int, fgsType: Int) {
        // Android 15 dataSync ön plan servisi süre sınırı: bağlı Activity varken
        // bile ön plan durumundan çıkıp çökmeden temizce dur.
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
            stopForeground(STOP_FOREGROUND_REMOVE)
        } else {
            @Suppress("DEPRECATION")
            stopForeground(true)
        }
        stopSelf()
    }

    override fun onDestroy() {
        agIzleyiciDurdur()
        multicastKilidiBirak()
        val kapatilacak = synchronized(dugumKilidi) {
            val d = dugum
            dugum = null
            d
        }
        if (kapatilacak != null) {
            val isParcasi = Thread({
                try {
                    kapatilacak.kapat()
                } catch (_: Exception) {
                }
            }, "and-kapat")
            kapanisIsi = isParcasi
            isParcasi.start()
        }
        super.onDestroy()
    }

    fun acilisAdresi(): String? = dugum?.acilisAdresi()

    fun adres(): String? = dugum?.adres()

    /** and://giris bağlantısını AND ile Giriş'e verir (kimlik kilitliyse sırada bekler). */
    fun girisBaglantisi(baglanti: String) {
        dugum?.girisBaglantisi(baglanti)
    }

    /** Telefondan açılan yerel .and paketini Go çekirdeğine iletir. */
    fun eklentiPaketiAc(yol: String): Boolean {
        val d = dugum ?: return false
        return try {
            d.eklentiPaketiAc(yol)
            true
        } catch (_: Exception) {
            false
        }
    }

    private fun dugumuBaslat() {
        // Önceki servis kapanışı SQLite WAL dosyasını kapatıyorsa bitmesini bekle.
        try {
            kapanisIsi?.join(4500)
        } catch (_: InterruptedException) {
        }
        synchronized(dugumKilidi) {
            if (dugum != null) return
            val veriDizini = File(filesDir, "and_veri").apply { mkdirs() }
            try {
                val yeni = Mobile.baslat(veriDizini.absolutePath, this, this)
                dugum = yeni
                val cm = getSystemService(ConnectivityManager::class.java)
                cm?.activeNetwork?.let { agBilgileriniGuncelle(it) }
            } catch (e: Exception) {
                android.util.Log.e("AndService", "Go çekirdeği başlatılamadı", e)
                servisBildirimiGuncelle(getString(R.string.servis_hata))
            }
        }
    }

    private fun agIzleyiciBaslat() {
        if (agIzleyiciKayitli) return
        try {
            val cm = getSystemService(ConnectivityManager::class.java) ?: return
            cm.registerDefaultNetworkCallback(agCallback)
            agIzleyiciKayitli = true
            cm.activeNetwork?.let { agBilgileriniGuncelle(it) }
        } catch (_: Exception) {
        }
    }

    private fun agIzleyiciDurdur() {
        if (!agIzleyiciKayitli) return
        agIzleyiciKayitli = false
        try {
            val cm = getSystemService(ConnectivityManager::class.java) ?: return
            cm.unregisterNetworkCallback(agCallback)
        } catch (_: Exception) {
        }
    }

    private fun agBilgileriniGuncelle(network: Network) {
        try {
            val cm = getSystemService(ConnectivityManager::class.java) ?: return
            val caps = cm.getNetworkCapabilities(network)
            multicastDurumunuGuncelle(caps?.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) == true)
            val lp = cm.getLinkProperties(network) ?: return
            linkBilgileriniIsle(lp)
        } catch (_: Exception) {
        }
    }

    private fun linkBilgileriniIsle(lp: LinkProperties) {
        try {
            val dnsListe = lp.dnsServers.mapNotNull { it.hostAddress }.joinToString(",")
            if (dnsListe.isNotEmpty()) {
                dugum?.dnsAyarla(dnsListe)
            }
            val yayinlar = lp.linkAddresses.mapNotNull { la ->
                val addr = la.address as? Inet4Address ?: return@mapNotNull null
                if (addr.isLoopbackAddress) return@mapNotNull null
                val prefix = la.prefixLength
                if (prefix !in 1..30) return@mapNotNull null
                val b = addr.address
                val ip = ((b[0].toInt() and 0xFF) shl 24) or
                    ((b[1].toInt() and 0xFF) shl 16) or
                    ((b[2].toInt() and 0xFF) shl 8) or
                    (b[3].toInt() and 0xFF)
                val mask = (-1 shl (32 - prefix))
                val bcast = ip or mask.inv()
                val out = byteArrayOf(
                    ((bcast ushr 24) and 0xFF).toByte(),
                    ((bcast ushr 16) and 0xFF).toByte(),
                    ((bcast ushr 8) and 0xFF).toByte(),
                    (bcast and 0xFF).toByte()
                )
                InetAddress.getByAddress(out).hostAddress
            }.distinct().joinToString(",")
            dugum?.yerelYayinAyarla(yayinlar)
        } catch (_: Exception) {
        }
    }

    private fun multicastDurumunuGuncelle(wifiEtkin: Boolean) {
        if (wifiEtkin) {
            multicastKilidiAl()
        } else {
            multicastKilidiBirak()
        }
    }

    private fun multicastKilidiAl() {
        try {
            if (multicastKilidi?.isHeld == true) return
            val wm = applicationContext.getSystemService(WifiManager::class.java) ?: return
            val kilit = wm.createMulticastLock("and_yerel_kesif").apply {
                setReferenceCounted(false)
                acquire()
            }
            multicastKilidi = kilit
        } catch (_: Exception) {
        }
    }

    private fun multicastKilidiBirak() {
        try {
            multicastKilidi?.let {
                if (it.isHeld) it.release()
            }
        } catch (_: Exception) {
        } finally {
            multicastKilidi = null
        }
    }

    private fun kanallariKur() {
        val nm = getSystemService(NotificationManager::class.java) ?: return
        val servisKanal = NotificationChannel(
            KANAL_SERVIS,
            getString(R.string.servis_kanal_ad),
            NotificationManager.IMPORTANCE_LOW
        ).apply {
            setShowBadge(false)
        }
        val bildirimKanal = NotificationChannel(
            KANAL_BILDIRIM,
            getString(R.string.bildirim_kanal_ad),
            NotificationManager.IMPORTANCE_HIGH
        ).apply {
            enableVibration(true)
            setShowBadge(true)
        }
        nm.createNotificationChannel(servisKanal)
        nm.createNotificationChannel(bildirimKanal)
    }

    private fun onPlanBildirimiBaslat(metin: String) {
        sonServisMetni = metin
        val n = servisBildirimiOlustur(metin)
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                startForeground(SERVIS_BILDIRIM_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
            } else {
                startForeground(SERVIS_BILDIRIM_ID, n)
            }
        } catch (e: Exception) {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S && e is ForegroundServiceStartNotAllowedException) {
                android.util.Log.w("AndService", "Ön plan servisi arka plandan başlatılamadı", e)
            }
        }
    }

    private fun servisBildirimiGuncelle(metin: String) {
        if (metin == sonServisMetni) return
        sonServisMetni = metin
        try {
            NotificationManagerCompat.from(this).notify(SERVIS_BILDIRIM_ID, servisBildirimiOlustur(metin))
        } catch (_: SecurityException) {
        }
    }

    private fun servisBildirimiOlustur(metin: String) =
        NotificationCompat.Builder(this, KANAL_SERVIS)
            .setSmallIcon(R.drawable.ic_stat_and)
            .setLargeIcon(logoBitmap)
            .setContentTitle(getString(R.string.app_name))
            .setContentText(metin)
            .setOngoing(true)
            .setSilent(true)
            .setContentIntent(uygulamaAcIntent(null, null, null, 0))
            .build()

    private fun uygulamaAcIntent(kaynak: String?, hedef: String?, id: String?, istekKodu: Int): PendingIntent {
        val i = Intent(this, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
            if (!kaynak.isNullOrEmpty()) putExtra(EXTRA_KAYNAK, kaynak)
            if (!hedef.isNullOrEmpty()) putExtra(EXTRA_HEDEF, hedef)
            if (!id.isNullOrEmpty()) putExtra(EXTRA_ID, id)
        }
        return PendingIntent.getActivity(
            this, istekKodu, i,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
    }

    // ── Go BildirimDinleyici geri çağrısı ───────────────────────────────
    override fun bildirimGoster(
        id: String?,
        kaynak: String?,
        kaynakEtiket: String?,
        baslik: String?,
        metin: String?,
        tur: String?,
        hedef: String?,
        sayac: Long
    ) {
        val bildirimBaslik = if (sayac > 1) "${baslik.orEmpty()} ($sayac)" else baslik.orEmpty()
        val altEtiket = kaynakEtiket?.takeIf { it.isNotBlank() } ?: kaynak ?: "AND"
        val hamKod = (id ?: bildirimBaslik).hashCode()
        val kod = if (hamKod == SERVIS_BILDIRIM_ID) hamKod + 1 else hamKod

        val n = NotificationCompat.Builder(this, KANAL_BILDIRIM)
            .setSmallIcon(R.drawable.ic_stat_and)
            .setLargeIcon(logoBitmap)
            .setContentTitle(bildirimBaslik)
            .setContentText(metin.orEmpty())
            .setSubText(altEtiket)
            .setStyle(NotificationCompat.BigTextStyle().bigText(metin.orEmpty()))
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setAutoCancel(true)
            .setGroup("and_grup_${kaynak ?: "and"}")
            .setContentIntent(uygulamaAcIntent(kaynak, hedef, id, kod))
            .build()

        try {
            NotificationManagerCompat.from(this).notify(kod, n)
        } catch (_: SecurityException) {
            // Kullanıcı Android 13+ bildirim iznini henüz vermemiş olabilir.
        }
    }

    // ── Go DurumDinleyici geri çağrısı ──────────────────────────────────
    override fun durumDegisti(asama: String?, esSayisi: Long, okunmamisBildirim: Long) {
        val metin = when (asama) {
            "uygulama" -> "${getString(R.string.servis_baslik)} · $esSayisi eş"
            "giris" -> getString(R.string.servis_giris_bekleniyor)
            "hata" -> getString(R.string.servis_hata)
            "kapandi" -> {
                stopSelf()
                return
            }
            else -> getString(R.string.servis_baslatiliyor)
        }
        servisBildirimiGuncelle(metin)
    }
}
