package com.yuvraj.vartalaap.ui

import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.clipPath
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.yuvraj.vartalaap.viewmodel.VoiceState
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.sin

@Composable
fun WaterWaveGlobe(
    voiceState: VoiceState,
    micRms: Float,
    modifier: Modifier = Modifier,
    size: Dp = 268.dp
) {
    val infinite = rememberInfiniteTransition(label = "water_globe")

    val phase by infinite.animateFloat(
        initialValue = 0f,
        targetValue = (2f * PI).toFloat(),
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = 3600, easing = LinearEasing),
            repeatMode = RepeatMode.Restart
        ),
        label = "wave_phase"
    )

    val speechPulse by infinite.animateFloat(
        initialValue = 0.35f,
        targetValue = 1.0f,
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = 480, easing = FastOutSlowInEasing),
            repeatMode = RepeatMode.Reverse
        ),
        label = "speech_pulse"
    )

    val breathScale by infinite.animateFloat(
        initialValue = 0.97f,
        targetValue = 1.03f,
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = 1800, easing = FastOutSlowInEasing),
            repeatMode = RepeatMode.Reverse
        ),
        label = "idle_breath"
    )

    val targetEnergy = when (voiceState) {
        VoiceState.IDLE -> 0.14f
        VoiceState.LISTENING -> (0.28f + micRms * 0.72f).coerceIn(0.28f, 1.0f)
        VoiceState.THINKING -> 0.56f
        VoiceState.SPEAKING -> (0.55f + speechPulse * 0.45f)
    }

    val energy by animateFloatAsState(
        targetValue = targetEnergy,
        animationSpec = tween(durationMillis = 140),
        label = "energy"
    )

    val wavePath1 = remember { Path() }
    val wavePath2 = remember { Path() }
    val wavePath3 = remember { Path() }
    val sphereClip = remember { Path() }

    Box(
        modifier = modifier.size(size),
        contentAlignment = Alignment.Center
    ) {
        Canvas(modifier = Modifier.fillMaxSize()) {
            val w = this.size.width
            val h = this.size.height
            val cx = w / 2f
            val cy = h / 2f
            val baseRadius = (minOf(w, h) * 0.37f)
            val dynamicRadius = baseRadius * when (voiceState) {
                VoiceState.IDLE -> breathScale
                VoiceState.LISTENING -> 0.99f + (micRms * 0.08f)
                VoiceState.THINKING -> 1.01f + 0.02f * sin(phase * 2f)
                VoiceState.SPEAKING -> 1.0f + (energy - 0.5f) * 0.11f
            }

            // Outer ambient blue-white aura
            drawCircle(
                brush = Brush.radialGradient(
                    colors = listOf(
                        Color(0xFF93C5FD).copy(alpha = 0.24f + energy * 0.24f),
                        Color(0xFF2563EB).copy(alpha = 0.16f + energy * 0.18f),
                        Color.Transparent
                    ),
                    center = Offset(cx, cy),
                    radius = dynamicRadius * (1.42f + energy * 0.18f)
                ),
                radius = dynamicRadius * (1.42f + energy * 0.18f),
                center = Offset(cx, cy)
            )

            sphereClip.reset()
            sphereClip.addOval(
                androidx.compose.ui.geometry.Rect(
                    left = cx - dynamicRadius,
                    top = cy - dynamicRadius,
                    right = cx + dynamicRadius,
                    bottom = cy + dynamicRadius
                )
            )

            clipPath(sphereClip) {
                // 3D base sphere gradient (upper-left pearl illumination -> royal blue -> midnight bottom)
                drawRect(
                    brush = Brush.radialGradient(
                        colors = listOf(
                            Color(0xFFFFFFFF),
                            Color(0xFFBAE6FD),
                            Color(0xFF2563EB),
                            Color(0xFF0B1F4D),
                            Color(0xFF04091A)
                        ),
                        center = Offset(cx - dynamicRadius * 0.32f, cy - dynamicRadius * 0.34f),
                        radius = dynamicRadius * 1.48f
                    )
                )

                val left = cx - dynamicRadius - 4f
                val right = cx + dynamicRadius + 4f
                val bottom = cy + dynamicRadius + 8f
                val step = 6f
                val waveSpeed = when (voiceState) {
                    VoiceState.SPEAKING -> phase * 2.2f
                    VoiceState.THINKING -> phase * 2.6f
                    VoiceState.LISTENING -> phase * 1.5f
                    VoiceState.IDLE -> phase
                }

                // Layer 1: Deep ocean cobalt water swell
                buildWaveRibbon(
                    path = wavePath1,
                    left = left,
                    right = right,
                    bottom = bottom,
                    baseY = cy + dynamicRadius * 0.06f,
                    amp = dynamicRadius * (0.09f + energy * 0.12f),
                    freq = 2.1f,
                    phase = waveSpeed,
                    step = step,
                    diameter = dynamicRadius * 2f
                )
                drawPath(
                    path = wavePath1,
                    brush = Brush.verticalGradient(
                        colors = listOf(
                            Color(0xFF1D4ED8).copy(alpha = 0.72f),
                            Color(0xFF0A1D4E).copy(alpha = 0.92f)
                        ),
                        startY = cy - dynamicRadius * 0.4f,
                        endY = bottom
                    )
                )

                // Layer 2: Electric sky-blue wave interference
                buildWaveRibbon(
                    path = wavePath2,
                    left = left,
                    right = right,
                    bottom = bottom,
                    baseY = cy + dynamicRadius * 0.14f,
                    amp = dynamicRadius * (0.07f + energy * 0.14f),
                    freq = 3.2f,
                    phase = -waveSpeed * 1.35f + 1.2f,
                    step = step,
                    diameter = dynamicRadius * 2f
                )
                drawPath(
                    path = wavePath2,
                    brush = Brush.verticalGradient(
                        colors = listOf(
                            Color(0xFF38BDF8).copy(alpha = 0.68f),
                            Color(0xFF1E3A8A).copy(alpha = 0.80f)
                        ),
                        startY = cy - dynamicRadius * 0.2f,
                        endY = bottom
                    ),
                    blendMode = BlendMode.Screen
                )

                // Layer 3: White-water blended crest ribbon
                buildWaveRibbon(
                    path = wavePath3,
                    left = left,
                    right = right,
                    bottom = bottom,
                    baseY = cy + dynamicRadius * 0.23f,
                    amp = dynamicRadius * (0.05f + energy * 0.13f),
                    freq = 4.0f,
                    phase = waveSpeed * 1.8f + 2.4f,
                    step = step,
                    diameter = dynamicRadius * 2f
                )
                drawPath(
                    path = wavePath3,
                    brush = Brush.verticalGradient(
                        colors = listOf(
                            Color(0xFFFFFFFF).copy(alpha = 0.64f),
                            Color(0xFF7DD3FC).copy(alpha = 0.42f),
                            Color(0xFF0F172A).copy(alpha = 0.25f)
                        ),
                        startY = cy - dynamicRadius * 0.1f,
                        endY = bottom
                    ),
                    blendMode = BlendMode.Screen
                )

                // 3D specular white/blue gloss highlight on upper-left dome
                drawCircle(
                    brush = Brush.radialGradient(
                        colors = listOf(
                            Color.White.copy(alpha = 0.56f),
                            Color(0xFFE0F2FE).copy(alpha = 0.16f),
                            Color.Transparent
                        ),
                        center = Offset(cx - dynamicRadius * 0.36f, cy - dynamicRadius * 0.38f),
                        radius = dynamicRadius * 0.56f
                    ),
                    radius = dynamicRadius * 0.56f,
                    center = Offset(cx - dynamicRadius * 0.36f, cy - dynamicRadius * 0.38f)
                )

                // Subtle bottom-right caustic bounce light
                drawCircle(
                    brush = Brush.radialGradient(
                        colors = listOf(
                            Color(0xFF7DD3FC).copy(alpha = 0.24f + energy * 0.16f),
                            Color.Transparent
                        ),
                        center = Offset(cx + dynamicRadius * 0.35f, cy + dynamicRadius * 0.42f),
                        radius = dynamicRadius * 0.52f
                    ),
                    radius = dynamicRadius * 0.52f,
                    center = Offset(cx + dynamicRadius * 0.35f, cy + dynamicRadius * 0.42f)
                )
            }

            // Crisp 3D glass rim ring
            drawCircle(
                brush = Brush.linearGradient(
                    colors = listOf(
                        Color.White.copy(alpha = 0.72f),
                        Color(0xFF38BDF8).copy(alpha = 0.55f),
                        Color(0xFF1E3A8A).copy(alpha = 0.35f)
                    ),
                    start = Offset(cx - dynamicRadius, cy - dynamicRadius),
                    end = Offset(cx + dynamicRadius, cy + dynamicRadius)
                ),
                radius = dynamicRadius,
                center = Offset(cx, cy),
                style = Stroke(width = 2.dp.toPx())
            )
        }
    }
}

private fun buildWaveRibbon(
    path: Path,
    left: Float,
    right: Float,
    bottom: Float,
    baseY: Float,
    amp: Float,
    freq: Float,
    phase: Float,
    step: Float,
    diameter: Float
) {
    path.reset()
    path.moveTo(left, bottom)
    var x = left
    while (x <= right) {
        val norm = (x - left) / diameter
        val y = baseY +
            amp * sin((norm * freq * 2.0 * PI + phase)).toFloat() +
            (amp * 0.45f) * cos((norm * (freq + 1.3f) * 2.0 * PI - phase * 0.75f)).toFloat()
        path.lineTo(x, y)
        x += step
    }
    path.lineTo(right, bottom)
    path.close()
}
