import { useCallback, useEffect, useRef, useState } from 'react';
import {
  ArrowLeft,
  Bookmark,
  Briefcase,
  Check,
  CheckCircle2,
  Coffee,
  HelpCircle,
  Lightbulb,
  MessageSquare,
  Mic,
  Sparkles,
  Trees,
  Users,
  Volume2,
  X,
  Zap,
} from 'lucide-react';
import SceneStageVisual from './SceneStageVisual.jsx';

import { playVoice, stopVoice, unlockVoiceAudio } from '../utils/voice.js';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

export default function ConversationScene({
  location,
  savedPhrases,
  onSavePhrase,
  onBack,
  onComplete,
}) {
  const [messages, setMessages] = useState([
    { role: 'npc', text: location.greeting, isSurprise: false },
  ]);
  const [step, setStep] = useState(0);
  const [helpLevel, setHelpLevel] = useState(0);
  const [mustRepeatSolo, setMustRepeatSolo] = useState(false);
  const [hintText, setHintText] = useState('');
  const [tutorPopup, setTutorPopup] = useState(null);
  const [reportCard, setReportCard] = useState(null);
  const [completed, setCompleted] = useState(false);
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

  const speakLine = useCallback(
    (text, role, lang) => {
      playVoice({
        text,
        role,
        languageCode: lang,
        sceneId: location.id,
        onStart: () => {
          if (role === 'npc') setIsSpeakingNpc(true);
        },
        onEnd: () => {
          if (role === 'npc') setIsSpeakingNpc(false);
        },
      });
    },
    [location.id]
  );

  useEffect(() => {
    speakLine(location.greeting, 'npc', 'en-IN');
    return () => {
      stopVoice();
    };
  }, [location, speakLine]);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, hintText, tutorPopup, reportCard]);

  const submitTurn = useCallback(
    async (spokenText, hesitationMs = 0, overrideHelpLevel = helpLevel) => {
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
            helpLevel: overrideHelpLevel,
            mustRepeatSolo,
            twistPrompt: location.twistPrompt,
            sessionSeed: location.sessionSeed,
          }),
        });
        const data = await res.json();

        if (data.mode === 'hint') {
          setHintText(data.hintText || 'Try speaking one simple polite English sentence.');
          setHelpLevel(data.nextHelpLevel ?? 1);
          setTutorPopup(null);
          setStatusNote('Quick hint shown — hold Mic and try again!');
        } else if (data.mode === 'tutor') {
          setHintText('');
          setHelpLevel(data.nextHelpLevel ?? 2);
          setTutorPopup({
            tutorHindi: data.tutorHindi,
            suggestedEnglish: data.suggestedEnglish,
            wordByWord: data.wordByWord || [],
          });
          setStatusNote('Hindi Coach is helping — listen, then say it again without help!');
          if (data.tutorHindi) {
            speakLine(data.tutorHindi, 'tutor', 'hi-IN');
          }
        } else {
          // mode === 'npc'
          setHintText('');
          setTutorPopup(null);
          setMustRepeatSolo(false);
          setHelpLevel(0);

          const reply = data.npcReply || 'Thank you!';
          setMessages((prev) => [
            ...prev,
            { role: 'npc', text: reply, isSurprise: Boolean(data.isSurprise) },
          ]);
          setStep(data.nextStep ?? step + 1);
          speakLine(reply, 'npc', 'en-IN');

          if (data.completed && !completedSentRef.current) {
            completedSentRef.current = true;
            setCompleted(true);
            setReportCard(data.reportCard || null);
            setStatusNote('Scene complete! Check your Report Card below.');
            onComplete(location.id, data.reportCard?.realLifeTask);
          } else if (data.isSurprise) {
            setStatusNote('Surprise twist! Respond naturally in English.');
          } else {
            setStatusNote('Your turn — hold Mic to reply!');
          }
        }
      } catch {
        setStatusNote('Could not reach Go backend. Check that port 8080 is running.');
      } finally {
        setIsThinking(false);
      }
    },
    [
      helpLevel,
      isThinking,
      location.id,
      location.sessionSeed,
      location.twistPrompt,
      messages,
      mustRepeatSolo,
      onComplete,
      speakLine,
      step,
    ]
  );

  const startRecording = useCallback(async () => {
    if (isRecording || isThinking || completed) return;
    unlockVoiceAudio();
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

          const hesitationMs = !finalTranscript && durationMs > 900 ? 3000 : 0;
          submitTurn(finalTranscript, hesitationMs);
        };
        recorder.start();
        mediaRecorderRef.current = recorder;
        setIsRecording(true);
        setStatusNote(
          mustRepeatSolo
            ? 'Solo attempt — speaking without help...'
            : 'Listening... release when finished'
        );
        return;
      } catch {
        // Mic permission denied
      }
    }

    setStatusNote('Mic unavailable — tap Hint / Hindi Coach if testing without a mic!');
  }, [completed, isRecording, isThinking, mustRepeatSolo, submitTurn]);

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

  const handleNeedHintOrCoach = () => {
    if (isThinking || completed) return;
    submitTurn('', 3200, helpLevel);
  };

  const handleEscalateToCoach = () => {
    if (isThinking || completed) return;
    submitTurn('', 3200, 1);
  };

  const handlePracticeSolo = () => {
    setTutorPopup(null);
    setMustRepeatSolo(true);
    setStatusNote('Now say it again without help! Hold Mic or Space.');
  };

  const isPhraseSaved = (english) => savedPhrases.some((p) => p.english === english);

  const Icon =
    location.id === 'cafe'
      ? Coffee
      : location.id === 'office'
        ? Briefcase
        : location.id === 'park'
          ? Trees
          : location.id === 'debate'
            ? MessageSquare
            : location.id === 'networking'
              ? Users
              : Mic;

  return (
    <div className="scene-overlay">
      <div className="scene-shell">
        <header className="scene-header">
          <button type="button" className="back-btn" onClick={onBack}>
            <ArrowLeft size={16} />
            <span>Back</span>
          </button>

          <div className="scene-header__title">
            <span className="scene-badge" style={{ '--accent': location.accent }}>
              <Icon size={14} />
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
                        ? 'Completed!'
                        : 'Listening'}
                </span>
              </div>
              {!completed && (
                <button type="button" className="tutor-trigger-btn" onClick={handleNeedHintOrCoach}>
                  <HelpCircle size={14} />
                  <span>{helpLevel === 0 ? 'Stuck? Get Hint' : 'Ask Hindi Coach'}</span>
                </button>
              )}
            </div>
          </div>

          <div className="scene-chat-pane">
            {!completed ? (
              <>
                <div className="chat-feed">
                  {messages.map((m, idx) => (
                    <div
                      key={idx}
                      className={`chat-bubble chat-bubble--${m.role} ${
                        m.isSurprise ? 'is-surprise' : ''
                      }`}
                    >
                      <div className="chat-bubble__meta">
                        <span>
                          {m.role === 'npc' ? location.npcName : 'You'}
                          {m.isSurprise && (
                            <em className="surprise-tag">
                              <Zap size={11} /> Surprise!
                            </em>
                          )}
                        </span>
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

                {/* Stage 1: Gentle Hint Banner */}
                {hintText && !tutorPopup && (
                  <div className="hint-banner" role="status">
                    <div className="hint-banner__top">
                      <span className="hint-banner__label">
                        <Lightbulb size={14} /> Gentle Hint
                      </span>
                      <button
                        type="button"
                        className="hint-escalate-btn"
                        onClick={handleEscalateToCoach}
                      >
                        Still stuck? Ask Hindi Coach →
                      </button>
                    </div>
                    <p>{hintText}</p>
                  </div>
                )}

                {/* Stage 2: Full Hindi Coach Popup */}
                {tutorPopup && (
                  <div className="tutor-popup" role="region" aria-label="AI Hindi Coach">
                    <div className="tutor-popup__head">
                      <div className="tutor-popup__badge">
                        <Sparkles size={14} />
                        <span>AI Hindi Coach</span>
                      </div>
                      <button
                        type="button"
                        className="tutor-popup__close"
                        onClick={() => setTutorPopup(null)}
                        aria-label="Close coach"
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
                        onClick={handlePracticeSolo}
                      >
                        Got It — Say It Without Help →
                      </button>
                    </div>
                  </div>
                )}

                <div className="scene-controls">
                  {mustRepeatSolo && !tutorPopup && (
                    <div className="solo-badge">
                      Solo Retry Active — Speak cleanly without reading!
                    </div>
                  )}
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
              </>
            ) : (
              /* End-of-Scene Report Card & Save Difficult Sentences */
              <div className="report-card-pane">
                <div className="report-card-head">
                  <span className="done-badge-lg">
                    <CheckCircle2 size={16} /> +1 Point Earned!
                  </span>
                  <h3>Session Report Card</h3>
                </div>

                {reportCard && (
                  <>
                    <div className="score-row">
                      <div className="score-tile">
                        <strong>{reportCard.clarityScore}/10</strong>
                        <span>Clarity</span>
                      </div>
                      <div className="score-tile">
                        <strong>{reportCard.confidenceScore}/10</strong>
                        <span>Confidence</span>
                      </div>
                    </div>

                    <div className="report-feedback">
                      <div>
                        <label>What went well</label>
                        <p>{reportCard.strength}</p>
                      </div>
                      <div>
                        <label>How to improve next time</label>
                        <p>{reportCard.improvementTip}</p>
                      </div>
                    </div>

                    {reportCard.difficultSentences?.length > 0 && (
                      <div className="report-sentences">
                        <label>Save difficult sentences for later</label>
                        {reportCard.difficultSentences.map((s) => {
                          const saved = isPhraseSaved(s.english);
                          return (
                            <div key={s.english} className="sentence-row">
                              <div>
                                <strong>{s.english}</strong>
                                <span>{s.hindi}</span>
                              </div>
                              <button
                                type="button"
                                className={`save-sentence-btn ${saved ? 'is-saved' : ''}`}
                                onClick={() => onSavePhrase(s)}
                              >
                                {saved ? <Check size={13} /> : <Bookmark size={13} />}
                                <span>{saved ? 'Saved' : 'Save'}</span>
                              </button>
                            </div>
                          );
                        })}
                      </div>
                    )}

                    {reportCard.realLifeTask && (
                      <div className="report-reallife">
                        <label>Your Real-Life Mini Task</label>
                        <p>{reportCard.realLifeTask}</p>
                      </div>
                    )}
                  </>
                )}

                <button type="button" className="primary-cta" onClick={onBack}>
                  Back to Map (+1 pt)
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
