package com.kayadukaan.app.ui.whatsapp

import android.content.Context
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.kayadukaan.app.R
import com.kayadukaan.app.ui.brand.WhatsAppGlyph
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.Space
import com.kayadukaan.app.util.WhatsAppApps
import com.kayadukaan.app.util.WhatsAppChoice

/**
 * Opens a wa.me link in the right WhatsApp. With both WhatsApp and WhatsApp Business on the phone
 * it asks which, and opens that one by its package, so Kaya's chat never lands in the wrong app.
 */
@Stable
class WhatsAppOpener(private val context: Context) {
    /** The link waiting for the person to pick an app, and the apps to pick from. */
    var picking by mutableStateOf<Pair<String, List<String>>?>(null)
        internal set

    /** Set when no app could open the link. */
    var failed by mutableStateOf(false)
        internal set

    fun open(link: String) {
        failed = false
        when (val c = WhatsAppApps.choose(WhatsAppApps.installed(context))) {
            is WhatsAppChoice.Pick -> picking = link to c.pkgs
            is WhatsAppChoice.One -> failed = !WhatsAppApps.open(context, link, c.pkg)
            WhatsAppChoice.None -> failed = !WhatsAppApps.open(context, link, null)
        }
    }

    fun openIn(pkg: String) {
        val (link, _) = picking ?: return
        picking = null
        failed = !WhatsAppApps.open(context, link, pkg)
    }

    fun cancel() {
        picking = null
    }
}

@Composable
fun rememberWhatsAppOpener(): WhatsAppOpener {
    val context = LocalContext.current
    return remember(context) { WhatsAppOpener(context) }
}

/** The "which WhatsApp?" question, shown while [opener] waits for a pick. */
@Composable
fun WhatsAppPicker(opener: WhatsAppOpener) {
    val (_, pkgs) = opener.picking ?: return
    AlertDialog(
        onDismissRequest = opener::cancel,
        containerColor = Kaya.Surface,
        title = { Text(stringResource(R.string.link_pick_title), style = MaterialTheme.typography.titleLarge, color = Kaya.Text) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(Space.s)) {
                pkgs.forEach { pkg ->
                    AppRow(
                        stringResource(if (pkg == WhatsAppApps.BUSINESS) R.string.link_pick_business else R.string.link_pick_whatsapp),
                        onClick = { opener.openIn(pkg) },
                    )
                }
            }
        },
        confirmButton = {},
        dismissButton = {
            TextButton(onClick = opener::cancel, modifier = Modifier.heightIn(min = 48.dp)) {
                Text(stringResource(R.string.settings_cancel), style = MaterialTheme.typography.titleSmall, color = Kaya.Ink2)
            }
        },
    )
}

@Composable
private fun AppRow(name: String, onClick: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .heightIn(min = 56.dp)
            .clip(MaterialTheme.shapes.small)
            .border(1.dp, Kaya.Border, MaterialTheme.shapes.small)
            .clickable(role = Role.Button, onClick = onClick)
            .padding(horizontal = Space.m),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier
                .size(32.dp)
                .clip(CircleShape)
                .background(Kaya.WhatsApp),
            contentAlignment = Alignment.Center,
        ) {
            Icon(WhatsAppGlyph, contentDescription = null, tint = Kaya.Surface, modifier = Modifier.size(18.dp))
        }
        Spacer(Modifier.width(Space.m))
        Text(name, style = MaterialTheme.typography.titleMedium, color = Kaya.Text)
    }
}
