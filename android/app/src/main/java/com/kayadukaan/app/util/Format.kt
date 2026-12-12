package com.kayadukaan.app.util

import android.text.format.DateUtils
import java.time.OffsetDateTime

/** Rupees the way the dashboard shows them, in Indian grouping: ₹1,23,456 or -₹200. */
fun rupees(amount: Long): String {
    val digits = kotlin.math.abs(amount).toString()
    val grouped = if (digits.length <= 3) {
        digits
    } else {
        val head = digits.dropLast(3)
        head.reversed().chunked(2).joinToString(",").reversed() + "," + digits.takeLast(3)
    }
    return (if (amount < 0) "-₹" else "₹") + grouped
}

fun parseTime(ts: String?): Long? = ts?.let { runCatching { OffsetDateTime.parse(it).toInstant().toEpochMilli() }.getOrNull() }

fun ago(ts: String?, now: Long = System.currentTimeMillis()): String {
    val t = parseTime(ts) ?: return ""
    return DateUtils.getRelativeTimeSpanString(t, now, DateUtils.MINUTE_IN_MILLIS, DateUtils.FORMAT_ABBREV_RELATIVE).toString()
}

fun mmss(seconds: Long): String = "%d:%02d".format(seconds / 60, seconds % 60)
