package com.kayadukaan.app.ui.contacts

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.provider.Settings
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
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
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.outlined.Contacts
import androidx.compose.material.icons.outlined.Lock
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material.icons.outlined.WarningAmber
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kayadukaan.app.R
import com.kayadukaan.app.data.api.Customer
import com.kayadukaan.app.data.auth.Phone
import com.kayadukaan.app.data.contacts.PhoneContact
import com.kayadukaan.app.ui.brand.GhostButton
import com.kayadukaan.app.ui.brand.KayaButton
import com.kayadukaan.app.ui.brand.Tag
import com.kayadukaan.app.ui.home.SquareIconButton
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.Space
import com.kayadukaan.app.ui.theme.SystemBarIcons
import com.kayadukaan.app.ui.theme.findActivity
import com.kayadukaan.app.util.rupees

private val CardShape = RoundedCornerShape(16.dp)

/** 9812345678 as 98123 45678. */
fun showNumber(phone: String): String = if (phone.length == 10) phone.take(5) + " " + phone.drop(5) else phone

private enum class Access { Unknown, Explain, Allowed, NotNow, Blocked }

@Composable
fun ContactsScreen(vm: ContactsViewModel, onBack: () -> Unit) {
    val ui by vm.ui.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val resources = LocalResources.current
    val snackbar = remember { SnackbarHostState() }
    var access by rememberSaveable { mutableStateOf(Access.Unknown) }
    var picking by remember { mutableStateOf<Customer?>(null) }
    SystemBarIcons(dark = true)

    fun granted() = ContextCompat.checkSelfPermission(context, Manifest.permission.READ_CONTACTS) == PackageManager.PERMISSION_GRANTED

    LifecycleResumeEffect(Unit) {
        when {
            granted() -> {
                access = Access.Allowed
                vm.readContacts()
            }
            access == Access.Unknown || access == Access.Allowed -> access = Access.Explain
        }
        onPauseOrDispose { }
    }
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { ok ->
        access = when {
            ok -> Access.Allowed.also { vm.readContacts() }
            context.findActivity()?.let { ActivityCompat.shouldShowRequestPermissionRationale(it, Manifest.permission.READ_CONTACTS) } == true -> Access.NotNow
            else -> Access.Blocked
        }
    }

    LaunchedEffect(vm) {
        vm.notices.collect { n ->
            snackbar.showSnackbar(
                resources.getString(
                    when (n) {
                        ContactsNotice.Saved -> R.string.contacts_saved
                        ContactsNotice.Removed -> R.string.contacts_removed
                        ContactsNotice.MemberPhone -> R.string.contacts_member_phone
                        ContactsNotice.BadPhone -> R.string.error_bad_phone
                        ContactsNotice.OwnerOnly -> R.string.contacts_owner_only
                        ContactsNotice.Network -> R.string.error_network
                        ContactsNotice.Server -> R.string.error_server
                        ContactsNotice.ReadFailed -> R.string.contacts_read_failed
                    },
                ),
            )
        }
    }

    Scaffold(containerColor = Kaya.Ground, contentWindowInsets = WindowInsets(0), snackbarHost = { SnackbarHost(snackbar) }) { padding ->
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
                when {
                    !ui.owner -> Note(Icons.Outlined.Lock, stringResource(R.string.contacts_owner_only))
                    access == Access.Explain -> Disclosure(
                        onAllow = { ask.launch(Manifest.permission.READ_CONTACTS) },
                        onNotNow = { access = Access.NotNow },
                    )
                    access == Access.Blocked -> Blocked(onSettings = {
                        context.startActivity(
                            Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", context.packageName, null))
                                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
                        )
                    })
                    access == Access.NotNow -> Note(Icons.Outlined.Contacts, stringResource(R.string.contacts_not_now_note)) {
                        TextButton(onClick = { access = Access.Explain }, modifier = Modifier.heightIn(min = 48.dp)) {
                            Text(stringResource(R.string.contacts_entry), style = MaterialTheme.typography.titleSmall, color = Kaya.Brand)
                        }
                    }
                    ui.reading -> Note(Icons.Outlined.Contacts, stringResource(R.string.contacts_reading))
                }
            }
            if (ui.loading) {
                item(key = "loading") {
                    Box(Modifier.fillMaxWidth().padding(40.dp), contentAlignment = Alignment.Center) {
                        CircularProgressIndicator(color = Kaya.Brand)
                    }
                }
                return@LazyColumn
            }
            if (ui.customers.isEmpty()) {
                item(key = "empty") { Note(Icons.Outlined.Contacts, stringResource(R.string.contacts_no_customers)) }
                return@LazyColumn
            }
            item(key = "missing") { Label(stringResource(R.string.contacts_missing, ui.missing.size)) }
            if (ui.missing.isEmpty()) item(key = "all") { Note(Icons.Outlined.Contacts, stringResource(R.string.contacts_none_missing)) }
            items(ui.missing, key = { "m" + it.id }) { c ->
                MissingCard(
                    c,
                    suggestions = vm.suggestions(c),
                    contactsRead = ui.contacts != null,
                    enabled = ui.owner,
                    onChoose = { vm.choose(c, it) },
                    onMore = { picking = c },
                )
                Spacer(Modifier.height(Space.s))
            }
            if (ui.saved.isNotEmpty()) {
                item(key = "saved") { Label(stringResource(R.string.contacts_saved_list)) }
                item(key = "savedCard") {
                    Card {
                        ui.saved.forEachIndexed { i, c ->
                            if (i > 0) Box(Modifier.padding(start = Space.m).fillMaxWidth().height(1.dp).background(Kaya.Rule))
                            SavedRow(c, enabled = ui.owner, onChange = { picking = c }, onRemove = { vm.askRemove(c) })
                        }
                    }
                }
            }
            item(key = "end") { Spacer(Modifier.height(Space.l)) }
        }
    }

    picking?.let { c ->
        NumberPicker(
            title = c.name,
            note = null,
            initial = vm.search(""),
            contactsRead = ui.contacts != null,
            search = vm::search,
            onChoose = {
                picking = null
                vm.choose(c, it)
            },
            onTyped = {
                picking = null
                vm.chooseTyped(c, it)
            },
            onDismiss = { picking = null },
        )
    }
    when (val a = ui.ask) {
        is Ask.Save -> SaveDialog(a, ui.saving, onConfirm = vm::confirm, onDismiss = vm::dismiss)
        is Ask.Remove -> RemoveDialog(a.customer.name, ui.saving, onConfirm = vm::confirm, onDismiss = vm::dismiss)
        null -> Unit
    }
}

@Composable
private fun Label(text: String) {
    Text(
        text,
        style = MaterialTheme.typography.titleSmall,
        color = Kaya.Muted,
        modifier = Modifier.padding(start = Space.xs, top = Space.l, bottom = Space.s),
    )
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

/** The prominent disclosure, shown before Android's own question. */
@Composable
private fun Disclosure(onAllow: () -> Unit, onNotNow: () -> Unit) {
    Card {
        Column(Modifier.padding(Space.m)) {
            Box(
                Modifier
                    .size(48.dp)
                    .clip(CircleShape)
                    .background(Kaya.BrandSoft),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Outlined.Contacts, contentDescription = null, tint = Kaya.Brand)
            }
            Spacer(Modifier.height(Space.m))
            Text(stringResource(R.string.contacts_why_title), style = MaterialTheme.typography.titleLarge, color = Kaya.Text)
            Spacer(Modifier.height(Space.s))
            Text(stringResource(R.string.contacts_why_body), style = MaterialTheme.typography.bodyMedium, color = Kaya.Ink2)
            Spacer(Modifier.height(Space.s))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Outlined.Lock, contentDescription = null, tint = Kaya.Muted, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(Space.s))
                Text(stringResource(R.string.contacts_why_stays), style = MaterialTheme.typography.bodySmall, color = Kaya.Muted)
            }
            Spacer(Modifier.height(Space.m))
            KayaButton(stringResource(R.string.contacts_allow), onClick = onAllow, icon = Icons.Outlined.Contacts)
            Spacer(Modifier.height(Space.s))
            GhostButton(stringResource(R.string.contacts_not_now), onClick = onNotNow)
        }
    }
}

@Composable
private fun Blocked(onSettings: () -> Unit) {
    Card {
        Column(Modifier.padding(Space.m)) {
            Text(stringResource(R.string.contacts_blocked), style = MaterialTheme.typography.bodyMedium, color = Kaya.Ink2)
            Spacer(Modifier.height(Space.m))
            GhostButton(stringResource(R.string.contacts_open_settings), onClick = onSettings, color = Kaya.Brand)
        }
    }
}

@Composable
private fun MissingCard(
    c: Customer,
    suggestions: List<PhoneContact>,
    contactsRead: Boolean,
    enabled: Boolean,
    onChoose: (PhoneContact) -> Unit,
    onMore: () -> Unit,
) {
    Card {
        Row(Modifier.padding(start = Space.m, end = Space.m, top = Space.m), verticalAlignment = Alignment.CenterVertically) {
            Text(c.name, style = MaterialTheme.typography.titleMedium, color = Kaya.Text, modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis)
            if (c.balance > 0) Tag(rupees(c.balance), fill = Kaya.UdhaarSoft, ink = Kaya.UdhaarInk)
        }
        if (contactsRead) {
            Text(
                stringResource(if (suggestions.isEmpty()) R.string.contacts_no_match else R.string.contacts_maybe),
                style = MaterialTheme.typography.bodySmall,
                color = Kaya.Muted,
                modifier = Modifier.padding(start = Space.m, end = Space.m, top = Space.xs),
            )
            suggestions.forEach { p -> ContactRow(p, enabled, onClick = { onChoose(p) }) }
        }
        if (enabled) {
            TextButton(onClick = onMore, modifier = Modifier.heightIn(min = 48.dp).padding(start = Space.xs)) {
                Icon(Icons.Outlined.Search, contentDescription = null, tint = Kaya.Brand, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(Space.s))
                Text(
                    stringResource(if (contactsRead) R.string.contacts_search else R.string.contacts_type),
                    style = MaterialTheme.typography.titleSmall,
                    color = Kaya.Brand,
                )
            }
        } else {
            Spacer(Modifier.height(Space.m))
        }
    }
}

/** A contact as saved on the phone, with its whole number: it is the shopkeeper's own phone book. */
@Composable
private fun ContactRow(p: PhoneContact, enabled: Boolean, onClick: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .heightIn(min = 52.dp)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .padding(horizontal = Space.m, vertical = Space.s),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(p.name, style = MaterialTheme.typography.bodyLarge, color = Kaya.Text, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(showNumber(p.phone), style = MaterialTheme.typography.bodySmall, color = Kaya.Muted)
        }
        if (enabled) Text(stringResource(R.string.contacts_choose), style = MaterialTheme.typography.titleSmall, color = Kaya.Brand)
    }
}

@Composable
private fun SavedRow(c: Customer, enabled: Boolean, onChange: () -> Unit, onRemove: () -> Unit) {
    Row(Modifier.fillMaxWidth().padding(horizontal = Space.m, vertical = Space.s), verticalAlignment = Alignment.CenterVertically) {
        Column(Modifier.weight(1f)) {
            Text(c.name, style = MaterialTheme.typography.titleMedium, color = Kaya.Text, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(c.phone, style = MaterialTheme.typography.bodySmall, color = Kaya.Muted)
        }
        if (enabled) {
            TextButton(onClick = onChange, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(stringResource(R.string.contacts_change), style = MaterialTheme.typography.titleSmall, color = Kaya.Brand)
            }
            TextButton(onClick = onRemove, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(stringResource(R.string.contacts_remove), style = MaterialTheme.typography.titleSmall, color = Kaya.UdhaarInk)
            }
        }
    }
}

/**
 * Picks a number for someone: [initial] contacts first (the likely ones), a search over the whole
 * phone book once it was read, and a typed number. Tapping one only chooses it; saving is asked after.
 */
@Composable
fun NumberPicker(
    title: String,
    note: String?,
    initial: List<PhoneContact>,
    contactsRead: Boolean,
    search: (String) -> List<PhoneContact>,
    onChoose: (PhoneContact) -> Unit,
    onTyped: (String) -> Unit,
    onDismiss: () -> Unit,
) {
    var query by rememberSaveable { mutableStateOf("") }
    val found = remember(query, contactsRead, initial) {
        when {
            query.isBlank() -> initial
            contactsRead -> search(query)
            else -> emptyList()
        }
    }
    val typed = Phone.normalize(query)
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Kaya.Surface,
        shape = CardShape,
        title = { Text(title, style = MaterialTheme.typography.titleLarge, color = Kaya.Text) },
        text = {
            Column {
                note?.let {
                    Text(it, style = MaterialTheme.typography.bodyMedium, color = Kaya.Ink2)
                    Spacer(Modifier.height(Space.s))
                }
                OutlinedTextField(
                    value = query,
                    onValueChange = { query = it.take(40) },
                    singleLine = true,
                    placeholder = { Text(stringResource(if (contactsRead) R.string.contacts_search_hint else R.string.contacts_type_hint)) },
                    keyboardOptions = KeyboardOptions(keyboardType = if (contactsRead) KeyboardType.Text else KeyboardType.Phone),
                    shape = MaterialTheme.shapes.medium,
                    modifier = Modifier.fillMaxWidth(),
                )
                Spacer(Modifier.height(Space.s))
                if (typed != null) {
                    TextButton(onClick = { onTyped(query) }, modifier = Modifier.heightIn(min = 48.dp)) {
                        Text(stringResource(R.string.contacts_use_number, showNumber(typed)), style = MaterialTheme.typography.titleSmall, color = Kaya.Brand)
                    }
                }
                LazyColumn(Modifier.heightIn(max = 320.dp)) {
                    items(found, key = { it.name + it.phone }) { p -> ContactRow(p, enabled = true, onClick = { onChoose(p) }) }
                }
            }
        },
        confirmButton = {},
        dismissButton = {
            TextButton(onClick = onDismiss, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(stringResource(R.string.settings_cancel), style = MaterialTheme.typography.titleSmall, color = Kaya.Ink2)
            }
        },
    )
}

@Composable
private fun SaveDialog(a: Ask.Save, saving: Boolean, onConfirm: () -> Unit, onDismiss: () -> Unit) {
    val shared = a.sharedWith
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Kaya.Surface,
        shape = CardShape,
        icon = if (shared != null) {
            { Icon(Icons.Outlined.WarningAmber, contentDescription = null, tint = Kaya.Haldi) }
        } else {
            null
        },
        title = { Text(stringResource(R.string.contacts_confirm_title, a.customer.name), style = MaterialTheme.typography.titleLarge, color = Kaya.Text) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(Space.s)) {
                Text(showNumber(a.phone), style = MaterialTheme.typography.headlineSmall, color = Kaya.Text)
                if (a.contact.isNotEmpty()) {
                    Text(stringResource(R.string.contacts_confirm_contact, a.contact), style = MaterialTheme.typography.bodySmall, color = Kaya.Muted)
                }
                if (shared != null) {
                    Text(
                        stringResource(R.string.contacts_shared, shared, a.customer.name),
                        style = MaterialTheme.typography.bodyMedium,
                        color = Kaya.HaldiInk,
                        modifier = Modifier
                            .clip(MaterialTheme.shapes.small)
                            .background(Kaya.HaldiSoft)
                            .padding(Space.s),
                    )
                }
                Text(stringResource(R.string.contacts_confirm_body, a.customer.name), style = MaterialTheme.typography.bodyMedium, color = Kaya.Ink2)
            }
        },
        confirmButton = {
            KayaButton(
                stringResource(if (shared != null) R.string.contacts_save_anyway else R.string.contacts_save),
                onClick = onConfirm,
                loading = saving,
                modifier = Modifier.widthIn(min = 120.dp),
            )
        },
        dismissButton = {
            TextButton(onClick = onDismiss, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(stringResource(R.string.settings_cancel), style = MaterialTheme.typography.titleSmall, color = Kaya.Ink2)
            }
        },
    )
}

@Composable
private fun RemoveDialog(name: String, saving: Boolean, onConfirm: () -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Kaya.Surface,
        shape = CardShape,
        title = { Text(stringResource(R.string.contacts_remove_title, name), style = MaterialTheme.typography.titleLarge, color = Kaya.Text) },
        text = { Text(stringResource(R.string.contacts_remove_body, name), style = MaterialTheme.typography.bodyMedium, color = Kaya.Ink2) },
        confirmButton = {
            KayaButton(
                stringResource(R.string.contacts_remove),
                onClick = onConfirm,
                loading = saving,
                brush = androidx.compose.ui.graphics.SolidColor(Kaya.Udhaar),
                glow = Kaya.Udhaar,
                modifier = Modifier.widthIn(min = 120.dp),
            )
        },
        dismissButton = {
            TextButton(onClick = onDismiss, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(stringResource(R.string.settings_cancel), style = MaterialTheme.typography.titleSmall, color = Kaya.Ink2)
            }
        },
    )
}
