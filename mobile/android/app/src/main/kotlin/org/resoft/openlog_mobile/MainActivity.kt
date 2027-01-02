package org.resoft.openlog_mobile

import android.app.Activity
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
import java.io.IOException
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
        // What lib/src/device.dart asks: a file for the person, and the name of the time zone.
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "openlog/device").setMethodCallHandler { call, result ->
            when (call.method) {
                "timeZone" -> result.success(TimeZone.getDefault().id)
                "saveFile" -> saveFile(call.argument<String>("name") ?: "openlog.json", call.argument<String>("text") ?: "", result)
                else -> result.notImplemented()
            }
        }
    }

    /** The file whose place the person is choosing in the system's dialog. */
    private var saving: Pair<String, MethodChannel.Result>? = null

    private fun saveFile(name: String, text: String, result: MethodChannel.Result) {
        saving?.second?.success(false)
        saving = text to result
        val create = Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("application/json").putExtra(Intent.EXTRA_TITLE, name)
        startActivityForResult(create, SAVE_FILE)
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        if (requestCode != SAVE_FILE) {
            super.onActivityResult(requestCode, resultCode, data)
            return
        }
        val (text, result) = saving ?: return
        saving = null
        val place = data?.data
        if (resultCode != Activity.RESULT_OK || place == null) {
            result.success(false)
            return
        }
        try {
            contentResolver.openOutputStream(place)?.use { it.write(text.toByteArray()) }
            result.success(true)
        } catch (e: IOException) {
            result.error("save_failed", e.message, null)
        }
    }

    private companion object {
        const val SAVE_FILE = 4201
    }

    private fun copy(text: String) {
        val clip = ClipData.newPlainText("openlog", text)
        // Keyboards and the system leave it out of previews and of the clipboard history. The constant is from Android 13, its name is not.
        val key = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) ClipDescription.EXTRA_IS_SENSITIVE else "android.content.extra.IS_SENSITIVE"
        clip.description.extras = PersistableBundle().apply { putBoolean(key, true) }
        getSystemService(ClipboardManager::class.java).setPrimaryClip(clip)
    }
}
