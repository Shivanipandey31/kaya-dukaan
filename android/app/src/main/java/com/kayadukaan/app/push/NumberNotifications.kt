package com.kayadukaan.app.push

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import com.kayadukaan.app.MainActivity
import com.kayadukaan.app.R
import com.kayadukaan.app.data.contacts.NameMatch
import com.kayadukaan.app.data.contacts.NumberChoice

/**
 * The notification for a new khata that several contacts fit: one button per contact, with its
 * name and masked number, and "None of these". Android shows at most three buttons, so a fourth
 * contact and more are chosen in the app, which the notification opens when tapped.
 */
object NumberNotifications {
    const val ACTION = "com.kayadukaan.app.NUMBER_CHOICE"
    const val EXTRA_SHOP = "shop_id"
    const val EXTRA_CUSTOMER = "customer_id"
    const val EXTRA_PHONE = "phone"

    /** Buttons for contacts; the third is always "None of these". */
    const val BUTTONS = 2

    fun tag(shopId: Long, customerId: Long) = "phone-$shopId-$customerId"

    fun show(context: Context, shopId: Long, choice: NumberChoice) {
        val c = choice.customer
        val n = base(context, shopId, c.id)
            .setContentTitle(context.getString(R.string.notify_pick_title, c.name))
            .setContentText(context.getString(R.string.notify_pick_body))
        choice.contacts.take(BUTTONS).forEachIndexed { i, contact ->
            n.addAction(0, "${contact.name} ${NameMatch.masked(contact.phone)}", answer(context, shopId, c.id, contact.phone, i + 1))
        }
        n.addAction(0, context.getString(R.string.contacts_none_of_them), answer(context, shopId, c.id, "", 0))
        notify(context, shopId, c.id, n)
    }

    /** Replaces the choice with a line saying the chosen number is another khata's. */
    fun taken(context: Context, shopId: Long, customerId: Long, name: String) {
        notify(context, shopId, customerId, base(context, shopId, customerId).setContentText(context.getString(R.string.contacts_taken, name)))
    }

    fun failed(context: Context, shopId: Long, customerId: Long) {
        notify(context, shopId, customerId, base(context, shopId, customerId).setContentText(context.getString(R.string.contacts_failed)))
    }

    fun cancel(context: Context, shopId: Long, customerId: Long) {
        NotificationManagerCompat.from(context).cancel(tag(shopId, customerId), 0)
    }

    private fun base(context: Context, shopId: Long, customerId: Long): NotificationCompat.Builder {
        val open = Intent(context, MainActivity::class.java)
            .addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_SINGLE_TOP)
            .putExtra(PushTarget.EXTRA_SCREEN, PushTarget.NUMBERS)
        val tap = PendingIntent.getActivity(context, tag(shopId, customerId).hashCode(), open, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        return NotificationCompat.Builder(context, Notifications.NUMBERS)
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(ContextCompat.getColor(context, R.color.kaya_brand))
            .setContentIntent(tap)
            .setAutoCancel(true)
            // A customer's name and a masked number: kept off the lock screen.
            .setVisibility(NotificationCompat.VISIBILITY_PRIVATE)
    }

    private fun answer(context: Context, shopId: Long, customerId: Long, phone: String, slot: Int): PendingIntent {
        val i = Intent(context, NumberChoiceReceiver::class.java)
            .setAction(ACTION)
            .putExtra(EXTRA_SHOP, shopId)
            .putExtra(EXTRA_CUSTOMER, customerId)
            .putExtra(EXTRA_PHONE, phone)
        return PendingIntent.getBroadcast(context, (tag(shopId, customerId) + slot).hashCode(), i, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
    }

    private fun notify(context: Context, shopId: Long, customerId: Long, n: NotificationCompat.Builder) {
        if (!Notifications.allowed(context)) return
        try {
            NotificationManagerCompat.from(context).notify(tag(shopId, customerId), 0, n.build())
        } catch (_: SecurityException) {
        }
    }
}
