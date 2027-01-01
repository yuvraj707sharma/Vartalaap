package com.yuvraj.vartalaap.ui

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.yuvraj.vartalaap.data.AiBrainProvider
import com.yuvraj.vartalaap.data.VartalaapSettings
import com.yuvraj.vartalaap.viewmodel.VartalaapController
import com.yuvraj.vartalaap.viewmodel.VartalaapUiState
import com.yuvraj.vartalaap.viewmodel.VoiceState

private val MatteBlack = Color(0xFF09090C)
private val CardDark = Color(0xFF12131A)
private val FieldDark = Color(0xFF181A24)
private val OceanBlue = Color(0xFF2563EB)
private val IceBlue = Color(0xFF60A5FA)
private val PearlWhite = Color(0xFFF8FAFC)
private val MutedSlate = Color(0xFF94A3B8)

private val VartalaapColors = darkColorScheme(
    primary = OceanBlue,
    secondary = IceBlue,
    background = MatteBlack,
    surface = CardDark,
    onPrimary = PearlWhite,
    onBackground = PearlWhite,
    onSurface = PearlWhite
)

@Composable
fun VartalaapApp(
    controller: VartalaapController,
    hasMicPermission: Boolean,
    onRequestMicPermission: () -> Unit
) {
    val state by controller.uiState.collectAsState()
    var showSetup by remember { mutableStateOf(!state.onboarded) }
    val lifecycleOwner = LocalLifecycleOwner.current

    DisposableEffect(lifecycleOwner) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME) {
                controller.refreshDndStatus()
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }

    LaunchedEffect(state.onboarded, showSetup, hasMicPermission) {
        if (state.onboarded && !showSetup) {
            controller.greetIfFirstOpen(hasMicPermission)
        }
    }

    MaterialTheme(colorScheme = VartalaapColors) {
        if (!state.onboarded || showSetup) {
            SetupScreen(
                state = state,
                controller = controller,
                canCancel = state.onboarded,
                onCancel = { showSetup = false },
                onCompleted = {
                    showSetup = false
                    if (!hasMicPermission) {
                        onRequestMicPermission()
                    }
                }
            )
        } else {
            VoiceOnlyStage(
                state = state,
                hasMicPermission = hasMicPermission,
                onRequestMicPermission = onRequestMicPermission,
                onTapVoiceButton = {
                    if (!hasMicPermission) {
                        onRequestMicPermission()
                    } else {
                        controller.toggleHandsFree()
                    }
                },
                onRestartSession = {
                    if (!hasMicPermission) {
                        onRequestMicPermission()
                    } else {
                        controller.restartConversationWithGreeting()
                    }
                },
                onOpenSetup = {
                    controller.stopHandsFree()
                    showSetup = true
                },
                onDismissError = { controller.dismissError() }
            )
        }
    }
}

@Composable
private fun VoiceOnlyStage(
    state: VartalaapUiState,
    hasMicPermission: Boolean,
    onRequestMicPermission: () -> Unit,
    onTapVoiceButton: () -> Unit,
    onRestartSession: () -> Unit,
    onOpenSetup: () -> Unit,
    onDismissError: () -> Unit
) {
    val nativeSpec = VartalaapSettings.findLanguage(state.nativeLangCode)

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MatteBlack)
            .statusBarsPadding()
            .navigationBarsPadding()
            .padding(horizontal = 20.dp, vertical = 14.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.SpaceBetween
    ) {
        // Minimal top controls (no chat/text wall)
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Surface(
                color = CardDark,
                shape = RoundedCornerShape(999.dp),
                border = BorderStroke(1.dp, Color.White.copy(alpha = 0.08f))
            ) {
                Row(
                    modifier = Modifier.padding(horizontal = 12.dp, vertical = 7.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Box(
                        modifier = Modifier
                            .size(8.dp)
                            .clip(CircleShape)
                            .background(if (state.sessionActive) IceBlue else MutedSlate.copy(alpha = 0.5f))
                    )
                    Text(
                        text = "${state.userName.ifBlank { "Vartalaap" }} • ${nativeSpec.name}",
                        color = PearlWhite,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Medium,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                    if (state.resumeChars > 0) {
                        Text(
                            text = "Resume",
                            color = IceBlue,
                            fontSize = 11.sp,
                            fontWeight = FontWeight.SemiBold
                        )
                    }
                }
            }

            Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                IconButton(onClick = onRestartSession) {
                    Icon(
                        imageVector = Icons.Rounded.Refresh,
                        contentDescription = "Restart session",
                        tint = MutedSlate
                    )
                }
                IconButton(onClick = onOpenSetup) {
                    Icon(
                        imageVector = Icons.Rounded.Settings,
                        contentDescription = "Setup",
                        tint = PearlWhite
                    )
                }
            }
        }

        // Optional DND / Error pill (only shown when relevant)
        Column(
            modifier = Modifier.fillMaxWidth(),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            AnimatedVisibility(visible = !state.dndMessage.isNullOrBlank()) {
                val warn = state.dndMutedMedia
                Surface(
                    color = if (warn) Color(0xFF451A1A) else CardDark,
                    shape = RoundedCornerShape(999.dp),
                    border = BorderStroke(
                        1.dp,
                        if (warn) Color(0xFFF87171).copy(alpha = 0.45f) else IceBlue.copy(alpha = 0.25f)
                    )
                ) {
                    Text(
                        text = state.dndMessage.orEmpty(),
                        color = if (warn) Color(0xFFFCA5A5) else IceBlue,
                        fontSize = 11.sp,
                        modifier = Modifier.padding(horizontal = 12.dp, vertical = 5.dp)
                    )
                }
            }

            AnimatedVisibility(visible = state.errorMessage != null) {
                Surface(
                    onClick = onDismissError,
                    color = Color(0xFF451A1A),
                    shape = RoundedCornerShape(14.dp),
                    border = BorderStroke(1.dp, Color(0xFFEF4444).copy(alpha = 0.45f))
                ) {
                    Text(
                        text = state.errorMessage.orEmpty(),
                        color = Color(0xFFFCA5A5),
                        fontSize = 12.sp,
                        textAlign = TextAlign.Center,
                        modifier = Modifier.padding(horizontal = 14.dp, vertical = 8.dp)
                    )
                }
            }
        }

        // Centerpiece 3D Blue-White Water-Wave Sphere
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            WaterWaveGlobe(
                voiceState = state.voiceState,
                micRms = state.micRms,
                size = 276.dp
            )

            val stateLabel = when {
                !hasMicPermission -> "Tap button to allow microphone"
                state.voiceState == VoiceState.LISTENING -> "Listening"
                state.voiceState == VoiceState.THINKING -> "Thinking"
                state.voiceState == VoiceState.SPEAKING -> "Speaking"
                else -> "Tap to talk"
            }

            Text(
                text = stateLabel,
                color = if (state.sessionActive) IceBlue else MutedSlate,
                fontSize = 14.sp,
                fontWeight = FontWeight.Medium
            )
        }

        // Bottom: Single Large Hands-Free Voice Button (no text input bar)
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            modifier = Modifier.padding(bottom = 14.dp)
        ) {
            Surface(
                onClick = {
                    if (!hasMicPermission) onRequestMicPermission() else onTapVoiceButton()
                },
                shape = CircleShape,
                color = Color.Transparent,
                shadowElevation = 12.dp,
                modifier = Modifier.size(86.dp)
            ) {
                Box(
                    contentAlignment = Alignment.Center,
                    modifier = Modifier
                        .fillMaxSize()
                        .background(
                            brush = if (state.sessionActive) {
                                Brush.linearGradient(listOf(PearlWhite, IceBlue))
                            } else {
                                Brush.linearGradient(listOf(OceanBlue, Color(0xFF1D4ED8)))
                            },
                            shape = CircleShape
                        )
                ) {
                    Icon(
                        imageVector = if (state.sessionActive) AppIcons.Stop else AppIcons.Mic,
                        contentDescription = if (state.sessionActive) "Stop" else "Talk",
                        tint = if (state.sessionActive) MatteBlack else PearlWhite,
                        modifier = Modifier.size(34.dp)
                    )
                }
            }
        }
    }
}

@Composable
private fun SetupScreen(
    state: VartalaapUiState,
    controller: VartalaapController,
    canCancel: Boolean,
    onCancel: () -> Unit,
    onCompleted: () -> Unit
) {
    var nameInput by remember(state.userName) { mutableStateOf(state.userName) }
    var nativeLang by remember(state.nativeLangCode) { mutableStateOf(state.nativeLangCode) }
    var aiBrain by remember(state.aiBrain) { mutableStateOf(state.aiBrain) }
    var sarvamKeyInput by remember(state.hasSarvamKey) {
        mutableStateOf(if (state.hasSarvamKey) "••••••••" else "")
    }
    var geminiKeyInput by remember(state.hasGeminiKey) {
        mutableStateOf(if (state.hasGeminiKey) "••••••••" else "")
    }
    var geminiModelInput by remember(state.geminiModel) { mutableStateOf(state.geminiModel) }

    val resumePicker = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.OpenDocument()
    ) { uri ->
        if (uri != null) {
            controller.importResumeFromUri(uri, sarvamKeyInput)
        }
    }

    val fieldColors = OutlinedTextFieldDefaults.colors(
        focusedBorderColor = IceBlue,
        unfocusedBorderColor = Color.White.copy(alpha = 0.14f),
        focusedContainerColor = FieldDark,
        unfocusedContainerColor = FieldDark,
        focusedTextColor = PearlWhite,
        unfocusedTextColor = PearlWhite,
        focusedLabelColor = IceBlue,
        unfocusedLabelColor = MutedSlate
    )

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MatteBlack)
            .statusBarsPadding()
            .navigationBarsPadding()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 20.dp, vertical = 18.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp)
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column {
                Text(
                    text = "Vartalaap",
                    color = PearlWhite,
                    fontSize = 24.sp,
                    fontWeight = FontWeight.Bold
                )
                Text(
                    text = "Voice-first language tutor & interview coach",
                    color = MutedSlate,
                    fontSize = 12.sp
                )
            }
            if (canCancel) {
                TextButton(onClick = onCancel) {
                    Text("Back", color = IceBlue)
                }
            }
        }

        OutlinedTextField(
            value = nameInput,
            onValueChange = { nameInput = it },
            label = { Text("Your Name") },
            singleLine = true,
            shape = RoundedCornerShape(14.dp),
            colors = fieldColors,
            modifier = Modifier.fillMaxWidth()
        )

        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text(
                text = "Your Mother Tongue / Native Language",
                color = MutedSlate,
                fontSize = 12.sp,
                fontWeight = FontWeight.Medium
            )
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                VartalaapSettings.SUPPORTED_LANGUAGES.forEach { lang ->
                    val selected = nativeLang == lang.code
                    FilterChip(
                        selected = selected,
                        onClick = { nativeLang = lang.code },
                        label = { Text("${lang.nativeLabel} · ${lang.name}") },
                        leadingIcon = if (selected) {
                            { Icon(Icons.Rounded.Check, null, Modifier.size(15.dp)) }
                        } else null,
                        colors = FilterChipDefaults.filterChipColors(
                            selectedContainerColor = OceanBlue,
                            selectedLabelColor = PearlWhite,
                            containerColor = FieldDark,
                            labelColor = MutedSlate
                        )
                    )
                }
            }
        }

        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text(
                text = "AI Answer Engine (Voice uses Sarvam Soft Female)",
                color = MutedSlate,
                fontSize = 12.sp,
                fontWeight = FontWeight.Medium
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                FilterChip(
                    selected = aiBrain == AiBrainProvider.SARVAM,
                    onClick = { aiBrain = AiBrainProvider.SARVAM },
                    label = { Text("Sarvam AI") },
                    colors = FilterChipDefaults.filterChipColors(
                        selectedContainerColor = OceanBlue,
                        selectedLabelColor = PearlWhite,
                        containerColor = FieldDark,
                        labelColor = MutedSlate
                    )
                )
                FilterChip(
                    selected = aiBrain == AiBrainProvider.GEMINI,
                    onClick = { aiBrain = AiBrainProvider.GEMINI },
                    label = { Text("Google Gemini") },
                    colors = FilterChipDefaults.filterChipColors(
                        selectedContainerColor = OceanBlue,
                        selectedLabelColor = PearlWhite,
                        containerColor = FieldDark,
                        labelColor = MutedSlate
                    )
                )
            }
        }

        OutlinedTextField(
            value = sarvamKeyInput,
            onValueChange = { sarvamKeyInput = it },
            label = { Text("Sarvam API Key (required for voice & TTS)") },
            singleLine = true,
            visualTransformation = PasswordVisualTransformation(),
            shape = RoundedCornerShape(14.dp),
            colors = fieldColors,
            modifier = Modifier.fillMaxWidth()
        )

        AnimatedVisibility(visible = aiBrain == AiBrainProvider.GEMINI) {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                OutlinedTextField(
                    value = geminiKeyInput,
                    onValueChange = { geminiKeyInput = it },
                    label = { Text("Google Gemini API Key") },
                    singleLine = true,
                    visualTransformation = PasswordVisualTransformation(),
                    shape = RoundedCornerShape(14.dp),
                    colors = fieldColors,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = geminiModelInput,
                    onValueChange = { geminiModelInput = it },
                    label = { Text("Gemini Model") },
                    singleLine = true,
                    shape = RoundedCornerShape(14.dp),
                    colors = fieldColors,
                    modifier = Modifier.fillMaxWidth()
                )
            }
        }

        // Optional Resume Upload for Interview Practice
        Surface(
            color = CardDark,
            shape = RoundedCornerShape(16.dp),
            border = BorderStroke(1.dp, Color.White.copy(alpha = 0.08f))
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(14.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Text(
                    text = "Resume Upload (Optional — for Mock Interviews)",
                    color = PearlWhite,
                    fontSize = 13.sp,
                    fontWeight = FontWeight.SemiBold
                )
                if (state.resumeChars > 0) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Text(
                            text = "${state.resumeFileName} (${state.resumeChars} chars)",
                            color = IceBlue,
                            fontSize = 12.sp,
                            modifier = Modifier.weight(1f),
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis
                        )
                        IconButton(onClick = { controller.clearResume() }) {
                            Icon(Icons.Rounded.Delete, "Remove resume", tint = MutedSlate)
                        }
                    }
                }
                OutlinedButton(
                    onClick = {
                        resumePicker.launch(
                            arrayOf(
                                "application/pdf",
                                "text/plain",
                                "text/markdown",
                                "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
                            )
                        )
                    },
                    enabled = !state.isParsingResume,
                    border = BorderStroke(1.dp, IceBlue.copy(alpha = 0.45f)),
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Icon(AppIcons.UploadDoc, null, tint = IceBlue, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.size(8.dp))
                    Text(
                        text = if (state.isParsingResume) "Reading resume..." else "Upload Resume (PDF / TXT)",
                        color = PearlWhite
                    )
                }
            }
        }

        AnimatedVisibility(visible = state.setupError != null) {
            Text(
                text = state.setupError.orEmpty(),
                color = Color(0xFFFCA5A5),
                fontSize = 12.sp
            )
        }

        Button(
            onClick = {
                controller.saveSetupAndBegin(
                    name = nameInput,
                    nativeLangCode = nativeLang,
                    aiBrain = aiBrain,
                    sarvamKey = sarvamKeyInput,
                    geminiKey = geminiKeyInput,
                    geminiModel = geminiModelInput,
                    autoGreetNow = false
                )
                if (nameInput.isNotBlank() &&
                    (sarvamKeyInput.isNotBlank() && sarvamKeyInput != "••••••••" || state.hasSarvamKey) &&
                    (aiBrain == AiBrainProvider.SARVAM || (geminiKeyInput.isNotBlank() && geminiKeyInput != "••••••••" || state.hasGeminiKey))
                ) {
                    onCompleted()
                }
            },
            colors = ButtonDefaults.buttonColors(
                containerColor = OceanBlue,
                contentColor = PearlWhite
            ),
            shape = RoundedCornerShape(16.dp),
            modifier = Modifier
                .fillMaxWidth()
                .height(54.dp)
        ) {
            Text("Start Voice Session", fontSize = 15.sp, fontWeight = FontWeight.SemiBold)
        }
    }
}
