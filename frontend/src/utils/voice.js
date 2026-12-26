const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

let sharedAudio = null;
let currentBlobUrl = null;
let playSeq = 0;
let cancelPendingResolve = null;

// Tiny in-memory cache so scene greetings play instantaneously (<50ms) on pin tap.
const audioCache = new Map();
const MAX_CACHE_ENTRIES = 24;

function cacheKey({
  text,
  role,
  languageCode,
  sceneId,
  speakerGender,
  targetLang,
  nativeLang,
  clonedVoiceId,
  useVoiceClone,
}) {
  const cloneKey = useVoiceClone && clonedVoiceId && (role === 'tutor' || role === 'clone_preview') ? clonedVoiceId : '';
  return `${role || 'npc'}|${cloneKey}|${sceneId || ''}|${speakerGender || ''}|${targetLang || ''}|${nativeLang || ''}|${languageCode || ''}|${text}`;
}

function saveToCache(key, entry) {
  if (audioCache.size >= MAX_CACHE_ENTRIES) {
    const firstKey = audioCache.keys().next().value;
    audioCache.delete(firstKey);
  }
  audioCache.set(key, entry);
}

function getSharedAudio() {
  if (typeof Audio === 'undefined') return null;
  if (!sharedAudio) {
    sharedAudio = new Audio();
    sharedAudio.preload = 'auto';
  }
  return sharedAudio;
}

export function stopVoice() {
  playSeq += 1;
  if (cancelPendingResolve) {
    const fn = cancelPendingResolve;
    cancelPendingResolve = null;
    fn('cancelled');
  }
  if (sharedAudio) {
    try {
      sharedAudio.pause();
      sharedAudio.removeAttribute('src');
    } catch {
      // ignore
    }
  }
  if (currentBlobUrl) {
    URL.revokeObjectURL(currentBlobUrl);
    currentBlobUrl = null;
  }
  if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
    window.speechSynthesis.cancel();
  }
}

export function unlockVoiceAudio() {
  const audio = getSharedAudio();
  if (!audio) return;
  try {
    if (audio.paused && !audio.src) {
      audio.src =
        'data:audio/wav;base64,UklGRiQAAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQAAAAA=';
      const p = audio.play();
      if (p && typeof p.catch === 'function') p.catch(() => {});
    }
  } catch {
    // ignore
  }
}

function base64ToBlobUrl(base64, mimeType = 'audio/mpeg') {
  const bin = atob(base64);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i += 1) {
    bytes[i] = bin.charCodeAt(i);
  }
  const blob = new Blob([bytes], { type: mimeType });
  return URL.createObjectURL(blob);
}

export async function prefetchVoice({
  text,
  role = 'npc',
  languageCode,
  sceneId,
  nativeLang,
  targetLang,
  speakerGender,
  speakerRole,
}) {
  if (!text || !text.trim()) return;
  const resolvedLang = languageCode || (role === 'tutor' ? nativeLang || 'hi-IN' : targetLang || 'en-IN');
  const key = cacheKey({ text, role, languageCode: resolvedLang, sceneId, speakerGender, targetLang, nativeLang });
  if (audioCache.has(key)) return;

  try {
    const res = await fetch(`${API_BASE}/api/tts`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        text,
        role,
        languageCode: resolvedLang,
        sceneId,
        coachLang: nativeLang || (role === 'tutor' ? resolvedLang : undefined),
        nativeLang,
        targetLang,
        speakerGender,
        speakerRole,
      }),
    });
    const data = await res.json();
    if (data?.audioBase64) {
      saveToCache(key, {
        base64: data.audioBase64,
        mimeType: data.mimeType || 'audio/mpeg',
        speaker: data.speaker,
        model: data.model,
      });
    }
  } catch {
    // Prefetch is best-effort
  }
}

export async function playAudioBase64({
  base64,
  mimeType = 'audio/mpeg',
  speaker = '',
  model = 'bulbul:v4-flash',
  fallbackText = '',
  role = 'npc',
  languageCode,
  onStart,
  onEnd,
}) {
  if (!base64) {
    if (fallbackText) {
      return playBrowserSpeech(fallbackText, role, languageCode, onStart, onEnd, 'empty_base64');
    }
    onEnd?.();
    return { engine: 'none' };
  }

  stopVoice();
  const seq = playSeq;
  onStart?.();

  const audio = getSharedAudio();
  if (!audio) {
    onEnd?.();
    return { engine: 'none' };
  }

  const blobUrl = base64ToBlobUrl(base64, mimeType);
  currentBlobUrl = blobUrl;

  let playErrReason = '';
  await new Promise((resolve) => {
    let settled = false;
    const finish = (tag) => {
      if (settled) return;
      settled = true;
      clearTimeout(safetyTimer);
      if (cancelPendingResolve === finish) cancelPendingResolve = null;
      resolve(tag);
    };
    const safetyTimer = setTimeout(() => finish('timeout'), 18000);
    cancelPendingResolve = finish;
    audio.onended = () => finish('ended');
    audio.onerror = () => finish('error');
    audio.src = blobUrl;
    audio.play().catch((err) => {
      playErrReason = `autoplay_or_play_error:${err?.name || 'error'}`;
      finish('blocked');
    });
  });

  if (seq !== playSeq) return { engine: 'cancelled' };

  if (currentBlobUrl === blobUrl) {
    URL.revokeObjectURL(blobUrl);
    currentBlobUrl = null;
  }

  if (!playErrReason) {
    onEnd?.();
    if (speaker) {
      console.debug(`[Vartalaap Voice] Sarvam ${model} (${speaker})`);
    }
    return { engine: 'sarvam', speaker, model };
  }

  console.warn('[Vartalaap Voice] Playback blocked/failed:', playErrReason);
  if (fallbackText) {
    return playBrowserSpeech(fallbackText, role, languageCode, null, onEnd, playErrReason);
  }
  onEnd?.();
  return { engine: 'none', reason: playErrReason };
}

function playBrowserSpeech(text, role, languageCode, onStart, onEnd, reason = '') {
  onStart?.();
  const estMs = Math.min(4800, Math.max(1200, (text || '').length * 42));
  return new Promise((resolve) => {
    let done = false;
    const finish = (engineLabel) => {
      if (done) return;
      done = true;
      clearTimeout(timer);
      if (cancelPendingResolve === finishCancel) cancelPendingResolve = null;
      onEnd?.();
      resolve({ engine: engineLabel, reason });
    };
    const finishCancel = () => finish('cancelled');
    cancelPendingResolve = finishCancel;
    const timer = setTimeout(() => finish('browser'), estMs);

    if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
      try {
        window.speechSynthesis.cancel();
        const utter = new SpeechSynthesisUtterance(text);
        utter.lang = languageCode || (role === 'tutor' ? 'hi-IN' : 'en-IN');
        utter.rate = role === 'tutor' ? 1.0 : 1.02;
        utter.onend = () => finish('browser');
        utter.onerror = () => finish('browser');
        window.speechSynthesis.speak(utter);
        return;
      } catch {
        // Fallback timer handles resolution cleanly
      }
    }
  });
}

export async function playVoice({
  text,
  role = 'npc',
  languageCode,
  sceneId,
  nativeLang,
  targetLang,
  speakerGender,
  speakerRole,
  clonedVoiceId,
  useVoiceClone,
  onStart,
  onEnd,
}) {
  if (!text || !text.trim()) return { engine: 'none' };

  const resolvedLang = languageCode || (role === 'tutor' ? nativeLang || 'hi-IN' : targetLang || 'en-IN');
  const key = cacheKey({
    text,
    role,
    languageCode: resolvedLang,
    sceneId,
    speakerGender,
    targetLang,
    nativeLang,
    clonedVoiceId,
    useVoiceClone,
  });
  const cached = audioCache.get(key);
  if (cached) {
    return playAudioBase64({
      base64: cached.base64,
      mimeType: cached.mimeType,
      speaker: cached.speaker,
      model: cached.model,
      fallbackText: text,
      role,
      languageCode: resolvedLang,
      onStart,
      onEnd,
    });
  }

  stopVoice();
  const seq = playSeq;
  onStart?.();

  let fallbackReason = '';
  try {
    const res = await fetch(`${API_BASE}/api/tts`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        text,
        role,
        languageCode: resolvedLang,
        sceneId,
        coachLang: nativeLang || (role === 'tutor' ? resolvedLang : undefined),
        nativeLang,
        targetLang,
        speakerGender,
        speakerRole,
        clonedVoiceId: clonedVoiceId || undefined,
        useVoiceClone: Boolean(useVoiceClone),
      }),
    });
    const data = await res.json();
    if (seq !== playSeq) return { engine: 'cancelled' };

    if (data?.audioBase64) {
      const mimeType = data.mimeType || 'audio/mpeg';
      saveToCache(key, {
        base64: data.audioBase64,
        mimeType,
        speaker: data.speaker,
        model: data.model,
      });

      const audio = getSharedAudio();
      if (!audio) {
        onEnd?.();
        return { engine: 'none' };
      }

      const blobUrl = base64ToBlobUrl(data.audioBase64, mimeType);
      currentBlobUrl = blobUrl;

      await new Promise((resolve) => {
        let settled = false;
        const finish = (tag) => {
          if (settled) return;
          settled = true;
          clearTimeout(safetyTimer);
          if (cancelPendingResolve === finish) cancelPendingResolve = null;
          resolve(tag);
        };
        const safetyTimer = setTimeout(() => finish('timeout'), 18000);
        cancelPendingResolve = finish;
        audio.onended = () => finish('ended');
        audio.onerror = () => finish('error');
        audio.src = blobUrl;
        audio.play().catch((err) => {
          fallbackReason = `autoplay_or_play_error:${err?.name || 'error'}`;
          finish('blocked');
        });
      });

      if (seq !== playSeq) return { engine: 'cancelled' };

      if (currentBlobUrl === blobUrl) {
        URL.revokeObjectURL(blobUrl);
        currentBlobUrl = null;
      }

      if (!fallbackReason) {
        onEnd?.();
        console.debug(`[Vartalaap Voice] Sarvam ${data.model} (${data.speaker})`);
        return { engine: 'sarvam', speaker: data.speaker, model: data.model };
      }
      console.warn('[Vartalaap Voice] Playback failed:', fallbackReason);
    } else {
      fallbackReason = data?.reason || 'fallback_flag';
      console.warn('[Vartalaap Voice] Backend returned fallbackSpeech:', fallbackReason);
    }
  } catch (err) {
    fallbackReason = err?.message || 'fetch_failed';
    console.warn('[Vartalaap Voice] /api/tts request failed:', fallbackReason);
  }

  if (seq !== playSeq) return { engine: 'cancelled' };
  return playBrowserSpeech(text, role, languageCode, null, onEnd, fallbackReason);
}

/**
 * Progressive MP3 chunk player: plays streamed Sarvam audio_chunk frames
 * via MediaSource on browsers supporting audio/mpeg MSE, or joins chunks cleanly on finish.
 */
export function createStreamingMp3Player({ fallbackText = '', role = 'npc', languageCode = 'en-IN', onStart, onEnd } = {}) {
  stopVoice();
  const seq = playSeq;
  const fallbackChunks = [];
  let started = false;
  let finished = false;
  let mediaSource = null;
  let sourceBuffer = null;
  const queue = [];
  let mseFailed = false;

  const canUseMSE =
    typeof MediaSource !== 'undefined' &&
    typeof MediaSource.isTypeSupported === 'function' &&
    MediaSource.isTypeSupported('audio/mpeg');

  let audio = null;
  let objectUrl = null;

  const decodeChunk = (b64) => {
    const bin = atob(b64);
    const bytes = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i += 1) {
      bytes[i] = bin.charCodeAt(i);
    }
    return bytes;
  };

  const flushQueue = () => {
    if (!sourceBuffer || sourceBuffer.updating || mseFailed) return;
    if (queue.length > 0) {
      try {
        sourceBuffer.appendBuffer(queue.shift());
      } catch {
        mseFailed = true;
      }
      return;
    }
    if (finished && mediaSource && mediaSource.readyState === 'open') {
      try {
        mediaSource.endOfStream();
      } catch {
        // ignore
      }
    }
  };

  if (canUseMSE) {
    mediaSource = new MediaSource();
    audio = getSharedAudio();
    if (audio) {
      objectUrl = URL.createObjectURL(mediaSource);
      currentBlobUrl = objectUrl;
      audio.onended = () => {
        if (seq === playSeq) onEnd?.();
      };
      audio.onerror = () => {
        if (seq === playSeq) onEnd?.();
      };
      mediaSource.addEventListener('sourceopen', () => {
        if (seq !== playSeq) return;
        try {
          sourceBuffer = mediaSource.addSourceBuffer('audio/mpeg');
          sourceBuffer.addEventListener('updateend', flushQueue);
          flushQueue();
        } catch {
          mseFailed = true;
        }
      });
      audio.src = objectUrl;
    }
  }

  return {
    pushChunk(b64) {
      if (!b64 || seq !== playSeq) return;
      const bytes = decodeChunk(b64);
      fallbackChunks.push(bytes);

      if (!started) {
        started = true;
        onStart?.();
        if (audio && canUseMSE && !mseFailed) {
          audio.play().catch(() => {
            mseFailed = true;
          });
        }
      }

      if (canUseMSE && !mseFailed) {
        queue.push(bytes);
        flushQueue();
      }
    },
    finish() {
      if (seq !== playSeq) return;
      finished = true;
      if (canUseMSE && !mseFailed) {
        flushQueue();
        return;
      }
      if (fallbackChunks.length === 0) {
        if (fallbackText) {
          playBrowserSpeech(fallbackText, role, languageCode, onStart, onEnd, 'empty_stream');
        } else {
          onEnd?.();
        }
        return;
      }
      const total = fallbackChunks.reduce((acc, c) => acc + c.length, 0);
      const merged = new Uint8Array(total);
      let offset = 0;
      for (const c of fallbackChunks) {
        merged.set(c, offset);
        offset += c.length;
      }
      const blob = new Blob([merged], { type: 'audio/mpeg' });
      const url = URL.createObjectURL(blob);
      currentBlobUrl = url;
      const targetAudio = getSharedAudio();
      if (!targetAudio) {
        onEnd?.();
        return;
      }
      targetAudio.onended = () => onEnd?.();
      targetAudio.onerror = () => onEnd?.();
      targetAudio.src = url;
      targetAudio.play().catch(() => {
        if (fallbackText) {
          playBrowserSpeech(fallbackText, role, languageCode, null, onEnd, 'stream_play_blocked');
        } else {
          onEnd?.();
        }
      });
    },
  };
}
