package com.kayadukaan.app.ui.login

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsFocusedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.outlined.CloudOff
import androidx.compose.material.icons.outlined.ErrorOutline
import androidx.compose.material.icons.outlined.TimerOff
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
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
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.net.toUri
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kayadukaan.app.R
import com.kayadukaan.app.ui.brand.GhostButton
import com.kayadukaan.app.ui.brand.KayaButton
import com.kayadukaan.app.ui.brand.LiveDot
import com.kayadukaan.app.ui.brand.ShopMark
import com.kayadukaan.app.ui.brand.VoiceScene
import com.kayadukaan.app.ui.brand.WhatsAppGlyph
import com.kayadukaan.app.ui.brand.brandPanel
import com.kayadukaan.app.ui.brand.rememberSceneClock
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.KayaBrush
import com.kayadukaan.app.ui.theme.KayaFonts
import com.kayadukaan.app.ui.theme.Space
import com.kayadukaan.app.ui.theme.SystemBarIcons
import com.kayadukaan.app.util.Lang
import com.kayadukaan.app.util.mmss

@Composable
fun LoginScreen(vm: LoginViewModel, onSignedIn: () -> Unit) {
    val state by vm.flow.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    var noWhatsApp by remember { mutableStateOf(false) }
    var shopReady by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(vm) {
        vm.flow.effects.collect { e ->
            when (e) {
                is LoginEffect.OpenWhatsApp -> noWhatsApp = !openLink(context, e.link)
            }
        }
    }
    LaunchedEffect(vm) {
        vm.signedIn.collect { ok ->
            if (!ok) return@collect
            // A new shop first reads what to do on WhatsApp, as on the website.
            val fresh = (vm.flow.state.value as? LoginState.Verified)?.status?.new == true
            if (fresh) shopReady = true else onSignedIn()
        }
    }
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { vm.flow.checkNow() }
    SystemBarIcons(dark = false)
    val scroll = rememberScrollState()
    LaunchedEffect(state::class) { scroll.animateScrollTo(0) }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(Kaya.Ground)
            .imePadding()
            .verticalScroll(scroll),
    ) {
        Hero()
        Column(
            Modifier
                .widthIn(max = 520.dp)
                .fillMaxWidth()
                .align(Alignment.CenterHorizontally)
                .windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Horizontal))
                .padding(horizontal = Space.l)
                .padding(top = Space.l, bottom = Space.xl)
                .navigationBarsPadding(),
        ) {
            BrandLine()
            Spacer(Modifier.height(Space.l))
            AnimatedContent(
                targetState = state,
                contentKey = { it::class },
                transitionSpec = {
                    (fadeIn(tween(220, delayMillis = 60)) + slideInVertically(tween(260)) { it / 12 }) togetherWith fadeOut(tween(120))
                },
                label = "login",
            ) { s ->
                when (s) {
                    is LoginState.EnterPhone -> PhoneStep(s, vm.flow::onPhoneChange, vm.flow::submit)
                    is LoginState.Waiting -> WaitingStep(s, noWhatsApp, vm.flow)
                    is LoginState.Expired -> ExpiredStep(s, vm.flow)
                    is LoginState.Verified -> VerifiedStep(s.status.new, shopReady, onSignedIn)
                }
            }
        }
    }
}

private fun openLink(context: Context, link: String): Boolean = try {
    context.startActivity(Intent(Intent.ACTION_VIEW, link.toUri()).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
    true
} catch (_: ActivityNotFoundException) {
    false
}

@Composable
private fun Hero() {
    val clock by rememberSceneClock()
    Column(
        Modifier
            .fillMaxWidth()
            .brandPanel()
            .statusBarsPadding()
            .padding(horizontal = Space.l)
            .padding(top = Space.l, bottom = Space.l),
    ) {
        VoiceScene(clock, intro = false, modifier = Modifier.widthIn(max = 280.dp).fillMaxWidth())
        Spacer(Modifier.height(Space.m))
        Text(stringResource(R.string.splash_tagline), style = MaterialTheme.typography.headlineLarge, color = Color.White)
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun BrandLine() {
    val current = Lang.current()
    Column {
        Row(verticalAlignment = Alignment.CenterVertically) {
            ShopMark(34.dp)
            Spacer(Modifier.width(10.dp))
            Text(
                stringResource(R.string.app_name),
                style = MaterialTheme.typography.titleLarge.copy(fontFamily = KayaFonts.Latin),
                color = Kaya.Text,
            )
        }
        Spacer(Modifier.height(Space.m))
        FlowRow(horizontalArrangement = Arrangement.spacedBy(Space.s)) {
            Lang.all.forEach { code ->
                LangPill(code, current == code) { Lang.apply(code) }
            }
        }
    }
}

@Composable
private fun LangPill(code: String, selected: Boolean, onClick: () -> Unit) {
    val fill by animateColorAsState(if (selected) Kaya.Brand else Kaya.Surface, tween(180), label = "fill")
    Box(
        Modifier
            .selectable(
                selected = selected,
                interactionSource = remember { MutableInteractionSource() },
                indication = null,
                role = Role.RadioButton,
                onClick = onClick,
            )
            .heightIn(min = 48.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            stringResource(Lang.nameRes(code)),
            style = MaterialTheme.typography.titleSmall.copy(fontFamily = KayaFonts.forLang(code)),
            color = if (selected) Color.White else Kaya.Ink2,
            modifier = Modifier
                .clip(CircleShape)
                .background(fill)
                .border(1.dp, if (selected) Kaya.Brand else Kaya.Border, CircleShape)
                .padding(horizontal = 14.dp, vertical = 6.dp),
        )
    }
}

@Composable
private fun errorText(e: LoginError): String = stringResource(
    when (e) {
        LoginError.BadPhone -> R.string.error_bad_phone
        LoginError.TooMany -> R.string.error_too_many
        LoginError.WhatsAppOff -> R.string.error_whatsapp_off
        LoginError.Expired -> R.string.error_expired
        LoginError.NoSession -> R.string.error_no_session
        LoginError.Network -> R.string.error_network
        LoginError.Server -> R.string.error_server
    },
)

@Composable
private fun ErrorNote(text: String, icon: androidx.compose.ui.graphics.vector.ImageVector = Icons.Outlined.ErrorOutline) {
    Row(
        Modifier
            .fillMaxWidth()
            .clip(MaterialTheme.shapes.small)
            .background(Kaya.UdhaarSoft)
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.Top,
    ) {
        Icon(icon, contentDescription = null, tint = Kaya.UdhaarInk, modifier = Modifier.size(20.dp).padding(top = 1.dp))
        Spacer(Modifier.width(10.dp))
        Text(text, color = Kaya.UdhaarInk, style = MaterialTheme.typography.bodyMedium)
    }
}

@Composable
private fun Heading(title: String, body: String, color: Color = Kaya.Text) {
    Text(title, style = MaterialTheme.typography.headlineMedium, color = color)
    Spacer(Modifier.height(Space.s))
    Text(body, style = MaterialTheme.typography.bodyLarge, color = Kaya.Muted)
}

@Composable
private fun PhoneStep(s: LoginState.EnterPhone, onChange: (String) -> Unit, onSubmit: () -> Unit) {
    Column {
        Heading(stringResource(R.string.login_title), stringResource(R.string.login_subtitle))
        Spacer(Modifier.height(Space.l))
        Text(stringResource(R.string.login_phone_label), style = MaterialTheme.typography.titleSmall, color = Kaya.Ink2)
        Spacer(Modifier.height(Space.s))
        val bad = s.error == LoginError.BadPhone
        PhoneField(s.phone, onChange, onSubmit, bad)
        if (bad) {
            Spacer(Modifier.height(Space.s))
            Text(stringResource(R.string.login_phone_invalid), style = MaterialTheme.typography.bodyMedium, color = Kaya.Udhaar)
        }
        if (s.error != null && !bad) {
            Spacer(Modifier.height(12.dp))
            ErrorNote(errorText(s.error))
        }
        Spacer(Modifier.height(Space.l))
        KayaButton(
            text = stringResource(if (s.sending) R.string.login_sending else R.string.login_send),
            onClick = onSubmit,
            enabled = s.phone.isNotBlank(),
            loading = s.sending,
            icon = WhatsAppGlyph,
            brush = KayaBrush.WhatsApp,
            glow = Kaya.WhatsAppDeep,
        )
        Spacer(Modifier.height(Space.m))
        Text(
            stringResource(R.string.login_privacy),
            style = MaterialTheme.typography.bodySmall,
            color = Kaya.Muted,
            textAlign = TextAlign.Center,
            modifier = Modifier.fillMaxWidth(),
        )
    }
}

@Composable
private fun PhoneField(phone: String, onChange: (String) -> Unit, onSubmit: () -> Unit, bad: Boolean) {
    val source = remember { MutableInteractionSource() }
    val focused by source.collectIsFocusedAsState()
    val edge by animateColorAsState(
        when {
            bad -> Kaya.Udhaar
            focused -> Kaya.Brand
            else -> Kaya.Control
        },
        tween(150),
        label = "edge",
    )
    val halo by animateColorAsState(
        when {
            bad && focused -> Kaya.UdhaarSoft
            focused -> Kaya.BrandSoft
            else -> Color.Transparent
        },
        tween(150),
        label = "halo",
    )
    val shape = RoundedCornerShape(12.dp)
    val digits = MaterialTheme.typography.headlineSmall.copy(fontFamily = KayaFonts.Latin, fontWeight = null, letterSpacing = 1.sp)
    Box(
        Modifier.drawBehind {
            val o = 4.dp.toPx()
            drawRoundRect(halo, Offset(-o, -o), Size(size.width + 2 * o, size.height + 2 * o), CornerRadius(16.dp.toPx()))
        },
    ) {
        BasicTextField(
            value = phone,
            onValueChange = onChange,
            singleLine = true,
            textStyle = digits.copy(color = Kaya.Text),
            cursorBrush = SolidColor(Kaya.Brand),
            interactionSource = source,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone, imeAction = ImeAction.Send),
            keyboardActions = KeyboardActions(onSend = { onSubmit() }),
            modifier = Modifier.fillMaxWidth(),
            decorationBox = { inner ->
                Row(
                    Modifier
                        .fillMaxWidth()
                        .heightIn(min = 60.dp)
                        .clip(shape)
                        .background(Kaya.Surface)
                        .border(BorderStroke(1.5.dp, edge), shape),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Text(
                        stringResource(R.string.login_phone_prefix),
                        style = MaterialTheme.typography.titleLarge.copy(fontFamily = KayaFonts.Latin, fontWeight = null),
                        color = Kaya.Ink2,
                        modifier = Modifier.padding(horizontal = 14.dp),
                    )
                    Box(Modifier.width(1.dp).height(32.dp).background(Kaya.Border))
                    Box(Modifier.weight(1f).padding(horizontal = 14.dp)) {
                        if (phone.isEmpty()) Text("98123 45678", style = digits, color = Kaya.Muted.copy(alpha = 0.6f))
                        inner()
                    }
                }
            },
        )
    }
}

@Composable
private fun WaitingStep(s: LoginState.Waiting, noWhatsApp: Boolean, flow: LoginFlow) {
    Column {
        Heading(stringResource(R.string.waiting_title), stringResource(R.string.waiting_body))
        Spacer(Modifier.height(Space.l))
        KayaButton(
            text = stringResource(R.string.waiting_open_again),
            onClick = flow::openWhatsAppAgain,
            icon = WhatsAppGlyph,
            brush = KayaBrush.WhatsApp,
            glow = Kaya.WhatsAppDeep,
        )
        Spacer(Modifier.height(Space.l))
        CodeTicket(s.start.message, s.start.kayaNumber)
        Spacer(Modifier.height(Space.m))
        Countdown(s.secondsLeft, s.offline)
        if (noWhatsApp) {
            Spacer(Modifier.height(12.dp))
            ErrorNote(stringResource(R.string.waiting_no_whatsapp, s.start.kayaNumber))
        }
        if (s.error != null) {
            Spacer(Modifier.height(12.dp))
            ErrorNote(errorText(s.error))
        }
        Spacer(Modifier.height(Space.l))
        GhostButton(stringResource(R.string.waiting_resend), onClick = flow::resend, enabled = !s.sending)
        TextButton(
            onClick = flow::changeNumber,
            modifier = Modifier
                .fillMaxWidth()
                .heightIn(min = 48.dp),
        ) {
            Text(stringResource(R.string.waiting_change_number), style = MaterialTheme.typography.titleSmall, color = Kaya.Brand)
        }
    }
}

/** The message to send, on a paper slip: the code in a turmeric chip, and where it goes. */
@Composable
private fun CodeTicket(message: String, kayaNumber: String) {
    Column(
        Modifier
            .fillMaxWidth()
            .clip(MaterialTheme.shapes.small)
            .background(Kaya.Surface)
            .border(1.dp, Kaya.Border, MaterialTheme.shapes.small)
            .padding(Space.m),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text(stringResource(R.string.waiting_message_label), style = MaterialTheme.typography.labelMedium, color = Kaya.Muted)
        Spacer(Modifier.height(Space.s))
        Text(
            message,
            style = MaterialTheme.typography.headlineMedium.copy(fontFamily = KayaFonts.Latin, letterSpacing = 2.sp),
            color = Kaya.HaldiInk,
            textAlign = TextAlign.Center,
            modifier = Modifier
                .clip(RoundedCornerShape(8.dp))
                .background(Kaya.HaldiSoft)
                .padding(horizontal = Space.m, vertical = 6.dp),
        )
        Spacer(Modifier.height(Space.s))
        Text(stringResource(R.string.waiting_to, kayaNumber), style = MaterialTheme.typography.bodyMedium, color = Kaya.Ink2)
    }
}

@Composable
private fun Countdown(secondsLeft: Long, offline: Boolean) {
    Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (offline) {
                Icon(Icons.Outlined.CloudOff, contentDescription = null, tint = Kaya.Muted, modifier = Modifier.size(18.dp))
            } else {
                LiveDot(Kaya.WhatsApp)
            }
            Spacer(Modifier.width(Space.s))
            Text(
                stringResource(if (offline) R.string.waiting_offline else R.string.waiting_checking),
                style = MaterialTheme.typography.bodyMedium,
                color = Kaya.Ink2,
            )
        }
        Text(
            stringResource(R.string.waiting_time_left, mmss(secondsLeft)),
            style = MaterialTheme.typography.bodySmall,
            color = Kaya.Muted,
        )
    }
}

@Composable
private fun ExpiredStep(s: LoginState.Expired, flow: LoginFlow) {
    Column {
        Box(
            Modifier
                .size(56.dp)
                .clip(CircleShape)
                .background(Kaya.HaldiSoft),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Icons.Outlined.TimerOff, contentDescription = null, tint = Kaya.Haldi, modifier = Modifier.size(28.dp))
        }
        Spacer(Modifier.height(Space.m))
        Heading(stringResource(R.string.waiting_expired_title), stringResource(R.string.waiting_expired_body))
        if (s.error != null) {
            Spacer(Modifier.height(12.dp))
            ErrorNote(errorText(s.error))
        }
        Spacer(Modifier.height(Space.l))
        KayaButton(stringResource(R.string.waiting_resend), onClick = flow::resend, loading = s.sending)
        Spacer(Modifier.height(Space.s))
        GhostButton(stringResource(R.string.waiting_change_number), onClick = flow::changeNumber)
    }
}

@Composable
private fun VerifiedStep(fresh: Boolean, ready: Boolean, onOpen: () -> Unit) {
    val pop = remember { Animatable(0.4f) }
    LaunchedEffect(Unit) { pop.animateTo(1f, spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessLow)) }
    Column {
        Box(
            Modifier
                .size(56.dp)
                .scale(pop.value)
                .clip(CircleShape)
                .background(Kaya.Brand),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Icons.Filled.Check, contentDescription = null, tint = Color.White, modifier = Modifier.size(30.dp))
        }
        Spacer(Modifier.height(Space.m))
        if (fresh) {
            Heading(stringResource(R.string.login_new_title), stringResource(R.string.login_new_body), color = Kaya.Brand)
            Spacer(Modifier.height(Space.l))
            KayaButton(stringResource(R.string.login_open_shop), onClick = onOpen, loading = !ready)
        } else {
            Text(stringResource(R.string.waiting_verified), style = MaterialTheme.typography.headlineSmall, color = Kaya.Brand)
        }
    }
}
