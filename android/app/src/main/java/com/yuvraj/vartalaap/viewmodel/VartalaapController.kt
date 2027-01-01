package com.yuvraj.vartalaap.viewmodel

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import com.yuvraj.vartalaap.audio.AudioPlaybackQueue
import com.yuvraj.vartalaap.audio.HandsFreeMicEngine
import com.yuvraj.vartalaap.data.AiBrainProvider
import com.yuvraj.vartalaap.data.ConversationTurn
import com.yuvraj.vartalaap.data.VartalaapSettings
import com.yuvraj.vartalaap.network.GeminiChatClient
import com.yuvraj.vartalaap.network.SarvamVoiceAndChatClient
import com.yuvraj.vartalaap.service.VoiceSessionService
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

enum class VoiceState {
    IDLE,
    LISTENING,
    THINKING,
    SPEAKING
}

data class VartalaapUiState(
    val onboarded: Boolean = false,
    val userName: String = "",
    val nativeLangCode: String = "hi-IN",
    val aiBrain: AiBrainProvider = AiBrainProvider.SARVAM,
    val hasSarvamKey: Boolean = false,
    val hasGeminiKey: Boolean = false,
    val geminiModel: String = "gemini-3.1-flash-lite",
    val resumeFileName: String = "",
    val resumeChars: Int = 0,
    val isParsingResume: Boolean = false,
    val setupError: String? = null,
    val voiceState: VoiceState = VoiceState.IDLE,
    val sessionActive: Boolean = false,
    val micRms: Float = 0f,
    val errorMessage: String? = null,
    val dndMessage: String? = null,
    val dndMutedMedia: Boolean = false,
    val hasGreetedThisSession: Boolean = false
)

class VartalaapController(context: Context) {
    private val appContext = context.applicationContext
    val settings = VartalaapSettings(appContext)
    private val micEngine = HandsFreeMicEngine()
    private val playbackQueue = AudioPlaybackQueue(appContext)
    private val sarvam = SarvamVoiceAndChatClient()
    private val gemini = GeminiChatClient()

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private var conversationJob: Job? = null
    private var greetingJob: Job? = null
    private val history = mutableListOf<ConversationTurn>()

    private val _uiState = MutableStateFlow(buildUiState())
    val uiState: StateFlow<VartalaapUiState> = _uiState.asStateFlow()

    private fun buildUiState(): VartalaapUiState {
        val dnd = AudioPlaybackQueue.inspectDndAudioStatus(appContext)
        return VartalaapUiState(
            onboarded = settings.onboarded,
            userName = settings.userName,
            nativeLangCode = settings.nativeLangCode,
            aiBrain = settings.aiBrain,
            hasSarvamKey = settings.sarvamApiKey.isNotBlank(),
            hasGeminiKey = settings.geminiApiKey.isNotBlank(),
            geminiModel = settings.geminiModel,
            resumeFileName = settings.resumeFileName,
            resumeChars = settings.resumeText.length,
            dndMessage = dnd.message,
            dndMutedMedia = dnd.isMediaMuted
        )
    }

    fun refreshDndStatus() {
        val dnd = AudioPlaybackQueue.inspectDndAudioStatus(appContext)
        _uiState.update { it.copy(dndMessage = dnd.message, dndMutedMedia = dnd.isMediaMuted) }
    }

    fun dismissError() {
        _uiState.update { it.copy(errorMessage = null, setupError = null) }
    }

    fun clearResume() {
        settings.resumeText = ""
        settings.resumeFileName = ""
        _uiState.update { it.copy(resumeFileName = "", resumeChars = 0) }
    }

    fun importResumeFromUri(uri: Uri, pendingSarvamKey: String) {
        scope.launch {
            val activeSarvam = pendingSarvamKey.trim().ifBlank { settings.sarvamApiKey }
            _uiState.update { it.copy(isParsingResume = true, setupError = null) }

            val fileData = withContext(Dispatchers.IO) {
                val name = resolveFileName(uri)
                val bytes = appContext.contentResolver.openInputStream(uri)?.use { it.readBytes() }
                    ?: ByteArray(0)
                name to bytes
            }

            if (fileData.second.isEmpty()) {
                _uiState.update {
                    it.copy(isParsingResume = false, setupError = "Could not read selected file")
                }
                return@launch
            }

            sarvam.parseResumeDocument(activeSarvam, fileData.first, fileData.second)
                .onSuccess { extracted ->
                    settings.resumeFileName = fileData.first
                    settings.resumeText = extracted
                    _uiState.update {
                        it.copy(
                            isParsingResume = false,
                            resumeFileName = fileData.first,
                            resumeChars = extracted.length,
                            setupError = null
                        )
                    }
                }
                .onFailure { err ->
                    _uiState.update {
                        it.copy(
                            isParsingResume = false,
                            setupError = err.message ?: "Could not parse resume"
                        )
                    }
                }
        }
    }

    private fun resolveFileName(uri: Uri): String {
        appContext.contentResolver.query(uri, null, null, null, null)?.use { cursor ->
            val idx = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME)
            if (idx >= 0 && cursor.moveToFirst()) {
                return cursor.getString(idx) ?: "resume.pdf"
            }
        }
        return uri.lastPathSegment ?: "resume.pdf"
    }

    fun saveSetupAndBegin(
        name: String,
        nativeLangCode: String,
        aiBrain: AiBrainProvider,
        sarvamKey: String,
        geminiKey: String,
        geminiModel: String,
        autoGreetNow: Boolean
    ) {
        val cleanName = name.trim()
        if (cleanName.isBlank()) {
            _uiState.update { it.copy(setupError = "Please enter your name") }
            return
        }
        val effectiveSarvam = if (sarvamKey == "••••••••") settings.sarvamApiKey else sarvamKey.trim()
        if (effectiveSarvam.isBlank()) {
            _uiState.update { it.copy(setupError = "Sarvam API key is required for live voice & soft female TTS") }
            return
        }
        val effectiveGemini = if (geminiKey == "••••••••") settings.geminiApiKey else geminiKey.trim()
        if (aiBrain == AiBrainProvider.GEMINI && effectiveGemini.isBlank()) {
            _uiState.update { it.copy(setupError = "Paste your Gemini API key or switch brain to Sarvam AI") }
            return
        }

        settings.userName = cleanName
        settings.nativeLangCode = nativeLangCode
        settings.aiBrain = aiBrain
        settings.sarvamApiKey = effectiveSarvam
        if (effectiveGemini.isNotBlank() || geminiKey.isBlank()) {
            settings.geminiApiKey = effectiveGemini
        }
        settings.geminiModel = geminiModel.trim().ifBlank { "gemini-3.1-flash-lite" }
        settings.onboarded = true

        history.clear()
        _uiState.update {
            buildUiState().copy(
                onboarded = true,
                setupError = null,
                hasGreetedThisSession = false
            )
        }

        if (autoGreetNow) {
            greetAndStartHandsFree()
        }
    }

    fun greetIfFirstOpen(hasMicPermission: Boolean) {
        if (!settings.onboarded || _uiState.value.hasGreetedThisSession) return
        if (settings.sarvamApiKey.isBlank()) return
        if (!hasMicPermission) return
        greetAndStartHandsFree()
    }

    fun restartConversationWithGreeting() {
        stopHandsFree()
        history.clear()
        _uiState.update { it.copy(hasGreetedThisSession = false, errorMessage = null) }
        greetAndStartHandsFree()
    }

    fun toggleHandsFree() {
        if (_uiState.value.sessionActive || _uiState.value.voiceState != VoiceState.IDLE) {
            stopHandsFree()
        } else if (!_uiState.value.hasGreetedThisSession && history.isEmpty()) {
            greetAndStartHandsFree()
        } else {
            startHandsFreeLoop()
        }
    }

    fun stopHandsFree() {
        greetingJob?.cancel()
        greetingJob = null
        conversationJob?.cancel()
        conversationJob = null
        sarvam.cancelActiveChat()
        gemini.cancelActive()
        playbackQueue.stopAll()
        VoiceSessionService.stop(appContext)
        _uiState.update {
            it.copy(
                sessionActive = false,
                voiceState = VoiceState.IDLE,
                micRms = 0f
            )
        }
    }

    private fun greetAndStartHandsFree() {
        val sarvamKey = settings.sarvamApiKey
        if (sarvamKey.isBlank()) {
            _uiState.update { it.copy(errorMessage = "Add your Sarvam API key in Setup") }
            return
        }

        stopHandsFree()
        refreshDndStatus()
        VoiceSessionService.start(appContext)

        val spec = settings.nativeSpec()
        val greetingText = spec.greeting(settings.userName, settings.resumeText.isNotBlank())
        history.add(ConversationTurn(isUser = false, text = greetingText))

        _uiState.update {
            it.copy(
                sessionActive = true,
                hasGreetedThisSession = true,
                voiceState = VoiceState.SPEAKING,
                errorMessage = null
            )
        }

        greetingJob = scope.launch {
            val done = playbackQueue.beginTurn(scope) {
                _uiState.update { it.copy(voiceState = VoiceState.SPEAKING) }
            }
            val audioFuture = async(Dispatchers.IO) {
                sarvam.synthesizeSoftFemaleSpeech(sarvamKey, greetingText, spec.code).getOrNull()
            }
            playbackQueue.enqueueAudioFuture(audioFuture)
            playbackQueue.markNoMoreSentences()
            done.await()

            if (isActive && _uiState.value.sessionActive) {
                delay(240)
                startHandsFreeLoop()
            }
        }
    }

    private fun startHandsFreeLoop() {
        val sarvamKey = settings.sarvamApiKey
        if (sarvamKey.isBlank()) {
            _uiState.update { it.copy(errorMessage = "Add your Sarvam API key in Setup") }
            return
        }
        if (settings.aiBrain == AiBrainProvider.GEMINI && settings.geminiApiKey.isBlank()) {
            _uiState.update { it.copy(errorMessage = "Add your Gemini API key in Setup or switch to Sarvam AI") }
            return
        }

        conversationJob?.cancel()
        refreshDndStatus()
        VoiceSessionService.start(appContext)
        _uiState.update { it.copy(sessionActive = true, errorMessage = null) }

        conversationJob = scope.launch {
            while (isActive && _uiState.value.sessionActive) {
                val transcript = listenOneUtterance(sarvamKey)
                if (!isActive || !_uiState.value.sessionActive) break
                if (transcript == null) break
                if (transcript.isBlank()) {
                    delay(120)
                    continue
                }

                runBrainAndSpeakTurn(transcript, sarvamKey)

                if (!isActive || !_uiState.value.sessionActive) break
                delay(240)
            }

            if (!_uiState.value.sessionActive) {
                VoiceSessionService.stop(appContext)
                _uiState.update { it.copy(voiceState = VoiceState.IDLE, micRms = 0f) }
            }
        }
    }

    private suspend fun listenOneUtterance(sarvamKey: String): String? {
        _uiState.update { it.copy(voiceState = VoiceState.LISTENING, micRms = 0f) }

        var sttErr: String? = null
        var sttSession: SarvamVoiceAndChatClient.RealtimeSttSession? = null
        val sttLang = settings.nativeSpec().sttCode

        val captureOutcome = try {
            micEngine.captureUtterance(
                silenceHangoverMs = settings.silenceHangoverMs,
                onRms = { rms -> _uiState.update { it.copy(micRms = rms) } },
                onSpeechStart = { preRollPcm ->
                    val s = sarvam.openRealtimeStt(sarvamKey, sttLang) { msg -> sttErr = msg }
                    sttSession = s
                    s.sendPcm(preRollPcm)
                },
                onPcmChunk = { pcm -> sttSession?.sendPcm(pcm) }
            )
        } catch (t: Throwable) {
            sttSession?.close()
            throw t
        }

        if (captureOutcome.error != null) {
            sttSession?.close()
            VoiceSessionService.stop(appContext)
            _uiState.update {
                it.copy(
                    sessionActive = false,
                    voiceState = VoiceState.IDLE,
                    errorMessage = captureOutcome.error
                )
            }
            return null
        }

        if (!captureOutcome.spokeAtAll || sttSession == null) {
            sttSession?.close()
            return ""
        }

        _uiState.update { it.copy(voiceState = VoiceState.THINKING, micRms = 0f) }
        val finalTranscript = sttSession!!.flushAndAwaitFinal(timeoutMs = 2400L)
        if (finalTranscript.isBlank() && sttErr != null) {
            VoiceSessionService.stop(appContext)
            _uiState.update {
                it.copy(
                    sessionActive = false,
                    voiceState = VoiceState.IDLE,
                    errorMessage = "Speech recognition failed: $sttErr"
                )
            }
            return null
        }
        return finalTranscript
    }

    private suspend fun runBrainAndSpeakTurn(userText: String, sarvamKey: String) {
        val historySnapshot = history.toList()
        history.add(ConversationTurn(isUser = true, text = userText))
        _uiState.update { it.copy(voiceState = VoiceState.THINKING) }

        val nativeSpec = settings.nativeSpec()
        val sysPrompt = buildTutorSystemPrompt()

        val playbackDone = playbackQueue.beginTurn(scope) {
            _uiState.update { it.copy(voiceState = VoiceState.SPEAKING) }
        }

        val onSentences: (List<String>) -> Unit = { sentences ->
            for (s in sentences) {
                val futureAudio = scope.async(Dispatchers.IO) {
                    sarvam.synthesizeSoftFemaleSpeech(sarvamKey, s, nativeSpec.code).getOrNull()
                }
                playbackQueue.enqueueAudioFuture(futureAudio)
            }
        }

        val res = if (settings.aiBrain == AiBrainProvider.GEMINI) {
            gemini.streamReply(
                apiKey = settings.geminiApiKey,
                model = settings.geminiModel,
                systemPrompt = sysPrompt,
                history = historySnapshot,
                userText = userText,
                onSentencesReady = onSentences
            )
        } else {
            sarvam.streamChatReply(
                apiKey = sarvamKey,
                systemPrompt = sysPrompt,
                history = historySnapshot,
                userText = userText,
                onSentencesReady = onSentences
            )
        }

        playbackQueue.markNoMoreSentences()

        res.onSuccess { reply ->
            history.add(ConversationTurn(isUser = false, text = reply))
            playbackDone.await()
        }.onFailure { err ->
            playbackQueue.stopAll()
            VoiceSessionService.stop(appContext)
            _uiState.update {
                it.copy(
                    sessionActive = false,
                    voiceState = VoiceState.IDLE,
                    errorMessage = err.message ?: "AI reply failed"
                )
            }
        }
    }

    private fun buildTutorSystemPrompt(): String {
        val name = settings.userName.ifBlank { "friend" }
        val native = settings.nativeSpec()
        val resumeBlock = if (settings.resumeText.isNotBlank()) {
            "\n\nUSER RESUME CONTEXT (use this if the user wants interview practice):\n" + settings.resumeText.take(2600)
        } else {
            ""
        }

        return """
You are Vartalaap, a warm, soft-spoken female voice tutor and interview mentor talking live with $name.
$name's mother tongue / native language is ${native.name} (${native.code}).

CORE CONVERSATION RULES (PURE VOICE EXPERIENCE):
1. Always explain meanings, guide, encourage, and help $name in ${native.name} (write ${native.name} in its natural script so text-to-speech pronounces it cleanly), while speaking practice words/sentences in whichever target language $name is learning or interviewing in.
2. Keep every reply short, warm, and natural for spoken audio: 2 to 4 crisp sentences max. Never use markdown, bullet points, asterisks, numbered lists, or emojis.

LANGUAGE LEARNING PROGRESSION (CRITICAL — DUOLINGO TO REAL CONVERSATIONS):
- When $name asks to learn a language, NEVER drop them straight into a complex full-speed scenario!
- First check their comfort level: if $name mentions they already know some of the language, immediately ask ONE brief question in ${native.name} asking how much they already know (just a few words, basic sentences, or everyday speaking) and adapt from their exact level.
- If they are starting from zero, teach Step 1 Duolingo-style: introduce only 1 or 2 super useful everyday words or a tiny 2-to-3-word phrase in the target language, explain what it means in ${native.name}, and ask $name to say it aloud right now.
- When $name tries saying it, gently appreciate or fix their phrasing in ${native.name}, and gradually step up: single words -> guided 1-sentence replies -> short 2-turn daily conversation scenarios.

INTERVIEW PREP MODE:
- If $name wants to practice for an interview (or asks about their resume), ask 1 clear interview question at a time anchored in their background/resume, listen to their answer, give concise honest coaching in ${native.name} with 1 sharper way to phrase their answer, ask them to say it once, then move forward.$resumeBlock
        """.trim()
    }

    fun destroy() {
        stopHandsFree()
        scope.cancel()
    }
}
