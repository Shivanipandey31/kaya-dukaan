package com.kayadukaan.app.ui.contacts

import android.Manifest
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.provider.Settings
import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.outlined.Contacts
import androidx.compose.material.icons.outlined.Lock
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.core.app.ActivityCompat
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kayadukaan.app.R
import com.kayadukaan.app.data.contacts.AllowAction
import com.kayadukaan.app.data.contacts.ContactsAccess
import com.kayadukaan.app.data.contacts.NameMatch
import com.kayadukaan.app.data.contacts.NumberChoice
import com.kayadukaan.app.data.contacts.PhoneContact
import com.kayadukaan.app.data.session.SettingsStore
import com.kayadukaan.app.ui.brand.GhostButton
import com.kayadukaan.app.ui.brand.KayaButton
import com.kayadukaan.app.ui.home.SquareIconButton
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.Space
import com.kayadukaan.app.ui.theme.SystemBarIcons
import com.kayadukaan.app.ui.theme.findActivity
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

private val CardShape = RoundedCornerShape(16.dp)

/**
 * What every Allow button does: Android's popup while it still shows one, else the app's page in
 * the phone's Settings with a hint, since after two "no"s asking again does nothing. [onResult] is
 * told whether contacts are allowed once the popup answers; a trip to Settings is seen on return.
 */
@Composable
fun rememberAllowContacts(settings: SettingsStore, onResult: (Boolean) -> Unit): () -> Unit {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val launcher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission(), onResult)
    return {
        scope.launch {
            val rationale = context.findActivity()?.let { ActivityCompat.shouldShowRequestPermissionRationale(it, Manifest.permission.READ_CONTACTS) } == true
            when (ContactsAccess.action(ContactsAccess.granted(context), settings.contactsAsked.first(), rationale)) {
                AllowAction.Granted -> onResult(true)
                AllowAction.Ask -> {
                    settings.setContactsAsked()
                    launcher.launch(Manifest.permission.READ_CONTACTS)
                }
                AllowAction.OpenSettings -> openAppSettings(context)
            }
        }
    }
}

private fun openAppSettings(context: Context) {
    context.startActivity(
        Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", context.packageName, null))
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
    )
    Toast.makeText(context, R.string.contacts_settings_hint, Toast.LENGTH_LONG).show()
}

/** The one screen after sign-in that says what Kaya does with contacts, before Android's popup. */
@Composable
fun ContactsIntroScreen(onAllow: () -> Unit, onNotNow: () -> Unit) {
    SystemBarIcons(dark = true)
    Column(
        Modifier
            .fillMaxSize()
            .background(Kaya.Ground)
            .statusBarsPadding()
            .navigationBarsPadding()
            .verticalScroll(rememberScrollState())
            .padding(Space.l),
        verticalArrangement = androidx.compose.foundation.layout.Arrangement.Center,
    ) {
        Box(
            Modifier
                .size(64.dp)
                .clip(CircleShape)
                .background(Kaya.BrandSoft),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Icons.Outlined.Contacts, contentDescription = null, tint = Kaya.Brand)
        }
        Spacer(Modifier.height(Space.l))
        Text(stringResource(R.string.contacts_intro_title), style = MaterialTheme.typography.headlineMedium, color = Kaya.Text)
        Spacer(Modifier.height(Space.m))
        Text(stringResource(R.string.contacts_intro_body), style = MaterialTheme.typography.bodyLarge, color = Kaya.Ink2)
        Spacer(Modifier.height(Space.xl))
        KayaButton(stringResource(R.string.contacts_allow), onClick = onAllow, icon = Icons.Outlined.Contacts)
        Spacer(Modifier.height(Space.s))
        GhostButton(stringResource(R.string.contacts_not_now), onClick = onNotNow)
    }
}

/** The list after contacts are allowed: what was filled, and the names several contacts fit. */
@Composable
fun ContactsScreen(vm: ContactsViewModel, settings: SettingsStore, onBack: () -> Unit) {
    val ui by vm.ui.collectAsStateWithLifecycle()
    val context = LocalContext.current
    SystemBarIcons(dark = true)
    LifecycleResumeEffect(Unit) {
        vm.allowed(ContactsAccess.granted(context))
        onPauseOrDispose { }
    }
    val allow = rememberAllowContacts(settings) { vm.allowed(it) }

    Scaffold(containerColor = Kaya.Ground, contentWindowInsets = WindowInsets(0)) { padding ->
        LazyColumn(
            Modifier
                .fillMaxSize()
                .padding(padding)
                .statusBarsPadding()
                .navigationBarsPadding()
                .padding(horizontal = Space.m),
        ) {
            item(key = "top") {
                Row(Modifier.padding(vertical = Space.s), verticalAlignment = Alignment.CenterVertically) {
                    SquareIconButton(Icons.AutoMirrored.Filled.ArrowBack, stringResource(R.string.settings_back), onClick = onBack)
                    Spacer(Modifier.width(12.dp))
                    Text(stringResource(R.string.contacts_title), style = MaterialTheme.typography.headlineMedium, color = Kaya.Text)
                }
                Spacer(Modifier.height(Space.s))
            }
            when {
                !ui.allowed -> item(key = "off") {
                    Note(Icons.Outlined.Lock, stringResource(R.string.contacts_off_note)) {
                        GhostButton(stringResource(R.string.contacts_allow), onClick = allow, color = Kaya.Brand)
                    }
                }
                ui.working -> item(key = "working") {
                    Row(Modifier.fillMaxWidth().padding(40.dp), verticalAlignment = Alignment.CenterVertically) {
                        CircularProgressIndicator(color = Kaya.Brand, modifier = Modifier.size(24.dp))
                        Spacer(Modifier.width(Space.m))
                        Text(stringResource(R.string.contacts_matching), style = MaterialTheme.typography.bodyMedium, color = Kaya.Ink2)
                    }
                }
                else -> {
                    if (ui.filled > 0) {
                        item(key = "filled") { Note(Icons.Outlined.Contacts, pluralStringResource(R.plurals.contacts_filled, ui.filled, ui.filled)) }
                    }
                    if (ui.failed) {
                        item(key = "failed") { Note(Icons.Outlined.Contacts, stringResource(R.string.contacts_failed)) }
                    }
                    if (ui.choices.isEmpty()) {
                        item(key = "done") {
                            Spacer(Modifier.height(Space.s))
                            Note(Icons.Outlined.Contacts, stringResource(R.string.contacts_all_done)) {
                                GhostButton(stringResource(R.string.contacts_done), onClick = onBack, color = Kaya.Brand)
                            }
                        }
                    }
                    items(ui.choices, key = { "c" + it.customer.id }) { c ->
                        Spacer(Modifier.height(Space.s))
                        ChoiceCard(c, ui.taken[c.customer.id], saving = ui.saving == c.customer.id, onChoose = { vm.choose(c, it) }, onNone = { vm.none(c) })
                    }
                }
            }
            item(key = "end") { Spacer(Modifier.height(Space.l)) }
        }
    }
}

@Composable
private fun Card(content: @Composable ColumnScope.() -> Unit) {
    Column(
        Modifier
            .fillMaxWidth()
            .clip(CardShape)
            .background(Kaya.Surface)
            .border(1.dp, Kaya.Border, CardShape),
        content = content,
    )
}

@Composable
private fun Note(icon: ImageVector, text: String, action: (@Composable () -> Unit)? = null) {
    Card {
        Row(Modifier.padding(Space.m), verticalAlignment = Alignment.CenterVertically) {
            Icon(icon, contentDescription = null, tint = Kaya.Muted, modifier = Modifier.size(20.dp))
            Spacer(Modifier.width(Space.m))
            Text(text, style = MaterialTheme.typography.bodyMedium, color = Kaya.Ink2, modifier = Modifier.weight(1f))
        }
        action?.let { Box(Modifier.padding(start = Space.s, bottom = Space.xs)) { it() } }
    }
}

/** One khata that several contacts fit: a row per contact, then "None of these". Nothing is preselected. */
@Composable
private fun ChoiceCard(c: NumberChoice, taken: String?, saving: Boolean, onChoose: (PhoneContact) -> Unit, onNone: () -> Unit) {
    Card {
        Text(
            stringResource(R.string.contacts_pick, c.customer.name),
            style = MaterialTheme.typography.titleMedium,
            color = Kaya.Text,
            modifier = Modifier.padding(start = Space.m, end = Space.m, top = Space.m, bottom = Space.xs),
        )
        taken?.let {
            Text(
                stringResource(R.string.contacts_taken, it),
                style = MaterialTheme.typography.bodySmall,
                color = Kaya.Udhaar,
                modifier = Modifier.padding(horizontal = Space.m),
            )
        }
        c.contacts.forEach { p ->
            Row(
                Modifier
                    .fillMaxWidth()
                    .heightIn(min = 56.dp)
                    .clickable(enabled = !saving, role = Role.Button) { onChoose(p) }
                    .padding(horizontal = Space.m, vertical = 10.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Column(Modifier.weight(1f)) {
                    Text(p.name, style = MaterialTheme.typography.bodyLarge, color = Kaya.Text)
                    Text(NameMatch.masked(p.phone), style = MaterialTheme.typography.bodySmall, color = Kaya.Muted)
                }
            }
        }
        Box(Modifier.padding(start = Space.s, bottom = Space.xs)) {
            GhostButton(stringResource(R.string.contacts_none_of_them), onClick = onNone, enabled = !saving)
        }
    }
}
