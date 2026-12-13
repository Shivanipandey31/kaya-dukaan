package com.kayadukaan.app.push

import android.Manifest
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import androidx.core.app.NotificationChannelCompat
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import com.kayadukaan.app.MainActivity
import com.kayadukaan.app.R

/** The app's notification channels, named in the app's language, and showing one notification. */
object Notifications {
    const val SUMMARY = "summary"
    const val ENTRIES = "entries"
    const val NUMBERS = "numbers"

    /** Made again on every start, so the names follow a change of language. */
    fun createChannels(context: Context) {
        NotificationManagerCompat.from(context).createNotificationChannelsCompat(
            listOf(
                NotificationChannelCompat.Builder(SUMMARY, NotificationManagerCompat.IMPORTANCE_DEFAULT)
                    .setName(context.getString(R.string.channel_summary))
                    .setDescription(context.getString(R.string.channel_summary_desc))
                    .build(),
                NotificationChannelCompat.Builder(ENTRIES, NotificationManagerCompat.IMPORTANCE_DEFAULT)
                    .setName(context.getString(R.string.channel_entries))
                    .setDescription(context.getString(R.string.channel_entries_desc))
                    .build(),
                NotificationChannelCompat.Builder(NUMBERS, NotificationManagerCompat.IMPORTANCE_DEFAULT)
                    .setName(context.getString(R.string.channel_numbers))
                    .setDescription(context.getString(R.string.channel_numbers_desc))
                    .build(),
            ),
        )
    }

    fun allowed(context: Context): Boolean =
        NotificationManagerCompat.from(context).areNotificationsEnabled() &&
            (android.os.Build.VERSION.SDK_INT < 33 ||
                ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED)

    /** Shows a notification that arrived while the app was open; Android shows the others itself. */
    fun show(context: Context, channel: String?, tag: String?, title: String?, body: String?, data: Map<String, String>) {
        if (!allowed(context) || (title.isNullOrBlank() && body.isNullOrBlank())) return
        val open = Intent(context, MainActivity::class.java)
            .addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_SINGLE_TOP)
        PushTarget.screen(data[PushTarget.EXTRA_SCREEN])?.let { open.putExtra(PushTarget.EXTRA_SCREEN, it) }
        PushTarget.shop(data[PushTarget.EXTRA_SHOP])?.let { open.putExtra(PushTarget.EXTRA_SHOP, it.toString()) }
        val tap = PendingIntent.getActivity(context, 0, open, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        val n = NotificationCompat.Builder(context, if (channel == ENTRIES) ENTRIES else SUMMARY)
            .setSmallIcon(R.drawable.ic_notification)
            .setColor(ContextCompat.getColor(context, R.color.kaya_brand))
            .setContentTitle(title)
            .setContentText(body)
            .setContentIntent(tap)
            .setAutoCancel(true)
            .build()
        try {
            NotificationManagerCompat.from(context).notify(tag ?: channel ?: SUMMARY, 0, n)
        } catch (_: SecurityException) {
        }
    }
}
