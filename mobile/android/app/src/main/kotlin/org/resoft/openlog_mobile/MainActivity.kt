package org.resoft.openlog_mobile

import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Intent
import android.os.Build
import android.os.PersistableBundle
import android.view.WindowManager
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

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
    }

    private fun copy(text: String) {
        val clip = ClipData.newPlainText("openlog", text)
        // Keyboards and the system leave it out of previews and of the clipboard history. The constant is from Android 13, its name is not.
        val key = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) ClipDescription.EXTRA_IS_SENSITIVE else "android.content.extra.IS_SENSITIVE"
        clip.description.extras = PersistableBundle().apply { putBoolean(key, true) }
        getSystemService(ClipboardManager::class.java).setPrimaryClip(clip)
    }
}
