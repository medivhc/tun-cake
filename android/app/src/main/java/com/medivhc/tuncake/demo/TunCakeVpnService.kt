package com.medivhc.tuncake.demo

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.VpnService
import android.os.Build
import android.os.ParcelFileDescriptor
import android.util.Log
import com.medivhc.tuncake.Tuncake

/**
 * Minimal VpnService that hands its TUN descriptor to the Go engine.
 *
 * The demo routes only 10.8.0.0/24 into the VPN so it cannot blackhole normal
 * device traffic. The packet path is still the real one: VpnService TUN fd ->
 * tunio.OpenFD -> Engine -> TUN write. Production apps route 0.0.0.0/0 and use
 * an upstream forwarder (fwdstack); see docs/PLATFORMS.md.
 */
class TunCakeVpnService : VpnService() {

    private var pfd: ParcelFileDescriptor? = null

    override fun onCreate() {
        super.onCreate()
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(
            NotificationChannel(
                CHANNEL_ID,
                "tun-cake VPN",
                NotificationManager.IMPORTANCE_LOW,
            ).apply {
                description = "Userspace CAKE qdisc demo"
                setShowBadge(false)
            },
        )
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        startForegroundCompat()
        when (intent?.action) {
            ACTION_STOP -> shutdown()
            ACTION_REBUILD -> establish(rebuild = true)
            ACTION_DISCONNECT -> disconnect()
            ACTION_RECONNECT -> establish(rebuild = Tuncake.running(), reconnect = true)
            ACTION_START, null -> establish(rebuild = Tuncake.running())
            else -> establish(rebuild = Tuncake.running())
        }
        return START_STICKY
    }

    private fun establish(rebuild: Boolean, reconnect: Boolean = false) {
        val builder = VpnBuilderFactory.create(this)
            .setSession("tun-cake")
            .setMtu(MTU)
            .setBlocking(false)
            .addAddress("10.8.0.2", 32)
            .addRoute("10.8.0.0", 24)

        val newPfd = try {
            builder.establish()
        } catch (e: Exception) {
            Log.e(TAG, "VpnService.establish failed", e)
            return
        }
        if (newPfd == null) {
            Log.e(TAG, "VpnService.establish returned null (permission or another VPN?)")
            return
        }

        val old = pfd
        pfd = newPfd
        try {
            if (rebuild) {
                Tuncake.rebuild(newPfd.fd.toLong())
                val prefix = if (reconnect) "reconnected engine around fd=" else "rebuilt engine around fd="
                Log.i(TAG, "$prefix${newPfd.fd}")
            } else {
                Tuncake.start(newPfd.fd.toLong(), CONFIG_JSON)
                val prefix = if (reconnect) "reconnected engine around fd=" else "started engine around fd="
                Log.i(TAG, "$prefix${newPfd.fd}")
            }
            // Stable token for scripts/e2e-android.sh: Start/Rebuild returned
            // and the Go facade reports an attached supervisor.
            Log.i(
                TAG,
                "tunnel ready fd=${newPfd.fd} rebuild=$rebuild reconnect=$reconnect " +
                    "running=${Tuncake.running()} mtu=$MTU",
            )
            // The Go side dup()s the descriptor, so it is safe to close the old
            // ParcelFileDescriptor only after the new generation is attached.
            old?.close()
        } catch (e: Exception) {
            // start/rebuild only throws before the new fd is attached, so keep
            // the previous generation (if any) and discard the new descriptor.
            Log.e(TAG, "tun-cake start/rebuild failed", e)
            newPfd.close()
            pfd = old
        }
    }

    /**
     * Simulate a lost VpnService interface without stopping the foreground
     * service: Go keeps the supervisor alive, reports the outage through
     * lastError and waits for Reconnect to hand it a new fd.
     */
    private fun disconnect() {
        try {
            Tuncake.disconnect()
        } catch (e: Exception) {
            Log.e(TAG, "tun-cake disconnect failed", e)
        }
        pfd?.close()
        pfd = null
        Log.i(
            TAG,
            "disconnected engine running=${Tuncake.running()} last_error=${Tuncake.lastError()}",
        )
    }

    private fun shutdown() {
        try {
            Tuncake.stop()
        } catch (e: Exception) {
            Log.e(TAG, "tun-cake stop failed", e)
        }
        pfd?.close()
        pfd = null
        Log.i(TAG, "stopped engine running=${Tuncake.running()}")
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    override fun onRevoke() {
        Log.i(TAG, "VPN revoked by the system")
        shutdown()
        super.onRevoke()
    }

    override fun onDestroy() {
        shutdown()
        super.onDestroy()
    }

    override fun onBind(intent: Intent?): android.os.IBinder? = null

    private fun startForegroundCompat() {
        val notification = Notification.Builder(this, CHANNEL_ID)
            .setContentTitle("tun-cake")
            .setContentText("Userspace CAKE qdisc on the VPN TUN")
            .setSmallIcon(android.R.drawable.stat_sys_warning)
            .setOngoing(true)
            .build()
        if (Build.VERSION.SDK_INT >= 34) {
            startForeground(
                NOTIFICATION_ID,
                notification,
                ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE,
            )
        } else {
            startForeground(NOTIFICATION_ID, notification)
        }
    }

    companion object {
        const val ACTION_START = "com.medivhc.tuncake.demo.START"
        const val ACTION_REBUILD = "com.medivhc.tuncake.demo.REBUILD"
        const val ACTION_STOP = "com.medivhc.tuncake.demo.STOP"
        const val ACTION_DISCONNECT = "com.medivhc.tuncake.demo.DISCONNECT"
        const val ACTION_RECONNECT = "com.medivhc.tuncake.demo.RECONNECT"

        private const val TAG = "TunCakeVpnService"
        private const val CHANNEL_ID = "tuncake-vpn"
        private const val NOTIFICATION_ID = 31
        private const val MTU = 1500

        // 50 Mbit/s is small enough to be visible with a synthetic test on a
        // phone and large enough not to throttle normal demo traffic.
        private const val CONFIG_JSON = """
            {
              "tun": "android0",
              "mtu": 1500,
              "rate_bits": 50000000,
              "flow_mode": "triple",
              "tin_mode": "diffserv4",
              "ecn": true,
              "stats_interval": "1s"
            }
        """
    }
}
