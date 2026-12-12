package com.kayadukaan.app.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

object KayaColors {
    val Saffron = Color(0xFFFF8A1F)
    val SaffronLight = Color(0xFFFFA94D)
    val SaffronDeep = Color(0xFFE8590C)
    val Ink = Color(0xFF2B1A0E)
    val Paper = Color(0xFFFFFBF5)
    val Credit = Color(0xFFD9480F)
    val Payment = Color(0xFF2F9E44)
    val WhatsApp = Color(0xFF25D366)
    val Warn = Color(0xFFF59F00)
}

@Immutable
data class LedgerColors(val credit: Color, val payment: Color, val warn: Color, val muted: Color)

val LocalLedgerColors = staticCompositionLocalOf {
    LedgerColors(KayaColors.Credit, KayaColors.Payment, KayaColors.Warn, Color.Gray)
}

val SaffronGradient = Brush.linearGradient(listOf(KayaColors.SaffronLight, KayaColors.Saffron, KayaColors.SaffronDeep))

private val Light = lightColorScheme(
    primary = KayaColors.SaffronDeep,
    onPrimary = Color.White,
    primaryContainer = Color(0xFFFFE8D1),
    onPrimaryContainer = Color(0xFF4A1B00),
    secondary = Color(0xFF7A5A3A),
    secondaryContainer = Color(0xFFF6E7D6),
    onSecondaryContainer = Color(0xFF2B1A0E),
    tertiary = KayaColors.Payment,
    background = KayaColors.Paper,
    onBackground = KayaColors.Ink,
    surface = KayaColors.Paper,
    onSurface = KayaColors.Ink,
    surfaceVariant = Color(0xFFF3E9DD),
    onSurfaceVariant = Color(0xFF6B5A4B),
    surfaceContainerLowest = Color.White,
    surfaceContainerLow = Color(0xFFFFF6EC),
    surfaceContainer = Color(0xFFFBEFE2),
    surfaceContainerHigh = Color(0xFFF6E8D8),
    outline = Color(0xFFD6C3B0),
    outlineVariant = Color(0xFFEADBCB),
    error = Color(0xFFC92A2A),
)

private val Dark = darkColorScheme(
    primary = KayaColors.SaffronLight,
    onPrimary = Color(0xFF3A1600),
    primaryContainer = Color(0xFF5C2A08),
    onPrimaryContainer = Color(0xFFFFDCC2),
    secondary = Color(0xFFE2C3A3),
    secondaryContainer = Color(0xFF3C2C1E),
    onSecondaryContainer = Color(0xFFF6E7D6),
    tertiary = Color(0xFF69DB7C),
    background = Color(0xFF17110C),
    onBackground = Color(0xFFF2E6DA),
    surface = Color(0xFF17110C),
    onSurface = Color(0xFFF2E6DA),
    surfaceVariant = Color(0xFF3A2E24),
    onSurfaceVariant = Color(0xFFCDB9A6),
    surfaceContainerLowest = Color(0xFF120D09),
    surfaceContainerLow = Color(0xFF1F1812),
    surfaceContainer = Color(0xFF241C15),
    surfaceContainerHigh = Color(0xFF2E241B),
    outline = Color(0xFF8A7665),
    outlineVariant = Color(0xFF4A3C30),
)

private val base = Typography()
private val KayaType = Typography(
    displaySmall = base.displaySmall.copy(fontWeight = FontWeight.Bold, letterSpacing = (-0.5).sp),
    headlineMedium = base.headlineMedium.copy(fontWeight = FontWeight.Bold, letterSpacing = (-0.3).sp),
    headlineSmall = base.headlineSmall.copy(fontWeight = FontWeight.SemiBold),
    titleLarge = base.titleLarge.copy(fontWeight = FontWeight.SemiBold),
    titleMedium = base.titleMedium.copy(fontWeight = FontWeight.SemiBold),
    labelLarge = base.labelLarge.copy(fontWeight = FontWeight.SemiBold),
)

val MoneyStyle = TextStyle(fontWeight = FontWeight.Bold, fontSize = 22.sp, letterSpacing = (-0.3).sp)

@Composable
fun KayaTheme(dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    val ledger = if (dark) {
        LedgerColors(Color(0xFFFF8A5B), Color(0xFF69DB7C), Color(0xFFFFD43B), Color(0xFFA89584))
    } else {
        LedgerColors(KayaColors.Credit, KayaColors.Payment, KayaColors.Warn, Color(0xFF8C7A6B))
    }
    androidx.compose.runtime.CompositionLocalProvider(LocalLedgerColors provides ledger) {
        MaterialTheme(
            colorScheme = if (dark) Dark else Light,
            typography = KayaType,
            shapes = Shapes(
                small = RoundedCornerShape(10.dp),
                medium = RoundedCornerShape(16.dp),
                large = RoundedCornerShape(24.dp),
            ),
            content = content,
        )
    }
}
