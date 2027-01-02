package org.resoft.openlog_mobile

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.PersistableBundle
import android.provider.DocumentsContract
import android.view.WindowManager
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel
import java.io.File
import java.util.TimeZone

class MainActivity : FlutterActivity() {
    /**
     * What lib/src/secrets.dart asks of the platform: keeping a screen that shows or takes a secret out of the
     * recent apps and of screenshots, copying one marked as sensitive, and the share sheet.
     */
    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "openlog/secrets").setMethodCallHandler { call, result ->
            when (call.method) {
                "secure" -> {
                    if (call.arguments == true) {
                        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
                    } else {
                        window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
                    }
                    result.success(null)
                }
                "copy" -> {
                    copy(call.arguments as? String ?: "")
                    result.success(null)
                }
                "share" -> {
                    val send = Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, call.arguments as? String ?: "")
                    startActivity(Intent.createChooser(send, null))
                    result.success(true)
                }
                else -> result.notImplemented()
            }
        }
        // What lib/src/auth_browser.dart asks of the platform.
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "openlog/auth_browser").setMethodCallHandler { call, result ->
            when (call.method) {
                "open" -> AuthBrowserActivity.open(this, call.arguments as? String ?: "", result)
                else -> result.notImplemented()
            }
        }
        // What lib/src/device.dart asks: the name of the time zone.
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "openlog/device").setMethodCallHandler { call, result ->
            if (call.method == "timeZone") result.success(TimeZone.getDefault().id) else result.notImplemented()
        }
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "openlog/files").setMethodCallHandler { call, result ->
            if (call.method == "save") save(call, result) else result.notImplemented()
        }
    }

    private class Saving(val from: File, val result: MethodChannel.Result)

    private var saving: Saving? = null

    /** What lib/src/files.dart asks: the system's own dialog for where a file goes, which needs no permission. */
    private fun save(call: MethodCall, result: MethodChannel.Result) {
        if (saving != null) {
            result.error("unavailable", "a file is being saved", null)
            return
        }
        val create = Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE)
            .setType(call.argument<String>("type") ?: "application/octet-stream")
            .putExtra(Intent.EXTRA_TITLE, call.argument<String>("name"))
        saving = Saving(File(call.argument<String>("path") ?: ""), result)
        try {
            @Suppress("DEPRECATION") // the replacement needs a ComponentActivity
            startActivityForResult(create, SAVE_FILE)
        } catch (e: ActivityNotFoundException) {
            saving = null
            result.error("unavailable", e.message, null)
        }
    }

    @Deprecated("Deprecated in Java")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        if (requestCode != SAVE_FILE) {
            @Suppress("DEPRECATION")
            super.onActivityResult(requestCode, resultCode, data)
            return
        }
        val s = saving ?: return
        saving = null
        val to = data?.data
        if (resultCode != Activity.RESULT_OK || to == null) {
            s.result.success(false)
            return
        }
        Thread {
            val failed = runCatching { write(s.from, to) }.exceptionOrNull()
            runOnUiThread {
                if (failed == null) s.result.success(true) else s.result.error("io", failed.message, null)
            }
        }.start()
    }

    private fun write(from: File, to: Uri) {
        try {
            val out = contentResolver.openOutputStream(to, "wt") ?: throw java.io.IOException("cannot open $to")
            out.use { o -> from.inputStream().use { it.copyTo(o) } }
        } catch (e: Exception) {
            // Half a file must not look like the file.
            runCatching { DocumentsContract.deleteDocument(contentResolver, to) }
            throw e
        }
    }

    private fun copy(text: String) {
        val clip = ClipData.newPlainText("openlog", text)
        // Keyboards and the system leave it out of previews and of the clipboard history. The constant is from Android 13, its name is not.
        val key = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) ClipDescription.EXTRA_IS_SENSITIVE else "android.content.extra.IS_SENSITIVE"
        clip.description.extras = PersistableBundle().apply { putBoolean(key, true) }
        getSystemService(ClipboardManager::class.java).setPrimaryClip(clip)
    }

    private companion object {
        const val SAVE_FILE = 0x5a7e
    }
}
