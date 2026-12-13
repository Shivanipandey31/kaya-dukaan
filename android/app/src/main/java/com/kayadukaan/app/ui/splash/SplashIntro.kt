package com.kayadukaan.app.ui.splash

import android.provider.Settings
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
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
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Alignment
import androidx.compose.ui.BiasAlignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.kayadukaan.app.R
import com.kayadukaan.app.ui.brand.ShopMark
import com.kayadukaan.app.ui.brand.VoiceScene
import com.kayadukaan.app.ui.brand.band
import com.kayadukaan.app.ui.brand.brandPanel
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.Space
import com.kayadukaan.app.ui.theme.SystemBarIcons
import com.kayadukaan.app.ui.theme.inScript
import com.kayadukaan.app.util.Lang

private const val FULL_MS = 2500f

/** Where the short intro starts: the page is in and the tick is about to be drawn. */
private const val SHORT_FROM_MS = 1150f

private fun window(ms: Float, from: Float, to: Float) = ((ms - from) / (to - from)).coerceIn(0f, 1f)

private fun ease(x: Float) = FastOutSlowInEasing.transform(x)

/**
 * The sign-in page's scene, played once: the mic listens, the sound bars move, a khata page
 * arrives, gets its lines, ₹ and a tick, and the promise rises below. Tap anywhere to skip.
 */
@Composable
fun SplashIntro(short: Boolean, onDone: () -> Unit) {
    val context = LocalContext.current
    val still = remember {
        Settings.Global.getFloat(context.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f) == 0f
    }
    val done by rememberUpdatedState(onDone)
    val start = if (short) SHORT_FROM_MS else 0f
    val clock = remember { Animatable(if (still) FULL_MS else start) }
    LaunchedEffect(Unit) {
        if (still) {
            kotlinx.coroutines.delay(500)
        } else {
            clock.animateTo(FULL_MS, tween((FULL_MS - start).toInt(), easing = LinearEasing))
        }
        done()
    }
    val ms = clock.value
    SystemBarIcons(dark = false)

    Box(
        modifier = Modifier
            .fillMaxSize()
            .brandPanel { y -> maxOf(band(y, 0.06f, 0.22f), band(y, 0.70f, 0.85f)) }
            .clickable(interactionSource = remember { MutableInteractionSource() }, indication = null) { done() }
            .safeDrawingPadding(),
    ) {
        Column(
            Modifier
                .align(BiasAlignment(0f, -0.18f))
                .widthIn(max = 400.dp)
                .fillMaxWidth()
                .padding(horizontal = Space.xl),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            VoiceScene(ms, intro = true, modifier = Modifier.fillMaxWidth())
            Spacer(Modifier.height(Space.xl))
            val tag = ease(window(ms, 1500f, 1900f))
            Text(
                text = stringResource(R.string.splash_tagline),
                color = Color.White,
                style = MaterialTheme.typography.displaySmall,
                textAlign = TextAlign.Center,
                modifier = Modifier.graphicsLayer {
                    alpha = tag
                    translationY = (1f - tag) * 16.dp.toPx()
                },
            )
        }
        val word = ease(window(ms, 1750f, 2100f))
        Column(
            Modifier
                .align(Alignment.BottomCenter)
                .padding(bottom = Space.l)
                .graphicsLayer { alpha = word },
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                ShopMark(28.dp, tile = Color.White, ink = Kaya.Brand)
                Spacer(Modifier.width(10.dp))
                Text(
                    stringResource(R.string.app_name),
                    color = Color.White,
                    style = MaterialTheme.typography.titleLarge.inScript(Lang.EN),
                )
            }
            Spacer(Modifier.height(Space.m))
            Box(
                Modifier
                    .heightIn(min = 48.dp)
                    .clip(CircleShape)
                    .clickable(role = Role.Button) { done() }
                    .padding(vertical = 6.dp),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    text = stringResource(R.string.splash_skip),
                    color = Color.White.copy(alpha = 0.88f),
                    style = MaterialTheme.typography.titleSmall,
                    modifier = Modifier
                        .clip(CircleShape)
                        .border(1.dp, Color.White.copy(alpha = 0.35f), CircleShape)
                        .padding(horizontal = 18.dp, vertical = 8.dp),
                )
            }
        }
    }
}
