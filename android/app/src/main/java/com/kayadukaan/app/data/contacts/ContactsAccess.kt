package com.kayadukaan.app.data.contacts

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import androidx.core.content.ContextCompat

/** What tapping Allow does. */
enum class AllowAction { Granted, Ask, OpenSettings }

object ContactsAccess {
    fun granted(context: Context): Boolean =
        ContextCompat.checkSelfPermission(context, Manifest.permission.READ_CONTACTS) == PackageManager.PERMISSION_GRANTED

    /**
     * Android shows its popup until the owner says no twice; after that asking does nothing, so
     * Allow opens the app's page in the phone's Settings instead. [asked] is whether the popup was
     * ever shown; [rationale] is shouldShowRequestPermissionRationale, true after one "no".
     */
    fun action(granted: Boolean, asked: Boolean, rationale: Boolean): AllowAction = when {
        granted -> AllowAction.Granted
        !asked || rationale -> AllowAction.Ask
        else -> AllowAction.OpenSettings
    }
}
