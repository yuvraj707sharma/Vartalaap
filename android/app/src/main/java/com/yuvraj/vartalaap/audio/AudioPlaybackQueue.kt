package com.yuvraj.vartalaap.audio

import android.app.NotificationManager
import android.content.Context
import android.media.AudioAttributes
import android.media.AudioFocusRequest
import android.media.AudioManager
import android.media.MediaPlayer
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import java.io.File
import java.util.concurrent.atomic.AtomicInteger
import kotlin.coroutines.resume

class AudioPlaybackQueue(private val context: Context) {
    private val audioManager = context.getSystemService(Context.AUDIO_SERVICE) as AudioManager
    private var focusRequest: AudioFocusRequest? = null

    @Volatile
    private var currentPlayer: MediaPlayer? = null

    private var queueChannel = Channel<Deferred<ByteArray?>>(Channel.UNLIMITED)
    private var consumerJob: Job? = null
    private var allDoneSignal: CompletableDeferred<Unit>? = null
    private val pendingCounter = AtomicInteger(0)

    @Volatile
    private var generationCompleted = false

    fun beginTurn(scope: CoroutineScope, onPlayingStart: () -> Unit): CompletableDeferred<Unit> {
        stopAll()
        requestAudioFocus()
        pendingCounter.set(0)
        generationCompleted = false
        val done = CompletableDeferred<Unit>()
        allDoneSignal = done
        val ch = Channel<Deferred<ByteArray?>>(Channel.UNLIMITED)
        queueChannel = ch

        var notifiedStart = false
        consumerJob = scope.launch(Dispatchers.IO) {
            try {
                for (item in ch) {
                    val bytes = runCatching { item.await() }.getOrNull()
                    if (bytes != null && bytes.isNotEmpty()) {
                        if (!notifiedStart) {
                            notifiedStart = true
                            withContext(Dispatchers.Main) { onPlayingStart() }
                        }
                        playBytesBlocking(bytes)
                    }
                    if (pendingCounter.decrementAndGet() <= 0 && generationCompleted) {
                        break
                    }
                }
            } finally {
                abandonAudioFocus()
                if (!done.isCompleted) {
                    done.complete(Unit)
                }
            }
        }
        return done
    }

    fun enqueueAudioFuture(future: Deferred<ByteArray?>) {
        pendingCounter.incrementAndGet()
        queueChannel.trySend(future)
    }

    fun markNoMoreSentences() {
        generationCompleted = true
        queueChannel.close()
        if (pendingCounter.get() <= 0) {
            allDoneSignal?.complete(Unit)
        }
    }

    fun stopAll() {
        generationCompleted = true
        queueChannel.close()
        consumerJob?.cancel()
        consumerJob = null
        val p = currentPlayer
        currentPlayer = null
        runCatching {
            if (p?.isPlaying == true) p.stop()
        }
        runCatching { p?.release() }
        allDoneSignal?.let {
            if (!it.isCompleted) it.complete(Unit)
        }
        allDoneSignal = null
        abandonAudioFocus()
    }

    private suspend fun playBytesBlocking(bytes: ByteArray) {
        val tempFile = withContext(Dispatchers.IO) {
            File.createTempFile("vartalaap_tts_", ".mp3", context.cacheDir).apply {
                writeBytes(bytes)
            }
        }
        try {
            withTimeoutOrNull(25_000L) {
                withContext(Dispatchers.Main.immediate) {
                    suspendCancellableCoroutine<Unit> { cont ->
                        val mp = MediaPlayer()
                        currentPlayer = mp

                        cont.invokeOnCancellation {
                            runCatching { if (mp.isPlaying) mp.stop() }
                            runCatching { mp.release() }
                            if (currentPlayer === mp) currentPlayer = null
                        }

                        try {
                            mp.setAudioAttributes(
                                AudioAttributes.Builder()
                                    .setUsage(AudioAttributes.USAGE_MEDIA)
                                    .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
                                    .build()
                            )
                            mp.setDataSource(tempFile.absolutePath)
                            mp.setOnPreparedListener { it.start() }
                            mp.setOnCompletionListener {
                                runCatching { it.release() }
                                if (currentPlayer === it) currentPlayer = null
                                if (cont.isActive) cont.resume(Unit)
                            }
                            mp.setOnErrorListener { player, _, _ ->
                                runCatching { player.release() }
                                if (currentPlayer === player) currentPlayer = null
                                if (cont.isActive) cont.resume(Unit)
                                true
                            }
                            mp.prepareAsync()
                        } catch (_: Throwable) {
                            runCatching { mp.release() }
                            if (currentPlayer === mp) currentPlayer = null
                            if (cont.isActive) cont.resume(Unit)
                        }
                    }
                }
            }
        } finally {
            withContext(Dispatchers.IO) { runCatching { tempFile.delete() } }
        }
    }

    private fun requestAudioFocus() {
        val attrs = AudioAttributes.Builder()
            .setUsage(AudioAttributes.USAGE_MEDIA)
            .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
            .build()
        val req = AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT_MAY_DUCK)
            .setAudioAttributes(attrs)
            .build()
        focusRequest = req
        audioManager.requestAudioFocus(req)
    }

    private fun abandonAudioFocus() {
        focusRequest?.let { audioManager.abandonAudioFocusRequest(it) }
        focusRequest = null
    }

    companion object {
        data class DndAudioStatus(
            val isDndOn: Boolean,
            val isMediaMuted: Boolean,
            val message: String?
        )

        fun inspectDndAudioStatus(context: Context): DndAudioStatus {
            val nm = context.getSystemService(Context.NOTIFICATION_SERVICE) as? NotificationManager
            val am = context.getSystemService(Context.AUDIO_SERVICE) as? AudioManager
            val filter = nm?.currentInterruptionFilter ?: NotificationManager.INTERRUPTION_FILTER_ALL
            val dndOn = filter != NotificationManager.INTERRUPTION_FILTER_ALL
            val streamMuted = am?.isStreamMute(AudioManager.STREAM_MUSIC) == true
            val volZero = (am?.getStreamVolume(AudioManager.STREAM_MUSIC) ?: 1) <= 0
            val policyBlocksMedia = if (filter == NotificationManager.INTERRUPTION_FILTER_PRIORITY) {
                val cats = nm?.notificationPolicy?.priorityCategories ?: NotificationManager.Policy.PRIORITY_CATEGORY_MEDIA
                (cats and NotificationManager.Policy.PRIORITY_CATEGORY_MEDIA) == 0
            } else {
                filter == NotificationManager.INTERRUPTION_FILTER_NONE ||
                    filter == NotificationManager.INTERRUPTION_FILTER_ALARMS
            }

            return when {
                dndOn && (streamMuted || policyBlocksMedia) -> DndAudioStatus(
                    isDndOn = true,
                    isMediaMuted = true,
                    message = "DND is muting Media audio — switch DND to Priority (Media on)"
                )
                volZero -> DndAudioStatus(
                    isDndOn = dndOn,
                    isMediaMuted = true,
                    message = "Media volume is 0 — raise volume to hear replies"
                )
                dndOn -> DndAudioStatus(
                    isDndOn = true,
                    isMediaMuted = false,
                    message = "DND Active • Media Ready"
                )
                else -> DndAudioStatus(false, false, null)
            }
        }
    }
}
