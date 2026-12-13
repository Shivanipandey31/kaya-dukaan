package com.kayadukaan.app.ui.login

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
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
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
import androidx.compose.material.icons.outlined.ContentPaste
import androidx.compose.material.icons.outlined.ErrorOutline
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.scale
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalClipboard
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.contentType
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kayadukaan.app.R
import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.ui.brand.GhostButton
import com.kayadukaan.app.ui.brand.KayaButton
import com.kayadukaan.app.ui.brand.ShopMark
import com.kayadukaan.app.ui.brand.VoiceScene
import com.kayadukaan.app.ui.brand.WhatsAppGlyph
import com.kayadukaan.app.ui.brand.brandPanel
import com.kayadukaan.app.ui.brand.rememberSceneClock
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.KayaBrush
import com.kayadukaan.app.ui.theme.Space
import com.kayadukaan.app.ui.theme.SystemBarIcons
import com.kayadukaan.app.ui.theme.inScript
import com.kayadukaan.app.ui.whatsapp.LinkState
import com.kayadukaan.app.ui.whatsapp.WhatsAppPicker
import com.kayadukaan.app.ui.whatsapp.rememberWhatsAppOpener
import com.kayadukaan.app.util.Lang
import com.kayadukaan.app.util.mmss
import kotlinx.coroutines.launch

/** The step on screen: one of the sign-in states, or the WhatsApp step after it. */
private sealed interface Step {
    data class Of(val state: LoginState) : Step
    data object Link : Step
}

@Composable
fun LoginScreen(vm: LoginViewModel, onSignedIn: () -> Unit) {
    val state by vm.flow.state.collectAsStateWithLifecycle()
    val linkStep by vm.linkStep.collectAsStateWithLifecycle()
    val link by vm.link.state.collectAsStateWithLifecycle()
    val opener = rememberWhatsAppOpener()

    LaunchedEffect(vm) { vm.signedIn.collect { ok -> if (ok) onSignedIn() } }
    LaunchedEffect(vm) { vm.link.opens.collect(opener::open) }
    SystemBarIcons(dark = false)
    val scroll = rememberScrollState()
    val step: Step = if (linkStep) Step.Link else Step.Of(state)
    LaunchedEffect(if (step is Step.Of) step.state::class else Step.Link) { scroll.animateScrollTo(0) }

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
                targetState = step,
                contentKey = { if (it is Step.Of) it.state::class else Step.Link },
                transitionSpec = {
                    (fadeIn(tween(220, delayMillis = 60)) + slideInVertically(tween(260)) { it / 12 }) togetherWith fadeOut(tween(120))
                },
                label = "login",
            ) { s ->
                when (s) {
                    Step.Link -> LinkStep(link, opener.failed, onChat = vm.link::load, onLater = vm::done)
                    is Step.Of -> when (val st = s.state) {
                        is LoginState.EnterPhone -> PhoneStep(st, vm.flow::onPhoneChange, vm.flow::submit)
                        is LoginState.EnterCode -> CodeStep(st, vm.flow)
                        is LoginState.Verified -> SignedInStep()
                    }
                }
            }
        }
    }
    WhatsAppPicker(opener)
}

@Composable
private fun Hero() {
    val clock by rememberSceneClock()
    Column(
        Modifier
            .fillMaxWidth()
            .brandPanel { y -> ((y - 0.12f) / 0.12f).coerceIn(0f, 1f) }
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
                style = MaterialTheme.typography.titleLarge.inScript(Lang.EN),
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
            style = MaterialTheme.typography.titleSmall.inScript(code),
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
private fun errorText(e: LoginError, triesLeft: Int? = null): String = when (e) {
    LoginError.WrongCode -> if (triesLeft != null) {
        stringResource(R.string.error_wrong_code, triesLeft)
    } else {
        stringResource(R.string.error_wrong_code_plain)
    }
    else -> stringResource(
        when (e) {
            LoginError.BadPhone -> R.string.error_bad_phone
            LoginError.Wait -> R.string.error_wait
            LoginError.TooMany -> R.string.error_too_many
            LoginError.Busy -> R.string.error_busy
            LoginError.WhatsAppOff -> R.string.error_whatsapp_off
            LoginError.SendFailed -> R.string.error_send_failed
            LoginError.BadCode -> R.string.error_bad_code
            LoginError.TooManyTries -> R.string.error_too_many_tries
            LoginError.CodeExpired -> R.string.error_code_expired
            LoginError.NoSession -> R.string.error_no_session
            LoginError.Network -> R.string.error_network
            LoginError.WrongCode, LoginError.Server -> R.string.error_server
        },
    )
}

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
    val digits = MaterialTheme.typography.headlineSmall.inScript(Lang.EN).copy(fontWeight = null, letterSpacing = 1.sp)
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
                        style = MaterialTheme.typography.titleLarge.inScript(Lang.EN).copy(fontWeight = null),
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

/** "98123 45678": the number as the phone step shows it. */
private fun spaced(phone: String) = if (phone.length == 10) phone.take(5) + " " + phone.drop(5) else phone

@Composable
private fun CodeStep(s: LoginState.EnterCode, flow: LoginFlow) {
    val clipboard = LocalClipboard.current
    val scope = rememberCoroutineScope()
    Column {
        Heading(stringResource(R.string.otp_title), stringResource(R.string.otp_body, spaced(s.phone)))
        Spacer(Modifier.height(Space.l))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                stringResource(R.string.otp_label),
                style = MaterialTheme.typography.titleSmall,
                color = Kaya.Ink2,
                modifier = Modifier.weight(1f),
            )
            TextButton(
                onClick = {
                    scope.launch {
                        val text = clipboard.getClipEntry()?.clipData?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.text
                        if (text != null) flow.onCodeChange(text.toString())
                    }
                },
                enabled = !s.verifying,
                modifier = Modifier.heightIn(min = 48.dp),
            ) {
                Icon(Icons.Outlined.ContentPaste, contentDescription = null, tint = Kaya.Brand, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(6.dp))
                Text(stringResource(R.string.otp_paste), style = MaterialTheme.typography.titleSmall, color = Kaya.Brand)
            }
        }
        Spacer(Modifier.height(Space.s))
        val bad = s.error == LoginError.WrongCode || s.error == LoginError.BadCode
        OtpField(s.code, flow::onCodeChange, flow::verify, bad, enabled = !s.verifying)
        if (s.error != null) {
            Spacer(Modifier.height(12.dp))
            ErrorNote(errorText(s.error, s.triesLeft))
        }
        Spacer(Modifier.height(Space.l))
        KayaButton(
            text = stringResource(if (s.verifying) R.string.otp_verifying else R.string.otp_verify),
            onClick = flow::verify,
            enabled = s.code.length == CODE_LENGTH,
            loading = s.verifying,
        )
        Spacer(Modifier.height(Space.s))
        GhostButton(
            if (s.resendIn > 0) stringResource(R.string.otp_resend_in, mmss(s.resendIn)) else stringResource(R.string.otp_resend),
            onClick = flow::resend,
            enabled = s.resendIn <= 0 && !s.sending && !s.verifying,
        )
        TextButton(
            onClick = flow::changeNumber,
            modifier = Modifier
                .fillMaxWidth()
                .heightIn(min = 48.dp),
        ) {
            Text(stringResource(R.string.otp_change_number), style = MaterialTheme.typography.titleSmall, color = Kaya.Brand)
        }
    }
}

/**
 * The OTP as six boxes over one hidden field, so typing, pasting and the keyboard's suggestion of
 * the code from a notification (marked as an OTP for autofill) all land in the same place.
 */
@Composable
private fun OtpField(code: String, onChange: (String) -> Unit, onDone: () -> Unit, bad: Boolean, enabled: Boolean) {
    val focus = remember { FocusRequester() }
    val source = remember { MutableInteractionSource() }
    val focused by source.collectIsFocusedAsState()
    val label = stringResource(R.string.otp_label)
    LaunchedEffect(Unit) { runCatching { focus.requestFocus() } }
    BasicTextField(
        value = code,
        onValueChange = onChange,
        enabled = enabled,
        singleLine = true,
        interactionSource = source,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword, imeAction = ImeAction.Done),
        keyboardActions = KeyboardActions(onDone = { onDone() }),
        modifier = Modifier
            .fillMaxWidth()
            .focusRequester(focus)
            .semantics {
                contentType = ContentType.SmsOtpCode
                contentDescription = label
            },
        decorationBox = { inner ->
            Box {
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(Space.s)) {
                    repeat(CODE_LENGTH) { i ->
                        val active = focused && (i == code.length || (i == CODE_LENGTH - 1 && code.length == CODE_LENGTH))
                        val edge = when {
                            bad -> Kaya.Udhaar
                            active -> Kaya.Brand
                            else -> Kaya.Control
                        }
                        Box(
                            Modifier
                                .weight(1f)
                                .aspectRatio(0.82f)
                                .clip(RoundedCornerShape(12.dp))
                                .background(Kaya.Surface)
                                .border(BorderStroke(if (active) 2.dp else 1.5.dp, edge), RoundedCornerShape(12.dp)),
                            contentAlignment = Alignment.Center,
                        ) {
                            Text(
                                code.getOrNull(i)?.toString().orEmpty(),
                                style = MaterialTheme.typography.headlineMedium.inScript(Lang.EN),
                                color = Kaya.Text,
                            )
                        }
                    }
                }
                Box(Modifier.matchParentSize().alpha(0f)) { inner() }
            }
        },
    )
}

@Composable
private fun SignedInStep() {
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
        Text(stringResource(R.string.otp_signed_in), style = MaterialTheme.typography.headlineSmall, color = Kaya.Brand)
    }
}

/** For an owner whose shop has no WhatsApp yet: open Kaya's chat with a link code, or go on. */
@Composable
private fun LinkStep(state: LinkState, noApp: Boolean, onChat: () -> Unit, onLater: () -> Unit) {
    Column {
        Box(
            Modifier
                .size(56.dp)
                .clip(CircleShape)
                .background(Kaya.WhatsApp),
            contentAlignment = Alignment.Center,
        ) {
            Icon(WhatsAppGlyph, contentDescription = null, tint = Color.White, modifier = Modifier.size(28.dp))
        }
        Spacer(Modifier.height(Space.m))
        Heading(stringResource(R.string.link_title), stringResource(R.string.link_body))
        Spacer(Modifier.height(Space.l))
        KayaButton(
            text = stringResource(R.string.link_title),
            onClick = onChat,
            loading = state == LinkState.Loading,
            icon = WhatsAppGlyph,
            brush = KayaBrush.WhatsApp,
            glow = Kaya.WhatsAppDeep,
        )
        Spacer(Modifier.height(Space.s))
        Text(stringResource(R.string.link_note), style = MaterialTheme.typography.bodySmall, color = Kaya.Muted)
        if (state is LinkState.Failed) {
            Spacer(Modifier.height(12.dp))
            ErrorNote(linkErrorText(state.error))
        }
        if (noApp) {
            Spacer(Modifier.height(12.dp))
            ErrorNote(stringResource(R.string.link_no_app))
        }
        Spacer(Modifier.height(Space.l))
        GhostButton(stringResource(R.string.link_later), onClick = onLater)
    }
}

@Composable
fun linkErrorText(e: ApiError): String = stringResource(
    when (e.code) {
        ApiError.WHATSAPP_OFF -> R.string.error_whatsapp_off
        ApiError.TOO_MANY -> R.string.link_too_many
        ApiError.NETWORK -> R.string.error_network
        else -> R.string.link_failed
    },
)
