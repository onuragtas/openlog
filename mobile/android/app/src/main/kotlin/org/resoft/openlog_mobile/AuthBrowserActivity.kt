package org.resoft.openlog_mobile

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import io.flutter.plugin.common.MethodChannel

/**
 * Signing in with single sign-on happens in a tab of the phone's browser (Custom Tabs), which the app cannot look into. This activity has
 * nothing to see: it sits under the tab, in a task of its own. It comes to the front again when [AuthRedirectActivity] brings the address that
 * ended the sign-in, or without one when the person closed the tab.
 */
class AuthBrowserActivity : Activity() {
    private var opened = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        opened = savedInstanceState?.getBoolean(OPENED) ?: false
    }

    override fun onSaveInstanceState(outState: Bundle) {
        super.onSaveInstanceState(outState)
        outState.putBoolean(OPENED, opened)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
    }

    override fun onResume() {
        super.onResume()
        val back = intent.data
        val address = intent.getStringExtra(ADDRESS)
        if (back == null && address != null && !opened) {
            opened = true
            val tab = Intent(Intent.ACTION_VIEW, Uri.parse(address)).addCategory(Intent.CATEGORY_BROWSABLE)
            // This extra alone makes it a Custom Tab; a browser without them opens the page as usual.
            tab.putExtras(Bundle().apply { putBinder("android.support.customtabs.extra.SESSION", null) })
            try {
                startActivity(tab)
                return
            } catch (_: ActivityNotFoundException) {
                waiting?.error("unavailable", null, null)
                waiting = null
            }
        }
        waiting?.success(back?.toString())
        waiting = null
        finishAndRemoveTask()
        packageManager.getLaunchIntentForPackage(packageName)?.let { startActivity(it) }
    }

    companion object {
        private const val OPENED = "opened"
        private const val ADDRESS = "address"

        /** Who waits for the end of the sign-in. Gone with the process, like the secret that the answer needs. */
        private var waiting: MethodChannel.Result? = null

        fun open(context: Context, address: String, result: MethodChannel.Result) {
            val scheme = Uri.parse(address).scheme?.lowercase()
            if (scheme != "https" && scheme != "http") {
                result.error("unavailable", null, null)
                return
            }
            waiting?.success(null) // an earlier one that was left behind
            waiting = result
            context.startActivity(
                Intent(context, AuthBrowserActivity::class.java).putExtra(ADDRESS, address)
                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK),
            )
        }
    }
}

/** Takes openlog://sso from the browser. Any app can send one: without the secret of the sign-in that waits, what it carries is worth nothing. */
class AuthRedirectActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        startActivity(
            Intent(this, AuthBrowserActivity::class.java).setData(intent.data)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_SINGLE_TOP),
        )
        finish()
    }
}
