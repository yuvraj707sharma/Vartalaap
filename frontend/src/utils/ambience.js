// Lightweight Web Audio API soundscape generator (zero external MP3 assets).
let ambienceCtx = null;
let ambienceGain = null;
let ambienceNoiseNode = null;
let lfoOsc = null;

function ensureAudioContext() {
  if (typeof window === 'undefined') return null;
  const Ctx = window.AudioContext || window.webkitAudioContext;
  if (!Ctx) return null;
  if (!ambienceCtx || ambienceCtx.state === 'closed') {
    ambienceCtx = new Ctx();
  }
  if (ambienceCtx.state === 'suspended') {
    ambienceCtx.resume().catch(() => {});
  }
  return ambienceCtx;
}

export function startStageAmbience(kind = 'auditorium') {
  const ctx = ensureAudioContext();
  if (!ctx) return false;
  stopStageAmbience();

  try {
    // 2-second soft pink-ish brown noise loop filtered down to gentle hall murmur
    const bufferSize = ctx.sampleRate * 2;
    const buffer = ctx.createBuffer(1, bufferSize, ctx.sampleRate);
    const data = buffer.getChannelData(0);
    let lastOut = 0;
    for (let i = 0; i < bufferSize; i += 1) {
      const white = Math.random() * 2 - 1;
      lastOut = (lastOut + 0.02 * white) / 1.02;
      data[i] = lastOut * 2.2;
    }

    const noise = ctx.createBufferSource();
    noise.buffer = buffer;
    noise.loop = true;

    const filter = ctx.createBiquadFilter();
    filter.type = 'bandpass';
    filter.frequency.value = kind === 'debate' ? 320 : 260;
    filter.Q.value = 0.7;

    const master = ctx.createGain();
    master.gain.setValueAtTime(0.001, ctx.currentTime);
    master.gain.exponentialRampToValueAtTime(0.032, ctx.currentTime + 0.6);

    // Subtle crowd breathing LFO
    const lfo = ctx.createOscillator();
    const lfoGain = ctx.createGain();
    lfo.frequency.value = 0.22;
    lfoGain.gain.value = 0.012;
    lfo.connect(lfoGain);
    lfoGain.connect(master.gain);
    lfo.start();

    noise.connect(filter);
    filter.connect(master);
    master.connect(ctx.destination);
    noise.start();

    ambienceNoiseNode = noise;
    ambienceGain = master;
    lfoOsc = lfo;
    return true;
  } catch {
    return false;
  }
}

export function stopStageAmbience() {
  try {
    if (lfoOsc) {
      lfoOsc.stop();
      lfoOsc.disconnect();
      lfoOsc = null;
    }
    if (ambienceNoiseNode) {
      ambienceNoiseNode.stop();
      ambienceNoiseNode.disconnect();
      ambienceNoiseNode = null;
    }
    if (ambienceGain) {
      ambienceGain.disconnect();
      ambienceGain = null;
    }
  } catch {
    // ignore cleanup errors
  }
}

export function playMicChime(type = 'start') {
  const ctx = ensureAudioContext();
  if (!ctx) return;
  try {
    const now = ctx.currentTime;
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.type = 'sine';
    const f1 = type === 'start' ? 587.33 : 493.88;
    const f2 = type === 'start' ? 783.99 : 392.0;
    osc.frequency.setValueAtTime(f1, now);
    osc.frequency.exponentialRampToValueAtTime(f2, now + 0.09);

    gain.gain.setValueAtTime(0.001, now);
    gain.gain.exponentialRampToValueAtTime(0.06, now + 0.02);
    gain.gain.exponentialRampToValueAtTime(0.0001, now + 0.14);

    osc.connect(gain);
    gain.connect(ctx.destination);
    osc.start(now);
    osc.stop(now + 0.15);
  } catch {
    // ignore
  }
}

export function playApplauseBurst() {
  const ctx = ensureAudioContext();
  if (!ctx) return;
  try {
    const duration = 1.1;
    const bufferSize = Math.floor(ctx.sampleRate * duration);
    const buffer = ctx.createBuffer(1, bufferSize, ctx.sampleRate);
    const data = buffer.getChannelData(0);
    for (let i = 0; i < bufferSize; i += 1) {
      const env = Math.sin((Math.PI * i) / bufferSize);
      const flutter = 0.55 + 0.45 * Math.sin(i * 0.045);
      data[i] = (Math.random() * 2 - 1) * env * flutter * 0.65;
    }

    const src = ctx.createBufferSource();
    src.buffer = buffer;

    const filter = ctx.createBiquadFilter();
    filter.type = 'bandpass';
    filter.frequency.value = 1350;
    filter.Q.value = 0.65;

    const gain = ctx.createGain();
    gain.gain.setValueAtTime(0.06, ctx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + duration);

    src.connect(filter);
    filter.connect(gain);
    gain.connect(ctx.destination);
    src.start();
  } catch {
    // ignore
  }
}
