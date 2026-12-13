package com.kayadukaan.app.ui.theme

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.remember
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.BaselineShift
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.ui.unit.TextUnit
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp
import androidx.core.view.WindowCompat
import com.kayadukaan.app.R
import com.kayadukaan.app.util.Lang

/** The website's tokens (internal/web/static/app.css), one to one. */
object Kaya {
    val Ground = Color(0xFFF2F4F0)
    val Surface = Color(0xFFFFFFFF)
    val Raised = Color(0xFFF2F4F0)
    val Active = Color(0xFFE7EBE5)
    val Border = Color(0xFFE0E5DD)
    val Rule = Color(0xFFEDF0EA)
    val Control = Color(0xFFC8CFC5)

    val Text = Color(0xFF16211B)
    val Ink2 = Color(0xFF33403A)
    val Muted = Color(0xFF56625B)

    val Brand = Color(0xFF17633D)
    val BrandHover = Color(0xFF12502F)
    val BrandSoft = Color(0xFFE4F0E7)
    val BrandInk = Color(0xFF0E4429)
    val BrandLight = Color(0xFF1D7A4B)

    val Udhaar = Color(0xFFB3261E)
    val UdhaarSoft = Color(0xFFFDECEA)
    val UdhaarInk = Color(0xFF861B15)

    val Haldi = Color(0xFFB26B00)
    val HaldiSoft = Color(0xFFFFF1CC)
    val HaldiInk = Color(0xFF6E4100)
    val HaldiGlow = Color(0xFFFFD27A)

    val Paper = Color(0xFFFFFAF0)
    val PaperLine = Color(0xFFD9E6DD)

    val WhatsApp = Color(0xFF2BB463)
    val WhatsAppDeep = Color(0xFF1F8F4E)
}

/** The brand panel: deep green with a turmeric glow in the top corner. */
object KayaBrush {
    val Button = Brush.verticalGradient(listOf(Kaya.BrandLight, Kaya.Brand))
    val WhatsApp = Brush.verticalGradient(listOf(Kaya.WhatsApp, Kaya.WhatsAppDeep))

    fun hero(width: Float, height: Float): Brush = Brush.linearGradient(
        listOf(Kaya.BrandLight, Kaya.Brand, Kaya.BrandInk),
        start = Offset(0f, 0f),
        end = Offset(width * 0.55f, height),
    )

    fun glow(width: Float): Brush = Brush.radialGradient(
        listOf(Color(0x47FFC43D), Color.Transparent),
        center = Offset(0f, 0f),
        radius = width * 0.9f,
    )
}

/** Spacing on an 8dp grid, with 4 for the tight spots. */
object Space {
    val xs = 4.dp
    val s = 8.dp
    val m = 16.dp
    val l = 24.dp
    val xl = 32.dp
    val xxl = 48.dp
}

@Immutable
data class LedgerColors(
    val credit: Color,
    val creditSoft: Color,
    val creditInk: Color,
    val payment: Color,
    val paymentSoft: Color,
    val paymentInk: Color,
    val warn: Color,
    val warnSoft: Color,
    val warnInk: Color,
    val muted: Color,
)

private val Ledger = LedgerColors(
    credit = Kaya.Udhaar,
    creditSoft = Kaya.UdhaarSoft,
    creditInk = Kaya.UdhaarInk,
    payment = Kaya.Brand,
    paymentSoft = Kaya.BrandSoft,
    paymentInk = Kaya.BrandInk,
    warn = Kaya.Haldi,
    warnSoft = Kaya.HaldiSoft,
    warnInk = Kaya.HaldiInk,
    muted = Kaya.Muted,
)

val LocalLedgerColors = staticCompositionLocalOf { Ledger }

private fun anek(regular: Int, medium: Int, semibold: Int) = FontFamily(
    Font(regular, FontWeight.Normal),
    Font(medium, FontWeight.Medium),
    Font(semibold, FontWeight.SemiBold),
    Font(semibold, FontWeight.Bold),
)

/** Anek in each script the app speaks; every one of them also carries Latin, digits and ₹. */
object KayaFonts {
    val Latin = anek(R.font.anek_latin_regular, R.font.anek_latin_medium, R.font.anek_latin_semibold)
    val Devanagari = anek(R.font.anek_devanagari_regular, R.font.anek_devanagari_medium, R.font.anek_devanagari_semibold)
    val Kannada = anek(R.font.anek_kannada_regular, R.font.anek_kannada_medium, R.font.anek_kannada_semibold)
    val Tamil = anek(R.font.anek_tamil_regular, R.font.anek_tamil_medium, R.font.anek_tamil_semibold)

    fun forLang(lang: String): FontFamily = when (Lang.fromTag(lang)) {
        Lang.HI -> Devanagari
        Lang.KN -> Kannada
        Lang.TA -> Tamil
        else -> Latin
    }
}

private val Light = lightColorScheme(
    primary = Kaya.Brand,
    onPrimary = Color.White,
    primaryContainer = Kaya.BrandSoft,
    onPrimaryContainer = Kaya.BrandInk,
    inversePrimary = Kaya.BrandSoft,
    secondary = Kaya.Haldi,
    onSecondary = Color.White,
    secondaryContainer = Kaya.HaldiSoft,
    onSecondaryContainer = Kaya.HaldiInk,
    tertiary = Kaya.Brand,
    onTertiary = Color.White,
    tertiaryContainer = Kaya.BrandSoft,
    onTertiaryContainer = Kaya.BrandInk,
    background = Kaya.Ground,
    onBackground = Kaya.Text,
    surface = Kaya.Surface,
    onSurface = Kaya.Text,
    surfaceVariant = Kaya.Active,
    onSurfaceVariant = Kaya.Muted,
    surfaceTint = Color.Transparent,
    inverseSurface = Kaya.Text,
    inverseOnSurface = Color.White,
    surfaceBright = Kaya.Surface,
    surfaceDim = Kaya.Active,
    surfaceContainerLowest = Kaya.Surface,
    surfaceContainerLow = Kaya.Surface,
    surfaceContainer = Kaya.Raised,
    surfaceContainerHigh = Kaya.Active,
    surfaceContainerHighest = Kaya.Active,
    outline = Kaya.Control,
    outlineVariant = Kaya.Border,
    scrim = Color(0x9916211B),
    error = Kaya.Udhaar,
    onError = Color.White,
    errorContainer = Kaya.UdhaarSoft,
    onErrorContainer = Kaya.UdhaarInk,
)

private val roomy = LineHeightStyle(LineHeightStyle.Alignment.Center, LineHeightStyle.Trim.None)

/**
 * Anek Devanagari and Kannada keep deep room below the baseline for their marks, so a centred
 * line sits their letters high; this moves them back to the visual middle of buttons and tags.
 */
private fun sink(lang: String): BaselineShift = when (Lang.fromTag(lang)) {
    Lang.HI -> BaselineShift(-0.1f)
    Lang.KN -> BaselineShift(-0.09f)
    else -> BaselineShift.None
}

/** The same style written in another language's script, as the language pickers show them. */
fun TextStyle.inScript(lang: String): TextStyle = copy(fontFamily = KayaFonts.forLang(lang), baselineShift = sink(lang))

/**
 * One scale for every script. Devanagari, Kannada and Tamil stack marks above and below the
 * letters, so their lines get a little more height than Latin.
 */
fun kayaTypography(lang: String): Typography {
    val code = Lang.fromTag(lang)
    val family = KayaFonts.forLang(code)
    val lift = if (code != Lang.EN) 1.1f else 1f
    val shift = sink(code)
    fun style(size: Int, line: Int, weight: FontWeight, tracking: TextUnit = 0.sp) = TextStyle(
        baselineShift = shift,
        fontFamily = family,
        fontWeight = weight,
        fontSize = size.sp,
        lineHeight = (line * lift).sp,
        letterSpacing = tracking,
        fontFeatureSettings = "tnum",
        lineHeightStyle = roomy,
    )
    return Typography(
        displayLarge = style(44, 52, FontWeight.SemiBold, (-0.02).em),
        displayMedium = style(36, 44, FontWeight.SemiBold, (-0.015).em),
        displaySmall = style(32, 40, FontWeight.SemiBold, (-0.01).em),
        headlineLarge = style(30, 36, FontWeight.SemiBold, (-0.01).em),
        headlineMedium = style(26, 32, FontWeight.SemiBold, (-0.01).em),
        headlineSmall = style(22, 30, FontWeight.SemiBold),
        titleLarge = style(20, 28, FontWeight.SemiBold),
        titleMedium = style(17, 24, FontWeight.SemiBold),
        titleSmall = style(15, 22, FontWeight.Medium),
        bodyLarge = style(17, 26, FontWeight.Normal),
        bodyMedium = style(15, 22, FontWeight.Normal),
        bodySmall = style(13, 20, FontWeight.Normal),
        labelLarge = style(16, 22, FontWeight.SemiBold),
        labelMedium = style(13, 18, FontWeight.Medium),
        labelSmall = style(12, 16, FontWeight.Medium),
    )
}

/** Card 10, control 6 as on the website; 12 for the big buttons and fields. */
val KayaShapes = Shapes(
    extraSmall = RoundedCornerShape(6.dp),
    small = RoundedCornerShape(10.dp),
    medium = RoundedCornerShape(12.dp),
    large = RoundedCornerShape(16.dp),
    extraLarge = RoundedCornerShape(24.dp),
)

val MoneyStyle = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 22.sp, lineHeight = 28.sp, fontFeatureSettings = "tnum")

/** Light only: the ledger is paper, and the brand colours were made for it. */
@Composable
fun KayaTheme(lang: String = Lang.current(), content: @Composable () -> Unit) {
    val code = Lang.fromTag(lang)
    val type = remember(code) { kayaTypography(code) }
    CompositionLocalProvider(LocalLedgerColors provides Ledger) {
        MaterialTheme(colorScheme = Light, typography = type, shapes = KayaShapes, content = content)
    }
}

/** Dark status and navigation bar icons on paper screens, light ones on the green panel. */
@Composable
fun SystemBarIcons(dark: Boolean) {
    val view = LocalView.current
    if (view.isInEditMode) return
    DisposableEffect(dark) {
        view.context.findActivity()?.window?.let { w ->
            WindowCompat.getInsetsController(w, view).apply {
                isAppearanceLightStatusBars = dark
                isAppearanceLightNavigationBars = true
            }
        }
        onDispose {}
    }
}

internal tailrec fun Context.findActivity(): Activity? = when (this) {
    is Activity -> this
    is ContextWrapper -> baseContext.findActivity()
    else -> null
}
