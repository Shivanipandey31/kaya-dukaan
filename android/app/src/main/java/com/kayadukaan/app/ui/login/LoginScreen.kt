package com.kayadukaan.app.ui.login

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.Send
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.ErrorOutline
import androidx.compose.material.icons.filled.Mic
import androidx.compose.material.icons.filled.TimerOff
import androidx.compose.material.icons.outlined.CloudOff
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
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
import com.kayadukaan.app.ui.theme.KayaColors
import com.kayadukaan.app.ui.theme.SaffronGradient
import com.kayadukaan.app.util.mmss

@Composable
fun LoginScreen(vm: LoginViewModel, onSignedIn: () -> Unit) {
    val state by vm.flow.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    var noWhatsApp by remember { mutableStateOf(false) }

    LaunchedEffect(vm) {
        vm.flow.effects.collect { e ->
            when (e) {
                is LoginEffect.OpenWhatsApp -> noWhatsApp = !openLink(context, e.link)
            }
        }
    }
    LaunchedEffect(vm) {
        vm.signedIn.collect { ok -> if (ok) onSignedIn() }
    }
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { vm.flow.checkNow() }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .safeDrawingPadding()
            .imePadding()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 24.dp, vertical = 24.dp),
    ) {
        Box(
            modifier = Modifier
                .size(64.dp)
                .clip(CircleShape)
                .background(SaffronGradient),
            contentAlignment = Alignment.Center,
        ) {
            Icon(Icons.Filled.Mic, contentDescription = null, tint = Color.White, modifier = Modifier.size(32.dp))
        }
        Spacer(Modifier.height(24.dp))
        AnimatedContent(
            targetState = state,
            contentKey = { it::class },
            transitionSpec = {
                (slideInHorizontally { it / 4 } + fadeIn()) togetherWith (slideOutHorizontally { -it / 4 } + fadeOut())
            },
            label = "login",
        ) { s ->
            when (s) {
                is LoginState.EnterPhone -> PhoneStep(s, vm.flow::onPhoneChange, vm.flow::submit)
                is LoginState.Waiting -> WaitingStep(s, noWhatsApp, vm.flow)
                is LoginState.Expired -> ExpiredStep(s, vm.flow)
                is LoginState.Verified -> VerifiedStep()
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
private fun ErrorBanner(text: String, icon: androidx.compose.ui.graphics.vector.ImageVector = Icons.Filled.ErrorOutline) {
    Card(
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.errorContainer),
        modifier = Modifier.fillMaxWidth(),
    ) {
        Row(Modifier.padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(icon, contentDescription = null, tint = MaterialTheme.colorScheme.onErrorContainer)
            Spacer(Modifier.size(10.dp))
            Text(text, color = MaterialTheme.colorScheme.onErrorContainer, style = MaterialTheme.typography.bodyMedium)
        }
    }
}

@Composable
private fun PhoneStep(s: LoginState.EnterPhone, onChange: (String) -> Unit, onSubmit: () -> Unit) {
    Column {
        Text(stringResource(R.string.login_title), style = MaterialTheme.typography.headlineMedium)
        Spacer(Modifier.height(8.dp))
        Text(
            stringResource(R.string.login_subtitle),
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(28.dp))
        val fieldError = s.error == LoginError.BadPhone
        OutlinedTextField(
            value = s.phone,
            onValueChange = onChange,
            label = { Text(stringResource(R.string.login_phone_label)) },
            prefix = { Text(stringResource(R.string.login_phone_prefix) + " ") },
            placeholder = { Text("98123 45678") },
            singleLine = true,
            isError = fieldError,
            supportingText = if (fieldError) {
                { Text(stringResource(R.string.login_phone_invalid)) }
            } else {
                null
            },
            textStyle = MaterialTheme.typography.titleLarge.copy(letterSpacing = 1.sp),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone, imeAction = ImeAction.Send),
            keyboardActions = KeyboardActions(onSend = { onSubmit() }),
            shape = MaterialTheme.shapes.medium,
            modifier = Modifier.fillMaxWidth(),
        )
        if (s.error != null && !fieldError) {
            Spacer(Modifier.height(12.dp))
            ErrorBanner(errorText(s.error))
        }
        Spacer(Modifier.height(20.dp))
        Button(
            onClick = onSubmit,
            enabled = !s.sending && s.phone.isNotBlank(),
            colors = ButtonDefaults.buttonColors(containerColor = KayaColors.WhatsApp, contentColor = Color(0xFF06331A)),
            modifier = Modifier
                .fillMaxWidth()
                .height(58.dp),
        ) {
            if (s.sending) {
                CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 2.5.dp, color = Color(0xFF06331A))
                Spacer(Modifier.size(12.dp))
                Text(stringResource(R.string.login_sending), style = MaterialTheme.typography.titleMedium)
            } else {
                Icon(Icons.AutoMirrored.Filled.Send, contentDescription = null)
                Spacer(Modifier.size(10.dp))
                Text(stringResource(R.string.login_send), style = MaterialTheme.typography.titleMedium)
            }
        }
        Spacer(Modifier.height(14.dp))
        Text(
            stringResource(R.string.login_privacy),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            textAlign = TextAlign.Center,
            modifier = Modifier.fillMaxWidth(),
        )
    }
}

@Composable
private fun WaitingStep(s: LoginState.Waiting, noWhatsApp: Boolean, flow: LoginFlow) {
    Column {
        Text(stringResource(R.string.waiting_title), style = MaterialTheme.typography.headlineMedium)
        Spacer(Modifier.height(8.dp))
        Text(
            stringResource(R.string.waiting_body),
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(24.dp))
        Card(
            shape = MaterialTheme.shapes.large,
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLowest),
            elevation = CardDefaults.cardElevation(defaultElevation = 2.dp),
            modifier = Modifier.fillMaxWidth(),
        ) {
            Column(Modifier.padding(20.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                Text(
                    stringResource(R.string.waiting_message_label).uppercase(),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(6.dp))
                Text(
                    s.start.message,
                    fontFamily = FontFamily.Monospace,
                    fontWeight = FontWeight.Bold,
                    fontSize = 30.sp,
                    letterSpacing = 2.sp,
                )
                Spacer(Modifier.height(4.dp))
                Text(
                    stringResource(R.string.waiting_to, s.start.kayaNumber),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(20.dp))
                Countdown(s.secondsLeft)
                Spacer(Modifier.height(12.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    if (s.offline) {
                        Icon(Icons.Outlined.CloudOff, contentDescription = null, modifier = Modifier.size(18.dp))
                    } else {
                        CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp)
                    }
                    Spacer(Modifier.size(8.dp))
                    Text(
                        stringResource(if (s.offline) R.string.waiting_offline else R.string.waiting_checking),
                        style = MaterialTheme.typography.bodyMedium,
                    )
                }
            }
        }
        if (noWhatsApp) {
            Spacer(Modifier.height(12.dp))
            ErrorBanner(stringResource(R.string.waiting_no_whatsapp, s.start.kayaNumber))
        }
        if (s.error != null) {
            Spacer(Modifier.height(12.dp))
            ErrorBanner(errorText(s.error))
        }
        Spacer(Modifier.height(20.dp))
        Button(
            onClick = flow::openWhatsAppAgain,
            colors = ButtonDefaults.buttonColors(containerColor = KayaColors.WhatsApp, contentColor = Color(0xFF06331A)),
            modifier = Modifier
                .fillMaxWidth()
                .height(54.dp),
        ) {
            Text(stringResource(R.string.waiting_open_again), style = MaterialTheme.typography.titleMedium)
        }
        Spacer(Modifier.height(8.dp))
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            TextButton(onClick = flow::changeNumber) { Text(stringResource(R.string.waiting_change_number)) }
            TextButton(onClick = flow::resend, enabled = !s.sending) { Text(stringResource(R.string.waiting_resend)) }
        }
    }
}

@Composable
private fun Countdown(secondsLeft: Long) {
    val fraction by animateFloatAsState((secondsLeft / 600f).coerceIn(0f, 1f), tween(900), label = "left")
    Box(contentAlignment = Alignment.Center) {
        CircularProgressIndicator(
            progress = { fraction },
            modifier = Modifier.size(112.dp),
            strokeWidth = 7.dp,
            trackColor = MaterialTheme.colorScheme.surfaceVariant,
        )
        Text(mmss(secondsLeft), style = MaterialTheme.typography.headlineSmall)
    }
    Spacer(Modifier.height(8.dp))
    Text(
        stringResource(R.string.waiting_time_left, mmss(secondsLeft)),
        style = MaterialTheme.typography.bodySmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
}

@Composable
private fun ExpiredStep(s: LoginState.Expired, flow: LoginFlow) {
    Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = Modifier.fillMaxWidth()) {
        Spacer(Modifier.height(24.dp))
        Icon(
            Icons.Filled.TimerOff,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.primary,
            modifier = Modifier.size(64.dp),
        )
        Spacer(Modifier.height(16.dp))
        Text(stringResource(R.string.waiting_expired_title), style = MaterialTheme.typography.headlineSmall)
        Spacer(Modifier.height(8.dp))
        Text(
            stringResource(R.string.waiting_expired_body),
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            textAlign = TextAlign.Center,
        )
        if (s.error != null) {
            Spacer(Modifier.height(12.dp))
            ErrorBanner(errorText(s.error))
        }
        Spacer(Modifier.height(28.dp))
        Button(
            onClick = flow::resend,
            enabled = !s.sending,
            modifier = Modifier
                .fillMaxWidth()
                .height(56.dp),
        ) {
            if (s.sending) {
                CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 2.5.dp, color = MaterialTheme.colorScheme.onPrimary)
            } else {
                Text(stringResource(R.string.waiting_resend), style = MaterialTheme.typography.titleMedium)
            }
        }
        Spacer(Modifier.height(8.dp))
        OutlinedButton(onClick = flow::changeNumber, modifier = Modifier.fillMaxWidth()) {
            Text(stringResource(R.string.waiting_change_number))
        }
    }
}

@Composable
private fun VerifiedStep() {
    Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = Modifier.fillMaxWidth()) {
        Spacer(Modifier.height(48.dp))
        Icon(
            Icons.Filled.CheckCircle,
            contentDescription = null,
            tint = KayaColors.Payment,
            modifier = Modifier.size(88.dp),
        )
        Spacer(Modifier.height(16.dp))
        Text(stringResource(R.string.waiting_verified), style = MaterialTheme.typography.titleLarge, textAlign = TextAlign.Center)
    }
}
