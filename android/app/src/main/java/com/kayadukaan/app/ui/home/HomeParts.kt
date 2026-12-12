package com.kayadukaan.app.ui.home

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandVertically
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.foundation.text.TextAutoSize
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Settings
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kayadukaan.app.R
import com.kayadukaan.app.data.api.Customer
import com.kayadukaan.app.data.api.DaySummary
import com.kayadukaan.app.data.api.Entry
import com.kayadukaan.app.data.api.Message
import com.kayadukaan.app.data.api.Shop
import com.kayadukaan.app.ui.theme.LocalLedgerColors
import com.kayadukaan.app.ui.theme.MoneyStyle
import com.kayadukaan.app.ui.theme.SaffronGradient
import com.kayadukaan.app.util.ago
import com.kayadukaan.app.util.rupees

@Composable
fun HomeHeader(shop: Shop?, live: Boolean, onSettings: () -> Unit) {
    Box(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(bottomStart = 28.dp, bottomEnd = 28.dp))
            .background(SaffronGradient)
            .statusBarsPadding()
            .padding(start = 20.dp, end = 8.dp, top = 8.dp, bottom = 56.dp),
    ) {
        Column(Modifier.padding(end = 48.dp, top = 8.dp)) {
            LiveChip(live)
            Spacer(Modifier.height(10.dp))
            Text(
                text = shop?.name?.ifBlank { null } ?: stringResource(R.string.home_new_shop),
                style = MaterialTheme.typography.headlineMedium,
                color = Color.White,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                text = stringResource(
                    when {
                        shop == null -> R.string.home_sub
                        !shop.onboarded -> R.string.home_not_onboarded
                        shop.paused -> R.string.home_paused
                        else -> R.string.home_sub
                    },
                ),
                style = MaterialTheme.typography.bodyMedium,
                color = Color.White.copy(alpha = 0.88f),
            )
        }
        IconButton(onClick = onSettings, modifier = Modifier.align(Alignment.TopEnd)) {
            Icon(Icons.Outlined.Settings, contentDescription = stringResource(R.string.home_settings), tint = Color.White)
        }
    }
}

@Composable
private fun LiveChip(live: Boolean) {
    val pulse = rememberInfiniteTransition(label = "live")
    val a by pulse.animateFloat(0.35f, 1f, infiniteRepeatable(tween(900), RepeatMode.Reverse), label = "a")
    Row(
        Modifier
            .clip(CircleShape)
            .background(Color.White.copy(alpha = 0.18f))
            .padding(horizontal = 10.dp, vertical = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier
                .size(8.dp)
                .clip(CircleShape)
                .background(if (live) Color(0xFFB2F2BB).copy(alpha = a) else Color.White.copy(alpha = 0.5f)),
        )
        Spacer(Modifier.size(6.dp))
        Text(
            stringResource(if (live) R.string.home_live else R.string.home_offline),
            style = MaterialTheme.typography.labelMedium,
            color = Color.White,
        )
    }
}

@Composable
fun StatsRow(today: DaySummary, modifier: Modifier = Modifier) {
    val c = LocalLedgerColors.current
    Row(modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        StatCard(
            stringResource(R.string.home_total),
            rupees(today.outstanding),
            pluralStringResource(R.plurals.home_owe, today.customersOwing, today.customersOwing),
            MaterialTheme.colorScheme.onSurface,
            Modifier.weight(1f),
        )
        StatCard(
            stringResource(R.string.home_today),
            rupees(today.creditGiven),
            pluralStringResource(R.plurals.home_entries, today.creditCount, today.creditCount),
            if (today.creditGiven > 0) c.credit else c.muted,
            Modifier.weight(1f),
        )
        StatCard(
            stringResource(R.string.home_paid),
            rupees(today.paymentsReceived),
            pluralStringResource(R.plurals.home_payments, today.paymentCount, today.paymentCount),
            if (today.paymentsReceived > 0) c.payment else c.muted,
            Modifier.weight(1f),
        )
    }
}

@Composable
private fun StatCard(label: String, value: String, note: String, color: Color, modifier: Modifier) {
    Card(
        modifier = modifier,
        shape = MaterialTheme.shapes.medium,
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLowest),
        elevation = CardDefaults.cardElevation(defaultElevation = 3.dp),
    ) {
        Column(Modifier.padding(horizontal = 12.dp, vertical = 14.dp)) {
            Text(
                label,
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(4.dp))
            BasicText(
                value,
                style = MoneyStyle.copy(color = color),
                maxLines = 1,
                autoSize = TextAutoSize.StepBased(minFontSize = 12.sp, maxFontSize = MoneyStyle.fontSize),
            )
            Text(
                note,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

@Composable
fun KindChip(credit: Boolean) {
    val c = LocalLedgerColors.current
    val color = if (credit) c.credit else c.payment
    Text(
        stringResource(if (credit) R.string.chip_credit else R.string.chip_paid),
        style = MaterialTheme.typography.labelSmall,
        color = color,
        modifier = Modifier
            .clip(CircleShape)
            .background(color.copy(alpha = 0.12f))
            .padding(horizontal = 8.dp, vertical = 2.dp),
    )
}

@Composable
private fun WarnChip() {
    val c = LocalLedgerColors.current
    Text(
        stringResource(R.string.chip_overdue),
        style = MaterialTheme.typography.labelSmall,
        color = c.warn,
        modifier = Modifier
            .clip(CircleShape)
            .background(c.warn.copy(alpha = 0.14f))
            .padding(horizontal = 8.dp, vertical = 2.dp),
    )
}

private val avatarColors = listOf(
    Color(0xFFFFA94D), Color(0xFF74C0FC), Color(0xFF8CE99A), Color(0xFFB197FC), Color(0xFFFF8787), Color(0xFF63E6BE),
)

@Composable
private fun Avatar(name: String, id: Long) {
    Box(
        Modifier
            .size(42.dp)
            .clip(CircleShape)
            .background(avatarColors[(id % avatarColors.size).toInt()]),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            name.trim().take(1).uppercase(),
            style = MaterialTheme.typography.titleMedium,
            color = Color(0xFF2B1A0E),
        )
    }
}

@Composable
fun CustomerRow(c: Customer, expanded: Boolean, entries: List<Entry>, onClick: () -> Unit) {
    val colors = LocalLedgerColors.current
    val bg by animateColorAsState(
        if (expanded) MaterialTheme.colorScheme.surfaceContainer else MaterialTheme.colorScheme.surfaceContainerLowest,
        label = "bg",
    )
    Card(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 5.dp),
        shape = MaterialTheme.shapes.medium,
        colors = CardDefaults.cardColors(containerColor = bg),
        onClick = onClick,
    ) {
        Row(Modifier.padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
            Avatar(c.name, c.id)
            Spacer(Modifier.size(12.dp))
            Column(Modifier.weight(1f)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(c.name, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
                    if (c.overdue) {
                        Spacer(Modifier.size(6.dp))
                        WarnChip()
                    }
                }
                Text(ago(c.lastEntry), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Column(horizontalAlignment = Alignment.End) {
                when {
                    c.balance > 0 -> {
                        Text(rupees(c.balance), style = MaterialTheme.typography.titleMedium.copy(fontWeight = FontWeight.Bold), color = colors.credit)
                        Text(stringResource(R.string.due), style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    c.balance < 0 -> Text(stringResource(R.string.balance_advance, rupees(-c.balance)), style = MaterialTheme.typography.titleSmall, color = colors.payment)
                    else -> Text(stringResource(R.string.balance_clear), style = MaterialTheme.typography.titleSmall, color = colors.payment)
                }
            }
        }
        AnimatedVisibility(expanded, enter = expandVertically(), exit = shrinkVertically()) {
            Column(Modifier.padding(start = 68.dp, end = 14.dp, bottom = 12.dp)) {
                if (entries.isEmpty()) {
                    Text(stringResource(R.string.customer_no_entries), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
                entries.forEach { e ->
                    Row(Modifier.padding(vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                        KindChip(e.isCredit)
                        Spacer(Modifier.size(8.dp))
                        Text(
                            listOf(ago(e.createdAt), e.items).filter { it.isNotBlank() }.joinToString(" · "),
                            style = MaterialTheme.typography.bodySmall,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.weight(1f),
                        )
                        Text(rupees(e.amount), style = MaterialTheme.typography.labelLarge)
                    }
                }
            }
        }
    }
}

@Composable
fun EntryRow(e: Entry, flash: Boolean) {
    val colors = LocalLedgerColors.current
    val undone = e.undoneAt != null
    val bg by animateColorAsState(
        if (flash) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surfaceContainerLowest,
        tween(600),
        label = "flash",
    )
    Surface(
        color = bg,
        shape = MaterialTheme.shapes.medium,
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 4.dp),
    ) {
        Column(Modifier.padding(14.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    e.customerName,
                    style = MaterialTheme.typography.titleSmall,
                    textDecoration = if (undone) TextDecoration.LineThrough else null,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.weight(1f, fill = false),
                )
                Spacer(Modifier.size(8.dp))
                KindChip(e.isCredit)
                Spacer(Modifier.weight(1f))
                Text(
                    rupees(e.amount),
                    style = MaterialTheme.typography.titleMedium.copy(fontWeight = FontWeight.Bold),
                    color = if (undone) colors.muted else if (e.isCredit) colors.credit else colors.payment,
                    textDecoration = if (undone) TextDecoration.LineThrough else null,
                )
            }
            val meta = buildList {
                add(ago(e.createdAt))
                if (e.source == "whatsapp") add(stringResource(R.string.via_whatsapp))
                e.writtenBy?.name?.takeIf { it.isNotBlank() }?.let(::add)
                if (undone) add(stringResource(R.string.entry_undone))
            }.filter { it.isNotBlank() }.joinToString(" · ")
            Text(meta, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            if (e.transcript.isNotBlank()) {
                Spacer(Modifier.height(4.dp))
                Text(
                    "“${e.transcript}”",
                    style = MaterialTheme.typography.bodyMedium,
                    fontStyle = FontStyle.Italic,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
    }
}

@Composable
fun MessageBubble(m: Message) {
    val kaya = m.fromKaya
    Row(
        Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 4.dp),
        horizontalArrangement = if (kaya) Arrangement.Start else Arrangement.End,
    ) {
        Column(horizontalAlignment = if (kaya) Alignment.Start else Alignment.End) {
            Surface(
                color = if (kaya) MaterialTheme.colorScheme.surfaceContainerLowest else MaterialTheme.colorScheme.primary,
                contentColor = if (kaya) MaterialTheme.colorScheme.onSurface else MaterialTheme.colorScheme.onPrimary,
                shape = RoundedCornerShape(
                    topStart = 18.dp,
                    topEnd = 18.dp,
                    bottomStart = if (kaya) 4.dp else 18.dp,
                    bottomEnd = if (kaya) 18.dp else 4.dp,
                ),
                shadowElevation = if (kaya) 1.dp else 0.dp,
                modifier = Modifier.widthIn(max = 300.dp),
            ) {
                Column(Modifier.padding(horizontal = 14.dp, vertical = 10.dp)) {
                    Text(m.text, style = MaterialTheme.typography.bodyLarge)
                    entryCardOf(cardOfMeta(m.meta))?.let {
                        Spacer(Modifier.height(8.dp))
                        EntryCardView(it)
                    }
                }
            }
            val meta = buildList {
                if (kaya) add(stringResource(R.string.kaya_name))
                if (m.source == "whatsapp") add(stringResource(R.string.via_whatsapp))
                add(ago(m.createdAt))
            }.filter { it.isNotBlank() }.joinToString(" · ")
            Text(meta, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.padding(4.dp))
        }
    }
}

@Composable
fun EntryCardView(card: EntryCard) {
    val colors = LocalLedgerColors.current
    val credit = card.kind == "credit"
    Surface(
        color = MaterialTheme.colorScheme.surfaceContainer,
        shape = MaterialTheme.shapes.small,
        modifier = Modifier.fillMaxWidth(),
    ) {
        Column(Modifier.padding(12.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(card.customer, style = MaterialTheme.typography.labelLarge, modifier = Modifier.weight(1f))
                KindChip(credit)
            }
            Spacer(Modifier.height(6.dp))
            HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
            Spacer(Modifier.height(6.dp))
            Row(verticalAlignment = Alignment.Bottom) {
                Text(rupees(card.amount), style = MoneyStyle, color = if (credit) colors.credit else colors.payment, modifier = Modifier.weight(1f))
                Text(
                    stringResource(R.string.due) + " " + rupees(card.balance),
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (card.items.isNotBlank()) {
                Text(card.items, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

@Composable
fun EmptyNote(text: String) {
    Text(
        text,
        style = MaterialTheme.typography.bodyMedium,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(horizontal = 24.dp, vertical = 28.dp),
    )
}

@Composable
fun OverdueNote(count: Int) {
    if (count <= 0) return
    val c = LocalLedgerColors.current
    Text(
        pluralStringResource(R.plurals.home_unpaid, count, count),
        style = MaterialTheme.typography.labelLarge,
        color = c.warn,
        modifier = Modifier
            .padding(horizontal = 16.dp, vertical = 6.dp)
            .clip(CircleShape)
            .background(c.warn.copy(alpha = 0.12f))
            .padding(horizontal = 12.dp, vertical = 6.dp),
    )
}
