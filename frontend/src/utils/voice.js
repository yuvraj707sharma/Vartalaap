const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

let sharedAudio = null;
let currentBlobUrl = null;
let playSeq = 0;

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
      // Tiny silent WAV (44-byte header) so the browser unlocks this <audio> element on user gesture.
      audio.src =
        'data:audio/wav;base64,UklGRiQAAABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YQAAAAA=';
      const p = audio.play();
      if (p && typeof p.catch === 'function') p.catch(() => {});
    }
  } catch {
    // ignore
  }
}

function base64ToWavBlobUrl(base64) {
  const bin = atob(base64);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i += 1) {
    bytes[i] = bin.charCodeAt(i);
  }
  const blob = new Blob([bytes], { type: 'audio/wav' });
  return URL.createObjectURL(blob);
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
      const audio = getSharedAudio();
      if (!audio) {
        onEnd?.();
        return { engine: 'none' };
      }

      const blobUrl = base64ToWavBlobUrl(data.audioBase64);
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

      if (seq === playSeq && !fallbackReason) {
        if (currentBlobUrl === blobUrl) {
          URL.revokeObjectURL(blobUrl);
          currentBlobUrl = null;
        }
        onEnd?.();
        console.debug(`[Vartalaap Voice] Sarvam ${data.model} (${data.speaker})`);
        return { engine: 'sarvam', speaker: data.speaker, model: data.model };
      }
      if (fallbackReason) {
        console.warn('[Vartalaap Voice] Sarvam audio fetched but playback failed:', fallbackReason);
      }
    } else {
      fallbackReason = data?.reason || 'fallback_flag';
      console.warn('[Vartalaap Voice] Backend returned fallbackSpeech:', fallbackReason);
    }
  } catch (err) {
    fallbackReason = err?.message || 'fetch_failed';
    console.warn('[Vartalaap Voice] /api/tts request failed:', fallbackReason);
  }

  if (seq !== playSeq) return { engine: 'cancelled' };

  if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
    window.speechSynthesis.cancel();
    const utter = new SpeechSynthesisUtterance(text);
    utter.lang = languageCode || (role === 'tutor' ? 'hi-IN' : 'en-IN');
    utter.rate = role === 'tutor' ? 0.98 : 1.0;
    utter.onend = () => onEnd?.();
    utter.onerror = () => onEnd?.();
    window.speechSynthesis.speak(utter);
    return { engine: 'browser', reason: fallbackReason };
  }

  setTimeout(() => onEnd?.(), 1500);
  return { engine: 'none', reason: fallbackReason };
}
