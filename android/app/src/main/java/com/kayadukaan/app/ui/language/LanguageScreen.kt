package com.kayadukaan.app.ui.language

import android.content.Context
import android.content.res.Configuration
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowForward
import androidx.compose.material.icons.filled.Check
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.kayadukaan.app.R
import com.kayadukaan.app.ui.brand.KayaButton
import com.kayadukaan.app.ui.brand.ShopMark
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.KayaFonts
import com.kayadukaan.app.ui.theme.Space
import com.kayadukaan.app.ui.theme.SystemBarIcons
import com.kayadukaan.app.ui.theme.kayaTypography
import com.kayadukaan.app.util.Lang
import java.util.Locale

/** This screen's own words in the language being looked at, before the app switches to it. */
private class Words(val title: String, val subtitle: String, val go: String)

private fun wordsIn(context: Context, lang: String): Words {
    val config = Configuration(context.resources.configuration).apply { setLocale(Locale.forLanguageTag(Lang.tag(lang))) }
    val res = context.createConfigurationContext(config).resources
    return Words(res.getString(R.string.lang_title), res.getString(R.string.lang_subtitle), res.getString(R.string.lang_continue))
}

@Composable
fun LanguageScreen(onChosen: (String) -> Unit) {
    var lang by rememberSaveable { mutableStateOf(Lang.device()) }
    val context = LocalContext.current
    val words = remember(lang) { wordsIn(context, lang) }
    val type = remember(lang) { kayaTypography(KayaFonts.forLang(lang), indic = lang != Lang.EN) }
    SystemBarIcons(dark = true)

    MaterialTheme(typography = type) {
        Screen(words, lang, onPick = { lang = it }, onGo = { onChosen(lang) })
    }
}

@Composable
private fun Screen(words: Words, lang: String, onPick: (String) -> Unit, onGo: () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(Kaya.Ground)
            .safeDrawingPadding()
            .padding(horizontal = Space.l),
    ) {
        Column(
            Modifier
                .weight(1f)
                .verticalScroll(rememberScrollState())
                .padding(top = Space.l),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                ShopMark(34.dp)
                Spacer(Modifier.width(10.dp))
                Text(
                    stringResource(R.string.app_name),
                    style = MaterialTheme.typography.titleLarge.copy(fontFamily = KayaFonts.Latin),
                    color = Kaya.Text,
                )
            }
            Spacer(Modifier.height(Space.xl))
            AnimatedContent(
                targetState = words,
                transitionSpec = { fadeIn(tween(220)) togetherWith fadeOut(tween(150)) },
                label = "words",
            ) { w ->
                Column {
                    Text(w.title, style = MaterialTheme.typography.headlineLarge, color = Kaya.Text)
                    Spacer(Modifier.height(Space.s))
                    Text(w.subtitle, style = MaterialTheme.typography.bodyLarge, color = Kaya.Muted)
                }
            }
            Spacer(Modifier.height(Space.l))
            Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Lang.all.chunked(2).forEach { pair ->
                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        pair.forEach { code ->
                            LangTile(code, lang == code, Modifier.weight(1f)) { onPick(code) }
                        }
                    }
                }
            }
            Spacer(Modifier.height(Space.l))
        }
        KayaButton(
            text = words.go,
            onClick = onGo,
            icon = Icons.AutoMirrored.Filled.ArrowForward,
            modifier = Modifier
                .widthIn(max = 560.dp)
                .padding(bottom = Space.m),
        )
    }
}

private val greetings = mapOf(Lang.HI to "नमस्ते", Lang.EN to "Hello", Lang.KN to "ನಮಸ್ಕಾರ", Lang.TA to "வணக்கம்")

@Composable
private fun LangTile(code: String, selected: Boolean, modifier: Modifier, onClick: () -> Unit) {
    val font = KayaFonts.forLang(code)
    val border by animateColorAsState(if (selected) Kaya.Brand else Kaya.Border, tween(180), label = "border")
    val width by animateDpAsState(if (selected) 2.dp else 1.dp, tween(180), label = "width")
    val fill by animateColorAsState(if (selected) Kaya.BrandSoft else Kaya.Surface, tween(180), label = "fill")
    val shape = MaterialTheme.shapes.large
    Box(
        modifier
            .heightIn(min = 120.dp)
            .clip(shape)
            .background(fill)
            .border(width, border, shape)
            .selectable(selected = selected, role = Role.RadioButton, onClick = onClick)
            .padding(Space.m),
    ) {
        Column(Modifier.align(Alignment.BottomStart)) {
            Text(
                stringResource(Lang.nameRes(code)),
                style = MaterialTheme.typography.headlineMedium.copy(fontFamily = font),
                color = if (selected) Kaya.BrandInk else Kaya.Text,
            )
            Text(
                greetings.getValue(code),
                style = MaterialTheme.typography.bodyMedium.copy(fontFamily = font),
                color = Kaya.Muted,
            )
        }
        AnimatedContent(
            targetState = selected,
            transitionSpec = { scaleIn(tween(180)) + fadeIn(tween(180)) togetherWith scaleOut(tween(120)) + fadeOut(tween(120)) },
            modifier = Modifier.align(Alignment.TopEnd),
            label = "check",
        ) { on ->
            Box(
                Modifier
                    .size(26.dp)
                    .clip(CircleShape)
                    .background(if (on) Kaya.Brand else Color.Transparent)
                    .border(1.5.dp, if (on) Kaya.Brand else Kaya.Control, CircleShape),
                contentAlignment = Alignment.Center,
            ) {
                if (on) Icon(Icons.Filled.Check, contentDescription = null, tint = Color.White, modifier = Modifier.size(16.dp))
            }
        }
    }
}
