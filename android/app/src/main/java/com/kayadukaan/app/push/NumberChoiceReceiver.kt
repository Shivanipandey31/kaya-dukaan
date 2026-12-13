package com.kayadukaan.app.push

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import com.kayadukaan.app.KayaApp
import com.kayadukaan.app.data.contacts.Saved
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

/** A tap on one of a number notification's buttons: sends that one number, or nothing for "None". */
class NumberChoiceReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != NumberNotifications.ACTION) return
        val shopId = intent.getLongExtra(NumberNotifications.EXTRA_SHOP, 0)
        val customerId = intent.getLongExtra(NumberNotifications.EXTRA_CUSTOMER, 0)
        val phone = intent.getStringExtra(NumberNotifications.EXTRA_PHONE).orEmpty()
        val app = context.applicationContext
        if (phone.isEmpty()) {
            NumberNotifications.cancel(app, shopId, customerId)
            return
        }
        val done = goAsync()
        CoroutineScope(Dispatchers.IO).launch {
            try {
                val saved = withTimeoutOrNull(9_000) { (app as KayaApp).container.chooseNumber(shopId, customerId, phone) }
                when (saved) {
                    Saved.Ok, null -> NumberNotifications.cancel(app, shopId, customerId)
                    is Saved.Taken -> NumberNotifications.taken(app, shopId, customerId, saved.name)
                    is Saved.Failed -> NumberNotifications.failed(app, shopId, customerId)
                }
            } finally {
                done.finish()
            }
        }
    }
}
