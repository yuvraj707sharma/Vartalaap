package com.yuvraj.vartalaap.network

import android.util.Base64
import com.yuvraj.vartalaap.data.ConversationTurn
import com.yuvraj.vartalaap.data.VartalaapSettings
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import okhttp3.Call
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString.Companion.toByteString
import org.json.JSONArray
import org.json.JSONObject
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.net.URLEncoder
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicReference
import java.util.zip.ZipInputStream

class SarvamVoiceAndChatClient(
    private val http: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(12, TimeUnit.SECONDS)
        .readTimeout(45, TimeUnit.SECONDS)
        .writeTimeout(25, TimeUnit.SECONDS)
        .pingInterval(15, TimeUnit.SECONDS)
        .build()
) {
    @Volatile
    private var activeChatCall: Call? = null

    fun cancelActiveChat() {
        activeChatCall?.cancel()
        activeChatCall = null
    }

    class RealtimeSttSession(
        private val ws: WebSocket,
        private val latestTextRef: () -> String,
        private val finalDeferred: CompletableDeferred<String>,
        private val isClosed: AtomicBoolean
    ) {
        fun sendPcm(pcmBytes: ByteArray) {
            if (isClosed.get() || pcmBytes.isEmpty()) return
            ws.send(pcmBytes.toByteString(0, pcmBytes.size))
        }

        suspend fun flushAndAwaitFinal(timeoutMs: Long = 2400L): String {
            var awaited: String? = null
            if (!isClosed.get()) {
                ws.send("""{"event":"flush"}""")
                awaited = withTimeoutOrNull(timeoutMs) {
                    finalDeferred.await()
                }
            }
            val result = awaited?.ifBlank { latestTextRef() } ?: latestTextRef()
            close()
            return result.trim()
        }

        fun close() {
            if (isClosed.compareAndSet(false, true)) {
                ws.close(1000, "done")
            }
        }
    }

    fun openRealtimeStt(
        apiKey: String,
        languageCode: String,
        onError: (String) -> Unit
    ): RealtimeSttSession {
        val lang = languageCode.ifBlank { "en-IN" }
        val encLang = URLEncoder.encode(lang, "UTF-8")
        val url =
            "wss://api.sarvam.ai/speech-to-text-realtime/ws?model=saaras:v4&mode=codemix&language_code=$encLang&encoding=linear16&sample_rate=16000&stream_type=fast&endpointing=manual"

        val latestTranscript = AtomicReference("")
        val finalDeferred = CompletableDeferred<String>()
        val closed = AtomicBoolean(false)

        val req = Request.Builder()
            .url(url)
            .header("api-subscription-key", apiKey)
            .build()

        val ws = http.newWebSocket(
            req,
            object : WebSocketListener() {
                override fun onMessage(webSocket: WebSocket, text: String) {
                    try {
                        val obj = JSONObject(text)
                        val event = obj.optString("event", "")
                        val transcript = obj.optString("transcript", "").trim()
                        when (event) {
                            "transcript.partial" -> if (transcript.isNotEmpty()) latestTranscript.set(transcript)
                            "transcript.final" -> {
                                if (transcript.isNotEmpty()) latestTranscript.set(transcript)
                                if (!finalDeferred.isCompleted) finalDeferred.complete(latestTranscript.get())
                            }
                            "error" -> {
                                onError(obj.optString("message", "Sarvam STT error"))
                                if (!finalDeferred.isCompleted) finalDeferred.complete(latestTranscript.get())
                            }
                        }
                    } catch (_: Throwable) {
                    }
                }

                override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                    closed.set(true)
                    if (!finalDeferred.isCompleted) finalDeferred.complete(latestTranscript.get())
                    onError(t.message ?: "Sarvam STT failed (${response?.code ?: 0})")
                }

                override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                    closed.set(true)
                    if (!finalDeferred.isCompleted) finalDeferred.complete(latestTranscript.get())
                }
            }
        )

        return RealtimeSttSession(
            ws = ws,
            latestTextRef = { latestTranscript.get() },
            finalDeferred = finalDeferred,
            isClosed = closed
        )
    }

    suspend fun streamChatReply(
        apiKey: String,
        systemPrompt: String,
        history: List<ConversationTurn>,
        userText: String,
        onSentencesReady: (List<String>) -> Unit
    ): Result<String> = withContext(Dispatchers.IO) {
        if (apiKey.isBlank()) {
            return@withContext Result.failure(IllegalStateException("Missing Sarvam API key. Open Setup to add it."))
        }

        val msgs = JSONArray().apply {
            put(JSONObject().apply {
                put("role", "system")
                put("content", systemPrompt)
            })
            history.takeLast(14).forEach { turn ->
                if (turn.text.isNotBlank()) {
                    put(JSONObject().apply {
                        put("role", if (turn.isUser) "user" else "assistant")
                        put("content", turn.text)
                    })
                }
            }
            put(JSONObject().apply {
                put("role", "user")
                put("content", userText)
            })
        }

        val payload = JSONObject().apply {
            put("model", "sarvam-105b-conversations")
            put("messages", msgs)
            put("temperature", 0.65)
            put("max_tokens", 320)
            put("stream", true)
        }

        val req = Request.Builder()
            .url("https://api.sarvam.ai/v2/chat/completions")
            .header("api-subscription-key", apiKey)
            .post(payload.toString().toRequestBody("application/json".toMediaType()))
            .build()

        val call = http.newCall(req)
        activeChatCall = call

        try {
            call.execute().use { resp ->
                if (!resp.isSuccessful) {
                    val code = resp.code
                    val friendly = when (code) {
                        401, 403 -> "Sarvam API key rejected ($code). Check Setup."
                        429 -> "Sarvam rate limit reached (429). Please wait a moment."
                        else -> "Sarvam chat error ($code)"
                    }
                    return@withContext Result.failure(IllegalStateException(friendly))
                }

                val source = resp.body?.source()
                    ?: return@withContext Result.failure(IllegalStateException("Empty Sarvam stream"))

                val full = StringBuilder()
                val sentenceBuf = StringBuilder()

                while (!source.exhausted()) {
                    val line = source.readUtf8Line() ?: break
                    if (!line.startsWith("data:")) continue
                    val jsonStr = line.removePrefix("data:").trim()
                    if (jsonStr.isEmpty() || jsonStr == "[DONE]") continue

                    val delta = extractSarvamDelta(jsonStr)
                    if (delta.isEmpty()) continue
                    full.append(delta)
                    sentenceBuf.append(delta)
                    val completed = SentenceChunker.popCompleteSentences(sentenceBuf)
                    if (completed.isNotEmpty()) {
                        onSentencesReady(completed)
                    }
                }

                val tail = SentenceChunker.cleanForSpeech(sentenceBuf.toString())
                if (tail.isNotEmpty()) {
                    onSentencesReady(listOf(tail))
                }

                val cleaned = SentenceChunker.cleanForSpeech(full.toString())
                if (cleaned.isBlank()) {
                    return@withContext Result.failure(IllegalStateException("Sarvam returned no spoken reply"))
                }
                Result.success(cleaned)
            }
        } catch (t: Throwable) {
            Result.failure(t)
        } finally {
            activeChatCall = null
        }
    }

    private fun extractSarvamDelta(jsonStr: String): String {
        return try {
            val root = JSONObject(jsonStr)
            val choices = root.optJSONArray("choices") ?: return ""
            if (choices.length() == 0) return ""
            choices.optJSONObject(0)?.optJSONObject("delta")?.optString("content", "").orEmpty()
        } catch (_: Throwable) {
            ""
        }
    }

    suspend fun synthesizeSoftFemaleSpeech(
        apiKey: String,
        text: String,
        preferredNativeCode: String
    ): Result<ByteArray> = withContext(Dispatchers.IO) {
        val clean = text.trim()
        if (clean.isEmpty() || apiKey.isBlank()) {
            return@withContext Result.failure(IllegalArgumentException("Missing TTS params"))
        }

        val (langCode, speaker) = pickFemaleVoiceForText(clean, preferredNativeCode)
        val done = CompletableDeferred<Result<ByteArray>>()
        val audioOut = ByteArrayOutputStream()

        val req = Request.Builder()
            .url("wss://api.sarvam.ai/text-to-speech/ws?model=bulbul:v4-flash&send_completion_event=true")
            .header("api-subscription-key", apiKey)
            .build()

        val ws = http.newWebSocket(
            req,
            object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    val cfg = JSONObject().apply {
                        put("type", "config")
                        put(
                            "data",
                            JSONObject().apply {
                                put("language_code", langCode)
                                put("speaker", speaker)
                                put("speech_sample_rate", 22050)
                                put("output_audio_codec", "mp3")
                                put("pace", 0.96)
                                put("pitch", 0.05)
                                put("enable_preprocessing", true)
                            }
                        )
                    }
                    val txt = JSONObject().apply {
                        put("type", "text")
                        put("data", JSONObject().put("text", clean))
                    }
                    webSocket.send(cfg.toString())
                    webSocket.send(txt.toString())
                    webSocket.send("""{"type":"flush"}""")
                }

                override fun onMessage(webSocket: WebSocket, textMsg: String) {
                    try {
                        val root = JSONObject(textMsg)
                        val type = root.optString("type", "")
                        val data = root.optJSONObject("data")
                        when (type) {
                            "audio" -> {
                                val b64 = data?.optString("audio", "").orEmpty()
                                if (b64.isNotEmpty()) {
                                    audioOut.write(Base64.decode(b64, Base64.DEFAULT))
                                }
                            }
                            "event" -> {
                                if (data?.optString("event_type", "") == "final" && !done.isCompleted) {
                                    val bytes = audioOut.toByteArray()
                                    done.complete(
                                        if (bytes.isNotEmpty()) Result.success(bytes)
                                        else Result.failure(IllegalStateException("Empty TTS stream"))
                                    )
                                    webSocket.close(1000, "done")
                                }
                            }
                        }
                    } catch (_: Throwable) {
                    }
                }

                override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                    if (!done.isCompleted) {
                        val bytes = audioOut.toByteArray()
                        done.complete(
                            if (bytes.isNotEmpty()) Result.success(bytes)
                            else Result.failure(t)
                        )
                    }
                }

                override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                    if (!done.isCompleted) {
                        val bytes = audioOut.toByteArray()
                        done.complete(
                            if (bytes.isNotEmpty()) Result.success(bytes)
                            else Result.failure(IllegalStateException("TTS closed early"))
                        )
                    }
                }
            }
        )

        val res = withTimeoutOrNull(14_000L) { done.await() }
        if (res == null) {
            ws.close(1000, "timeout")
            val partial = audioOut.toByteArray()
            if (partial.isNotEmpty()) Result.success(partial)
            else Result.failure(IllegalStateException("Sarvam TTS timed out"))
        } else {
            res
        }
    }

    suspend fun parseResumeDocument(
        apiKey: String,
        fileName: String,
        bytes: ByteArray
    ): Result<String> = withContext(Dispatchers.IO) {
        val lower = fileName.lowercase()
        if (lower.endsWith(".txt") || lower.endsWith(".md") || lower.endsWith(".csv")) {
            val txt = String(bytes, Charsets.UTF_8).trim().take(4500)
            return@withContext if (txt.isNotBlank()) Result.success(txt)
            else Result.failure(IllegalStateException("File was empty"))
        }

        if (apiKey.isBlank()) {
            return@withContext Result.failure(
                IllegalStateException("Add your Sarvam API key first to parse PDF/document resumes (or upload a .txt file)")
            )
        }

        val mp = MultipartBody.Builder()
            .setType(MultipartBody.FORM)
            .addFormDataPart(
                "file",
                fileName.ifBlank { "resume.pdf" },
                bytes.toRequestBody("application/octet-stream".toMediaType())
            )
            .addFormDataPart("language", "en-IN")
            .addFormDataPart("output_format", "md")
            .build()

        val startReq = Request.Builder()
            .url("https://api.sarvam.ai/doc-ai/v1/job/parse")
            .header("api-subscription-key", apiKey)
            .post(mp)
            .build()

        try {
            val jobId = http.newCall(startReq).execute().use { resp ->
                val raw = resp.body?.string().orEmpty()
                if (!resp.isSuccessful) {
                    return@withContext Result.failure(IllegalStateException("Resume parse error (${resp.code})"))
                }
                JSONObject(raw).optString("job_id", "").trim()
            }
            if (jobId.isBlank()) {
                return@withContext Result.failure(IllegalStateException("Missing Document AI job id"))
            }

            var status = "pending"
            for (i in 0 until 32) {
                delay(450)
                val stReq = Request.Builder()
                    .url("https://api.sarvam.ai/doc-ai/v1/job/$jobId/status")
                    .header("api-subscription-key", apiKey)
                    .get()
                    .build()
                val st = runCatching {
                    http.newCall(stReq).execute().use { r ->
                        JSONObject(r.body?.string().orEmpty()).optString("status", "")
                    }
                }.getOrDefault("")
                if (st.isNotBlank()) status = st
                if (status == "completed" || status == "partially_completed") break
                if (status == "failed" || status == "rejected") {
                    return@withContext Result.failure(IllegalStateException("Resume parse $status"))
                }
            }
            if (status != "completed" && status != "partially_completed") {
                return@withContext Result.failure(IllegalStateException("Resume parsing timed out — try a smaller PDF or .txt"))
            }

            val dlReq = Request.Builder()
                .url("https://api.sarvam.ai/doc-ai/v1/job/$jobId/download-url")
                .header("api-subscription-key", apiKey)
                .get()
                .build()
            val dlUrl = http.newCall(dlReq).execute().use { r ->
                JSONObject(r.body?.string().orEmpty()).optString("url", "")
            }
            if (dlUrl.isBlank()) {
                return@withContext Result.failure(IllegalStateException("Missing parsed resume download link"))
            }

            val zipBytes = http.newCall(Request.Builder().url(dlUrl).get().build()).execute().use { r ->
                r.body?.bytes() ?: ByteArray(0)
            }
            val extracted = extractTextFromDocZip(zipBytes).take(4500)
            if (extracted.isBlank()) {
                return@withContext Result.failure(IllegalStateException("Could not read text from resume"))
            }
            Result.success(extracted)
        } catch (t: Throwable) {
            Result.failure(t)
        }
    }

    private fun extractTextFromDocZip(zipBytes: ByteArray): String {
        val sb = StringBuilder()
        runCatching {
            ZipInputStream(ByteArrayInputStream(zipBytes)).use { zis ->
                while (true) {
                    val entry = zis.nextEntry ?: break
                    val name = entry.name.lowercase()
                    if (!entry.isDirectory && (name.endsWith(".md") || name.endsWith(".txt"))) {
                        sb.append(zis.readBytes().toString(Charsets.UTF_8)).append("\n")
                    }
                    zis.closeEntry()
                }
            }
        }
        return sb.toString().replace(Regex("\\s+"), " ").trim()
    }

    companion object {
        fun pickFemaleVoiceForText(text: String, preferredNativeCode: String): Pair<String, String> {
            for (ch in text) {
                when (ch) {
                    in '\u0900'..'\u097F' -> {
                        val code = if (preferredNativeCode == "mr-IN") "mr-IN" else "hi-IN"
                        return code to VartalaapSettings.findLanguage(code).femaleSpeaker
                    }
                    in '\u0980'..'\u09FF' -> return "bn-IN" to VartalaapSettings.findLanguage("bn-IN").femaleSpeaker
                    in '\u0B80'..'\u0BFF' -> return "ta-IN" to VartalaapSettings.findLanguage("ta-IN").femaleSpeaker
                    in '\u0C00'..'\u0C7F' -> return "te-IN" to VartalaapSettings.findLanguage("te-IN").femaleSpeaker
                    in '\u0A80'..'\u0AFF' -> return "gu-IN" to VartalaapSettings.findLanguage("gu-IN").femaleSpeaker
                    in '\u0C80'..'\u0CFF' -> return "kn-IN" to VartalaapSettings.findLanguage("kn-IN").femaleSpeaker
                    in '\u0D00'..'\u0D7F' -> return "ml-IN" to VartalaapSettings.findLanguage("ml-IN").femaleSpeaker
                    in '\u0A00'..'\u0A7F' -> return "pa-IN" to VartalaapSettings.findLanguage("pa-IN").femaleSpeaker
                    in '\u0B00'..'\u0B7F' -> return "od-IN" to VartalaapSettings.findLanguage("od-IN").femaleSpeaker
                }
            }
            val enSpec = VartalaapSettings.findLanguage("en-IN")
            return enSpec.code to enSpec.femaleSpeaker
        }
    }
}
