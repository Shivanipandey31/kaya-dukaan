package com.kayadukaan.app.ui.brand

import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.ripple
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.kayadukaan.app.ui.theme.Kaya
import com.kayadukaan.app.ui.theme.KayaBrush
import com.kayadukaan.app.ui.theme.Space

private val ButtonShape = RoundedCornerShape(12.dp)

/** The website's primary button: a green gradient, a soft green shadow, and a small press. */
@Composable
fun KayaButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    loading: Boolean = false,
    icon: ImageVector? = null,
    brush: Brush = KayaBrush.Button,
    glow: Color = Kaya.Brand,
) {
    val source = remember { MutableInteractionSource() }
    val pressed by source.collectIsPressedAsState()
    val press by animateFloatAsState(if (pressed) 0.98f else 1f, tween(120), label = "press")
    val live = enabled && !loading
    Box(
        modifier
            .fillMaxWidth()
            .heightIn(min = 56.dp)
            .graphicsLayer {
                scaleX = press
                scaleY = press
            }
            .alpha(if (enabled || loading) 1f else 0.55f)
            .shadow(if (live) 10.dp else 0.dp, ButtonShape, ambientColor = glow, spotColor = glow)
            .clip(ButtonShape)
            .background(brush)
            .clickable(source, ripple(color = Color.White), enabled = live, role = Role.Button, onClick = onClick)
            .padding(horizontal = Space.m, vertical = 14.dp),
        contentAlignment = Alignment.Center,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.Center) {
            if (loading) {
                CircularProgressIndicator(Modifier.size(20.dp), color = Color.White, strokeWidth = 2.5.dp)
                Spacer(Modifier.width(12.dp))
            } else if (icon != null) {
                Icon(icon, contentDescription = null, tint = Color.White, modifier = Modifier.size(22.dp))
                Spacer(Modifier.width(10.dp))
            }
            Text(text, color = Color.White, style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center)
        }
    }
}

/** The quiet bordered button under the primary one. */
@Composable
fun GhostButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    color: Color = Kaya.Ink2,
    icon: ImageVector? = null,
) {
    Box(
        modifier
            .fillMaxWidth()
            .heightIn(min = 52.dp)
            .alpha(if (enabled) 1f else 0.5f)
            .clip(ButtonShape)
            .background(Kaya.Surface)
            .border(BorderStroke(1.dp, Kaya.Border), ButtonShape)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .padding(horizontal = Space.m, vertical = 12.dp),
        contentAlignment = Alignment.Center,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (icon != null) {
                Icon(icon, contentDescription = null, tint = color, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(Space.s))
            }
            Text(text, color = color, style = MaterialTheme.typography.titleSmall, textAlign = TextAlign.Center)
        }
    }
}

/** A small rounded tag, like the website's chips. */
@Composable
fun Tag(text: String, fill: Color, ink: Color, modifier: Modifier = Modifier) {
    Text(
        text,
        style = MaterialTheme.typography.labelMedium,
        color = ink,
        maxLines = 1,
        modifier = modifier
            .clip(RoundedCornerShape(6.dp))
            .background(fill)
            .padding(horizontal = Space.s, vertical = 2.dp),
    )
}

/** A dot that breathes, for "live" and "waiting". */
@Composable
fun LiveDot(color: Color, modifier: Modifier = Modifier, on: Boolean = true) {
    val pulse = rememberInfiniteTransition(label = "dot")
    val t by pulse.animateFloat(
        0f,
        1f,
        infiniteRepeatable(tween(1400)),
        label = "t",
    )
    Box(modifier.size(18.dp), contentAlignment = Alignment.Center) {
        if (on) {
            Box(
                Modifier
                    .size(9.dp)
                    .graphicsLayer {
                        scaleX = 1f + t
                        scaleY = 1f + t
                        alpha = 0.5f * (1f - t)
                    }
                    .clip(CircleShape)
                    .background(color),
            )
        }
        Box(
            Modifier
                .size(9.dp)
                .clip(CircleShape)
                .background(if (on) color else Kaya.Control),
        )
    }
}
