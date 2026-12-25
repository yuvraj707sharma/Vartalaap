import { useCallback, useEffect, useRef, useState } from 'react';
import {
  ArrowLeft,
  Briefcase,
  CheckCircle2,
  Coffee,
  HelpCircle,
  Mic,
  Sparkles,
  Trees,
  Volume2,
  X,
} from 'lucide-react';
import SceneStageVisual from './SceneStageVisual.jsx';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

async function playVoice(text, role, languageCode, onStart, onEnd) {
  onStart?.();
  try {
    const res = await fetch(`${API_BASE}/api/tts`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ text, role, languageCode }),
    });
    const data = await res.json();
    if (data?.audioBase64) {
      const audio = new Audio(`data:audio/wav;base64,${data.audioBase64}`);
      audio.onended = () => onEnd?.();
      audio.onerror = () => onEnd?.();
      await audio.play();
      return;
    }
  } catch {
    // Fall back to browser speech synthesis below
  }

  if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
    window.speechSynthesis.cancel();
    const utter = new SpeechSynthesisUtterance(text);
    utter.lang = languageCode || (role === 'tutor' ? 'hi-IN' : 'en-IN');
    utter.rate = role === 'tutor' ? 0.96 : 1.0;
    utter.onend = () => onEnd?.();
    utter.onerror = () => onEnd?.();
    window.speechSynthesis.speak(utter);
    return;
  }

  setTimeout(() => onEnd?.(), 1600);
}

export default function ConversationScene({ location, onBack, onComplete }) {
  const [messages, setMessages] = useState([
    { role: 'npc', text: location.greeting },
  ]);
  const [step, setStep] = useState(0);
  const [completed, setCompleted] = useState(false);
  const [tutorPopup, setTutorPopup] = useState(null);
  const [isRecording, setIsRecording] = useState(false);
  const [isThinking, setIsThinking] = useState(false);
  const [isSpeakingNpc, setIsSpeakingNpc] = useState(false);
  const [statusNote, setStatusNote] = useState('Hold Mic (or Space) to speak');

  const mediaRecorderRef = useRef(null);
  const chunksRef = useRef([]);
  const recognitionRef = useRef(null);
  const speechTranscriptRef = useRef('');
  const recordStartRef = useRef(0);
  const messagesEndRef = useRef(null);
  const completedSentRef = useRef(false);

  const speakLine = useCallback((text, role, lang) => {
    playVoice(
      text,
      role,
      lang,
      () => {
        if (role === 'npc') setIsSpeakingNpc(true);
      },
      () => {
        if (role === 'npc') setIsSpeakingNpc(false);
      }
    );
  }, []);

  useEffect(() => {
    speakLine(location.greeting, 'npc', 'en-IN');
    return () => {
      if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
        window.speechSynthesis.cancel();
      }
    };
  }, [location, speakLine]);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, tutorPopup, completed]);

  const submitTurn = useCallback(
    async (spokenText, hesitationMs = 0) => {
      const cleaned = spokenText.trim();
      if (isThinking) return;

      const updatedHistory = cleaned
        ? [...messages, { role: 'user', text: cleaned }]
        : messages;

      if (cleaned) {
        setMessages(updatedHistory);
      }

      setIsThinking(true);
      setStatusNote('Listening & checking...');

      try {
        const res = await fetch(`${API_BASE}/api/turn`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            sceneId: location.id,
            history: updatedHistory,
            userText: cleaned,
            hesitationMs,
            step,
          }),
        });
        const data = await res.json();

        if (data.mode === 'tutor') {
          setTutorPopup({
            tutorHindi: data.tutorHindi,
            suggestedEnglish: data.suggestedEnglish,
            wordByWord: data.wordByWord || [],
          });
          setStatusNote('AI Tutor is helping you — try speaking the line above!');
          if (data.tutorHindi) {
            speakLine(data.tutorHindi, 'tutor', 'hi-IN');
          }
        } else {
          setTutorPopup(null);
          const reply = data.npcReply || 'Thank you!';
          setMessages((prev) => [...prev, { role: 'npc', text: reply }]);
          setStep(data.nextStep ?? step + 1);
          speakLine(reply, 'npc', 'en-IN');

          if (data.completed && !completedSentRef.current) {
            completedSentRef.current = true;
            setCompleted(true);
            setStatusNote('Task complete! +1 point added to your profile.');
            onComplete(location.id);
          } else {
            setStatusNote('Your turn — reply in English!');
          }
        }
      } catch {
        setStatusNote('Could not reach Go backend. Check that port 8080 is running.');
      } finally {
        setIsThinking(false);
      }
    },
    [isThinking, location.id, messages, onComplete, speakLine, step]
  );

  const startRecording = useCallback(async () => {
    if (isRecording || isThinking || completed) return;
    recordStartRef.current = performance.now();
    speechTranscriptRef.current = '';

    const SpeechRec = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (SpeechRec) {
      try {
        const rec = new SpeechRec();
        rec.lang = 'en-IN';
        rec.interimResults = true;
        rec.continuous = true;
        rec.onresult = (event) => {
          let combined = '';
          for (let i = 0; i < event.results.length; i++) {
            combined += event.results[i][0].transcript + ' ';
          }
          speechTranscriptRef.current = combined.trim();
        };
        rec.start();
        recognitionRef.current = rec;
      } catch {
        // Ignore speech recognition error
      }
    }

    if (navigator.mediaDevices?.getUserMedia) {
      try {
        const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
        const recorder = new MediaRecorder(stream);
        chunksRef.current = [];
        recorder.ondataavailable = (e) => {
          if (e.data.size > 0) chunksRef.current.push(e.data);
        };
        recorder.onstop = async () => {
          stream.getTracks().forEach((t) => t.stop());
          const durationMs = Math.round(performance.now() - recordStartRef.current);

          let finalTranscript = speechTranscriptRef.current;
          try {
            const blob = new Blob(chunksRef.current, { type: recorder.mimeType || 'audio/webm' });
            if (blob.size > 800) {
              const form = new FormData();
              form.append('file', blob, 'speech.webm');
              const sttRes = await fetch(`${API_BASE}/api/stt`, { method: 'POST', body: form });
              const sttData = await sttRes.json();
              if (sttData?.transcript) {
                finalTranscript = sttData.transcript;
              }
            }
          } catch {
            // Keep Web Speech transcript
          }

          const hesitationMs = !finalTranscript && durationMs > 1200 ? 3000 : 0;
          submitTurn(finalTranscript, hesitationMs);
        };
        recorder.start();
        mediaRecorderRef.current = recorder;
        setIsRecording(true);
        setStatusNote('Listening... release when finished');
        return;
      } catch {
        // Mic permission denied
      }
    }

    setStatusNote('Mic unavailable — tap AI Tutor Help if you need guidance!');
  }, [completed, isRecording, isThinking, submitTurn]);

  const stopRecording = useCallback(() => {
    if (!isRecording) return;
    setIsRecording(false);
    try {
      recognitionRef.current?.stop();
    } catch {
      // Ignore
    }
    try {
      if (mediaRecorderRef.current && mediaRecorderRef.current.state !== 'inactive') {
        mediaRecorderRef.current.stop();
      }
    } catch {
      // Ignore
    }
  }, [isRecording]);

  useEffect(() => {
    const onKeyDown = (e) => {
      if (e.code === 'Space' && !e.repeat) {
        e.preventDefault();
        startRecording();
      }
    };
    const onKeyUp = (e) => {
      if (e.code === 'Space') {
        e.preventDefault();
        stopRecording();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    window.addEventListener('keyup', onKeyUp);
    return () => {
      window.removeEventListener('keydown', onKeyDown);
      window.removeEventListener('keyup', onKeyUp);
    };
  }, [startRecording, stopRecording]);

  const handleOpenTutor = () => {
    if (isThinking || completed) return;
    submitTurn('', 3500);
  };

  const isCafe = location.id === 'cafe';
  const isOffice = location.id === 'office';

  return (
    <div className="scene-overlay">
      <div className="scene-shell">
        <header className="scene-header">
          <button type="button" className="back-btn" onClick={onBack}>
            <ArrowLeft size={16} />
            <span>City Map</span>
          </button>

          <div className="scene-header__title">
            <span className="scene-badge" style={{ '--accent': location.accent }}>
              {isCafe ? <Coffee size={14} /> : isOffice ? <Briefcase size={14} /> : <Trees size={14} />}
              {location.title}
            </span>
            <small>Task: {location.goal}</small>
          </div>

          <div className="reward-chip">
            {completed ? <CheckCircle2 size={14} /> : <Sparkles size={14} />}
            <span>{completed ? 'Done (+1 pt)' : '+1 pt'}</span>
          </div>
        </header>

        <div className="scene-body">
          <div className="scene-diorama-pane">
            <SceneStageVisual
              location={location}
              isSpeakingNpc={isSpeakingNpc}
              isListeningUser={isRecording}
            />
            <div className="diorama-overlay-bar">
              <div className="npc-status-pill">
                <span
                  className={`status-dot ${
                    isThinking ? 'is-busy' : isSpeakingNpc ? 'is-speaking' : completed ? 'is-done' : ''
                  }`}
                />
                <span>
                  <b>{location.npcName}</b> ·{' '}
                  {isThinking
                    ? 'Thinking...'
                    : isSpeakingNpc
                      ? 'Speaking...'
                      : completed
                        ? 'Done!'
                        : 'Listening'}
                </span>
              </div>
              {!completed && (
                <button type="button" className="tutor-trigger-btn" onClick={handleOpenTutor}>
                  <HelpCircle size={14} />
                  <span>AI Tutor Help</span>
                </button>
              )}
            </div>
          </div>

          <div className="scene-chat-pane">
            <div className="chat-feed">
              {messages.map((m, idx) => (
                <div key={idx} className={`chat-bubble chat-bubble--${m.role}`}>
                  <div className="chat-bubble__meta">
                    <span>{m.role === 'npc' ? location.npcName : 'You'}</span>
                    {m.role === 'npc' && (
                      <button
                        type="button"
                        className="mini-audio-btn"
                        onClick={() => speakLine(m.text, 'npc', 'en-IN')}
                        title="Replay voice"
                      >
                        <Volume2 size={13} />
                      </button>
                    )}
                  </div>
                  <p>{m.text}</p>
                </div>
              ))}
              <div ref={messagesEndRef} />
            </div>

            {tutorPopup && !completed && (
              <div className="tutor-popup" role="region" aria-label="AI Hindi Tutor">
                <div className="tutor-popup__head">
                  <div className="tutor-popup__badge">
                    <Sparkles size={14} />
                    <span>AI Hindi Tutor</span>
                  </div>
                  <button
                    type="button"
                    className="tutor-popup__close"
                    onClick={() => setTutorPopup(null)}
                    aria-label="Close tutor"
                  >
                    <X size={15} />
                  </button>
                </div>

                <p className="tutor-popup__hindi">{tutorPopup.tutorHindi}</p>

                <div className="tutor-popup__english">
                  <span>{tutorPopup.suggestedEnglish}</span>
                  <button
                    type="button"
                    className="hear-btn"
                    onClick={() => speakLine(tutorPopup.suggestedEnglish, 'npc', 'en-IN')}
                  >
                    <Volume2 size={14} />
                    <span>Listen</span>
                  </button>
                </div>

                {tutorPopup.wordByWord?.length > 0 && (
                  <div className="word-chips">
                    {tutorPopup.wordByWord.map((w, i) => (
                      <div key={i} className="word-chip">
                        <strong>{w.phrase}</strong>
                        <span>{w.meaning}</span>
                      </div>
                    ))}
                  </div>
                )}

                <div className="tutor-popup__actions">
                  <button
                    type="button"
                    className="try-line-btn"
                    onClick={() => submitTurn(tutorPopup.suggestedEnglish, 0)}
                  >
                    Speak / Send This Line →
                  </button>
                </div>
              </div>
            )}

            {completed ? (
              <div className="scene-complete-bar">
                <div>
                  <strong>+1 Point Added!</strong>
                  <p>Great job speaking in English at {location.title}.</p>
                </div>
                <button type="button" className="primary-cta" onClick={onBack}>
                  Back to City Map
                </button>
              </div>
            ) : (
              <div className="scene-controls">
                <p className="status-note">{statusNote}</p>

                <div className="controls-row controls-row--voice-only">
                  <button
                    type="button"
                    className={`mic-hold-btn mic-hold-btn--full ${isRecording ? 'is-recording' : ''}`}
                    onMouseDown={startRecording}
                    onMouseUp={stopRecording}
                    onMouseLeave={() => isRecording && stopRecording()}
                    onTouchStart={(e) => {
                      e.preventDefault();
                      startRecording();
                    }}
                    onTouchEnd={(e) => {
                      e.preventDefault();
                      stopRecording();
                    }}
                    disabled={isThinking}
                  >
                    <Mic size={19} />
                    <span>{isRecording ? 'Release to Send' : 'Hold to Speak'}</span>
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
