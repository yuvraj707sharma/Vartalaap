package com.yuvraj.vartalaap.audio

import android.annotation.SuppressLint
import android.media.AudioFormat
import android.media.AudioRecord
import android.media.MediaRecorder
import android.media.audiofx.AcousticEchoCanceler
import android.media.audiofx.NoiseSuppressor
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.isActive
import kotlinx.coroutines.withContext
import java.io.ByteArrayOutputStream
import kotlin.math.sqrt

data class CaptureOutcome(
    val spokeAtAll: Boolean,
    val timedOutIdle: Boolean,
    val error: String? = null
)

class HandsFreeMicEngine {
    companion object {
        const val SAMPLE_RATE = 16_000
        private const val CHUNK_SAMPLES = 640
    }

    @SuppressLint("MissingPermission")
    suspend fun captureUtterance(
        silenceHangoverMs: Long,
        maxUtteranceMs: Long = 35_000L,
        maxIdleWaitMs: Long = 25_000L,
        onRms: (Float) -> Unit,
        onSpeechStart: (preRollPcm: ByteArray) -> Unit,
        onPcmChunk: (ByteArray) -> Unit
    ): CaptureOutcome = withContext(Dispatchers.IO) {
        val minBuf = AudioRecord.getMinBufferSize(
            SAMPLE_RATE,
            AudioFormat.CHANNEL_IN_MONO,
            AudioFormat.ENCODING_PCM_16BIT
        ).coerceAtLeast(CHUNK_SAMPLES * 4)

        var recorder = createRecorder(minBuf, MediaRecorder.AudioSource.VOICE_COMMUNICATION)
        if (recorder == null || recorder.state != AudioRecord.STATE_INITIALIZED) {
            recorder?.release()
            recorder = createRecorder(minBuf, MediaRecorder.AudioSource.MIC)
        }
        if (recorder == null || recorder.state != AudioRecord.STATE_INITIALIZED) {
            recorder?.release()
            return@withContext CaptureOutcome(
                spokeAtAll = false,
                timedOutIdle = false,
                error = "Could not open microphone on this device"
            )
        }

        val aec = runCatching {
            if (AcousticEchoCanceler.isAvailable()) {
                AcousticEchoCanceler.create(recorder.audioSessionId)?.apply { enabled = true }
            } else null
        }.getOrNull()

        val ns = runCatching {
            if (NoiseSuppressor.isAvailable()) {
                NoiseSuppressor.create(recorder.audioSessionId)?.apply { enabled = true }
            } else null
        }.getOrNull()

        val shortBuf = ShortArray(CHUNK_SAMPLES)
        val byteBuf = ByteArray(CHUNK_SAMPLES * 2)
        val preRoll = ArrayDeque<ByteArray>(10)

        try {
            recorder.startRecording()
            val startMs = System.currentTimeMillis()
            var noiseFloor = 220.0
            var noiseSamples = 0
            var speechStarted = false
            var speechStartMs = 0L
            var lastSpeechMs = 0L

            while (isActive) {
                val read = recorder.read(shortBuf, 0, shortBuf.size)
                if (read <= 0) continue

                var sumSq = 0.0
                for (i in 0 until read) {
                    val s = shortBuf[i].toInt()
                    sumSq += (s * s).toDouble()
                    byteBuf[i * 2] = (s and 0xFF).toByte()
                    byteBuf[i * 2 + 1] = ((s ushr 8) and 0xFF).toByte()
                }
                val rms = sqrt(sumSq / read)
                val norm = ((rms - 120.0) / 3400.0).toFloat().coerceIn(0f, 1f)
                onRms(norm)

                val outChunk = if (read == CHUNK_SAMPLES) byteBuf.copyOf() else byteBuf.copyOf(read * 2)
                val now = System.currentTimeMillis()

                if (noiseSamples < 7) {
                    noiseFloor = ((noiseFloor * noiseSamples) + rms) / (noiseSamples + 1)
                    noiseSamples++
                    if (preRoll.size >= 9) preRoll.removeFirst()
                    preRoll.addLast(outChunk)
                    continue
                }

                val speechThreshold = maxOf(noiseFloor * 2.55, 520.0).coerceAtMost(3200.0)

                if (rms >= speechThreshold) {
                    if (!speechStarted) {
                        speechStarted = true
                        speechStartMs = now
                        val preRollBytes = ByteArrayOutputStream().apply {
                            for (chunk in preRoll) write(chunk)
                            write(outChunk)
                        }.toByteArray()
                        preRoll.clear()
                        onSpeechStart(preRollBytes)
                    } else {
                        onPcmChunk(outChunk)
                    }
                    lastSpeechMs = now
                } else if (!speechStarted) {
                    if (preRoll.size >= 9) preRoll.removeFirst()
                    preRoll.addLast(outChunk)
                    noiseFloor = noiseFloor * 0.96 + rms * 0.04
                    if (now - startMs >= maxIdleWaitMs) {
                        return@withContext CaptureOutcome(spokeAtAll = false, timedOutIdle = true)
                    }
                } else {
                    onPcmChunk(outChunk)
                    val spokenDuration = lastSpeechMs - speechStartMs
                    val silentFor = now - lastSpeechMs
                    if (spokenDuration >= 360L && silentFor >= silenceHangoverMs) {
                        return@withContext CaptureOutcome(spokeAtAll = true, timedOutIdle = false)
                    }
                    if (now - speechStartMs >= maxUtteranceMs) {
                        return@withContext CaptureOutcome(spokeAtAll = true, timedOutIdle = false)
                    }
                }
            }

            CaptureOutcome(spokeAtAll = speechStarted, timedOutIdle = false)
        } catch (t: Throwable) {
            CaptureOutcome(spokeAtAll = false, timedOutIdle = false, error = t.message)
        } finally {
            runCatching { recorder.stop() }
            runCatching { aec?.release() }
            runCatching { ns?.release() }
            runCatching { recorder.release() }
            onRms(0f)
        }
    }

    @SuppressLint("MissingPermission")
    private fun createRecorder(bufferSize: Int, source: Int): AudioRecord? =
        runCatching {
            AudioRecord(
                source,
                SAMPLE_RATE,
                AudioFormat.CHANNEL_IN_MONO,
                AudioFormat.ENCODING_PCM_16BIT,
                bufferSize
            )
        }.getOrNull()
}
