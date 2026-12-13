package com.kayadukaan.app.push

import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import com.kayadukaan.app.KayaApp
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeoutOrNull

class KayaMessagingService : FirebaseMessagingService() {
    override fun onNewToken(token: String) {
        (application as KayaApp).container.onNewPushToken(token)
    }

    override fun onMessageReceived(message: RemoteMessage) {
        PushTarget.needPhone(message.data)?.let { (shopId, customerId) ->
            // Firebase gives a message about ten seconds; the lookup is one list call and one save.
            runBlocking { withTimeoutOrNull(9_000) { (application as KayaApp).container.onNeedPhone(shopId, customerId) } }
            return
        }
        val n = message.notification ?: return
        Notifications.show(this, n.channelId, n.tag, n.title, n.body, message.data)
    }
}
