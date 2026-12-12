package com.kayadukaan.app.push

import android.content.Context
import com.google.firebase.FirebaseApp
import com.google.firebase.messaging.FirebaseMessaging
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume

/** Firebase is set up only in builds made with google-services.json; without it push is off. */
fun pushAvailable(context: Context): Boolean = FirebaseApp.getApps(context).isNotEmpty()

/** The phone's Firebase token, null while push is off or Firebase cannot give one. */
suspend fun fcmToken(context: Context): String? {
    if (!pushAvailable(context)) return null
    return suspendCancellableCoroutine { c ->
        FirebaseMessaging.getInstance().token.addOnCompleteListener { t ->
            c.resume(if (t.isSuccessful) t.result else null)
        }
    }
}
