const RAW_WS_BASE = (import.meta.env.VITE_WS_BASE || '').replace(/\/$/, '');
const RAW_API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

export function resolveRealtimeWSUrl() {
  if (typeof window === 'undefined') return null;

  if (RAW_WS_BASE) {
    const wsBase = RAW_WS_BASE.replace(/^http:/i, 'ws:').replace(/^https:/i, 'wss:');
    return `${wsBase}/api/ws`;
  }

  if (RAW_API_BASE) {
    if (RAW_API_BASE.includes('vercel.app')) return null;
    const wsBase = RAW_API_BASE.replace(/^http:/i, 'ws:').replace(/^https:/i, 'wss:');
    return `${wsBase}/api/ws`;
  }

  const { hostname, host, protocol } = window.location;
  const isLocalOrLan =
    hostname === 'localhost' ||
    hostname === '127.0.0.1' ||
    hostname.startsWith('192.168.') ||
    hostname.startsWith('10.') ||
    hostname.endsWith('.local');

  if (!isLocalOrLan) return null;
  const wsProto = protocol === 'https:' ? 'wss:' : 'ws:';
  return `${wsProto}//${host}/api/ws`;
}

function downsampleToInt16(float32Input, inputRate, targetRate = 16000) {
  if (inputRate === targetRate) {
    const out = new Int16Array(float32Input.length);
    for (let i = 0; i < float32Input.length; i += 1) {
      const s = Math.max(-1, Math.min(1, float32Input[i]));
      out[i] = s < 0 ? s * 0x8000 : s * 0x7fff;
    }
    return out;
  }

  const ratio = inputRate / targetRate;
  const outLen = Math.floor(float32Input.length / ratio);
  const out = new Int16Array(outLen);
  for (let i = 0; i < outLen; i += 1) {
    const idx = Math.floor(i * ratio);
    const s = Math.max(-1, Math.min(1, float32Input[idx]));
    out[i] = s < 0 ? s * 0x8000 : s * 0x7fff;
  }
  return out;
}

export class RealtimeVoiceClient {
  constructor(handlers = {}) {
    this.handlers = handlers;
    this.ws = null;
    this.ready = false;
    this.audioCtx = null;
    this.processor = null;
    this.sourceNode = null;
    this.disposed = false;
  }

  connect() {
    const url = resolveRealtimeWSUrl();
    if (!url || this.disposed) return;

    try {
      const ws = new WebSocket(url);
      ws.binaryType = 'arraybuffer';
      ws.onopen = () => {
        if (this.disposed) {
          ws.close();
          return;
        }
        this.ws = ws;
      };
      ws.onmessage = (event) => {
        try {
          const msg = JSON.parse(event.data);
          if (msg.type === 'ready') {
            this.ready = Boolean(msg.sarvamConfigured);
          } else if (msg.type === 'partial') {
            this.handlers.onPartial?.(msg.transcript || '');
          } else if (msg.type === 'user_transcript') {
            this.handlers.onUserTranscript?.(msg.transcript || '');
          } else if (msg.type === 'turn_result') {
            this.handlers.onTurnResult?.(msg.data);
          } else if (msg.type === 'audio_start') {
            this.handlers.onAudioStart?.(msg);
          } else if (msg.type === 'audio_chunk') {
            this.handlers.onAudioChunk?.(msg.audio);
          } else if (msg.type === 'audio_done') {
            this.handlers.onAudioDone?.(msg);
          } else if (msg.type === 'quota_exceeded') {
            this.handlers.onQuotaExceeded?.(msg);
          }
        } catch {
          // Ignore malformed control frames
        }
      };
      ws.onclose = () => {
        this.ready = false;
        this.ws = null;
      };
      ws.onerror = () => {
        this.ready = false;
      };
    } catch {
      this.ready = false;
    }
  }

  isConnected() {
    return Boolean(this.ws && this.ws.readyState === WebSocket.OPEN && this.ready);
  }

  startStreamingMic(mediaStream, sceneId, languageCode) {
    if (!this.isConnected()) return false;

    try {
      this.ws.send(JSON.stringify({ type: 'start_audio', sceneId, language: languageCode || 'en-IN' }));
      const AudioCtx = window.AudioContext || window.webkitAudioContext;
      if (!AudioCtx) return false;

      const ctx = new AudioCtx();
      const source = ctx.createMediaStreamSource(mediaStream);
      const processor = ctx.createScriptProcessor(2048, 1, 1);

      processor.onaudioprocess = (e) => {
        if (!this.ws || this.ws.readyState !== WebSocket.OPEN) return;
        const floatSamples = e.inputBuffer.getChannelData(0);
        const pcm16 = downsampleToInt16(floatSamples, ctx.sampleRate, 16000);
        this.ws.send(pcm16.buffer);
      };

      const zeroGain = ctx.createGain();
      zeroGain.gain.value = 0;
      source.connect(processor);
      processor.connect(zeroGain);
      zeroGain.connect(ctx.destination);

      this.audioCtx = ctx;
      this.sourceNode = source;
      this.processor = processor;
      return true;
    } catch {
      return false;
    }
  }

  stopAudioCapture() {
    try {
      this.processor?.disconnect();
    } catch {
      // ignore
    }
    try {
      this.sourceNode?.disconnect();
    } catch {
      // ignore
    }
    try {
      if (this.audioCtx && this.audioCtx.state !== 'closed') {
        this.audioCtx.close();
      }
    } catch {
      // ignore
    }
    this.processor = null;
    this.sourceNode = null;
    this.audioCtx = null;
  }

  finishTurn(payload) {
    this.stopAudioCapture();
    if (!this.isConnected()) return false;
    this.ws.send(JSON.stringify({ type: 'end_audio', payload }));
    return true;
  }

  cancel() {
    this.stopAudioCapture();
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({ type: 'cancel' }));
    }
  }

  dispose() {
    this.disposed = true;
    this.stopAudioCapture();
    if (this.ws) {
      try {
        this.ws.close();
      } catch {
        // ignore
      }
      this.ws = null;
    }
  }
}
