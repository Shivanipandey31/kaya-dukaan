package com.kayadukaan.app.ui.splash

import android.provider.Settings
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Mic
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathMeasure
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kayadukaan.app.R
import com.kayadukaan.app.ui.theme.KayaColors
import com.kayadukaan.app.ui.theme.SaffronGradient
import kotlin.math.PI
import kotlin.math.sin

private const val FULL_MS = 1700f

/** Where the short intro starts: the khata page and the wordmark only. */
private const val SHORT_FROM_MS = 950f

private fun window(ms: Float, from: Float, to: Float) = ((ms - from) / (to - from)).coerceIn(0f, 1f)

private fun ease(x: Float) = FastOutSlowInEasing.transform(x)

/** A small overshoot, like a soft bounce. */
private fun pop(x: Float): Float {
    val t = x - 1f
    return 1f + t * t * (2.6f * t + 1.6f)
}

/**
 * "Awaaz se khata": a mic pops in, sound rings and a waveform play, the voice turns into ₹ and
 * then a khata page that ticks itself, and the wordmark rises. Tap anywhere to skip.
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

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(SaffronGradient)
            .clickable(interactionSource = remember { MutableInteractionSource() }, indication = null) { done() },
        contentAlignment = Alignment.Center,
    ) {
        Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center) {
            Box(Modifier.size(220.dp), contentAlignment = Alignment.Center) {
                VoiceStage(ms)
            }
            Spacer(Modifier.height(20.dp))
            val word = ease(window(ms, 1200f, 1500f))
            Text(
                text = stringResource(R.string.app_name),
                color = Color.White,
                fontSize = 40.sp,
                fontWeight = FontWeight.ExtraBold,
                letterSpacing = (-0.8).sp,
                modifier = Modifier.graphicsLayer {
                    alpha = word
                    translationY = (1f - word) * 28.dp.toPx()
                },
            )
            val tag = ease(window(ms, 1300f, 1600f))
            Text(
                text = stringResource(R.string.splash_tagline),
                color = Color.White.copy(alpha = 0.92f),
                style = MaterialTheme.typography.titleMedium,
                modifier = Modifier
                    .padding(top = 6.dp)
                    .graphicsLayer {
                        alpha = tag
                        translationY = (1f - tag) * 16.dp.toPx()
                    },
            )
        }
        Text(
            text = stringResource(R.string.splash_skip),
            color = Color.White.copy(alpha = 0.6f),
            style = MaterialTheme.typography.labelMedium,
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .navigationBarsPadding()
                .padding(bottom = 24.dp),
        )
    }
}

@Composable
private fun VoiceStage(ms: Float) {
    val micIn = window(ms, 0f, 300f)
    val micOut = ease(window(ms, 780f, 920f))
    val micScale = if (micIn < 1f) pop(micIn).coerceAtLeast(0f) else 1f - 0.3f * micOut

    Canvas(Modifier.size(220.dp)) {
        val c = center
        val r = size.minDimension * 0.17f
        for (i in 0 until 3) {
            val p = window(ms, 300f + i * 110f, 760f + i * 60f)
            if (p > 0f && p < 1f) {
                drawCircle(
                    color = Color.White.copy(alpha = (1f - p) * 0.55f),
                    radius = r * (1.1f + 1.7f * ease(p)),
                    center = c,
                    style = Stroke(width = 3.dp.toPx()),
                )
            }
        }
        val barsIn = window(ms, 300f, 420f)
        val barsOut = window(ms, 760f, 880f)
        val bars = barsIn * (1f - barsOut)
        if (bars > 0f) {
            val n = 7
            val gap = 9.dp.toPx()
            val w = 5.dp.toPx()
            val total = n * w + (n - 1) * gap
            val y = c.y + r * 2.25f
            for (i in 0 until n) {
                val phase = (ms / 90f) + i * 0.9f
                val h = (10.dp.toPx() + 18.dp.toPx() * ((sin(phase * PI / 2).toFloat() + 1f) / 2f)) * bars
                val x = c.x - total / 2 + i * (w + gap)
                drawRoundRect(
                    color = Color.White.copy(alpha = 0.9f * bars),
                    topLeft = Offset(x, y - h / 2),
                    size = Size(w, h),
                    cornerRadius = CornerRadius(w / 2, w / 2),
                )
            }
        }
        if (micOut < 1f && micIn > 0f) {
            drawCircle(Color.White.copy(alpha = 0.22f * (1f - micOut)), radius = r * micScale, center = c)
        }

        val page = ease(window(ms, 950f, 1150f))
        if (page > 0f) {
            val pw = size.minDimension * 0.5f * (0.85f + 0.15f * page)
            val ph = pw * 1.22f
            val tl = Offset(c.x - pw / 2, c.y - ph / 2)
            drawRoundRect(
                color = Color.White.copy(alpha = page),
                topLeft = tl,
                size = Size(pw, ph),
                cornerRadius = CornerRadius(14.dp.toPx()),
            )
            for (i in 0 until 3) {
                val ly = tl.y + ph * (0.22f + i * 0.14f)
                drawLine(
                    color = KayaColors.Saffron.copy(alpha = 0.35f * page),
                    start = Offset(tl.x + pw * 0.16f, ly),
                    end = Offset(tl.x + pw * (if (i == 2) 0.6f else 0.84f), ly),
                    strokeWidth = 3.dp.toPx(),
                    cap = StrokeCap.Round,
                )
            }
            val tick = ease(window(ms, 1050f, 1300f))
            if (tick > 0f) {
                val tc = Offset(c.x, tl.y + ph * 0.72f)
                val tr = pw * 0.17f
                drawCircle(KayaColors.Payment.copy(alpha = page), radius = tr, center = tc)
                val path = Path().apply {
                    moveTo(tc.x - tr * 0.45f, tc.y + tr * 0.02f)
                    lineTo(tc.x - tr * 0.1f, tc.y + tr * 0.36f)
                    lineTo(tc.x + tr * 0.5f, tc.y - tr * 0.32f)
                }
                val measure = PathMeasure().apply { setPath(path, false) }
                val drawn = Path()
                measure.getSegment(0f, measure.length * tick, drawn, true)
                drawPath(drawn, Color.White, style = Stroke(width = 3.5.dp.toPx(), cap = StrokeCap.Round))
            }
        }
    }

    if (micOut < 1f && micIn > 0f) {
        Icon(
            imageVector = Icons.Filled.Mic,
            contentDescription = null,
            tint = Color.White,
            modifier = Modifier
                .size(56.dp)
                .graphicsLayer {
                    scaleX = micScale
                    scaleY = micScale
                    alpha = 1f - micOut
                },
        )
    }

    val rupeeIn = ease(window(ms, 780f, 900f))
    val rupeeOut = ease(window(ms, 960f, 1060f))
    val rupee = rupeeIn * (1f - rupeeOut)
    if (rupee > 0f) {
        Text(
            text = "₹",
            color = Color.White,
            fontSize = 72.sp,
            fontWeight = FontWeight.Bold,
            modifier = Modifier.graphicsLayer {
                alpha = rupee
                val s = 0.6f + 0.4f * rupeeIn + 0.3f * rupeeOut
                scaleX = s
                scaleY = s
            },
        )
    }
}
