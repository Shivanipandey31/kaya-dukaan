package com.kayadukaan.app.ui.brand

import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearOutSlowInEasing
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.State
import androidx.compose.runtime.produceState
import androidx.compose.runtime.withFrameMillis
import androidx.compose.ui.platform.LocalContext
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathMeasure
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.graphics.vector.addPathNodes
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.drawText
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.KayaBrush
import com.kayadukaan.app.ui.theme.KayaFonts
import kotlin.math.PI
import kotlin.math.cos

/**
 * The brand panel of the sign-in page: one smooth deep-green gradient with a turmeric glow in the
 * top corner, and faint ruled lines. [lines] says how strong the lines are at each height, from 0
 * (top) to 1 (bottom), so a screen can keep them away from its text and the status bar.
 */
fun Modifier.brandPanel(lines: (Float) -> Float = { 1f }): Modifier = drawBehind {
    drawRect(KayaBrush.hero(size.width, size.height))
    drawRect(KayaBrush.glow(size.width))
    val step = 34.dp.toPx()
    var y = step
    while (y < size.height) {
        val a = 0.06f * lines(y / size.height).coerceIn(0f, 1f)
        if (a > 0.003f) drawLine(Color.White.copy(alpha = a), Offset(0f, y), Offset(size.width, y), strokeWidth = 1.dp.toPx())
        y += step
    }
}

/** 0 outside [from, to], rising to 1 and falling back smoothly inside it. */
fun band(x: Float, from: Float, to: Float): Float {
    if (x <= from || x >= to) return 0f
    val t = (x - from) / (to - from)
    return 4f * t * (1f - t)
}

private fun window(ms: Float, from: Float, to: Float) = ((ms - from) / (to - from)).coerceIn(0f, 1f)

private fun ease(x: Float) = FastOutSlowInEasing.transform(x)

private fun easeOut(x: Float) = LinearOutSlowInEasing.transform(x)

/** A small overshoot, like a soft bounce. */
private fun pop(x: Float): Float {
    val t = x - 1f
    return 1f + t * t * (2.6f * t + 1.6f)
}

/** How far along each part of the scene is, from 0 (not there) to 1 (fully in). */
private class Stage(ms: Float, intro: Boolean) {
    val mic = if (intro) window(ms, 0f, 380f) else 1f
    val bars = if (intro) ease(window(ms, 320f, 600f)) else 1f
    val page = if (intro) ease(window(ms, 620f, 980f)) else 1f
    val lines = List(3) { i -> if (intro) ease(window(ms, 820f + i * 130f, 1080f + i * 130f)) else 1f }
    val rupee = if (intro) ease(window(ms, 1180f, 1400f)) else 1f
    val tick = if (intro) {
        ease(window(ms, 1320f, 1720f))
    } else {
        val t = (ms % LOOP_MS) / LOOP_MS
        ease(((t - 0.35f) / 0.25f).coerceIn(0f, 1f))
    }
    val ringsFrom = if (intro) 200f else 0f

    companion object {
        const val LOOP_MS = 2400f
    }
}

/** A clock for the looping scene; it stands still on a finished frame when animations are off. */
@Composable
fun rememberSceneClock(): State<Float> {
    val context = LocalContext.current
    return produceState(1700f) {
        val scale = android.provider.Settings.Global.getFloat(
            context.contentResolver,
            android.provider.Settings.Global.ANIMATOR_DURATION_SCALE,
            1f,
        )
        if (scale == 0f) return@produceState
        val start = withFrameMillis { it }
        while (true) withFrameMillis { value = 1700f + (it - start) / scale }
    }
}

private val tickPath = Path().apply {
    moveTo(258f, 124f)
    lineTo(268f, 134f)
    lineTo(288f, 112f)
}

/**
 * The website's sign-in scene in the 320×180 box of its SVG: a mic with pulsing rings, sound
 * bars, and a khata page with ₹ and a tick. [ms] is the clock; with [intro] the parts arrive one
 * by one, without it everything is in and only the rings, bars and tick keep moving.
 */
@Composable
fun VoiceScene(ms: Float, intro: Boolean, modifier: Modifier = Modifier) {
    val measurer = rememberTextMeasurer()
    val measure = remember { PathMeasure().apply { setPath(tickPath, false) } }
    Canvas(modifier.aspectRatio(320f / 180f)) {
        val s = Stage(ms, intro)
        val k = size.width / 320f
        scale(k, k, pivot = Offset.Zero) {
            rings(ms - s.ringsFrom, s.mic)
            mic(s.mic)
            bars(ms, s.bars)
            if (s.page > 0f) {
                val lift = (1f - s.page) * 14f
                translate(top = lift) {
                    scale(0.94f + 0.06f * s.page, pivot = Offset(254f, 94f)) {
                        page(s, measure)
                        if (s.rupee > 0f) {
                            val style = TextStyle(
                                fontFamily = KayaFonts.Latin,
                                fontWeight = FontWeight.SemiBold,
                                fontSize = (26f * k).toSp(),
                                color = Kaya.Haldi.copy(alpha = s.rupee * s.page),
                            )
                            val layout = measurer.measure("₹", style)
                            scale(1f / k, pivot = Offset.Zero) {
                                drawText(layout, topLeft = Offset(222f * k, 140f * k - layout.firstBaseline + (1f - s.rupee) * 6f * k))
                            }
                        }
                    }
                }
            }
        }
    }
}

private fun DrawScope.rings(t: Float, mic: Float) {
    if (t < 0f || mic <= 0f) return
    val radii = floatArrayOf(30f, 40f, 50f)
    for (i in 0 until 3) {
        val local = t - i * 350f
        if (local < 0f) continue
        val p = easeOut((local % Stage.LOOP_MS) / Stage.LOOP_MS)
        drawCircle(
            color = Kaya.HaldiGlow.copy(alpha = 0.9f * (1f - p) * mic),
            radius = radii[i] * (0.7f + 0.3f * p),
            center = Offset(70f, 90f),
            style = Stroke(width = 2f),
        )
    }
}

private fun DrawScope.mic(p: Float) {
    if (p <= 0f) return
    val grow = if (p < 1f) 0.6f + 0.4f * pop(p) else 1f
    val white = Color.White.copy(alpha = p.coerceAtMost(1f))
    scale(grow, pivot = Offset(70f, 92f)) {
        drawRoundRect(white, topLeft = Offset(58f, 62f), size = Size(24f, 40f), cornerRadius = CornerRadius(12f))
        val line = Stroke(width = 5f, cap = StrokeCap.Round)
        drawArc(white, 0f, 180f, false, topLeft = Offset(50f, 72f), size = Size(40f, 40f), style = line)
        drawLine(white, Offset(70f, 112f), Offset(70f, 124f), strokeWidth = 5f, cap = StrokeCap.Round)
        drawLine(white, Offset(60f, 124f), Offset(80f, 124f), strokeWidth = 5f, cap = StrokeCap.Round)
    }
}

private val barX = floatArrayOf(128f, 140f, 152f, 164f, 176f)
private val barH = floatArrayOf(20f, 40f, 60f, 36f, 16f)

private fun DrawScope.bars(ms: Float, p: Float) {
    if (p <= 0f) return
    for (i in 0 until 5) {
        val phase = ms / 1000f - i * 0.1f
        val squash = 1f - 0.55f * (0.5f - 0.5f * cos(2f * PI.toFloat() * phase))
        val h = barH[i] * squash * (0.3f + 0.7f * p)
        drawRoundRect(
            Kaya.HaldiGlow.copy(alpha = p),
            topLeft = Offset(barX[i], 90f - h / 2f),
            size = Size(6f, h),
            cornerRadius = CornerRadius(3f),
        )
    }
}

private fun DrawScope.page(s: Stage, measure: PathMeasure) {
    val a = s.page
    drawRoundRect(
        Color.Black.copy(alpha = 0.16f * a),
        topLeft = Offset(208f, 43f),
        size = Size(96f, 112f),
        cornerRadius = CornerRadius(10f),
    )
    drawRoundRect(Kaya.Paper.copy(alpha = a), topLeft = Offset(206f, 38f), size = Size(96f, 112f), cornerRadius = CornerRadius(10f))
    val ends = floatArrayOf(274f, 286f, 262f)
    val ys = floatArrayOf(66f, 86f, 106f)
    for (i in 0 until 3) {
        val p = s.lines[i]
        if (p <= 0f) continue
        drawLine(
            Kaya.PaperLine.copy(alpha = a),
            Offset(222f, ys[i]),
            Offset(222f + (ends[i] - 222f) * p, ys[i]),
            strokeWidth = 6f,
            cap = StrokeCap.Round,
        )
    }
    if (s.tick > 0f) {
        val drawn = Path()
        measure.getSegment(0f, measure.length * s.tick, drawn, true)
        drawPath(drawn, Kaya.WhatsAppDeep.copy(alpha = a), style = Stroke(width = 7f, cap = StrokeCap.Round, join = StrokeJoin.Round))
    }
}

private val awning = PathParser()
    .parsePathString("M7 9h18v3.5a3 3 0 0 1-4.5 2.6a3 3 0 0 1-4.5 0a3 3 0 0 1-4.5 0A3 3 0 0 1 7 12.5Z")
    .toPath()
private val walls = PathParser().parsePathString("M9 17.5V24h14v-6.5").toPath()
private val door = PathParser().parsePathString("M14 24v-4h4v4Z").toPath()

/** The shop mark from the website's header: a white shop on a green tile. */
@Composable
fun ShopMark(size: Dp, modifier: Modifier = Modifier, tile: Color = Kaya.Brand, ink: Color = Color.White) {
    Canvas(modifier.size(size)) {
        val k = this.size.width / 32f
        scale(k, k, pivot = Offset.Zero) {
            drawRoundRect(tile, size = Size(32f, 32f), cornerRadius = CornerRadius(7f))
            drawPath(awning, ink)
            drawPath(walls, ink, style = Stroke(width = 2f))
            drawPath(door, ink)
        }
    }
}

/** The WhatsApp glyph the website's button uses. */
val WhatsAppGlyph: ImageVector by lazy {
    ImageVector.Builder("whatsapp", 24.dp, 24.dp, 24f, 24f)
        .addPath(
            addPathNodes(
                "M12 2a10 10 0 0 0-8.6 15.1L2 22l5-1.3A10 10 0 1 0 12 2Zm0 18.2a8.2 8.2 0 0 1-4.2-1.2l-.3-.2-3 .8.8-2.9-.2-.3" +
                    "A8.2 8.2 0 1 1 12 20.2Zm4.5-6.1c-.2-.1-1.5-.7-1.7-.8-.2-.1-.4-.1-.6.1l-.8 1c-.1.2-.3.2-.5.1a6.7 6.7 0 0 1-3.3-2.9" +
                    "c-.3-.4.3-.4.7-1.3.1-.2 0-.3 0-.4l-.8-1.8c-.2-.5-.4-.4-.6-.4h-.5a1 1 0 0 0-.7.3 3 3 0 0 0-.9 2.2 5.2 5.2 0 0 0 1.1 2.7" +
                    " 11.8 11.8 0 0 0 4.5 4c1.7.7 2.3.8 3.2.6.5-.1 1.5-.6 1.7-1.2.2-.6.2-1.1.2-1.2l-.5-.3Z",
            ),
            fill = SolidColor(Color.White),
        )
        .build()
}
