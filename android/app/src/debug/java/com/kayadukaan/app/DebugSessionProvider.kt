package com.kayadukaan.app

import android.app.Activity
import android.app.Application
import android.content.ContentProvider
import android.content.ContentValues
import android.net.Uri
import android.os.Bundle
import android.util.Log
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.StatusResponse
import kotlinx.coroutines.runBlocking
import java.io.File

/**
 * Debug builds only: signs the phone in with a session made on the server by hand, so the
 * signed-in screens can be checked without sending the WhatsApp message. The session comes from
 * a file in the app's private storage, which only `adb shell run-as` can write, and only for a
 * debuggable build:
 *
 *   adb shell "run-as com.kayadukaan.app sh -c 'mkdir -p files && echo <token> <shop> <member> owner > files/debug-session'"
 *
 * The file is read and deleted as the next screen opens.
 */
class DebugSessionProvider : ContentProvider() {
    override fun onCreate(): Boolean {
        val app = context?.applicationContext as? Application ?: return false
        app.registerActivityLifecycleCallbacks(object : Application.ActivityLifecycleCallbacks {
            override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) = signIn(app)
            override fun onActivityStarted(activity: Activity) = Unit
            override fun onActivityResumed(activity: Activity) = Unit
            override fun onActivityPaused(activity: Activity) = Unit
            override fun onActivityStopped(activity: Activity) = Unit
            override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) = Unit
            override fun onActivityDestroyed(activity: Activity) = Unit
        })
        return true
    }

    private fun signIn(app: Application) {
        val file = File(app.filesDir, "debug-session")
        if (!file.exists()) return
        val parts = file.readText().trim().split(Regex("\\s+"))
        file.delete()
        val status = StatusResponse(
            status = StatusResponse.VERIFIED,
            shopId = parts.getOrNull(1)?.toLongOrNull() ?: 0,
            memberId = parts.getOrNull(2)?.toLongOrNull() ?: 0,
            role = parts.getOrNull(3) ?: "owner",
            session = parts.getOrNull(0),
        )
        val r = runBlocking { (app as KayaApp).container.sessions.signIn(status) }
        Log.i("Kaya", "debug session: " + if (r is Outcome.Ok) "saved" else "refused")
    }

    override fun query(uri: Uri, projection: Array<out String>?, selection: String?, args: Array<out String>?, sort: String?) = null
    override fun getType(uri: Uri): String? = null
    override fun insert(uri: Uri, values: ContentValues?): Uri? = null
    override fun delete(uri: Uri, selection: String?, args: Array<out String>?) = 0
    override fun update(uri: Uri, values: ContentValues?, selection: String?, args: Array<out String>?) = 0
}
