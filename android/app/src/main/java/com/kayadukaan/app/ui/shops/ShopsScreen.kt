package com.kayadukaan.app.ui.shops

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.outlined.Storefront
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kayadukaan.app.R
import com.kayadukaan.app.data.api.MyShop
import com.kayadukaan.app.ui.brand.GhostButton
import com.kayadukaan.app.ui.brand.KayaButton
import com.kayadukaan.app.ui.brand.ShopMark
import com.kayadukaan.app.ui.brand.Tag
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.Space

private val CardShape = RoundedCornerShape(16.dp)

/** "Which shop?": every shop of the number, after sign-in or when the open one was taken away. */
@Composable
fun ShopPickerScreen(vm: ShopsViewModel, onOpened: (ShopsEvent.Opened) -> Unit) {
    val ui by vm.ui.collectAsStateWithLifecycle()
    LaunchedEffect(vm) { vm.load(choose = true) }
    LaunchedEffect(vm) { vm.events.collect { if (it is ShopsEvent.Opened) onOpened(it) } }

    Column(
        Modifier
            .fillMaxSize()
            .background(Kaya.Ground)
            .statusBarsPadding()
            .verticalScroll(rememberScrollState())
            .navigationBarsPadding()
            .padding(horizontal = Space.m, vertical = Space.l),
    ) {
        when {
            ui.asking -> {
                ShopMark(48.dp)
                Spacer(Modifier.height(Space.m))
                if (ui.lost) {
                    Text(
                        stringResource(R.string.shops_gone),
                        style = MaterialTheme.typography.bodyMedium,
                        color = Kaya.UdhaarInk,
                        modifier = Modifier
                            .fillMaxWidth()
                            .clip(RoundedCornerShape(10.dp))
                            .background(Kaya.UdhaarSoft)
                            .padding(Space.m),
                    )
                    Spacer(Modifier.height(Space.m))
                }
                Text(stringResource(R.string.shops_pick_title), style = MaterialTheme.typography.headlineMedium, color = Kaya.Text)
                Spacer(Modifier.height(Space.xs))
                Text(stringResource(R.string.shops_pick_sub), style = MaterialTheme.typography.bodyMedium, color = Kaya.Muted)
                Spacer(Modifier.height(Space.l))
                Column(verticalArrangement = Arrangement.spacedBy(Space.s)) {
                    ui.shops.forEach { s ->
                        ShopRow(
                            s,
                            current = false,
                            onClick = { vm.pick(s) },
                            modifier = Modifier
                                .clip(CardShape)
                                .background(Kaya.Surface)
                                .border(1.dp, Kaya.Border, CardShape),
                        )
                    }
                }
            }
            ui.failed -> Column(Modifier.fillMaxWidth().padding(top = Space.xxl), horizontalAlignment = Alignment.CenterHorizontally) {
                Text(stringResource(R.string.shops_load_failed), style = MaterialTheme.typography.bodyLarge, color = Kaya.Text)
                Spacer(Modifier.height(Space.m))
                GhostButton(stringResource(R.string.shops_retry), onClick = { vm.load(choose = true) }, color = Kaya.Brand)
            }
            else -> Box(Modifier.fillMaxWidth().padding(top = Space.xxl), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(color = Kaya.Brand)
            }
        }
    }
}

/** One shop: its name, the number's role there, and whether WhatsApp has it open or it is off. */
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun ShopRow(shop: MyShop, current: Boolean, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Row(
        modifier
            .fillMaxWidth()
            .heightIn(min = 64.dp)
            .clickable(role = Role.Button, onClick = onClick)
            .padding(horizontal = Space.m, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier
                .size(40.dp)
                .clip(RoundedCornerShape(10.dp))
                .background(if (current) Kaya.Brand else Kaya.BrandSoft),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Icons.Outlined.Storefront, contentDescription = null, tint = if (current) Kaya.Surface else Kaya.Brand)
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                shop.name.ifBlank { stringResource(R.string.home_new_shop) },
                style = MaterialTheme.typography.titleMedium,
                color = Kaya.Text,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(Space.xs))
            FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Tag(
                    stringResource(if (shop.owner) R.string.role_owner else R.string.role_helper),
                    fill = if (shop.owner) Kaya.BrandSoft else Kaya.HaldiSoft,
                    ink = if (shop.owner) Kaya.BrandInk else Kaya.HaldiInk,
                )
                if (shop.whatsappActive) Tag(stringResource(R.string.shops_whatsapp_open), fill = Kaya.BrandSoft, ink = Kaya.WhatsAppDeep)
                if (shop.switchedOff) Tag(stringResource(R.string.shops_switched_off), fill = Kaya.UdhaarSoft, ink = Kaya.UdhaarInk)
            }
        }
        if (current) {
            Spacer(Modifier.width(Space.s))
            Icon(Icons.Filled.Check, contentDescription = stringResource(R.string.shops_open_now), tint = Kaya.Brand)
        }
    }
}

/** The list under the shop name at the top of Home: switch without signing in again, or add one. */
@Composable
fun ShopSwitcher(expanded: Boolean, ui: ShopsUi, onPick: (MyShop) -> Unit, onAdd: () -> Unit, onDismiss: () -> Unit) {
    DropdownMenu(
        expanded = expanded,
        onDismissRequest = onDismiss,
        shape = CardShape,
        containerColor = Kaya.Surface,
        modifier = Modifier.widthIn(min = 260.dp, max = 340.dp),
    ) {
        Text(
            stringResource(R.string.shops_switch),
            style = MaterialTheme.typography.labelMedium,
            color = Kaya.Muted,
            modifier = Modifier.padding(horizontal = Space.m, vertical = Space.s),
        )
        ui.shops.forEach { s ->
            ShopRow(s, current = s.id == ui.openId, onClick = {
                onDismiss()
                onPick(s)
            })
        }
        HorizontalDivider(color = Kaya.Rule, modifier = Modifier.padding(vertical = Space.xs))
        AddShopRow(onClick = {
            onDismiss()
            onAdd()
        })
    }
}

/** "Add a new shop", in the switcher and in Settings. */
@Composable
fun AddShopRow(onClick: () -> Unit, modifier: Modifier = Modifier) {
    Row(
        modifier
            .fillMaxWidth()
            .heightIn(min = 52.dp)
            .clickable(role = Role.Button, onClick = onClick)
            .padding(horizontal = Space.m),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier
                .size(32.dp)
                .clip(CircleShape)
                .background(Kaya.BrandSoft),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Icons.Filled.Add, contentDescription = null, tint = Kaya.Brand, modifier = Modifier.size(20.dp))
        }
        Spacer(Modifier.width(12.dp))
        Text(stringResource(R.string.shops_add), style = MaterialTheme.typography.titleSmall, color = Kaya.Brand)
    }
}

/** The add-shop popup: only the name; language and owner's name come from the number's shop. */
@Composable
fun AddShopDialog(ui: ShopsUi, onName: (String) -> Unit, onAdd: () -> Unit, onCancel: () -> Unit) {
    if (!ui.adding) return
    val focus = remember { FocusRequester() }
    LaunchedEffect(Unit) { runCatching { focus.requestFocus() } }
    AlertDialog(
        onDismissRequest = onCancel,
        containerColor = Kaya.Surface,
        shape = CardShape,
        icon = {
            Box(
                Modifier
                    .size(48.dp)
                    .clip(CircleShape)
                    .background(Kaya.BrandSoft),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Outlined.Storefront, contentDescription = null, tint = Kaya.Brand)
            }
        },
        title = { Text(stringResource(R.string.shops_add_title), style = MaterialTheme.typography.titleLarge, color = Kaya.Text) },
        text = {
            Column {
                Text(stringResource(R.string.shops_add_sub), style = MaterialTheme.typography.bodyMedium, color = Kaya.Muted)
                Spacer(Modifier.height(Space.m))
                OutlinedTextField(
                    value = ui.name,
                    onValueChange = onName,
                    singleLine = true,
                    placeholder = { Text(stringResource(R.string.shops_add_hint)) },
                    isError = ui.problem != null,
                    supportingText = ui.problem?.let { p -> { Text(stringResource(problemText(p)), color = Kaya.Udhaar) } },
                    keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Words, imeAction = ImeAction.Done),
                    keyboardActions = KeyboardActions(onDone = { onAdd() }),
                    shape = MaterialTheme.shapes.medium,
                    modifier = Modifier
                        .fillMaxWidth()
                        .focusRequester(focus),
                )
            }
        },
        confirmButton = {
            KayaButton(
                stringResource(R.string.shops_add_go),
                onClick = onAdd,
                loading = ui.saving,
                modifier = Modifier.widthIn(min = 120.dp),
            )
        },
        dismissButton = {
            TextButton(onClick = onCancel, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(stringResource(R.string.settings_cancel), style = MaterialTheme.typography.titleSmall, color = Kaya.Ink2)
            }
        },
    )
}

fun problemText(p: AddProblem): Int = when (p) {
    AddProblem.Empty -> R.string.shops_name_empty
    AddProblem.Long -> R.string.shops_name_long
    AddProblem.Bad -> R.string.shops_name_bad
    AddProblem.Taken -> R.string.shops_name_taken
    AddProblem.TooMany -> R.string.shops_too_many
    AddProblem.Slow -> R.string.shops_slow
    AddProblem.Network -> R.string.error_network
    AddProblem.Server -> R.string.error_server
}
