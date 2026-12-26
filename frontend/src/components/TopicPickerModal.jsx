import { useEffect, useRef, useState } from 'react';
import { findLanguage } from '../scene/locations';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

function cleanSpeechMime(rawType = '') {
  const base = rawType.split(';')[0].trim().toLowerCase();
  if (base.includes('mp4') || base.includes('m4a')) return 'audio/mp4';
  if (base.includes('ogg')) return 'audio/ogg';
  return base || 'audio/webm';
}

export default function TopicPickerModal({ module, profile, onClose, onLaunch }) {
  const [topic, setTopic] = useState('');
  const [loading, setLoading] = useState(false);
  const [recording, setRecording] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const inputRef = useRef(null);
  const mediaRecRef = useRef(null);
  const chunksRef = useRef([]);

  const nativeObj = findLanguage(profile?.nativeLang, 'hi-IN');
  const targetObj = findLanguage(profile?.targetLang, 'en-IN');

  useEffect(() => {
    inputRef.current?.focus();
    const onKey = (e) => {
      if (e.key === 'Escape' && !loading) onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose, loading]);

  const startOrStopSpeakTopic = async () => {
    if (recording && mediaRecRef.current) {
      mediaRecRef.current.stop();
      setRecording(false);
      return;
    }
    setErrorMsg('');
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const mimeType =
        typeof MediaRecorder !== 'undefined' && MediaRecorder.isTypeSupported('audio/webm;codecs=opus')
          ? 'audio/webm;codecs=opus'
          : typeof MediaRecorder !== 'undefined' && MediaRecorder.isTypeSupported('audio/mp4')
          ? 'audio/mp4'
          : 'audio/webm';
      const rec = new MediaRecorder(stream, { mimeType });
      chunksRef.current = [];
      rec.ondataavailable = (ev) => {
        if (ev.data?.size > 0) chunksRef.current.push(ev.data);
      };
      rec.onstop = async () => {
        stream.getTracks().forEach((tr) => tr.stop());
        const blob = new Blob(chunksRef.current, { type: cleanSpeechMime(mimeType) });
        if (blob.size < 300) return;
        try {
          const fd = new FormData();
          fd.append('file', blob, mimeType.includes('mp4') ? 'topic.mp4' : 'topic.webm');
          const res = await fetch(`${API_BASE}/api/stt`, { method: 'POST', body: fd });
          const data = await res.json();
          if (data?.transcript) {
            setTopic(data.transcript.trim());
          }
        } catch {
          setErrorMsg('Could not transcribe voice topic — please type it in.');
        }
      };
      mediaRecRef.current = rec;
      rec.start();
      setRecording(true);
    } catch {
      setErrorMsg('Microphone permission unavailable — type or tap a suggestion below.');
    }
  };

  const handleLaunch = async (chosenTopic) => {
    const finalTopic = (chosenTopic ?? topic).trim() || module.suggestions?.[0] || module.title;
    setLoading(true);
    setErrorMsg('');
    try {
      const res = await fetch(`${API_BASE}/api/topic-brief`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          sceneId: module.id,
          topic: finalTopic,
          userName: profile?.name || '',
          nativeLang: profile?.nativeLang || 'hi-IN',
          targetLang: profile?.targetLang || 'en-IN',
        }),
      });
      const brief = await res.json();
      if (!res.ok) {
        throw new Error(brief?.error || 'Could not ground topic');
      }
      onLaunch(module, brief);
    } catch {
      const learner = (profile?.name || '').trim() || 'friend';
      // Graceful offline fallback brief so launch never dead-ends
      onLaunch(module, {
        topic: finalTopic,
        liveContext: '',
        bullets: [],
        thumbnailUrl: '',
        visualFlow:
          module.id === 'learn_skill'
            ? {
                title: finalTopic,
                caption: 'Desi Mental Model · Tap any block to ask Golu!',
                nodes: [
                  { emoji: '🌱', label: 'Start / Input', subLabel: 'First Ingredient' },
                  { emoji: '⚡', label: 'How It Works', subLabel: 'Tapri Switch' },
                  { emoji: '🎯', label: 'Real Result', subLabel: 'Delivered!' },
                ],
              }
            : null,
        openingLine:
          module.id === 'learn_skill'
            ? `Arre wah ${learner}! Chalo "${finalTopic}" ko ekdum seedhe Desi style me samajhte hain—pehle batao, tumne iske baare me kya suna hai?`
            : `Welcome ${learner}! Today's topic is "${finalTopic}". Give me your opening thoughts in 1–2 sentences!`,
        goal: `Explore and discuss: ${finalTopic}`,
        speakerName: module.npcName,
        speakerGender: 'female',
        speakerRole: module.id === 'learn_skill' ? 'desi_tutor' : 'moderator',
      });
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="modal-backdrop" role="presentation" onClick={() => !loading && onClose()}>
      <div
        className="topic-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="topic-modal-title"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="topic-modal__header">
          <div>
            <span className="eyebrow">{module.badge}</span>
            <h2 id="topic-modal-title">{module.title}</h2>
          </div>
          <button
            type="button"
            className="ghost-btn"
            onClick={onClose}
            disabled={loading}
            aria-label="Close topic picker"
          >
            ✕
          </button>
        </div>

        <p className="topic-modal__desc">
          {module.description} ({nativeObj.short} ↔ {targetObj.short})
        </p>

        <form
          className="topic-modal__form"
          onSubmit={(e) => {
            e.preventDefault();
            handleLaunch();
          }}
        >
          <label className="field-label" htmlFor="custom-topic-input">
            Enter or speak your topic
          </label>
          <div className="topic-input-row">
            <input
              ref={inputRef}
              id="custom-topic-input"
              type="text"
              className="v-input"
              placeholder={module.suggestions?.[0] || 'Any topic you want...'}
              value={topic}
              onChange={(e) => setTopic(e.target.value)}
              disabled={loading}
            />
            <button
              type="button"
              className={`ghost-btn topic-mic-btn ${recording ? 'is-recording' : ''}`}
              onClick={startOrStopSpeakTopic}
              disabled={loading}
              aria-label={recording ? 'Stop voice topic recording' : 'Speak topic'}
            >
              {recording ? '⏹ Stop' : '🎤 Speak'}
            </button>
          </div>

          <div className="topic-suggestions">
            <span className="topic-suggestions__label">Fresh ideas (tap to launch):</span>
            <div className="topic-chip-list">
              {(module.suggestions || []).map((item) => (
                <button
                  key={item}
                  type="button"
                  className="topic-chip"
                  disabled={loading}
                  onClick={() => {
                    setTopic(item);
                    handleLaunch(item);
                  }}
                >
                  {item}
                </button>
              ))}
            </div>
          </div>

          {errorMsg && <p className="topic-error">{errorMsg}</p>}

          <div className="topic-modal__footer">
            <button type="button" className="ghost-btn" onClick={onClose} disabled={loading}>
              Cancel
            </button>
            <button type="submit" className="primary-btn" disabled={loading}>
              {loading ? 'Preparing live stage & facts…' : 'Start Live Session →'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
