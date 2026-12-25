const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

let sharedAudio = null;
let currentBlobUrl = null;
let playSeq = 0;

// Tiny in-memory cache so scene greetings play instantaneously (<50ms) on pin tap.
const audioCache = new Map();
const MAX_CACHE_ENTRIES = 24;

function cacheKey({ text, role, languageCode, sceneId }) {
  return `${role || 'npc'}|${sceneId || ''}|${languageCode || ''}|${text}`;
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

export async function prefetchVoice({ text, role = 'npc', languageCode = 'en-IN', sceneId }) {
  if (!text || !text.trim()) return;
  const key = cacheKey({ text, role, languageCode, sceneId });
  if (audioCache.has(key)) return;

  try {
    const res = await fetch(`${API_BASE}/api/tts`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ text, role, languageCode, sceneId }),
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
    audio.onended = () => resolve('ended');
    audio.onerror = () => resolve('error');
    audio.src = blobUrl;
    audio.play().catch((err) => {
      playErrReason = `autoplay_or_play_error:${err?.name || 'error'}`;
      resolve('blocked');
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
  if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
    window.speechSynthesis.cancel();
    const utter = new SpeechSynthesisUtterance(text);
    utter.lang = languageCode || (role === 'tutor' ? 'hi-IN' : 'en-IN');
    utter.rate = role === 'tutor' ? 1.0 : 1.02;
    utter.onend = () => onEnd?.();
    utter.onerror = () => onEnd?.();
    window.speechSynthesis.speak(utter);
    return { engine: 'browser', reason };
  }
  setTimeout(() => onEnd?.(), 1400);
  return { engine: 'none', reason };
}

export async function playVoice({
  text,
  role = 'npc',
  languageCode,
  sceneId,
  onStart,
  onEnd,
}) {
  if (!text || !text.trim()) return { engine: 'none' };

  const key = cacheKey({ text, role, languageCode, sceneId });
  const cached = audioCache.get(key);
  if (cached) {
    return playAudioBase64({
      base64: cached.base64,
      mimeType: cached.mimeType,
      speaker: cached.speaker,
      model: cached.model,
      fallbackText: text,
      role,
      languageCode,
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
      body: JSON.stringify({ text, role, languageCode, sceneId }),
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
        audio.onended = () => resolve('ended');
        audio.onerror = () => resolve('error');
        audio.src = blobUrl;
        audio.play().catch((err) => {
          fallbackReason = `autoplay_or_play_error:${err?.name || 'error'}`;
          resolve('blocked');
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
