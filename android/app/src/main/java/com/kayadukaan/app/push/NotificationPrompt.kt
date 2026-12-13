package com.kayadukaan.app.push

import android.Manifest
import android.os.Build
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import com.kayadukaan.app.R
import com.kayadukaan.app.data.session.SessionRepository
import com.kayadukaan.app.data.session.SettingsStore
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

/**
 * On Android 13 and later, asks the owner once, a moment after the khata opens, whether Kaya may
 * notify them, saying first what for. Helpers get no notifications, so they are never asked.
 */
@Composable
fun NotificationPrompt(sessions: SessionRepository, settings: SettingsStore) {
    if (Build.VERSION.SDK_INT < 33) return
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var show by remember { mutableStateOf(false) }
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { }

    LaunchedEffect(Unit) {
        if (Notifications.allowed(context) || settings.notificationsAsked.first()) return@LaunchedEffect
        if (sessions.session.first()?.role != "owner") return@LaunchedEffect
        delay(2_000)
        show = true
    }

    if (show) {
        val done = { allow: Boolean ->
            show = false
            scope.launch { settings.setNotificationsAsked() }
            if (allow) ask.launch(Manifest.permission.POST_NOTIFICATIONS)
        }
        AlertDialog(
            onDismissRequest = { done(false) },
            title = { Text(stringResource(R.string.notify_ask_title)) },
            text = { Text(stringResource(R.string.notify_ask_body)) },
            confirmButton = { TextButton(onClick = { done(true) }) { Text(stringResource(R.string.notify_ask_yes)) } },
            dismissButton = { TextButton(onClick = { done(false) }) { Text(stringResource(R.string.notify_ask_no)) } },
        )
    }
}
