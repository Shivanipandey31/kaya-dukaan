package com.kayadukaan.app

import android.app.Activity
import android.content.Intent
import android.os.Bundle
import android.util.Log
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.StatusResponse
import kotlinx.coroutines.runBlocking

/**
 * Debug builds only: signs this phone in with a session made on the server by hand, so the
 * signed-in screens can be checked on an emulator, which cannot send the WhatsApp message.
 *
 * adb root && adb shell am start -n com.kayadukaan.app/.DebugSessionActivity \
 *   --es token <token> --el shop <id> --el member <id> --es role owner
 */
class DebugSessionActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val token = intent.getStringExtra("token").orEmpty()
        val status = StatusResponse(
            status = StatusResponse.VERIFIED,
            shopId = intent.getLongExtra("shop", 0),
            memberId = intent.getLongExtra("member", 0),
            role = intent.getStringExtra("role") ?: "owner",
            session = token,
        )
        val container = (application as KayaApp).container
        val r = runBlocking { container.sessions.signIn(status) }
        Log.i("Kaya", "debug session: " + if (r is Outcome.Ok) "saved" else "refused")
        startActivity(Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK))
        finish()
    }
}
