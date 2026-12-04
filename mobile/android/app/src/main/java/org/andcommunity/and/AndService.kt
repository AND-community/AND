package org.andcommunity.and

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.graphics.BitmapFactory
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
    }

    inner class YerelBaglayici : Binder() {
        fun servis(): AndService = this@AndService
    }

    private val baglayici = YerelBaglayici()
    @Volatile
    private var dugum: Dugum? = null
    private val logoBitmap by lazy {
        BitmapFactory.decodeResource(resources, R.drawable.ic_launcher_and)
    }

    override fun onCreate() {
        super.onCreate()
        kanallariKur()
        onPlanBildirimiBaslat(getString(R.string.servis_baslatiliyor))
        dugumuBaslat()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        return START_STICKY
    }

    override fun onBind(intent: Intent?): IBinder = baglayici

    override fun onDestroy() {
        dugum?.kapat()
        dugum = null
        super.onDestroy()
    }

    fun acilisAdresi(): String? = dugum?.acilisAdresi()

    fun adres(): String? = dugum?.adres()

    private fun dugumuBaslat() {
        if (dugum != null) return
        val veriDizini = File(filesDir, "and_veri").apply { mkdirs() }
        try {
            dugum = Mobile.baslat(veriDizini.absolutePath, this, this)
        } catch (e: Exception) {
            android.util.Log.e("AndService", "Go çekirdeği başlatılamadı", e)
            try {
                NotificationManagerCompat.from(this)
                    .notify(SERVIS_BILDIRIM_ID, servisBildirimiOlustur(getString(R.string.servis_hata)))
            } catch (_: SecurityException) {
            }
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
        val n = servisBildirimiOlustur(metin)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            startForeground(SERVIS_BILDIRIM_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
        } else {
            startForeground(SERVIS_BILDIRIM_ID, n)
        }
    }

    private fun servisBildirimiOlustur(metin: String) =
        NotificationCompat.Builder(this, KANAL_SERVIS)
            .setSmallIcon(android.R.drawable.stat_notify_sync)
            .setContentTitle(getString(R.string.app_name))
            .setContentText(metin)
            .setOngoing(true)
            .setSilent(true)
            .setContentIntent(uygulamaAcIntent(null, null, 0))
            .build()

    private fun uygulamaAcIntent(kaynak: String?, hedef: String?, istekKodu: Int): PendingIntent {
        val i = Intent(this, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
            if (!kaynak.isNullOrEmpty()) putExtra(EXTRA_KAYNAK, kaynak)
            if (!hedef.isNullOrEmpty()) putExtra(EXTRA_HEDEF, hedef)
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
            .setSmallIcon(android.R.drawable.ic_dialog_email)
            .setLargeIcon(logoBitmap)
            .setContentTitle(bildirimBaslik)
            .setContentText(metin.orEmpty())
            .setSubText(altEtiket)
            .setStyle(NotificationCompat.BigTextStyle().bigText(metin.orEmpty()))
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setAutoCancel(true)
            .setGroup("and_grup_${kaynak ?: "and"}")
            .setContentIntent(uygulamaAcIntent(kaynak, hedef, kod))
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
        try {
            NotificationManagerCompat.from(this).notify(SERVIS_BILDIRIM_ID, servisBildirimiOlustur(metin))
        } catch (_: SecurityException) {
        }
    }
}
