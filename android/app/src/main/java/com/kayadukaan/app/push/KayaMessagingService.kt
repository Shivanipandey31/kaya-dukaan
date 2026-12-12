package com.kayadukaan.app.push

import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import com.kayadukaan.app.KayaApp

class KayaMessagingService : FirebaseMessagingService() {
    override fun onNewToken(token: String) {
        (application as KayaApp).container.onNewPushToken(token)
    }

    override fun onMessageReceived(message: RemoteMessage) {
        val n = message.notification ?: return
        Notifications.show(this, n.channelId, n.tag, n.title, n.body, message.data)
    }
}
