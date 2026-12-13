package com.medivhc.tuncake.demo

import android.Manifest
import android.app.Activity
import android.content.Intent
import android.content.pm.PackageManager
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.util.Log
import android.view.Gravity
import android.widget.Button
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import com.medivhc.tuncake.Tuncake
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Minimal demo UI: start/stop the VpnService, force a TUN generation rebuild,
 * generate traffic into the demo route, and show the live tun-cake snapshot.
 */
class MainActivity : Activity() {

    private lateinit var status: TextView
    private lateinit var logView: TextView
    private val handler = Handler(Looper.getMainLooper())
    private val trafficRunning = AtomicBoolean(false)
    private val timeFormat = SimpleDateFormat("HH:mm:ss", Locale.US)

    private val statusPoll = object : Runnable {
        override fun run() {
            status.text = buildStatus()
            handler.postDelayed(this, 1000)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(32, 48, 32, 24)
        }
        val title = TextView(this).apply {
            text = "tun-cake · Android VPN demo"
            textSize = 20f
        }
        val hint = TextView(this).apply {
            text = "Only 10.8.0.0/24 is routed to the TUN. The demo exercises " +
                "VpnService fd → engine → TUN on the real Android packet path."
            textSize = 13f
            setPadding(0, 8, 0, 16)
        }
        status = TextView(this).apply {
            textSize = 12f
            setTextIsSelectable(true)
            setPadding(0, 0, 0, 16)
        }

        root.addView(title)
        root.addView(hint)
        // Keep the controls above the (large) JSON panel so they stay reachable.
        root.addView(buttonRow())
        root.addView(lifecycleRow())

        logView = TextView(this).apply {
            textSize = 11f
            setTextIsSelectable(true)
            setPadding(0, 16, 0, 0)
        }
        val content = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            addView(status)
            addView(logView)
        }
        root.addView(
            ScrollView(this).apply {
                addView(content)
                layoutParams = LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.MATCH_PARENT,
                    0,
                    1f,
                )
            },
        )
        setContentView(root)

        if (Build.VERSION.SDK_INT >= 33 &&
            checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED
        ) {
            requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), 100)
        }

        // scripts/e2e-android.sh drives the same buttons through exported
        // activity intents so the acceptance run does not depend on tapping
        // screen coordinates. A normal launcher intent has a different action
        // and is ignored here.
        handleIntent(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        handleIntent(intent)
    }

    /**
     * Smoke hooks used by scripts/e2e-android.sh. They map 1:1 to the UI
     * buttons and keep the device test reproducible without uiautomator taps.
     */
    private fun handleIntent(intent: Intent?) {
        when (intent?.action) {
            ACTION_SMOKE_START -> {
                Log.i(TAG, "smoke start requested")
                appendLog("smoke: start requested")
                requestVpn()
            }
            ACTION_SMOKE_REBUILD -> {
                Log.i(TAG, "smoke rebuild requested")
                appendLog("smoke: rebuild requested")
                sendAction(TunCakeVpnService.ACTION_REBUILD)
            }
            ACTION_SMOKE_TRAFFIC -> {
                Log.i(TAG, "smoke traffic requested")
                appendLog("smoke: traffic requested")
                generateTraffic()
            }
            ACTION_SMOKE_STOP -> {
                Log.i(TAG, "smoke stop requested")
                appendLog("smoke: stop requested")
                sendAction(TunCakeVpnService.ACTION_STOP)
            }
            ACTION_SMOKE_DISCONNECT -> {
                Log.i(TAG, "smoke disconnect requested")
                appendLog("smoke: disconnect requested")
                sendAction(TunCakeVpnService.ACTION_DISCONNECT)
            }
            ACTION_SMOKE_RECONNECT -> {
                Log.i(TAG, "smoke reconnect requested")
                appendLog("smoke: reconnect requested")
                sendAction(TunCakeVpnService.ACTION_RECONNECT)
            }
            ACTION_SMOKE_STATUS -> {
                val raw = Tuncake.statusJSON()
                Log.i(TAG, "smoke status $raw")
                appendLog("smoke: status logged")
            }
        }
    }

    private fun buttonRow(): LinearLayout {
        return LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.START
            addView(actionButton("Start") { requestVpn() })
            addView(actionButton("Rebuild fd") { sendAction(TunCakeVpnService.ACTION_REBUILD) })
            addView(actionButton("Traffic") { generateTraffic() })
            addView(actionButton("Stop") { sendAction(TunCakeVpnService.ACTION_STOP) })
        }
    }

    private fun lifecycleRow(): LinearLayout {
        return LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.START
            addView(actionButton("Disconnect") { sendAction(TunCakeVpnService.ACTION_DISCONNECT) })
            addView(actionButton("Reconnect") { sendAction(TunCakeVpnService.ACTION_RECONNECT) })
        }
    }

    private fun actionButton(label: String, onClick: () -> Unit): Button {
        return Button(this).apply {
            text = label
            setOnClickListener { onClick() }
        }
    }

    private fun requestVpn() {
        val prepare = VpnService.prepare(this)
        if (prepare != null) {
            startActivityForResult(prepare, REQUEST_VPN)
        } else {
            sendAction(TunCakeVpnService.ACTION_START)
        }
    }

    @Deprecated("Activity result API is enough for a one-screen demo")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == REQUEST_VPN) {
            if (resultCode == RESULT_OK) {
                sendAction(TunCakeVpnService.ACTION_START)
            } else {
                appendLog("VPN permission denied")
            }
        }
    }

    private fun sendAction(action: String) {
        val intent = Intent(this, TunCakeVpnService::class.java).setAction(action)
        startForegroundService(intent)
        appendLog("sent $action")
    }

    private fun generateTraffic() {
        if (!Tuncake.running()) {
            Log.i(TAG, "traffic probe skipped running=false")
            appendLog("start the VPN before generating traffic")
            return
        }
        if (!trafficRunning.compareAndSet(false, true)) {
            Log.i(TAG, "traffic probe skipped already=running")
            appendLog("traffic generator already running")
            return
        }
        Thread {
            val started = System.nanoTime()
            val before = snapshotCounters()
            Log.i(
                TAG,
                "traffic probe start sent=$PACKET_COUNT target=$DEMO_TARGET:$DEMO_PORT " +
                    "before_packets=${before.first} before_bytes=${before.second}",
            )
            var sendErrors = 0
            var firstSendError = ""
            try {
                DatagramSocket().use { socket ->
                    val target = InetAddress.getByName(DEMO_TARGET)
                    val payload = ByteArray(1000) { (it % 251).toByte() }
                    repeat(PACKET_COUNT) { i ->
                        try {
                            socket.send(DatagramPacket(payload, payload.size, target, DEMO_PORT))
                        } catch (e: Exception) {
                            // A lost VpnService fd removes the 10.8.0.0/24 route,
                            // so the negative stream-loss probe can fail with
                            // ENETUNREACH. That is still valid evidence: keep
                            // running and report the counter outcome instead of
                            // ending the probe without a "complete" line.
                            if (sendErrors == 0) {
                                firstSendError = e.message ?: e.javaClass.simpleName
                            }
                            sendErrors++
                        }
                        if (i % 500 == 0) {
                            Thread.sleep(10)
                        }
                    }
                }
                val elapsedMs = (System.nanoTime() - started) / 1_000_000
                val sent = PACKET_COUNT - sendErrors
                val pps = if (elapsedMs > 0) sent * 1000L / elapsedMs else 0

                // The engine publishes a snapshot every stats_interval (1s in
                // the demo config). Poll until the global packet counter moves
                // so the script can assert real forwarding, not just "sent".
                var after = before
                val deadline = System.currentTimeMillis() + TRAFFIC_WAIT_MS
                while (System.currentTimeMillis() < deadline) {
                    val cur = snapshotCounters()
                    if (cur.first > before.first) {
                        after = cur
                        break
                    }
                    Thread.sleep(200)
                }
                val forwarded = after.first > before.first
                Log.i(
                    TAG,
                    "traffic probe complete sent=$PACKET_COUNT send_errors=$sendErrors " +
                        "before_packets=${before.first} packets=${after.first} " +
                        "bytes=${after.second} forwarded=$forwarded",
                )
                if (sendErrors > 0) {
                    Log.w(TAG, "traffic probe send errors=$sendErrors first=$firstSendError")
                }
                appendLog(
                    "sent $sent/$PACKET_COUNT UDP datagrams to $DEMO_TARGET:$DEMO_PORT " +
                        "(${elapsedMs} ms, ~$pps pps; forwarded=$forwarded, " +
                        "packets=${after.first}, send_errors=$sendErrors)",
                )
            } catch (e: Exception) {
                Log.e(TAG, "traffic probe failed", e)
                appendLog("traffic error: ${e.message}")
            } finally {
                trafficRunning.set(false)
            }
        }.start()
    }

    /** Returns (global packets, global bytes) from the live engine snapshot. */
    private fun snapshotCounters(): Pair<Long, Long> {
        return try {
            val root = org.json.JSONObject(Tuncake.statusJSON())
            val global = root.optJSONObject("snapshot")?.optJSONObject("global")
            Pair(global?.optLong("packets") ?: 0L, global?.optLong("bytes") ?: 0L)
        } catch (_: Exception) {
            Pair(0L, 0L)
        }
    }

    private fun buildStatus(): String {
        val raw = Tuncake.statusJSON()
        val pretty = try {
            org.json.JSONObject(raw).toString(2)
        } catch (_: Exception) {
            raw
        }
        val err = Tuncake.lastError()
        return if (err.isBlank()) pretty else "$pretty\nlast_error: $err"
    }

    private fun appendLog(message: String) {
        runOnUiThread {
            val stamp = timeFormat.format(Date())
            logView.text = "$stamp  $message\n${logView.text}"
        }
    }

    override fun onResume() {
        super.onResume()
        handler.post(statusPoll)
    }

    override fun onPause() {
        handler.removeCallbacks(statusPoll)
        super.onPause()
    }

    companion object {
        // Public actions consumed by scripts/e2e-android.sh (exported activity).
        const val ACTION_SMOKE_START = "com.medivhc.tuncake.demo.SMOKE_START"
        const val ACTION_SMOKE_REBUILD = "com.medivhc.tuncake.demo.SMOKE_REBUILD"
        const val ACTION_SMOKE_TRAFFIC = "com.medivhc.tuncake.demo.SMOKE_TRAFFIC"
        const val ACTION_SMOKE_STOP = "com.medivhc.tuncake.demo.SMOKE_STOP"
        const val ACTION_SMOKE_DISCONNECT = "com.medivhc.tuncake.demo.SMOKE_DISCONNECT"
        const val ACTION_SMOKE_RECONNECT = "com.medivhc.tuncake.demo.SMOKE_RECONNECT"
        const val ACTION_SMOKE_STATUS = "com.medivhc.tuncake.demo.SMOKE_STATUS"

        private const val TAG = "TunCakeDemo"
        private const val REQUEST_VPN = 31
        private const val DEMO_TARGET = "10.8.0.1"
        private const val DEMO_PORT = 9
        private const val PACKET_COUNT = 2000
        private const val TRAFFIC_WAIT_MS = 8000L
    }
}
