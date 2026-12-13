package com.kayadukaan.app.util

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import androidx.core.net.toUri

/** Which WhatsApp to open Kaya's chat in, from the ones on the phone. */
sealed interface WhatsAppChoice {
    /** Neither is installed: the link opens in the browser, which offers WhatsApp's own page. */
    data object None : WhatsAppChoice

    data class One(val pkg: String) : WhatsAppChoice

    /** Both are installed: the person picks, since the shop may run on either. */
    data class Pick(val pkgs: List<String>) : WhatsAppChoice
}

object WhatsAppApps {
    const val WHATSAPP = "com.whatsapp"
    const val BUSINESS = "com.whatsapp.w4b"
    val all = listOf(WHATSAPP, BUSINESS)

    fun choose(installed: Collection<String>): WhatsAppChoice {
        val found = all.filter { it in installed }
        return when (found.size) {
            0 -> WhatsAppChoice.None
            1 -> WhatsAppChoice.One(found[0])
            else -> WhatsAppChoice.Pick(found)
        }
    }

    fun installed(context: Context): List<String> = all.filter { pkg ->
        try {
            context.packageManager.getPackageInfo(pkg, 0)
            true
        } catch (_: PackageManager.NameNotFoundException) {
            false
        }
    }

    /** Opens [link] in the app [pkg] (any app that takes it when null). False when nothing could. */
    fun open(context: Context, link: String, pkg: String?): Boolean {
        val intent = Intent(Intent.ACTION_VIEW, link.toUri()).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        if (pkg != null) intent.setPackage(pkg)
        return try {
            context.startActivity(intent)
            true
        } catch (_: ActivityNotFoundException) {
            pkg != null && open(context, link, null)
        }
    }
}
