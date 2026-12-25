import { useCallback, useEffect, useRef, useState } from 'react';
import {
  ArrowLeft,
  Bookmark,
  Briefcase,
  Check,
  CheckCircle2,
  Coffee,
  Eye,
  FileUp,
  Headphones,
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
import { COACH_LANGUAGES } from '../scene/locations.js';

import {
  createStreamingMp3Player,
  playAudioBase64,
  playVoice,
  stopVoice,
  unlockVoiceAudio,
} from '../utils/voice.js';
import { RealtimeVoiceClient } from '../utils/realtimeVoice.js';

const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

export default function ConversationScene({
  location,
  coachLang = 'hi-IN',
  savedPhrases,
  onSavePhrase,
  onAutoCapturePhrase,
  onBack,
  onComplete,
}) {
  const coachSpec = COACH_LANGUAGES.find((l) => l.code === coachLang) || COACH_LANGUAGES[0];
  const [messages, setMessages] = useState([
    { role: 'npc', text: location.greeting, isSurprise: false },
  ]);
  const [step, setStep] = useState(0);
  const [helpLevel, setHelpLevel] = useState(0);
  const [mustRepeatSolo, setMustRepeatSolo] = useState(false);
  const [hintText, setHintText] = useState('');
  const [tutorPopup, setTutorPopup] = useState(null);
  const [reportCard, setReportCard] = useState(null);
  const [composure, setComposure] = useState(78);
  const [stanceSignal, setStanceSignal] = useState('composed');
  const [completed, setCompleted] = useState(false);
  const [isRecording, setIsRecording] = useState(false);
  const [isThinking, setIsThinking] = useState(false);
  const [isSpeakingNpc, setIsSpeakingNpc] = useState(false);
  const [audioFirst, setAudioFirst] = useState(false);
  const [revealedMsgs, setRevealedMsgs] = useState({});
  const [handsFree, setHandsFree] = useState(false);
  const [docContext, setDocContext] = useState('');
  const [activeGoal, setActiveGoal] = useState(location.goal);
  const [activeTwist, setActiveTwist] = useState(location.twistPrompt);
  const [docTopic, setDocTopic] = useState('');
  const [isParsingDoc, setIsParsingDoc] = useState(false);
  const [statusNote, setStatusNote] = useState('Hold Mic (or Space) to speak');

  const docInputRef = useRef(null);

  const mediaRecorderRef = useRef(null);
  const chunksRef = useRef([]);
  const recognitionRef = useRef(null);
  const speechTranscriptRef = useRef('');
  const recordStartRef = useRef(0);
  const messagesEndRef = useRef(null);
  const completedSentRef = useRef(false);
  const rtClientRef = useRef(null);
  const wsStreamRef = useRef(null);
  const wsStreamingActiveRef = useRef(false);
  const wsPartialRef = useRef('');
  const streamPlayerRef = useRef(null);
  const wsCallbacksRef = useRef({});
  const vadCleanupRef = useRef(null);
  const stopRecordingRef = useRef(() => {});

  const playServerOrFetchVoice = useCallback(
    (text, role, lang, inlineData) => {
      const onStart = () => {
        if (role === 'npc') setIsSpeakingNpc(true);
      };
      const onEnd = () => {
        if (role === 'npc') setIsSpeakingNpc(false);
      };
      if (inlineData?.audioBase64) {
        playAudioBase64({
          base64: inlineData.audioBase64,
          mimeType: inlineData.audioMimeType || 'audio/mpeg',
          speaker: inlineData.audioSpeaker || '',
          model: inlineData.audioModel || 'bulbul:v4-flash',
          fallbackText: text,
          role,
          languageCode: lang,
          onStart,
          onEnd,
        });
        return;
      }
      playVoice({
        text,
        role,
        languageCode: lang,
        sceneId: location.id,
        onStart,
        onEnd,
      });
    },
    [location.id]
  );

  const speakLine = useCallback(
    (text, role, lang) => {
      playServerOrFetchVoice(text, role, lang, null);
    },
    [playServerOrFetchVoice]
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

  const applyTurnResponse = useCallback(
    (data, { skipAudio = false } = {}) => {
      if (typeof data.composureScore === 'number' && data.composureScore > 0) {
        setComposure(data.composureScore);
      }
      if (data.stanceSignal) {
        setStanceSignal(data.stanceSignal);
      }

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
        setStatusNote(`${coachSpec.name} Coach is helping — listen, then say it again without help!`);
        if (data.suggestedEnglish && onAutoCapturePhrase) {
          onAutoCapturePhrase({
            english: data.suggestedEnglish,
            hindi: data.tutorHindi || `${coachSpec.name} Coach rescue`,
            sceneTitle: location.title,
            memoryAnchor: location.memoryAnchor || '',
          });
        }
        if (!skipAudio && data.tutorHindi) {
          playServerOrFetchVoice(data.tutorHindi, 'tutor', coachLang, data);
        }
      } else {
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
        if (!skipAudio) {
          playServerOrFetchVoice(reply, 'npc', 'en-IN', data);
        }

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
    },
    [location.id, onComplete, playServerOrFetchVoice, step]
  );

  wsCallbacksRef.current = {
    onPartial: (text) => {
      wsPartialRef.current = text;
      if (text) setStatusNote(`Hearing: "${text}"`);
    },
    onUserTranscript: (text) => {
      const cleaned = (text || '').trim();
      if (cleaned) {
        setMessages((prev) => [...prev, { role: 'user', text: cleaned }]);
      }
    },
    onTurnResult: (data) => {
      setIsThinking(false);
      applyTurnResponse(data, { skipAudio: true });
      const role = data.mode === 'tutor' ? 'tutor' : 'npc';
      const lang = role === 'tutor' ? coachLang : 'en-IN';
      const text = role === 'tutor' ? data.tutorHindi : data.npcReply;
      if (text) {
        streamPlayerRef.current = createStreamingMp3Player({
          fallbackText: text,
          role,
          languageCode: lang,
          onStart: () => {
            if (role === 'npc') setIsSpeakingNpc(true);
          },
          onEnd: () => {
            if (role === 'npc') setIsSpeakingNpc(false);
          },
        });
      }
    },
    onAudioChunk: (b64) => {
      streamPlayerRef.current?.pushChunk(b64);
    },
    onAudioDone: () => {
      streamPlayerRef.current?.finish();
      streamPlayerRef.current = null;
    },
    onQuotaExceeded: (msg) => {
      setIsThinking(false);
      setIsRecording(false);
      streamPlayerRef.current = null;
      setStatusNote(msg?.error || 'Free ₹5.00 demo limit reached for this session.');
    },
  };

  useEffect(() => {
    const client = new RealtimeVoiceClient({
      onPartial: (t) => wsCallbacksRef.current.onPartial?.(t),
      onUserTranscript: (t) => wsCallbacksRef.current.onUserTranscript?.(t),
      onTurnResult: (d) => wsCallbacksRef.current.onTurnResult?.(d),
      onAudioStart: () => {},
      onAudioChunk: (c) => wsCallbacksRef.current.onAudioChunk?.(c),
      onAudioDone: () => wsCallbacksRef.current.onAudioDone?.(),
      onQuotaExceeded: (m) => wsCallbacksRef.current.onQuotaExceeded?.(m),
    });
    client.connect();
    rtClientRef.current = client;
    return () => {
      client.dispose();
      rtClientRef.current = null;
    };
  }, []);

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
      setStatusNote('Replying...');

      try {
        const res = await fetch(`${API_BASE}/api/turn`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            sceneId: location.id,
            goal: activeGoal,
            history: updatedHistory,
            userText: cleaned,
            hesitationMs,
            step,
            helpLevel: overrideHelpLevel,
            mustRepeatSolo,
            twistPrompt: activeTwist,
            sessionSeed: location.sessionSeed,
            includeAudio: true,
            coachLang,
            documentContext: docContext,
          }),
        });
        const data = await res.json();
        if (res.status === 429 || data?.code === 'quota_exceeded') {
          setStatusNote(data?.error || 'Free ₹5.00 demo limit reached for this session.');
          return;
        }
        applyTurnResponse(data);
      } catch {
        setStatusNote('Connection issue — please try speaking again.');
      } finally {
        setIsThinking(false);
      }
    },
    [
      activeGoal,
      activeTwist,
      applyTurnResponse,
      coachLang,
      docContext,
      helpLevel,
      isThinking,
      location.id,
      location.sessionSeed,
      messages,
      mustRepeatSolo,
      step,
    ]
  );

  const submitVoiceTurn = useCallback(
    async (audioBlob, fallbackTranscript, hesitationMs) => {
      if (isThinking) return;

      setIsThinking(true);
      setStatusNote('Understanding & replying...');

      try {
        const form = new FormData();
        if (audioBlob && audioBlob.size > 400) {
          const cleanType = (audioBlob.type || 'audio/webm').split(';')[0].trim().toLowerCase();
          const ext = cleanType.includes('mp4') ? 'mp4' : cleanType.includes('ogg') ? 'ogg' : 'webm';
          form.append('file', audioBlob, `speech.${ext}`);
        }
        form.append(
          'payload',
          JSON.stringify({
            sceneId: location.id,
            goal: activeGoal,
            history: messages,
            fallbackTranscript: fallbackTranscript.trim(),
            hesitationMs,
            step,
            helpLevel,
            mustRepeatSolo,
            twistPrompt: activeTwist,
            sessionSeed: location.sessionSeed,
            includeAudio: true,
            coachLang,
            documentContext: docContext,
          })
        );

        const res = await fetch(`${API_BASE}/api/voice-turn`, {
          method: 'POST',
          body: form,
        });
        const data = await res.json();
        if (res.status === 429 || data?.code === 'quota_exceeded') {
          setStatusNote(data?.error || 'Free ₹5.00 demo limit reached for this session.');
          return;
        }
        const finalTranscript = (data.transcript || fallbackTranscript || '').trim();
        if (finalTranscript) {
          setMessages((prev) => [...prev, { role: 'user', text: finalTranscript }]);
        }
        applyTurnResponse(data);
      } catch {
        setStatusNote('Connection issue — please try speaking again.');
      } finally {
        setIsThinking(false);
      }
    },
    [
      activeGoal,
      activeTwist,
      applyTurnResponse,
      coachLang,
      docContext,
      helpLevel,
      isThinking,
      location.id,
      location.sessionSeed,
      messages,
      mustRepeatSolo,
      step,
    ]
  );

  const startRecording = useCallback(async () => {
    if (isRecording || isThinking || completed) return;
    stopVoice();
    rtClientRef.current?.cancel();
    streamPlayerRef.current = null;
    setIsSpeakingNpc(false);
    unlockVoiceAudio();
    recordStartRef.current = performance.now();
    speechTranscriptRef.current = '';
    wsPartialRef.current = '';
    wsStreamingActiveRef.current = false;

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

        // In Hands-Free mode, watch mic energy and auto-stop ~1.1s after trailing silence.
        if (handsFree) {
          try {
            const AudioCtx = window.AudioContext || window.webkitAudioContext;
            if (AudioCtx) {
              const vadCtx = new AudioCtx();
              const src = vadCtx.createMediaStreamSource(stream);
              const analyser = vadCtx.createAnalyser();
              analyser.fftSize = 1024;
              src.connect(analyser);
              const samples = new Float32Array(analyser.fftSize);
              let heardSpeech = false;
              let lastLoudAt = performance.now();

              const timer = setInterval(() => {
                analyser.getFloatTimeDomainData(samples);
                let sum = 0;
                for (let i = 0; i < samples.length; i += 1) sum += samples[i] * samples[i];
                const rms = Math.sqrt(sum / samples.length);
                const now = performance.now();
                if (rms > 0.018) {
                  heardSpeech = true;
                  lastLoudAt = now;
                } else if (heardSpeech && now - lastLoudAt > 1100) {
                  stopRecordingRef.current?.();
                }
              }, 110);

              vadCleanupRef.current = () => {
                clearInterval(timer);
                try { src.disconnect(); } catch {}
                try { if (vadCtx.state !== 'closed') vadCtx.close(); } catch {}
              };
            }
          } catch {
            // Fall back to manual tap-to-stop if AudioContext is unavailable
          }
        }

        if (rtClientRef.current?.isConnected() && rtClientRef.current.startStreamingMic(stream, location.id)) {
          wsStreamRef.current = stream;
          wsStreamingActiveRef.current = true;
          setIsRecording(true);
          setStatusNote(
            handsFree
              ? 'Hands-Free active — speak naturally, pauses auto-send'
              : mustRepeatSolo
                ? 'Solo attempt — streaming live...'
                : 'Streaming live... release when finished'
          );
          return;
        }

        let recorder;
        try {
          recorder = new MediaRecorder(stream, { audioBitsPerSecond: 16000 });
        } catch {
          recorder = new MediaRecorder(stream);
        }
        chunksRef.current = [];
        recorder.ondataavailable = (e) => {
          if (e.data.size > 0) chunksRef.current.push(e.data);
        };
        recorder.onstop = () => {
          stream.getTracks().forEach((t) => t.stop());
          const durationMs = Math.round(performance.now() - recordStartRef.current);
          const fallbackTranscript = speechTranscriptRef.current;
          // Strip ";codecs=..." suffix so iOS Safari audio/mp4 and Chrome audio/webm parse cleanly on Sarvam STT.
          const cleanMime = (recorder.mimeType || 'audio/webm').split(';')[0].trim().toLowerCase();
          const blob = new Blob(chunksRef.current, { type: cleanMime });
          const hesitationMs = !fallbackTranscript && blob.size <= 400 && durationMs > 900 ? 3000 : 0;
          submitVoiceTurn(blob, fallbackTranscript, hesitationMs);
        };
        recorder.start();
        mediaRecorderRef.current = recorder;
        setIsRecording(true);
        setStatusNote(
          handsFree
            ? 'Hands-Free active — speak naturally, pauses auto-send'
            : mustRepeatSolo
              ? 'Solo attempt — speaking without help...'
              : 'Listening... release when finished'
        );
        return;
      } catch {
        // Mic permission denied
      }
    }

    setStatusNote('Mic unavailable — tap Hint / Hindi Coach if testing without a mic!');
  }, [completed, handsFree, isRecording, isThinking, location.id, mustRepeatSolo, submitVoiceTurn]);

  const stopRecording = useCallback(() => {
    if (!isRecording) return;
    setIsRecording(false);
    vadCleanupRef.current?.();
    vadCleanupRef.current = null;
    try {
      recognitionRef.current?.stop();
    } catch {
      // Ignore
    }

    if (wsStreamingActiveRef.current) {
      wsStreamingActiveRef.current = false;
      try {
        wsStreamRef.current?.getTracks().forEach((t) => t.stop());
      } catch {
        // ignore
      }
      wsStreamRef.current = null;

      const durationMs = Math.round(performance.now() - recordStartRef.current);
      const fallback = (wsPartialRef.current || speechTranscriptRef.current || '').trim();
      const hesitationMs = !fallback && durationMs > 900 ? 3000 : 0;
      const sent = rtClientRef.current?.finishTurn({
        sceneId: location.id,
        goal: activeGoal,
        history: messages,
        fallbackTranscript: fallback,
        hesitationMs,
        step,
        helpLevel,
        mustRepeatSolo,
        twistPrompt: activeTwist,
        sessionSeed: location.sessionSeed,
        coachLang,
        documentContext: docContext,
      });
      if (sent) {
        setIsThinking(true);
        setStatusNote('Replying live...');
        return;
      }
    }

    try {
      if (mediaRecorderRef.current && mediaRecorderRef.current.state !== 'inactive') {
        mediaRecorderRef.current.stop();
      }
    } catch {
      // Ignore
    }
  }, [
    activeGoal,
    activeTwist,
    coachLang,
    docContext,
    helpLevel,
    isRecording,
    location.id,
    location.sessionSeed,
    messages,
    mustRepeatSolo,
    step,
  ]);

  stopRecordingRef.current = stopRecording;

  useEffect(() => () => vadCleanupRef.current?.(), []);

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

  const handleUploadDoc = async (e) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file || isParsingDoc || isThinking || completed) return;

    unlockVoiceAudio();
    setIsParsingDoc(true);
    setStatusNote('Reading your document with Sarvam Vision (Document AI)...');

    try {
      const form = new FormData();
      form.append('file', file);
      form.append('sceneId', location.id);
      const res = await fetch(`${API_BASE}/api/doc-parse`, {
        method: 'POST',
        body: form,
      });
      const data = await res.json();
      if (!res.ok || data?.error || !data?.openingQuestion) {
        setStatusNote(data?.error || 'Could not parse document — try a clearer PDF or image.');
        return;
      }

      setDocContext(data.extractedText || '');
      setDocTopic(data.topicTitle || 'Feynman Notes');
      setActiveGoal(data.goal || 'Teach your uploaded notes & catch the mistake');
      setActiveTwist(
        data.feynmanMisconception ||
          'Wait — does that still work if all assumptions change?'
      );
      setStep(0);
      setHelpLevel(0);
      setHintText('');
      setTutorPopup(null);
      setMessages([{ role: 'npc', text: data.openingQuestion, isSurprise: false }]);
      setStatusNote(`Feynman Teach Mode (${data.topicTitle}) — explain out loud!`);
      speakLine(data.openingQuestion, 'npc', 'en-IN');
    } catch {
      setStatusNote('Document upload failed — check connection and retry.');
    } finally {
      setIsParsingDoc(false);
    }
  };

  const supportsDocUpload = ['office', 'public_speaking', 'debate', 'networking'].includes(
    location.id
  );

  const isPhraseSaved = (english) => savedPhrases.some((p) => p.english === english);

  const stanceMeta =
    stanceSignal === 'contradicted'
      ? { label: 'Contradiction Risk', tone: 'warn' }
      : stanceSignal === 'caved_pressure'
        ? { label: 'Caved to Pressure', tone: 'warn' }
        : stanceSignal === 'needs_rescue'
          ? { label: 'Needs Rescue', tone: 'alert' }
          : { label: 'Calm & Consistent', tone: 'good' };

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
              {docTopic ? `${location.title} · ${docTopic}` : location.title}
            </span>
            <div className="scene-step-track" aria-label="Session progress">
              <span className={`scene-step ${!completed && step === 0 ? 'is-active' : 'is-done'}`}>
                1. Speak
              </span>
              <span
                className={`scene-step ${
                  !completed && step >= 1 ? 'is-active' : completed ? 'is-done' : ''
                }`}
              >
                2. Twist
              </span>
              <span className={`scene-step ${completed ? 'is-active' : ''}`}>3. Report</span>
            </div>
          </div>

          <div className="reward-chip">
            {completed ? <CheckCircle2 size={14} /> : <Sparkles size={14} />}
            <span>{completed ? 'Done (+1 pt)' : '+1 pt'}</span>
          </div>
        </header>

        <div className="mission-strip">
          <span className="mission-strip__label">Mission</span>
          <p>{activeGoal}</p>
        </div>

        <div className="scene-body">
          <div className="scene-diorama-pane">
            <SceneStageVisual
              location={location}
              isSpeakingNpc={isSpeakingNpc}
              isListeningUser={isRecording}
            />
            <div className="diorama-overlay-bar">
              <div className="diorama-status-group">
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
                <div
                  className={`composure-meter is-${stanceMeta.tone}`}
                  title="Live Sarvam Prism composure & stance tracker"
                >
                  <span className="composure-meter__label">
                    {stanceMeta.label} · <b>{composure}%</b>
                  </span>
                  <div className="composure-meter__track">
                    <div
                      className="composure-meter__fill"
                      style={{ width: `${Math.max(12, Math.min(100, composure))}%` }}
                    />
                  </div>
                </div>
              </div>
              {!completed && (
                <div className="diorama-overlay-actions">
                  {supportsDocUpload && (
                    <>
                      <input
                        ref={docInputRef}
                        type="file"
                        accept=".pdf,image/*"
                        className="sr-only-input"
                        onChange={handleUploadDoc}
                      />
                      <button
                        type="button"
                        className={`doc-upload-btn ${docTopic ? 'is-loaded' : ''}`}
                        onClick={() => docInputRef.current?.click()}
                        disabled={isParsingDoc || isThinking}
                        title="Upload your Resume PDF or Notes photo (Sarvam Document AI) for Feynman Teach Mode"
                      >
                        <FileUp size={13} />
                        <span>
                          {isParsingDoc
                            ? 'Parsing...'
                            : docTopic
                              ? 'Notes Loaded'
                              : 'Upload Notes / CV'}
                        </span>
                      </button>
                    </>
                  )}
                  <button
                    type="button"
                    className={`audio-first-btn ${audioFirst ? 'is-active' : ''}`}
                    onClick={() => setAudioFirst((prev) => !prev)}
                    title="Active Listening: hide NPC text until revealed"
                  >
                    <Headphones size={13} />
                    <span>{audioFirst ? 'Listening: ON' : 'Audio-First'}</span>
                  </button>
                  <button type="button" className="tutor-trigger-btn" onClick={handleNeedHintOrCoach}>
                    <HelpCircle size={14} />
                    <span>{helpLevel === 0 ? 'Stuck? Get Hint' : `Ask ${coachSpec.name} Coach`}</span>
                  </button>
                </div>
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
                      {m.role === 'npc' && audioFirst && !revealedMsgs[idx] ? (
                        <button
                          type="button"
                          className="reveal-listening-btn"
                          onClick={() => setRevealedMsgs((prev) => ({ ...prev, [idx]: true }))}
                        >
                          <Eye size={13} /> Listen carefully and reply — or tap to reveal text
                        </button>
                      ) : (
                        <p>{m.text}</p>
                      )}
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
                        Still stuck? Ask {coachSpec.name} Coach →
                      </button>
                    </div>
                    <p>{hintText}</p>
                  </div>
                )}

                {/* Stage 2: Full Hindi Coach Popup */}
                {tutorPopup && (
                  <div className="tutor-popup" role="region" aria-label={`AI ${coachSpec.name} Coach`}>
                    <div className="tutor-popup__head">
                      <div className="tutor-popup__badge">
                        <Sparkles size={14} />
                        <span>AI {coachSpec.name} Coach</span>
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
                      onPointerDown={(e) => {
                        e.preventDefault();
                        if (handsFree) {
                          if (isRecording) stopRecording();
                          else startRecording();
                          return;
                        }
                        e.currentTarget.setPointerCapture?.(e.pointerId);
                        startRecording();
                      }}
                      onPointerUp={(e) => {
                        e.preventDefault();
                        if (!handsFree) stopRecording();
                      }}
                      onPointerCancel={() => {
                        if (!handsFree) stopRecording();
                      }}
                      onContextMenu={(e) => e.preventDefault()}
                      disabled={isThinking}
                    >
                      <Mic size={19} />
                      <span>
                        {handsFree
                          ? isRecording
                            ? 'Listening... (Tap to Send)'
                            : 'Tap to Speak'
                          : isRecording
                            ? 'Release to Send'
                            : 'Hold to Speak'}
                      </span>
                    </button>
                    <button
                      type="button"
                      className={`handsfree-toggle-btn ${handsFree ? 'is-active' : ''}`}
                      onClick={() => setHandsFree((prev) => !prev)}
                      disabled={isRecording}
                      title="Toggle Hands-Free auto-send on silence"
                    >
                      {handsFree ? 'Hands-Free: ON' : 'Hands-Free'}
                    </button>
                    <button
                      type="button"
                      className="controls-hint-btn"
                      onClick={handleNeedHintOrCoach}
                      disabled={isThinking}
                      title={
                        helpLevel === 0
                          ? 'Get a quick hint'
                          : `Open ${coachSpec.name} voice coach`
                      }
                    >
                      <HelpCircle size={14} />
                      <span>{helpLevel === 0 ? 'Hint' : coachSpec.name}</span>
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

                    {reportCard.consistencyVerdict && (
                      <div className="report-consistency">
                        <label>Consistency &amp; Bias Check (Sarvam Prism)</label>
                        <p>{reportCard.consistencyVerdict}</p>
                      </div>
                    )}

                    {(reportCard.beforeLine || reportCard.afterLine) && (
                      <div className="report-diff">
                        <label>Before → After Upgrade</label>
                        {reportCard.beforeLine && (
                          <div className="report-diff__before">
                            <span>You said</span>
                            <p>{reportCard.beforeLine}</p>
                          </div>
                        )}
                        {reportCard.afterLine && (
                          <div className="report-diff__after">
                            <span>Polished</span>
                            <p>{reportCard.afterLine}</p>
                          </div>
                        )}
                      </div>
                    )}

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
                                onClick={() =>
                                  onSavePhrase({
                                    ...s,
                                    sceneTitle: location.title,
                                    memoryAnchor: location.memoryAnchor || '',
                                  })
                                }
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
                <p className="report-powered-foot">
                  Powered by Sarvam AI · Saaras · Prism · 105B · Bulbul
                </p>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
