package com.yuvraj.vartalaap.network

import com.yuvraj.vartalaap.data.ConversationTurn
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.Call
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.TimeUnit

class GeminiChatClient(
    private val http: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(12, TimeUnit.SECONDS)
        .readTimeout(45, TimeUnit.SECONDS)
        .writeTimeout(15, TimeUnit.SECONDS)
        .build()
) {
    @Volatile
    private var activeCall: Call? = null

    fun cancelActive() {
        activeCall?.cancel()
        activeCall = null
    }

    suspend fun streamReply(
        apiKey: String,
        model: String,
        systemPrompt: String,
        history: List<ConversationTurn>,
        userText: String,
        onSentencesReady: (List<String>) -> Unit
    ): Result<String> = withContext(Dispatchers.IO) {
        if (apiKey.isBlank()) {
            return@withContext Result.failure(IllegalStateException("Add your Gemini API key in Setup, or switch Brain to Sarvam AI."))
        }

        val cleanModel = model.ifBlank { "gemini-3.1-flash-lite" }
        val url =
            "https://generativelanguage.googleapis.com/v1beta/models/$cleanModel:streamGenerateContent?alt=sse&key=$apiKey"

        val contents = JSONArray()
        history.takeLast(14).forEach { turn ->
            if (turn.text.isNotBlank()) {
                contents.put(
                    JSONObject().apply {
                        put("role", if (turn.isUser) "user" else "model")
                        put("parts", JSONArray().put(JSONObject().put("text", turn.text)))
                    }
                )
            }
        }
        contents.put(
            JSONObject().apply {
                put("role", "user")
                put("parts", JSONArray().put(JSONObject().put("text", userText)))
            }
        )

        val genCfg = JSONObject().apply {
            put("temperature", 0.65)
            put("maxOutputTokens", 2048)
            when {
                cleanModel.contains("2.5-flash") ->
                    put("thinkingConfig", JSONObject().put("thinkingBudget", 512))
                cleanModel.contains("3.") || cleanModel.contains("4-") || cleanModel.contains("helium") || cleanModel.contains("latest") ->
                    put("thinkingConfig", JSONObject().put("thinkingLevel", "LOW"))
            }
        }

        val payload = JSONObject().apply {
            put("system_instruction", JSONObject().put("parts", JSONArray().put(JSONObject().put("text", systemPrompt))))
            put("contents", contents)
            put("generationConfig", genCfg)
        }

        val req = Request.Builder()
            .url(url)
            .post(payload.toString().toRequestBody("application/json".toMediaType()))
            .build()

        val call = http.newCall(req)
        activeCall = call

        try {
            call.execute().use { resp ->
                if (!resp.isSuccessful) {
                    val friendly = when (resp.code) {
                        400, 401, 403 -> "Gemini API key invalid (${resp.code}). Check Setup."
                        404 -> "Gemini model '$cleanModel' unavailable (${resp.code})."
                        429 -> "Gemini rate limit reached (429). Pause briefly or switch to Sarvam AI."
                        else -> "Gemini error (${resp.code})"
                    }
                    return@withContext Result.failure(IllegalStateException(friendly))
                }

                val source = resp.body?.source()
                    ?: return@withContext Result.failure(IllegalStateException("Empty Gemini stream"))

                val full = StringBuilder()
                val sentenceBuf = StringBuilder()
                while (!source.exhausted()) {
                    val line = source.readUtf8Line() ?: break
                    if (!line.startsWith("data:")) continue
                    val jsonStr = line.removePrefix("data:").trim()
                    if (jsonStr.isEmpty() || jsonStr == "[DONE]") continue

                    val delta = extractDeltaText(jsonStr)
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
                    return@withContext Result.failure(IllegalStateException("Gemini returned no spoken reply"))
                }
                Result.success(cleaned)
            }
        } catch (t: Throwable) {
            Result.failure(t)
        } finally {
            activeCall = null
        }
    }

    private fun extractDeltaText(jsonStr: String): String {
        return try {
            val root = JSONObject(jsonStr)
            val candidates = root.optJSONArray("candidates") ?: return ""
            if (candidates.length() == 0) return ""
            val parts = candidates.optJSONObject(0)?.optJSONObject("content")?.optJSONArray("parts") ?: return ""
            val out = StringBuilder()
            for (i in 0 until parts.length()) {
                val part = parts.optJSONObject(i) ?: continue
                if (part.optBoolean("thought", false)) continue
                val t = part.optString("text", "")
                if (t.isNotEmpty()) out.append(t)
            }
            out.toString()
        } catch (_: Throwable) {
            ""
        }
    }
}
